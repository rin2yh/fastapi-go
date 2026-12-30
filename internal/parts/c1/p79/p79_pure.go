//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p78"
	"unsafe"
)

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
	eA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eA
	gg = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 78250
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 29040
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, az+106044, b)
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
	Fn2071(m, ex+78150, 447, ex+2406)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb + 78250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb + 29040
	gd = m.G16
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, bb+106044, b+32)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[3])))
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
	Fn2071(m, d8+78150, l, d8+2406)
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
	eH = Fn2161(m, l3, bK, b+64, b+96, l2, ay, eG+78250)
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
	eC = Fn2161(m, l3, bK, b+64, b+96, l2, ay, eB+78250)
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
	bA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[4])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[5])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[6])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[7])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[8])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[9])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[10])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[11])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[12])))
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
	da = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[13])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[14])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[15])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[13])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[16])))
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
func Fn3860(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, fh, b, fi, bn, bo, bQ, fj, fk, F, aK, fl, fm, fn, aL, bR int32
	var aM, bS, bT, fo, bp, fp, ap, bU, aN, fq, fr, fs, bV, bW, bX, ft int32
	var fu, fv, bY, n, fw, fx, aO, bq, bZ, b0, b1, b2, b3, b4, aq, b5 int32
	var b6, d, aP, b7, b8, aQ, b9, ca, cb, fy, br, fz, ar, cc, cd, fA int32
	var fB, fC, ce, bs, G, fD, cf, fE, cg, fF, fG, o, ch, ci, cj, fH int32
	var fI, bt, bu, ck, cl, cm, cn, co, X, as, cp, cq, g, cr, cs, ct int32
	var cu, aR, D, cv, cw, fJ, fK, fL, cx, cy, aS, h, cz, cA, cB, e int32
	var cC, fM, cD, fN, cE, fO, fP, f, aT, bv, cF, fQ, cG, fR, fS, fT int32
	var fU, cH, fV, fW, cI, fX, cJ, cK, cL, cM, H, cN, cO, fY, fZ, bw int32
	var bx, cP, cQ, f0, aU, aV, at, by, bz, p, cR, cS, cT, cU, cV, bA int32
	var I, cW, f1, c, cX, cY, cZ, c0, f2, bB, f3, au, c1, c2, f4, f5 int32
	var f6, c3, q, f7, c4, f8, c5, f9, ga, i, c6, c7, gb, c8, gc, c9 int32
	var gd, ge, j, aW, gf, da, gg, db, gh, gi, k, gj, dc, gk, dd, gl int32
	var gm, r, bC, de, gn, bD, gp, av, df, dg, gq, gr, gs, dh, l, gt int32
	var di, gu, dj, gv, gw, Y, dk, gx, gy, bE, bF, dl, dm, dn, do, Z int32
	var aw, dp, dq, dr, aa, ds, dt, du, dv, dw, dx, gz, gA, bG, bH, dy int32
	var dz, dA, dB, J, ab, dC, dD, gB, K, dE, gC, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, ac, ad, dT, dU, dV, dW, dX int32
	var dY, gD, bI, gE, bJ, dZ, d0, aX, L, d1, d2, gF, gG, E, d3, d4 int32
	var gH, d5, gI, d6, gJ, gK, s, d7, d8, gL, gM, ax, ay, d9, ea, bK int32
	var bL, eb, ec, aY, N, az, aZ, a0, ed, ee, ef, eg, eh, ei, ej, ek int32
	var a1, el, em, bM, bN, bO, O, en, eo, ep, eq, er, es, aA, t, u int32
	var v, w, x, y, z, A, B, et, eu, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ev, ew, ex, aB, aC, aD, ey, ez, eA, eB, eC, eD int32
	var a2, a3, a4, a5, a6, a7, eE, eF, eG, eH, eI, eJ, eK, a8, a9, ba int32
	var bb, bc, bd, be, bf, aE, bg, bh, P, Q, R, S, T, bi, U, bj int32
	var bk, V, W, bl, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, aF, aG, C, aH, aI, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, bm, fe, ff, fg, aJ int32
	var gN int64
	_, _, _ = fn, fs, fT
	bP = 0
	fh = m.G0
	b = fh - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	fi = m.G1
	gN = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gN
	if l3 == bP {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto b
	}
	if bn == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 65573
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN + 106664
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+106044, b+16)
	a = m.M
b:
	fg = m.G1
	Fn4659(m, fg+65546, 281, fg+1823)
	a = m.M
	aJ = 0
d:
	m.G0 = b + 112
	return aJ
I:
	if aG == 0 {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e4 {
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e5
	if e5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	if aF == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e6 {
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e7
	if e7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	if aI == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	if aH == 0 {
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fa {
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fb
	if fb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	if C == 0 {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bm == 0 {
		aJ = C
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fe {
		aJ = C
		goto d
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ff
	if ff != 0 {
		aJ = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aJ = C
	goto d
e:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bl == 0 {
		goto o
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eL {
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eM
	if eM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto p
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eO
	if eO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eP {
		goto q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ
	if eQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if R == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eX {
		goto u
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eY
	if eY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto v
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e1 {
		goto w
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e2
	if e2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	e3 = m.G1
	Fn4659(m, e3+65546, bi, e3+1823)
	a = m.M
	aF = bg
	aG = bh
	C = 0
	aH = bj
	aI = bk
	goto I
f:
	aE = 0
	bg = a8
	bh = a9
	P = ba
	Q = aE
	R = aE
	S = bb
	T = aE
	bi = bc
	U = aE
	bj = bd
	bk = be
	V = bf
	W = aE
	goto e
J:
	a8 = eE
	a9 = eF
	ba = eG
	bb = eH
	bc = eI
	bd = eJ
	be = eK
	bf = 0
	goto f
g:
	eE = a2
	eF = a3
	eG = a4
	eH = 0
	eI = a5
	eJ = a6
	eK = a7
	goto J
K:
	a2 = ez
	a3 = eA
	a4 = 0
	a5 = eB
	a6 = eC
	a7 = eD
	goto g
c:
	ey = 0
	ez = aB
	eA = aC
	eB = aD
	eC = ey
	eD = ey
	goto K
L:
	ex = 0
	aB = ex
	aC = ex
	aD = 282
	goto c
x:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fx = m.G32
	if fw == fx {
		goto av
	}
	b3 = b + 84
	b4 = 0
	aq = n
	b5 = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b6 = 0
	d = Fn4655(m, aq, b3, b5, b6)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == b6 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	if d != 0 {
		goto ax
	}
	aB = aQ
	aC = 0
	aD = 282
	goto c
ay:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto az
	}
	ft = m.G20
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bX, fu)
	a = m.M
	if fv == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bY = Fn4666(m, bp)
	a = m.M
	if bY == 0 {
		goto L
	}
	n = bY
	goto x
aA:
	if F == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
z:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[18])))
	bp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[19])))
	fp = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bp, fp)
	a = m.M
	if ap == bS {
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bU {
		n = ap
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bU + 1
	n = ap
	goto x
G:
	if l2 != 1 {
		goto au
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bR + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = aL
	goto z
H:
	fj = m.G1
	fk = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, bn, fj+65573)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fk < 0 {
		goto aA
	}
	if l2 != 0 {
		aM = F
		goto z
	}
	if F != 0 {
		aM = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 65573
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 106664
	fl = m.G16
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aK+106044, b+48)
	a = m.M
	goto b
at:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	goto H
av:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ + 1
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b0 + 1
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	b3 = b + 80
	b4 = aO
	aq = bq
	b5 = 2
	goto aw
ax:
	cb = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[18])))
	br = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[20])))
	fz = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fy, br, fz)
	a = m.M
	if ar == 0 {
		goto aF
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	G = ar
aH:
	fD = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[21])))
	fE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cg == 0 {
		goto aI
	}
	fF = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, G, cf)
	a = m.M
	o = fF
aJ:
	ch = 283
	if o == 0 {
		aB = aQ
		aC = d
		aD = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ci {
		goto O
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cj
	if cj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fI = m.G32
	if fH == fI {
		goto aK
	}
	co = b + 84
	X = 0
	as = o
	cp = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cq = 0
	g = Fn4655(m, as, co, cp, cq)
	a = m.M
	if X == cq {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto A
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	aR = 0
	if g != 0 {
		goto aM
	}
	cv = 0
	cw = ch
aN:
	ez = cv
	eA = d
	eB = cw
	eC = aR
	eD = 0
	goto K
aF:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto Q
	}
	fA = m.G20
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cd, fB)
	a = m.M
	if fC != 0 {
		goto aO
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	aB = ce
	aC = d
	aD = 283
	goto c
Q:
	bs = Fn4666(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	if bs != 0 {
		G = bs
		goto aH
	}
	aB = aQ
	aC = d
	aD = 283
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aI:
	fG = m.Env.PyObject_GetAttr(m, G, cf)
	a = m.M
	o = fG
	goto aJ
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ck {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
aP:
	cl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cl + 1
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	co = b + 80
	X = bu
	as = bt
	cp = 2
	goto aL
aR:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[22])))
	fL = m.Env.PyObject_GetOptionalAttr(m, g, fK, b+80)
	a = m.M
	if fL != 0 {
		goto aS
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx + 1
aT:
	h = D
aU:
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto S
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	cB = 0
	e = m.Env.PyList_New(m, cB)
	a = m.M
	if e != 0 {
		goto aV
	}
	a2 = g
	a3 = d
	a4 = cB
	a5 = 285
	a6 = 0
	a7 = h
	goto g
aM:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto aR
	}
	cv = g
	cw = 284
	goto aN
h:
	ev = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ev {
		bg = g
		bh = d
		P = ae
		Q = af
		R = ag
		S = ah
		T = ai
		bi = aj
		U = ak
		bj = aR
		bk = am
		V = an
		W = ao
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ew
	if ew != 0 {
		bg = g
		bh = d
		P = ae
		Q = af
		R = ag
		S = ah
		T = ai
		bi = aj
		U = ak
		bj = aR
		bk = am
		V = an
		W = ao
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bg = g
	bh = d
	P = ae
	Q = af
	R = ag
	S = ah
	T = ai
	bi = aj
	U = ak
	bj = aR
	bk = am
	V = an
	W = ao
	goto e
a:
	et = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < et {
		ae = t
		af = u
		ag = v
		ah = e
		ai = w
		aj = x
		ak = y
		al = p
		am = h
		an = z
		ao = B
		goto h
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eu
	if eu != 0 {
		ae = t
		af = u
		ag = v
		ah = e
		ai = w
		aj = x
		ak = y
		al = p
		am = h
		an = z
		ao = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ae = t
	af = u
	ag = v
	ah = e
	ai = w
	aj = x
	ak = y
	al = p
	am = h
	an = z
	ao = B
	goto h
T:
	aA = 0
	ae = en
	af = aA
	ag = aA
	ah = eo
	ai = aA
	aj = ep
	ak = aA
	al = eq
	am = er
	an = es
	ao = aA
	goto h
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy != 0 {
		h = cy
		goto aU
	}
	aS = 0
	en = aS
	eo = aS
	ep = 284
	eq = D
	er = aS
	es = aS
	goto T
aV:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	fM = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[23])))
	fN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cE == cC {
		goto aW
	}
	fO = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, d, cD)
	a = m.M
	f = fO
aX:
	aT = 292
	bv = 0
	if f != 0 {
		goto aY
	}
	cF = 0
	a8 = g
	a9 = d
	ba = cF
	bb = e
	bc = aT
	bd = cF
	be = h
	bf = bv
	goto f
aW:
	fP = m.Env.PyObject_GetAttr(m, d, cD)
	a = m.M
	f = fP
	goto aX
aY:
	fQ = m.G5
	if f == fQ {
		cG = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cG + 23978
		fR = m.G4
		fS = *(*int32)(unsafe.Add(a, uint32(fR)))
		fT = m.Env.PyErr_Format(m, fS, cG+106304, b)
		a = m.M
		fU = m.G5
		a8 = g
		a9 = d
		ba = fU
		bb = e
		bc = aT
		bd = 0
		be = h
		bf = bv
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fV = m.G9
	fW = m.G1
	if cH == fV {
		goto aZ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[24])))
	fX = m.G10
	if cH != fX {
		goto a0
	}
aZ:
	cJ = m.Env.PyDict_Size(m, f)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if cK <= 1073741823 {
		goto a1
	}
	at = f
	by = cJ
	bz = 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	if at != 0 {
		p = at
		cR = by
		cS = bz
		goto V
	}
	a8 = g
	a9 = d
	ba = f
	bb = e
	bc = aT
	bd = 0
	be = h
	bf = bv
	goto f
V:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cV = b + 84
	bA = 0
	I = bA
a2:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	f1 = Fn4957(m, p, cR, b+104, cW, b+108, cS)
	a = m.M
	switch f1 + 1 {
	case 0:
		bM = 292
		bN = bA
		bO = I
		goto a3
	case 1:
		goto a4
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ
	c0 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[18])))
	bB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[20])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bB, f3)
	a = m.M
	if au == cZ {
		goto a5
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		q = au
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c1 + 1
	q = au
X:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[25])))
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto a6
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, q, c4)
	a = m.M
	i = f9
a7:
	if i != 0 {
		goto a8
	}
	el = 286
	em = q
a9:
	bM = el
	bN = em
	bO = c
a3:
	O = 0
	if bO != 0 {
		t = O
		u = O
		v = O
		w = O
		x = bM
		y = O
		z = bN
		A = bO
		B = O
		goto a
	}
	en = O
	eo = e
	ep = bM
	eq = p
	er = h
	es = bN
	goto T
Y:
	p = H
	cR = 0
	cS = cM
	goto V
a0:
	if cI == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cM = 0
	H = m.Env.PyObject_VectorcallMethod(m, cI, b+80, int32(-2147483647), cM)
	a = m.M
	if H != 0 {
		goto bb
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	eE = g
	eF = d
	eG = f
	eH = e
	eI = aT
	eJ = cN
	eK = h
	goto J
a1:
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK + cL
	at = f
	by = cJ
	bz = cL
	goto U
i:
	at = aU
	by = aV
	bz = 0
	goto U
ba:
	f0 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aU = f0
	aV = 0
	goto i
bb:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fY = m.G13
	if cO == fY {
		goto Y
	}
	fZ = m.G11
	if cO == fZ {
		goto Y
	}
	bw = m.Env.PyObject_GetIter(m, H)
	a = m.M
	bx = 0
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		aU = bw
		aV = bx
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		aU = bw
		aV = bx
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aU = bw
	aV = bx
	goto i
Z:
	el = 286
	em = bA
	goto a9
aa:
	a1 = 0
	t = aW
	u = a1
	v = i
	w = a1
	x = ej
	y = a1
	z = ek
	A = c
	B = a1
	goto a
ab:
	ei = 0
	t = eg
	u = ei
	v = i
	w = ei
	x = eh
	y = k
	z = j
	A = c
	B = r
	goto a
ac:
	eg = aW
	eh = 290
	goto ab
a4:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	Fn4616(m, I)
	a = m.M
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[20])))
	E = Fn4654(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	d3 = 294
	d4 = 0
	if E == d4 {
		goto ae
	}
	gH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[26])))
	gI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if d6 == 0 {
		goto bc
	}
	gJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	s = gJ
bd:
	if s == 0 {
		goto ae
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gM = m.G32
	if gL == gM {
		goto be
	}
	aY = -2147483647
	N = s
	az = 0
	aZ = cV
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	a0 = Fn4655(m, N, aZ, aY, 0)
	a = m.M
	Fn4616(m, az)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ed {
		goto ag
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ee
	if ee != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if a0 != 0 {
		goto bf
	}
	a2 = g
	a3 = d
	a4 = 0
	a5 = d3
	a6 = e
	a7 = h
	goto g
bg:
	L = 0
	t = L
	u = L
	v = L
	w = L
	x = 285
	y = L
	z = L
	A = c
	B = L
	goto a
a5:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bh
	}
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, c2, f5)
	a = m.M
	if f6 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c3 = Fn4666(m, bB)
	a = m.M
	if c3 == 0 {
		goto Z
	}
	q = c3
	goto X
a6:
	ga = m.Env.PyObject_GetAttr(m, q, c4)
	a = m.M
	i = ga
	goto a7
a8:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	gb = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[27])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if c9 == 0 {
		goto bi
	}
	gd = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	j = gd
bj:
	aW = 0
	if j != 0 {
		goto bk
	}
	ej = 287
	ek = 0
	goto aa
bi:
	ge = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	j = ge
	goto bj
bk:
	gf = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[28])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if db == 0 {
		goto bl
	}
	gh = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	k = gh
bm:
	if k != 0 {
		goto bn
	}
	ej = 288
	ek = j
	goto aa
bl:
	gi = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	k = gi
	goto bm
bn:
	gj = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[29])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if dd == 0 {
		goto bo
	}
	gl = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	r = gl
bp:
	if r != 0 {
		goto bq
	}
	bC = 0
	t = aW
	u = bC
	v = i
	w = bC
	x = 289
	y = k
	z = j
	A = c
	B = bC
	goto a
bo:
	gm = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	r = gm
	goto bp
bq:
	de = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[18])))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[30])))
	gp = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bD, gp)
	a = m.M
	if av == 0 {
		goto br
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		l = av
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = df + 1
	l = av
ai:
	gt = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[31])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if dj == 0 {
		goto bs
	}
	gv = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	Y = gv
bt:
	dk = 290
	if Y != 0 {
		goto bu
	}
	t = aW
	u = l
	v = i
	w = 0
	x = dk
	y = k
	z = j
	A = c
	B = r
	goto a
br:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bv
	}
	gq = m.G20
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, dg, gr)
	a = m.M
	if gs == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	dh = Fn4666(m, bD)
	a = m.M
	if dh == 0 {
		goto ac
	}
	l = dh
	goto ai
bs:
	gw = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	Y = gw
	goto bt
bu:
	gx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = m.G32
	if gx == gy {
		goto bw
	}
	Z = 0
	aw = l
	dp = -2147483646
	dq = cV
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	dr = 0
	aa = Fn4655(m, aw, dq, dp, dr)
	a = m.M
	if Z == dr {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	du = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ak:
	if aa != 0 {
		goto by
	}
	eg = 0
	eh = dk
	goto ab
bw:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dl {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dl + 1
bz:
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dm {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dm + 1
bA:
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	Z = bF
	aw = bE
	dp = 3
	dq = b + 80
	goto bx
by:
	gz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gA = m.G32
	if gz == gA {
		goto bB
	}
	J = 0
	ab = i
	dC = -2147483648
	dD = b + 80 | 4
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	gB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[32])))
	if K != 0 {
		goto bD
	}
	dT = J
	dU = ab
	dV = aa
	dW = k
	dX = j
	dY = r
bE:
	t = dT
	u = 0
	v = dU
	w = dV
	x = 286
	y = dW
	z = dX
	A = c
	B = dY
	goto a
bB:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dy {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dy + 1
bF:
	dz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto am
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	J = bH
	ab = bG
	dC = 1
	dD = b + 80
	goto bC
bH:
	gD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gD <= bI {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI + 1
	gE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gE+bI<<2))) = ac
	aX = 0
E:
	if aX == 0 {
		I = c
		goto a2
	}
	goto bg
bD:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dE + 1
bJ:
	gC = m.Env.PyObject_Vectorcall(m, ab, dD, dC, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gC
	if J == 0 {
		goto F
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dF {
		goto F
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	if dG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		goto ao
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto ap
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto ar
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		goto bH
	}
	ad = 0
	dT = ad
	dU = ad
	dV = ad
	dW = ad
	dX = ad
	dY = ad
	goto bE
bI:
	bJ = m.Env.PyList_Append(m, e, ac)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		aX = bJ
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		aX = bJ
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aX = bJ
	goto E
ae:
	a2 = g
	a3 = d
	a4 = d4
	a5 = d3
	a6 = e
	a7 = h
	goto g
bc:
	gK = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	s = gK
	goto bd
be:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d9 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d9 + 1
bK:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ea + 1
bL:
	bK = 2
	bL = b + 80
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		aY = bK
		N = ax
		az = ay
		aZ = bL
		goto C
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		aY = bK
		N = ax
		az = ay
		aZ = bL
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aY = bK
	N = ax
	az = ay
	aZ = bL
	goto C
bf:
	ef = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ef {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ef + 1
bM:
	aF = g
	aG = d
	C = a0
	aH = e
	aI = h
	goto I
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
	base.MemoryCopy(m, b+64, cp+796256, int32(136))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86521
	fh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto u
	}
	bI = j + 7696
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
	bK = j + 29040
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, j+106044, b)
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
	Fn5981(m, bO+85183, 146, bO+1665)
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
	Fn5981(m, cj+85183, e, cj+1665)
	a = m.M
	av = 0
	goto e
j:
	fl = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[34])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[34])))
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
	m.Env.PyErr_SetString(m, fv, ft+52746)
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
	fb = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[33])))
	if fb == 0 {
		goto j
	}
	fc = m.G62
	if bH == fc {
		goto j
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[35])))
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
	cr = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, y, cq+86521)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 106664
	dy = m.G16
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, n+106044, b+32)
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
	bI = j + 8377
	goto v
w:
	bJ = 1
	goto x
y:
	bK = j + 106664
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
	u = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[36])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37])))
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
	i = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[38])))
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[39])))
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
	Fn6255(m, et+65171, c, et+2714)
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
	eg = 29040
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ef + eg
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, ef+55209, b+80)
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
	d9 = 29040
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d8 + d9
	gf = m.G34
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, d8+55209, b+32)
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
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[42])))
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
	I = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[43])))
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
	m.Env.PyErr_SetString(m, eA, ey+67737)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[40])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[41])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[40])))
	aV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[44])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[45])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eS
	D = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[47])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[45])))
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
	e1 = m.Env.PyErr_Format(m, e0, eY+106128, b+48)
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
	b5 = 29040
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4 + b5
	e2 = m.G34
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, b4+55209, b+64)
	a = m.M
	k = f
	l = b3
	goto e
a8:
	b5 = 106664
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
	fk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fk
	F = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[47])))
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
	fs = m.Env.PyErr_Format(m, fr, fp+106128, b)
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
	cZ = 29040
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY + cZ
	ft = m.G34
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, cY+55209, b+16)
	a = m.M
	k = e
	l = cX
	goto e
bn:
	cZ = 106664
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
	df = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[48])))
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
	H = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[49])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[50])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[51])))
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
	d9 = 106664
	goto ap
am:
	eg = 106664
	goto an
}
func Fn6899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, ec, b, d, ed, ee, aX, ef, eg, eh, E, aY, ei, ej, ek, N int32
	var aZ, a0, a1, a2, a3, a4, el, ai, a5, a6, a7, e, a8, em, en, a9 int32
	var ba, aj, bb, eo, bc, au, bd, be, O, ep, eq, er, es, bf, bg, bh int32
	var et, eu, ev, ak, bi, av, bj, bk, bl, aw, P, Q, bm, bn, i, bo int32
	var bp, ew, ax, v, R, ex, ey, bq, br, bs, bt, bu, S, F, ez, bv int32
	var bw, eA, bx, eB, ay, eC, T, by, bz, eD, eE, eF, bA, bB, s, eG int32
	var bC, eH, bD, eI, eJ, l, bE, bF, bG, eK, bH, az, eL, bI, eM, eN int32
	var G, eO, eP, aA, aB, bJ, bK, bL, bM, bN, bO, U, H, bP, n, bQ int32
	var bR, bS, bT, bU, bV, eQ, eR, eS, eT, bW, bX, bY, bZ, V, aC, b0 int32
	var eU, b1, aD, b2, eV, b3, eW, b4, eX, eY, al, b5, b6, eZ, e0, w int32
	var e1, b7, e2, b8, e3, e4, o, b9, ca, cb, e5, cc, aE, e6, cd, e7 int32
	var e8, I, e9, fa, aF, aG, ce, cf, cg, ch, ci, cj, aH, W, p, ck int32
	var cl, cm, cn, fb, fc, fd, fe, co, cp, cq, cr, ff, fg, x, fh, cs int32
	var fi, ct, fj, fk, k, cu, cv, cw, cx, fl, cy, fm, fn, aI, cz, aJ int32
	var cA, cB, cC, am, cD, fo, cE, fp, fq, cF, X, cG, cH, cI, cJ, fr int32
	var f, cK, fs, ft, cL, cM, an, cN, fu, cO, aK, cP, cQ, Y, fv, fw int32
	var fx, fy, cR, cS, cT, fz, fA, fB, ao, cU, aL, cV, cW, cX, aM, Z int32
	var aa, cY, cZ, j, c0, c1, fC, aN, y, ab, fD, fE, c2, c3, c4, c5 int32
	var c6, ac, J, aO, c7, c8, aP, c9, da, fF, db, fG, dc, fH, aQ, fI int32
	var ad, dd, de, fJ, fK, fL, df, t, fM, dg, fN, dh, fO, fP, q, di int32
	var dj, fQ, dk, aR, fR, dl, fS, fT, K, dm, fU, fV, aS, aT, dn, do int32
	var dp, dq, dr, ae, ds, L, dt, r, du, dv, dw, dx, dy, dz, fW, fX int32
	var fY, fZ, dA, dB, dC, dD, af, aU, dE, f0, dF, aV, dG, f1, dH, f2 int32
	var dI, f3, f4, ap, dJ, dK, aq, dL, dM, f5, dN, dO, dP, dQ, dR, dS int32
	var f6, dT, dU, f7, f8, f9, dV, dW, dX, ga, dY, dZ, gb, gc, gd, d0 int32
	var d1, u, z, A, B, d2, d3, ar, as, at, d4, d5, C, D, ag, ah int32
	var d6, d7, g, h, d8, d9, c, ge, ea, gf, eb int32
	_, _, _, _, _, _ = es, ev, fy, fB, f9, gd
	aW = 0
	ec = m.G0
	b = ec - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ed {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
		eb = aW
	}
ak:
	m.G0 = b + 112
	return eb
h:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eb = gf
	goto ak
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto h
a:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ge == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	ea = m.G1
	Fn6255(m, ea+73272, c, ea+2714)
	a = m.M
	goto b
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		c = h
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
i:
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d6 {
		c = ag
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7
	if d7 != 0 {
		c = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ag
	goto a
e:
	if D == 0 {
		c = C
		goto a
	}
	ag = C
	ah = D
	goto i
r:
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d4 {
		C = ar
		D = as
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d5
	if d5 != 0 {
		C = ar
		D = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	C = ar
	D = as
	goto e
d:
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto s
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d3
	if d3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if B == 0 {
		C = z
		D = A
		goto e
	}
	ar = z
	as = A
	at = B
	goto r
t:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto u
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ga = Fn6738(m)
	a = m.M
	if ga != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	dY = m.G1
	if v != 0 {
		goto am
	}
	dZ = 29040
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY + dZ
	gb = m.G34
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dY+55209, b+80)
	a = m.M
al:
	d0 = 2365
	if v == 0 {
		c = d0
		goto a
	}
	d1 = 0
	u = v
	z = d0
	A = d1
	B = d1
	goto d
v:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		goto w
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	dS = 2372
	f6 = Fn6738(m)
	a = m.M
	if f6 != 0 {
		C = dS
		D = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dP
	dT = m.G1
	if y != 0 {
		goto ao
	}
	dU = 29040
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	f7 = m.G34
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, dT+55209, b+32)
	a = m.M
	C = dS
	D = y
	goto e
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		goto aq
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = dM + 1
aq:
	if aq == 0 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto b
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto b
k:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fs = m.G13
	if cK == fs {
		goto ar
	}
	ft = m.G11
	if cK != ft {
		goto as
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cL != 2 {
		Y = cL
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		cO = cM
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cN + 1
	fu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = fu
at:
	aK = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cP <= 1073741823 {
		cW = cP
		cX = an
		aM = aK
		goto y
	}
	Z = an
	aa = aK
z:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		ac = Z
		J = aa
		goto f
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ == 0 {
		c4 = f
		c5 = Z
		c6 = aa
		goto A
	}
	ac = Z
	J = aa
f:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c7 {
		goto B
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c8
	if c8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	c9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c9 {
		db = J
		goto au
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = da
	if da != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
av:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	db = fF
au:
	fG = m.G5
	if db == fG {
		goto j
	}
	dc = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[40])))
	aQ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[53])))
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fH, aQ, fI)
	a = m.M
	if ad == 0 {
		goto aw
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dd {
		t = ad
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd + 1
	t = ad
C:
	fM = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[54])))
	fN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if dh == 0 {
		goto ax
	}
	fO = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, t, dg)
	a = m.M
	q = fO
ay:
	if q != 0 {
		goto az
	}
	ag = 2373
	ah = t
	goto i
l:
	eG = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[54])))
	eH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bD == 0 {
		goto aA
	}
	eI = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, s, bC)
	a = m.M
	l = eI
aB:
	if l != 0 {
		goto aC
	}
	bE = 0
	u = s
	z = 2368
	A = bE
	B = bE
	goto d
aj:
	if l2 != 0 {
		goto aD
	}
	c = 2372
	goto a
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	em = m.G13
	if a8 == em {
		goto aE
	}
	en = m.G11
	if a8 != en {
		goto aF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 != 2 {
		O = a9
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		bc = ba
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = eo
aG:
	au = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if bd <= 1073741823 {
		bk = aj
		bl = bd
		aw = au
		goto E
	}
	P = aj
	Q = au
F:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		S = P
		F = Q
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn == 0 {
		bs = e
		bt = P
		bu = Q
		goto G
	}
	S = P
	F = Q
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	ez = m.G5
	if F != ez {
		goto aH
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		goto b
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bw + 1
	goto b
ai:
	if l2 != 0 {
		goto aI
	}
	c = 2365
	goto a
ah:
	ee = m.G5
	if l2 == ee {
		goto aJ
	}
	aX = 2362
	if l2 == 0 {
		c = aX
		goto a
	}
	ef = m.G1
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+67737)
	a = m.M
	c = aX
	goto a
aJ:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aY + 1
aK:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ei
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	N = m.Env.PyObject_VectorcallMethod(m, ek, b+96, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	a1 = 2365
	if N == 0 {
		c = a1
		goto a
	}
	a2 = Fn6701(m, l0, N, b+108)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	if a2 == 1 {
		goto aL
	}
	if a2 != 0 {
		c = a1
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = el
	goto m
aL:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
aI:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a7 {
		e = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a7 + 1
	e = l2
	goto m
G:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	S = bt
	F = bu
	goto g
aF:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto aM
	}
	g = e
	h = 2365
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl + 1
	P = bk
	Q = aw
	goto F
aN:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bi {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi + 1
aO:
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bj {
		P = ak
		Q = av
		goto F
	}
	bk = ak
	bl = bj
	aw = av
	goto E
D:
	if O < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ep = m.G1
	eq = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ep+106128, b+48)
	a = m.M
	g = e
	h = 2365
	goto c
aE:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be == 2 {
		goto aN
	}
	O = be
	goto D
aP:
	bf = 2365
	if O < 0 {
		g = e
		h = bf
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bg = m.G1
	if O == 1 {
		goto aQ
	}
	bh = 29040
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg + bh
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, bg+55209, b+64)
	a = m.M
	g = e
	h = bf
	goto c
aQ:
	bh = 106664
	goto aR
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	ew = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ew)+112))
	v = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if v == 0 {
		dV = 0
		goto t
	}
	R = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if R == 0 {
		dV = 1
		goto t
	}
	ex = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ey = Fn6741(m, ex, 2)
	a = m.M
	if !(0 <= ey) {
		u = v
		z = 2365
		A = i
		B = R
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		S = v
		F = R
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		S = v
		F = R
		goto g
	}
	bs = i
	bt = v
	bu = R
	goto G
aH:
	bx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[40])))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[53])))
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eB, ay, eC)
	a = m.M
	if T == 0 {
		goto aS
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		s = T
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = by + 1
	s = T
	goto l
aS:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto K
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bz, eE)
	a = m.M
	if eF != 0 {
		goto aT
	}
	c = 2368
	goto a
K:
	bA = Fn6258(m, ay)
	a = m.M
	if bA != 0 {
		s = bA
		goto l
	}
	c = 2368
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bB {
		f = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB + 1
	f = l2
	goto k
aA:
	eJ = m.Env.PyObject_GetAttr(m, s, bC)
	a = m.M
	l = eJ
	goto aB
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	eK = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[55])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bI == 0 {
		goto aU
	}
	eM = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, az, bH)
	a = m.M
	G = eM
aV:
	if G != 0 {
		goto aW
	}
	ag = 2368
	ah = l
	goto i
aU:
	eN = m.Env.PyObject_GetAttr(m, az, bH)
	a = m.M
	G = eN
	goto aV
aW:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = m.G32
	if eO == eP {
		goto aX
	}
	bN = b + 100
	bO = -2147483647
	U = l
	H = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	bP = 0
	n = Fn6235(m, U, bN, bO, bP)
	a = m.M
	if H == bP {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	if n != 0 {
		goto aZ
	}
	c = 2368
	goto a
aX:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bK {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + 1
a1:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bN = b + 96
	bO = 2
	U = aA
	H = aB
	goto aY
aZ:
	eQ = m.G26
	if n == eQ {
		goto P
	}
	eR = m.G14
	if n == eR {
		goto P
	}
	eS = m.G5
	if n != eS {
		goto a2
	}
P:
	eT = m.G26
	bX = base.B2i32(n == eT)
a3:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if bX == 0 {
		goto a4
	}
	V = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if V != 0 {
		goto a5
	}
	c = 2369
	goto a
a2:
	bW = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto a3
	}
	g = n
	h = 2368
	goto c
a4:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[53])))
	w = Fn6228(m, e0)
	a = m.M
	if w != 0 {
		goto a6
	}
	c = 2370
	goto a
a5:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b0 {
		b1 = aC
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
	eU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = eU
a7:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = b1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		b3 = aD
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
	eV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b3 = eV
a8:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = b3
	eW = m.G14
	b4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < b4 {
		goto a9
	}
	eX = m.G14
	*(*int32)(unsafe.Add(a, uint32(eX))) = b4 + 1
a9:
	eY = m.G14
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = eY
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	if al == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b6
	if b6 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto b
a6:
	e1 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[56])))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if b8 == 0 {
		goto ba
	}
	e3 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, w, b7)
	a = m.M
	o = e3
bb:
	if o != 0 {
		goto bc
	}
	b9 = 0
	u = w
	z = 2370
	A = b9
	B = b9
	goto d
ba:
	e4 = m.Env.PyObject_GetAttr(m, w, b7)
	a = m.M
	o = e4
	goto bb
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	e5 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[55])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cd == 0 {
		goto bd
	}
	e7 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, aE, cc)
	a = m.M
	I = e7
be:
	if I != 0 {
		goto bf
	}
	ar = 2370
	as = 0
	at = o
	goto r
bd:
	e8 = m.Env.PyObject_GetAttr(m, aE, cc)
	a = m.M
	I = e8
	goto be
bf:
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = m.G32
	if e9 == fa {
		goto bg
	}
	ci = b + 100
	cj = -2147483647
	aH = 0
	W = o
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	p = Fn6235(m, W, ci, cj, 0)
	a = m.M
	Fn6160(m, aH)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if p != 0 {
		goto bi
	}
	c = 2370
	goto a
bg:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ce {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce + 1
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cf {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cf + 1
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	ci = b + 96
	cj = 2
	aH = aG
	W = aF
	goto bh
bi:
	fb = m.G26
	if p == fb {
		goto V
	}
	fc = m.G14
	if p == fc {
		goto V
	}
	fd = m.G5
	if p != fd {
		goto bl
	}
V:
	fe = m.G26
	cp = base.B2i32(p == fe)
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	if cp == 0 {
		goto j
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[57])))
	x = Fn6228(m, fg)
	a = m.M
	if x != 0 {
		goto bn
	}
	c = 2371
	goto a
bl:
	co = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= co {
		cp = co
		goto bm
	}
	g = p
	h = 2370
	goto c
bn:
	fh = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[58])))
	fi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if ct == 0 {
		goto bo
	}
	fj = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, x, cs)
	a = m.M
	k = fj
bp:
	if k != 0 {
		goto bq
	}
	cu = 0
	u = x
	z = 2371
	A = cu
	B = cu
	goto d
bo:
	fk = m.Env.PyObject_GetAttr(m, x, cs)
	a = m.M
	k = fk
	goto bp
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cx + 1
br:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fl
	cy = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	aI = m.Env.PyObject_VectorcallMethod(m, fn, b+96, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto p
	}
	aJ = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		cB = aJ
		goto bs
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA
bs:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aI == 0 {
		c = 2371
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cD {
		cE = aI
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cD + 1
	fo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = fo
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[52])))
	cF = 0
	X = m.Env.PyObject_VectorcallMethod(m, fq, b+96, int32(-2147483646), cF)
	a = m.M
	Fn6160(m, am)
	a = m.M
	cG = 2372
	if X == cF {
		c = cG
		goto a
	}
	cH = Fn6701(m, l0, X, b+108)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if cH == 1 {
		goto bu
	}
	if cH != 0 {
		c = cG
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = fr
	goto k
bu:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
A:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	ac = c5
	J = c6
	goto f
as:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto bv
	}
	g = f
	h = 2372
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cW + 1
	Z = cX
	aa = aM
	goto z
bw:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU + 1
bx:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= cV {
		Z = ao
		aa = aL
		goto z
	}
	cW = cV
	cX = ao
	aM = aL
	goto y
x:
	if Y < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fv = m.G1
	fw = m.G34
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, fv+106128, b)
	a = m.M
	g = f
	h = 2372
	goto c
ar:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ == 2 {
		goto bw
	}
	Y = cQ
	goto x
by:
	cR = 2372
	if Y < 0 {
		g = f
		h = cR
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	cS = m.G1
	if Y == 1 {
		goto bz
	}
	cT = 29040
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS + cT
	fz = m.G34
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, cS+55209, b+16)
	a = m.M
	g = f
	h = cR
	goto c
bz:
	cT = 106664
	goto bA
bv:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto Z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	fC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(fC)+112))
	y = m.T0[aN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if y == 0 {
		dP = 0
		goto v
	}
	ab = m.T0[aN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == 0 {
		dP = 1
		goto v
	}
	fD = m.T0[aN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fE = Fn6741(m, fD, 2)
	a = m.M
	if !(0 <= fE) {
		u = j
		z = 2372
		A = y
		B = ab
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		ac = y
		J = ab
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c3
	if c3 != 0 {
		ac = y
		J = ab
		goto f
	}
	c4 = j
	c5 = y
	c6 = ab
	goto A
aw:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aa
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, de, fK)
	a = m.M
	if fL != 0 {
		goto bB
	}
	c = 2373
	goto a
aa:
	df = Fn6258(m, aQ)
	a = m.M
	if df != 0 {
		t = df
		goto C
	}
	c = 2373
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ax:
	fP = m.Env.PyObject_GetAttr(m, t, dg)
	a = m.M
	q = fP
	goto ay
az:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	fQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[55])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if dl == 0 {
		goto bC
	}
	fS = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, aR, dk)
	a = m.M
	K = fS
bD:
	if K != 0 {
		goto bE
	}
	dm = 0
	u = q
	z = 2373
	A = dm
	B = dm
	goto d
bC:
	fT = m.Env.PyObject_GetAttr(m, aR, dk)
	a = m.M
	K = fT
	goto bD
bE:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fV = m.G32
	if fU == fV {
		goto bF
	}
	dr = b + 100
	ae = q
	ds = -2147483647
	L = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	dt = 0
	r = Fn6235(m, ae, dr, ds, dt)
	a = m.M
	if L == dt {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	if r != 0 {
		goto bH
	}
	c = 2373
	goto a
bF:
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dn + 1
bI:
	do = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < do {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = do + 1
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dp {
		goto ae
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dq
	if dq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	dr = b + 96
	ae = aS
	ds = 2
	L = aT
	goto bG
bH:
	fW = m.G26
	if r == fW {
		goto af
	}
	fX = m.G14
	if r == fX {
		goto af
	}
	fY = m.G5
	if r != fY {
		goto bK
	}
af:
	fZ = m.G26
	dB = base.B2i32(r == fZ)
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ag
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	if dB == 0 {
		goto j
	}
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if af != 0 {
		goto bM
	}
	c = 2374
	goto a
bK:
	dA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= dA {
		dB = dA
		goto bL
	}
	g = r
	h = 2373
	goto c
bM:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dE {
		dF = aU
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dE + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = f0
bN:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = dF
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dG {
		dH = aV
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dG + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dH = f1
bO:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dH
	f2 = m.G26
	dI = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dI {
		goto bP
	}
	f3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(f3))) = dI + 1
bP:
	f4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = f4
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	if ap == 0 {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto b
ao:
	dU = 106664
	goto ap
am:
	dZ = 106664
	goto an
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, eP, b, aT, aU, aV, bt, aW, bu, aX, eQ, eR, bv, eS, ad, bw int32
	var bx, by, eT, ae, bz, k, eU, aY, eV, aZ, eW, eX, eY, eZ, af, e0 int32
	var e1, e2, bA, ag, e3, e4, e5, a0, bB, e6, e7, e8, e9, fa, ah, bC int32
	var bD, ai, bE, bF, aj, bG, bH, ak, bI, bJ, al, bK, bL, bM, bN, fb int32
	var c, bO, fc, a1, fd, U, bP, bQ, fe, ff, fg, bR, l, fh, fi, a2 int32
	var a3, bS, bT, bU, bV, q, J, bW, bX, fj, r, bY, d, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, a4, b8, b9, ca, fk, a5, fl, V, cb, cc int32
	var fm, fn, fo, cd, n, fp, fq, a6, a7, ce, cf, cg, ch, ci, W, K int32
	var cj, ck, g, cl, cm, cn, co, fr, cp, fs, cq, ft, fu, L, cr, cs int32
	var fv, ct, fw, a8, fx, X, cu, cv, fy, fz, fA, cw, h, fB, cx, fC int32
	var cy, fD, fE, o, a9, fF, cz, fG, cA, fH, fI, s, cB, fJ, fK, ba int32
	var bb, cC, cD, cE, cF, N, t, cG, cH, fL, u, cI, v, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, am, cT, cU, cV, cW, bc, bd, be, bf int32
	var bg, bh, bi, fM, cX, fN, cY, fO, fP, cZ, c0, c1, c2, fQ, c3, fR int32
	var c4, fS, fT, e, fU, c5, fV, c6, fW, fX, i, c7, c8, c9, fY, fZ int32
	var da, an, db, f0, dc, f1, f2, f3, dd, ao, de, df, dg, dh, di, dj int32
	var dk, f4, dl, f5, dm, f6, f7, f, dn, do, dp, f8, bj, f9, Y, dq int32
	var dr, ga, gb, gc, ds, j, gd, dt, ge, du, gf, gg, O, dv, dw, gh int32
	var gi, bk, bl, dx, dy, dz, dA, P, Z, dB, dC, dD, Q, dE, dF, dG int32
	var dH, dI, dJ, bm, gj, w, dK, gk, gl, ap, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, gm, gn, aq, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, bn, bo, bp, bq, d7, d8, d9, ea, eb, ar, as, at, au int32
	var av, aw, ec, ed, ax, ay, az, aA, aB, aC, aD, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, x, y, z, A, B, C, D, aE, aF, aG int32
	var aH, aI, aJ, aK, ep, eq, E, F, aa, ab, G, aL, er, es, et, eu int32
	var ev, ew, ex, br, H, ey, R, S, T, ez, eA, aM, aN, eB, p, I int32
	var eC, eD, aO, eE, eF, aP, eG, eH, aQ, eI, eJ, aR, eK, eL, aS, eM int32
	var eN, ac int32
	var eO, gp, gq, gr int64
	_, _, _, _ = eZ, e2, e5, fa
	bs = 0
	eP = m.G0
	b = eP - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	aT = m.G1
	gp = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gr
	if l3 == bs {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto b
	}
	if aU == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af + 74578
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af + 29040
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, af+106044, b+16)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ai == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aj == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if al == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	bM = m.G1
	Fn6255(m, bM+74514, 3089, bM+2714)
	a = m.M
	ac = 0
e:
	m.G0 = b + 160
	return ac
av:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bO = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[40])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[65])))
	fd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a1, fd)
	a = m.M
	if U == 0 {
		goto ax
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		l = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bP + 1
	l = U
F:
	fh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fi = m.G32
	if fh == fi {
		goto ay
	}
	q = 0
	J = l
	bW = b + 100
	bX = -2147483648
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	fj = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[66])))
	if r == 0 {
		b6 = q
		b7 = J
		goto aA
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bY + 1
aB:
	d = m.Env.PyObject_Vectorcall(m, J, bW, bX, r)
	a = m.M
	if q == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto G
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto H
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if d != 0 {
		goto aC
	}
	b5 = 0
	b6 = b5
	b7 = b5
aA:
	a4 = 0
	bc = k
	bd = b6
	be = b7
	bf = a4
	bg = a4
	bh = a4
	bi = 3160
aD:
	if bd == 0 {
		goto aE
	}
	ax = bd
	ay = be
	az = bf
	aA = bc
	aB = bg
	aC = bh
	aD = bi
aF:
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ee <= 1073741823 {
		goto aG
	}
	x = ay
	y = 0
	z = az
	A = aA
	B = aB
	C = aC
	D = aD
c:
	if x == 0 {
		E = y
		F = z
		aa = A
		ab = B
		G = C
		aL = D
		goto o
	}
	aE = x
	aF = y
	aG = z
	aH = A
	aI = B
	aJ = C
	aK = D
aH:
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		E = aF
		F = aG
		aa = aH
		ab = aI
		G = aJ
		aL = aK
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		E = aF
		F = aG
		aa = aH
		ab = aI
		G = aJ
		aL = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	E = aF
	F = aG
	aa = aH
	ab = aI
	G = aJ
	aL = aK
o:
	if F == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if E == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	ex = m.G1
	Fn6255(m, ex+74514, aL, ex+2714)
	a = m.M
	br = 0
	if ab == br {
		p = br
		I = aa
		goto f
	}
	R = br
	S = aa
	T = ab
s:
	ez = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ez {
		p = R
		I = S
		goto f
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eA
	if eA != 0 {
		p = R
		I = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	p = R
	I = S
f:
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		goto I
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eD
	if eD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eF
	if eF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eG {
		goto u
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eH
	if eH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ == 0 {
		goto v
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eI {
		goto v
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eJ
	if eJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR == 0 {
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eK {
		goto w
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL
	if eL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aS == 0 {
		ac = p
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eM {
		ac = p
		goto e
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eN
	if eN != 0 {
		ac = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ac = p
	goto e
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto d
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 != 0 {
		goto av
	}
	bB = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB + 74578
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	e8 = m.G16
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, bB+96156, b+48)
	a = m.M
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 74578
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 29040
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, ag+106044, b+64)
	a = m.M
	goto b
C:
	if l2 != 2 {
		goto au
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 74578
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eW
	eX = m.G16
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aZ+96156, b)
	a = m.M
	goto b
D:
	aX = 0
	eQ = m.G1
	eR = Fn6687(m, l3, l1+l2<<2, b+96, aX, b+128, l2, aU, eQ+74578, aX)
	a = m.M
	if eR < aX {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bv != 0 {
		bx = bv
		goto aI
	}
	eS = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[67])))
	bw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bw + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	bx = ad
aI:
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if by != 0 {
		k = by
		goto aK
	}
	eT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[67])))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bz + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	k = ae
aK:
	if 2 <= uint32(l2) {
		goto x
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if eU == 0 {
		bA = l2
		goto J
	}
	aY = l2 + 1
	if aY == 2 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b+128+aY<<2)))
	if eV != 0 {
		goto x
	}
	bA = aY
	goto J
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	goto D
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	goto E
g:
	eB = m.G1
	Fn6255(m, eB+74514, aM, eB+2714)
	a = m.M
	p = 0
	I = aN
	goto f
K:
	aM = 3160
	aN = k
	goto g
ax:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aO
	}
	fe = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bQ, ff)
	a = m.M
	if fg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bR = Fn6258(m, a1)
	a = m.M
	if bR == 0 {
		goto K
	}
	l = bR
	goto F
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bS + 1
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT + 1
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	q = a3
	J = a2
	bW = b + 96
	bX = 1
	goto az
a:
	ey = m.G1
	Fn6255(m, ey+74514, H, ey+2714)
	a = m.M
	R = 0
	S = d
	T = g
	goto s
M:
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	x = ei
	y = ej
	z = ek
	A = el
	B = em
	C = en
	D = eo
	goto c
N:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		x = as
		y = at
		z = au
		A = d
		B = g
		C = av
		D = aw
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed == 0 {
		eh = ar
		ei = as
		ej = at
		ek = au
		el = d
		em = g
		en = av
		eo = aw
		goto M
	}
	x = as
	y = at
	z = au
	A = d
	B = g
	C = av
	D = aw
	goto c
O:
	eb = 0
	ar = d7
	as = d8
	at = eb
	au = d9
	av = eb
	aw = ea
	goto N
y:
	ar = f
	as = bn
	at = f
	au = bo
	av = bp
	aw = bq
	goto N
P:
	d6 = 0
	bn = d4
	bo = d6
	bp = d6
	bq = d5
	goto y
Q:
	d4 = 0
	d5 = 3171
	goto P
aE:
	x = be
	y = 0
	z = bf
	A = bc
	B = bg
	C = bh
	D = bi
	goto c
h:
	f4 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[68])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if dm == 0 {
		goto aR
	}
	f6 = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	f = f6
aS:
	dn = 3170
	if f == 0 {
		H = dn
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
aT:
	dp = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[40])))
	bj = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[69])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bj, f9)
	a = m.M
	if Y == 0 {
		goto aU
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		j = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dq + 1
	j = Y
R:
	gd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[70])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if du == 0 {
		goto aV
	}
	gf = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	O = gf
aW:
	dv = 3171
	if O != 0 {
		goto aX
	}
	dw = 0
	bn = dw
	bo = j
	bp = dw
	bq = dv
	goto y
aY:
	fM = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[68])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cY == 0 {
		goto aZ
	}
	fO = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, v)
	a = m.M
	cZ = fO
a0:
	c0 = 0
	if c0 <= cZ {
		goto a1
	}
	c8 = v
	c9 = 3165
a2:
	d7 = c8
	d8 = c0
	d9 = 0
	ea = c9
	goto O
aC:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	ca = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[40])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[71])))
	fl = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fk, a5, fl)
	a = m.M
	if V == 0 {
		goto a3
	}
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		n = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	n = V
T:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fq = m.G32
	if fp == fq {
		goto a4
	}
	ci = b + 100
	W = n
	K = 0
	cj = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	ck = 0
	g = Fn6235(m, W, ci, cj, ck)
	a = m.M
	if K == ck {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if g != 0 {
		goto a6
	}
	aM = 3163
	aN = d
	goto g
a3:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto V
	}
	fm = m.G20
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cc, fn)
	a = m.M
	if fo != 0 {
		goto a7
	}
	aM = 3163
	aN = d
	goto g
V:
	cd = Fn6258(m, a5)
	a = m.M
	if cd != 0 {
		n = cd
		goto T
	}
	aM = 3163
	aN = d
	goto g
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a4:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ce + 1
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ci = b + 96
	W = a6
	K = a7
	cj = 2
	goto a5
a6:
	fr = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[68])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cq == 0 {
		goto ba
	}
	ft = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	L = ft
bb:
	if L != 0 {
		goto bc
	}
	H = 3164
	goto a
ba:
	fu = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	L = fu
	goto bb
bc:
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	fv = m.G5
	if L != fv {
		goto h
	}
	ct = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[40])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[72])))
	fx = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fw, a8, fx)
	a = m.M
	if X == 0 {
		goto bd
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		h = X
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cu + 1
	h = X
Y:
	fB = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[73])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if cy == 0 {
		goto be
	}
	fD = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	o = fD
bf:
	if o != 0 {
		goto bg
	}
	a9 = 0
	aE = h
	aF = a9
	aG = a9
	aH = d
	aI = g
	aJ = a9
	aK = 3166
	goto aH
bd:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto Z
	}
	fy = m.G20
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cv, fz)
	a = m.M
	if fA != 0 {
		goto bh
	}
	H = 3165
	goto a
Z:
	cw = Fn6258(m, a8)
	a = m.M
	if cw != 0 {
		h = cw
		goto Y
	}
	H = 3165
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
be:
	fE = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	o = fE
	goto bf
bg:
	fF = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[74])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cA == 0 {
		goto bi
	}
	fH = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	s = fH
bj:
	if s != 0 {
		goto bk
	}
	cB = 0
	ax = o
	ay = h
	az = cB
	aA = d
	aB = g
	aC = cB
	aD = 3167
	goto aF
bi:
	fI = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	s = fI
	goto bj
bk:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fK = m.G32
	if fJ == fK {
		goto bl
	}
	N = h
	t = 0
	cG = b + 100
	cH = -2147483648
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	fL = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[75])))
	if u == 0 {
		cT = o
		cU = N
		cV = t
		cW = s
		goto bn
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cI + 1
bo:
	v = m.Env.PyObject_Vectorcall(m, N, cG, cH, u)
	a = m.M
	if t == 0 {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto A
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cM
	if cM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	if v != 0 {
		goto aY
	}
	am = 0
	cT = am
	cU = am
	cV = am
	cW = am
bn:
	bc = d
	bd = cT
	be = cU
	bf = cV
	bg = g
	bh = cW
	bi = 3165
	goto aD
bl:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cC {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cC + 1
bp:
	cD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cD + 1
bq:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	N = ba
	t = bb
	cG = b + 96
	cH = 1
	goto bm
aZ:
	fP = m.Env.PyObject_SetAttr(m, c, cX, v)
	a = m.M
	cZ = fP
	goto a0
br:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G11
	if fY != fZ {
		goto bs
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if da <= an {
		goto af
	}
	if an <= da>>1 {
		goto af
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = db + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f0+an<<2))) = i
i:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto h
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto h
a1:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	fQ = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[76])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if c4 == 0 {
		goto bu
	}
	fS = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	e = fS
bv:
	if e != 0 {
		goto bw
	}
	H = 3169
	goto a
bu:
	fT = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	e = fT
	goto bv
bw:
	fU = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[68])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c6 == 0 {
		goto bx
	}
	fW = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	i = fW
by:
	c7 = 3169
	if i != 0 {
		goto br
	}
	c8 = e
	c9 = c7
	goto a2
bx:
	fX = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	i = fX
	goto by
bz:
	df = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto i
ai:
	d7 = e
	d8 = i
	d9 = de
	ea = c7
	goto O
bs:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	dd = 0
	ao = m.Env.PyObject_VectorcallMethod(m, f3, b+96, int32(-2147483646), dd)
	a = m.M
	if ao != 0 {
		goto bz
	}
	de = dd
	goto ai
af:
	dc = 0
	f1 = m.Env.PyList_Append(m, e, i)
	a = m.M
	if f1 < dc {
		de = dc
		goto ai
	}
	goto i
aR:
	f7 = m.Env.PyObject_GetAttr(m, c, dl)
	a = m.M
	f = f7
	goto aS
aU:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bA
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dr, gb)
	a = m.M
	if gc == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	ds = Fn6258(m, bj)
	a = m.M
	if ds == 0 {
		goto Q
	}
	j = ds
	goto R
aV:
	gg = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	O = gg
	goto aW
aX:
	gh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = m.G32
	if gh == gi {
		goto bB
	}
	P = 0
	Z = j
	dB = b + 100
	dC = -2147483646
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	dD = 0
	Q = Fn6235(m, Z, dB, dC, dD)
	a = m.M
	if P == dD {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto aj
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bm = 0
	if Q == bm {
		d4 = bm
		d5 = dv
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	gj = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[78])))
	if w == 0 {
		goto bD
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dK + 1
bE:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[79])))
	ap = m.Env.PyObject_VectorcallMethod(m, gl, b+96, int32(-2147483646), w)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto al
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		goto am
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto ao
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	if ap == 0 {
		H = dn
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bF:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, gn, b+96, int32(-2147483647), dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if aq != 0 {
		goto bG
	}
	H = 3176
	goto a
bB:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dx + 1
bH:
	dy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dy + 1
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	P = bl
	Z = bk
	dB = b + 96
	dC = 3
	goto bC
bD:
	bn = bm
	bo = 0
	bp = Q
	bq = 3170
	goto y
bG:
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < d2 {
		R = d1
		S = d
		T = g
		goto s
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = d2 + 1
	R = d3
	S = d
	T = g
	goto s
aG:
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	eg = 0
	if ef != 0 {
		x = ay
		y = eg
		z = az
		A = aA
		B = aB
		C = aC
		D = aD
		goto c
	}
	eh = ax
	ei = ay
	ej = eg
	ek = az
	el = aA
	em = aB
	en = aC
	eo = aD
	goto M
}
func Fn8394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, er, b, es, et, f, a7, O, eu, ev, ah, a8, a9, ba, bb, bc int32
	var ew, aH, ex, P, bd, be, ey, ez, eA, bf, bg, g, bh, eB, aI, eC int32
	var Q, bi, bj, eD, eE, eF, bk, n, eG, bl, eH, bm, eI, eJ, A, bn int32
	var bo, eK, eL, aJ, aK, bp, bq, br, bs, B, bt, R, bu, bv, c, bw int32
	var bx, by, bz, bA, bB, bC, eM, aL, eN, S, bD, bE, eO, eP, eQ, bF int32
	var l, eR, bG, eS, bH, eT, eU, o, ai, bI, eV, eW, aM, aN, bJ, bK int32
	var bL, bM, C, T, bN, bO, bP, aj, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var eX, aO, eY, U, bY, bZ, eZ, e0, e1, b0, p, e2, b1, e3, b2, e4 int32
	var e5, q, b3, b4, e6, e7, aP, aQ, b5, b6, b7, b8, D, V, b9, ca int32
	var aR, W, cb, cc, cd, ce, e8, e9, ak, cf, cg, ch, ci, cj, ck, cl int32
	var cm, fa, aS, fb, X, cn, co, fc, fd, fe, cp, cq, cr, r, ff, cs int32
	var fg, ct, fh, fi, h, cu, cv, cw, cx, fj, fk, al, cy, aT, cz, cA int32
	var cB, cC, cD, cE, fl, aU, fm, Y, cF, cG, fn, fo, fp, cH, s, fq int32
	var cI, fr, cJ, fs, ft, i, cK, cL, cM, cN, fu, fv, am, cO, aV, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, Z, aa, E, an, cY, cZ, c0, c1 int32
	var c2, t, aW, fw, c3, c4, aX, c5, ab, c6, aY, c7, u, v, aZ, c8 int32
	var fx, a0, fy, ac, c9, da, fz, fA, fB, db, w, fC, dc, fD, dd, fE int32
	var fF, j, de, df, dg, dh, ad, fG, fH, ao, di, a1, dj, dk, dl, dm int32
	var dn, do, fI, a2, fJ, ae, dp, dq, fK, fL, fM, dr, x, fN, ds, fO int32
	var dt, fP, fQ, k, du, dv, dw, dx, a3, fR, fS, ap, dy, a4, dz, dA int32
	var dB, dC, dD, dE, dF, aq, dG, dH, dI, dJ, dK, dL, F, ar, as, fT int32
	var fU, at, dM, dN, dO, dP, dQ, dR, a5, d, e, dS, au, av, aw, ax int32
	var ay, dT, az, dU, dV, dW, dX, dY, dZ, aA, d0, d1, d2, aB, d3, d4 int32
	var d5, aC, d6, d7, d8, aD, aE, aF, d9, ea, y, aG, eb, ec, ed, ee int32
	var G, H, af, I, ef, eg, eh, ei, ej, ek, el, J, K, em, a6, L int32
	var N, en, eo, ep, eq, ag int32
	_ = fU
	z = 0
	er = m.G0
	b = er - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[81])))
	f = Fn8147(m, et, z, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == z {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
aD:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ah = m.Env.PyObject_VectorcallMethod(m, ev, b+12, int32(-2147483647), O)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if ah != 0 {
		goto aE
	}
	d = O
	e = 384
a:
	dS = m.G1
	Fn8157(m, dS+59433, e, dS+1010)
	a = m.M
	a6 = d
I:
	L = 0
	N = a6
J:
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto K
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if N == 0 {
		ag = L
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		ag = L
		goto c
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		ag = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = L
c:
	m.G0 = b + 32
	return ag
b:
	em = m.G1
	Fn8157(m, em+59433, K, em+1010)
	a = m.M
	a6 = J
	goto I
L:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	J = ek
	K = el
	goto b
f:
	ef = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ef {
		goto M
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eg
	if eg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	if G == 0 {
		J = H
		K = I
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eh {
		J = H
		K = I
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	if ei != 0 {
		J = H
		K = I
		goto b
	}
	ej = G
	ek = H
	el = I
	goto L
N:
	ee = 0
	G = ee
	H = ee
	af = g
	I = 385
	goto f
d:
	if y == 0 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eb {
		goto g
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ec
	if ec != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	ed = m.G1
	Fn8157(m, ed+59433, aG, ed+1010)
	a = m.M
	a6 = c
	goto I
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		y = aE
		aG = aF
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ea
	if ea != 0 {
		y = aE
		aG = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	y = aE
	aG = aF
	goto d
h:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aZ
	if az == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA == 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB == d2 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d4
	if d4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == d5 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d8
	if aw == d8 {
		y = ax
		aG = ay
		goto d
	}
	aD = aw
	aE = ax
	aF = ay
	goto O
e:
	aw = 0
	ax = au
	ay = av
	goto h
P:
	au = 0
	av = 390
	goto e
Q:
	au = ad
	av = 391
	goto e
o:
	bh = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[83])))
	aI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[85])))
	eC = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aI, eC)
	a = m.M
	if Q == 0 {
		goto aF
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bi {
		n = Q
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi + 1
	n = Q
R:
	eG = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[86])))
	eH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bm == 0 {
		goto aG
	}
	eI = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, n, bl)
	a = m.M
	A = eI
aH:
	if A != 0 {
		goto aI
	}
	G = n
	H = 0
	af = g
	I = 385
	goto f
aC:
	bg = m.G1
	Fn8157(m, bg+59433, 382, bg+1010)
	a = m.M
	ag = z
	goto c
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ba {
		goto S
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb
	if bb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
S:
	bc = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[83])))
	aH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[84])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aH, ex)
	a = m.M
	if P == 0 {
		goto aJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		g = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bd + 1
	g = P
	goto o
aJ:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto T
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, be, ez)
	a = m.M
	if eA != 0 {
		goto aK
	}
	d = O
	e = 385
	goto a
T:
	bf = Fn8160(m, aH)
	a = m.M
	if bf != 0 {
		g = bf
		goto o
	}
	d = O
	e = 385
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aF:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aL
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bj, eE)
	a = m.M
	if eF == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bk = Fn8160(m, aI)
	a = m.M
	if bk == 0 {
		goto N
	}
	n = bk
	goto R
aG:
	eJ = m.Env.PyObject_GetAttr(m, n, bl)
	a = m.M
	A = eJ
	goto aH
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto U
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eL = m.G32
	if eK == eL {
		goto aM
	}
	B = 0
	bt = b + 16
	R = g
	bu = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	bv = 0
	c = Fn8150(m, R, bt, bu, bv)
	a = m.M
	if B == bv {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if c != 0 {
		goto aO
	}
	d = 0
	e = 385
	goto a
aM:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bq + 1
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto X
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	B = aK
	bt = b + 12
	R = aJ
	bu = 2
	goto aN
aO:
	bC = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[83])))
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[87])))
	eN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aL, eN)
	a = m.M
	if S == 0 {
		goto aR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		l = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
	l = S
Y:
	eR = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[88])))
	eS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bH == 0 {
		goto aS
	}
	eT = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, l, bG)
	a = m.M
	o = eT
aT:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto aU
	}
	if 1073741823 < ai {
		goto Z
	}
	bI = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eW = m.G32
	if eV == eW {
		goto aV
	}
	C = 0
	T = o
	bN = b + 16
	bO = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	bP = 0
	aj = Fn8150(m, T, bN, bO, bP)
	a = m.M
	if C == bP {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto aa
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if aj != 0 {
		goto aX
	}
	d = c
	e = 386
	goto a
aR:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto ab
	}
	eO = m.G20
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bE, eP)
	a = m.M
	if eQ != 0 {
		goto aY
	}
	d = c
	e = 386
	goto a
ab:
	bF = Fn8160(m, aL)
	a = m.M
	if bF != 0 {
		l = bF
		goto Y
	}
	d = c
	e = 386
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aS:
	eU = m.Env.PyObject_GetAttr(m, l, bG)
	a = m.M
	o = eU
	goto aT
ac:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	if aa == an {
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto r
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ
	if cZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	if Z == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = aW
	if t == aW {
		goto aZ
	}
	fw = m.G5
	if t != fw {
		goto a0
	}
aZ:
	if t == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	c7 = 0
	u = c7
	v = c7
	aZ = aW
a1:
	Fn8321(m, E, b+28, b+24, b+20)
	a = m.M
	c8 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[83])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[89])))
	fy = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fx, a0, fy)
	a = m.M
	if ac == 0 {
		goto a2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		w = ac
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
	w = ac
ad:
	fC = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[90])))
	fD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if dd == 0 {
		goto a3
	}
	fE = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, w, dc)
	a = m.M
	j = fE
a4:
	de = 390
	if j == 0 {
		au = w
		av = de
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
a5:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, fH, b+12, int32(-2147483647), ad)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto u
	}
	a1 = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		dk = a1
		goto a6
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dj {
		goto u
	}
	dk = dj
a6:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if ao == 0 {
		au = ad
		av = de
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	do = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[83])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[89])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a2, fJ)
	a = m.M
	if ae == 0 {
		goto a7
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		x = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp + 1
	x = ae
ag:
	fN = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[92])))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dt == 0 {
		goto a8
	}
	fP = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, x, ds)
	a = m.M
	k = fP
a9:
	du = 391
	if k == 0 {
		aw = x
		ax = ad
		ay = du
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dx + 1
ba:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ap = m.Env.PyObject_VectorcallMethod(m, fS, b+12, int32(-2147483647), a3)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto v
	}
	a4 = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		dA = a4
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz
bb:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	dC = 0
	if ap == dC {
		aw = dC
		ax = a3
		ay = du
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dD {
		goto ai
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dE
	if dE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ai:
	dF = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aZ
	if aq == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as == 0 {
		goto aj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if fT == F {
		goto aj
	}
	fU = m.Env.PyException_SetTraceback(m, as, F)
	a = m.M
aj:
	at = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = as
	if at == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	if ar == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto A
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	if F == 0 {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	d = c
	e = 388
	goto a
ak:
	Z = cX
	aa = c
	goto ac
C:
	cX = 0
	goto ak
D:
	ff = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[90])))
	fg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if ct == 0 {
		goto bc
	}
	fh = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, r, cs)
	a = m.M
	h = fh
bd:
	if h != 0 {
		goto be
	}
	aD = r
	aE = 0
	aF = 390
	goto O
aU:
	if 1073741823 < ai {
		J = c
		K = 386
		goto b
	}
	cq = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	cr = 386
	if cq != 0 {
		J = c
		K = cr
		goto b
	}
	ej = l
	ek = c
	el = cr
	goto L
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bJ + 1
bf:
	bK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bK {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto al
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	C = aN
	T = aM
	bN = b + 12
	bO = 2
	goto aW
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bU {
		goto am
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bV
	if bV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
bh:
	bX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[83])))
	aO = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[85])))
	eY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aO, eY)
	a = m.M
	if U == 0 {
		goto bi
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		p = U
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
	p = U
an:
	e2 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[93])))
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if b2 == 0 {
		goto bj
	}
	e4 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, p, b1)
	a = m.M
	q = e4
bk:
	if q == 0 {
		cX = p
		goto ak
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto ao
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = m.G32
	if e6 == e7 {
		goto bl
	}
	D = 0
	V = q
	b9 = b + 16
	ca = -2147483648
bm:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	W = Fn8150(m, V, b9, ca, aR)
	a = m.M
	if D == aR {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto ap
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	if W == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, e9, b+12, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto aq
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto ar
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	if ak != 0 {
		goto bn
	}
	cj = 0
	Z = cj
	aa = cj
	goto ac
bi:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bo
	}
	eZ = m.G20
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bZ, e0)
	a = m.M
	if e1 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	b0 = Fn8160(m, aO)
	a = m.M
	if b0 == 0 {
		goto C
	}
	p = b0
	goto an
bj:
	e5 = m.Env.PyObject_GetAttr(m, p, b1)
	a = m.M
	q = e5
	goto bk
bl:
	aP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b5 + 1
bp:
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b6 + 1
bq:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto as
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	D = aQ
	V = aP
	b9 = b + 12
	ca = 1
	goto bm
bn:
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ck {
		goto at
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cl
	if cl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	cm = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[83])))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[89])))
	fb = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aS, fb)
	a = m.M
	if X == 0 {
		goto br
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		r = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cn + 1
	r = X
	goto D
br:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto au
	}
	fc = m.G20
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, co, fd)
	a = m.M
	if fe != 0 {
		goto bs
	}
	d = c
	e = 390
	goto a
au:
	cp = Fn8160(m, aS)
	a = m.M
	if cp != 0 {
		r = cp
		goto D
	}
	d = c
	e = 390
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bc:
	fi = m.Env.PyObject_GetAttr(m, r, cs)
	a = m.M
	h = fi
	goto bd
be:
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto av
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
bt:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	al = m.Env.PyObject_VectorcallMethod(m, fk, b+12, int32(-2147483647), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto F
	}
	aT = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		cA = aT
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz
bu:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cB
	if cB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if al == 0 {
		d = c
		e = 390
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto aw
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aw:
	cE = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[83])))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[89])))
	fm = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aU, fm)
	a = m.M
	if Y == 0 {
		goto bv
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		s = Y
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF + 1
	s = Y
ax:
	fq = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[92])))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cJ == 0 {
		goto bw
	}
	fs = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, s, cI)
	a = m.M
	i = fs
bx:
	if i != 0 {
		goto by
	}
	G = 0
	H = c
	af = s
	I = 391
	goto f
bv:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ay
	}
	fn = m.G20
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cG, fo)
	a = m.M
	if fp != 0 {
		goto bz
	}
	d = c
	e = 391
	goto a
ay:
	cH = Fn8160(m, aU)
	a = m.M
	if cH != 0 {
		s = cH
		goto ax
	}
	d = c
	e = 391
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bw:
	ft = m.Env.PyObject_GetAttr(m, s, cI)
	a = m.M
	i = ft
	goto bx
by:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		goto az
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cM + 1
bA:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fv, b+12, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto G
	}
	aV = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		cQ = aV
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP
bB:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if am == 0 {
		d = c
		e = 391
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto aA
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < cV {
		L = cU
		N = c
		goto J
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV + 1
	L = cW
	N = c
	goto J
a0:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c5 + 1
bC:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ab != 0 {
		goto bD
	}
	aY = 0
aB:
	u = aY
	v = aX
	aZ = t
	goto a1
bD:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		aY = ab
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6 + 1
	aY = ab
	goto aB
a2:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bE
	}
	fz = m.G20
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, da, fA)
	a = m.M
	if fB == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	db = Fn8160(m, a0)
	a = m.M
	if db == 0 {
		goto P
	}
	w = db
	goto ad
a3:
	fF = m.Env.PyObject_GetAttr(m, w, dc)
	a = m.M
	j = fF
	goto a4
a7:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bF
	}
	fK = m.G20
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, dq, fL)
	a = m.M
	if fM == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dr = Fn8160(m, a2)
	a = m.M
	if dr == 0 {
		goto Q
	}
	x = dr
	goto ag
a8:
	fQ = m.Env.PyObject_GetAttr(m, x, ds)
	a = m.M
	k = fQ
	goto a9
}
func Fn8761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dB
	fQ = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 91308
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap + 29040
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ap+106044, c)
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
	Fn8548(m, dz+91097, 1000, dz+1614)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay + 91308
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 29040
	fN = m.G16
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ay+106044, c+32)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[97])))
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
	Fn8548(m, do+91097, h, do+1614)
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
	dI = Fn8649(m, l3, aY, c+56, c+72, l2, ao, dH+91308)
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
	dD = Fn8649(m, l3, aY, c+56, c+72, l2, ao, dC+91308)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[98])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[99])))
	aI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[101])))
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
	j = Fn8762(m, E, b)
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
	bh = Fn8544(m, aI)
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
	bp = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[97])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[98])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[99])))
	aK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[100])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[102])))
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
	br = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[103])))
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
	k = Fn8762(m, C, G)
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
	bC = Fn8544(m, aK)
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
	bK = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[104])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[99])))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[105])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[106])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[107])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[108])))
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
	bP = Fn8656(m, eA)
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
	ar = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[109])))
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
	b0 = Fn8544(m, aM)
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
	p = Fn8534(m, X, ca, cb)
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
	eY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[99])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[105])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[110])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[111])))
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
	co = Fn8544(m, aQ)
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
	q = Fn8534(m, Z, cx, cy)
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[112])))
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
	as = Fn8762(m, i, Q)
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
	cT = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[113])))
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
	B = Fn8762(m, D, J)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[114])))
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
func Fn9141(m *base.Module) int32 {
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
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	W = Fn9169(m, b+156, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = W
	if W == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[127])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	X = Fn9169(m, b+152, b+160, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[135]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	Y = Fn9169(m, b+148, b+160, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	Z = Fn9169(m, b+144, b+160, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	aa = Fn9169(m, b+140, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156]))) = aa
	if aa == 0 {
		goto a
	}
	B = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	ab = Fn9169(m, b+136, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161]))) = ab
	if ab == 0 {
		goto a
	}
	C = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[163])))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[164])))
	ac = Fn9169(m, b+132, b+160, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[165]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1
	fQ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[169])))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	ad = Fn9169(m, b+128, b+160, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[171]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	ae = Fn9169(m, b+124, b+160, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178]))) = ae
	if ae == 0 {
		goto a
	}
	h = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	fS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = fS
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cp
	af = Fn9169(m, b+120, b+160, co, cn, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	ag = Fn9169(m, b+116, b+160, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	ah = Fn9169(m, b+112, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[193]))) = ah
	if ah == 0 {
		goto a
	}
	q = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	ai = Fn9169(m, b+108, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	aj = Fn9169(m, b+104, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202]))) = aj
	if aj == 0 {
		goto a
	}
	k = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	al = Fn9169(m, b+100, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127])))
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[208])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	am = Fn9169(m, b+96, b+160, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[210]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127])))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	an = Fn9169(m, b+92, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[127])))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[216])))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[217])))
	ao = Fn9169(m, b+88, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[218]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[127])))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[221])))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[222])))
	ap = Fn9169(m, b+84, b+160, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[223]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
	aq = Fn9169(m, b+80, b+160, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[227]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[127])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[230])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
	ar = Fn9169(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[232]))) = ar
	if ar == 0 {
		goto a
	}
	L = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[127])))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[235])))
	as = Fn9169(m, b+72, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[236]))) = as
	if as == 0 {
		goto a
	}
	N = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127])))
	dU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[238])))
	dV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[239])))
	at = Fn9169(m, b+68, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[240]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[127])))
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[243])))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[244])))
	au = Fn9169(m, b+64, b+160, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[245]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	fT = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fT
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	av = Fn9169(m, b+60, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	aw = Fn9169(m, b+56, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[270]))) = aw
	if aw == 0 {
		goto a
	}
	s = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	ax = Fn9169(m, b+52, b+160, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[276]))) = ax
	if ax == 0 {
		goto a
	}
	O = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[127])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[278])))
	eI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[279])))
	ay = Fn9169(m, b+48, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[280]))) = ay
	if ay == 0 {
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	eM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[282])))
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[279])))
	az = Fn9169(m, b+44, b+160, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[283]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[127])))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[286])))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[279])))
	aA = Fn9169(m, b+40, b+160, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[287]))) = aA
	if aA == 0 {
		goto a
	}
	Q = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[127])))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[289])))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[279])))
	aB = Fn9169(m, b+36, b+160, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[290]))) = aB
	if aB == 0 {
		goto a
	}
	v = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[293])))
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[294])))
	aC = Fn9169(m, b+32, b+160, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[295]))) = aC
	if aC == 0 {
		goto a
	}
	I = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e7
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e8
	fU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(fU, int64(32))
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[127])))
	fa = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[298])))
	aE = Fn9169(m, b+28, b+160, e9, aD, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[299]))) = aE
	if aE == 0 {
		goto a
	}
	w = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fb
	fV = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fV
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fc
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[302])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[303])))
	aG = Fn9169(m, b+24, b+160, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[304]))) = aG
	if aG == 0 {
		goto a
	}
	x = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fh
	fW = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fW
	fi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fi
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	fj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[127])))
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[306])))
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[307])))
	aI = Fn9169(m, b+20, b+160, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[308]))) = aI
	if aI == 0 {
		goto a
	}
	n = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fn
	fX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fX
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fq
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[311])))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[312])))
	aK = Fn9169(m, b+16, b+160, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[313]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fv
	fY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fY
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fz
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	aN = Fn9169(m, b+12, b+160, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[282])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[321])))
	aP = Fn9169(m, b+8, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[322]))) = aP
	if aP == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[289])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[324])))
	aQ = Fn9169(m, b+4, b+160, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[325]))) = aQ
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
func Fn12041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	es = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = es
	fT = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[327])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 57922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29040
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, af+106044, b+32)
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
	Fn11761(m, eq+57897, 491, eq+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH + 57922
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH + 29040
	fQ = m.G16
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aH+106044, b+64)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[328])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[329])))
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
	ez = Fn11947(m, l3, bt, b+88, b+104, l2, ae, ey+57922)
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
	eu = Fn11947(m, l3, bt, b+88, b+104, l2, ae, et+57922)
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
	Fn11761(m, ef+57897, aa, ef+1278)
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
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[330])))
	aW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[331])))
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
	bX = Fn11768(m, aW)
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
	Fn11761(m, ck+57897, 506, ck+1278)
	a = m.M
	Fn11960(m, r, b+116, b+120, b+124)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[332])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = db + 9434
	fp = m.G43
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, db+10539, b)
	a = m.M
	d1 = 0
bp:
	j = d1
	k = 519
	goto a
aN:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT + 9434
	fb = m.G43
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, cT+10539, b+16)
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
	dj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[333])))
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
	fg = Fn11959(m, z, u)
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
	W = Fn12035(m, d, A, 1)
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
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[329])))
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
	fD = Fn11959(m, C, v)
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
	Fn11720(m, fN)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11720(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	fP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11720(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	Fn11955(m, N, o, av, n)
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
	Fn11761(m, dL+57897, ay, dL+1278)
	a = m.M
	Fn11960(m, N, b+120, b+124, b+116)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[332])))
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
func Fn12386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ec = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	d7 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[336])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 29040
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, at+106044, b+32)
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
	Fn12309(m, d4+83594, 31, d4+2383)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ + 29040
	gz = m.G16
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aQ+106044, b+64)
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
	ep = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[339])))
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
	Fn12309(m, bG+83594, 32, bG+2383)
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
	ej = Fn12387(m, l3, bn, b+128, b+96, l2, as, ei+86521)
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
	ee = Fn12387(m, l3, bn, b+128, b+96, l2, as, ed+86521)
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
	U = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[340])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[341])))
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
	Fn12309(m, dH+83594, am, dH+2383)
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
	Fn12309(m, dF+83594, B, dF+2383)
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
	dh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[342])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[343])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[347])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(ai+698544+be<<2)))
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
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[348])))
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
	cF = Fn12389(m, az)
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
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[343])))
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
	cy = Fn12389(m, ay)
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[349])))
	ft = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fu = m.G33
	if ft == fu {
		g = aw
		goto bd
	}
	cj = Fn12388(m, aw, fs)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[343])))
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
	e1 = m.Env.PyErr_Format(m, e0, eY+106444, b)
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
	fp = m.Env.PyErr_Format(m, fo, fm+106444, b+16)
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
	co = Fn12389(m, ax)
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
	m.Env.PyErr_SetString(m, fB, fz+76905)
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
	m.Env.PyErr_SetString(m, fK, fI+76905)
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
	m.Env.PyErr_SetString(m, fT, fR+76905)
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
	m.Env.PyErr_SetString(m, gd, gb+58366)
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
	dk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[350])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[351])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[352])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[353])))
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
