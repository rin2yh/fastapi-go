//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p79"
	"unsafe"
)

func Fn1255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, e, i, j, k, l, n, o, p, f, q, g int32
	_ = q
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto a
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, l1)
	a = m.M
	g = k
b:
	m.G0 = b + 16
	return g
a:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = m.G1
	o = m.G16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 != 0 {
		goto c
	}
	f = 48667
d:
	q = m.Env.PyErr_Format(m, p, n+f, b)
	a = m.M
	g = -1
	goto b
c:
	f = 10760
	goto d
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eA
	gg = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 79452
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 29282
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, az+107279, b)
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
	Fn2071(m, ex+79352, 447, ex+2406)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb + 79452
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb + 29282
	gd = m.G16
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, bb+107279, b+32)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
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
	Fn2071(m, d8+79352, l, d8+2406)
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
	eH = Fn2161(m, l3, bK, b+64, b+96, l2, ay, eG+79452)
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
	eC = Fn2161(m, l3, bK, b+64, b+96, l2, ay, eB+79452)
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
	e6 = m.G11
	e7 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[5])))
	if e5 != e6 {
		goto aP
	}
	e8 = Fn2183(m, d, bA)
	a = m.M
	e = e8
P:
	if e != 0 {
		goto aQ
	}
	ff = m.G19
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = Fn2206(m, X, fg)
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
	Fn2180(m, X, x, y, z)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[6])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[7])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[8])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[9])))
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
		fb = Fn2184(m, d, fa)
		a = m.M
		e = fb
		goto P
	}
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[10])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[11])))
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
	Fn2180(m, Y, B, C, D)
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[12])))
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
	fs = m.G11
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
	fy = m.G19
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn2206(m, Y, fz)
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
	Fn2180(m, Y, B, C, D)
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
	Fn2180(m, X, x, y, z)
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
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[13])))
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
	fx = Fn2215(m, d)
	a = m.M
	h = fx
	goto Z
bg:
	fw = Fn2214(m, d)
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
	da = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[14])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[15])))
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
	fQ = m.G11
	if dm == fQ {
		goto bq
	}
	fR = m.G13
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
	fU = m.G11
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
	dE = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[16])))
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
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn2093(m, dw, fX)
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
	dI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[14])))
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
	s = Fn2182(m, E, u, 0)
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
	f8 = m.G11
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
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[17])))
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
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g4 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ + 44433
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 29282
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aQ+107279, b+96)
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
	Fn2591(m, fy+44411, 589, fy+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz + 44433
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz + 29282
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, bz+107279, b+128)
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
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[20])))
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
	Fn2591(m, fj+44411, bu, fj+2886)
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
	fG = Fn2694(m, l3, cg, b+160, bK, b+176, l2, aP, fF+44433, bK)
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
	fB = Fn2694(m, l3, cg, b+160, bG, b+176, l2, aP, fA+44433, bG)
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
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[21])))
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
	Fn2591(m, fc+44411, V, fc+2886)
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
	fT = m.G41
	aa = Fn2583(m, fT, b+164, -2147483647)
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
	cD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[21])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[22])))
	bP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[23])))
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
	f3 = m.G11
	if cN == f3 {
		goto a1
	}
	f4 = m.G13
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
	f8 = m.G11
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
	gf = m.G13
	if db == gf {
		goto a8
	}
	gg = m.G11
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
	gt = m.G13
	if dA == gt {
		goto bb
	}
	gu = m.G11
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
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[20])))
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
	gX = Fn2729(m)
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
	eL = 29282
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK + eL
	gY = m.G34
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, eK+56102, b+80)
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
	gT = Fn2729(m)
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
	eh = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[21])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[24])))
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
	gd = m.G21
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	an = Fn2583(m, ge, b+164, -2147483647)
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
	Fn2626(m, an, c6, c6)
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
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = Fn2615(m, c0, gb)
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
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, gi+107363, b+48)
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
	dk = 29282
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj + dk
	gm = m.G34
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dj+56102, b+64)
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
	dk = 107899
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
	gs = Fn2728(m, gr, 2)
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
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+107363, b)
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
	dI = 29282
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH + dI
	gA = m.G34
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, dH+56102, b+16)
	a = m.M
	a3 = b3
	goto m
bG:
	dI = 107899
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
	gF = Fn2728(m, gE, 2)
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
	d5 = Fn2716(m, ac, i)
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[25])))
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
	ez = 29282
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey + ez
	gU = m.G34
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, ey+56102, b+32)
	a = m.M
	G = t
	H = c
	I = ex
	J = d
	K = l
	L = e
	goto d
bK:
	ez = 107899
	goto bL
bh:
	eL = 107899
	goto bi
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eB, b, bo, eC, bp, eD, eE, eF, bJ, eG, bK, eH, bL, bM, h, bN int32
	var bO, eI, eJ, eK, eL, bq, eM, eN, eO, eP, bP, aW, eQ, eR, eS, bQ int32
	var bR, bS, bT, eT, eU, eV, eW, ah, bU, ai, bV, bW, eX, eY, bX, bY int32
	var eZ, br, e0, at, bZ, b0, e1, e2, e3, b1, w, e4, e5, bs, bt, b2 int32
	var b3, b4, b5, y, b6, b7, I, e6, J, b8, i, b9, ca, cb, cc, cd int32
	var ce, cf, e7, bu, e8, au, cg, ch, e9, fa, fb, ci, r, cj, fc, bv int32
	var fd, av, ck, cl, fe, ff, fg, cm, K, fh, cn, fi, co, fj, fk, aj int32
	var ak, fl, fm, bw, bx, cp, cq, cr, cs, ct, aw, al, cu, c, cv, cw int32
	var cx, cy, cz, cA, cB, cC, aX, fn, cD, fo, cE, fp, fq, f, by, fr int32
	var cF, fs, cG, ft, fu, s, cH, ax, fv, fw, d, cI, bz, cJ, cK, cL int32
	var e, fx, fy, fz, fA, cM, cN, j, cO, fB, fC, fD, g, cP, fE, fF int32
	var fG, fH, cQ, fI, cR, fJ, fK, t, fL, fM, fN, fO, cS, cT, cU, cV int32
	var cW, fP, bA, fQ, ay, cX, cY, fR, fS, fT, cZ, u, fU, c0, fV, c1 int32
	var fW, fX, am, fY, fZ, bB, bC, c2, c3, c4, c5, az, an, c6, c7, ao int32
	var c8, c9, da, db, dc, dd, f0, f1, f2, de, df, f3, dg, f4, dh, f5 int32
	var f6, L, di, f7, bD, f8, aA, dj, dk, f9, ga, gb, dl, ap, dm, dn int32
	var do, dp, gc, gd, x, ge, dq, gf, dr, gg, gh, aq, ds, gi, gj, bE int32
	var bF, dt, du, dv, dw, aB, bG, dx, dy, ar, dz, dA, dB, dC, gk, gl int32
	var gm, dD, dE, dF, z, dG, gn, gp, gq, gr, dH, dI, dJ, aY, aC, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, dK, dL, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, dM, dN, aD, aE, aF, aG, aH, aI, aJ, aK, dO, dP, aL, A int32
	var B, C, D, E, F, G, H, dQ, dR, dS, bg, k, l, n, o, p int32
	var q, dT, aM, dU, N, O, P, Q, R, S, T, U, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, V, W, X, as, Y, Z, aa, d5, bH, aN int32
	var aO, aP, aQ, aR, aS, aT, d6, d7, ab, ac, ad, ae, af, ag, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, v, bh, ei, ej, bi, ek, el, bj int32
	var em, en, bk, eo, ep, bI, eq, gs, gt, gu, gv, gw, aU, er, es, bl int32
	var et, eu, bm, ev, ew, bn, ex, ey, ez, aV int32
	var eA, gx, gy int64
	_, _, _ = eP, eS, gw
	eB = m.G0
	b = eB - 112
	m.G0 = b
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	bo = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	gx = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	if l3 == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto c
	}
	if bp == 0 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	eD = m.G1
	eE = Fn5817(m, l3, l1+l2<<2, b+80, b+64, 0, bp, eD+4062)
	a = m.M
	if -1 < eE {
		goto aw
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aU = eF
ax:
	if aU == 0 {
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < er {
		goto c
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = es
	if es != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bl == 0 {
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < et {
		goto l
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eu
	if eu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ev {
		goto m
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ew
	if ew != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
m:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn == 0 {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ex {
		goto n
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ey
	if ey != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
n:
	ez = m.G1
	Fn5720(m, ez+4040, 223, ez+1906)
	a = m.M
	aV = 0
i:
	m.G0 = b + 112
	return aV
o:
	eq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bI)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq + 4062
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gt
	gu = m.G16
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, eq+97391, b+48)
	a = m.M
	aU = h
	goto ax
b:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bh == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ei {
		goto p
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ej
	if ej != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bi == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj == 0 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < em {
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = en
	if en != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk == 0 {
		aV = v
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		aV = v
		goto i
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		aV = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aV = v
	goto i
j:
	if ab == 0 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if af == 0 {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ea {
		goto t
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eb
	if eb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ec {
		goto u
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ed
	if ed != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if ag == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef
	if ef != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ae == 0 {
		v = ac
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eg {
		v = ac
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eh
	if eh != 0 {
		v = ac
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	v = ac
	goto b
w:
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d6 {
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aS
		ag = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d7
	if d7 != 0 {
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aS
		ag = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aS
	ag = aT
	goto j
d:
	d5 = m.G1
	Fn5720(m, d5+4040, as, d5+1906)
	a = m.M
	bH = 0
	if Y == bH {
		ab = V
		ac = bH
		ad = W
		ae = X
		af = Z
		ag = aa
		goto j
	}
	aN = V
	aO = bH
	aP = W
	aQ = X
	aR = Y
	aS = Z
	aT = aa
	goto w
F:
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	V = dX
	W = dZ
	X = d0
	as = d1
	Y = d2
	Z = d3
	aa = d4
	goto d
g:
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dV {
		V = N
		W = P
		X = Q
		as = R
		Y = S
		Z = T
		aa = U
		goto d
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dW
	if dW != 0 {
		V = N
		W = P
		X = Q
		as = R
		Y = S
		Z = T
		aa = U
		goto d
	}
	dX = N
	dY = O
	dZ = P
	d0 = Q
	d1 = R
	d2 = S
	d3 = T
	d4 = U
	goto F
h:
	dU = m.G1
	Fn5720(m, dU+4040, aM, dU+1906)
	a = m.M
	v = 0
	goto b
G:
	if bQ != 0 {
		goto ay
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		v = bR
		goto b
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	v = bT
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW + 4062
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW + 29282
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aW+107279, b+16)
	a = m.M
	goto c
az:
	bP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bP {
		bQ = bP
		goto G
	}
	aM = 232
	goto h
D:
	if l2 != 0 {
		goto E
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq + 4062
	eM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, bq+97391, b)
	a = m.M
	goto c
aw:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bJ != 0 {
		bM = bJ
		goto aA
	}
	eG = m.G26
	bK = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < bK {
		goto aB
	}
	eH = m.G26
	*(*int32)(unsafe.Add(a, uint32(eH))) = bK + 1
aB:
	bL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	bM = bL
aA:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h == 0 {
		bI = b + 80
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bN == 0 {
		bI = b + 80 | 4
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bO == 0 {
		bI = b + 80 | 8
		goto o
	}
	eI = m.G26
	if h == eI {
		goto H
	}
	eJ = m.G14
	if h == eJ {
		goto H
	}
	eK = m.G5
	if h != eK {
		goto az
	}
H:
	eL = m.G26
	bQ = base.B2i32(h == eL)
	goto G
ay:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[30])))
	if eU == 0 {
		goto I
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[31])))
	ah = Fn5715(m, eW)
	a = m.M
	if ah == 0 {
		goto J
	}
	bU = m.Env.PyObject_IsInstance(m, h, ah)
	a = m.M
	if bU != -1 {
		goto aC
	}
	ai = 0
	N = ai
	O = ah
	P = ai
	Q = ai
	R = 234
	S = ai
	T = ai
	U = ai
	goto g
I:
	bY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[32])))
	br = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[33])))
	e0 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, br, e0)
	a = m.M
	if at == 0 {
		goto aD
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bZ {
		w = at
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bZ + 1
	w = at
K:
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e5 = m.G32
	if e4 == e5 {
		goto aE
	}
	y = 0
	b6 = b + 80 | 4
	b7 = -2147483648
	I = w
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	e6 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[34])))
	if J == 0 {
		goto aG
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b8 + 1
aH:
	i = m.Env.PyObject_Vectorcall(m, I, b6, b7, J)
	a = m.M
	if y == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	if i != 0 {
		goto aI
	}
	aM = 235
	goto h
J:
	aM = 234
	goto h
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	if bU != 0 {
		goto I
	}
	eX = m.G12
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bX = 0
	Fn5753(m, eY, bX, bX)
	a = m.M
	goto J
aD:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto O
	}
	e1 = m.G20
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, b0, e2)
	a = m.M
	if e3 != 0 {
		goto aJ
	}
	aM = 235
	goto h
O:
	b1 = Fn5723(m, br)
	a = m.M
	if b1 != 0 {
		w = b1
		goto K
	}
	aM = 235
	goto h
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	bs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b2 + 1
aK:
	b3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b3 + 1
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	y = bt
	b6 = b + 80
	b7 = 1
	I = bs
	goto aF
a:
	dT = m.G1
	Fn5720(m, dT+4040, l, dT+1906)
	a = m.M
	aN = k
	aO = 0
	aP = n
	aQ = o
	aR = i
	aS = p
	aT = q
	goto w
Q:
	bg = 0
	k = bg
	l = 241
	n = bg
	o = dS
	p = bg
	q = bg
	goto a
R:
	dS = 0
	goto Q
e:
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		V = A
		W = C
		X = D
		as = E
		Y = F
		Z = G
		aa = H
		goto d
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dR
	if dR != 0 {
		V = A
		W = C
		X = D
		as = E
		Y = F
		Z = G
		aa = H
		goto d
	}
	dX = A
	dY = B
	dZ = C
	d0 = D
	d1 = E
	d2 = F
	d3 = G
	d4 = H
	goto F
S:
	aL = 0
	A = aL
	B = r
	C = aL
	D = aL
	E = 241
	F = i
	G = aL
	H = aL
	goto e
T:
	dP = 0
	k = c
	l = 243
	n = dP
	o = dO
	p = f
	q = dP
	goto a
y:
	k = c
	l = 249
	n = d
	o = g
	p = f
	q = e
	goto a
U:
	N = c
	O = L
	P = d
	Q = g
	R = 252
	S = i
	T = f
	U = e
	goto g
V:
	k = c
	l = 253
	n = d
	o = g
	p = f
	q = e
	goto a
W:
	aN = c
	aO = e
	aP = d
	aQ = g
	aR = i
	aS = f
	aT = e
	goto w
k:
	if aE == 0 {
		V = aD
		W = aF
		X = aG
		as = aH
		Y = aI
		Z = aJ
		aa = aK
		goto d
	}
	A = aD
	B = aE
	C = aF
	D = aG
	E = aH
	F = aI
	G = aJ
	H = aK
	goto e
X:
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dM {
		aD = a7
		aE = a8
		aF = a9
		aG = ba
		aH = bb
		aI = bc
		aJ = bd
		aK = be
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dN
	if dN != 0 {
		aD = a7
		aE = a8
		aF = a9
		aG = ba
		aH = bb
		aI = bc
		aJ = bd
		aK = be
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aD = a7
	aE = a8
	aF = a9
	aG = ba
	aH = bb
	aI = bc
	aJ = bd
	aK = be
	goto k
z:
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto Y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Y:
	if a6 == 0 {
		aD = aY
		aE = aZ
		aF = a0
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		aK = a5
		goto k
	}
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto X
Z:
	if cO == 0 {
		goto aa
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[35])))
	fD = m.Env.PyDict_SetItem(m, e, fC, d)
	a = m.M
	if 0 <= fD {
		goto aa
	}
	k = c
	l = 246
	n = d
	o = 0
	p = f
	q = e
	goto a
aG:
	cN = 235
	j = 0
	if y == j {
		a7 = j
		a8 = j
		a9 = j
		ba = j
		bb = cN
		bc = j
		bd = j
		be = j
		bf = I
		goto X
	}
	aY = j
	aC = y
	aZ = j
	a0 = j
	a1 = j
	a2 = cN
	a3 = j
	a4 = j
	a5 = j
	a6 = I
	goto z
aI:
	cf = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[32])))
	bu = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[36])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bu, e8)
	a = m.M
	if au == 0 {
		goto aM
	}
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cg {
		r = au
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg + 1
	r = au
ab:
	cj = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[32])))
	bv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[37])))
	fd = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bv, fd)
	a = m.M
	if av == 0 {
		goto aN
	}
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ck {
		K = av
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ck + 1
	K = av
ac:
	fh = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[38])))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if co == 0 {
		goto aO
	}
	fj = m.T0[co].(func(*base.Module, int32, int32) int32)(m, h, cn)
	a = m.M
	aj = fj
aP:
	if aj != 0 {
		goto aQ
	}
	ak = 0
	aY = ak
	aC = K
	aZ = r
	a0 = ak
	a1 = ak
	a2 = 241
	a3 = i
	a4 = ak
	a5 = ak
	a6 = ak
	goto z
aM:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto aR
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, ch, fa)
	a = m.M
	if fb == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	ci = Fn5723(m, bu)
	a = m.M
	if ci == 0 {
		goto R
	}
	r = ci
	goto ab
aN:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aS
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cl, ff)
	a = m.M
	if fg == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cm = Fn5723(m, bv)
	a = m.M
	if cm == 0 {
		goto S
	}
	K = cm
	goto ac
aO:
	fk = m.Env.PyObject_GetAttr(m, h, cn)
	a = m.M
	aj = fk
	goto aP
aQ:
	fl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fm = m.G32
	if fl == fm {
		goto aT
	}
	ct = b + 84
	aw = r
	al = 0
	cu = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	c = Fn5718(m, aw, ct, cu)
	a = m.M
	if al == 0 {
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cw
	if cw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	aX = 0
	if c == aX {
		dS = aX
		goto Q
	}
	fn = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[39])))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cE == 0 {
		goto aV
	}
	fp = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	f = fp
aW:
	if f != 0 {
		goto aX
	}
	by = 0
	k = c
	l = 242
	n = by
	o = aX
	p = by
	q = by
	goto a
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cp {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cp + 1
aY:
	cq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cq + 1
aZ:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	ct = b + 80
	aw = bw
	al = bx
	cu = 3
	goto aU
aV:
	fq = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	f = fq
	goto aW
aX:
	fr = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[38])))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cG == 0 {
		goto a0
	}
	ft = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, h, cF)
	a = m.M
	s = ft
a1:
	if s == 0 {
		dO = aX
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cH + 1
a2:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	d = m.Env.PyObject_VectorcallMethod(m, fw, b+80, int32(-2147483647), ax)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto B
	}
	bz = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		cK = bz
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ
a3:
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if d == 0 {
		dO = ax
		goto T
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto a4
	}
	k = c
	l = 244
	n = d
	o = ax
	p = f
	q = 0
	goto a
a0:
	fu = m.Env.PyObject_GetAttr(m, h, cF)
	a = m.M
	s = fu
	goto a1
a4:
	fx = m.G26
	if d == fx {
		goto ah
	}
	fy = m.G14
	if d == fy {
		goto ah
	}
	fz = m.G5
	if d != fz {
		goto a5
	}
ah:
	fA = m.G26
	cO = base.B2i32(d == fA)
	goto Z
a5:
	cM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cM {
		cO = cM
		goto Z
	}
	k = c
	l = 245
	n = d
	o = 0
	p = f
	q = e
	goto a
aa:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		k = c
		l = 247
		n = d
		o = ax
		p = f
		q = e
		goto a
	}
	cP = 0
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[41])))
	fG = m.Env.PyDict_SetItem(m, g, fF, i)
	a = m.M
	if !(cP <= fG) {
		N = c
		O = g
		P = d
		Q = cP
		R = 247
		S = i
		T = f
		U = e
		goto g
	}
	fH = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[42])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cR == 0 {
		goto a6
	}
	fJ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	t = fJ
a7:
	if t != 0 {
		goto a8
	}
	k = c
	l = 248
	n = d
	o = g
	p = f
	q = e
	goto a
a6:
	fK = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	t = fK
	goto a7
a8:
	fL = m.G26
	if t == fL {
		goto ai
	}
	fM = m.G14
	if t == fM {
		goto ai
	}
	fN = m.G5
	if t != fN {
		goto a9
	}
ai:
	fO = m.G26
	cT = base.B2i32(t == fO)
ba:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	if cT == 0 {
		goto bb
	}
	cW = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[32])))
	bA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[43])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bA, fQ)
	a = m.M
	if ay == 0 {
		goto bc
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		u = ay
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cX + 1
	u = ay
ak:
	fU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[42])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c1 == 0 {
		goto bd
	}
	fW = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	am = fW
be:
	if am != 0 {
		goto bf
	}
	A = c
	B = u
	C = d
	D = g
	E = 250
	F = i
	G = f
	H = e
	goto e
a9:
	cS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cS {
		cT = cS
		goto ba
	}
	N = c
	O = t
	P = d
	Q = g
	R = 248
	S = i
	T = f
	U = e
	goto g
f:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto bg
	}
	k = c
	l = 254
	n = d
	o = g
	p = f
	q = e
	goto a
al:
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	goto f
bb:
	f3 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[44])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if dh == 0 {
		goto bh
	}
	f5 = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	L = f5
bi:
	if L != 0 {
		goto bj
	}
	k = c
	l = 252
	n = d
	o = g
	p = f
	q = e
	goto a
bc:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bk
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cY, fS)
	a = m.M
	if fT == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cZ = Fn5723(m, bA)
	a = m.M
	if cZ == 0 {
		goto y
	}
	u = cZ
	goto ak
bd:
	fX = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	am = fX
	goto be
bf:
	fY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fZ = m.G32
	if fY == fZ {
		goto bl
	}
	az = u
	an = 0
	c6 = -2147483647
	c7 = b + 84
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = Fn5718(m, az, c7, c6)
	a = m.M
	if an == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	if ao == 0 {
		goto y
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[45])))
	f2 = m.Env.PyDict_SetItem(m, g, f1, ao)
	a = m.M
	if 0 <= f2 {
		goto bn
	}
	N = c
	O = ao
	P = d
	Q = g
	R = 249
	S = i
	T = f
	U = e
	goto g
bl:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c2 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c2 + 1
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = c3 + 1
bp:
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto ao
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	az = bB
	an = bC
	c6 = 2
	c7 = b + 80
	goto bm
bn:
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df == 0 {
		dF = ao
		goto al
	}
	goto f
bh:
	f6 = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	L = f6
	goto bi
bj:
	di = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[32])))
	bD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[46])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bD, f8)
	a = m.M
	if aA == 0 {
		goto bq
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dj {
		ap = aA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dj + 1
	ap = aA
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	if L == ap {
		goto f
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[43])))
	x = Fn5715(m, gd)
	a = m.M
	if x == 0 {
		goto V
	}
	ge = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[44])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dr == 0 {
		goto br
	}
	gg = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, dq)
	a = m.M
	aq = gg
bs:
	if aq != 0 {
		goto bt
	}
	ds = 0
	aY = c
	aC = x
	aZ = ds
	a0 = d
	a1 = g
	a2 = 253
	a3 = i
	a4 = f
	a5 = e
	a6 = ds
	goto z
bq:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bu
	}
	f9 = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, dk, ga)
	a = m.M
	if gb == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dl = Fn5723(m, bD)
	a = m.M
	if dl == 0 {
		goto U
	}
	ap = dl
	goto ap
br:
	gh = m.Env.PyObject_GetAttr(m, c, dq)
	a = m.M
	aq = gh
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gj = m.G32
	if gi == gj {
		goto bv
	}
	aB = x
	bG = 0
	dx = -2147483647
	dy = b + 84
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = Fn5718(m, aB, dy, dx)
	a = m.M
	Fn5701(m, bG)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto as
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		goto at
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC
	if dC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	if ar == 0 {
		goto V
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[44])))
	gm = m.Env.PyDict_SetItem(m, g, gl, ar)
	a = m.M
	if 0 <= gm {
		goto bx
	}
	A = c
	B = ar
	C = d
	D = g
	E = 253
	F = i
	G = f
	H = e
	goto e
bv:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dt {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dt + 1
by:
	du = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < du {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = du + 1
bz:
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	aB = bE
	bG = bF
	dx = 2
	dy = b + 80
	goto bw
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto f
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto f
	}
	dF = ar
	goto al
bg:
	dG = 254
	gn = m.Env.PyDict_SetItem(m, z, f, g)
	a = m.M
	if !(0 <= gn) {
		A = c
		B = z
		C = d
		D = g
		E = dG
		F = i
		G = f
		H = e
		goto e
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[47])))
	gr = m.Env.PyDict_SetItem(m, e, gq, z)
	a = m.M
	if !(0 <= gr) {
		A = c
		B = z
		C = d
		D = g
		E = dG
		F = i
		G = f
		H = e
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ + 1
	goto W
}
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, co, b, cp, c, y, z, ax, A, ay, cq, cr, cs, ct, az, cu int32
	var cv, cw, B, aA, cx, cy, aB, cz, cA, cB, C, aC, cC, D, aD, cD int32
	var E, aE, cE, F, aF, cF, G, aG, cG, H, aH, cH, cI, aI, cJ, cK int32
	var cL, cM, aJ, cN, cO, cP, cQ, aK, cR, cS, cT, cU, aL, cV, cW, cX int32
	var cY, aM, cZ, c0, c1, c2, aN, c3, c4, c5, c6, aO, c7, c8, c9, da int32
	var aP, db, dc, dd, I, aQ, de, J, aR, df, K, aS, dg, L, aT, dh int32
	var N, aU, di, O, aV, dj, P, aW, dk, Q, aX, dl, R, aY, dm, S int32
	var aZ, dn, T, a0, do, dp, a1, dq, dr, ds, U, a2, dt, du, a3, dv int32
	var dw, a4, l, a5, V, dx, n, dy, dz, dA, o, a6, a7, W, a8, dB int32
	var a9, dC, ba, dD, dE, dF, X, bb, dG, dH, bc, dI, dJ, dK, Y, bd int32
	var dL, Z, be, dM, aa, bf, dN, ab, bg, dO, ac, bh, dP, ad, bi, dQ int32
	var dR, bj, dS, dT, dU, dV, bk, dW, dX, dY, dZ, bl, d0, d1, d2, d3 int32
	var bm, d4, d5, d6, d7, bn, d8, d9, ea, eb, bo, ec, ed, ee, ef, bp int32
	var eg, eh, ei, ej, bq, ek, el, em, ae, br, en, af, bs, eo, ag, bt int32
	var ep, ah, bu, eq, ai, bv, er, aj, bw, es, ak, bx, et, al, by, eu int32
	var am, bz, ev, an, bA, ew, ao, bB, ex, ey, bC, ez, eA, eB, ap, bD int32
	var eC, eD, bE, eE, eF, bF, p, bG, q, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, bH, g, fb, fc, fd, fe, ff, fg int32
	var j, fh, bI, bJ, bK, fi, fj, fk, aq, r, bL, bM, bN, bO, fl, bP int32
	var fm, bQ, fn, fo, f, s, fp, bR, fq, bS, fr, fs, bT, t, bU, h int32
	var ft, fu, fv, bV, bW, bX, u, ar, fw, fx, fy, bY, bZ, fz, fA, d int32
	var b0, b1, k, as, b2, at, fB, i, b3, fC, fD, v, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, au, cg, ch, ci, e, cj, av, aw int32
	var w, ck, cl, cm, cn int32
	_, _, _ = dA, fh, fk
	x = 0
	co = m.G0
	b = co - 352
	m.G0 = b
	base.MemoryFill(m, b+208, x, int32(132))
	cp = m.G1
	base.MemoryCopy(m, b+64, cp+801440, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 87756
	fh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto u
	}
	bI = j + 7868
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto w
	}
	bJ = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto y
	}
	bK = j + 29282
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, j+107279, b)
	a = m.M
c:
	aq = 0
A:
	r = *(*int32)(unsafe.Add(a, uint32(b+208+aq)))
	if r == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bN = aq + 4
	if bN != 132 {
		aq = bN
		goto A
	}
	bO = m.G1
	Fn5981(m, bO+86418, 146, bO+1665)
	a = m.M
	cn = 0
B:
	m.G0 = b + 352
	return cn
e:
	aw = 0
C:
	w = *(*int32)(unsafe.Add(a, uint32(b+208+aw)))
	if w == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	cm = aw + 4
	if cm != 132 {
		aw = cm
		goto C
	}
	cn = av
	goto B
a:
	cj = m.G1
	Fn5981(m, cj+86418, e, cj+1665)
	a = m.M
	av = 0
	goto e
j:
	fl = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[49])))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bQ == 0 {
		goto D
	}
	fn = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	f = fn
E:
	s = 196
	if f == 0 {
		e = s
		goto a
	}
	fp = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[49])))
	fq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if bS == 0 {
		goto F
	}
	fr = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, g, bR, f)
	a = m.M
	bT = fr
G:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if bT < 0 {
		goto H
	}
	if 1073741823 < t {
		goto k
	}
	bU = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto I
	}
	ft = m.G1
	fu = m.G6
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+53379)
	a = m.M
	e = 197
	goto a
b:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	g = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fb = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[48])))
	if fb == 0 {
		goto j
	}
	fc = m.G62
	if bH == fc {
		goto j
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[50])))
	ff = m.G12
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	Fn6063(m, fg, fe)
	a = m.M
	e = 195
	goto a
g:
	switch l2 + -1 {
	case 0:
		a7 = x
		goto l
	case 1:
		goto J
	default:
		goto t
	}
h:
	cq = m.G1
	cr = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, y, cq+87756)
	a = m.M
	if cr < 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cs != 0 {
		goto K
	}
	ct = m.G62
	az = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < az {
		goto L
	}
	cu = m.G62
	*(*int32)(unsafe.Add(a, uint32(cu))) = az + 1
L:
	cv = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
K:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cw != 0 {
		goto M
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
M:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cx != 0 {
		goto O
	}
	cy = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aB {
		goto P
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aB + 1
P:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cA
O:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cB != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = C
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cC != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = D
S:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cD != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = E
U:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cE != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = F
W:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aG + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = G
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = H
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cH != 0 {
		goto ac
	}
	cI = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aI {
		goto ad
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI + 1
ad:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cK
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cL != 0 {
		goto ae
	}
	cM = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aJ {
		goto af
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aJ + 1
af:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cO
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cP != 0 {
		goto ag
	}
	cQ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aK {
		goto ah
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aK + 1
ah:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cS
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cT != 0 {
		goto ai
	}
	cU = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aL {
		goto aj
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aL + 1
aj:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cW
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cX != 0 {
		goto ak
	}
	cY = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aM {
		goto al
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aM + 1
al:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c0
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if c1 != 0 {
		goto am
	}
	c2 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aN {
		goto an
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aN + 1
an:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c4
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if c5 != 0 {
		goto ao
	}
	c6 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aO {
		goto ap
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aO + 1
ap:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c8
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if c9 != 0 {
		goto aq
	}
	da = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aP {
		goto ar
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aP + 1
ar:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dc
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dd != 0 {
		goto as
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = I
as:
	de = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if de != 0 {
		goto au
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = J
au:
	df = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if df != 0 {
		goto aw
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = K
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dg != 0 {
		goto ay
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = L
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dh != 0 {
		goto aA
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N
aA:
	di = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if di != 0 {
		goto aC
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = O
aC:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dj != 0 {
		goto aE
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = P
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dk != 0 {
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = Q
aG:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dl != 0 {
		goto aI
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = R
aI:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dm != 0 {
		goto aK
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = S
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dn != 0 {
		goto aM
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = T
aM:
	do = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if do != 0 {
		goto aO
	}
	dp = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a1 {
		goto aP
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a1 + 1
aP:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dr
aO:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ds != 0 {
		goto aQ
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = U
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dt != 0 {
		goto aS
	}
	du = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a3 {
		goto aT
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = a3 + 1
aT:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dw
aS:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if a4 != 0 {
		V = a4
		goto aU
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l
	V = l
aU:
	if l2 != 0 {
		q = V
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dx != 0 {
		q = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	dy = m.G16
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, n+107279, b+32)
	a = m.M
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	goto h
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	goto i
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		a9 = a7
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a8 + 1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a9 = dB
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = W
	if a9 != 0 {
		goto aZ
	}
	dC = m.G62
	ba = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ba {
		goto a0
	}
	dD = m.G62
	*(*int32)(unsafe.Add(a, uint32(dD))) = ba + 1
a0:
	dE = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dE
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dF != 0 {
		goto a1
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bb + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = X
a1:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dG != 0 {
		goto a3
	}
	dH = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bc {
		goto a4
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bc + 1
a4:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dJ
a3:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dK != 0 {
		goto a5
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Y
a5:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dL != 0 {
		goto a7
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = be + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
a7:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dM != 0 {
		goto a9
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa
a9:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dN != 0 {
		goto bb
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bg {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bg + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
bb:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dO != 0 {
		goto bd
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ac
bd:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dP != 0 {
		goto bf
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ad
bf:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dQ != 0 {
		goto bh
	}
	dR = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bj {
		goto bi
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = bj + 1
bi:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dT
bh:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dU != 0 {
		goto bj
	}
	dV = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bk {
		goto bk
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bk + 1
bk:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dX
bj:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dY != 0 {
		goto bl
	}
	dZ = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bl {
		goto bm
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bl + 1
bm:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
bl:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if d2 != 0 {
		goto bn
	}
	d3 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bm {
		goto bo
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bm + 1
bo:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d5
bn:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d6 != 0 {
		goto bp
	}
	d7 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bn {
		goto bq
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bn + 1
bq:
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
bp:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ea != 0 {
		goto br
	}
	eb = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bo {
		goto bs
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bo + 1
bs:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ed
br:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ee != 0 {
		goto bt
	}
	ef = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bp {
		goto bu
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bp + 1
bu:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
bt:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ei != 0 {
		goto bv
	}
	ej = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < bq {
		goto bw
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = bq + 1
bw:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = el
bv:
	em = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if em != 0 {
		goto bx
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ae
bx:
	en = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if en != 0 {
		goto bz
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = af
bz:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eo != 0 {
		goto bB
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ag
bB:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ep != 0 {
		goto bD
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ah
bD:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if eq != 0 {
		goto bF
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ai
bF:
	er = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if er != 0 {
		goto bH
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aj
bH:
	es = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if es != 0 {
		goto bJ
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ak
bJ:
	et = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if et != 0 {
		goto bL
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < by {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = al
bL:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if eu != 0 {
		goto bN
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bz {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bz + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = am
bN:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ev != 0 {
		goto bP
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bA {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bA + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = an
bP:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ew != 0 {
		goto bR
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ao
bR:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ex != 0 {
		goto bT
	}
	ey = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bC {
		goto bU
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bC + 1
bU:
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eA
bT:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if eB != 0 {
		goto bV
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bD {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ap
bV:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if eC != 0 {
		goto bX
	}
	eD = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bE {
		goto bY
	}
	eE = m.G26
	*(*int32)(unsafe.Add(a, uint32(eE))) = bE + 1
bY:
	eF = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eF
bX:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bF != 0 {
		q = bF
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bG + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	q = p
	goto b
J:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	a7 = o
	goto l
u:
	bI = j + 8549
	goto v
w:
	bJ = 1
	goto x
y:
	bK = j + 107899
	goto z
D:
	fo = m.Env.PyObject_GetAttr(m, g, bP)
	a = m.M
	f = fo
	goto E
F:
	fs = m.Env.PyObject_SetAttr(m, g, bR, f)
	a = m.M
	bT = fs
	goto G
b1:
	if 1073741823 < at {
		e = k
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		ch = au
		goto b2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		e = k
		goto a
	}
	ch = cg
b2:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = k
	goto a
H:
	if 1073741823 < t {
		e = s
		goto a
	}
	cf = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = s
	goto a
I:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bW = b + 68
	bX = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[51])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[52])))
	if ar != fw {
		goto b4
	}
	bY = 24
b5:
	bZ = *(*int32)(unsafe.Add(a, uint32(u+bY)))
	if bZ == 0 {
		goto m
	}
	fz = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, bW, -2147483646, 0)
	a = m.M
	d = fz
b6:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	k = 197
	if d == 0 {
		e = k
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		at = as
		goto b7
	}
	b2 = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	at = b2
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[53])))
	if i == 0 {
		goto b1
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
b8:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[54])))
	v = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483647), i)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if v == 0 {
		e = k
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		av = cc
		goto e
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd + 1
	av = ce
	goto e
m:
	fA = m.Env.PyObject_VectorcallDict(m, u, bW, int32(-2147483646), int32(0))
	a = m.M
	d = fA
	goto b6
b4:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+85)))
	if fx&8 == 0 {
		goto m
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	bY = fy
	goto b5
}
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, ez, b, eA, bj, bk, bU, bl, eB, eC, I, aS, eD, eE, eF, aT int32
	var bV, Y, Z, eG, eH, aU, i, bm, aV, eI, eJ, eK, bW, bX, bY, eL int32
	var bn, eM, an, bZ, b0, eN, eO, eP, b1, J, aW, b2, b3, b4, b5, eQ int32
	var bo, eR, ao, b6, b7, eS, eT, eU, b8, j, b9, ca, cb, cc, eV, eW int32
	var eX, eY, ap, cd, ce, aq, ar, eZ, bp, K, e0, cf, bq, cg, br, ch int32
	var e1, L, f, g, e, bs, ci, cj, e2, bt, e3, as, ck, cl, e4, e5 int32
	var e6, bu, bv, N, e7, cm, e8, cn, e9, fa, k, co, cp, cq, cr, cs int32
	var fb, fc, aa, at, ct, cu, bw, bx, cv, cw, aX, x, aY, O, cx, c int32
	var cy, cz, cA, cB, au, av, fd, fe, ff, cC, fg, fh, fi, cD, cE, fj int32
	var by, fk, aw, cF, cG, fl, fm, fn, cH, l, fo, cI, fp, cJ, fq, fr int32
	var n, aZ, cK, fs, ft, ab, ac, cL, cM, bz, bA, cN, cO, y, a0, a1 int32
	var P, cP, ad, cQ, cR, cS, cT, cU, cV, cW, cX, d, cY, cZ, ax, fu int32
	var fv, fw, c0, fx, fy, fz, bB, bC, c1, fA, fB, fC, fD, bD, c2, c3 int32
	var fE, ae, c4, c5, ay, z, c6, c7, az, fF, fG, fH, A, c8, c9, da int32
	var db, dc, dd, aA, aB, bE, bF, bG, af, ag, ah, ai, a2, de, df, o int32
	var p, q, Q, dg, a3, dh, di, dj, a4, dk, dl, dm, dn, fI, R, B int32
	var fJ, do, fK, fL, fM, fN, fO, bH, dp, bI, dq, fP, dr, bJ, ds, fQ int32
	var fR, bK, a5, fS, bL, fT, aC, dt, du, fU, fV, fW, dv, r, fX, fY int32
	var aD, aE, dw, dx, bM, bN, dy, dz, a6, a7, S, C, bO, aF, dA, dB int32
	var dC, dD, dE, dF, a8, dG, dH, dI, a9, dJ, dK, dL, ba, dM, dN, dO int32
	var bb, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, D, h, E, F int32
	var d0, fZ, bP, f0, aG, d1, d2, f1, f2, f3, bQ, aH, f4, d3, d4, d5 int32
	var G, d6, bc, d7, d8, d9, ea, eb, ec, bd, be, ed, ee, aI, aJ, bR int32
	var s, t, u, v, w, bf, ef, eg, aj, ak, al, am, aK, bg, eh, ei int32
	var bh, ej, ek, el, bS, aL, aM, aN, aO, aP, em, en, T, U, H, V int32
	var W, X, eo, ep, eq, er, es, et, eu, ev, bi, ew, ex, ey, aQ, aR int32
	var f5 int64
	_, _ = eF, eK
	bT = 0
	ez = m.G0
	b = ez - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	eA = m.G1
	f5 = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f5
	if l3 == bT {
		goto U
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto a
	}
	if bj == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 5958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 107899
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aV+107279, b)
	a = m.M
a:
	ey = m.G1
	Fn6255(m, ey+5942, 324, ey+2714)
	a = m.M
	aQ = 0
	aR = b
h:
	m.G0 = aR + 80
	return aQ
i:
	if V == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eo {
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ep
	if ep != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if U == 0 {
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eq {
		goto o
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = er
	if er != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if bi == 0 {
		aQ = T
		aR = H
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ew {
		aQ = T
		aR = H
		goto h
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ex
	if ex != 0 {
		aQ = T
		aR = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aQ = T
	aR = H
	goto h
r:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		T = aL
		U = aM
		H = b
		V = aN
		W = aO
		X = aP
		goto i
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		T = aL
		U = aM
		H = b
		V = aN
		W = aO
		X = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	T = aL
	U = aM
	H = b
	V = aN
	W = aO
	X = aP
	goto i
c:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bg == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eh {
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ei
	if ei != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ek
	if ek != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
t:
	el = m.G1
	Fn6255(m, el+5942, aK, el+2714)
	a = m.M
	bS = 0
	if i == bS {
		T = bS
		U = aj
		H = b
		V = ak
		W = al
		X = am
		goto i
	}
	aL = bS
	aM = aj
	aN = ak
	aO = al
	aP = am
	goto r
aB:
	bY = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[56])))
	bn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[57])))
	eM = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, eL, bn, eM)
	a = m.M
	if an == 0 {
		goto aC
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bZ {
		J = an
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ + 1
	J = an
W:
	aW = 0
	b2 = m.Env.PySequence_Contains(m, J, i)
	a = m.M
	if aW <= b2 {
		goto aD
	}
	bd = J
	be = 328
aE:
	ed = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ed {
		aI = aW
		aJ = be
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee
	if ee != 0 {
		aI = aW
		aJ = be
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aI = aW
	aJ = be
j:
	bR = 0
	s = bR
	t = aI
	u = bR
	v = bR
	w = aJ
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bf == 0 {
		aj = s
		ak = t
		al = u
		am = v
		aK = w
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ef {
		aj = s
		ak = t
		al = u
		am = v
		aK = w
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eg
	if eg != 0 {
		aj = s
		ak = t
		al = u
		am = v
		aK = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aj = s
	ak = t
	al = u
	am = v
	aK = w
	goto c
aF:
	if I == 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto a
u:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[58])))
	aU = b + 60
	i = Fn6235(m, eH, aU, -2147483647, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	if i != 0 {
		goto aB
	}
	bm = 0
	aj = bm
	ak = bm
	al = bm
	am = Z
	aK = 326
	goto c
U:
	if l2 != 1 {
		goto aA
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bV {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bV + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	Y = aT
	goto u
V:
	bl = 0
	eB = m.G1
	eC = Fn6687(m, l3, l1+l2<<2, b+56, bl, b+52, l2, bj, eB+5958, bl)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eC < bl {
		goto aF
	}
	if l2 != 0 {
		Y = I
		goto u
	}
	if I != 0 {
		Y = I
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 5958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 107899
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, aS+107279, b+32)
	a = m.M
	goto a
az:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	goto V
X:
	aI = 0
	aJ = 328
	goto j
aC:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aI
	}
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, b0, eO)
	a = m.M
	if eP == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	b1 = Fn6258(m, bn)
	a = m.M
	if b1 == 0 {
		goto X
	}
	J = b1
	goto W
aD:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if b2 != 1 {
		goto aJ
	}
	b5 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[56])))
	bo = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	eR = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, bo, eR)
	a = m.M
	if ao == 0 {
		goto aK
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		j = ao
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b6 + 1
	j = ao
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+56))
	if cb == 0 {
		goto aa
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc == 0 {
		goto aa
	}
	eV = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, j, i)
	a = m.M
	ap = eV
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	if ap != 0 {
		goto aL
	}
	bd = j
	be = 329
	goto aE
ac:
	aI = 0
	aJ = 329
	goto j
aJ:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bp = eZ
aM:
	K = *(*int32)(unsafe.Add(a, uint32(bp)))
	if K == 0 {
		goto aN
	}
	e0 = m.G5
	if K != e0 {
		goto aO
	}
aN:
	cf = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cf != 0 {
		bp = cf
		goto aM
	}
	bq = 0
	L = bq
	f = bq
	g = bq
aP:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aQ
	}
	bs = 0
	o = bs
	p = bs
	q = bs
	Q = 332
ad:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dg
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == dg {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dh {
		goto v
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = di
	if di != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
v:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 == dj {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	fI = m.G20
	if dn == dm {
		G = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	B = *(*int32)(unsafe.Add(a, uint32(fI)))
	if R == B {
		goto x
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	do = *(*int32)(unsafe.Add(a, uint32(fJ)+84))
	if do&67108864 == 0 {
		goto aR
	}
	fK = Fn6732(m, R, B)
	a = m.M
	bK = fK
ae:
	if bK == 0 {
		G = Q
		goto e
	}
x:
	a5 = m.G1
	Fn6255(m, a5+5942, Q, a5+2714)
	a = m.M
	Fn6697(m, ar, b+72, b+76, b+68)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[56])))
	bL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[59])))
	fT = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bL, fT)
	a = m.M
	if aC == 0 {
		goto aS
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dt {
		r = aC
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dt + 1
	r = aC
af:
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fY = m.G32
	if fX == fY {
		goto aT
	}
	a6 = aU
	a7 = -2147483648
	S = r
	C = 0
y:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aF = Fn6235(m, S, a6, a7, bO)
	a = m.M
	if C == bO {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	dC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dC {
		goto ag
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dD
	if dD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if aF == 0 {
		goto A
	}
	if e == 0 {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 == 0 {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a9 == dI {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	ba = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba == dL {
		goto E
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dM {
		goto E
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dN
	if dN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
E:
	dO = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = L
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	if bb == dP {
		goto F
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dQ {
		goto F
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dR
	if dR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
F:
	if f == 0 {
		goto G
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto G
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dT
	if dT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if g != 0 {
		goto aU
	}
	D = o
	h = aF
	E = p
	F = q
b:
	d0 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[56])))
	bP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[57])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bP, f0)
	a = m.M
	if aG == 0 {
		goto aV
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	aH = aG
aX:
	f4 = m.Env.PyObject_SetItem(m, aH, i, h)
	a = m.M
	if f4 < 0 {
		goto H
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d3 {
		goto ah
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d4
	if d4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d5 + 1
aY:
	aL = h
	aM = D
	aN = h
	aO = E
	aP = F
	goto r
aK:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aZ
	}
	eS = m.G20
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, b7, eT)
	a = m.M
	if eU == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b8 = Fn6258(m, bo)
	a = m.M
	if b8 == 0 {
		goto ac
	}
	j = b8
	goto Z
aa:
	if ca == 0 {
		goto a0
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if eW != 0 {
		eX = Fn6259(m, j, i)
		a = m.M
		ap = eX
		goto ab
	}
a0:
	eY = Fn6260(m, j, i)
	a = m.M
	ap = eY
	goto ab
aL:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto ai
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	aL = ap
	aM = aq
	aN = aq
	aO = aq
	aP = aq
	goto r
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cg + 1
a1:
	br = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ch + 1
a2:
	e1 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	f = br
	g = e1
	goto aP
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = L
	if bc == 0 {
		goto I
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d7 {
		goto I
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d8
	if d8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if g == 0 {
		s = o
		t = e
		u = p
		v = q
		w = G
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eb {
		s = o
		t = e
		u = p
		v = q
		w = G
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ec
	if ec != 0 {
		s = o
		t = e
		u = p
		v = q
		w = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = o
	t = e
	u = p
	v = q
	w = G
	goto d
A:
	G = 341
	goto e
aj:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = dW
	h = dX
	E = dY
	F = dZ
	goto b
aQ:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	cj = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[56])))
	bt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[60])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bt, e3)
	a = m.M
	if as == ci {
		goto a3
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ck + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	N = as
a5:
	e7 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[61])))
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cn == 0 {
		goto a6
	}
	e9 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, N, cm)
	a = m.M
	k = e9
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	co = 334
	if k != 0 {
		goto a8
	}
	cp = co
a9:
	cq = 0
	bE = cq
	bF = cp
	bG = cq
ak:
	af = bE
	ag = bF
	ah = bG
	ai = 0
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a2 == 0 {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < de {
		goto K
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = df
	if df != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	o = ah
	p = af
	q = ai
	Q = ag
	goto ad
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cr {
		goto al
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cs
	if cs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fc = m.G32
	if fb == fc {
		goto ba
	}
	aX = -2147483647
	x = 0
	aY = aU
	O = k
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	cx = 0
	c = Fn6235(m, O, aY, aX, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if x == cx {
		goto M
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto M
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	if c == au {
		af = au
		ag = co
		ah = au
		ai = au
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av < 1073741824 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fd = m.G5
	if c != fd {
		goto N
	}
O:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	cE = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[56])))
	by = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[60])))
	fk = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fj, by, fk)
	a = m.M
	if aw == cD {
		goto bc
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		l = aw
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cF + 1
	l = aw
an:
	fo = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[62])))
	fp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cJ == 0 {
		goto bd
	}
	fq = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, l, cI)
	a = m.M
	n = fq
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto bf
	}
	if 1073741823 < aZ {
		goto ao
	}
	cK = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	if cK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	fs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ft = m.G32
	if fs == ft {
		goto bg
	}
	y = 0
	a0 = aU
	a1 = -2147483647
	P = n
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	cP = 0
	ad = Fn6235(m, P, a0, a1, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	if y == cP {
		goto Q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto Q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cT {
		goto ap
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cU
	if cU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ap:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = 336
	if ad == cV {
		aA = cS
		aB = cW
		goto g
	}
	cX = 0
	d = Fn6682(m, ad, 1, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if d != 0 {
		goto bh
	}
	af = 0
	ag = cW
	ah = c
	ai = cX
	goto f
a3:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aq
	}
	e4 = m.G20
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cl, e5)
	a = m.M
	if e6 != 0 {
		goto bi
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	bE = bu
	bF = 334
	bG = bu
	goto ak
aq:
	bv = Fn6258(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	if bv != 0 {
		N = bv
		goto a5
	}
	cp = 334
	goto a9
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
a6:
	fa = m.Env.PyObject_GetAttr(m, N, cm)
	a = m.M
	k = fa
	goto a7
ba:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ct {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ct + 1
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	bw = 2
	bx = b + 56
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		aX = bw
		x = at
		aY = bx
		O = aa
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		aX = bw
		x = at
		aY = bx
		O = aa
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aX = bw
	x = at
	aY = bx
	O = aa
	goto L
N:
	cC = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[63])))
	fi = m.Env.PyObject_SetItem(m, e, fh, c)
	a = m.M
	if cC <= fi {
		goto O
	}
	o = c
	p = 0
	q = cC
	Q = 335
	goto ad
bb:
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
	if av == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fe = m.G5
	if c == fe {
		goto O
	}
	goto N
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ff = m.G5
	if c == ff {
		goto O
	}
	goto N
g:
	bE = aA
	bF = aB
	bG = c
	goto ak
as:
	aA = 0
	aB = 336
	goto g
bc:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bl
	}
	fl = m.G20
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, cG, fm)
	a = m.M
	if fn == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cH = Fn6258(m, by)
	a = m.M
	if cH == 0 {
		goto as
	}
	l = cH
	goto an
bd:
	fr = m.Env.PyObject_GetAttr(m, l, cI)
	a = m.M
	n = fr
	goto be
k:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[64])))
	fC = m.Env.PyObject_GetOptionalAttr(m, Y, fB, b+56)
	a = m.M
	if fC != 0 {
		goto bm
	}
	fD = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741824 <= bD {
		goto bn
	}
	c2 = m.G5
	c3 = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	if bD != 1073741823 {
		ay = c3
		z = c2
		goto at
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fE = m.G5
	A = fE
l:
	if f == 0 {
		goto R
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c8 {
		goto R
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	if c9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if L == 0 {
		goto S
	}
	da = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < da {
		goto S
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = db
	if db != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	if g == 0 {
		D = c
		h = e
		E = d
		F = A
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		D = c
		h = e
		E = d
		F = A
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd == 0 {
		dW = c
		dX = e
		dY = d
		dZ = A
		goto aj
	}
	D = c
	h = e
	E = d
	F = A
	goto b
bf:
	bB = 336
	bC = 0
	if 1073741823 < aZ {
		aA = bC
		aB = bB
		goto g
	}
	c1 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		aA = bC
		aB = bB
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aA = bC
	aB = bB
	goto g
bg:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL + 1
bo:
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cM {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bz = 2
	bA = b + 56
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		y = ab
		a0 = bA
		a1 = bz
		P = ac
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		y = ab
		a0 = bA
		a1 = bz
		P = ac
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = ab
	a0 = bA
	a1 = bz
	P = ac
	goto P
bh:
	cY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax < 1073741824 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fu = m.G5
	if d == fu {
		goto k
	}
av:
	c0 = 0
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[65])))
	fz = m.Env.PyObject_SetItem(m, e, fy, d)
	a = m.M
	if c0 <= fz {
		goto k
	}
	af = d
	ag = 337
	ah = c
	ai = c0
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
	if ax == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fv = m.G5
	if d == fv {
		goto k
	}
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fw = m.G5
	if d == fw {
		goto k
	}
	goto av
br:
	af = d
	ag = 339
	ah = c
	ai = az
	goto f
T:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[66])))
	fH = m.Env.PyObject_SetItem(m, e, fG, az)
	a = m.M
	if fH < 0 {
		goto br
	}
	A = az
	goto l
at:
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
	if 1073741822 < ay {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c6 = m.G5
	if z != c6 {
		az = z
		goto T
	}
	A = c6
	goto l
bm:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae == 0 {
		af = d
		ag = 338
		ah = c
		ai = 0
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if c4 < 1073741824 {
		ay = c4
		z = ae
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c5 = m.G5
	if ae != c5 {
		az = ae
		goto T
	}
	A = c5
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c7 = m.G5
	if z == c7 {
		A = c7
		goto l
	}
	az = z
	goto T
aR:
	fL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto m
	}
	if -1 < do {
		goto m
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if fN&1073741824 == 0 {
		goto m
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if fO&64 == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if bH == 0 {
		goto bs
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if dp < 1 {
		G = Q
		goto e
	}
	bI = bH + 16
	dq = dp
bt:
	fP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fP == B {
		goto x
	}
	dr = dq + -1
	if dr == 0 {
		G = Q
		goto e
	}
	bI = bI + 4
	dq = dr
	goto bt
m:
	fR = m.Env.PyErr_GivenExceptionMatches(m, R, B)
	a = m.M
	bK = fR
	goto ae
bs:
	bJ = R
bu:
	if bJ == 0 {
		goto bv
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if ds != B {
		bJ = ds
		goto bu
	}
	goto x
bv:
	fQ = m.G23
	bK = base.B2i32(B == fQ)
	goto ae
aS:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bw
	}
	fU = m.G20
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, du, fV)
	a = m.M
	if fW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dv = Fn6258(m, bL)
	a = m.M
	if dv == 0 {
		goto A
	}
	r = dv
	goto af
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dw + 1
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dx + 1
by:
	bM = 1
	bN = b + 56
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		a6 = bN
		a7 = bM
		S = aD
		C = aE
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		a6 = bN
		a7 = bM
		S = aD
		C = aE
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	a6 = bN
	a7 = bM
	S = aD
	C = aE
	goto y
aU:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(dU <= 1073741823) {
		D = o
		h = aF
		E = p
		F = q
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		D = o
		h = aF
		E = p
		F = q
		goto b
	}
	dW = o
	dX = aF
	dY = p
	dZ = q
	goto aj
H:
	s = D
	t = h
	u = E
	v = F
	w = 343
	goto d
aV:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto ay
	}
	f1 = m.G20
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, d2, f2)
	a = m.M
	if f3 != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto H
ay:
	bQ = Fn6258(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	if bQ == 0 {
		goto H
	}
	aH = bQ
	goto aX
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
}
func Fn6743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bk, ev, b, d, ew, ex, bl, ey, ez, eA, aa, eB, eC, eD, eE, bm int32
	var bn, bo, ab, eF, eG, eH, eI, bp, bq, eJ, aN, eK, ac, br, bs, eL int32
	var eM, eN, bt, q, eO, eP, aO, aP, bu, bv, bw, bx, O, ad, by, bz int32
	var eQ, bA, bB, bC, bD, bE, bF, az, bG, bH, bI, t, bJ, P, aQ, eR int32
	var bK, eS, D, bL, eT, eU, f, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, eV, eW, bX, bY, aA, bZ, eX, b0, aR, b1, b2, ae, eY, eZ int32
	var e0, e1, b3, b4, b5, e2, e3, e4, aB, b6, aS, b7, b8, aT, b9, af int32
	var ag, ca, cb, h, cc, cd, e5, aU, u, ah, ce, e6, e7, cf, cg, ch int32
	var e8, aV, e9, ai, ci, cj, fa, fb, fc, ck, j, fd, cl, aW, fe, cm int32
	var ff, fg, v, cn, Q, co, fh, fi, aX, aY, cp, cq, cr, cs, R, ct int32
	var E, cu, fj, cv, fk, F, cw, aj, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, aC, cH, cI, cJ, cK, cL, cM, cN, aD, cO, cP, fl, e, cQ int32
	var fm, fn, cR, cS, aE, cT, fo, cU, aZ, cV, cW, ak, fp, fq, fr, fs int32
	var cX, cY, cZ, ft, fu, fv, aF, c0, a0, c1, c2, a1, c3, al, am, c4 int32
	var c5, i, c6, c7, fw, a2, w, an, fx, fy, c8, c9, aG, aH, aI, r int32
	var g, fz, fA, fB, fC, da, db, ao, fD, fE, fF, fG, dc, ap, fH, fI int32
	var fJ, fK, dd, de, aq, fL, aJ, fM, df, fN, fO, a3, fP, dg, fQ, fR int32
	var a4, ar, dh, fS, x, fT, fU, a5, a6, di, dj, dk, dl, dm, S, dn int32
	var G, fV, fW, fX, fY, fZ, f0, H, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, aK, dz, dA, dB, a7, dC, f1, dD, f2, f3, y, f4, f5 int32
	var a8, a9, dE, dF, dG, dH, as, dI, ba, dJ, dK, s, dL, dM, at, T int32
	var aL, f6, f7, z, f8, f9, bb, bc, dN, dO, dP, dQ, dR, dS, aM, U int32
	var ga, gb, gc, gd, I, dT, au, dU, dV, dW, dX, dY, dZ, d0, bd, d1 int32
	var d2, d3, d4, d5, d6, d7, ge, d8, d9, gf, gg, gh, ea, eb, ec, ed int32
	var ee, gi, ef, eg, gj, gk, gl, k, l, eh, ei, be, bf, bg, bh, bi int32
	var V, W, X, Y, Z, ej, ek, J, K, L, N, el, em, n, o, p int32
	var bj, av, aw, ax, ay, en, eo, A, B, C, ep, eq, er, es, c, gm int32
	var et, gn, eu int32
	var gp int64
	_, _, _, _, _, _ = e1, e4, fs, fv, gh, gl
	bk = 0
	ev = m.G0
	b = ev - 144
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ew {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		eu = bk
	}
al:
	m.G0 = b + 144
	return eu
r:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eu = gn
	goto al
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto r
a:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gm == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	et = m.G1
	Fn6255(m, et+66220, c, et+2714)
	a = m.M
	goto b
f:
	if C == 0 {
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto k
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		c = A
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		c = A
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = A
	goto a
l:
	en = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < en {
		A = aw
		B = ax
		C = ay
		goto f
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eo
	if eo != 0 {
		A = aw
		B = ax
		C = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	A = aw
	B = ax
	C = ay
	goto f
c:
	bj = 0
	if n == bj {
		A = o
		B = bj
		C = p
		goto f
	}
	av = n
	aw = o
	ax = bj
	ay = p
	goto l
h:
	if L == 0 {
		n = J
		o = K
		p = N
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < el {
		n = J
		o = K
		p = N
		goto c
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = em
	if em != 0 {
		n = J
		o = K
		p = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = J
	o = K
	p = N
	goto c
i:
	ej = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ej {
		J = V
		K = W
		L = X
		N = Y
		goto h
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ek
	if ek != 0 {
		J = V
		K = W
		L = X
		N = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = V
	K = W
	L = X
	N = Y
	goto h
s:
	if bi == 0 {
		J = be
		K = bf
		L = bg
		N = bh
		goto h
	}
	V = be
	W = bf
	X = bg
	Y = bh
	Z = bi
	goto i
e:
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		c = l
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
t:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	ed = 374
	ee = 0
	gi = Fn6738(m)
	a = m.M
	if gi != 0 {
		n = u
		o = ed
		p = ee
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ea
	ef = m.G1
	if u != 0 {
		goto am
	}
	eg = 29282
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ef + eg
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, ef+56102, b+80)
	a = m.M
	n = u
	o = ed
	p = ee
	goto c
v:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto w
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	d6 = 376
	d7 = 0
	ge = Fn6738(m)
	a = m.M
	if ge != 0 {
		n = w
		o = d6
		p = d7
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d3
	d8 = m.G1
	if w != 0 {
		goto ao
	}
	d9 = 29282
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d8 + d9
	gf = m.G34
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, d8+56102, b+32)
	a = m.M
	n = w
	o = d6
	p = d7
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = r
	fz = m.G26
	if g == fz {
		goto x
	}
	fA = m.G14
	if g == fA {
		goto x
	}
	fB = m.G5
	if g != fB {
		goto aq
	}
x:
	fC = m.G26
	db = base.B2i32(g == fC)
ar:
	if db == 0 {
		goto as
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fD = m.G26
	if ao == fD {
		goto y
	}
	fE = m.G14
	if ao == fE {
		goto y
	}
	fF = m.G5
	if ao != fF {
		goto at
	}
y:
	fG = m.G26
	dB = base.B2i32(ao == fG)
au:
	if dB == 0 {
		goto av
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dC {
		T = a7
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dC + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = f1
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	aL = 381
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[68])))
	z = Fn6228(m, f7)
	a = m.M
	if z == 0 {
		c = aL
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f9 = m.G32
	if f8 == f9 {
		goto aw
	}
	dR = -2147483648
	dS = b + 96 | 4
	aM = 0
	U = z
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	ga = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gc
	gd = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[69])))
	if I == 0 {
		dZ = aM
		d0 = U
		goto ay
	}
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dT + 1
az:
	au = m.Env.PyObject_Vectorcall(m, U, dS, dR, I)
	a = m.M
	Fn6160(m, aM)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dU {
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dV
	if dV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	dW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if au != 0 {
		goto aA
	}
	dY = 0
	dZ = dY
	d0 = dY
ay:
	A = 381
	B = dZ
	C = d0
	goto f
j:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	r = aH
	g = aI
	goto d
m:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fm = m.G13
	if cQ == fm {
		goto aB
	}
	fn = m.G11
	if cQ != fn {
		goto aC
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cR != 2 {
		ak = cR
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cT {
		cU = cS
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cT + 1
	fo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cU = fo
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cV <= 1073741823 {
		c2 = aE
		a1 = aZ
		c3 = cV
		goto C
	}
	al = aE
	am = aZ
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		r = al
		g = am
		goto d
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 == 0 {
		aG = e
		aH = al
		aI = am
		goto j
	}
	r = al
	g = am
	goto d
E:
	if bo == 0 {
		goto aE
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eF = m.G26
	if ab == eF {
		goto F
	}
	eG = m.G14
	if ab == eG {
		goto F
	}
	eH = m.G5
	if ab != eH {
		goto aF
	}
F:
	eI = m.G26
	bI = base.B2i32(ab == eI)
aG:
	if bI == 0 {
		goto aH
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ + 1
aI:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P != 0 {
		goto aJ
	}
	aQ = 0
	V = aQ
	W = 374
	X = aQ
	Y = aQ
	Z = t
	goto i
ak:
	if l2 != 0 {
		goto aK
	}
	c = 376
	goto a
aj:
	ex = m.G5
	if l2 == ex {
		goto aL
	}
	bl = 358
	if l2 == 0 {
		c = bl
		goto a
	}
	ey = m.G1
	ez = m.G16
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+68829)
	a = m.M
	c = bl
	goto a
aL:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eB = m.G26
	if aa == eB {
		goto G
	}
	eC = m.G14
	if aa == eC {
		goto G
	}
	eD = m.G5
	if aa != eD {
		goto aM
	}
G:
	eE = m.G26
	bo = base.B2i32(aa == eE)
	goto E
aM:
	bm = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if 0 <= bm {
		bo = bm
		goto E
	}
	c = 372
	goto a
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bn {
		e = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bn + 1
	e = l2
	goto m
aE:
	bq = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[56])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[67])))
	eK = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aN, eK)
	a = m.M
	if ac == 0 {
		goto aN
	}
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		q = ac
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
	q = ac
H:
	eO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eP = m.G32
	if eO == eP {
		goto aO
	}
	O = 0
	ad = q
	by = b + 100
	bz = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eQ
	bA = 0
	bB = Fn6235(m, ad, by, bz, bA)
	a = m.M
	if O == bA {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	bE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	if bB != 0 {
		goto aQ
	}
	c = 398
	goto a
aF:
	bp = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= bp {
		bI = bp
		goto aG
	}
	c = 373
	goto a
aN:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto J
	}
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, bs, eM)
	a = m.M
	if eN != 0 {
		goto aR
	}
	c = 398
	goto a
J:
	bt = Fn6258(m, aN)
	a = m.M
	if bt != 0 {
		q = bt
		goto H
	}
	c = 398
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aS:
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bv {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bv + 1
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	O = aP
	ad = aO
	by = b + 96
	bz = 2
	goto aP
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	if az == 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bH
	if bH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto b
aH:
	ch = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[56])))
	aV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[70])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aV, e9)
	a = m.M
	if ai == 0 {
		goto aU
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		j = ai
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci + 1
	j = ai
L:
	fd = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[71])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cm == 0 {
		goto aV
	}
	ff = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, aW, cl)
	a = m.M
	v = ff
aW:
	if v != 0 {
		goto aX
	}
	cn = 0
	av = j
	aw = 377
	ax = cn
	ay = cn
	goto l
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	eR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eR
	bK = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eS
	D = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[73])))
	if D == 0 {
		bT = P
		bU = t
		goto aY
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bL + 1
aZ:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[71])))
	f = m.Env.PyObject_VectorcallMethod(m, eU, b+96, int32(-2147483645), D)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if f != 0 {
		goto a0
	}
	bS = 0
	bT = bS
	bU = bS
aY:
	bV = 0
	be = bV
	bf = 374
	bg = bT
	bh = bV
	bi = bU
	goto s
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eV = m.G13
	if bW == eV {
		goto a1
	}
	eW = m.G11
	if bW != eW {
		goto a2
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bX != 2 {
		ae = bX
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		b0 = bY
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ + 1
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b0 = eX
a3:
	aR = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b1 <= 1073741823 {
		b8 = aA
		aT = aR
		b9 = b1
		goto Q
	}
	af = aA
	ag = aR
R:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		r = af
		g = ag
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb == 0 {
		aG = f
		aH = af
		aI = ag
		goto j
	}
	r = af
	g = ag
	goto d
a2:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto a4
	}
	k = f
	l = 374
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(aT))) = b9 + 1
	af = b8
	ag = aT
	goto R
a5:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b6 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6 + 1
a6:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741824 <= b7 {
		af = aB
		ag = aS
		goto R
	}
	b8 = aB
	aT = aS
	b9 = b7
	goto Q
P:
	if ae < 3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	eY = m.G1
	eZ = m.G34
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+107363, b+48)
	a = m.M
	k = f
	l = 374
	goto e
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b2 == 2 {
		goto a5
	}
	ae = b2
	goto P
a7:
	b3 = 374
	if ae < 0 {
		k = f
		l = b3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	b4 = m.G1
	if ae == 1 {
		goto a8
	}
	b5 = 29282
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4 + b5
	e2 = m.G34
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, b4+56102, b+64)
	a = m.M
	k = f
	l = b3
	goto e
a8:
	b5 = 107899
	goto a9
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto S
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	u = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		ea = 0
		goto t
	}
	ah = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ah == 0 {
		ea = 1
		goto t
	}
	ce = 0
	e6 = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	e7 = Fn6741(m, e6, 2)
	a = m.M
	if !(ce <= e7) {
		V = u
		W = 374
		X = ah
		Y = ce
		Z = h
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		r = u
		g = ah
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg == 0 {
		aG = h
		aH = u
		aI = ah
		goto j
	}
	r = u
	g = ah
	goto d
aU:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto T
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cj, fb)
	a = m.M
	if fc != 0 {
		goto ba
	}
	c = 376
	goto a
T:
	ck = Fn6258(m, aV)
	a = m.M
	if ck != 0 {
		j = ck
		goto L
	}
	c = 376
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aV:
	fg = m.Env.PyObject_GetAttr(m, aW, cl)
	a = m.M
	v = fg
	goto aW
aX:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		co = 0
		V = j
		W = 377
		X = co
		Y = co
		Z = v
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fi = m.G32
	if fh == fi {
		goto bb
	}
	R = j
	ct = b + 96 | 4
	E = 0
	cu = -2147483645
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	fj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fj
	cv = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fk
	F = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[73])))
	if F == 0 {
		cH = R
		cI = E
		cJ = Q
		cK = v
		goto bd
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cw + 1
be:
	aj = m.Env.PyObject_Vectorcall(m, R, ct, cu, F)
	a = m.M
	if E == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cD {
		goto W
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cE
	if cE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto X
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	if aj != 0 {
		goto bf
	}
	aC = 0
	cH = aC
	cI = aC
	cJ = aC
	cK = aC
bd:
	be = cH
	bf = 376
	bg = cI
	bh = cJ
	bi = cK
	goto s
bb:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cp + 1
bg:
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cq + 1
bh:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	R = aX
	ct = b + 96
	E = aY
	cu = 4
	goto bc
bf:
	cL = Fn6701(m, l0, aj, b+140)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cM {
		goto Z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cN
	if cN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	if cL == 1 {
		goto bi
	}
	if cL != 0 {
		c = 376
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e = fl
	goto m
bi:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aD == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto r
aC:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bj
	}
	k = e
	l = 376
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(a1))) = c3 + 1
	al = c2
	am = a1
	goto D
bk:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c0 + 1
bl:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= c1 {
		al = aF
		am = a0
		goto D
	}
	c2 = aF
	a1 = a0
	c3 = c1
	goto C
B:
	if ak < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fp = m.G1
	fq = m.G34
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, fp+107363, b)
	a = m.M
	k = e
	l = 376
	goto e
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cW == 2 {
		goto bk
	}
	ak = cW
	goto B
bm:
	cX = 376
	if ak < 0 {
		k = e
		l = cX
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	cY = m.G1
	if ak == 1 {
		goto bn
	}
	cZ = 29282
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY + cZ
	ft = m.G34
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, cY+56102, b+16)
	a = m.M
	k = e
	l = cX
	goto e
bn:
	cZ = 107899
	goto bo
bj:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto aa
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	fw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	w = m.T0[a2].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if w == 0 {
		d3 = 0
		goto v
	}
	an = m.T0[a2].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if an == 0 {
		d3 = 1
		goto v
	}
	fx = m.T0[a2].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fy = Fn6741(m, fx, 2)
	a = m.M
	if !(0 <= fy) {
		av = w
		aw = 376
		ax = an
		ay = i
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		r = w
		g = an
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		r = w
		g = an
		goto d
	}
	aG = i
	aH = w
	aI = an
	goto j
aq:
	da = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= da {
		db = da
		goto ar
	}
	c = 379
	goto a
as:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fH = m.G26
	if ap == fH {
		goto ab
	}
	fI = m.G14
	if ap == fI {
		goto ab
	}
	fJ = m.G5
	if ap != fJ {
		goto bp
	}
ab:
	fK = m.G26
	de = base.B2i32(ap == fK)
bq:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if de == 0 {
		goto br
	}
	fM = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[74])))
	if aJ == 0 {
		goto bs
	}
	fN = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, aq, df)
	a = m.M
	a3 = fN
bt:
	if a3 != 0 {
		ar = a3
		goto ac
	}
	c = 386
	goto a
at:
	dc = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if 0 <= dc {
		dB = dc
		goto au
	}
	c = 380
	goto a
bp:
	dd = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if 0 <= dd {
		de = dd
		goto bq
	}
	c = 386
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ar
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		x = ar
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh + 1
	fS = *(*int32)(unsafe.Add(a, uint32(d)+60))
	x = fS
bu:
	fT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fU = m.G32
	if fT == fU {
		goto bv
	}
	dm = b + 96 | 4
	S = x
	dn = -2147483647
	G = 0
bw:
	fV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	fX = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	gp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gp
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fZ
	f0 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[75])))
	if H == 0 {
		dx = S
		dy = G
		goto bx
	}
	do = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < do {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = do + 1
by:
	dp = m.Env.PyObject_Vectorcall(m, S, dm, dn, H)
	a = m.M
	if G == 0 {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dq {
		goto q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dr
	if dr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	if dp != 0 {
		goto bz
	}
	dw = 0
	dx = dw
	dy = dw
bx:
	n = dx
	o = 387
	p = dy
	goto c
br:
	fP = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[76])))
	if aJ == 0 {
		goto bA
	}
	fQ = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, aq, dg)
	a = m.M
	a4 = fQ
bB:
	if a4 != 0 {
		ar = a4
		goto ac
	}
	c = 386
	goto a
bs:
	fO = m.Env.PyObject_GetAttr(m, aq, df)
	a = m.M
	a3 = fO
	goto bt
bA:
	fR = m.Env.PyObject_GetAttr(m, aq, dg)
	a = m.M
	a4 = fR
	goto bB
bv:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < di {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = di + 1
bC:
	dj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dj {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dj + 1
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto af
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dm = b + 96
	S = a5
	dn = 2
	G = a6
	goto bw
bz:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	if aK == 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dz {
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dA
	if dA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto b
av:
	dD = 380
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[59])))
	y = Fn6228(m, f3)
	a = m.M
	if y == 0 {
		c = dD
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f5 = m.G32
	if f4 == f5 {
		goto bE
	}
	as = y
	dI = b + 100
	ba = 0
	dJ = -2147483648
bF:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	s = Fn6235(m, as, dI, dJ, dK)
	a = m.M
	Fn6160(m, ba)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	if s == 0 {
		c = dD
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		T = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	if at == 1073741823 {
		T = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		T = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	T = s
	goto g
bE:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dE {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dE + 1
bG:
	dF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dF {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dF + 1
bH:
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto ah
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	as = a8
	dI = b + 96
	ba = a9
	dJ = 1
	goto bF
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dN {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dN + 1
bI:
	dO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dO {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dO + 1
bJ:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	dR = 1
	dS = b + 96
	aM = bc
	U = bb
	goto ax
aA:
	bd = 0
	Fn6291(m, au, bd, bd, bd)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d1 {
		c = aL
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d2
	if d2 != 0 {
		c = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	c = aL
	goto a
ao:
	d9 = 107899
	goto ap
am:
	eg = 107899
	goto an
}
func Fn8890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, c, aX, dB, ao, aY, aB, aZ, aC, a0, dC, dD, aD, a1, aE, a2 int32
	var ap, dE, dF, dG, dH, dI, a3, aF, aG, a4, dJ, a5, a6, aH, L, N int32
	var dK, dL, dM, dN, a7, b, a8, i, dO, dP, dQ, a9, dR, ba, dS, dT int32
	var E, j, bb, bc, dU, dV, dW, dX, bd, be, dY, aI, dZ, U, bf, bg int32
	var d0, d1, d2, bh, v, d3, bi, d4, bj, d5, d6, F, aJ, bk, bl, bm int32
	var bn, bo, d7, bp, d8, bq, d9, ea, C, eb, br, ec, bs, ed, ee, G int32
	var bt, k, bu, bv, bw, bx, ef, eg, eh, ei, by, bz, ej, aK, ek, V int32
	var bA, bB, el, em, en, bC, w, eo, bD, ep, bE, eq, er, H, bF, bG int32
	var bH, bI, bJ, es, bK, et, bL, eu, ev, o, ew, bM, bN, ex, ey, ez int32
	var bO, eA, bP, aq, bQ, bR, eB, bS, eC, bT, eD, eE, aL, bU, bV, d int32
	var bW, eF, eG, eH, bX, eI, aM, eJ, W, bY, bZ, eK, eL, eM, b0, eN int32
	var ar, b1, x, eO, b2, eP, b3, eQ, eR, y, b4, b5, eS, eT, aN, aO int32
	var b6, b7, b8, b9, ca, O, X, cb, p, cc, cd, ce, cf, aP, eU, eV int32
	var eW, eX, cg, ch, ci, cj, ck, cl, eY, aQ, eZ, Y, cm, cn, e0, e1 int32
	var e2, co, z, e3, cp, e4, cq, e5, e6, A, cr, cs, e7, e8, aR, aS int32
	var ct, cu, cv, cw, cx, Z, P, cy, q, cz, cA, cB, cC, e9, fa, fb int32
	var fc, cD, cE, cF, cG, cH, cI, fd, fe, Q, cJ, cK, as, cL, cM, ff int32
	var aT, fg, cN, fh, fi, aU, fj, fk, fl, cO, fm, fn, fo, fp, aV, cP int32
	var I, cQ, fq, cR, fr, cS, fs, ft, D, fu, cT, fv, cU, fw, fx, J int32
	var B, cV, cW, cX, cY, aa, r, s, t, u, cZ, c0, ab, ac, ad, c1 int32
	var K, c2, fy, c3, fz, c4, fA, fB, l, fC, c5, fD, c6, fE, fF, fG int32
	var fH, fI, fJ, c7, fK, fL, fM, c8, c9, da, db, dc, ae, af, ag, ah int32
	var dd, de, ai, aj, ak, at, au, av, df, dg, n, dh, di, al, R, S int32
	var T, dj, dk, dl, dm, dn, g, h, do, e, f, dp, dq, aw, dr, ds int32
	var ax, dt, du, am, ay, fN, fO, fP, az, dv, dw, aA, dx, dy, dz, an int32
	var fQ int64
	var fR, fS, aW, fT float64
	_, _ = dG, fP
	dA = m.G0
	c = dA - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aX = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dB
	fQ = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fQ
	if l3 == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto f
	}
	if ao == 0 {
		goto t
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto u
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 92543
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap + 29282
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ap+107279, c)
	a = m.M
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aA == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	dz = m.G1
	Fn8677(m, dz+92332, 1000, dz+1614)
	a = m.M
	an = 0
h:
	m.G0 = c + 80
	return an
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if az == 0 {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto g
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay + 92543
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 29282
	fN = m.G16
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ay+107279, c+32)
	a = m.M
	goto f
aq:
	am = L + 2
	goto d
ar:
	am = L + 3
	goto d
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 1
as:
	i = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = m.G27
	if dO != dP {
		goto at
	}
	dQ = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[79])))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if ba == 0 {
		goto au
	}
	dS = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, i, a9)
	a = m.M
	E = dS
av:
	if E != 0 {
		goto aw
	}
	g = b
	h = 1003
a:
	do = m.G1
	Fn8677(m, do+92332, h, do+1614)
	a = m.M
	e = 0
	f = g
b:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aw == 0 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ds
	if ds != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax == 0 {
		an = e
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dt {
		an = e
		goto h
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = du
	if du != 0 {
		an = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	an = e
	goto h
w:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		aH = l2
		goto ax
	}
	aF = l2
	aG = c + 72 + l2<<2
	a4 = a3
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dJ == 0 {
		am = aF
		goto d
	}
	a5 = aF + 1
	a6 = a4 + -1
	if a6 != 0 {
		aF = a5
		aG = aG + 4
		a4 = a6
		goto ay
	}
	aH = a5
ax:
	if uint32(l2+1) < 3 {
		goto i
	}
	L = aH
	N = c + 72 + aH<<2
az:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if dK == 0 {
		am = L
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dL != 0 {
		goto aA
	}
	am = L + 1
	goto d
an:
	dH = m.G1
	dI = Fn8778(m, l3, aY, c+56, c+72, l2, ao, dH+92543)
	a = m.M
	if dI < 0 {
		goto f
	}
	goto w
t:
	if l2 != 2 {
		goto ap
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a1 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a2 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aE
	goto i
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a0 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	dC = m.G1
	dD = Fn8778(m, l3, aY, c+56, c+72, l2, ao, dC+92543)
	a = m.M
	if dD < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aZ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB
	goto u
aA:
	dM = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dM == 0 {
		goto aq
	}
	dN = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dN == 0 {
		goto ar
	}
	a7 = L + 4
	if a7 != 2 {
		L = a7
		N = N + 16
		goto az
	}
	goto i
x:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	g = dm
	h = dn
	goto a
j:
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		g = S
		h = T
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		g = S
		h = T
		goto a
	}
	dl = R
	dm = S
	dn = T
	goto x
e:
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	if al == 1073741823 {
		e = n
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		e = n
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = n
	f = b
	goto b
z:
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < df {
		g = au
		h = av
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dg
	if dg != 0 {
		g = au
		h = av
		goto a
	}
	dl = at
	dm = au
	dn = av
	goto x
k:
	if ai == 0 {
		g = aj
		h = ak
		goto a
	}
	at = ai
	au = aj
	av = ak
	goto z
o:
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		ai = af
		aj = ag
		ak = ah
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		ai = af
		aj = ag
		ak = ah
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ai = af
	aj = ag
	ak = ah
	goto k
A:
	ae = da
	af = 0
	ag = db
	ah = dc
	goto o
B:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if c1 == 0 {
		goto aF
	}
	if 1073741823 < K {
		goto C
	}
	c2 = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	fy = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[80])))
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if c4 == 0 {
		goto aG
	}
	fA = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, i, c3)
	a = m.M
	l = fA
aH:
	if l != 0 {
		goto aI
	}
	g = b
	h = 1003
	goto a
l:
	if ab == 0 {
		g = ac
		h = ad
		goto a
	}
	ae = ab
	af = 0
	ag = ac
	ah = ad
	goto o
at:
	be = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	aI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[82])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aI, dZ)
	a = m.M
	if U == 0 {
		goto aJ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bf {
		v = U
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bf + 1
	v = U
D:
	d3 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[83])))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bj == 0 {
		goto aK
	}
	d5 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, v, bi)
	a = m.M
	F = d5
aL:
	aJ = 0
	if F != 0 {
		goto aM
	}
	r = v
	s = aJ
	t = b
	u = 1004
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		ab = s
		ac = t
		ad = u
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		ab = s
		ac = t
		ad = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ab = s
	ac = t
	ad = u
	goto l
au:
	dT = m.Env.PyObject_GetAttr(m, i, a9)
	a = m.M
	E = dT
	goto av
aw:
	j = Fn8891(m, E, b)
	a = m.M
	if j == 0 {
		R = E
		S = b
		T = 1003
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	dU = m.G26
	if j == dU {
		goto F
	}
	dV = m.G14
	if j == dV {
		goto F
	}
	dW = m.G5
	if j != dW {
		goto aN
	}
F:
	dX = m.G26
	c1 = base.B2i32(j == dX)
	goto B
aN:
	bd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bd {
		c1 = bd
		goto B
	}
	ab = j
	ac = b
	ad = 1003
	goto l
aJ:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto G
	}
	d0 = m.G20
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bg, d1)
	a = m.M
	if d2 != 0 {
		goto aO
	}
	g = b
	h = 1004
	goto a
G:
	bh = Fn8673(m, aI)
	a = m.M
	if bh != 0 {
		v = bh
		goto D
	}
	g = b
	h = 1004
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aK:
	d6 = m.Env.PyObject_GetAttr(m, v, bi)
	a = m.M
	F = d6
	goto aL
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	bm = m.Env.PyObject_IsInstance(m, b, F)
	a = m.M
	if bm == -1 {
		R = F
		S = b
		T = 1004
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if bm == 0 {
		goto aP
	}
	d7 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[79])))
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bq == 0 {
		goto aQ
	}
	d9 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, i, bp)
	a = m.M
	C = d9
aR:
	if C != 0 {
		goto aS
	}
	g = b
	h = 1005
	goto a
J:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if cP == 0 {
		goto aT
	}
	if 1073741823 < I {
		goto K
	}
	cQ = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	fq = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[80])))
	fr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cS == 0 {
		goto aU
	}
	fs = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, i, cR)
	a = m.M
	D = fs
aV:
	if D != 0 {
		goto aW
	}
	g = b
	h = 1006
	goto a
aP:
	bz = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[81])))
	aK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[82])))
	ek = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aK, ek)
	a = m.M
	if V == 0 {
		goto aX
	}
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		w = V
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bA + 1
	w = V
L:
	eo = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[84])))
	ep = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bE == 0 {
		goto aY
	}
	eq = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, w, bD)
	a = m.M
	H = eq
aZ:
	if H != 0 {
		goto a0
	}
	R = w
	S = b
	T = 1007
	goto j
aQ:
	ea = m.Env.PyObject_GetAttr(m, i, bp)
	a = m.M
	C = ea
	goto aR
aS:
	eb = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[85])))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bs == 0 {
		goto a1
	}
	ed = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, b, br)
	a = m.M
	G = ed
a2:
	bt = 1005
	if G == 0 {
		r = C
		s = aJ
		t = b
		u = bt
		goto c
	}
	k = Fn8891(m, C, G)
	a = m.M
	if k != 0 {
		goto a3
	}
	r = C
	s = G
	t = b
	u = bt
	goto c
a1:
	ee = m.Env.PyObject_GetAttr(m, b, br)
	a = m.M
	G = ee
	goto a2
a3:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	ef = m.G26
	if k == ef {
		goto O
	}
	eg = m.G14
	if k == eg {
		goto O
	}
	eh = m.G5
	if k != eh {
		goto a4
	}
O:
	ei = m.G26
	cP = base.B2i32(k == ei)
	goto J
a4:
	by = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= by {
		cP = by
		goto J
	}
	ai = k
	aj = b
	ak = 1005
	goto k
aX:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto P
	}
	el = m.G20
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bB, em)
	a = m.M
	if en != 0 {
		goto a5
	}
	g = b
	h = 1007
	goto a
P:
	bC = Fn8673(m, aK)
	a = m.M
	if bC != 0 {
		w = bC
		goto L
	}
	g = b
	h = 1007
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aY:
	er = m.Env.PyObject_GetAttr(m, w, bD)
	a = m.M
	H = er
	goto aZ
a0:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	bH = m.Env.PyObject_IsInstance(m, b, H)
	a = m.M
	if bH == -1 {
		r = H
		s = aJ
		t = b
		u = 1007
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if bH == 0 {
		d = b
		goto p
	}
	es = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[86])))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bL == 0 {
		goto a6
	}
	eu = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, b, bK)
	a = m.M
	o = eu
a7:
	if o != 0 {
		goto a8
	}
	g = b
	h = 1007
	goto a
p:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G25
	if bW == eF {
		goto a9
	}
	eG = m.G25
	eH = m.Env.PyType_IsSubtype(m, bW, eG)
	a = m.M
	if eH == 0 {
		goto ba
	}
a9:
	bX = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[81])))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[87])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aM, eJ)
	a = m.M
	if W == 0 {
		goto bb
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		x = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bY + 1
	x = W
S:
	eO = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[88])))
	eP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if b3 == 0 {
		goto bc
	}
	eQ = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, x, b2)
	a = m.M
	y = eQ
bd:
	if y != 0 {
		goto be
	}
	da = x
	db = d
	dc = 1010
	goto A
a6:
	ev = m.Env.PyObject_GetAttr(m, b, bK)
	a = m.M
	o = ev
	goto a7
a8:
	ew = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[89])))
	if o != bM {
		goto bf
	}
	aq = 1
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if aq == 0 {
		d = b
		goto p
	}
	eB = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[90])))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bT == 0 {
		goto bg
	}
	eD = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, b, bS)
	a = m.M
	aL = eD
bh:
	if aL != 0 {
		goto bi
	}
	g = b
	h = 1008
	goto a
bf:
	bN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = m.G27
	if bN == ex {
		ey = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aq = ey & 1
		goto q
	}
	ez = m.G25
	if bN == ez {
		fR = *(*float64)(unsafe.Add(a, uint32(o)+8))
		aq = base.F64_eq(fR, float64(0))
		goto q
	}
	bO = 0
	eA = m.Env.PyObject_RichCompare(m, o, bM, int32(2))
	a = m.M
	bP = Fn8785(m, eA)
	a = m.M
	if bO <= bP {
		aq = bP
		goto q
	}
	r = o
	s = bO
	t = b
	u = 1007
	goto c
bg:
	eE = m.Env.PyObject_GetAttr(m, b, bS)
	a = m.M
	aL = eE
	goto bh
bi:
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
U:
	d = aL
	goto p
ba:
	eN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[91])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b1 {
		e = ar
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b1 + 1
	e = ar
	f = d
	goto b
bb:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto V
	}
	eK = m.G20
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bZ, eL)
	a = m.M
	if eM != 0 {
		goto bj
	}
	g = d
	h = 1010
	goto a
V:
	b0 = Fn8673(m, aM)
	a = m.M
	if b0 != 0 {
		x = b0
		goto S
	}
	g = d
	h = 1010
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
bc:
	eR = m.Env.PyObject_GetAttr(m, x, b2)
	a = m.M
	y = eR
	goto bd
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	eS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eT = m.G32
	if eS == eT {
		goto bk
	}
	ca = c + 60
	O = 0
	X = y
	cb = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	p = Fn8663(m, X, ca, cb)
	a = m.M
	if O == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	aP = 1010
	if p == 0 {
		g = d
		h = aP
		goto a
	}
	eU = m.G26
	if p == eU {
		goto Y
	}
	eV = m.G14
	if p == eV {
		goto Y
	}
	eW = m.G5
	if p != eW {
		goto bm
	}
Y:
	eX = m.G26
	ci = base.B2i32(p == eX)
bn:
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if ci != 0 {
		goto aa
	}
	cl = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[81])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[87])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aQ, eZ)
	a = m.M
	if Y == 0 {
		goto bo
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		z = Y
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm + 1
	z = Y
ab:
	e3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[92])))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cq == 0 {
		goto bp
	}
	e5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, z, cp)
	a = m.M
	A = e5
bq:
	if A != 0 {
		goto br
	}
	R = z
	S = d
	T = 1010
	goto j
bk:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
bs:
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b7 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b7 + 1
bt:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto ac
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	ca = c + 56
	O = aO
	X = aN
	cb = 2
	goto bl
bm:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cg <= ch {
		ci = ch
		goto bn
	}
	r = p
	s = cg
	t = d
	u = 1010
	goto c
aa:
	ff = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[93])))
	fg = m.G26
	if aT == d {
		e = fg
		f = d
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = m.G25
	if cN != fh {
		goto bu
	}
	fS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aW = fS
ad:
	fk = m.G14
	fl = m.G26
	if base.F64_eq(aW, float64(0)) != 0 {
		goto bv
	}
	cO = fk
bw:
	e = cO
	f = d
	goto b
bo:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bx
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cn, e1)
	a = m.M
	if e2 == 0 {
		g = d
		h = aP
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	co = Fn8673(m, aQ)
	a = m.M
	if co == 0 {
		g = d
		h = aP
		goto a
	}
	z = co
	goto ab
bp:
	e6 = m.Env.PyObject_GetAttr(m, z, cp)
	a = m.M
	A = e6
	goto bq
br:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e8 = m.G32
	if e7 == e8 {
		goto by
	}
	cx = c + 60
	Z = A
	P = 0
	cy = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	q = Fn8663(m, Z, cx, cy)
	a = m.M
	if P == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	if q != 0 {
		goto bA
	}
	g = d
	h = 1010
	goto a
by:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ct {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ct + 1
bB:
	cu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cu {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cu + 1
bC:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cx = c + 56
	Z = aR
	P = aS
	cy = 2
	goto bz
bA:
	e9 = m.G26
	if q == e9 {
		goto ah
	}
	fa = m.G14
	if q == fa {
		goto ah
	}
	fb = m.G5
	if q != fb {
		goto bD
	}
ah:
	fc = m.G26
	cF = base.B2i32(q == fc)
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	if cF != 0 {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cI + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	Q = m.Env.PyObject_VectorcallMethod(m, fe, c+56, int32(-2147483646), int32(0))
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if Q != 0 {
		goto bG
	}
	g = d
	h = 1015
	goto a
bD:
	cD = 0
	cE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cD <= cE {
		cF = cE
		goto bE
	}
	r = q
	s = cD
	t = d
	u = 1010
	goto c
bG:
	as = Fn8891(m, i, Q)
	a = m.M
	if as == 0 {
		r = Q
		s = 0
		t = d
		u = 1015
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cL {
		e = as
		f = d
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	if cM != 0 {
		e = as
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = as
	f = d
	goto b
ak:
	if aV != 0 {
		e = aV
		f = d
		goto b
	}
	g = d
	h = 1013
	goto a
bH:
	fp = m.Env.PyObject_RichCompare(m, aT, d, int32(2))
	a = m.M
	aV = fp
	goto ak
bI:
	fm = m.G25
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+100))
	fo = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, aT, d, 2)
	a = m.M
	aV = fo
	goto ak
bu:
	fi = m.G27
	if cN != fi {
		goto bH
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU&1 != 0 {
		aW = float64(0)
		goto ad
	}
	if 15 < uint32(aU) {
		goto bI
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = base.F64_convert_i32_s(fj * (1 - aU&2))
	goto ad
bv:
	cO = fl
	goto bw
aW:
	fu = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[95])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cU == 0 {
		goto bJ
	}
	fw = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	J = fw
bK:
	if J != 0 {
		goto bL
	}
	at = D
	au = b
	av = 1006
	goto z
aT:
	if I <= 1073741823 {
		goto bM
	}
	e = k
	f = b
	goto b
aU:
	ft = m.Env.PyObject_GetAttr(m, i, cR)
	a = m.M
	D = ft
	goto aV
bM:
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	if I == 1073741823 {
		e = k
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		e = k
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = k
	f = b
	goto b
bJ:
	fx = m.Env.PyObject_GetAttr(m, b, cT)
	a = m.M
	J = fx
	goto bK
bL:
	B = Fn8891(m, D, J)
	a = m.M
	if B == 0 {
		ae = J
		af = D
		ag = b
		ah = 1006
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto al
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto am
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		e = B
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	if aa == 1073741823 {
		e = B
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if aa != 0 {
		e = B
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = B
	f = b
	goto b
aI:
	fC = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[96])))
	fD = m.G26
	if l == c5 {
		n = fD
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fE = m.G27
	if c6 != fE {
		goto bN
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fG = m.G14
	if fF&-6 != 8 {
		n = fG
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fI = m.G14
	fJ = m.G26
	if fH == 1 {
		goto bO
	}
	c7 = fI
bP:
	n = c7
	goto e
aF:
	if 1073741823 < K {
		e = j
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	if K == 1073741823 {
		e = j
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		e = j
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = j
	f = b
	goto b
aG:
	fB = m.Env.PyObject_GetAttr(m, i, c3)
	a = m.M
	l = fB
	goto aH
bN:
	fK = m.G25
	if c6 != fK {
		goto bQ
	}
	fT = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fL = m.G14
	fM = m.G26
	if base.F64_eq(fT, float64(1)) != 0 {
		goto bR
	}
	c8 = fL
bS:
	n = c8
	goto e
bO:
	c7 = fJ
	goto bP
bQ:
	c9 = m.Env.PyObject_RichCompare(m, l, c5, int32(2))
	a = m.M
	if c9 != 0 {
		n = c9
		goto e
	}
	da = l
	db = b
	dc = 1003
	goto A
bR:
	c8 = fM
	goto bS
}
func Fn9260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, d6, b, bA, aV, aW, bB, aX, bC, aY, bD, aZ, d7, d8, d9, ea int32
	var bE, eb, ec, ed, a0, ee, a1, bF, bG, a2, bH, a3, bI, ef, bJ, eg int32
	var eh, aa, ei, bK, bL, ej, ek, el, c, v, a4, em, bM, en, bN, eo int32
	var bO, ep, eq, w, bP, bQ, er, a5, es, et, eu, ev, O, al, am, bR int32
	var bS, an, ew, a6, x, ex, bT, a7, bU, a8, bV, ey, P, Q, R, ez int32
	var bW, eA, bX, eB, eC, d, eD, eE, eF, bY, bZ, b0, b1, b2, b3, b4 int32
	var eG, b5, eH, b6, eI, a9, b7, ba, eJ, b8, eK, eL, y, ao, eM, ap int32
	var eN, eO, eP, b9, g, ca, cb, eQ, cc, eR, cd, eS, eT, z, eU, aq int32
	var eV, eW, eX, ce, j, cf, cg, bb, eY, eZ, e0, ch, e1, e2, ci, cj int32
	var ck, cl, cm, ar, cn, co, cp, cq, bc, e3, e4, S, bd, e5, cr, cs int32
	var ct, e6, A, be, bf, as, cu, e7, bg, e8, ab, cv, cw, e9, fa, fb int32
	var cx, bh, ac, fc, fd, e, cy, cz, cA, cB, bi, cC, cD, bj, bk, bl int32
	var cE, fe, bm, ff, ad, cF, cG, cH, fg, fh, fi, cI, at, cJ, fj, ae int32
	var bn, cK, cL, fk, fl, cM, k, cN, cO, cP, cQ, au, fm, bo, B, fn int32
	var cR, bp, cS, bq, cT, fo, T, U, V, fp, cU, fq, cV, fr, fs, C int32
	var ft, cW, cX, cY, cZ, c0, c1, c2, c3, c4, f, c5, c6, av, fu, fv int32
	var fw, br, c7, bs, fx, c8, fy, fz, D, aw, fA, ax, fB, fC, fD, c9 int32
	var h, da, db, fE, dc, fF, dd, fG, fH, E, fI, ay, fJ, fK, fL, de int32
	var l, df, dg, bt, fM, fN, fO, dh, fP, fQ, di, dj, dk, dl, dm, az int32
	var dn, do, dp, dq, bu, fR, fS, W, bv, fT, dr, ds, dt, du, aA, bw int32
	var aB, aC, aD, aE, dv, dw, dx, dy, aF, bx, aG, aH, aI, aJ, F, G int32
	var H, I, J, aK, dz, dA, n, o, p, q, r, s, aL, dB, dC, X int32
	var Y, Z, af, t, u, aM, dD, dE, aN, dF, dG, dH, dI, dJ, dK, dL int32
	var by, ag, ah, ai, aj, dM, dN, K, L, N, dO, dP, dQ, dR, i, aO int32
	var dS, dT, aP, dU, dV, aQ, dW, dX, dY, aR, fU, fV, fW, aS, dZ, d0 int32
	var aT, d1, d2, aU, d3, d4, d5, ak int32
	var fX, fY int64
	_, _, _ = ei, el, fW
	bz = 0
	d6 = m.G0
	b = d6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bA = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fY
	if l3 == bz {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto m
	}
	if aV == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 88073
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 29282
	ei = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ap
	}
	bK = aa + 7868
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	if l2 < 2 {
		goto ar
	}
	bL = 3
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	ej = m.G16
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aa+107279, b)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		goto n
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2
	if d2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
n:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU == 0 {
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d3 {
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d4
	if d4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	d5 = m.G1
	Fn8953(m, d5+87914, 1153, d5+1770)
	a = m.M
	ak = 0
e:
	m.G0 = b + 128
	return ak
m:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dZ {
		goto d
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d0
	if d0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 88073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 29282
	fU = m.G16
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, aR+107279, b+32)
	a = m.M
	goto m
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	em = m.G5
	if v != em {
		goto at
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
	i = c
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ == 0 {
		ak = i
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dW {
		ak = i
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dX
	if dX != 0 {
		ak = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ak = i
	goto e
F:
	switch l2 + -2 {
	case 0:
		bG = 1
		goto K
	case 1:
		goto au
	default:
		goto ao
	}
G:
	aZ = 0
	d7 = m.G1
	d8 = Fn9114(m, l3, l1+l2<<2, b+80, aZ, b+56, l2, aV, d7+88073, aZ)
	a = m.M
	if d8 < aZ {
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d9 != 0 {
		goto av
	}
	ea = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bE {
		goto aw
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bE + 1
aw:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
av:
	if 1 < uint32(l2) {
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b+56+l2<<2)))
	if ed == 0 {
		dY = l2
		goto J
	}
	a0 = l2 + 1
	if a0 == 2 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b+56+a0<<2)))
	if ee == 0 {
		dY = a0
		goto J
	}
	goto b
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	goto G
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto H
an:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	goto I
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bI + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	if bG == 0 {
		goto b
	}
	ef = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bJ {
		goto aC
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bJ + 1
aC:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eh
	goto b
au:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	bG = 0
	goto K
ap:
	bK = aa + 8549
	goto aq
ar:
	bL = 2
	goto as
at:
	en = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[99])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bO == 0 {
		goto aE
	}
	ep = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	w = ep
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	if w != 0 {
		goto aG
	}
	be = 0
	bf = 1156
L:
	as = 0
	n = be
	o = as
	p = as
	q = bf
	r = as
	s = as
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		X = n
		Y = o
		Z = p
		af = q
		t = r
		u = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	X = n
	Y = o
	Z = p
	af = q
	t = r
	u = s
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN == 0 {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dF {
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	if dG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if u == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	dL = m.G1
	Fn8953(m, dL+87914, af, dL+1770)
	a = m.M
	by = 0
	if X == by {
		K = by
		L = Y
		N = Z
		goto v
	}
	ag = X
	ah = by
	ai = Y
	aj = Z
M:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		K = ah
		L = ai
		N = aj
		goto v
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dN
	if dN != 0 {
		K = ah
		L = ai
		N = aj
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	K = ah
	L = ai
	N = aj
v:
	if N == 0 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dO {
		goto w
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dP
	if dP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if L == 0 {
		i = K
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		i = K
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		i = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = K
	goto c
aE:
	eq = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	w = eq
	goto aF
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aK == 0 {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dz {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dA
	if dA != 0 {
		n = d
		o = F
		p = G
		q = H
		r = I
		s = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	n = d
	o = F
	p = G
	q = H
	r = I
	s = J
	goto f
i:
	Fn8944(m, an, Q, P, R)
	a = m.M
	F = 0
	G = aG
	H = aH
	I = aI
	J = aJ
	goto h
j:
	bx = 0
	aG = bx
	aH = aF
	aI = bx
	aJ = bx
	goto i
x:
	dy = 0
	aG = dy
	aH = 1164
	aI = g
	aJ = dy
	goto i
aH:
	cu = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[100])))
	bg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[101])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bg, e8)
	a = m.M
	if ab == 0 {
		goto aI
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = ab
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, fd, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if e != 0 {
		goto aL
	}
	bj = 1167
	bk = bi
Q:
	bl = 0
	F = bl
	G = bl
	H = bj
	I = bk
	J = bl
	goto h
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	er = m.G5
	if w != er {
		goto aM
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = et
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	O = Fn8941(m, ev, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O != 0 {
		goto aN
	}
	al = 0
	X = al
	Y = al
	Z = al
	af = 1157
	t = a5
	u = al
	goto g
aM:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(an)+92))
	a6 = ew
aO:
	x = *(*int32)(unsafe.Add(a, uint32(a6)))
	if x == 0 {
		goto aP
	}
	ex = m.G5
	if x != ex {
		goto aQ
	}
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bT != 0 {
		a6 = bT
		goto aO
	}
	a7 = 0
	P = a7
	Q = a7
	R = a7
aR:
	ez = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[104])))
	eA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bX == 0 {
		goto aS
	}
	eB = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, v, bW)
	a = m.M
	d = eB
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eD = m.G4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = Fn8943(m, an, eE)
	a = m.M
	if eF != 0 {
		goto aV
	}
	aF = 1160
	goto j
aN:
	am = 0
	Fn8986(m, O, am, am, am)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	be = am
	bf = 1157
	goto L
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bU + 1
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bV + 1
aX:
	ey = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	P = x
	Q = a8
	R = ey
	goto aR
aS:
	eC = m.Env.PyObject_GetAttr(m, v, bW)
	a = m.M
	d = eC
	goto aT
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if A != 0 {
		goto aH
	}
	be = d
	bf = 1167
	goto L
aY:
	e6 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	A = e6
	goto T
aV:
	a9 = m.G1
	Fn8953(m, a9+87914, 1160, a9+1770)
	a = m.M
	Fn9165(m, an, b+124, b+120, b+116)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[105])))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b8 == 0 {
		goto aZ
	}
	eK = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, ba, b7)
	a = m.M
	y = eK
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	ao = 1163
	if y == 0 {
		aF = ao
		goto j
	}
	eM = m.G1
	ap = m.Env.PyObject_Repr(m, y)
	a = m.M
	if ap == 0 {
		aF = ao
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[106])))
	eO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eP = m.G33
	if eO == eP {
		g = ap
		goto a1
	}
	b9 = Fn9176(m, ap, eN)
	a = m.M
	if b9 == 0 {
		aF = ao
		goto j
	}
	g = b9
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	eQ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[99])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cd == 0 {
		goto a2
	}
	eS = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	z = eS
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	if z == 0 {
		goto x
	}
	eU = m.G1
	aq = m.Env.PyObject_Repr(m, z)
	a = m.M
	if aq == 0 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[106])))
	eW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eX = m.G33
	if eW == eX {
		j = aq
		goto a4
	}
	ce = Fn9176(m, aq, eV)
	a = m.M
	if ce == 0 {
		goto x
	}
	j = ce
a4:
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	bb = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ch = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cj = 25
	ck = 31
	cl = 2
	cm = 7
	ar = Fn9168(m, b+80, 5, e1+e2+56, ci<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ci)>>(uint(cl)%32))&cm|(ch<<(uint(cj)%32)>>(uint(ck)%32)+int32(uint32(ch)>>(uint(cl)%32))&cm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	if ar != 0 {
		goto a5
	}
	aG = 0
	aH = ao
	aI = g
	aJ = j
	goto i
aU:
	if Q == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if P == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if R == 0 {
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a6:
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[99])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b6 == 0 {
		goto aY
	}
	eI = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	A = eI
	goto T
aZ:
	eL = m.Env.PyObject_GetAttr(m, ba, b7)
	a = m.M
	y = eL
	goto a0
a2:
	eT = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	z = eT
	goto a3
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	S = Fn8941(m, e4, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if S == bc {
		ct = bc
		goto a7
	}
	bd = 0
	e5 = m.G5
	Fn8986(m, S, bd, bd, e5)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ct = bd
a7:
	aG = ar
	aH = 1166
	aI = ct
	aJ = 0
	goto i
aL:
	cE = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[100])))
	bm = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[101])))
	ff = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bm, ff)
	a = m.M
	if ad == 0 {
		goto a8
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cF < 1073741824 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ad {
		goto B
	}
	f = e
a:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c6 <= 1073741823 {
		goto ba
	}
	ag = d
	ah = f
	ai = f
	aj = c5
	goto M
aI:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto Z
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cw, fa)
	a = m.M
	if fb != 0 {
		goto bb
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	bj = 1167
	bk = cx
	goto Q
Z:
	bh = Fn8951(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	if bh != 0 {
		ac = bh
		goto aK
	}
	bj = 1167
	bk = 0
	goto Q
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aa:
	dx = 0
	F = e
	G = dx
	H = dv
	I = dw
	J = dx
	goto h
k:
	Fn8944(m, au, U, T, V)
	a = m.M
	F = k
	G = aB
	H = aC
	I = aD
	J = aE
	goto h
l:
	bw = 0
	aB = bw
	aC = aA
	aD = bw
	aE = bw
	goto k
C:
	du = 0
	aB = du
	aC = 1175
	aD = du
	aE = h
	goto k
ba:
	*(*int32)(unsafe.Add(a, uint32(f))) = c6 + 1
	ag = d
	ah = f
	ai = f
	aj = c5
	goto M
ab:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	Fn8912(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	fu = m.G16
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn8943(m, au, fv)
	a = m.M
	if fw != 0 {
		goto bc
	}
	aA = 1171
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cM = 0
	k = m.Env.PyObject_VectorcallMethod(m, fl, b+80, int32(-2147483646), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if k != 0 {
		goto be
	}
	dv = 1169
	dw = cM
	goto aa
ad:
	if 1073741823 < bn {
		goto ae
	}
	cK = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ae {
		goto B
	}
	f = e
	goto a
a8:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto af
	}
	fg = m.G20
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cH, fh)
	a = m.M
	if fi != 0 {
		goto bf
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = cI
bg:
	dv = 1168
	dw = cJ
	goto aa
a9:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	ae = ad
	bn = cG
	goto ad
bh:
	fj = *(*int32)(unsafe.Add(a, uint32(at)))
	ae = at
	bn = fj
	goto ad
af:
	at = Fn8951(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if at != 0 {
		goto bh
	}
	cJ = bi
	goto bg
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if e == ae {
		goto B
	}
	f = e
	goto a
be:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(au)+92))
	bo = fm
bi:
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	if B == 0 {
		goto bj
	}
	fn = m.G5
	if B != fn {
		goto bk
	}
bj:
	cR = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if cR != 0 {
		bo = cR
		goto bi
	}
	bp = 0
	T = bp
	U = bp
	V = bp
bl:
	fp = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[99])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cV == 0 {
		goto bm
	}
	fr = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, cU)
	a = m.M
	C = fr
bn:
	if C == 0 {
		goto ab
	}
	ft = m.Env.PyObject_SetItem(m, d, C, k)
	a = m.M
	if ft < 0 {
		goto ab
	}
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	if U == cY {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	if T == 0 {
		goto E
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	if V == 0 {
		f = k
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c3 {
		f = k
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c4
	if c4 != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = k
	goto a
bk:
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cS + 1
bo:
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cT + 1
bp:
	fo = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	T = B
	U = bq
	V = fo
	goto bl
bm:
	fs = m.Env.PyObject_GetAttr(m, c, cU)
	a = m.M
	C = fs
	goto bn
bc:
	br = m.G1
	Fn8953(m, br+87914, 1171, br+1770)
	a = m.M
	Fn9165(m, au, b+116, b+112, b+124)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[105])))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if c8 == 0 {
		goto bq
	}
	fy = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, bs, c7)
	a = m.M
	D = fy
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	aw = 1174
	if D == 0 {
		aA = aw
		goto l
	}
	fA = m.G1
	ax = m.Env.PyObject_Repr(m, D)
	a = m.M
	if ax == 0 {
		aA = aw
		goto l
	}
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[106])))
	fC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fD = m.G33
	if fC == fD {
		h = ax
		goto bs
	}
	c9 = Fn9176(m, ax, fB)
	a = m.M
	if c9 == 0 {
		aA = aw
		goto l
	}
	h = c9
bs:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	fE = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[99])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if dd == 0 {
		goto bt
	}
	fG = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	E = fG
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if E == 0 {
		goto C
	}
	fI = m.G1
	ay = m.Env.PyObject_Repr(m, E)
	a = m.M
	if ay == 0 {
		goto C
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[106])))
	fK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fL = m.G33
	if fK == fL {
		l = ay
		goto bv
	}
	de = Fn9176(m, ay, fJ)
	a = m.M
	if de == 0 {
		goto C
	}
	l = de
bv:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aj
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	bt = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	fP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	di = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dj = 25
	dk = 31
	dl = 2
	dm = 7
	az = Fn9168(m, b+80, 5, fP+fQ+93, di<<(uint(dj)%32)>>(uint(dk)%32)+int32(uint32(di)>>(uint(dl)%32))&dm|(dh<<(uint(dj)%32)>>(uint(dk)%32)+int32(uint32(dh)>>(uint(dl)%32))&dm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	if az != 0 {
		goto bw
	}
	aB = 0
	aC = aw
	aD = l
	aE = h
	goto k
bq:
	fz = m.Env.PyObject_GetAttr(m, bs, c7)
	a = m.M
	D = fz
	goto br
bt:
	fH = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	E = fH
	goto bu
bw:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	W = Fn8941(m, fS, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if W == bu {
		dt = bu
		goto bx
	}
	bv = 0
	fT = m.G5
	Fn8986(m, W, bv, bv, fT)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = bv
bx:
	aB = az
	aC = 1177
	aD = dt
	aE = 0
	goto k
}
func Fn12170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, bs, es, ae, bt, aK, bu, aL, bv, et, eu, aM, bw, aN, bx int32
	var af, ev, ew, ex, ey, ez, by, aO, aP, bz, eA, bA, bB, aQ, H, I int32
	var eB, eC, eD, eE, bC, aR, c, bD, r, eF, aS, w, eG, bE, aT, bF int32
	var aU, bG, eH, x, g, l, bH, eI, eJ, d, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, s, aV, bR, J, bS, K, bT, p, e, bU, eK, aW, eL int32
	var R, bV, bW, eM, eN, eO, bX, f, eP, eQ, eR, eS, bY, eT, bZ, aX int32
	var b0, aY, aZ, b1, b2, a0, b3, eU, S, b4, a1, a2, b5, eV, b6, a3 int32
	var L, eW, eX, eY, ag, a4, b7, a5, b8, eZ, b9, a6, ca, e0, cb, T int32
	var a7, e1, ah, cc, cd, e2, e3, ai, ce, cf, cg, ch, ci, cj, a8, ck int32
	var cl, e4, e5, aj, cm, cn, co, cp, ak, cq, cr, cs, al, ct, cu, cv int32
	var am, cw, cx, cy, an, cz, cA, cB, cC, cD, cE, cF, t, e6, a9, y int32
	var e7, cG, ba, cH, bb, cI, e8, ao, h, i, cJ, e9, fa, U, cK, cL int32
	var bc, cM, ap, cN, cO, cP, cQ, cR, cS, cT, fb, fc, fd, cU, cV, bd int32
	var V, fe, z, u, ff, cW, fg, fh, fi, fj, fk, be, cX, bf, cY, fl int32
	var cZ, bg, c0, fm, fn, bh, fo, aq, c1, ar, c2, c3, c4, as, c5, c6 int32
	var c7, c8, c9, da, db, fp, fq, fr, dc, at, dd, de, df, dg, au, dh int32
	var di, fs, dj, ft, dk, fu, fv, A, W, dl, dm, dn, do, N, fw, bi int32
	var B, fx, dp, bj, dq, bk, dr, fy, av, n, o, ds, fz, fA, O, dt int32
	var du, dv, dw, aw, dx, dy, dz, dA, dB, dC, dD, dE, ax, dF, fB, ay int32
	var C, v, fC, dG, fD, fE, fF, fG, fH, bl, dH, dI, bm, fI, dJ, bn int32
	var dK, fJ, fK, bo, dL, dM, fL, fM, az, dN, dO, X, dP, aA, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, fN, bp, fO, fP, dY, dZ, d0, P, d1, Q int32
	var d2, aB, d3, d4, d5, d6, Y, d7, d8, j, k, aC, d9, ea, Z, aa int32
	var aD, eb, ec, aE, ed, ee, ef, bq, br, D, E, F, eg, eh, G, q int32
	var aF, ei, ej, aG, ek, el, ab, aH, fQ, fR, fS, aI, em, en, aJ, eo int32
	var ep, eq, ac, ad int32
	var fT int64
	_, _, _, _, _ = ex, e3, fd, fr, fS
	er = m.G0
	b = er - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bs = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = es
	fT = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fT
	if l3 == 0 {
		goto ab
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto i
	}
	if ae == 0 {
		goto ab
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto ac
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 58971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29282
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, af+107279, b+32)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	eq = m.G1
	Fn11890(m, eq+58946, 491, eq+1278)
	a = m.M
	ac = 0
	ad = b
k:
	m.G0 = ad + 128
	return ac
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto j
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH + 58971
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH + 29282
	fQ = m.G16
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aH+107279, b+64)
	a = m.M
	goto i
aA:
	ab = H + 2
	goto c
aB:
	ab = H + 3
	goto c
l:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aS = eF
aC:
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	if w == 0 {
		goto aD
	}
	eG = m.G5
	if w != eG {
		goto aE
	}
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bE != 0 {
		aS = bE
		goto aC
	}
	aT = 0
	x = aT
	g = aT
	l = aT
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, eJ, b+88, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto ad
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if d == 0 {
		goto aH
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if g == bK {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if l == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ == 0 {
		goto ae
	}
b:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	a9 = e6
aI:
	y = *(*int32)(unsafe.Add(a, uint32(a9)))
	if y == 0 {
		goto aJ
	}
	e7 = m.G5
	if y != e7 {
		goto aK
	}
aJ:
	cG = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cG != 0 {
		a9 = cG
		goto aI
	}
	ba = 0
	ao = ba
	h = ba
	i = ba
aL:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
aM:
	if d == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fa, b+88, int32(-2147483646), int32(0))
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	if U == bc {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ao
	if ap == 0 {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	if h == 0 {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i == 0 {
		D = d
		E = U
		F = b
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		D = d
		E = U
		F = b
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		D = d
		E = U
		F = b
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	D = d
	E = U
	F = b
n:
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		G = E
		q = F
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eh
	if eh != 0 {
		G = E
		q = F
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	G = E
	q = F
y:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if aF == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if aG == 0 {
		ac = G
		ad = q
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ek {
		ac = G
		ad = q
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = el
	if el != 0 {
		ac = G
		ad = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ac = G
	ad = q
	goto k
ag:
	by = (2 - l2) & 3
	if by == 0 {
		aQ = l2
		goto aO
	}
	aO = l2
	aP = b + 104 + l2<<2
	bz = by
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eA == 0 {
		ab = aO
		goto c
	}
	bA = aO + 1
	bB = bz + -1
	if bB != 0 {
		aO = bA
		aP = aP + 4
		bz = bB
		goto aP
	}
	aQ = bA
aO:
	if uint32(l2+1) < 3 {
		goto l
	}
	H = aQ
	I = b + 104 + aQ<<2
aQ:
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if eB == 0 {
		ab = H
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eC != 0 {
		goto aR
	}
	ab = H + 1
	goto c
ax:
	ey = m.G1
	ez = Fn12076(m, l3, bt, b+88, b+104, l2, ae, ey+58971)
	a = m.M
	if ez < 0 {
		goto i
	}
	goto ag
ab:
	if l2 != 2 {
		goto az
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	goto l
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	et = m.G1
	eu = Fn12076(m, l3, bt, b+88, b+104, l2, ae, et+58971)
	a = m.M
	if eu < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bu + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	goto ac
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eD == 0 {
		goto aA
	}
	eE = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eE == 0 {
		goto aB
	}
	bC = H + 4
	if bC != 2 {
		H = bC
		I = I + 16
		goto aQ
	}
	goto l
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bF + 1
aW:
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
aX:
	eH = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	g = aU
	l = eH
	goto aF
ah:
	if bq == 0 {
		G = br
		q = b
		goto y
	}
	D = bq
	E = br
	F = b
	goto n
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == 0 {
		goto A
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto A
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	ef = m.G1
	Fn11890(m, ef+58946, aa, ef+1278)
	a = m.M
	bq = Z
	br = 0
	goto ah
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		Z = j
		aa = k
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		Z = j
		aa = k
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		Z = j
		aa = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	Z = j
	aa = k
	goto d
C:
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = x
	if aB == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	Y = 0
	if l == Y {
		j = Y
		k = Q
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		j = Y
		k = Q
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		j = Y
		k = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = Y
	k = Q
	goto a
ae:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
aH:
	s = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s != 0 {
		goto aY
	}
	bR = 0
	p = bR
	e = bR
F:
	bU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[117])))
	aW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[118])))
	eL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aW, eL)
	a = m.M
	if R == 0 {
		goto aZ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		f = R
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bV + 1
	f = R
ai:
	if e == f {
		ah = 1
		goto G
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+84))
	if -1 < eQ {
		goto H
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eR&64 == 0 {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if -1 < bY {
		goto aj
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eT&64 == 0 {
		goto aj
	}
	bZ = 1
	if e == f {
		S = bZ
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX == 0 {
		goto a0
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if 1 <= b0 {
		goto a1
	}
	b4 = 0
a2:
	ah = b4
G:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto ak
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	if s == 0 {
		goto al
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if e2 == p {
		goto al
	}
	e3 = m.Env.PyException_SetTraceback(m, s, p)
	a = m.M
al:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if ai == 0 {
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ce {
		goto I
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	if cf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if e == 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if p == 0 {
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto K
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	if ah != 0 {
		goto a3
	}
	Q = 506
	goto C
aY:
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bS + 1
a4:
	K = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	if K == 0 {
		p = 0
		e = J
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		p = K
		e = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT + 1
	p = K
	e = J
	goto F
aZ:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a5
	}
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bW, eN)
	a = m.M
	if eO == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bX = Fn11897(m, aW)
	a = m.M
	if bX != 0 {
		f = bX
		goto ai
	}
a6:
	Q = 507
	goto C
H:
	e1 = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	ah = e1
	goto G
aj:
	if bY&67108864 == 0 {
		goto H
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a1 {
		goto a7
	}
	a7 = 0
am:
	ah = a7
	goto G
e:
	b4 = S
	goto a2
a0:
	a0 = e
a8:
	if a0 == 0 {
		goto a9
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if b3 != f {
		a0 = b3
		goto a8
	}
	S = bZ
	goto e
a1:
	aY = aX + 16
	aZ = b0 + -1
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b2 = base.B2i32(b1 == f)
	if b1 == f {
		S = b2
		goto e
	}
	if aZ != 0 {
		aY = aY + 4
		aZ = aZ + -1
		goto ba
	}
	S = b2
	goto e
a9:
	eU = m.G23
	S = base.B2i32(f == eU)
	goto e
a7:
	a2 = f + 16
	b5 = a1
bb:
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if e == eV {
		goto bc
	}
	b6 = b5 + -1
	if b6 != 0 {
		a2 = a2 + 4
		b5 = b6
		goto bb
	}
	a3 = 0
bd:
	L = *(*int32)(unsafe.Add(a, uint32(f+16+a3<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+84))
	if -1 < eX {
		goto f
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if eY&64 == 0 {
		goto f
	}
	ag = 1
	if e == L {
		T = ag
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a4 == 0 {
		goto be
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if b7 < 1 {
		goto f
	}
	a5 = a4 + 16
	b8 = b7
bf:
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eZ == L {
		T = ag
		goto g
	}
	b9 = b8 + -1
	if b9 == 0 {
		goto f
	}
	a5 = a5 + 4
	b8 = b9
	goto bf
bc:
	a7 = 1
	goto am
g:
	a7 = T
	goto am
bg:
	T = 0
	goto g
f:
	cb = a3 + 1
	if cb != a1 {
		a3 = cb
		goto bd
	}
	goto bg
be:
	a6 = e
bh:
	if a6 == 0 {
		goto bi
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if ca != L {
		a6 = ca
		goto bh
	}
	T = ag
	goto g
bi:
	e0 = m.G23
	if L == e0 {
		T = ag
		goto g
	}
	goto f
a3:
	ck = m.G1
	Fn11890(m, ck+58946, 506, ck+1278)
	a = m.M
	Fn12089(m, r, b+116, b+120, b+124)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, e5, b+88, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto an
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aj == 0 {
		Q = 508
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto ao
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cp
	if cp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		goto L
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == cs {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == cv {
		goto N
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = x
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	if an == cz {
		goto O
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	if g == 0 {
		goto P
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if l == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto b
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		goto b
	}
	goto ae
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cH + 1
bk:
	bb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cI {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cI + 1
bl:
	e8 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	ao = y
	h = bb
	i = e8
	goto aL
m:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	V = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fe = m.G34
	if V == bd {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(V)+4))
	u = *(*int32)(unsafe.Add(a, uint32(fe)))
	if z != u {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	ar = V
bn:
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	as = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ao
	if as == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if i == 0 {
		goto T
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto T
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	if d != 0 {
		goto bo
	}
	db = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = db + 9606
	fp = m.G43
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, db+10711, b)
	a = m.M
	d1 = 0
bp:
	j = d1
	k = 519
	goto a
aN:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT + 9606
	fb = m.G43
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, cT+10711, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto m
bo:
	fs = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[120])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if dk == 0 {
		goto bq
	}
	fu = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	A = fu
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if A != 0 {
		goto bs
	}
	Z = d
	aa = 519
	goto d
o:
	dc = *(*int32)(unsafe.Add(a, uint32(t)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ao
	if at == 0 {
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if h == 0 {
		goto V
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	au = 514
	if i == 0 {
		j = d
		k = au
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		j = d
		k = au
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		j = d
		k = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = d
	k = au
	goto a
bm:
	ff = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ff)+84))
	if cW&67108864 == 0 {
		goto bt
	}
	fg = Fn12088(m, z, u)
	a = m.M
	bh = fg
ap:
	if bh == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)+88))
	aq = fo
aq:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = c1
	if aq == c1 {
		goto Q
	}
	ar = aq
	goto bn
bt:
	fh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto p
	}
	if -1 < cW {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if fj&1073741824 == 0 {
		goto p
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if fk&64 == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if be == 0 {
		goto bu
	}
	cX = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cX < 1 {
		goto o
	}
	bf = be + 16
	cY = cX
bv:
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fl == u {
		aq = V
		goto aq
	}
	cZ = cY + -1
	if cZ == 0 {
		goto o
	}
	bf = bf + 4
	cY = cZ
	goto bv
p:
	fn = m.Env.PyErr_GivenExceptionMatches(m, z, u)
	a = m.M
	bh = fn
	goto ap
bu:
	bg = z
bw:
	if bg == 0 {
		goto bx
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if c0 != u {
		bg = c0
		goto bw
	}
	aq = V
	goto aq
bx:
	fm = m.G23
	bh = base.B2i32(u == fm)
	goto ap
bq:
	fv = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	A = fv
	goto br
bs:
	W = Fn12164(m, d, A, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if W == 0 {
		d1 = d
		goto bp
	}
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto as
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bi = fw
by:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	if B == 0 {
		goto bz
	}
	fx = m.G5
	if B != fx {
		goto bA
	}
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if dp != 0 {
		bi = dp
		goto by
	}
	bj = 0
	av = bj
	n = bj
	o = bj
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	O = m.Env.PyObject_VectorcallMethod(m, fA, b+88, int32(-2147483646), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto at
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dv
	if O == dv {
		goto bD
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = av
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	if aw == dx {
		goto W
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	if o == 0 {
		goto X
	}
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto X
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	if dB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if n == 0 {
		P = O
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		P = O
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dD
	if dD != 0 {
		P = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	P = O
h:
	bq = W
	br = P
	goto ah
bA:
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dq + 1
bE:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dr + 1
bF:
	fy = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	av = B
	n = fy
	o = bk
	goto bB
bD:
	dE = 521
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	dF = *(*int32)(unsafe.Add(a, uint32(N)+88))
	fB = m.G34
	if dF == ax {
		X = dE
		goto q
	}
	if O != 0 {
		goto bG
	}
	ay = 521
bH:
	C = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	v = *(*int32)(unsafe.Add(a, uint32(fB)))
	if C == v {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fC)+84))
	if dG&67108864 == 0 {
		goto bI
	}
	fD = Fn12088(m, C, v)
	a = m.M
	bo = fD
au:
	if bo != 0 {
		goto r
	}
	X = ay
q:
	dP = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = av
	if aA == 0 {
		goto Y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto Y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	if o == 0 {
		goto Z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto Z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if n == 0 {
		goto aa
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto aa
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	j = W
	k = X
	goto a
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11849(m, fN)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11849(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	fP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11849(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	Fn12084(m, N, o, av, n)
	a = m.M
	dY = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		P = dY
		goto h
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = dZ + 1
	P = d0
	goto h
bG:
	ay = 514
	goto bH
r:
	dL = m.G1
	Fn11890(m, dL+58946, ay, dL+1278)
	a = m.M
	Fn12089(m, N, b+120, b+124, b+116)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	az = m.Env.PyObject_VectorcallMethod(m, fM, b+88, int32(-2147483646), int32(0))
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if az != 0 {
		goto bJ
	}
	X = 523
	goto q
bI:
	fE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto s
	}
	if -1 < dG {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if fG&1073741824 == 0 {
		goto s
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if fH&64 == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bl == 0 {
		goto bL
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if dH < 1 {
		X = dE
		goto q
	}
	dI = dH
	bm = bl + 16
bM:
	fI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fI == v {
		goto r
	}
	dJ = dI + -1
	if dJ != 0 {
		dI = dJ
		bm = bm + 4
		goto bM
	}
	X = ay
	goto q
s:
	fK = m.Env.PyErr_GivenExceptionMatches(m, C, v)
	a = m.M
	bo = fK
	goto au
bL:
	bn = C
bN:
	if bn == 0 {
		goto bO
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if dK != v {
		bn = dK
		goto bN
	}
	goto r
bO:
	fJ = m.G23
	bo = base.B2i32(v == fJ)
	goto au
}
func Fn12414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, d2, c, d3, aE, aF, a9, aG, d4, d5, z, aq, d6, d7, d8, ar int32
	var ba, f, d9, bb, ea, bc, eb, as, ec, ed, ee, bd, be, ef, b, bf int32
	var bg, eg, aH, eh, Q, bh, bi, ei, ej, ek, bj, q, el, bk, em, bl int32
	var en, eo, R, aI, bm, bn, bo, ep, aJ, eq, S, bp, bq, er, es, et int32
	var br, r, eu, bs, ev, bt, ew, ex, at, bu, bv, A, ey, ez, T, U int32
	var bw, bx, aK, aL, by, bz, au, B, w, av, bA, h, bB, bC, bD, bE int32
	var bF, bG, eA, eB, eC, eD, bH, bI, bJ, bK, bL, eE, aM, bM, eF, eG int32
	var bN, bO, eH, aN, eI, V, bP, bQ, eJ, eK, eL, bR, s, eM, bS, eN int32
	var bT, eO, eP, W, bU, bV, bW, bX, bY, eQ, aO, eR, X, bZ, b0, eS int32
	var eT, eU, b1, t, eV, b2, eW, b3, eX, eY, aw, b4, b5, C, eZ, e0 int32
	var Y, Z, b6, b7, aP, aQ, b8, b9, ax, D, x, ay, ca, i, cb, cc int32
	var cd, ce, cf, cg, e1, e2, e3, e4, ch, ci, cj, ck, e5, aR, cl, e6 int32
	var e7, cm, cn, e8, aS, e9, aa, co, cp, fa, fb, fc, cq, u, fd, cr int32
	var fe, cs, ff, fg, J, ct, cu, fh, fi, ab, ac, cv, cw, aT, aU, cx int32
	var cy, az, E, y, aA, cz, j, cA, cB, cC, cD, cE, cF, fj, fk, fl int32
	var fm, cG, cH, cI, cJ, fn, aV, cK, fo, fp, cL, k, fq, fr, fs, ft int32
	var cM, fu, l, fv, fw, fx, fy, cN, cO, cP, cQ, fz, aW, cR, fA, fB int32
	var n, fC, fD, fE, fF, cS, cT, cU, cV, fG, aX, cW, fH, fI, cX, cY int32
	var cZ, e, fJ, fK, fL, fM, c0, c1, fN, fO, fP, fQ, c2, c3, c4, c5 int32
	var c6, o, fR, fS, fT, fU, c7, c8, fV, aY, c9, fW, fX, da, db, dc int32
	var p, fY, fZ, f0, f1, dd, de, df, dg, dh, di, aZ, dj, dk, a0, dl int32
	var dm, dn, do, f2, dp, dq, dr, ds, dt, du, a1, dv, dw, a2, dx, dy int32
	var dz, dA, f3, dB, ad, ae, af, ag, aB, a3, a4, a5, a6, dC, dD, a7 int32
	var dE, dF, v, F, dG, dH, dI, g, dJ, dK, dL, dM, dN, K, L, N int32
	var O, P, dO, dP, ah, ai, aj, ak, al, am, an, ao, dQ, dR, G, H int32
	var aC, dS, dT, dU, dV, dW, d, dX, dY, I, aD, dZ, d0, d1, ap int32
	var f4 int64
	_, _ = d8, ee
	a8 = 0
	d2 = m.G0
	c = d2 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a8
	d3 = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(d3)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f4
	if l3 == a8 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto d
	}
	if aE == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 59773
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as + 107899
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, as+107279, c)
	a = m.M
d:
	d1 = m.G1
	Fn12358(m, d1+59768, 247, d1+3254)
	a = m.M
	ap = 0
e:
	m.G0 = c + 64
	return ap
w:
	if b == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 1
aA:
	bg = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[123])))
	aH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[124])))
	eh = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aH, eh)
	a = m.M
	if Q == 0 {
		goto aB
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		q = Q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
	q = Q
x:
	el = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[125])))
	em = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bl == 0 {
		goto aC
	}
	en = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, q, bk)
	a = m.M
	R = en
aD:
	aI = 249
	if R == 0 {
		dL = q
		dM = aI
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto z
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[123])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[124])))
	eq = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aJ, eq)
	a = m.M
	if S == 0 {
		goto aE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bp {
		r = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bp + 1
	r = S
A:
	eu = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[126])))
	ev = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bt == 0 {
		goto aF
	}
	ew = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, r, bs)
	a = m.M
	at = ew
aG:
	if at == 0 {
		dK = r
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto aH
	}
	K = 0
	L = R
	N = at
	O = aI
	P = b
g:
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dO {
		ah = K
		ai = L
		aj = N
		ak = O
		goto h
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dP
	if dP != 0 {
		ah = K
		ai = L
		aj = N
		ak = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ah = K
	ai = L
	aj = N
	ak = O
h:
	if ah == 0 {
		G = ai
		H = aj
		aC = ak
		goto i
	}
	al = ah
	am = ai
	an = aj
	ao = ak
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		G = am
		H = an
		aC = ao
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		G = am
		H = an
		aC = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	G = am
	H = an
	aC = ao
i:
	if G == 0 {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto j
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	if H == 0 {
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dU {
		goto k
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	if dV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	dW = m.G1
	Fn12358(m, dW+59768, aC, dW+3254)
	a = m.M
	d = 0
a:
	dX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dX {
		I = d
		goto l
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	if dY != 0 {
		I = d
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	I = d
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aD == 0 {
		ap = I
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dZ {
		ap = I
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	if d0 != 0 {
		ap = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ap = I
	goto e
aI:
	ef = m.Env.PyObject_GetAttr(m, f, bb)
	a = m.M
	b = ef
	goto w
aJ:
	if z == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
m:
	d9 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[122])))
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bc == 0 {
		goto aI
	}
	eb = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, f, bb)
	a = m.M
	b = eb
	goto w
u:
	if l2 != 1 {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	f = ar
	goto m
v:
	aG = 0
	d4 = m.G1
	d5 = Fn12398(m, l3, l1+l2<<2, c+56, aG, c+52, l2, aE, d4+59773, aG)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d5 < aG {
		goto aJ
	}
	if l2 != 0 {
		f = z
		goto m
	}
	if z != 0 {
		f = z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq + 59773
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq + 107899
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aq+107279, c+32)
	a = m.M
	goto d
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a9 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	goto v
y:
	dN = 0
	K = dL
	L = dN
	N = dN
	O = dM
	P = b
	goto g
E:
	dL = 0
	dM = 249
	goto y
B:
	K = dK
	L = R
	N = 0
	O = aI
	P = b
	goto g
F:
	dK = 0
	goto B
b:
	dJ = m.G1
	Fn12358(m, dJ+59768, g, dJ+3254)
	a = m.M
	d = 0
	goto a
c:
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	dI = m.G1
	Fn12358(m, dI+59768, F, dI+3254)
	a = m.M
	d = 0
	goto a
H:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if bJ == 0 {
		goto aM
	}
	eE = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[127])))
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bM {
		d = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bM + 1
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[127])))
	d = eG
	goto a
az:
	bI = m.G1
	Fn12358(m, bI+59768, 248, bI+3254)
	a = m.M
	I = 0
	goto l
aB:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aN
	}
	ei = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bi, ej)
	a = m.M
	if ek == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bj = Fn12360(m, aH)
	a = m.M
	if bj == 0 {
		goto E
	}
	q = bj
	goto x
aC:
	eo = m.Env.PyObject_GetAttr(m, q, bk)
	a = m.M
	R = eo
	goto aD
aE:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aO
	}
	er = m.G20
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bq, es)
	a = m.M
	if et == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	br = Fn12360(m, aJ)
	a = m.M
	if br == 0 {
		goto F
	}
	r = br
	goto A
aF:
	ex = m.Env.PyObject_GetAttr(m, r, bs)
	a = m.M
	at = ex
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = R
	ey = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ez = m.G32
	if ey == ez {
		goto aP
	}
	au = c + 60
	B = b
	w = 0
	av = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	bA = 0
	h = Fn12357(m, B, au, av, bA)
	a = m.M
	if w == bA {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if h != 0 {
		goto aQ
	}
	g = 249
	goto b
aP:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bw + 1
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
aS:
	aK = 2
	aL = c + 56
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		au = aL
		B = T
		w = U
		av = aK
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	if bz != 0 {
		au = aL
		B = T
		w = U
		av = aK
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	au = aL
	B = T
	w = U
	av = aK
	goto n
aQ:
	eA = m.G26
	if h == eA {
		goto L
	}
	eB = m.G14
	if h == eB {
		goto L
	}
	eC = m.G5
	if h != eC {
		goto aT
	}
L:
	eD = m.G26
	bJ = base.B2i32(h == eD)
	goto H
aT:
	bH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bH {
		bJ = bH
		goto H
	}
	v = h
	F = 249
	goto c
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bN + 1
aU:
	bO = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[123])))
	aN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[124])))
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aN, eI)
	a = m.M
	if V == 0 {
		goto aV
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		s = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bP + 1
	s = V
M:
	eM = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[128])))
	eN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bT == 0 {
		goto aW
	}
	eO = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, s, bS)
	a = m.M
	W = eO
aX:
	bU = 251
	bV = 0
	if W != 0 {
		goto aY
	}
	ad = s
	ae = b
	af = bU
	ag = bV
f:
	aB = ad
	a3 = ae
	a4 = 0
	a5 = af
	a6 = ag
aZ:
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto N
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
N:
	a7 = 0
	if a6 == a7 {
		ah = a3
		ai = a7
		aj = a4
		ak = a5
		goto h
	}
	K = a3
	L = a7
	N = a4
	O = a5
	P = a6
	goto g
O:
	dF = 0
	al = b
	am = dF
	an = dF
	ao = 251
	goto D
aV:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a0
	}
	eJ = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bQ, eK)
	a = m.M
	if eL == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bR = Fn12360(m, aN)
	a = m.M
	if bR == 0 {
		goto O
	}
	s = bR
	goto M
aW:
	eP = m.Env.PyObject_GetAttr(m, s, bS)
	a = m.M
	W = eP
	goto aX
P:
	al = b
	am = dE
	an = W
	ao = 251
	goto D
Q:
	dE = 0
	goto P
aY:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	bY = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[123])))
	aO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[124])))
	eR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, aO, eR)
	a = m.M
	if X == 0 {
		goto a1
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		t = X
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ + 1
	t = X
S:
	eV = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[129])))
	eW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if b3 == 0 {
		goto a2
	}
	eX = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, t, b2)
	a = m.M
	aw = eX
a3:
	if aw != 0 {
		goto a4
	}
	aB = t
	a3 = b
	a4 = W
	a5 = bU
	a6 = bV
	goto aZ
a1:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto a5
	}
	eS = m.G20
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, b0, eT)
	a = m.M
	if eU == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	b1 = Fn12360(m, aO)
	a = m.M
	if b1 == 0 {
		goto Q
	}
	t = b1
	goto S
a2:
	eY = m.Env.PyObject_GetAttr(m, t, b2)
	a = m.M
	aw = eY
	goto a3
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C == 0 {
		dE = aw
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = W
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = m.G32
	if eZ == e0 {
		goto a6
	}
	ax = c + 60
	D = b
	x = 0
	ay = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	ca = 0
	i = Fn12357(m, D, ax, ay, ca)
	a = m.M
	if x == ca {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	if i != 0 {
		goto a7
	}
	g = 251
	goto b
a6:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6 + 1
a8:
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7 + 1
a9:
	aP = 2
	aQ = c + 56
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		ax = aQ
		D = Y
		x = Z
		ay = aP
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		ax = aQ
		D = Y
		x = Z
		ay = aP
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ax = aQ
	D = Y
	x = Z
	ay = aP
	goto p
a7:
	e1 = m.G26
	if i == e1 {
		goto W
	}
	e2 = m.G14
	if i == e2 {
		goto W
	}
	e3 = m.G5
	if i != e3 {
		goto ba
	}
W:
	e4 = m.G26
	ci = base.B2i32(i == e4)
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if ci == 0 {
		goto bc
	}
	e5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[130])))
	cl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cl {
		d = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cl + 1
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[130])))
	d = e7
	goto a
ba:
	ch = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ch {
		ci = ch
		goto bb
	}
	v = i
	F = 251
	goto c
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 1
bd:
	cn = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[123])))
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[124])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aS, e9)
	a = m.M
	if aa == 0 {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		u = aa
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = co + 1
	u = aa
Y:
	fd = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[131])))
	fe = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cs == 0 {
		goto bf
	}
	ff = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, u, cr)
	a = m.M
	J = ff
bg:
	if J != 0 {
		goto bh
	}
	ad = b
	ae = 0
	af = 253
	ag = u
	goto f
Z:
	dB = 0
	ad = b
	ae = dB
	af = 253
	ag = dB
	goto f
be:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bi
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cp, fb)
	a = m.M
	if fc == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cq = Fn12360(m, aS)
	a = m.M
	if cq == 0 {
		goto Z
	}
	u = cq
	goto Y
bf:
	fg = m.Env.PyObject_GetAttr(m, u, cr)
	a = m.M
	J = fg
	goto bg
bh:
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = m.G32
	if fh == fi {
		goto bj
	}
	az = c + 60
	E = b
	y = 0
	aA = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	cz = 0
	j = Fn12357(m, E, az, aA, cz)
	a = m.M
	if y == cz {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto ab
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	if j != 0 {
		goto bk
	}
	g = 253
	goto b
bj:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv + 1
bl:
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw + 1
bm:
	aT = 2
	aU = c + 56
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cx {
		az = aU
		E = ab
		y = ac
		aA = aT
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	if cy != 0 {
		az = aU
		E = ab
		y = ac
		aA = aT
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	az = aU
	E = ab
	y = ac
	aA = aT
	goto r
bk:
	fj = m.G26
	if j == fj {
		goto ad
	}
	fk = m.G14
	if j == fk {
		goto ad
	}
	fl = m.G5
	if j != fl {
		goto bn
	}
ad:
	fm = m.G26
	cH = base.B2i32(j == fm)
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if cH == 0 {
		goto bp
	}
	fn = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[132])))
	cK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cK {
		d = aV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cK + 1
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[132])))
	d = fp
	goto a
bn:
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cG {
		cH = cG
		goto bo
	}
	v = j
	F = 253
	goto c
bp:
	cL = m.Env.PyObject_Size(m, f)
	a = m.M
	if cL == -1 {
		g = 256
		goto b
	}
	if cL < 4 {
		goto bq
	}
	k = Fn12415(m, f, 0)
	a = m.M
	if k != 0 {
		goto br
	}
	g = 257
	goto b
af:
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto ag
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if dr == 0 {
		goto bs
	}
	du = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[133])))
	dv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741824 <= dv {
		d = a1
		goto a
	}
	dy = dv
	dz = a1
	dA = du + 1037868
bt:
	*(*int32)(unsafe.Add(a, uint32(dz))) = dy + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	d = f3
	goto a
ah:
	ad = dp
	ae = 0
	af = 265
	ag = dq
	goto f
ai:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	if da != 0 {
		goto bu
	}
	p = Fn12415(m, f, 3)
	a = m.M
	if p == 0 {
		g = c6
		goto b
	}
	fY = m.G26
	if p == fY {
		goto ak
	}
	fZ = m.G14
	if p == fZ {
		goto ak
	}
	f0 = m.G5
	if p != f0 {
		goto bv
	}
ak:
	f1 = m.G26
	df = base.B2i32(p == f1)
bw:
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	if df == 0 {
		goto bx
	}
bu:
	di = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[134])))
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= dj {
		d = aZ
		goto a
	}
	dm = dj
	dn = aZ
	do = di + 1037872
by:
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(do)))
	d = f2
	goto a
t:
	fV = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[135])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c9 {
		d = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c9 + 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[135])))
	d = fX
	goto a
am:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto an
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	if cZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	e = Fn12415(m, f, 1)
	a = m.M
	if cX != 0 {
		goto bz
	}
	if e != 0 {
		goto bA
	}
	g = 260
	goto b
bq:
	fu = m.Env.PyObject_Size(m, f)
	a = m.M
	switch fu + 1 {
	case 0:
		g = 266
		goto b
	default:
		goto t
	case 3:
		goto bB
	}
br:
	fq = m.G26
	if k == fq {
		goto ao
	}
	fr = m.G14
	if k == fr {
		goto ao
	}
	fs = m.G5
	if k != fs {
		goto bC
	}
ao:
	ft = m.G26
	cX = base.B2i32(k == ft)
	goto am
bC:
	cM = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cM {
		cX = cM
		goto am
	}
	v = k
	F = 257
	goto c
bB:
	l = Fn12415(m, f, 0)
	a = m.M
	if l == 0 {
		g = 267
		goto b
	}
	fv = m.G26
	if l == fv {
		goto ap
	}
	fw = m.G14
	if l == fw {
		goto ap
	}
	fx = m.G5
	if l != fx {
		goto bD
	}
ap:
	fy = m.G26
	cO = base.B2i32(l == fy)
bE:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto aq
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	if cO != 0 {
		goto bF
	}
	fz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[133])))
	cR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cR {
		d = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cR + 1
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[133])))
	d = fB
	goto a
bD:
	cN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cN {
		cO = cN
		goto bE
	}
	v = l
	F = 267
	goto c
bF:
	n = Fn12415(m, f, 1)
	a = m.M
	if n == 0 {
		g = 270
		goto b
	}
	fC = m.G26
	if n == fC {
		goto ar
	}
	fD = m.G14
	if n == fD {
		goto ar
	}
	fE = m.G5
	if n != fE {
		goto bG
	}
ar:
	fF = m.G26
	cT = base.B2i32(n == fF)
bH:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto as
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if cT != 0 {
		goto t
	}
	fG = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[134])))
	cW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cW {
		d = aX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cW + 1
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[134])))
	d = fI
	goto a
bG:
	cS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cS {
		cT = cS
		goto bH
	}
	v = n
	F = 270
	goto c
bz:
	if e != 0 {
		goto bI
	}
	g = 261
	goto b
bA:
	fJ = m.G26
	if e == fJ {
		goto at
	}
	fK = m.G14
	if e == fK {
		goto at
	}
	fL = m.G5
	if e != fL {
		goto bJ
	}
at:
	fM = m.G26
	dr = base.B2i32(e == fM)
	goto af
bJ:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if c0 <= c1 {
		dr = c1
		goto af
	}
	ad = e
	ae = 0
	af = 260
	ag = c0
	goto f
bI:
	fN = m.G26
	if e == fN {
		goto au
	}
	fO = m.G14
	if e == fO {
		goto au
	}
	fP = m.G5
	if e != fP {
		goto bK
	}
au:
	fQ = m.G26
	c3 = base.B2i32(e == fQ)
bL:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto av
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	if c3 != 0 {
		goto t
	}
	c6 = 265
	o = Fn12415(m, f, 2)
	a = m.M
	if o == 0 {
		g = c6
		goto b
	}
	fR = m.G26
	if o == fR {
		goto aw
	}
	fS = m.G14
	if o == fS {
		goto aw
	}
	fT = m.G5
	if o != fT {
		goto bM
	}
aw:
	fU = m.G26
	da = base.B2i32(o == fU)
	goto ai
bK:
	c2 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= c2 {
		c3 = c2
		goto bL
	}
	v = e
	F = 261
	goto c
bM:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if c7 <= c8 {
		da = c8
		goto ai
	}
	dp = o
	dq = c7
	goto ah
bx:
	dk = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[136])))
	dl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dl {
		d = a0
		goto a
	}
	dm = dl
	dn = a0
	do = dk + 1037884
	goto by
bv:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if de < dd {
		dp = p
		dq = dd
		goto ah
	}
	df = de
	goto bw
bs:
	dw = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[137])))
	dx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dx {
		d = a2
		goto a
	}
	dy = dx
	dz = a2
	dA = dw + 1037880
	goto bt
}
func Fn12515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, d7, d8, d9, ea, bl, bm int64
	var eb, b, aV, ec, as, bn, aW, bo, aX, bp, aY, bq, aZ, br, ed, ee int32
	var a0, bs, a1, bt, a2, bu, a3, bv, at, ef, eg, eh, ei, ej, bw, bx int32
	var a4, by, a5, ek, bz, bA, a6, S, T, el, em, en, eo, bB, bC, c int32
	var j, bD, a7, i, a8, ep, eq, er, k, bE, bF, bG, bH, es, et, U int32
	var a9, bI, bJ, bK, eu, ev, ew, ex, ey, ez, eA, eB, bL, bM, eC, V int32
	var ba, e, bN, bO, bP, bb, eD, eE, eF, au, f, bQ, bR, bS, eG, av int32
	var eH, eI, eJ, bT, eK, bU, bV, eL, eM, eN, eO, bW, bX, eP, bY, bZ int32
	var eQ, b0, eR, b1, eS, b2, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var bc, e3, b3, b4, e4, b5, b6, e5, e6, e7, b7, e8, b8, b9, e9, fa int32
	var ca, fb, fc, fd, cb, cc, fe, cd, ff, ce, fg, cf, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, p, bd, d, cg, ch, fr, ci, aw, fs, ft int32
	var fu, cj, g, ck, fv, cl, cm, cn, ax, fw, fx, co, cp, cq, fy, fz int32
	var fA, fB, D, fC, fD, l, cr, cs, E, F, ct, fE, cu, ad, ae, af int32
	var ag, ah, cv, cw, cx, ay, fF, fG, cy, fH, fI, fJ, fK, G, fL, fM int32
	var n, cz, cA, cB, fN, cC, cD, cE, az, fO, fP, cF, fQ, fR, fS, fT int32
	var H, fU, fV, u, cG, cH, ai, fW, fX, fY, fZ, cI, cJ, cK, f0, f1 int32
	var f2, f3, cL, aA, aB, aC, aD, cM, cN, cO, be, f4, h, aE, cP, cQ int32
	var f5, cR, cS, cT, bf, W, aj, ak, bg, cU, f6, cV, cW, cX, f7, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, f8, X, c8, f9, ga, aF, c9 int32
	var da, gb, gc, gd, db, dc, v, q, w, x, y, z, A, dd, de, df int32
	var dg, ge, dh, gf, di, gg, gh, dj, gi, dk, gj, dl, gk, gl, dm, gm int32
	var dn, gn, do, gp, gq, dp, gr, dq, gs, dr, gt, gu, ds, gv, dt, gw int32
	var du, gx, gy, dv, dw, dx, dy, bh, aG, aH, aI, aJ, aK, aL, dz, dA int32
	var I, J, K, L, N, dB, dC, al, dD, dE, r, B, s, t, dF, dG int32
	var am, an, ao, dH, Y, Z, aa, ab, ac, dI, dJ, O, P, Q, R, dK int32
	var dL, dM, dN, C, o, aM, dO, dP, aN, dQ, dR, aO, dS, dT, aP, dU int32
	var dV, ap, aQ, gz, gA, gB, aR, dW, dX, aS, dY, dZ, aT, d0, d1, aU int32
	var d2, d3, d4, aq, ar int32
	var gC, gD, gE, d5, bi, gF, d6, bj, gG float64
	_, _, _, _ = eh, e1, fp, gB
	bk = 0
	eb = m.G0
	b = eb - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	aV = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	d7 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d8
	if l3 == 0 {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto N
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 29282
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, at+107279, b+32)
	a = m.M
i:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dY {
		goto v
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dZ
	if dZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d2 {
		goto x
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d3
	if d3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
x:
	d4 = m.G1
	Fn12438(m, d4+84829, 31, d4+2383)
	a = m.M
	aq = 0
	ar = b
j:
	m.G0 = ar + 160
	return aq
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ + 29282
	gz = m.G16
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aQ+107279, b+64)
	a = m.M
	goto h
aq:
	ap = T + 2
	goto d
ar:
	ap = T + 3
	goto d
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bD + 1
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	a8 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	k = m.Env.PyObject_VectorcallMethod(m, er, b+128, int32(-2147483644), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if k != 0 {
		goto at
	}
	bG = m.G1
	Fn12438(m, bG+84829, 32, bG+2383)
	a = m.M
	C = 0
	o = b
l:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if aM == 0 {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if aN == 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dQ {
		goto z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dR
	if dR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if aO == 0 {
		goto A
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto A
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if aP == 0 {
		aq = C
		ar = o
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		aq = C
		ar = o
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		aq = C
		ar = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aq = C
	ar = o
	goto j
S:
	bw = 0
	bx = (bw - l2) & 3
	if bx == bw {
		a6 = l2
		goto au
	}
	a4 = b + 96 + l2<<2
	by = bx
	a5 = l2
av:
	ek = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ek == 0 {
		ap = a5
		goto d
	}
	bz = a5 + 1
	bA = by + -1
	if bA != 0 {
		a4 = a4 + 4
		by = bA
		a5 = bz
		goto av
	}
	a6 = bz
au:
	if uint32(l2+-1) < 3 {
		goto k
	}
	S = b + 96 + a6<<2
	T = a6
aw:
	el = *(*int32)(unsafe.Add(a, uint32(S)))
	if el == 0 {
		ap = T
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if em != 0 {
		goto ax
	}
	ap = T + 1
	goto d
an:
	ei = m.G1
	ej = Fn12516(m, l3, bn, b+128, b+96, l2, as, ei+87756)
	a = m.M
	if ej < 0 {
		goto h
	}
	goto S
N:
	if l2 != 4 {
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bs + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bu + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bv + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto k
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = br + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	ed = m.G1
	ee = Fn12516(m, l3, bn, b+128, b+96, l2, as, ed+87756)
	a = m.M
	if ee < 0 {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto S
P:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	goto O
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	goto P
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bo + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto Q
ax:
	en = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if en == 0 {
		goto aq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if eo == 0 {
		goto ar
	}
	bB = 4
	bC = T + bB
	if bC != bB {
		S = S + 16
		T = bC
		goto aw
	}
	goto k
at:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	es = m.G27
	et = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[144])))
	if bH != es {
		goto aG
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a9&1 == 0 {
		goto aH
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		e = U
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
	e = U
T:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bP + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	bb = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	au = 0
	f = m.Env.PyObject_VectorcallMethod(m, eF, b+128, int32(-2147483644), au)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if f != 0 {
		goto aJ
	}
	am = 33
	an = 0
	ao = au
m:
	dH = m.G1
	Fn12438(m, dH+84829, am, dH+2383)
	a = m.M
	Y = 0
	Z = b
	aa = e
	ab = an
	ac = ao
B:
	dI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dI {
		O = Y
		P = Z
		Q = ab
		R = ac
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dJ
	if dJ != 0 {
		O = Y
		P = Z
		Q = ab
		R = ac
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = Y
	P = Z
	Q = ab
	R = ac
C:
	if Q == 0 {
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if R == 0 {
		C = O
		o = P
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		C = O
		o = P
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		C = O
		o = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = O
	o = P
	goto l
a:
	dF = m.G1
	Fn12438(m, dF+84829, B, dF+2383)
	a = m.M
	dG = 0
	if r != 0 {
		Y = dG
		Z = b
		aa = r
		ab = s
		ac = t
		goto B
	}
	O = dG
	P = b
	Q = s
	R = t
	goto C
n:
	if N == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	al = 0
	if I == al {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = J
	B = K
	s = L
	t = al
	goto a
W:
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dz {
		I = aG
		J = aH
		K = aI
		L = aJ
		N = aL
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dA
	if dA != 0 {
		I = aG
		J = aH
		K = aI
		L = aJ
		N = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	I = aG
	J = aH
	K = aI
	L = aJ
	N = aL
	goto n
e:
	bh = 0
	aG = bh
	aH = e
	aI = 33
	aJ = bh
	aK = f
	aL = bh
	goto W
aK:
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < df {
		goto X
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dg
	if dg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
X:
	ge = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[146])))
	gf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gf)+76))
	if di == 0 {
		goto aL
	}
	gg = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, i, dh, a7)
	a = m.M
	dj = gg
aM:
	if 0 <= dj {
		goto aN
	}
	r = e
	B = 36
	s = d
	t = h
	goto a
c:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if z == 0 {
		I = v
		J = w
		K = x
		L = y
		N = A
		goto n
	}
	aG = v
	aH = w
	aI = x
	aJ = y
	aK = z
	aL = A
	goto W
o:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[147])))
	u = m.Env.PyObject_Format(m, H, fV)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if u == 0 {
		v = E
		q = g
		w = e
		x = F
		y = d
		z = l
		A = n
		goto c
	}
	ai = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	cI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	cK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cL = f0 + f1 + f2 + f3 + 23
	aA = 25
	aB = 31
	aC = 2
	aD = 7
	cM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cN = cJ<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cJ)>>(uint(aC)%32))&aD | (cI<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cI)>>(uint(aC)%32))&aD) | (cK<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cK)>>(uint(aC)%32))&aD) | (cM<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cM)>>(uint(aC)%32))&aD)
	cO = 4
	if cN < cO {
		goto aO
	}
	be = cO
aP:
	f4 = *(*int32)(unsafe.Add(a, uint32(ai+703728+be<<2)))
	h = m.Env.PyUnicode_New(m, cL, f4)
	a = m.M
	if h == 0 {
		goto p
	}
	aE = be >> 1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cP&32 == 0 {
		goto aQ
	}
	if cP&64 != 0 {
		goto aR
	}
	cQ = 28
aS:
	cR = h + cQ
aT:
	cS = int32(base.Ui32(int32(2147483647)) >> (uint(aE) % 32))
	if cS < cL {
		goto aa
	}
	cT = 0
	bf = cT
	W = cT
aU:
	aj = *(*int32)(unsafe.Add(a, uint32(b+128+bf)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak == 0 {
		cY = W
		goto aV
	}
	if cS-ak < W {
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if bg&32 == 0 {
		goto aW
	}
	if bg&64 != 0 {
		goto aX
	}
	cU = 28
aY:
	cV = aj + cU
aZ:
	if int32(uint32(bg)>>2)&7 != int32(1)<<(uint(aE)%32) {
		goto a0
	}
	cW = ak << (uint(aE) % 32)
	if cW == 0 {
		goto ab
	}
	base.MemoryCopy(m, int32(int64(cR)+int64(W<<(uint(aE)%32))), cV, cW)
ab:
	cY = ak + W
aV:
	cZ = bf + 4
	if cZ != 32 {
		bf = cZ
		W = cY
		goto aU
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	f8 = m.G34
	X = *(*int32)(unsafe.Add(a, uint32(f8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	aF = m.Env.PyObject_VectorcallMethod(m, ga, b+116, int32(-2147483645), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if aF != 0 {
		goto aK
	}
	r = e
	B = 35
	s = d
	t = h
	goto a
a2:
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	if cD == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	if cE == 0 {
		goto F
	}
	az = m.T0[cE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if az == 0 {
		goto F
	}
	fO = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fP = m.G27
	if fO == fP {
		H = az
		goto o
	}
	cF = Fn12518(m, az)
	a = m.M
	if cF != 0 {
		H = cF
		goto o
	}
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
q:
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = 0
	goto c
r:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[147])))
	n = m.Env.PyObject_Format(m, G, fM)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cz {
		goto ah
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cA
	if cA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	if n == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+87)))
	if fN&1 == 0 {
		goto a2
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		H = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
	H = c
	goto o
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	if cw == 0 {
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if cx == 0 {
		goto G
	}
	ay = m.T0[cx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ay == 0 {
		goto G
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fG = m.G27
	if fF == fG {
		G = ay
		goto r
	}
	cy = Fn12518(m, ay)
	a = m.M
	if cy != 0 {
		G = cy
		goto r
	}
	goto q
f:
	cv = 0
	v = ad
	q = ae
	w = af
	x = ag
	y = ah
	z = cv
	A = cv
	goto c
g:
	if V != 0 {
		e = V
		goto T
	}
	ba = 0
	ad = ba
	ae = k
	af = ba
	ag = 32
	ah = ba
	goto f
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bJ != 0 {
		goto a5
	}
	bM = bL
a6:
	eC = m.Env.PyLong_FromLong(m, bM+1)
	a = m.M
	V = eC
	goto g
aG:
	ez = m.G25
	if bH != ez {
		goto a7
	}
	gC = *(*float64)(unsafe.Add(a, uint32(k)+8))
	eA = m.Env.PyFloat_FromDouble(m, base.F64_add(gC, float64(1)))
	a = m.M
	V = eA
	goto g
aH:
	bJ = a9 & 2
	bK = int32(uint32(a9) >> 3)
	if bK == 1 {
		goto a4
	}
	if bK != 2 {
		goto a8
	}
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	bl = d9<<30 | ea
	if bJ != 0 {
		goto a9
	}
	bm = bl
ba:
	eu = m.Env.PyLong_FromLongLong(m, bm+1)
	a = m.M
	V = eu
	goto g
a8:
	ev = m.G27
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+48))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	V = ey
	goto g
a9:
	bm = 0 - bl
	goto ba
a7:
	eB = m.Env.PyNumber_Add(m, k, U)
	a = m.M
	V = eB
	goto g
a5:
	bM = 0 - bL
	goto a6
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = m.G25
	if bS != eG {
		goto bb
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eH = m.G25
	if av != eH {
		goto bc
	}
	gD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gE = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eI = m.Env.PyFloat_FromDouble(m, base.F64_sub(gD, gE))
	a = m.M
	p = eI
b:
	if p == 0 {
		goto e
	}
	d = p
s:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	fr = m.G1
	ci = 34
	aw = m.Env.PyObject_Str(m, a7)
	a = m.M
	if aw == 0 {
		am = ci
		an = d
		ao = au
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[153])))
	ft = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fu = m.G33
	if ft == fu {
		g = aw
		goto bd
	}
	cj = Fn12517(m, aw, fs)
	a = m.M
	if cj == 0 {
		am = ci
		an = d
		ao = au
		goto m
	}
	g = cj
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+87)))
	if fv&1 == 0 {
		goto be
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		D = e
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
	D = e
H:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[147])))
	l = m.Env.PyObject_Format(m, D, fD)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cr {
		goto aj
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cs
	if cs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	E = 0
	F = 34
	if l == E {
		ad = E
		ae = g
		af = e
		ag = F
		ah = d
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if fE&1 == 0 {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		G = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cu + 1
	G = d
	goto r
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	d = c
	goto s
bb:
	e2 = m.G27
	if bS != e2 {
		goto bf
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e3 = m.G27
	if bc != e3 {
		goto bg
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(b3) {
		goto bh
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(b4) {
		goto ak
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = e4 * (1 - b4&3)
	if b5 != 0 {
		goto bi
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= b6 {
		d = c
		goto s
	}
	bd = b6
	goto I
bc:
	eJ = m.G27
	if av != eJ {
		goto bj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bT) {
		goto bk
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bU = eK * (1 - bT&3)
	if bU != 0 {
		goto bl
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV < 1073741824 {
		bd = bV
		goto I
	}
	d = c
	goto s
bj:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if eN&1 == 0 {
		goto J
	}
	eO = m.G25
	bW = *(*int32)(unsafe.Add(a, uint32(eO)+48))
	if bW == 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		goto J
	}
	eP = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	p = eP
	goto b
K:
	gF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eM = m.Env.PyFloat_FromDouble(m, base.F64_sub(gF, bi))
	a = m.M
	p = eM
	goto b
bl:
	bi = base.F64_convert_i32_s(bU)
	goto K
bk:
	d5 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(d5, float64(-1)) != 0 {
		bi = d5
		goto K
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		bi = float64(-1)
		goto K
	}
	goto e
J:
	bY = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if bY == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bZ == 0 {
		goto t
	}
	eQ = m.G39
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if eQ != b0 {
		p = b0
		goto b
	}
	eR = m.G39
	b1 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < b1 {
		goto t
	}
	eS = m.G39
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = b2
	if b2 != 0 {
		goto t
	}
	eT = m.G39
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	eU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+107679, b)
	a = m.M
	goto e
bf:
	fq = m.Env.PyNumber_Subtract(m, c, f)
	a = m.M
	p = fq
	goto b
L:
	cb = *(*int32)(unsafe.Add(a, uint32(bc)+48))
	if cb == 0 {
		goto u
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc == 0 {
		goto u
	}
	fe = m.G39
	cd = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if fe != cd {
		p = cd
		goto b
	}
	ff = m.G39
	ce = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ce {
		goto u
	}
	fg = m.G39
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = cf
	if cf != 0 {
		goto u
	}
	fh = m.G39
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	fi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fj
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, fm+107679, b+16)
	a = m.M
	goto e
bg:
	fa = m.G25
	if bc != fa {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ca) {
		goto bm
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = base.F64_convert_i32_s(fb * (1 - ca&3))
al:
	gG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fd = m.Env.PyFloat_FromDouble(m, base.F64_sub(bj, gG))
	a = m.M
	p = fd
	goto b
ak:
	e8 = m.G27
	b8 = *(*int32)(unsafe.Add(a, uint32(e8)+48))
	if b8 == 0 {
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 == 0 {
		goto L
	}
	e9 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	p = e9
	goto b
bh:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e7&1 == 0 {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7 < 1073741824 {
		bd = b7
		goto I
	}
	d = c
	goto s
bi:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = m.Env.PyLong_FromSsize_t(m, e5*(1-b3&3)-b5)
	a = m.M
	p = e6
	goto b
bm:
	d6 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(d6, float64(-1)) != 0 {
		bj = d6
		goto al
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto e
	}
	bj = float64(-1)
	goto al
be:
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if cm == 0 {
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	if cn == 0 {
		goto M
	}
	ax = m.T0[cn].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ax == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fx = m.G27
	if fw == fx {
		D = ax
		goto H
	}
	co = Fn12518(m, ax)
	a = m.M
	if co != 0 {
		D = co
		goto H
	}
	ad = 0
	ae = g
	af = e
	ag = 34
	ah = d
	goto f
M:
	cp = 0
	cq = 34
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		ad = cp
		ae = g
		af = e
		ag = cq
		ah = d
		goto f
	}
	fz = m.G1
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+78107)
	a = m.M
	ad = cp
	ae = g
	af = e
	ag = cq
	ah = d
	goto f
G:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		goto q
	}
	fI = m.G1
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+78107)
	a = m.M
	goto q
F:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ != 0 {
		v = E
		q = g
		w = e
		x = F
		y = d
		z = l
		A = n
		goto c
	}
	fR = m.G1
	fS = m.G16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	m.Env.PyErr_SetString(m, fT, fR+78107)
	a = m.M
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
p:
	v = u
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
aO:
	be = cN
	goto aP
aQ:
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cR = f5
	goto aT
aR:
	cQ = 20
	goto aS
am:
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto p
aa:
	gb = m.G1
	gc = m.G40
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	m.Env.PyErr_SetString(m, gd, gb+59415)
	a = m.M
	goto am
aW:
	f6 = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	cV = f6
	goto aZ
aX:
	cU = 20
	goto aY
a0:
	cX = 0
	f7 = m.Env.PyUnicode_CopyCharacters(m, h, W, aj, cX, ak)
	a = m.M
	if f7 < cX {
		goto am
	}
	goto ab
aL:
	gh = m.Env.PyObject_SetAttr(m, i, dh, a7)
	a = m.M
	dj = gh
	goto aM
aN:
	gi = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[154])))
	gj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if dl == 0 {
		goto bn
	}
	gk = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, i, dk, j)
	a = m.M
	dm = gk
bo:
	if 0 <= dm {
		goto bp
	}
	r = e
	B = 37
	s = d
	t = h
	goto a
bn:
	gl = m.Env.PyObject_SetAttr(m, i, dk, j)
	a = m.M
	dm = gl
	goto bo
bp:
	gm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[155])))
	gn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gn)+76))
	if do == 0 {
		goto bq
	}
	gp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, i, dn, c)
	a = m.M
	dp = gp
br:
	if 0 <= dp {
		goto bs
	}
	r = e
	B = 38
	s = d
	t = h
	goto a
bq:
	gq = m.Env.PyObject_SetAttr(m, i, dn, c)
	a = m.M
	dp = gq
	goto br
bs:
	gr = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[156])))
	gs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gs)+76))
	if dr == 0 {
		goto bt
	}
	gt = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, i, dq, e)
	a = m.M
	ds = gt
bu:
	if 0 <= ds {
		goto bv
	}
	am = 39
	an = d
	ao = h
	goto m
bt:
	gu = m.Env.PyObject_SetAttr(m, i, dq, e)
	a = m.M
	ds = gu
	goto bu
bv:
	gv = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[157])))
	gw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gw)+76))
	if du == 0 {
		goto bw
	}
	gx = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, i, dt, d)
	a = m.M
	dv = gx
bx:
	if 0 <= dv {
		goto by
	}
	am = 40
	an = d
	ao = h
	goto m
bw:
	gy = m.Env.PyObject_SetAttr(m, i, dt, d)
	a = m.M
	dv = gy
	goto bx
by:
	dw = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < dx {
		Y = dw
		Z = b
		aa = e
		ab = d
		ac = h
		goto B
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = dx + 1
	Y = dy
	Z = b
	aa = e
	ab = d
	ac = h
	goto B
}
