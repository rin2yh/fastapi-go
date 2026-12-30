//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p73"
	"unsafe"
)

func Fn444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, aG, cz, U, aH, ak, aI, al, aJ, am, cA, cB, an, aK, ao int32
	var aL, V, cC, cD, cE, ap, cF, cG, aM, aq, ar, aN, cH, aO, aP, as int32
	var v, w, cI, cJ, cK, cL, aQ, at, au, l, aR, cM, aS, cN, aT, cO int32
	var cP, g, W, aU, aV, cQ, aW, cR, aX, av, cS, cT, aY, aw, aZ, cU int32
	var cV, cW, cX, a0, a1, c, a2, a3, a4, cY, cZ, a5, a6, X, a7, c0 int32
	var a8, ax, a9, ba, A, c1, c2, c3, c4, ay, bb, bc, c5, c6, c7, Y int32
	var bd, az, be, bf, bg, aA, B, C, bh, bi, h, bj, bk, c8, aB, n int32
	var D, c9, da, bl, bm, bn, bo, bp, e, d, j, bq, db, br, bs, bt int32
	var dc, dd, de, df, dg, bu, dh, di, x, bv, bw, bx, dj, by, bz, y int32
	var bA, bB, dk, dl, i, bC, bD, bE, bF, bG, dm, dn, f, bH, aC, bI int32
	var bJ, bK, bL, do, dp, bM, bN, bO, bP, dq, dr, aD, bQ, bR, Z, bS int32
	var bT, ds, dt, du, dv, bU, bV, bW, bX, bY, bZ, dw, b0, b1, dx, dy int32
	var dz, b2, b3, b4, b5, E, F, G, H, b6, z, o, p, q, r, s int32
	var b7, b8, b9, ca, cb, cc, cd, I, J, K, L, N, O, ce, cf, cg int32
	var ch, ci, cj, aa, ab, ac, ad, ae, aE, ck, aF, P, Q, R, cl, cm int32
	var t, u, cn, co, k, af, cp, cq, ag, cr, cs, S, ah, dA, dB, dC int32
	var ai, ct, cu, aj, cv, cw, cx, T int32
	var dD int64
	_, _, _, _, _, _, _ = cE, c4, c7, dg, dv, dz, dC
	cy = m.G0
	b = cy - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	aG = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto s
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 54049
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 24961
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+94797, b+80)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	cx = m.G1
	Fn346(m, cx+54024, 124, cx+903)
	a = m.M
	T = 0
f:
	m.G0 = b + 160
	return T
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 54049
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 24961
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+94797, b+112)
	a = m.M
	goto d
S:
	S = v + 2
	goto a
T:
	S = v + 3
	goto a
g:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = Fn440(m, au, at, at)
	a = m.M
	if l != 0 {
		goto U
	}
	aR = m.G1
	Fn346(m, aR+54024, 133, aR+903)
	a = m.M
	k = at
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if af == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == 0 {
		T = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		T = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		T = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	T = k
	goto f
u:
	aM = (2 - l2) & 3
	if aM == 0 {
		as = l2
		goto V
	}
	aq = l2
	ar = b + 152 + l2<<2
	aN = aM
W:
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cH == 0 {
		S = aq
		goto a
	}
	aO = aq + 1
	aP = aN + -1
	if aP != 0 {
		aq = aO
		ar = ar + 4
		aN = aP
		goto W
	}
	as = aO
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = as
	w = b + 152 + as<<2
X:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if cI == 0 {
		S = v
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cJ != 0 {
		goto Y
	}
	S = v + 1
	goto a
P:
	ap = 0
	cF = m.G1
	cG = Fn430(m, l3, aH, b+136, ap, b+152, l2, U, cF+54049, ap)
	a = m.M
	if cG < ap {
		goto d
	}
	goto u
s:
	if l2 != 2 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	goto g
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	am = 0
	cA = m.G1
	cB = Fn430(m, l3, aH, b+136, am, b+152, l2, U, cA+54049, am)
	a = m.M
	if cB < am {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	goto t
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cK == 0 {
		goto S
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cL == 0 {
		goto T
	}
	aQ = v + 4
	if aQ != 2 {
		v = aQ
		w = w + 16
		goto X
	}
	goto g
U:
	cM = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[2])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aT == 0 {
		goto ad
	}
	cO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l, aS)
	a = m.M
	g = cO
ae:
	W = 0
	if g == W {
		I = W
		J = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[3])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if aX == 0 {
		goto af
	}
	av = 133
	cS = m.G1
	cT = m.Env.Py_EnterRecursiveCall(m, cS+12646)
	a = m.M
	if cT == 0 {
		goto ag
	}
	aY = 0
	E = g
	F = aY
	G = aY
	H = av
h:
	b6 = 0
	z = E
	o = b6
	p = F
	q = b6
	r = G
	s = H
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if r == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if p == 0 {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		aa = o
		ab = q
		ac = s
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		ad = q
		ae = o
		aE = s
		goto x
	}
	cg = o
	ch = p
	ci = q
	cj = s
ah:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aa = cg
	ab = ci
	ac = cj
n:
	ad = ab
	ae = aa
	aE = ac
x:
	ck = m.G1
	Fn346(m, ck+54024, aE, ck+903)
	a = m.M
	aF = 0
	if ae == aF {
		t = ad
		u = aF
		goto o
	}
	P = ad
	Q = ae
	R = aF
y:
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		t = P
		u = R
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		t = P
		u = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	t = P
	u = R
o:
	if t == 0 {
		k = u
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		k = u
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		k = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
	goto b
ad:
	cP = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	g = cP
	goto ae
p:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		aa = K
		ab = N
		ac = O
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		ad = N
		ae = K
		aE = O
		goto x
	}
	cg = K
	ch = L
	ci = N
	cj = O
	goto ah
c:
	K = I
	L = J
	N = 0
	O = 133
	goto p
ai:
	cd = m.G1
	Fn346(m, cd+54024, 133, cd+903)
	a = m.M
	k = 0
	goto b
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G31
	if a4 == cY {
		goto aj
	}
	cZ = m.G30
	if a4 != cZ {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		A = a5
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		a8 = a6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = c0
al:
	ax = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if a9 <= 1073741823 {
		bf = a9
		bg = X
		aA = ax
		goto C
	}
	B = X
	C = ax
D:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		e = B
		d = C
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bn = B
		bo = c
		bp = C
		goto E
	}
	e = B
	d = C
i:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
am:
	db = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(db))) = d
	br = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bs == 0 {
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt != 0 {
		goto ao
	}
an:
	dc = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+58379, b)
	a = m.M
	bv = 134
ap:
	bw = 0
	z = j
	o = e
	p = bw
	q = d
	r = bw
	s = bv
	goto l
af:
	a0 = 0
	a1 = m.Env.PyObject_Call(m, g, aW, a0)
	a = m.M
	if a1 != 0 {
		c = a1
		goto z
	}
	E = g
	F = 0
	G = a0
	H = 133
	goto h
ag:
	aw = 0
	aZ = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		c = aZ
		goto z
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		E = g
		F = 0
		G = aw
		H = av
		goto h
	}
	cV = m.G1
	cW = m.G14
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+45831)
	a = m.M
	E = g
	F = 0
	G = aw
	H = av
	goto h
F:
	E = n
	F = b3
	G = b4
	H = b5
	goto h
G:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	dw = Fn446(m)
	a = m.M
	if dw != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	b0 = m.G1
	if n != 0 {
		goto ar
	}
	b1 = 24961
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G24
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+48057, b+64)
	a = m.M
aq:
	if n == 0 {
		goto ai
	}
	b2 = 0
	b3 = b2
	b4 = b2
	b5 = 133
	goto F
E:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	e = bn
	d = bp
	goto i
ak:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		I = W
		J = c
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	n = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto at
	}
	bX = 0
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
	B = bg
	C = aA
	goto D
au:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
av:
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= be {
		B = Y
		C = az
		goto D
	}
	bf = be
	bg = Y
	aA = az
	goto C
B:
	if A < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c1 = m.G1
	c2 = m.G24
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+94881, b+32)
	a = m.M
	I = W
	J = c
	goto c
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto au
	}
	A = ba
	goto B
aw:
	ay = 0
	if A < ay {
		I = ay
		J = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bb = m.G1
	if A != 0 {
		goto ax
	}
	bc = 24961
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G24
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+48057, b+48)
	a = m.M
	I = ay
	J = c
	goto c
ax:
	bc = 95378
	goto ay
at:
	D = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if D == 0 {
		bX = 1
		goto G
	}
	c9 = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	da = Fn445(m, c9)
	a = m.M
	if !(0 <= da) {
		b3 = h
		b4 = D
		b5 = 133
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		e = n
		d = D
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		e = n
		d = D
		goto i
	}
	bn = n
	bo = h
	bp = D
	goto E
J:
	bW = m.G1
	Fn346(m, bW+54024, bV, bW+903)
	a = m.M
	P = bU
	Q = e
	R = 0
	goto y
q:
	bU = d
	bV = 134
	goto J
az:
	bx = 0
	dj = m.Env.PyList_Extend(m, j, x)
	a = m.M
	if dj < bx {
		z = j
		o = e
		p = x
		q = d
		r = bx
		s = bu
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	y = m.Env.PyList_AsTuple(m, j)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if y == 0 {
		goto q
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[4])))
	i = m.Env.PyUnicode_Join(m, dl, y)
	a = m.M
	if i != 0 {
		goto aA
	}
	bC = 0
	z = y
	o = e
	p = bC
	q = d
	r = bC
	s = 134
	goto l
ao:
	bu = 134
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[5])))
	x = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, au, di)
	a = m.M
	if x != 0 {
		goto az
	}
	bv = bu
	goto ap
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aB:
	bG = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	f = m.Env.PyObject_VectorcallMethod(m, dn, b+136, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto r
	}
	aC = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		bJ = aC
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI
aC:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if f == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G20
	if bL == do {
		goto aD
	}
	dp = m.G5
	if f != dp {
		goto aE
	}
aD:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aF:
	bP = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aD = m.Env.PyObject_VectorcallMethod(m, dr, b+136, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aD != 0 {
		goto aG
	}
	bU = f
	bV = 135
	goto J
aE:
	bT = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 25192
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+24732, b+16)
	a = m.M
	K = e
	L = f
	N = d
	O = 134
	goto p
aG:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		K = e
		L = aD
		N = f
		O = 135
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	P = f
	Q = e
	R = Z
	goto y
ar:
	b1 = 95378
	goto as
}
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aM, cD, al, aN, cE, cF, aO, cG, aP, cH, aQ, aR, r, aS int32
	var cI, cJ, cK, cL, cM, am, cN, cO, cP, cQ, R, aT, aU, aV, cR, an int32
	var cS, K, aW, aX, cT, cU, cV, aY, S, cW, cX, cY, f, cZ, c0, ao int32
	var ap, aZ, a0, a1, a2, A, s, a3, a4, c1, t, a5, e, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, c2, c3, c4, c5, bg, bh, bi, bj, bk int32
	var bl, c6, aq, c7, L, bm, bn, c8, c9, da, bo, db, ar, bp, dc, dd int32
	var g, de, df, as, at, bq, br, bs, bt, B, u, bu, bv, dg, v, bw int32
	var C, bx, by, bz, bA, bB, bC, bD, bE, bF, D, bG, bH, i, bI, bJ int32
	var au, bK, dh, T, bL, bM, d, di, bN, dj, bO, dk, dl, E, bP, dm int32
	var av, dn, N, bQ, bR, do, dp, dq, bS, h, dr, ds, aw, ax, bT, bU int32
	var bV, bW, F, bX, w, bY, dt, x, bZ, c, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, du, dv, dw, dx, b9, ca, cb, cc, y, cd, dy, ay, ce int32
	var dz, dA, z, O, cf, cg, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var ch, ci, U, V, W, aJ, X, Y, Z, aa, ab, ac, cj, ck, j, k int32
	var l, n, o, cl, cm, G, p, H, I, cn, co, ad, ae, af, cp, cq int32
	var J, P, cr, aK, ag, ah, cs, ct, aL, cu, q, ai, cv, cw, aj, cx int32
	var cy, ak, cz, cA, cB, Q int32
	var dB int64
	_, _, _ = cM, cQ, cY
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aM = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	dB = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	if l3 == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto a
	}
	if al == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	aN = 0
	cE = m.G1
	cF = Fn1731(m, l3, l1+l2<<2, b+64, b+56, aN, al, cE+4734)
	a = m.M
	if cF < aN {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO != 0 {
		aR = aO
		goto R
	}
	cG = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto S
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
S:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	aR = aQ
R:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r != 0 {
		goto T
	}
	aS = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 4734
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, aS+84514, b+48)
	a = m.M
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	cB = m.G1
	Fn1645(m, cB+4706, 87, cB+2171)
	a = m.M
	Q = 0
e:
	m.G0 = b + 80
	return Q
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		Q = q
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		Q = q
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		Q = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = q
	goto e
l:
	cu = m.G1
	Fn1645(m, cu+4706, aL, cu+2171)
	a = m.M
	q = 0
	goto b
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = m.G21
	if cZ == c0 {
		goto U
	}
	A = f
	s = 0
	a3 = b + 68
	a4 = -2147483648
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	c1 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[13])))
	if t == 0 {
		bd = A
		be = s
		goto W
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a5 + 1
X:
	e = m.Env.PyObject_Vectorcall(m, A, a3, a4, t)
	a = m.M
	if s == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if e != 0 {
		goto Y
	}
	bc = 0
	bd = bc
	be = bc
W:
	bf = 0
	j = bf
	k = bd
	l = be
	n = bf
	o = 94
f:
	if l == 0 {
		G = j
		p = k
		H = n
		I = o
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		G = j
		p = k
		H = n
		I = o
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		G = j
		p = k
		H = n
		I = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	G = j
	p = k
	H = n
	I = o
g:
	if p == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if G == 0 {
		J = H
		P = I
		goto h
	}
	ad = G
	ae = H
	af = I
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		J = ae
		P = af
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		J = ae
		P = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	J = ae
	P = af
h:
	cr = m.G1
	Fn1645(m, cr+4706, P, cr+2171)
	a = m.M
	aK = 0
	if J == aK {
		q = aK
		goto b
	}
	ag = aK
	ah = J
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		q = ag
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		q = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	q = ag
	goto b
v:
	aL = 94
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 4734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 24961
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, S+94797, b+16)
	a = m.M
	goto a
T:
	aV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	an = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	cS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cR, an, cS)
	a = m.M
	if K == 0 {
		goto ab
	}
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aW {
		f = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aW + 1
	f = K
	goto m
Q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
r:
	if l2 != 0 {
		goto s
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 4734
	cN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, am+84514, b)
	a = m.M
	goto a
ab:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ac
	}
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, aX, cU)
	a = m.M
	if cV == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aY = Fn1648(m, an)
	a = m.M
	if aY != 0 {
		f = aY
		goto m
	}
	goto v
U:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aZ + 1
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	A = ao
	s = ap
	a3 = b + 64
	a4 = 1
	goto V
Y:
	c2 = m.G12
	if e == c2 {
		goto x
	}
	c3 = m.G11
	if e == c3 {
		goto x
	}
	c4 = m.G5
	if e != c4 {
		goto af
	}
x:
	c5 = m.G12
	bi = base.B2i32(e == c5)
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if bi == 0 {
		goto ah
	}
	bl = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[14])))
	aq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[16])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, c6, aq, c7)
	a = m.M
	if L == 0 {
		goto ai
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		g = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	g = L
z:
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	df = m.G21
	if de == df {
		goto aj
	}
	B = g
	u = 0
	bu = b + 68
	bv = -2147483648
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dg = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[17])))
	if v == 0 {
		bE = B
		bF = u
		goto al
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bw + 1
am:
	C = m.Env.PyObject_Vectorcall(m, B, bu, bv, v)
	a = m.M
	if u == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if C != 0 {
		goto an
	}
	bD = 0
	bE = bD
	bF = bD
al:
	G = bE
	p = bF
	H = 0
	I = 93
	goto g
C:
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		j = X
		k = Y
		l = aa
		n = ab
		o = ac
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		j = X
		k = Y
		l = aa
		n = ab
		o = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	j = X
	k = Y
	l = aa
	n = ab
	o = ac
	goto f
i:
	aJ = 0
	X = U
	Y = aJ
	Z = V
	aa = aJ
	ab = aJ
	ac = W
	goto C
af:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bg <= bh {
		bi = bh
		goto ag
	}
	U = bg
	V = e
	W = 94
	goto i
c:
	di = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[18])))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bO == 0 {
		goto ao
	}
	dk = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	E = dk
ap:
	if E != 0 {
		goto aq
	}
	J = d
	P = 98
	goto h
ah:
	db = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[19])))
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		d = ar
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[19])))
	d = dd
	goto c
ai:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto D
	}
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bn, c9)
	a = m.M
	if da != 0 {
		goto ar
	}
	aL = 93
	goto l
D:
	bo = Fn1648(m, aq)
	a = m.M
	if bo != 0 {
		g = bo
		goto z
	}
	aL = 93
	goto l
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aj:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
as:
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < br {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = br + 1
at:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	B = as
	u = at
	bu = b + 64
	bv = 1
	goto ak
an:
	D = m.Env.PySet_New(m, C)
	a = m.M
	if D == 0 {
		U = 0
		V = C
		W = 93
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	i = m.Env.PySequence_List(m, D)
	a = m.M
	if i == 0 {
		ad = D
		ae = 0
		af = 93
		goto Z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	au = 0
	bK = 93
	dh = m.Env.PyList_Sort(m, i)
	a = m.M
	if dh < au {
		U = au
		V = i
		W = bK
		goto i
	}
	T = m.Env.PyList_AsTuple(m, i)
	a = m.M
	if T == 0 {
		U = au
		V = i
		W = bK
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		d = T
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		d = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = T
	goto c
ao:
	dl = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	E = dl
	goto ap
aq:
	bP = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[14])))
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[20])))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dm, av, dn)
	a = m.M
	if N == 0 {
		goto au
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		h = N
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ + 1
	h = N
H:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = m.G21
	if dr == ds {
		goto av
	}
	F = h
	bX = b + 68
	w = 0
	bY = -2147483648
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	dt = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[17])))
	if x == 0 {
		b7 = F
		b8 = w
		goto ax
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ + 1
ay:
	c = m.Env.PyObject_Vectorcall(m, F, bX, bY, x)
	a = m.M
	if w == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto J
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	if c != 0 {
		goto az
	}
	b6 = 0
	b7 = b6
	b8 = b6
ax:
	aA = 0
	aB = b7
	aC = b8
	aD = 100
K:
	aE = aA
	aF = aB
	aG = 0
	aH = aC
	aI = aD
aA:
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if aG == 0 {
		j = aE
		k = aF
		l = aH
		n = d
		o = aI
		goto f
	}
	X = aE
	Y = aF
	Z = aG
	aa = aH
	ab = d
	ac = aI
	goto C
M:
	az = 0
	aA = az
	aB = az
	aC = az
	aD = 100
	goto K
au:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aB
	}
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bR, dp)
	a = m.M
	if dq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bS = Fn1648(m, av)
	a = m.M
	if bS == 0 {
		goto M
	}
	h = bS
	goto H
av:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bT + 1
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bU + 1
aD:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	F = aw
	bX = b + 64
	w = ax
	bY = 1
	goto aw
az:
	du = m.G12
	if c == du {
		goto O
	}
	dv = m.G11
	if c == dv {
		goto O
	}
	dw = m.G5
	if c != dw {
		goto aE
	}
O:
	dx = m.G12
	cc = base.B2i32(c == dx)
aF:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if cc != 0 {
		goto aG
	}
	if 1073741823 < y {
		goto P
	}
	cd = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	dy = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[21])))
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ce {
		z = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ce + 1
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[21])))
	z = dA
d:
	O = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if O != 0 {
		goto aH
	}
	cf = 0
	aA = z
	aB = cf
	aC = cf
	aD = 98
	goto K
aE:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if b9 <= ca {
		cc = ca
		goto aF
	}
	cb = 0
	aE = b9
	aF = cb
	aG = c
	aH = cb
	aI = 100
	goto aA
aG:
	if 1073741823 < y {
		z = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	if y == 1073741823 {
		z = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		z = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = c
	goto d
aH:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = E
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = d
	ag = O
	ah = d
	goto aa
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cA, b, cB, ap, aq, aL, cC, cD, q, T, cE, cF, cG, U, aM int32
	var c, aN, cH, aO, cI, aP, cJ, V, cK, cL, cM, aQ, aR, cN, r, aS int32
	var W, aT, ar, aU, aV, X, I, cO, aW, aX, aY, aZ, Y, cP, a0, a1 int32
	var cQ, as, a2, at, cR, i, Z, au, aa, s, ab, a3, a4, cS, ac, a5 int32
	var ad, ae, af, cT, a6, cU, a7, cV, a8, cW, av, aw, ax, ay, a9, cX int32
	var ba, bb, cY, bc, h, cZ, bd, c0, be, c1, c2, t, bf, bg, bh, bi int32
	var az, bj, bk, aA, bl, bm, bn, bo, c3, u, c4, c5, c6, j, bp, bq int32
	var br, bs, c7, c8, bt, c9, da, bu, bv, bw, bx, by, db, bz, dc, bA int32
	var dd, de, f, bB, df, dg, bC, bD, bE, bF, bG, ag, dh, bH, di, aB int32
	var ah, ai, aj, bI, ak, d, J, k, g, dj, dk, bJ, dl, aC, bK, aD int32
	var bL, bM, aE, aF, bN, bO, dm, dn, do, bP, bQ, bR, bS, dp, dq, A int32
	var bT, bU, dr, bV, bW, bX, aG, bY, bZ, B, b0, b1, ds, dt, b2, b3 int32
	var b4, e, al, b5, b6, aH, du, b7, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, am, l, b8, dG, dH, b9, dI, ca, p, cb, cc, dJ, cd int32
	var dK, dL, dM, aI, ce, cf, aJ, cg, ch, v, w, x, y, ci, cj, K int32
	var L, N, O, ck, cl, cm, cn, co, cp, C, D, E, F, G, H, cq int32
	var cr, n, o, cs, z, P, Q, an, ct, cu, cv, cw, ao, cx, cy, cz int32
	var R, S int32
	var dN int64
	_, _, _ = cG, cM, cQ
	aK = 0
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	cB = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	if l3 == aK {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto b
	}
	if ap == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 95378
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, V+94797, b)
	a = m.M
b:
	cz = m.G1
	Fn2452(m, cz+76940, 204, cz+1773)
	a = m.M
	R = b
	S = 0
c:
	m.G0 = R + 112
	return S
r:
	aS = 0
	if r == aS {
		goto s
	}
	W = 205
	aT = 0
	ar = m.Env.PyObject_Size(m, r)
	a = m.M
	if ar != -1 {
		goto P
	}
	v = r
	w = 0
	x = aT
	y = W
d:
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		C = w
		D = x
		E = y
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cj
	if cj == 0 {
		cm = v
		cn = w
		co = x
		cp = y
		goto t
	}
	C = w
	D = x
	E = y
e:
	if D == 0 {
		n = C
		o = E
		goto a
	}
	F = C
	G = D
	H = E
h:
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cq {
		n = F
		o = H
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cr
	if cr != 0 {
		n = F
		o = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = F
	o = H
a:
	cs = m.G1
	Fn2452(m, cs+76940, o, cs+1773)
	a = m.M
	z = b
	P = n
	Q = aS
Q:
	an = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if an == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	if P == 0 {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cv {
		goto j
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cw
	if cw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if ao == 0 {
		R = z
		S = Q
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cx {
		R = z
		S = Q
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cy
	if cy != 0 {
		R = z
		S = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	R = z
	S = Q
	goto c
R:
	cN = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	r = cN
	goto r
S:
	if q == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	cH = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[23])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aP == aN {
		goto R
	}
	cJ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	r = cJ
	goto r
p:
	if l2 != 1 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	c = U
	goto k
q:
	cC = m.G1
	cD = Fn2492(m, l3, l1+l2<<2, b+80, b+56, l2, ap, cC+77101)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cD < 0 {
		goto S
	}
	if l2 != 0 {
		c = q
		goto k
	}
	if q != 0 {
		c = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 77101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 95378
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+94797, b+32)
	a = m.M
	goto b
N:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	goto q
s:
	n = 0
	o = 205
	goto a
t:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	C = cn
	D = co
	E = cp
	goto e
l:
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		C = L
		D = N
		E = O
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		C = L
		D = N
		E = O
		goto e
	}
	cm = K
	cn = L
	co = N
	cp = O
	goto t
P:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	X = ar
	I = b + 95
V:
	cO = m.G1
	aW = 100
	aX = base.I32_div_s(X, aW)
	aY = X - aX*aW
	aZ = aY >> 31
	Y = aY ^ aZ - aZ
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO+160464+Y<<1))))
	*(*uint16)(unsafe.Add(a, uint32(I+-3))) = uint16(cP)
	a0 = I + -2
	if 198 < uint32(X+99) {
		X = aX
		I = a0
		goto V
	}
	a1 = I + -3
	cQ = base.B2i32(uint32(Y) < 10)
	if uint32(Y) < 10 {
		goto W
	}
	as = a1
X:
	a2 = b + 94 - as
	if -1 < ar {
		i = a2
		Z = as
		goto Y
	}
	if uint32(Y) < 10 {
		goto Z
	}
	at = I + -4
aa:
	cR = 45
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cR)
	i = a2 + 1
	Z = at
Y:
	if i == 1 {
		goto ab
	}
	au = 0
	if au < i {
		goto ac
	}
	aa = au
ad:
	s = m.Env.PyUnicode_New(m, aa, int32(127))
	a = m.M
	if s != 0 {
		goto ae
	}
	n = au
	o = 205
	goto a
W:
	as = a0
	goto X
Z:
	at = a1
	goto aa
f:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[23])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto af
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	t = c1
ag:
	if t != 0 {
		goto ah
	}
	v = h
	w = 0
	x = aT
	y = W
	goto d
ab:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	bc = m.Env.PyUnicode_FromOrdinal(m, cY)
	a = m.M
	if bc == 0 {
		goto s
	}
	h = bc
	goto f
ae:
	ab = aa - i
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a3&32 == 0 {
		goto ai
	}
	if a3&64 != 0 {
		goto aj
	}
	a4 = 28
ak:
	ac = s + a4
al:
	if ab < 1 {
		goto v
	}
	if ab == 0 {
		goto v
	}
	base.MemoryFill(m, ac, int32(32), ab)
v:
	if i < 1 {
		h = s
		goto f
	}
	a5 = i & 3
	if uint32(i) < 4 {
		aw = 0
		goto am
	}
	ad = 0
an:
	ae = ac + ab + ad
	af = Z + ad
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(cT)
	a6 = 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(af+a6))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a6))) = uint8(cU)
	a7 = 2
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(af+a7))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a7))) = uint8(cV)
	a8 = 3
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(af+a8))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a8))) = uint8(cW)
	av = ad + 4
	if i&2147483644 != av {
		ad = av
		goto an
	}
	if a5 == 0 {
		h = s
		goto f
	}
	aw = av
am:
	ax = ac + (aw + aa - i)
	ay = Z + aw
	a9 = a5
ao:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cX)
	ba = 1
	bb = a9 + -1
	if bb != 0 {
		ax = ax + ba
		ay = ay + ba
		a9 = bb
		goto ao
	}
	h = s
	goto f
ac:
	aa = i
	goto ad
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ac = cS
	goto al
aj:
	a4 = 20
	goto ak
af:
	c2 = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	t = c2
	goto ag
ah:
	bf = m.Env.PyObject_Size(m, t)
	a = m.M
	if bf == -1 {
		v = h
		w = 0
		x = t
		y = W
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if bf == 1 {
		goto ap
	}
	bi = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[24])))
	bj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bj {
		u = az
		goto x
	}
	bm = bj
	bn = az
	bo = bi + 833296
aq:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	u = c3
x:
	c4 = m.G5
	if u != c4 {
		j = u
		goto ar
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[25])))
	j = c6
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
as:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bs = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = Fn2501(m, b+80, 4, c9+da+19, bt<<25>>31+int32(uint32(bt)>>2)&7)
	a = m.M
	if bu != 0 {
		goto at
	}
	v = h
	w = 0
	x = j
	y = W
	goto d
ap:
	bk = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[28])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bl {
		u = aA
		goto x
	}
	bm = bl
	bn = aA
	bo = bk + 832848
	goto aq
at:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	db = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[23])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bA == 0 {
		goto au
	}
	dd = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	f = dd
av:
	if f != 0 {
		goto aw
	}
	n = 0
	o = 206
	goto a
au:
	de = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	f = de
	goto av
aw:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = m.G30
	if bB == df {
		goto ax
	}
	dg = m.G31
	if bB != dg {
		goto ay
	}
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if bC <= 1073741823 {
		goto az
	}
	ak = 0
	d = f
	J = 0
m:
	k = ak
	g = 0
n:
	if J != 0 {
		goto aA
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = m.G30
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dj != dk {
		goto aB
	}
	if bJ <= k {
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(dl+k<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bK < 1073741824 {
		bM = bK
		aE = aC
		goto B
	}
	aF = aC
C:
	e = aF
	al = k + 1
aC:
	if g == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = m.G20
	if aH != du {
		goto aD
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		l = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b7 + 1
	l = e
D:
	b8 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	b9 = 3
	dI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+16))
	p = Fn2501(m, b+68, b9, dI+b9, ca<<25>>31+int32(uint32(ca)>>2)&7)
	a = m.M
	if p != 0 {
		goto aE
	}
	K = l
	L = e
	N = d
	O = 207
	goto l
E:
	if 1073741823 < aB {
		ak = ah
		d = ai
		J = aj
		goto m
	}
	bI = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		ak = ah
		d = ai
		J = aj
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = ah
	d = ai
	J = aj
	goto m
ay:
	bF = 0
	bG = 206
	ag = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ag != 0 {
		goto aF
	}
	K = f
	L = bF
	N = 0
	O = bG
	goto l
az:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	bE = 0
	aB = bD
	ah = bE
	ai = f
	aj = bE
	goto E
aF:
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dh)+112))
	if bH == 0 {
		K = f
		L = bF
		N = ag
		O = bG
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = di
	ah = -1
	ai = ag
	aj = bH
	goto E
g:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto F
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aG:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	A = m.Env.PyObject_VectorcallMethod(m, dq, b+60, int32(-2147483647), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if A != 0 {
		goto aH
	}
	n = g
	o = 208
	goto a
aA:
	bN = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bN != 0 {
		e = bN
		al = k
		goto aC
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto g
	}
	dm = m.G25
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = Fn2504(m, bO, dn)
	a = m.M
	if do != 0 {
		goto aI
	}
	F = g
	G = d
	H = 206
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM + 1
	aF = aE
	goto C
aB:
	if bJ <= k {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bL {
		aF = aD
		goto C
	}
	bM = bL
	aE = aD
	goto B
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aH:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = m.Env.PyNumber_InPlaceAdd(m, dr, A)
	a = m.M
	if bV == 0 {
		F = g
		G = A
		H = 208
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto I
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bZ
	if bZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
aJ:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	b2 = m.Env.PyObject_VectorcallMethod(m, dt, b+60, int32(-2147483647), b1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if b2 != 0 {
		z = b
		P = g
		Q = b2
		goto Q
	}
	n = g
	o = 209
	goto a
aD:
	dv = m.G34
	if aH != dv {
		goto aK
	}
	dw = m.G34
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
	dy = m.T0[dx].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	am = dy
K:
	if am != 0 {
		l = am
		goto D
	}
	F = e
	G = d
	H = 207
	goto h
aK:
	dz = m.G33
	if aH == dz {
		dA = m.G33
		dB = *(*int32)(unsafe.Add(a, uint32(dA)+44))
		dC = m.T0[dB].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		am = dC
		goto K
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[33])))
	dF = m.Env.PyObject_Format(m, e, dE)
	a = m.M
	am = dF
	goto K
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dJ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == dJ {
		goto aL
	}
	dK = m.G5
	if cd != dK {
		goto aM
	}
aL:
	dL = m.Env.PyNumber_InPlaceAdd(m, cd, p)
	a = m.M
	aI = dL
aN:
	if aI != 0 {
		goto aO
	}
	v = p
	w = e
	x = d
	y = 207
	goto d
aM:
	dM = Fn2502(m, b+108, p)
	a = m.M
	aI = dM
	goto aN
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cg {
		k = al
		g = e
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ch
	if ch != 0 {
		k = al
		g = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	k = al
	g = e
	goto n
}
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, al, bU, H, am, U, an, V, ao, bV, bW, W, ap, X, aq int32
	var I, bX, bY, bZ, b0, b1, ar, Y, Z, as, b2, at, au, aa, u, v int32
	var b3, b4, b5, b6, av, b7, aw, b8, ax, b9, ca, w, ay, az, cb, cc int32
	var cd, ce, cf, aA, cg, ab, ch, x, aB, aC, ci, cj, ck, aD, g, cl int32
	var aE, cm, aF, cn, co, e, aG, aH, aI, cp, ac, cq, y, aJ, aK, cr int32
	var cs, ct, aL, h, cu, aM, cv, aN, cw, cx, c, aO, aP, aQ, cy, ad int32
	var cz, z, aR, aS, cA, cB, cC, aT, i, cD, aU, cE, aV, cF, cG, d int32
	var aW, aX, cH, cI, aY, cJ, aZ, cK, a0, a1, a2, cL, a3, a4, cM, cN int32
	var a5, cO, a6, a7, cP, a8, a9, cQ, ba, cR, bb, cS, bc, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, A, ae, af, c3, J, ag, bd, f, be int32
	var bf, c4, c5, K, k, bg, bh, bi, bj, c6, bk, ah, c7, bl, l, bm int32
	var B, C, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ai int32
	var aj, L, N, D, O, bA, bB, ak, bC, n, o, p, q, bD, bE, r int32
	var s, t, bF, bG, bH, bI, j, bJ, E, P, bK, bL, Q, bM, bN, F int32
	var R, c8, c9, da, S, bO, bP, T, bQ, bR, bS, G int32
	var db int64
	_, _, _ = bZ, c1, da
	bT = m.G0
	b = bT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	al = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	db = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	if l3 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 38015
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 24961
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, I+94797, b+16)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	bS = m.G1
	Fn3246(m, bS+37982, 94, bS+2279)
	a = m.M
	G = 0
e:
	m.G0 = b + 96
	return G
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 38015
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 24961
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, R+94797, b+48)
	a = m.M
	goto c
T:
	F = u + 2
	goto b
U:
	F = u + 3
	goto b
f:
	b7 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[36])))
	if b8 == 0 {
		goto s
	}
	ax = 95
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37])))
	w = Fn3237(m, ca)
	a = m.M
	if w == 0 {
		j = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	cb = m.G5
	if w != cb {
		goto s
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[38])))
	ce = m.G51
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	Fn3298(m, cf, cd)
	a = m.M
	j = ax
a:
	bJ = m.G1
	Fn3246(m, bJ+37982, j, bJ+2279)
	a = m.M
	E = 0
V:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		G = E
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		G = E
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		G = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = E
	goto e
u:
	ar = (2 - l2) & 3
	if ar == 0 {
		aa = l2
		goto W
	}
	Y = l2
	Z = b + 72 + l2<<2
	as = ar
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b2 == 0 {
		F = Y
		goto b
	}
	at = Y + 1
	au = as + -1
	if au != 0 {
		Y = at
		Z = Z + 4
		as = au
		goto X
	}
	aa = at
W:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aa
	v = b + 72 + aa<<2
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b3 == 0 {
		F = u
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b4 != 0 {
		goto Z
	}
	F = u + 1
	goto b
Q:
	b0 = m.G1
	b1 = Fn3290(m, l3, am, b+80, b+72, l2, H, b0+38015)
	a = m.M
	if b1 < 0 {
		goto c
	}
	goto u
q:
	if l2 != 2 {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto f
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bV = m.G1
	bW = Fn3290(m, l3, am, b+80, b+72, l2, H, bV+38015)
	a = m.M
	if bW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
R:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b5 == 0 {
		goto T
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b6 == 0 {
		goto U
	}
	av = u + 4
	if av != 2 {
		u = av
		v = v + 16
		goto Y
	}
	goto f
s:
	aA = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[39])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[37])))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ab, ch)
	a = m.M
	if x == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		g = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
	g = x
v:
	cl = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[40])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aF == 0 {
		goto af
	}
	cn = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, g, aE)
	a = m.M
	e = cn
ag:
	if e != 0 {
		goto ah
	}
	ai = 0
	aj = g
w:
	L = 0
	N = ai
	D = aj
	O = 96
x:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	ak = 0
	if N == ak {
		r = L
		s = ak
		t = O
		goto m
	}
	n = L
	o = N
	p = ak
	q = O
g:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = n
		s = p
		t = q
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = n
		s = p
		t = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = n
	s = p
	t = q
m:
	if r == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		j = t
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		j = t
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		j = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
	goto a
ae:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aC, cj)
	a = m.M
	if ck != 0 {
		goto ai
	}
	j = 96
	goto a
z:
	aD = Fn3250(m, ab)
	a = m.M
	if aD != 0 {
		g = aD
		goto v
	}
	j = 96
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
af:
	co = m.Env.PyObject_GetAttr(m, g, aE)
	a = m.M
	e = co
	goto ag
A:
	bC = 0
	n = bC
	o = e
	p = bC
	q = 97
	goto g
B:
	n = c
	o = e
	p = 0
	q = 97
	goto g
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aI = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[39])))
	ac = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[37])))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ac, cq)
	a = m.M
	if y == 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		h = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	h = y
D:
	cu = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[41])))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aN == 0 {
		goto ak
	}
	cw = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, h, aM)
	a = m.M
	c = cw
al:
	if c != 0 {
		goto am
	}
	L = 0
	N = e
	D = h
	O = 97
	goto x
aj:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto an
	}
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aK, cs)
	a = m.M
	if ct == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aL = Fn3250(m, ac)
	a = m.M
	if aL == 0 {
		goto A
	}
	h = aL
	goto D
ak:
	cx = m.Env.PyObject_GetAttr(m, h, aM)
	a = m.M
	c = cx
	goto al
am:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	aQ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	ad = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[37])))
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ad, cz)
	a = m.M
	if z == 0 {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		i = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aR + 1
	i = z
F:
	cD = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[42])))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aV == 0 {
		goto ap
	}
	cF = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, i, aU)
	a = m.M
	d = cF
aq:
	if d != 0 {
		goto ar
	}
	L = c
	N = e
	D = i
	O = 97
	goto x
ao:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aS, cB)
	a = m.M
	if cC == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn3250(m, ad)
	a = m.M
	if aT == 0 {
		goto B
	}
	i = aT
	goto F
ap:
	cG = m.Env.PyObject_GetAttr(m, i, aU)
	a = m.M
	d = cG
	goto aq
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G34
	if cH != cI {
		goto at
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G34
	if aY != cJ {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aZ) {
		goto au
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = cK * (1 - aZ&3)
	if a0 != 0 {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		af = d
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
	af = d
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	J = af
	ag = c3
aw:
	if 1073741823 < ag {
		f = J
		goto h
	}
	bd = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		f = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = J
h:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G21
	if c4 != c5 {
		goto ax
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
az:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	c6 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[43])))
	if bk == 0 {
		goto aA
	}
	l = bk
	bm = b + 80
	B = K
	C = k
	bn = 2
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aC:
	bp = m.Env.PyObject_Vectorcall(m, B, bm, bn, l)
	a = m.M
	if C == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if bp != 0 {
		E = bp
		goto V
	}
	j = 96
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	J = c
	ag = ae
	goto aw
i:
	if A != 0 {
		af = A
		goto H
	}
	n = c
	o = e
	p = d
	q = 97
	goto g
at:
	c2 = m.Env.PyNumber_Or(m, c, d)
	a = m.M
	A = c2
	goto i
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if a8 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+60))
	if a9 == 0 {
		goto j
	}
	cQ = m.G38
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cQ != ba {
		A = ba
		goto i
	}
	cR = m.G38
	bb = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < bb {
		goto j
	}
	cS = m.G38
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = bc
	if bc != 0 {
		goto j
	}
	cT = m.G38
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 124
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	cZ = m.G10
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, cY+95158, b)
	a = m.M
	n = c
	o = e
	p = d
	q = 97
	goto g
O:
	cO = m.G34
	a6 = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	if a6 == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	if a7 == 0 {
		goto o
	}
	cP = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	A = cP
	goto i
au:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cN&1 == 0 {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= 1073741823 {
		goto aD
	}
	f = c
	goto h
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a2) {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = cL * (1 - a2&3)
	if a3 != 0 {
		goto aE
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto aF
	}
	f = c
	goto h
aE:
	cM = m.Env.PyLong_FromSsize_t(m, a3|a0)
	a = m.M
	A = cM
	goto i
aF:
	ae = a4 + 1
	goto N
aD:
	ae = a5 + 1
	goto N
aA:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	ai = K
	aj = f
	goto w
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	c7 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[43])))
	if bl == ah {
		ai = e
		aj = f
		goto w
	}
	l = bl
	bm = b + 84
	B = e
	C = ah
	bn = -2147483647
	goto aB
}
func Fn4114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, am, bY, T, an, bZ, b0, d, u, ao, ap, b1, b2, b3, b4 int32
	var b5, aq, ar, U, b6, b7, b8, b9, V, as, ca, W, cb, v, at, au int32
	var cc, cd, ce, X, g, cf, cg, C, D, av, aw, ax, ay, w, r, az int32
	var aA, aB, ch, h, aC, aD, aE, aF, aG, aH, aI, aJ, aK, ci, i, aL int32
	var aM, j, cj, aN, aO, aP, c, ck, aQ, aR, k, aS, aT, aU, E, cl int32
	var aV, l, cm, F, Y, aW, aX, aY, aZ, s, x, a0, a1, Z, y, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, z, cn, aa, n, co, bb, ab, bc int32
	var ac, bd, cp, G, o, p, cq, cr, cs, ct, cu, cv, ad, H, cw, ae int32
	var q, cx, be, cy, bf, cz, cA, bg, cB, cC, cD, cE, af, I, bh, bi int32
	var bj, J, ag, bk, bl, bm, bn, bo, bp, cF, bq, cG, br, cH, cI, cJ int32
	var bs, cK, cL, cM, cN, t, bt, bu, bv, bw, cO, cP, bx, by, cQ, cR int32
	var K, cS, cT, cU, L, cV, bz, ah, ai, aj, A, e, bA, bB, bC, bD int32
	var cW, cX, cY, cZ, c0, ak, bE, bF, c1, al, bG, bH, bI, N, bJ, bK int32
	var O, bL, bM, P, bN, bO, bP, f, Q, bQ, bR, R, bS, bT, S, bU int32
	var bV, bW, B int32
	var c2 int64
	_, _, _ = b5, b9, cU
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	c2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	if l3 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	an = 0
	bZ = m.G1
	b0 = Fn4094(m, l3, l1+l2<<2, b+72, b+64, an, T, bZ+7927)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b0 < an {
		goto O
	}
	if d != 0 {
		goto P
	}
	ao = b + 72
Q:
	ap = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 7927
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, ap+84514, b+48)
	a = m.M
O:
	if d == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	bW = m.G1
	Fn4018(m, bW+7904, 247, bW+2956)
	a = m.M
	B = 0
d:
	m.G0 = b + 96
	return B
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		B = f
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		B = f
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		B = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = f
	goto d
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bP = m.G1
	Fn4018(m, bP+7904, 250, bP+2956)
	a = m.M
	f = 0
	goto c
e:
	Fn4002(m, L)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn4002(m, cV)
	a = m.M
	bz = m.G1
	Fn4018(m, bz+7904, 251, bz+2956)
	a = m.M
	Fn4109(m, z, b+84, b+92, b+88)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	A = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if A == 0 {
		goto k
	}
	e = Fn4051(m, c, A, 0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if e == 0 {
		goto k
	}
	cW = m.G12
	if e == cW {
		goto v
	}
	cX = m.G11
	if e == cX {
		goto v
	}
	cY = m.G5
	if e != cY {
		goto R
	}
v:
	cZ = m.G12
	ak = base.B2i32(e == cZ)
S:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if ak < 0 {
		goto k
	}
	if ak != 0 {
		goto T
	}
	c1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4040(m, c1, ah, ai, aj)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
k:
	Fn4112(m, z, o, G, p)
	a = m.M
	goto a
x:
	L = q
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 7927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 24961
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, K+94797, b+16)
	a = m.M
	goto b
U:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	as = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[46])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[47])))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ca, W, cb)
	a = m.M
	if v == V {
		goto V
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	g = v
X:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G21
	if cf == cg {
		goto Y
	}
	w = g
	r = 0
	az = b + 76
	aA = -2147483648
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aB = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	h = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[49])))
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
aa:
	aD = m.Env.PyObject_Vectorcall(m, w, az, aA, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	if aD == aK {
		goto a
	}
	ci = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[50])))
	j = m.Env.X_PyType_Lookup(m, aL, aM)
	a = m.M
	if j == 0 {
		goto ab
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cj)+136))
	if aN != 0 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		c = j
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
	c = j
A:
	ck = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[51])))
	k = m.Env.X_PyType_Lookup(m, aQ, aR)
	a = m.M
	if k == 0 {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+136))
	if aT != 0 {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aV = aS
	l = k
ag:
	cm = m.G21
	if aV == cm {
		goto ah
	}
	s = 0
	x = l
	a0 = b + 76
	a1 = -2147483648
ai:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	y = Fn4012(m, x, a0, a1, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	if s == Z {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if y == a6 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aa = cn
aj:
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n == 0 {
		goto ak
	}
	co = m.G5
	if n != co {
		goto al
	}
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bb != 0 {
		aa = bb
		goto aj
	}
	ab = 0
	G = ab
	o = ab
	p = ab
am:
	cq = m.G5
	if u != cq {
		goto an
	}
	cr = m.G1
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+55662)
	a = m.M
	L = 0
	goto e
r:
	if l2 != 0 {
		goto s
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 7927
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, U+84514, b)
	a = m.M
	goto b
P:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u != 0 {
		goto U
	}
	ao = b + 72 | 4
	goto Q
V:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto E
	}
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, au, cd)
	a = m.M
	if ce != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto a
E:
	X = Fn4020(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if X == 0 {
		goto a
	}
	g = X
	goto X
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
Y:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
ap:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	w = D
	r = C
	az = b + 72
	aA = 1
	goto Z
ab:
	cQ = m.G4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetObject(m, cR, aM)
	a = m.M
	goto a
ac:
	aP = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, j, i, aL)
	a = m.M
	if aP == 0 {
		goto a
	}
	c = aP
	goto A
n:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ad:
	cO = m.G4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetObject(m, cP, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto n
ae:
	E = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, k, i, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if E == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aV = cl
	l = E
	goto ag
ah:
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	s = Y
	x = F
	a0 = b + 72
	a1 = 1
	goto ai
al:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
at:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bd {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd + 1
au:
	cp = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	G = n
	o = ac
	p = cp
	goto am
an:
	cu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cv = m.G9
	if cu != cv {
		goto av
	}
	ad = m.Env.PyDict_Copy(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if ad != 0 {
		q = ad
		goto H
	}
	L = 0
	goto e
H:
	cx = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[53])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if bf == 0 {
		goto aw
	}
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+12646)
	a = m.M
	if cA != 0 {
		goto I
	}
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg != 0 {
		I = bg
		goto J
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto I
	}
	cC = m.G1
	cD = m.G14
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+45831)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	cw = m.G9
	ae = Fn4012(m, cw, b+76, -2147483647, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if ae == H {
		L = H
		goto e
	}
	q = ae
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(z)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = G
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	if J == ag {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	cF = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[54])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if br != 0 {
		goto ax
	}
	cH = m.Env.PyObject_Call(m, c, bq, int32(0))
	a = m.M
	t = cH
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if t == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		f = I
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		f = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = I
	goto c
aw:
	af = m.Env.PyObject_Call(m, d, be, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	if af == 0 {
		goto x
	}
	I = af
	goto J
ax:
	cI = m.G1
	cJ = m.Env.Py_EnterRecursiveCall(m, cI+12646)
	a = m.M
	if cJ != 0 {
		goto N
	}
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bs != 0 {
		t = bs
		goto L
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK != 0 {
		goto N
	}
	cL = m.G1
	cM = m.G14
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.Env.PyErr_SetString(m, cN, cL+45831)
	a = m.M
N:
	t = 0
	goto L
T:
	Fn4002(m, ah)
	a = m.M
	Fn4002(m, ai)
	a = m.M
	Fn4002(m, aj)
	a = m.M
	Fn4112(m, z, o, G, p)
	a = m.M
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		f = bG
		goto c
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	f = bI
	goto c
R:
	c0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ak = c0
	goto S
}
func Fn5052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, b, a0, cQ, U, a1, aC, a2, aD, a3, cR, cS, aE, a4, aF, a5 int32
	var V, cT, cU, cV, cW, cX, a6, aG, aH, a7, cY, a8, a9, aI, t, u int32
	var cZ, c0, c1, c2, ba, c3, bb, v, w, c4, bc, c5, c6, d, bd, c7 int32
	var be, c8, bf, c9, da, i, W, db, bg, dc, bh, dd, de, k, bi, bj int32
	var l, bk, bl, df, bm, dg, bn, dh, di, n, bo, bp, x, bq, br, c int32
	var bs, bt, bu, bv, bw, bx, by, dj, dk, bz, bA, X, bB, dl, bC, aJ int32
	var bD, bE, A, dm, dn, do, dp, aK, bF, bG, bH, dq, dr, ds, Y, bI int32
	var aL, bJ, bK, bL, aM, B, C, bM, bN, f, bO, bP, dt, aN, o, D int32
	var bQ, du, dv, bR, bS, bT, bU, bV, e, g, bW, dw, aO, dx, E, bX int32
	var bY, dy, dz, dA, bZ, h, b0, F, dB, dC, aP, aQ, b1, b2, b3, b4 int32
	var G, b5, y, b6, aR, b7, b8, b9, ca, cb, cc, Z, cd, ce, cf, cg int32
	var ch, dD, ci, cj, dE, dF, dG, ck, aa, ab, ac, aS, ad, ae, af, cl int32
	var cm, cn, co, H, I, z, J, K, L, cp, cq, N, aT, O, aU, aV int32
	var aW, aX, aY, cr, cs, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, ct, cu, P, Q, as, R, p, cv, cw, cx, aZ, at, au, av, aw int32
	var cy, cz, q, r, s, cA, cB, cC, cD, cE, cF, j, ax, cG, cH, ay int32
	var cI, cJ, S, az, dH, dI, dJ, aA, cK, cL, aB, cM, cN, cO, T int32
	var dK int64
	_, _, _, _, _ = cV, dp, ds, dG, dJ
	cP = m.G0
	b = cP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dK = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto b
	}
	if U == 0 {
		goto s
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 61577
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 24961
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, V+94797, b+48)
	a = m.M
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB == 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cM {
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	if cN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
h:
	cO = m.G1
	Fn4859(m, cO+61558, 870, cO+1878)
	a = m.M
	T = 0
d:
	m.G0 = b + 128
	return T
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cK {
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL
	if cL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 61577
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 24961
	dH = m.G10
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, az+94797, b+80)
	a = m.M
	goto b
T:
	S = t + 2
	goto a
U:
	S = t + 3
	goto a
e:
	c3 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[57])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bc == 0 {
		goto V
	}
	c5 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, w, bb)
	a = m.M
	d = c5
W:
	if d != 0 {
		goto X
	}
	bd = m.G1
	Fn4859(m, bd+61558, 872, bd+1878)
	a = m.M
	j = 0
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cH
	if cH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		T = j
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cI {
		T = j
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ
	if cJ != 0 {
		T = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	T = j
	goto d
u:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aI = l2
		goto Y
	}
	aG = l2
	aH = b + 104 + l2<<2
	a7 = a6
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cY == 0 {
		S = aG
		goto a
	}
	a8 = aG + 1
	a9 = a7 + -1
	if a9 != 0 {
		aG = a8
		aH = aH + 4
		a7 = a9
		goto Z
	}
	aI = a8
Y:
	if uint32(l2+1) < 3 {
		goto e
	}
	t = aI
	u = b + 104 + aI<<2
aa:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cZ == 0 {
		S = t
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if c0 != 0 {
		goto ab
	}
	S = t + 1
	goto a
Q:
	cW = m.G1
	cX = Fn4959(m, l3, a1, b+112, b+104, l2, U, cW+61577)
	a = m.M
	if cX < 0 {
		goto b
	}
	goto u
s:
	if l2 != 2 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	goto e
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	cR = m.G1
	cS = Fn4959(m, l3, a1, b+112, b+104, l2, U, cR+61577)
	a = m.M
	if cS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
R:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	goto t
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if c1 == 0 {
		goto T
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if c2 == 0 {
		goto U
	}
	ba = t + 4
	if ba != 2 {
		t = ba
		u = u + 16
		goto aa
	}
	goto e
V:
	c6 = m.Env.PyObject_GetAttr(m, w, bb)
	a = m.M
	d = c6
	goto W
X:
	c7 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[57])))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bf == 0 {
		goto ag
	}
	c9 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, v, be)
	a = m.M
	i = c9
ah:
	if i != 0 {
		goto ai
	}
	W = 0
	H = W
	I = W
	z = d
	J = 872
	K = W
	L = W
j:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	N = 0
	if I == N {
		ag = H
		ah = N
		ai = N
		aj = J
		ak = K
		al = L
		goto w
	}
	aT = H
	O = I
	aU = N
	aV = N
	aW = J
	aX = K
	aY = L
x:
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	ag = aT
	ah = aV
	ai = aU
	aj = aW
	ak = aX
	al = aY
w:
	if ag == 0 {
		P = ah
		Q = ai
		as = aj
		R = ak
		p = al
		goto k
	}
	am = ag
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		P = an
		Q = ao
		as = ap
		R = aq
		p = ar
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cu
	if cu != 0 {
		P = an
		Q = ao
		as = ap
		R = aq
		p = ar
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = an
	Q = ao
	as = ap
	R = aq
	p = ar
k:
	if p == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	cx = m.G1
	Fn4859(m, cx+61558, as, cx+1878)
	a = m.M
	aZ = 0
	if R == aZ {
		q = P
		r = Q
		s = aZ
		goto m
	}
	at = P
	au = Q
	av = aZ
	aw = R
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cy {
		q = at
		r = au
		s = av
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz
	if cz != 0 {
		q = at
		r = au
		s = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	q = at
	r = au
	s = av
m:
	if i == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		j = s
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		j = s
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		j = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto f
ag:
	da = m.Env.PyObject_GetAttr(m, v, be)
	a = m.M
	i = da
	goto ah
ai:
	db = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[58])))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bh == 0 {
		goto al
	}
	dd = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, w, bg)
	a = m.M
	k = dd
am:
	if k != 0 {
		goto an
	}
	bi = 0
	ad = bi
	ae = 873
	af = bi
p:
	cl = m.G1
	Fn4859(m, cl+61558, ae, cl+1878)
	a = m.M
	cm = ad
	cn = af
	co = 0
ao:
	at = cm
	au = cn
	av = co
	aw = d
	goto ak
al:
	de = m.Env.PyObject_GetAttr(m, w, bg)
	a = m.M
	k = de
	goto am
an:
	bj = 0
	l = Fn4975(m, k, i, bj)
	a = m.M
	if l != 0 {
		goto ap
	}
	aa = bj
	ab = k
	ac = 873
q:
	aS = 0
	aT = aa
	O = ab
	aU = aS
	aV = aS
	aW = ac
	aX = d
	aY = aS
	goto x
ap:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	df = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[58])))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bn == 0 {
		goto aq
	}
	dh = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, v, bm)
	a = m.M
	n = dh
ar:
	bo = 873
	bp = 0
	if n != 0 {
		goto as
	}
	bs = 0
	bt = bp
at:
	H = bs
	I = 0
	z = l
	J = bo
	K = d
	L = bt
	goto j
aq:
	di = m.Env.PyObject_GetAttr(m, v, bm)
	a = m.M
	n = di
	goto ar
au:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G31
	if by == dj {
		goto av
	}
	dk = m.G30
	if by != dk {
		goto aw
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != 2 {
		A = bz
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		bC = bA
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = dl
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bD <= 1073741823 {
		bK = bD
		bL = X
		aM = aJ
		goto D
	}
	B = X
	C = aJ
E:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		e = B
		g = C
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = B
		bU = c
		bV = C
		goto F
	}
	e = B
	g = C
g:
	bW = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[60])))
	dx = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aO, dx)
	a = m.M
	if E == 0 {
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		h = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bX + 1
	h = E
G:
	b0 = 0
	F = Fn4975(m, d, i, b0)
	a = m.M
	if F != 0 {
		goto az
	}
	am = h
	an = e
	ao = g
	ap = 874
	aq = d
	ar = b0
	goto aj
as:
	x = Fn4975(m, d, n, 0)
	a = m.M
	if x == 0 {
		H = 0
		I = n
		z = l
		J = bo
		K = d
		L = bp
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	c = m.Env.PyNumber_Divmod(m, l, x)
	a = m.M
	if c != 0 {
		goto au
	}
	bs = x
	bt = 0
	goto at
I:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dD = Fn4858(m)
	a = m.M
	if dD != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	ci = m.G1
	if o != 0 {
		goto aB
	}
	cj = 24961
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	dE = m.G24
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ci+48057, b+32)
	a = m.M
aA:
	ck = 0
	ag = o
	ah = ck
	ai = ck
	aj = 873
	ak = d
	al = 0
	goto w
F:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	e = bT
	g = bV
	goto g
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dt)+112))
	o = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aE
	}
	cf = 0
	goto I
L:
	aa = 0
	ab = c
	ac = 873
	goto q
aw:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aD
	}
	goto L
D:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
	B = bL
	C = aM
	goto E
aF:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI + 1
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bJ {
		B = Y
		C = aL
		goto E
	}
	bK = bJ
	bL = Y
	aM = aL
	goto D
C:
	if A < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dm = m.G1
	dn = m.G24
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, dm+94881, b)
	a = m.M
	goto L
av:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE == 2 {
		goto aF
	}
	A = bE
	goto C
aH:
	aK = 0
	bF = 873
	if A < aK {
		aa = aK
		ab = c
		ac = bF
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bG = m.G1
	if A == 1 {
		goto aI
	}
	bH = 24961
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG + bH
	dq = m.G24
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bG+48057, b+16)
	a = m.M
	aa = aK
	ab = c
	ac = bF
	goto q
aI:
	bH = 95378
	goto aJ
aE:
	D = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		cf = 1
		goto I
	}
	bQ = 0
	du = m.T0[aN].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dv = Fn4853(m, du, 2)
	a = m.M
	if !(bQ <= dv) {
		H = o
		I = bQ
		z = D
		J = 873
		K = d
		L = f
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		e = o
		g = D
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		e = o
		g = D
		goto g
	}
	bT = o
	bU = f
	bV = D
	goto F
ay:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto M
	}
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bY, dz)
	a = m.M
	if dA != 0 {
		goto aK
	}
	ad = e
	ae = 874
	af = g
	goto p
M:
	bZ = Fn4855(m, aO)
	a = m.M
	if bZ != 0 {
		h = bZ
		goto G
	}
	ad = e
	ae = 874
	af = g
	goto p
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
az:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G21
	if dB == dC {
		goto aL
	}
	G = h
	b5 = b + 116
	y = 0
	b6 = -2147483646
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aR = Fn4845(m, G, b5, b6)
	a = m.M
	if y == 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto N
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if aR != 0 {
		goto aN
	}
	ad = e
	ae = 874
	af = g
	goto p
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b1 + 1
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b2 + 1
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	G = aP
	b5 = b + 112
	y = aQ
	b6 = 3
	goto aM
aN:
	Z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Z == 0 {
		cd = 0
		aT = cd
		O = aR
		aU = g
		aV = e
		aW = 874
		aX = d
		aY = cd
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ce + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	cm = e
	cn = g
	co = Z
	goto ao
aB:
	cj = 95378
	goto aC
}
func Fn5399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b3, b, d, Q, ad, b4, b5, b6, b7, ae, af, k, b8, ag, ah int32
	var ai, c, aj, b9, ak, al, am, l, an, ao, ap, B, ca, n, aq, cb int32
	var C, D, ar, as, at, au, x, s, av, aw, ax, y, ay, az, aA, aB int32
	var aC, aD, aE, E, cc, R, o, cd, aF, S, aG, T, aH, ce, e, p int32
	var f, U, aI, cf, cg, ch, ci, aJ, cj, ck, cl, cm, aK, cn, co, cp int32
	var F, i, V, aL, cq, aM, aN, W, aO, cr, cs, z, aP, ct, G, cu int32
	var aQ, cv, cw, X, aR, cx, cy, cz, aS, aT, aU, cA, cB, cC, cD, cE int32
	var cF, cG, cH, aV, aW, cI, Y, aX, cJ, cK, aY, H, aZ, a0, cL, Z int32
	var a1, cM, cN, a2, I, a3, a4, cO, a5, cP, J, cQ, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, cR, be, cS, bf, cT, cU, cV, bg, cW, cX, cY, cZ int32
	var t, bh, bi, bj, bk, c0, c1, aa, bl, bm, c2, c3, bn, bo, q, bp int32
	var u, j, v, w, c4, bq, c5, c6, c7, br, c8, c9, da, db, h, bs int32
	var bt, bu, bv, dc, dd, de, df, dg, ab, bw, bx, dh, K, r, by, L int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, N, bM, bN int32
	var bO, bP, bQ, bR, bS, g, O, bT, bU, P, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, ac int32
	_, _, _, _, _, _ = b6, ch, cl, cp, cz, cE
	A = 0
	b3 = m.G0
	b = b3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if Q != 0 {
		goto P
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 48013
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, ad+55760, b)
	a = m.M
	g = A
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	bZ = m.G1
	Fn5134(m, bZ+39447, 727, bZ+2003)
	a = m.M
	ac = 0
y:
	m.G0 = b + 112
	return ac
b:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		ac = b0
		goto y
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	ac = b2
	goto y
P:
	b7 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[61])))
	k = m.Env.X_PyType_Lookup(m, ae, af)
	a = m.M
	if k == 0 {
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b8)+136))
	if ag != 0 {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		c = k
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	c = k
z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	b9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+48))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[62])))
	l = m.Env.X_PyType_Lookup(m, al, am)
	a = m.M
	if l == aj {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if ao != 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	n = l
	aq = an
V:
	cb = m.G21
	if aq == cb {
		goto W
	}
	x = n
	s = 0
	av = b + 92
	aw = -2147483648
X:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	y = Fn5122(m, x, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if s == ax {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	if y == aC {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(E)+92))
	R = cc
Y:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto Z
	}
	cd = m.G5
	if o != cd {
		goto aa
	}
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aF != 0 {
		R = aF
		goto Y
	}
	S = 0
	e = S
	p = S
	f = S
ab:
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if U != 0 {
		goto ac
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 58963
	cf = m.G16
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aI+55760, b+16)
	a = m.M
	q = 728
c:
	bp = m.G1
	Fn5134(m, bp+39447, q, bp+2003)
	a = m.M
	Fn5345(m, E, b+108, b+100, b+104)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	w = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if w == 0 {
		r = j
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if bq != 0 {
		goto ad
	}
	c5 = m.Env.PyObject_Call(m, c, w, int32(0))
	a = m.M
	h = c5
C:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if h == 0 {
		r = j
		goto i
	}
	dc = m.G12
	if h == dc {
		goto F
	}
	dd = m.G11
	if h == dd {
		goto F
	}
	de = m.G5
	if h != de {
		goto ae
	}
F:
	df = m.G12
	ab = base.B2i32(h == df)
af:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if ab < 0 {
		r = j
		goto i
	}
	if ab != 0 {
		goto ag
	}
	dh = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5143(m, dh, u, j, v)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	r = K
i:
	by = *(*int32)(unsafe.Add(a, uint32(E)+92))
	L = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = p
	if L == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if e == 0 {
		g = r
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		g = r
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = r
	goto a
H:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto b
l:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		q = F
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		q = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = F
	goto c
m:
	g = 0
	goto a
Q:
	c2 = m.G4
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetObject(m, c3, af)
	a = m.M
	goto m
R:
	ai = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, k, Q, ae)
	a = m.M
	if ai == 0 {
		goto m
	}
	c = ai
	goto z
h:
	aa = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		g = aa
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		g = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = aa
	goto a
S:
	c0 = m.G4
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetObject(m, c1, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto h
T:
	B = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l, ak, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	if B == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = B
	aq = ca
	goto V
W:
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
ah:
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto I
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	x = D
	s = C
	av = b + 88
	aw = 1
	goto X
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aG + 1
aj:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
ak:
	ce = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	e = ce
	p = o
	f = T
	goto ab
ac:
	ci = m.G5
	if U == ci {
		aJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 39554
		cj = m.G4
		ck = *(*int32)(unsafe.Add(a, uint32(cj)))
		cl = m.Env.PyErr_Format(m, ck, aJ+95018, b+32)
		a = m.M
		q = 728
		goto c
	}
	m.Env.PyDict_Clear(m, U)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cm == 0 {
		aK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 7841
		cn = m.G16
		co = *(*int32)(unsafe.Add(a, uint32(cn)))
		cp = m.Env.PyErr_Format(m, co, aK+55760, b+48)
		a = m.M
		q = 729
		goto c
	}
	F = 729
	i = m.Env.PyList_New(m, int32(4))
	a = m.M
	if i == 0 {
		q = F
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		aM = V
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aM = cq
al:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	W = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aO {
		z = aN
		aP = W
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	z = cr
	aP = cs
am:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aP
	ct = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(ct)))
	if G < 1073741824 {
		goto an
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cu
J:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cw
	X = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if X != 0 {
		goto ao
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR + 7841
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, aR+55760, b+64)
	a = m.M
	goto l
an:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G + 1
	if G == 1073741823 {
		goto J
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = G + 2
	goto J
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if aT == 0 {
		goto ap
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if aU != 0 {
		goto aq
	}
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = m.G1
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, cB+9506, b+80)
	a = m.M
	goto l
aq:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[63])))
	cH = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, X, cG, i)
	a = m.M
	if cH < 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto K
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cI = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[64])))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		aY = Y
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[64])))
	aY = cK
ar:
	H = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aY
	if H == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	cL = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[64])))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a1 {
		a2 = Z
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1 + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[64])))
	a2 = cN
as:
	I = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a2
	if I == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	cO = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < a5 {
		goto at
	}
	cP = m.G11
	*(*int32)(unsafe.Add(a, uint32(cP))) = a5 + 1
at:
	J = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cQ
	if J == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[65])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cS)+64))
	if bf != 0 {
		goto au
	}
	cT = m.Env.PyObject_Call(m, c, be, int32(0))
	a = m.M
	t = cT
L:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if t == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto b
	}
	bS = t
	goto H
au:
	cU = m.G1
	cV = m.Env.Py_EnterRecursiveCall(m, cU+12646)
	a = m.M
	if cV != 0 {
		goto N
	}
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg != 0 {
		t = bg
		goto L
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW != 0 {
		goto N
	}
	cX = m.G1
	cY = m.G14
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	m.Env.PyErr_SetString(m, cZ, cX+45831)
	a = m.M
N:
	t = 0
	goto L
ag:
	if u == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto t
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(E)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = p
	if N == 0 {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if e == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto b
	}
	bS = e
	goto H
ad:
	c6 = m.G1
	c7 = m.Env.Py_EnterRecursiveCall(m, c6+12646)
	a = m.M
	if c7 != 0 {
		goto O
	}
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, w, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if br != 0 {
		h = br
		goto C
	}
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 != 0 {
		goto O
	}
	c9 = m.G1
	da = m.G14
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	m.Env.PyErr_SetString(m, db, c9+45831)
	a = m.M
O:
	h = 0
	goto C
ae:
	dg = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ab = dg
	goto af
}
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, ct, b, cu, ai, aj, aF, cv, cw, q, P, cx, cy, cz, Q, aG int32
	var e, aH, aI, cA, ak, cB, z, aJ, R, cC, cD, cE, aK, aL, aM, cF int32
	var cG, cH, aN, h, cI, aO, cJ, aP, cK, cL, g, aQ, aR, aS, aT, cM int32
	var cN, c, aU, al, aV, aW, aX, aY, cO, cP, aZ, a0, S, a1, cQ, a2 int32
	var am, a3, a4, A, cR, cS, cT, cU, a5, a6, cV, cW, cX, T, a7, an int32
	var a8, a9, ao, ba, B, C, bb, bc, f, bd, be, cY, ap, o, D, bf int32
	var cZ, c0, bg, bh, bi, bj, bk, d, i, bl, bm, c1, c2, c3, bn, c4 int32
	var aq, c5, E, bo, bp, c6, c7, c8, bq, j, c9, br, da, bs, db, dc int32
	var k, bt, bu, dd, de, ar, as, bv, bw, bx, by, F, bz, x, bA, df int32
	var dg, U, bB, bC, bD, bE, bF, bG, dh, at, di, G, bH, bI, dj, dk int32
	var dl, bJ, l, dm, bK, dn, bL, do, dp, n, bM, bN, bO, dq, dr, au int32
	var av, bP, bQ, bR, bS, H, bT, y, bU, ds, dt, V, bV, bW, bX, bY int32
	var bZ, b0, b1, r, b2, b3, aw, ax, b4, ay, W, az, aA, aB, aC, b5 int32
	var b6, X, Y, Z, aa, ab, b7, b8, b9, ca, cb, cc, cd, du, ce, cf int32
	var dv, dw, dx, s, t, u, v, ac, ad, ae, af, cg, ch, I, J, ag int32
	var ci, aD, K, L, N, cj, ck, cl, cm, cn, p, w, co, cp, ah, cq int32
	var cr, cs, O int32
	var dy int64
	_, _, _, _, _ = cz, cE, cU, cX, dx
	aE = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	cu = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	if l3 == aE {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 55858
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 95378
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, R+94797, b+48)
	a = m.M
a:
	cs = m.G1
	Fn5477(m, cs+55853, 261, cs+3391)
	a = m.M
	O = 0
e:
	m.G0 = b + 128
	return O
c:
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		O = p
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		O = p
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		O = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = p
	goto e
v:
	p = 0
	w = e
	goto c
f:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cn = m.G1
	Fn5477(m, cn+55853, 266, cn+3391)
	a = m.M
	goto v
i:
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		p = K
		w = L
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		p = K
		w = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	p = K
	w = L
	goto c
g:
	ci = m.G1
	Fn5477(m, ci+55853, ag, ci+3391)
	a = m.M
	aD = 0
	if J == aD {
		p = aD
		w = I
		goto c
	}
	K = aD
	L = I
	N = J
	goto i
x:
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		I = ac
		J = ad
		ag = af
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		I = ac
		J = ad
		ag = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = ac
	J = ad
	ag = af
	goto g
b:
	if u == 0 {
		I = s
		J = t
		ag = v
		goto g
	}
	ac = s
	ad = t
	ae = u
	af = v
	goto x
y:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cc = 266
	cd = 0
	du = Fn5643(m)
	a = m.M
	if du != 0 {
		s = e
		t = cd
		u = o
		v = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	ce = m.G1
	if o != 0 {
		goto V
	}
	cf = 24961
W:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + cf
	dv = m.G24
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ce+48057, b+32)
	a = m.M
	s = e
	t = cd
	u = o
	v = cc
	goto b
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		s = Y
		t = Z
		u = aa
		v = ab
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		s = Y
		t = Z
		u = aa
		v = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	s = Y
	t = Z
	u = aa
	v = ab
	goto b
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto C
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	if ay == 0 {
		s = az
		t = aA
		u = aB
		v = aC
		goto b
	}
	X = ay
	Y = az
	Z = aA
	aa = aB
	ab = aC
	goto A
j:
	b4 = m.G1
	Fn5477(m, b4+55853, aw, b4+3391)
	a = m.M
	K = 0
	L = ax
	N = i
	goto i
k:
	aw = 268
	ax = d
	goto j
l:
	aw = 270
	ax = d
	goto j
m:
	b3 = m.G1
	Fn5477(m, b3+55853, 266, b3+3391)
	a = m.M
	goto v
n:
	cI = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[69])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aP == 0 {
		goto X
	}
	cK = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, h, aO)
	a = m.M
	g = cK
Y:
	if g != 0 {
		goto Z
	}
	aQ = 0
	X = h
	Y = e
	Z = aQ
	aa = aQ
	ab = 266
	goto A
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ab
	}
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aM, cG)
	a = m.M
	if cH == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aN = Fn5484(m, ak)
	a = m.M
	if aN == 0 {
		goto m
	}
	h = aN
	goto n
ac:
	if q == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
o:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ad:
	aI = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[67])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[68])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if z == 0 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		h = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	h = z
	goto n
s:
	if l2 != 1 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e = Q
	goto o
t:
	cv = m.G1
	cw = Fn5627(m, l3, l1+l2<<2, b+112, b+108, l2, ai, cv+55858)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cw < 0 {
		goto ac
	}
	if l2 != 0 {
		e = q
		goto o
	}
	if q != 0 {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 55858
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 95378
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, P+94797, b+80)
	a = m.M
	goto a
T:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto t
X:
	cL = m.Env.PyObject_GetAttr(m, h, aO)
	a = m.M
	g = cL
	goto Y
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aT + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cN, b+112, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto p
	}
	al = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		aW = al
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV
ah:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if c == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G31
	if aY == cO {
		goto ai
	}
	cP = m.G30
	if aY != cP {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 2 {
		A = aZ
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a1 {
		a2 = a0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a1 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cQ
ak:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		a9 = a3
		ao = am
		ba = S
		goto F
	}
	B = am
	C = S
G:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		d = B
		i = C
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc == 0 {
		bi = B
		bj = c
		bk = C
		goto H
	}
	d = B
	i = C
h:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+87)))
	c3 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[67])))
	if c2&8 == 0 {
		goto al
	}
	c4 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[71])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bn, aq, c5)
	a = m.M
	if E == 0 {
		goto am
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		j = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bo + 1
	j = E
J:
	c9 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[72])))
	da = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bs == 0 {
		goto an
	}
	db = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	k = db
ao:
	if k != 0 {
		goto ap
	}
	ac = d
	ad = i
	ae = j
	af = 268
	goto x
H:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	d = bi
	i = bk
	goto h
aj:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	o = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o != 0 {
		goto aq
	}
	b9 = 0
	goto y
F:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
	B = ao
	C = ba
	goto G
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
as:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= a8 {
		B = an
		C = T
		goto G
	}
	a9 = a8
	ao = an
	ba = T
	goto F
E:
	if A < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cR = m.G1
	cS = m.G24
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+94881, b)
	a = m.M
	goto f
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 2 {
		goto ar
	}
	A = a4
	goto E
at:
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a5 = m.G1
	if A == 1 {
		goto au
	}
	a6 = 24961
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	cV = m.G24
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, a5+48057, b+16)
	a = m.M
	goto f
au:
	a6 = 95378
	goto av
aq:
	D = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		b9 = 1
		goto y
	}
	bf = 0
	cZ = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c0 = Fn5640(m, cZ, 2)
	a = m.M
	if !(bf <= c0) {
		ay = f
		W = D
		az = e
		aA = bf
		aB = o
		aC = 266
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(bg <= 1073741823) {
		d = D
		i = o
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		d = D
		i = o
		goto h
	}
	bi = D
	bj = f
	bk = o
	goto H
d:
	b2 = Fn5673(m, i, r, 0)
	a = m.M
	if b2 != 0 {
		K = b2
		L = r
		N = i
		goto i
	}
	aw = 271
	ax = r
	goto j
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = b1
	goto d
al:
	dh = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[73])))
	di = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, bn, at, di)
	a = m.M
	if G == 0 {
		goto aw
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		l = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bH + 1
	l = G
M:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[72])))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto ax
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l, bK)
	a = m.M
	n = do
ay:
	if n != 0 {
		goto az
	}
	bM = 0
	ay = bM
	W = l
	az = d
	aA = i
	aB = bM
	aC = 270
	goto B
am:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bp, c7)
	a = m.M
	if c8 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn5484(m, aq)
	a = m.M
	if bq == 0 {
		goto k
	}
	j = bq
	goto J
an:
	dc = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	k = dc
	goto ao
ap:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	de = m.G21
	if dd == de {
		goto aB
	}
	F = k
	bz = b + 116
	x = 0
	bA = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg
	U = Fn5470(m, F, bz, bA)
	a = m.M
	if x == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if U == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		r = U
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		b1 = U
		goto L
	}
	r = U
	goto d
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw + 1
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	F = ar
	bz = b + 112
	x = as
	bA = 3
	goto aC
aw:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aF
	}
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bI, dk)
	a = m.M
	if dl == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bJ = Fn5484(m, at)
	a = m.M
	if bJ == 0 {
		goto l
	}
	l = bJ
	goto M
ax:
	dp = m.Env.PyObject_GetAttr(m, l, bK)
	a = m.M
	n = dp
	goto ay
az:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dr = m.G21
	if dq == dr {
		goto aG
	}
	H = n
	bT = b + 116
	y = 0
	bU = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	V = Fn5470(m, H, bT, bU)
	a = m.M
	if y == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if V == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		r = V
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		r = V
		goto d
	}
	b1 = V
	goto L
aG:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bQ + 1
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	H = au
	bT = b + 112
	y = av
	bU = 3
	goto aH
V:
	cf = 95378
	goto W
}
func Fn7262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, aF, ci, O, aG, af, aH, ag, aI, ah, cj, ck, ai, aJ, aj int32
	var aK, P, cl, cm, cn, ak, co, cp, aL, al, am, aM, cq, aN, aO, an int32
	var y, z, cr, cs, ct, cu, aP, c, j, ao, cv, cw, cx, cy, aQ, aR int32
	var ap, cz, cA, cB, cC, B, aq, aS, aT, aU, C, cD, ar, p, cE, aV int32
	var as, aW, at, aX, cF, au, f, g, D, aY, av, cG, aZ, aw, cH, a0 int32
	var q, a1, cI, cJ, A, a2, a3, a4, a5, cK, cL, r, a6, a7, a8, a9 int32
	var e, Q, ba, bb, bc, E, bd, be, bf, R, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, cM, cN, cO, cP, cQ, bs, bt, bu, bv, bw int32
	var cR, S, s, k, cS, bx, cT, cU, cV, cW, cX, ax, by, ay, bz, cY int32
	var bA, az, bB, cZ, c0, aA, T, c1, aB, c2, F, bC, bD, c3, c4, c5 int32
	var bE, h, c6, c7, G, H, bF, bG, aC, aD, bH, bI, l, t, U, V int32
	var bJ, I, bK, bL, bM, bN, W, bO, c8, bP, bQ, d, bR, X, bS, bT int32
	var bU, bV, bW, bX, n, Y, bY, bZ, b0, b1, i, Z, b2, b3, J, aa int32
	var b4, b5, b6, aE, b7, u, v, w, b8, b9, x, o, ab, ca, cb, K int32
	var ac, c9, da, db, ad, cc, cd, ae, ce, cf, cg, L, N int32
	var dc int64
	_, _, _ = cn, cQ, db
	ch = m.G0
	b = ch - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aF = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	dc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	if l3 == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
		goto x
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto y
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 57037
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 24961
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, P+94797, b+16)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cg = m.G1
	Fn7008(m, cg+57005, 451, cg+4278)
	a = m.M
	L = 0
	N = b
h:
	m.G0 = N + 112
	return L
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 57037
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 24961
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ac+94797, b+48)
	a = m.M
	goto f
T:
	K = y + 2
	goto c
U:
	K = y + 3
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	cv = m.G12
	if j == cv {
		goto z
	}
	cw = m.G11
	if j == cw {
		goto z
	}
	cx = m.G5
	if j != cx {
		goto V
	}
z:
	cy = m.G12
	aR = base.B2i32(j == cy)
W:
	if aR != 0 {
		goto X
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	cB = m.G24
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	B = Fn7000(m, cC, b+76, -2147483647, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if B != 0 {
		goto Y
	}
	J = 463
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	b6 = m.G1
	Fn7008(m, b6+57005, J, b6+4278)
	a = m.M
	aE = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == aE {
		x = aE
		o = b
		goto p
	}
	u = aE
	v = b
	w = b7
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		x = u
		o = v
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		x = u
		o = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = u
	o = v
p:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+92))
	if ab == 0 {
		L = x
		N = o
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		L = x
		N = o
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		L = x
		N = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	L = x
	N = o
	goto h
A:
	aL = (2 - l2) & 3
	if aL == 0 {
		an = l2
		goto Z
	}
	al = l2
	am = b + 88 + l2<<2
	aM = aL
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(am)))
	if cq == 0 {
		K = al
		goto c
	}
	aN = al + 1
	aO = aM + -1
	if aO != 0 {
		al = aN
		am = am + 4
		aM = aO
		goto aa
	}
	an = aN
Z:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = an
	z = b + 88 + an<<2
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if cr == 0 {
		K = y
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cs != 0 {
		goto ac
	}
	K = y + 1
	goto c
Q:
	ak = 0
	co = m.G1
	cp = Fn7196(m, l3, aG, b+72, ak, b+88, l2, O, co+57037, ak)
	a = m.M
	if cp < ak {
		goto f
	}
	goto A
x:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	goto i
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = 0
	cj = m.G1
	ck = Fn7196(m, l3, aG, b+72, ah, b+88, l2, O, cj+57037, ah)
	a = m.M
	if ck < ah {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto A
R:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	goto y
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ct == 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cu == 0 {
		goto U
	}
	aP = y + 4
	if aP != 2 {
		y = aP
		z = z + 16
		goto ab
	}
	goto i
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		J = i
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		J = i
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		J = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = i
	goto j
B:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	i = b1
	goto b
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		i = n
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		i = n
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		i = n
		goto b
	}
	b0 = Y
	b1 = n
	goto B
V:
	aQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto W
	}
	n = 462
	goto d
X:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ar = cD
ah:
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	if p == 0 {
		goto ai
	}
	cE = m.G5
	if p != cE {
		goto aj
	}
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aV != 0 {
		ar = aV
		goto ah
	}
	as = 0
	au = as
	f = as
	g = as
ak:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		av = D
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	if D == 1073741823 {
		goto am
	}
	aY = D + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	av = aY
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cG = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[79])))
	if aZ != 0 {
		q = aZ
		goto C
	}
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bq = aw
ao:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
e:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(C)+88))
	cR = m.G25
	S = 465
	if bw == bv {
		d = S
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cR)))
	if s == k {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cS)+84))
	if bx&67108864 == 0 {
		goto ap
	}
	cT = Fn7244(m, s, k)
	a = m.M
	aA = cT
E:
	if aA == 0 {
		d = S
		goto a
	}
q:
	T = m.G1
	Fn7008(m, T+57005, 465, T+4278)
	a = m.M
	Fn7209(m, C, b+108, b+100, b+104)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	aB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[81])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aB, c2)
	a = m.M
	if F == 0 {
		goto aq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		h = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bC + 1
	h = F
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c7 = m.G21
	if c6 == c7 {
		goto ar
	}
	l = 0
	t = h
	U = -2147483647
	V = b + 76
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	bJ = 0
	I = Fn7000(m, t, V, U, bJ)
	a = m.M
	if l == bJ {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto G
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	W = 467
	if I == 0 {
		d = W
		goto a
	}
	bO = 0
	c8 = m.G5
	Fn7042(m, I, bO, bO, c8)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		d = W
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = W
a:
	bR = *(*int32)(unsafe.Add(a, uint32(C)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = au
	if X == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		n = d
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		n = d
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		n = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = d
	goto d
Y:
	aq = 0
	Fn7042(m, B, aq, aq, aq)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		i = 463
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	aU = 463
	if aT == 0 {
		b0 = B
		b1 = aU
		goto B
	}
	i = aU
	goto b
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aW + 1
as:
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
at:
	cF = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	au = p
	f = at
	g = cF
	goto ak
H:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
au:
	cM = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	cN = m.G1
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, cN+32630, b)
	a = m.M
	goto H
l:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp
	goto ao
an:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto l
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
av:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[82])))
	A = m.Env.PyObject_VectorcallMethod(m, cJ, b+72, int32(-2147483647), q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if A == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	r = m.Env.PyObject_VectorcallMethod(m, cL, b+72, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if r == 0 {
		goto aw
	}
	e = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
		goto ax
	}
	if 1073741823 < Q {
		goto M
	}
	ba = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+112))
	if bc == 0 {
		goto au
	}
	E = m.T0[bc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E != 0 {
		goto ay
	}
	Fn7243(m)
	a = m.M
	goto H
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[79])))
	if a0 == 0 {
		goto l
	}
	q = a0
	goto C
aw:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	goto e
ax:
	if 1073741823 < Q {
		goto N
	}
	bm = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	goto e
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bf = *(*int32)(unsafe.Add(a, uint32(C)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = au
	if R == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		u = E
		v = b
		w = c
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		u = E
		v = b
		w = c
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		u = E
		v = b
		w = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = E
	v = b
	w = c
	goto k
ap:
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto m
	}
	if -1 < bx {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if cW&1073741824 == 0 {
		goto m
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cX&64 == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if ax == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if by < 1 {
		d = S
		goto a
	}
	ay = ax + 16
	bz = by
aA:
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cY == k {
		goto q
	}
	bA = bz + -1
	if bA == 0 {
		d = S
		goto a
	}
	ay = ay + 4
	bz = bA
	goto aA
m:
	c0 = m.Env.PyErr_GivenExceptionMatches(m, s, k)
	a = m.M
	aA = c0
	goto E
az:
	az = s
aB:
	if az == 0 {
		goto aC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if bB != k {
		az = bB
		goto aB
	}
	goto q
aC:
	cZ = m.G18
	aA = base.B2i32(k == cZ)
	goto E
aq:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto P
	}
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bD, c4)
	a = m.M
	if c5 != 0 {
		goto aD
	}
	d = 467
	goto a
P:
	bE = Fn7015(m, aB)
	a = m.M
	if bE != 0 {
		h = bE
		goto F
	}
	d = 467
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
ar:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bF + 1
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bG + 1
aF:
	aC = 2
	aD = b + 72
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		l = H
		t = G
		U = aC
		V = aD
		goto r
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		l = H
		t = G
		U = aC
		V = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = H
	t = G
	U = aC
	V = aD
	goto r
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cu, b, cv, ai, aj, aB, ak, cw, cx, l, Q, cy, cz, cA, R int32
	var aC, al, aD, cB, am, cC, x, aE, S, cD, cE, cF, aF, aG, aH, cG int32
	var cH, cI, aI, c, aJ, cJ, an, cK, y, aK, aL, cL, cM, cN, aM, r int32
	var cO, cP, ao, ap, aN, aO, aP, aQ, z, aR, s, aS, aT, d, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, cQ, aq, cR, A, a2, a3, cS, cT, cU, a4 int32
	var g, cV, a5, cW, a6, cX, cY, h, a7, a8, a9, cZ, c0, ar, as, ba int32
	var bb, bc, bd, B, t, be, bf, c1, c2, bg, C, bh, bi, bj, bk, c3 int32
	var c4, n, bl, bm, bn, bo, bp, bq, br, c5, at, c6, D, bs, bt, c7 int32
	var c8, c9, bu, i, da, db, au, av, bv, bw, bx, by, u, E, bz, bA int32
	var bB, f, bC, bD, bE, bF, bG, dc, aw, dd, F, bH, bI, de, df, dg int32
	var bJ, bK, bL, bM, bN, j, dh, bO, di, bP, dj, dk, e, bQ, bR, bS int32
	var bT, v, T, G, dl, dm, ax, ay, bU, bV, bW, bX, bY, H, w, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, U, V, ca, cb, cc, cd int32
	var ce, cf, W, X, Y, Z, I, aa, cg, ch, ab, ac, ad, ae, af, ci int32
	var cj, J, o, K, ag, ck, cl, cm, az, L, N, O, cn, co, p, q int32
	var cp, cq, k, ah, cr, cs, ct, P int32
	var dn int64
	_, _ = cA, cF
	aA = 0
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	cv = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	if l3 == aA {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 63121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 95378
	cD = m.G10
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, S+94797, b)
	a = m.M
a:
	ct = m.G1
	Fn7008(m, ct+63089, 489, ct+4278)
	a = m.M
	P = 0
c:
	m.G0 = b + 80
	return P
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		P = k
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		P = k
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		P = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	P = k
	goto c
d:
	if q == 0 {
		k = p
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		k = p
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto b
h:
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		p = N
		q = O
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		p = N
		q = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = N
	q = O
	goto d
e:
	if o == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	cm = m.G1
	Fn7008(m, cm+63089, ag, cm+4278)
	a = m.M
	az = 0
	if J == az {
		p = az
		q = K
		goto d
	}
	L = J
	N = az
	O = K
	goto h
u:
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		J = ab
		o = ac
		K = ae
		ag = af
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		J = ab
		o = ac
		K = ae
		ag = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	J = ab
	o = ac
	K = ae
	ag = af
	goto e
j:
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if Y == 0 {
		J = W
		o = X
		K = Z
		ag = aa
		goto e
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
w:
	W = 0
	X = cd
	Y = d
	Z = ce
	I = d
	aa = cf
	goto j
x:
	cd = cb
	ce = 0
	cf = cc
	goto w
y:
	cb = 0
	cc = 498
	goto x
f:
	ca = m.G1
	Fn7008(m, ca+63089, U, ca+4278)
	a = m.M
	L = n
	N = 0
	O = V
	goto h
k:
	U = 501
	V = 0
	goto f
l:
	dh = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[87])))
	di = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bP == 0 {
		goto Y
	}
	dj = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, j, bO)
	a = m.M
	e = dj
Z:
	if e != 0 {
		goto aa
	}
	ab = n
	ac = 0
	ad = j
	ae = f
	af = 502
	goto u
z:
	k = 0
	goto b
g:
	bN = m.G1
	Fn7008(m, bN+63089, 497, bN+4278)
	a = m.M
	goto z
m:
	aJ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[80])))
	an = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[86])))
	cK = *(*int32)(unsafe.Add(a, uint32(an)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, an, cK)
	a = m.M
	if y == 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	r = y
A:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G21
	if cO == cP {
		goto ac
	}
	z = c
	aR = b + 68
	s = 0
	aS = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aT = 0
	d = Fn7000(m, z, aR, aS, aT)
	a = m.M
	if s == aT {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if d == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
ae:
	a1 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[80])))
	aq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[88])))
	cR = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, aq, cR)
	a = m.M
	if A == 0 {
		goto af
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		g = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
	g = A
D:
	cV = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[89])))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if a6 == 0 {
		goto ag
	}
	cX = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, g, a5)
	a = m.M
	h = cX
ah:
	a7 = 498
	if h != 0 {
		goto ai
	}
	cd = g
	ce = 0
	cf = a7
	goto w
aj:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ak
	}
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aH, cH)
	a = m.M
	if cI == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aI = Fn7015(m, am)
	a = m.M
	if aI == 0 {
		goto g
	}
	c = aI
	goto m
al:
	if l == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
o:
	aD = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[80])))
	am = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[85])))
	cC = *(*int32)(unsafe.Add(a, uint32(am)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cB, am, cC)
	a = m.M
	if x == 0 {
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		c = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
	c = x
	goto m
s:
	if l2 != 1 {
		goto X
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	al = R
	goto o
t:
	ak = 0
	cw = m.G1
	cx = Fn7196(m, l3, l1+l2<<2, b+64, ak, b+60, l2, ai, cw+63121, ak)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cx < ak {
		goto al
	}
	if l2 != 0 {
		al = l
		goto o
	}
	if l != 0 {
		al = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 63121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 95378
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+94797, b+32)
	a = m.M
	goto a
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto t
E:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bM = m.G1
	Fn7008(m, bM+63089, 497, bM+4278)
	a = m.M
	goto z
ab:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ao
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aL, cM)
	a = m.M
	if cN == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aM = Fn7015(m, an)
	a = m.M
	if aM == 0 {
		goto E
	}
	r = aM
	goto A
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO + 1
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	z = ao
	aR = b + 64
	s = ap
	aS = 2
	goto ad
af:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto ar
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, a3, cT)
	a = m.M
	if cU == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a4 = Fn7015(m, aq)
	a = m.M
	if a4 == 0 {
		goto y
	}
	g = a4
	goto D
ag:
	cY = m.Env.PyObject_GetAttr(m, g, a5)
	a = m.M
	h = cY
	goto ah
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = m.G21
	if cZ == c0 {
		goto as
	}
	B = h
	t = 0
	be = b + 68
	bf = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	bg = 0
	C = Fn7000(m, B, be, bf, bg)
	a = m.M
	if t == bg {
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
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if C != 0 {
		goto au
	}
	cb = 0
	cc = a7
	goto x
as:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ba {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ba + 1
av:
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	B = ar
	t = as
	be = b + 64
	bf = 2
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if n == 0 {
		goto g
	}
	br = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[80])))
	at = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[92])))
	c6 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c5, at, c6)
	a = m.M
	if D == 0 {
		goto ax
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		i = D
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bs + 1
	i = D
N:
	da = *(*int32)(unsafe.Add(a, uint32(i)+4))
	db = m.G21
	if da == db {
		goto ay
	}
	u = 0
	E = i
	bz = b + 68
	bA = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bB = 0
	f = Fn7000(m, E, bz, bA, bB)
	a = m.M
	if u == bB {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if f == 0 {
		goto k
	}
	bG = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[80])))
	aw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[93])))
	dd = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dc, aw, dd)
	a = m.M
	if F == 0 {
		goto aA
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		j = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bH + 1
	j = F
	goto l
ax:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aB
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bt, c8)
	a = m.M
	if c9 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bu = Fn7015(m, at)
	a = m.M
	if bu == 0 {
		goto k
	}
	i = bu
	goto N
ay:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bv {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bv + 1
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bw + 1
aD:
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	u = av
	E = au
	bz = b + 64
	bA = 3
	goto az
aA:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Q
	}
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bI, df)
	a = m.M
	if dg != 0 {
		goto aE
	}
	U = 502
	V = f
	goto f
Q:
	bJ = Fn7015(m, aw)
	a = m.M
	if bJ != 0 {
		j = bJ
		goto l
	}
	U = 502
	V = f
	goto f
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
Y:
	dk = m.Env.PyObject_GetAttr(m, j, bO)
	a = m.M
	e = dk
	goto Z
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bS = 0
	bT = 502
	v = Fn7266(m, f, 1, bS)
	a = m.M
	if v == 0 {
		W = n
		X = bS
		Y = 0
		Z = f
		I = e
		aa = bT
		goto j
	}
	T = 0
	G = Fn7266(m, f, T, T)
	a = m.M
	if G == T {
		W = n
		X = T
		Y = v
		Z = f
		I = e
		aa = bT
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G21
	if dl == dm {
		goto aF
	}
	bY = b + 68
	H = e
	w = 0
	bZ = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	b0 = 0
	b1 = Fn7000(m, H, bY, bZ, b0)
	a = m.M
	if w == b0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto S
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if b1 != 0 {
		L = n
		N = b1
		O = f
		goto h
	}
	U = 502
	V = f
	goto f
aF:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + 1
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto V
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	bY = b + 64
	H = ax
	w = ay
	bZ = 3
	goto aG
}
func Fn7337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b9, b, ca, af, ag, as, ah, cb, cc, r, N, cd, ce, cf, O int32
	var at, h, au, cg, ai, ch, B, av, P, ci, cj, ck, aw, ax, ay, cl int32
	var cm, cn, az, l, co, aA, cp, aB, cq, cr, d, aC, aD, aE, aF, cs int32
	var aG, ct, aH, cu, cv, i, aI, aJ, cw, cx, aK, aL, aM, cy, aj, Q int32
	var aN, s, cz, cA, e, aO, aP, aQ, aR, aS, aT, aU, cB, ak, cC, C int32
	var aV, aW, cD, cE, cF, aX, aY, j, aZ, cG, al, cH, D, a0, a1, cI int32
	var cJ, cK, a2, n, cL, a3, cM, a4, cN, cO, v, a5, a6, cP, cQ, am int32
	var an, a7, a8, a9, ba, w, E, bb, bc, bd, o, be, bf, bg, bh, bi int32
	var bj, bk, cR, cS, bl, F, bm, bn, R, S, T, G, U, bo, bp, V int32
	var W, X, Y, bq, br, cT, cU, ao, ap, bs, bt, bu, bv, bw, x, H int32
	var bx, by, c, bz, bA, bB, bC, bD, bE, cV, cW, cX, cY, bF, bG, t int32
	var bH, u, cZ, c0, c1, bI, bJ, bK, Z, aq, c2, c3, c4, bL, bM, c5 int32
	var c6, p, bN, bO, c7, bP, c8, bQ, c9, da, k, bR, bS, I, y, z int32
	var A, aa, ab, ac, bT, bU, J, ad, bV, bW, K, bX, bY, bZ, b0, b1 int32
	var b2, b3, f, g, b4, b5, q, ae, b6, b7, b8, L int32
	var db int64
	_, _ = cf, ck
	ar = 0
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	ca = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	if l3 == ar {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 57355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 95378
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, P+94797, b)
	a = m.M
b:
	b8 = m.G1
	Fn7008(m, b8+57270, 1037, b8+4278)
	a = m.M
	L = 0
e:
	m.G0 = b + 80
	return L
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		L = q
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		L = q
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		L = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = q
	goto e
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		q = f
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		q = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = f
	goto c
s:
	b3 = m.G1
	Fn7008(m, b3+57270, b2, b3+4278)
	a = m.M
	f = 0
	g = e
	goto a
f:
	b2 = 1045
	goto s
t:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto u
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if K == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	b1 = m.G1
	Fn7008(m, b1+57270, 1045, b1+4278)
	a = m.M
	f = 0
	g = e
	goto a
v:
	K = 0
	goto t
g:
	bV = m.G1
	Fn7008(m, bV+57270, ad, bV+4278)
	a = m.M
	bW = 0
	if J != 0 {
		f = bW
		g = J
		goto a
	}
	q = bW
	goto c
w:
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bT {
		J = ab
		ad = ac
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU
	if bU != 0 {
		J = ab
		ad = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	J = ab
	ad = ac
	goto g
d:
	if y == 0 {
		J = z
		ad = A
		goto g
	}
	aa = y
	ab = z
	ac = A
	goto w
U:
	cT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cU = m.G21
	if cT == cU {
		goto V
	}
	bw = b + 68
	x = 0
	H = o
	bx = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	by = 0
	c = Fn7000(m, H, bw, bx, by)
	a = m.M
	if x == by {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if c == 0 {
		goto f
	}
	cV = m.G12
	if c == cV {
		goto z
	}
	cW = m.G11
	if c == cW {
		goto z
	}
	cX = m.G5
	if c != cX {
		goto X
	}
z:
	cY = m.G12
	bG = base.B2i32(c == cY)
Y:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG != 0 {
		goto Z
	}
	if 1073741823 < t {
		goto A
	}
	bH = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto aa
	}
	cZ = m.G1
	c0 = m.G6
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+45664)
	a = m.M
ab:
	b2 = 1046
	goto s
B:
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bq {
		y = V
		z = X
		A = Y
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = br
	if br != 0 {
		y = V
		z = X
		A = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = V
	z = X
	A = Y
	goto d
j:
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if S == 0 {
		y = R
		z = T
		A = U
		goto d
	}
	V = R
	W = S
	X = T
	Y = U
	goto B
k:
	aZ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[80])))
	al = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[99])))
	cH = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cG, al, cH)
	a = m.M
	if D == 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		n = D
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	n = D
D:
	cL = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[100])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a4 == 0 {
		goto ad
	}
	cN = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	v = cN
ae:
	if v == 0 {
		K = n
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cQ = m.G21
	if cP == cQ {
		goto af
	}
	w = 0
	E = j
	bb = b + 68
	bc = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bd = 0
	o = Fn7000(m, E, bb, bc, bd)
	a = m.M
	if w == bd {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if o == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bl = 0
	F = m.Env.PyObject_VectorcallMethod(m, cS, b+64, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if F != 0 {
		goto U
	}
	R = bl
	S = 0
	T = e
	G = o
	U = 1045
	goto j
m:
	aY = m.G1
	Fn7008(m, aY+57270, 1043, aY+4278)
	a = m.M
	q = 0
	goto c
n:
	co = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[96])))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aB == 0 {
		goto ai
	}
	cq = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l, aA)
	a = m.M
	d = cq
aj:
	if d != 0 {
		goto ak
	}
	aC = 0
	V = aC
	W = l
	X = aC
	Y = 1043
	goto B
al:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto am
	}
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, ay, cm)
	a = m.M
	if cn == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	az = Fn7015(m, ai)
	a = m.M
	if az == 0 {
		goto m
	}
	l = az
	goto n
an:
	if r == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	au = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[80])))
	ai = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[95])))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ai, ch)
	a = m.M
	if B == 0 {
		goto al
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		l = B
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	l = B
	goto n
q:
	if l2 != 1 {
		goto T
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	h = O
	goto o
r:
	ah = 0
	cb = m.G1
	cc = Fn7196(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, cb+57355, ah)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cc < ah {
		goto an
	}
	if l2 != 0 {
		h = r
		goto o
	}
	if r != 0 {
		h = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 57355
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 95378
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, N+94797, b+32)
	a = m.M
	goto b
S:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto r
ai:
	cr = m.Env.PyObject_GetAttr(m, l, aA)
	a = m.M
	d = cr
	goto aj
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto I
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
aq:
	cs = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[97])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aH == 0 {
		goto ar
	}
	cu = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	i = cu
as:
	aI = 0
	aJ = 1043
	if i != 0 {
		goto at
	}
	R = d
	S = 0
	T = aI
	G = d
	U = aJ
	goto j
ar:
	cv = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	i = cv
	goto as
at:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cx = m.G20
	if cw != cx {
		goto au
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK <= 1073741823 {
		goto av
	}
	s = i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, cA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto K
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto L
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if e == 0 {
		goto m
	}
	aU = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[80])))
	ak = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[102])))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ak, cC)
	a = m.M
	if C == 0 {
		goto aw
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		j = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aV + 1
	j = C
	goto k
M:
	if 1073741823 < aj {
		s = Q
		goto p
	}
	aN = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		s = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = Q
	goto p
au:
	aM = m.Env.PyObject_Str(m, i)
	a = m.M
	if aM != 0 {
		goto ax
	}
	R = d
	S = i
	T = aI
	G = d
	U = aJ
	goto j
av:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	aj = aL
	Q = i
	goto M
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = cy
	Q = aM
	goto M
aw:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto ay
	}
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aW, cE)
	a = m.M
	if cF == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aX = Fn7015(m, ak)
	a = m.M
	if aX != 0 {
		j = aX
		goto k
	}
	goto f
ac:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto az
	}
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a1, cJ)
	a = m.M
	if cK == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a2 = Fn7015(m, al)
	a = m.M
	if a2 == 0 {
		goto v
	}
	n = a2
	goto D
ad:
	cO = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	v = cO
	goto ae
af:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aA:
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	w = an
	E = am
	bb = b + 64
	bc = 2
	goto ag
V:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bt {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + 1
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bw = b + 64
	x = ap
	H = ao
	bx = 2
	goto W
X:
	bF = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto Y
	}
	y = c
	z = e
	A = 1045
	goto d
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bJ = b + 68
	bK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[103])))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[104])))
	if aq != c2 {
		goto aF
	}
	bL = 24
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(Z+bL)))
	if bM == 0 {
		goto P
	}
	c5 = m.T0[bM].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, bJ, -2147483646, 0)
	a = m.M
	p = c5
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if p == 0 {
		goto ab
	}
	c7 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[105])))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bQ == 0 {
		goto aI
	}
	c9 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, p, bP)
	a = m.M
	k = c9
aJ:
	if k != 0 {
		goto aK
	}
	aa = p
	ab = e
	ac = 1046
	goto w
Z:
	if 1073741823 < t {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		f = c
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		f = c
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	g = e
	goto a
P:
	c6 = m.Env.PyObject_VectorcallDict(m, Z, bJ, int32(-2147483646), int32(0))
	a = m.M
	p = c6
	goto aH
aF:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if c3&8 == 0 {
		goto P
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	bL = c4
	goto aG
aI:
	da = m.Env.PyObject_GetAttr(m, p, bP)
	a = m.M
	k = da
	goto aJ
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(I <= 1073741823) {
		f = k
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	if I == 1073741823 {
		f = k
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		f = k
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = k
	g = e
	goto a
}
func Fn8337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aC, cl, S, aD, ad, aE, ae, aF, cm, cn, af, aG, ag, aH int32
	var T, co, cp, cq, cr, cs, aI, ah, ai, aJ, ct, aK, aL, aj, o, p int32
	var cu, cv, cw, cx, aM, aN, j, h, cy, ak, cz, C, aO, aP, cA, cB int32
	var cC, aQ, g, cD, aR, cE, aS, cF, cG, q, al, cH, cI, am, an, aT int32
	var aU, aV, aW, D, aX, r, aY, s, aZ, a0, a1, a2, a3, a4, cJ, a5 int32
	var cK, a6, cL, cM, l, t, d, a7, a8, a9, ba, i, U, cN, cO, c int32
	var ao, bb, cP, cQ, bc, ap, cR, bd, be, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, bf, bg, bh, c0, e, bi, bj, bk, bl, c1, bm, c2, bn, c3, c4 int32
	var n, c5, c6, V, bo, bp, bq, br, c7, c8, bs, E, bt, bu, c9, aq int32
	var bv, da, db, F, dc, bw, dd, de, df, dg, u, dh, di, G, bx, by int32
	var ar, bz, bA, bB, bC, bD, bE, W, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, v, w, x, y, z, A, B, bQ, as, bR, X, at, au int32
	var bS, bT, bU, f, av, H, aw, ax, ay, az, aA, aB, bV, bW, I, J int32
	var K, L, N, O, P, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, k, Y, b9, ca, Z, cb, cc, Q, aa, dj, dk, dl, ab, cd, ce int32
	var ac, cf, cg, ch, R int32
	var dm, dn, do, ci, cj int64
	var dp float64
	_, _ = cq, dl
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	dm = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto d
	}
	if S == 0 {
		goto s
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 7992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24961
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, T+94797, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ch = m.G1
	Fn8063(m, ch+7967, 436, ch+1558)
	a = m.M
	R = 0
f:
	m.G0 = b + 80
	return R
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 7992
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 24961
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aa+94797, b+32)
	a = m.M
	goto d
O:
	Q = o + 2
	goto c
P:
	Q = o + 3
	goto c
g:
	aN = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[108])))
	ak = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[109])))
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ak, cz)
	a = m.M
	if C == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		g = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	g = C
u:
	cD = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[110])))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aS == 0 {
		goto R
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	q = cF
S:
	if q != 0 {
		goto T
	}
	al = 0
	as = al
	bR = 450
	X = g
	at = al
	au = al
U:
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	bU = m.G1
	Fn8063(m, bU+7967, bR, bU+1558)
	a = m.M
	f = 0
	if at == f {
		I = as
		J = f
		K = f
		L = f
		N = f
		O = au
		P = f
		goto V
	}
	av = as
	H = at
	aw = f
	ax = au
	ay = f
	az = f
	aA = f
	aB = f
w:
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	I = av
	J = aB
	K = az
	L = aw
	N = aA
	O = ax
	P = ay
V:
	if I == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if L == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if P == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if J == 0 {
		k = K
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		k = K
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		k = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = K
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto p
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		R = k
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		R = k
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		R = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	R = k
	goto f
y:
	aI = (2 - l2) & 3
	if aI == 0 {
		aj = l2
		goto W
	}
	ah = l2
	ai = b + 56 + l2<<2
	aJ = aI
X:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ct == 0 {
		Q = ah
		goto c
	}
	aK = ah + 1
	aL = aJ + -1
	if aL != 0 {
		ah = aK
		ai = ai + 4
		aJ = aL
		goto X
	}
	aj = aK
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = aj
	p = b + 56 + aj<<2
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if cu == 0 {
		Q = o
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cv != 0 {
		goto Z
	}
	Q = o + 1
	goto c
L:
	cr = m.G1
	cs = Fn8248(m, l3, aD, b+64, b+56, l2, S, cr+7992)
	a = m.M
	if cs < 0 {
		goto d
	}
	goto y
s:
	if l2 != 2 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cm = m.G1
	cn = Fn8248(m, l3, aD, b+64, b+56, l2, S, cm+7992)
	a = m.M
	if cn < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto t
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cw == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cx == 0 {
		goto P
	}
	aM = o + 4
	if aM != 2 {
		o = aM
		p = p + 16
		goto Y
	}
	goto g
a:
	bQ = m.G1
	Fn8063(m, bQ+7967, w, bQ+1558)
	a = m.M
	av = v
	H = s
	aw = x
	ax = y
	ay = z
	az = 0
	aA = A
	aB = B
	goto w
z:
	bP = 0
	av = d
	H = s
	aw = bL
	ax = bM
	ay = bP
	az = bN
	aA = bP
	aB = bO
	goto w
A:
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	bJ = m.G1
	Fn8063(m, bJ+7967, bE, bJ+1558)
	a = m.M
	bK = 0
	bL = bF
	bM = bG
	bN = bK
	bO = bK
	goto z
b:
	if e != 0 {
		goto ae
	}
	as = d
	bR = 453
	X = c
	at = s
	au = i
	goto U
af:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		goto ag
	}
	bh = bg
ah:
	c0 = m.Env.PyLong_FromLong(m, bh+-1)
	a = m.M
	e = c0
	goto b
q:
	bf = m.G1
	Fn8063(m, bf+7967, 449, bf+1558)
	a = m.M
	k = 0
	goto h
Q:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ai
	}
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aP, cB)
	a = m.M
	if cC == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aQ = Fn8070(m, ak)
	a = m.M
	if aQ == 0 {
		goto q
	}
	g = aQ
	goto u
R:
	cG = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	q = cG
	goto S
T:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G21
	if cH == cI {
		goto aj
	}
	D = g
	aX = b + 68
	r = 0
	aY = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn8056(m, D, aX, aY)
	a = m.M
	if r == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if s == 0 {
		goto q
	}
	cJ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[110])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a6 == 0 {
		goto al
	}
	cL = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	l = cL
am:
	if l != 0 {
		goto an
	}
	t = 0
	v = t
	w = 451
	x = t
	y = t
	z = t
	A = t
	B = t
	goto a
aj:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	D = am
	aX = b + 64
	r = an
	aY = 3
	goto ak
al:
	cM = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	l = cM
	goto am
an:
	d = Fn8295(m, l, s)
	a = m.M
	if d == 0 {
		a7 = 0
		bE = 451
		W = l
		bF = a7
		bG = a7
		goto A
	}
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
	ba = 0
	i = m.Env.PyNumber_Rshift(m, j, s)
	a = m.M
	if i == 0 {
		U = 0
		v = d
		w = 452
		x = U
		y = U
		z = ba
		A = U
		B = U
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[111])))
	c = m.Env.PyNumber_Lshift(m, cO, d)
	a = m.M
	if c == 0 {
		ao = 0
		v = d
		w = 453
		x = ao
		y = i
		z = ba
		A = ao
		B = ao
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G34
	cQ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[111])))
	if bb != cP {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap&1 == 0 {
		goto ar
	}
	cR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = cR
	goto b
aq:
	cX = m.G33
	if bb != cX {
		goto as
	}
	dp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = m.Env.PyFloat_FromDouble(m, base.F64_add(dp, float64(-1)))
	a = m.M
	e = cY
	goto b
ar:
	bd = ap & 2
	be = int32(uint32(ap) >> 3)
	if be == 1 {
		goto af
	}
	if be != 2 {
		goto at
	}
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ci = dn<<30 | do
	if bd != 0 {
		goto au
	}
	cj = ci
av:
	cS = m.Env.PyLong_FromLongLong(m, cj+-1)
	a = m.M
	e = cS
	goto b
at:
	cT = m.G34
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	e = cW
	goto b
au:
	cj = 0 - ci
	goto av
as:
	cZ = m.Env.PyNumber_Subtract(m, c, bc)
	a = m.M
	e = cZ
	goto b
ag:
	bh = 0 - bg
	goto ah
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bk = 0
	bl = Fn8269(m, i, e)
	a = m.M
	if bk <= bl {
		goto aw
	}
	bC = 454
ax:
	bD = 0
	v = d
	w = bC
	x = e
	y = i
	z = bk
	A = bD
	B = bD
	goto a
aw:
	if bl == 0 {
		goto ay
	}
	c1 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[110])))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bn == 0 {
		goto az
	}
	c3 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	n = c3
aA:
	if n != 0 {
		goto aB
	}
	bC = 455
	goto ax
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aC:
	bL = e
	bM = i
	bN = d
	bO = 0
	goto z
az:
	c4 = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	n = c4
	goto aA
aB:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[112])))
	V = Fn8338(m, n, c6, 8)
	a = m.M
	if V == 0 {
		bE = 455
		W = n
		bF = e
		bG = i
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	br = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = 0
	E = m.Env.PyObject_VectorcallMethod(m, c8, b+64, int32(-2147483645), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if E == 0 {
		v = d
		w = 456
		x = e
		y = i
		z = V
		A = bs
		B = 0
		goto a
	}
	c9 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[115])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		F = aq
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[115])))
	F = db
aE:
	dc = m.G5
	if F == dc {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	de = m.G20
	if bw == de {
		goto J
	}
	if dd&268435456 == 0 {
		goto J
	}
aF:
	df = m.Env.PyNumber_Remainder(m, F, E)
	a = m.M
	u = df
aG:
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	dh = m.G24
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	G = Fn8056(m, di, b+68, -2147483647)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if G == 0 {
		goto i
	}
	ar = 0
	Fn8097(m, G, ar, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	v = d
	w = 458
	x = e
	y = i
	z = V
	A = E
	B = F
	goto a
J:
	dg = m.Env.PyUnicode_Format(m, F, E)
	a = m.M
	u = dg
	goto aG
}
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ar, bZ, I, as, W, at, X, au, b0, b1, Y, av, Z, aw int32
	var J, b2, b3, b4, b5, b6, ax, aa, ab, ay, b7, az, aA, ac, t, u int32
	var b8, b9, ca, cb, aB, c, d, aC, aD, cc, cd, f, aE, aF, ad, aG int32
	var ce, cf, cg, ch, aH, aI, aJ, aK, aL, ae, ci, cj, g, aM, aN, aO int32
	var ck, cl, cm, cn, aP, aQ, aR, aS, aT, co, cp, aU, y, aV, aW, aX int32
	var aY, z, cq, af, o, cr, aZ, ag, a0, ah, a1, cs, p, q, r, ct int32
	var cu, a2, a3, ai, cv, cw, cx, a4, a5, cy, cz, K, a6, a7, cA, a8 int32
	var a9, v, w, A, ba, bb, bc, bd, cB, L, cC, cD, be, cE, cF, cG int32
	var e, bf, bg, bh, bi, bj, bk, bl, cH, cI, x, cJ, B, aj, bm, ak int32
	var bn, bo, bp, bq, C, br, al, am, an, cK, cL, ao, bs, cM, bt, cN int32
	var cO, D, bu, N, bv, cP, bw, cQ, bx, cR, cS, s, by, bz, bA, bB int32
	var bC, cT, cU, E, bD, bE, bF, bG, bH, bI, h, i, O, bJ, bK, j int32
	var l, P, bL, bM, bN, cV, ap, aq, Q, bO, n, k, R, bP, bQ, S int32
	var bR, bS, F, T, cW, cX, cY, U, bT, bU, V, bV, bW, bX, G, H int32
	var cZ int64
	_, _, _ = b4, cG, cY
	bY = m.G0
	b = bY - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ar = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	cZ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	if l3 == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto t
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto u
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 49892
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 24961
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+94797, b+16)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bX = m.G1
	Fn8063(m, bX+49867, 466, bX+1558)
	a = m.M
	G = 0
	H = b
f:
	m.G0 = H + 112
	return G
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 49892
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 24961
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, T+94797, b+48)
	a = m.M
	goto d
P:
	F = t + 2
	goto c
Q:
	F = t + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
R:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cd, b+72, int32(-2147483647), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	aG = 481
	if f == ad {
		j = ad
		l = aG
		goto b
	}
	ce = m.G12
	if f == ce {
		goto w
	}
	cf = m.G11
	if f == cf {
		goto w
	}
	cg = m.G5
	if f != cg {
		goto S
	}
w:
	ch = m.G12
	aI = base.B2i32(f == ch)
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if aI == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
V:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	g = m.Env.PyObject_VectorcallMethod(m, cj, b+72, int32(-2147483647), ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	if g == aO {
		j = ae
		l = aG
		goto b
	}
	ck = m.G12
	if g == ck {
		goto z
	}
	cl = m.G11
	if g == cl {
		goto z
	}
	cm = m.G5
	if g != cm {
		goto W
	}
z:
	cn = m.G12
	aQ = base.B2i32(g == cn)
X:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if aQ != 0 {
		goto h
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aU = 0
	y = m.Env.PyObject_VectorcallMethod(m, cp, b+72, int32(-2147483646), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if y != 0 {
		goto Z
	}
	j = aU
	l = 482
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bN = m.G1
	Fn8063(m, bN+49867, l, bN+1558)
	a = m.M
	if j != 0 {
		goto aa
	}
	n = 0
	k = b
i:
	R = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if R == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if S == 0 {
		G = n
		H = k
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		G = n
		H = k
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		G = n
		H = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = n
	H = k
	goto f
C:
	ax = (2 - l2) & 3
	if ax == 0 {
		ac = l2
		goto ab
	}
	aa = l2
	ab = b + 88 + l2<<2
	ay = ax
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b7 == 0 {
		F = aa
		goto c
	}
	az = aa + 1
	aA = ay + -1
	if aA != 0 {
		aa = az
		ab = ab + 4
		ay = aA
		goto ac
	}
	ac = az
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = ac
	u = b + 88 + ac<<2
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b8 == 0 {
		F = t
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b9 != 0 {
		goto ae
	}
	F = t + 1
	goto c
M:
	b5 = m.G1
	b6 = Fn8248(m, l3, as, b+72, b+88, l2, I, b5+49892)
	a = m.M
	if b6 < 0 {
		goto d
	}
	goto C
t:
	if l2 != 2 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	goto g
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	b0 = m.G1
	b1 = Fn8248(m, l3, as, b+72, b+88, l2, I, b0+49892)
	a = m.M
	if b1 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
N:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	goto u
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ca == 0 {
		goto P
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cb == 0 {
		goto Q
	}
	aB = t + 4
	if aB != 2 {
		t = aB
		u = u + 16
		goto ad
	}
	goto g
D:
	if 1073741823 < ap {
		n = Q
		k = b
		goto i
	}
	bO = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bO
	if bO != 0 {
		n = Q
		k = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	n = Q
	k = b
	goto i
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		j = h
		l = i
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		j = h
		l = i
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		j = h
		l = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = h
	l = i
	goto b
m:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	if q == bf {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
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
	if r == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	cH = m.G5
	cI = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[121])))
	if e == cH {
		goto E
	}
	cJ = m.G5
	if x == cJ {
		goto E
	}
	if x == e {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != aj {
		goto aj
	}
	C = int32(uint32(B) >> 3)
ak:
	if C == 0 {
		goto q
	}
	if C == 1 {
		goto al
	}
	br = C<<2 + 8
	al = x + br
	am = C
	an = e + br
am:
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = cK - cL
	if uint32(am) < 2 {
		D = ao
		goto F
	}
	bs = -4
	if ao == 0 {
		al = al + bs
		am = am + -1
		an = an + bs
		goto am
	}
	D = ao
F:
	if D == 0 {
		goto q
	}
	if B&2 != 0 {
		goto an
	}
	bu = D
ao:
	N = bu
r:
	bv = base.B2i32(N < 1)
ap:
	if bv == 0 {
		goto aq
	}
q:
	cP = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[110])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bx == 0 {
		goto ar
	}
	cR = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	s = cR
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	by = 487
	if s == 0 {
		h = e
		i = by
		goto a
	}
	bz = Fn8341(m, e, s)
	a = m.M
	if bz < 0 {
		h = e
		i = by
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if bz != 0 {
		goto H
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	E = m.Env.PyObject_VectorcallMethod(m, cU, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if E != 0 {
		goto au
	}
	j = e
	l = 488
	goto b
av:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8022(m, cB)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	cD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8022(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	Fn8256(m, z, q, p, r)
	a = m.M
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 43792
	cE = m.G37
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, be+9457, b)
	a = m.M
	h = L
	i = 487
	goto a
s:
	A = 0
	if v == A {
		h = A
		i = w
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		h = A
		i = w
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		h = A
		i = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = A
	i = w
	goto a
S:
	aH = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto T
	}
	v = f
	w = 481
	goto s
h:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(z)+92))
	af = cq
aw:
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	if o == 0 {
		goto ax
	}
	cr = m.G5
	if o != cr {
		goto ay
	}
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aZ != 0 {
		af = aZ
		goto aw
	}
	ag = 0
	p = ag
	q = ag
	r = ag
az:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = m.G34
	if ct != cu {
		goto aA
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		e = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
	e = d
	goto m
W:
	aP = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto X
	}
	v = g
	w = 481
	goto s
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto h
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
aB:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
aC:
	cs = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	q = ah
	r = cs
	goto az
aA:
	a3 = m.Env.PyNumber_Long(m, d)
	a = m.M
	if a3 != 0 {
		e = a3
		goto m
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	cv = m.G24
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = Fn8262(m, z, cw)
	a = m.M
	if cx != 0 {
		goto aD
	}
	a8 = ai
	a9 = 484
aE:
	Fn8256(m, z, q, p, r)
	a = m.M
	v = a8
	w = a9
	goto s
aD:
	a4 = m.G1
	Fn8063(m, a4+49867, 484, a4+1558)
	a = m.M
	Fn8261(m, z, b+108, b+104, b+100)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cz, b+72, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if K != 0 {
		goto av
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = cA
	a9 = 486
	goto aE
H:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if bH <= 1073741823 {
		goto aG
	}
	n = e
	k = b
	goto i
al:
	cN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = cN - cO
	goto F
E:
	cM = m.Env.PyObject_RichCompare(m, x, e, int32(1))
	a = m.M
	bt = Fn8277(m, cM)
	a = m.M
	if bt < 0 {
		h = e
		i = 487
		goto a
	}
	bv = bt
	goto ap
aj:
	bm = 3
	ak = B & bm
	bn = aj & bm
	if !(uint32(ak) <= uint32(bn)) {
		N = -1
		goto r
	}
	if !(uint32(bn) <= uint32(ak)) {
		N = 1
		goto r
	}
	bo = 3
	bp = int32(uint32(B) >> (uint(bo) % 32))
	bq = (bp - int32(uint32(aj)>>(uint(bo)%32))) * (1 - ak)
	if bq != 0 {
		N = bq
		goto r
	}
	C = bp
	goto ak
an:
	bu = 0 - D
	goto ao
ar:
	cS = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	s = cS
	goto as
au:
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto H
aG:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	ap = bI
	aq = e
	Q = e
	goto D
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = cV
	aq = j
	Q = 0
	goto D
}
func Fn8383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, aF, b8, O, aG, ae, aH, af, aI, b9, ca, ag, aJ, ah, aK int32
	var P, cb, cc, cd, ce, cf, aL, ai, aj, aM, cg, aN, aO, ak, A, B int32
	var ch, ci, cj, ck, aP, j, k, al, C, cl, am, p, cm, aQ, an, aR int32
	var ao, aS, cn, Q, q, r, co, aT, cp, aU, cq, cr, n, R, S, cs int32
	var aV, ct, aW, cu, cv, s, c, aX, aY, aZ, a0, cw, cx, cy, cz, a1 int32
	var a2, a3, t, a4, a5, cA, a6, cB, a7, cC, cD, o, T, ap, cE, a8 int32
	var cF, a9, cG, cH, u, d, ba, bb, bc, bd, cI, cJ, cK, cL, be, bf int32
	var bg, v, bh, cM, bi, cN, bj, cO, cP, e, U, F, cQ, cR, bk, bl int32
	var bm, cS, V, aq, bn, f, cT, bo, cU, bp, cV, cW, g, cX, cY, ar int32
	var bq, br, as, cZ, at, i, bs, c0, c1, c2, c3, c4, W, au, bt, bu int32
	var bv, bw, G, c5, bx, av, aw, ax, c6, c7, ay, by, c8, c9, az, da int32
	var db, D, bz, dc, w, bA, bB, bC, bD, bE, H, bF, bG, X, h, bH int32
	var Y, bI, bJ, bK, bL, bM, bN, bO, bP, x, y, z, I, J, K, E int32
	var dd, de, df, aA, aB, bQ, aC, bR, bS, aD, bT, bU, aE, bV, bW, bX int32
	var l, Z, bY, bZ, aa, b0, b1, L, ab, dg, dh, di, ac, b2, b3, ad int32
	var b4, b5, b6, N int32
	var dj int64
	_, _ = cd, di
	b7 = m.G0
	b = b7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	dj = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto q
	}
	aG = l1 + l2<<2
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
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 24961
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, P+94797, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	b6 = m.G1
	Fn8063(m, b6+79109, 720, b6+1558)
	a = m.M
	N = 0
g:
	m.G0 = b + 96
	return N
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto f
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 24961
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ab+94797, b+32)
	a = m.M
	goto e
P:
	L = A + 2
	goto c
Q:
	L = A + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(C)+92))
	am = cl
R:
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if p == 0 {
		goto S
	}
	cm = m.G5
	if p != cm {
		goto T
	}
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aQ != 0 {
		am = aQ
		goto R
	}
	an = 0
	Q = an
	q = an
	r = an
U:
	co = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[124])))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aU == 0 {
		goto V
	}
	cq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	n = cq
W:
	R = 722
	S = 0
	if n == S {
		bO = S
		bP = R
		goto s
	}
	cs = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[124])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aW == 0 {
		goto X
	}
	cu = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	s = cu
Y:
	if s == 0 {
		x = n
		y = S
		z = R
		goto b
	}
	c = Fn8350(m, n, s)
	a = m.M
	if c == 0 {
		I = s
		J = n
		K = S
		E = R
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	cw = m.G12
	if c == cw {
		goto v
	}
	cx = m.G11
	if c == cx {
		goto v
	}
	cy = m.G5
	if c != cy {
		goto Z
	}
v:
	cz = m.G12
	a3 = base.B2i32(c == cz)
aa:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 == 0 {
		goto ab
	}
	if 1073741823 < t {
		goto w
	}
	a4 = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	cA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[125])))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a7 == a5 {
		goto ac
	}
	cC = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, k, a6)
	a = m.M
	o = cC
ad:
	T = 723
	ap = 0
	if o != 0 {
		goto ae
	}
	x = ap
	y = 0
	z = T
b:
	I = 0
	J = x
	K = y
	E = z
i:
	Fn8022(m, J)
	a = m.M
	Fn8022(m, I)
	a = m.M
	Fn8022(m, K)
	a = m.M
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn8262(m, C, de)
	a = m.M
	if df == 0 {
		goto af
	}
	aA = m.G1
	Fn8063(m, aA+79109, E, aA+1558)
	a = m.M
	Fn8261(m, C, b+64, b+92, b+88)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[126])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU
	if bU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	Fn8256(m, C, q, Q, r)
	a = m.M
	l = aB
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		N = l
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		N = l
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		N = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	N = l
	goto g
A:
	aL = (2 - l2) & 3
	if aL == 0 {
		ak = l2
		goto ah
	}
	ai = l2
	aj = b + 80 + l2<<2
	aM = aL
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cg == 0 {
		L = ai
		goto c
	}
	aN = ai + 1
	aO = aM + -1
	if aO != 0 {
		ai = aN
		aj = aj + 4
		aM = aO
		goto ai
	}
	ak = aN
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = ak
	B = b + 80 + ak<<2
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if ch == 0 {
		L = A
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ci != 0 {
		goto ak
	}
	L = A + 1
	goto c
M:
	ce = m.G1
	cf = Fn8248(m, l3, aG, b+64, b+80, l2, O, ce+79267)
	a = m.M
	if cf < 0 {
		goto e
	}
	goto A
q:
	if l2 != 2 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	goto h
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	b9 = m.G1
	ca = Fn8248(m, l3, aG, b+64, b+80, l2, O, b9+79267)
	a = m.M
	if ca < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	goto r
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cj == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ck == 0 {
		goto Q
	}
	aP = A + 4
	if aP != 2 {
		A = aP
		B = B + 16
		goto aj
	}
	goto h
T:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
ap:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
aq:
	cn = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	Q = p
	q = ao
	r = cn
	goto U
V:
	cr = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	n = cr
	goto W
s:
	x = 0
	y = bO
	z = bP
	goto b
X:
	cv = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	s = cv
	goto Y
Z:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto aa
	}
	x = a1
	y = c
	z = R
	goto b
a:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = Q
	if Y == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		l = h
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		l = h
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto d
o:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = X
	goto a
ae:
	cE = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[125])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a9 == 0 {
		goto ar
	}
	cG = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	u = cG
as:
	if u == 0 {
		x = ap
		y = o
		z = T
		goto b
	}
	d = Fn8350(m, o, u)
	a = m.M
	if d == 0 {
		I = u
		J = ap
		K = o
		E = T
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cI = m.G12
	if d == cI {
		goto D
	}
	cJ = m.G11
	if d == cJ {
		goto D
	}
	cK = m.G5
	if d != cK {
		goto at
	}
D:
	cL = m.G12
	bg = base.B2i32(d == cL)
au:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg == 0 {
		goto av
	}
	if 1073741823 < v {
		goto E
	}
	bh = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cM = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[127])))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bj == 0 {
		goto aw
	}
	cO = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, k, bi)
	a = m.M
	e = cO
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	U = 724
	F = 0
	if e == F {
		bO = F
		bP = U
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cR = m.G34
	if cQ != cR {
		goto ay
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto az
	}
	f = e
p:
	cT = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[127])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bp == 0 {
		goto aA
	}
	cV = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, j, bo)
	a = m.M
	g = cV
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aC
	}
	I = f
	J = 0
	K = F
	E = U
	goto i
ab:
	if 1073741823 < t {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	if t == 1073741823 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t == 0 {
		X = c
		goto o
	}
	h = c
	goto a
ac:
	cD = m.Env.PyObject_GetAttr(m, k, a6)
	a = m.M
	o = cD
	goto ad
ar:
	cH = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	u = cH
	goto as
at:
	be = 0
	bf = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if be <= bf {
		bg = bf
		goto au
	}
	x = d
	y = be
	z = T
	goto b
F:
	if 1073741823 < aq {
		f = V
		goto p
	}
	bn = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		f = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = V
	goto p
ay:
	bm = m.Env.PyNumber_Long(m, e)
	a = m.M
	if bm == 0 {
		x = e
		y = F
		z = U
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bm
	aq = cS
	goto F
az:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	V = e
	aq = bl
	goto F
av:
	if 1073741823 < v {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		X = d
		goto o
	}
	h = d
	goto a
aw:
	cP = m.Env.PyObject_GetAttr(m, k, bi)
	a = m.M
	e = cP
	goto ax
aA:
	cW = m.Env.PyObject_GetAttr(m, j, bo)
	a = m.M
	g = cW
	goto aB
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = m.G34
	if cX != cY {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		br = ar
		goto aE
	}
	bq = ar + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = bq
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	at = br
	i = g
aF:
	if 1073741823 < at {
		goto G
	}
	bs = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	c0 = m.G5
	if f != c0 {
		goto aG
	}
	c1 = m.G5
	c2 = m.G12
	if i == c1 {
		w = c2
		goto j
	}
aH:
	dc = m.G11
	w = dc
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aI:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		h = H
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		h = H
		goto a
	}
	X = H
	goto o
aD:
	as = m.Env.PyNumber_Long(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as == 0 {
		I = f
		J = g
		K = F
		E = U
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	at = cZ
	i = as
	goto aF
aG:
	c3 = m.G5
	if i == c3 {
		goto aH
	}
	c4 = m.G12
	if f == i {
		w = c4
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if W != au {
		goto aJ
	}
	G = int32(uint32(W) >> 3)
aK:
	c5 = m.G12
	if G == 0 {
		D = c5
		goto J
	}
	if G == 1 {
		goto aL
	}
	bx = G<<2 + 8
	av = G
	aw = f + bx
	ax = i + bx
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = c6 - c7
	if uint32(av) < 2 {
		az = ay
		goto K
	}
	by = -4
	if ay == 0 {
		av = av + -1
		aw = aw + by
		ax = ax + by
		goto aM
	}
	az = ay
K:
	da = m.G12
	if az == 0 {
		D = da
		goto J
	}
L:
	db = m.G11
	D = db
J:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		w = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	w = D
	goto j
aJ:
	bt = 3
	bu = W & bt
	if bu != au&bt {
		goto L
	}
	bv = 3
	bw = int32(uint32(W) >> (uint(bv) % 32))
	if base.B2i32(bw-int32(uint32(au)>>(uint(bv)%32)) != 0)&base.B2i32(bu != 1) != 0 {
		goto L
	}
	G = bw
	goto aK
aL:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = c8 - c9
	goto K
af:
	Fn8256(m, C, q, Q, r)
	a = m.M
	bX = m.G1
	Fn8063(m, bX+79109, E, bX+1558)
	a = m.M
	l = 0
	goto d
}
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b8, b, h, o, b9, P, Q, aq, ca, cb, ar, cc, as, cd, at int32
	var R, au, ce, av, cf, aw, S, ax, cg, ay, ch, az, T, aA, ci, aB int32
	var cj, aC, U, aD, ck, aE, cl, aF, V, aG, cm, aH, cn, aI, W, aJ int32
	var co, aK, cp, aL, X, cq, t, cr, cs, ct, u, aM, aN, Y, aO, cu int32
	var l, cv, aP, aQ, cw, aR, cx, cy, aS, Z, cz, cA, aT, v, cB, cC int32
	var cD, cE, cF, aa, cG, cH, aU, cI, cJ, ab, cK, cL, aV, cM, cN, ac int32
	var cO, cP, j, ad, ae, af, ag, ah, ai, aj, aW, n, cQ, ak, cR, p int32
	var aX, aY, cS, cT, cU, aZ, d, a0, al, cV, cW, i, a1, a2, k, c int32
	var a3, cX, cY, cZ, a4, c0, c1, c2, a5, c3, c4, c5, a6, c6, c7, c8 int32
	var a7, c9, da, db, a8, dc, dd, de, a9, df, dg, dh, am, di, dj, dk int32
	var dl, dm, dn, ba, bb, do, dp, an, ao, bc, bd, be, bf, q, bg, bh int32
	var ap, bi, bj, bk, bl, bm, bn, bo, bp, e, f, g, bq, br, bs, bt int32
	var bu, bv, bw, bx, r, by, w, x, bz, bA, y, bB, bC, z, bD, bE int32
	var A, bF, bG, B, bH, bI, C, bJ, bK, D, bL, bM, E, bN, bO, bP int32
	var bQ, F, bR, bS, G, bT, bU, H, bV, bW, I, bX, bY, J, bZ, b0 int32
	var K, b1, b2, L, b3, b4, b5, b6, b7, s int32
	var N, dq, dr, ds, dt int64
	_, _ = ct, cD
	O = 0
	b8 = m.G0
	b = b8 - 144
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == O {
		s = O
		goto b
	}
	o = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	dq = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 95378
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, v+94797, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	b7 = m.G1
	Fn8530(m, b7+66028, 277, b7+3810)
	a = m.M
	s = O
b:
	m.G0 = b + 144
	return s
m:
	aW = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[133])))
	ak = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[134])))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ak, cR)
	a = m.M
	if p == 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		d = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
	d = p
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
O:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	i = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483647), al)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if i != 0 {
		goto P
	}
	bp = 306
Q:
	e = al
	f = bp
	g = 0
a:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if i == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if g == 0 {
		r = f
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		r = f
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = f
d:
	by = m.G1
	Fn8530(m, by+66028, r, by+3810)
	a = m.M
	w = 0
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto s
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto v
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bP {
		s = w
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		s = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = w
	goto b
E:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	if 1073741823 < aa {
		goto S
	}
	cH = m.G5
	aU = aa + 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU
	ab = aU
T:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	if 1073741823 < ab {
		goto U
	}
	cL = m.G5
	aV = ab + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV
	ac = aV
V:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	if 1073741823 < ac {
		goto W
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = ac + 1
W:
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	ad = j
	ae = j
	af = j
	ag = j
	ah = j
	ai = j
	aj = j
	goto m
F:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aa = cF
	goto E
y:
	if l2 != 1 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	cu = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(cu)))
	if l < 1073741824 {
		goto Y
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
Z:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Z = cw
aa:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	if 1073741823 < Z {
		goto F
	}
	cA = m.G5
	aT = Z + 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = aT
	aa = aT
	goto E
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
z:
	ca = m.G1
	cb = Fn8570(m, l3, l1+l2<<2, b+64, h, b+112, l2, P, ca+66062, 1)
	a = m.M
	if cb < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		R = ar
		goto ab
	}
	cc = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < as {
		goto ac
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	R = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au != 0 {
		S = au
		goto ad
	}
	ce = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < av {
		goto ae
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	S = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax != 0 {
		T = ax
		goto af
	}
	cg = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ay {
		goto ag
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	T = az
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aA != 0 {
		U = aA
		goto ah
	}
	ci = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aB {
		goto ai
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB + 1
ai:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	U = aC
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aD != 0 {
		V = aD
		goto aj
	}
	ck = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aE {
		goto ak
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aE + 1
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	V = aF
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG != 0 {
		W = aG
		goto al
	}
	cm = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aH {
		goto am
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	W = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ != 0 {
		X = aJ
		goto an
	}
	co = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aK {
		goto ao
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	X = aL
an:
	if l2 != 0 {
		ad = X
		ae = R
		af = S
		ag = T
		ah = U
		ai = V
		aj = W
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cq != 0 {
		ad = X
		ae = R
		af = S
		ag = T
		ah = U
		ai = V
		aj = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, t+94797, b+32)
	a = m.M
	goto e
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto z
aq:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	if l < 1073741822 {
		goto ar
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	goto F
Y:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	if l != 1073741823 {
		goto aq
	}
	goto Z
ar:
	cy = m.G5
	aS = l + 3
	*(*int32)(unsafe.Add(a, uint32(cy))) = aS
	Z = aS
	goto aa
S:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ab = cJ
	goto T
U:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ac = cN
	goto V
x:
	r = 306
	goto d
N:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto as
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aY, cT)
	a = m.M
	if cU == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn8532(m, ak)
	a = m.M
	if aZ == 0 {
		goto x
	}
	d = aZ
	goto B
P:
	k = 307
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bp = k
		goto Q
	}
	a3 = 0
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[136])))
	cZ = m.Env.PyDict_SetItem(m, c, cY, ae)
	a = m.M
	if !(a3 <= cZ) {
		e = a3
		f = k
		g = c
		goto a
	}
	a4 = 0
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[137])))
	c2 = m.Env.PyDict_SetItem(m, c, c1, af)
	a = m.M
	if !(a4 <= c2) {
		e = a4
		f = k
		g = c
		goto a
	}
	a5 = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[138])))
	c5 = m.Env.PyDict_SetItem(m, c, c4, ag)
	a = m.M
	if !(a5 <= c5) {
		e = a5
		f = k
		g = c
		goto a
	}
	a6 = 0
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[139])))
	c8 = m.Env.PyDict_SetItem(m, c, c7, ah)
	a = m.M
	if !(a6 <= c8) {
		e = a6
		f = k
		g = c
		goto a
	}
	a7 = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[140])))
	db = m.Env.PyDict_SetItem(m, c, da, ai)
	a = m.M
	if !(a7 <= db) {
		e = a7
		f = k
		g = c
		goto a
	}
	a8 = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[141])))
	de = m.Env.PyDict_SetItem(m, c, dd, aj)
	a = m.M
	if !(a8 <= de) {
		e = a8
		f = k
		g = c
		goto a
	}
	a9 = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[142])))
	dh = m.Env.PyDict_SetItem(m, c, dg, ad)
	a = m.M
	if !(a9 <= dh) {
		e = a9
		f = k
		g = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	di = *(*int32)(unsafe.Add(a, uint32(am)+84))
	dj = m.G32
	if am == dj {
		goto G
	}
	if di&536870912 != 0 {
		goto G
	}
	dk = m.G32
	dl = m.Env.PyType_IsSubtype(m, am, dk)
	a = m.M
	if dl == 0 {
		goto at
	}
G:
	dm = Fn8571(m, c, h)
	a = m.M
	ba = dm
au:
	bb = 0
	if bb <= ba {
		goto av
	}
	e = c
	f = 310
	g = bb
	goto a
at:
	dn = Fn8572(m, c, h)
	a = m.M
	ba = dn
	goto au
av:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dp = m.G21
	if do == dp {
		goto aw
	}
	q = d
	bg = b + 68
	bh = -2147483647
	ap = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bi = Fn8529(m, q, bg, bh, c)
	a = m.M
	Fn8518(m, ap)
	a = m.M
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
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bi != 0 {
		w = bi
		goto R
	}
	goto x
aw:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
az:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	q = an
	bg = b + 64
	bh = 2
	ap = ao
	goto ax
}
func Fn9156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, ak, b8, T, U, al, V, am, b9, ca, an, cb, ao, cc, ap int32
	var W, cd, H, ce, cf, cg, I, aq, ar, J, as, X, Y, at, ch, au int32
	var ci, av, l, aw, K, Z, ax, cj, ay, az, v, ck, q, cl, aA, aB int32
	var aC, cm, cn, co, L, aD, aE, aF, cp, aG, aH, aI, aJ, aK, c, aL int32
	var aM, cq, aa, cr, w, aN, aO, cs, ct, cu, aP, e, cv, cw, cx, cy int32
	var aQ, aR, aS, aT, aU, aV, cz, ab, cA, x, aW, aX, cB, cC, cD, aY int32
	var f, cE, cF, cG, cH, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, cI int32
	var a9, ac, cJ, ba, cK, cL, n, cM, cN, cO, cP, bb, bc, y, cQ, cR int32
	var cS, cT, N, bd, be, d, bf, cU, ad, cV, z, bg, bh, cW, cX, cY int32
	var bi, g, cZ, c0, c1, c2, bj, bk, bl, bm, c3, bn, c4, ae, c5, A int32
	var bo, bp, c6, c7, c8, bq, j, c9, da, af, ag, br, bs, bt, bu, bv int32
	var B, r, bw, O, bx, by, bz, bA, bB, bC, db, ah, dc, C, bD, bE int32
	var dd, de, df, bF, h, dg, dh, di, dj, bG, bH, bI, bJ, s, bK, dk int32
	var dl, P, bL, bM, bN, bO, bP, bQ, bR, bS, bT, t, u, bU, Q, D int32
	var ai, bV, bW, bX, aj, E, F, bY, bZ, o, p, b0, i, k, b1, b2 int32
	var R, b3, b4, S, b5, b6, G int32
	var dm int64
	_, _, _, _ = cg, ck, cl, co
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	dm = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
	}
	if T == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 211
	cl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aA = q + 7248
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto Z
	}
	aB = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto ab
	}
	aC = q + 24961
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, q+94797, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	aF = m.G1
	Fn9023(m, aF+191, 278, aF+2340)
	a = m.M
	G = 0
f:
	m.G0 = b + 80
	return G
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto j
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		G = i
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		G = i
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		G = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = i
	goto f
b:
	b0 = m.G1
	Fn9023(m, b0+191, o, b0+2340)
	a = m.M
	i = 0
	k = p
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL + 1
ad:
	aM = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[147])))
	aa = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[148])))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cq, aa, cr)
	a = m.M
	if w == 0 {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		e = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
	e = w
u:
	cv = m.G12
	if e == cv {
		goto v
	}
	cw = m.G11
	if e == cw {
		goto v
	}
	cx = m.G5
	if e != cx {
		goto af
	}
v:
	cy = m.G12
	aS = base.B2i32(e == cy)
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aS != 0 {
		goto x
	}
	aV = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[147])))
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[153])))
	cA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ab, cA)
	a = m.M
	if x == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		f = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	f = x
y:
	cE = m.G12
	if f == cE {
		goto z
	}
	cF = m.G11
	if f == cF {
		goto z
	}
	cG = m.G5
	if f != cG {
		goto ai
	}
z:
	cH = m.G12
	a3 = base.B2i32(f == cH)
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if a3 != 0 {
		goto x
	}
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		i = a6
		k = c
		goto a
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	i = a8
	k = c
	goto a
B:
	cp = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aG = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, K, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto t
	}
	aH = 278
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		o = aH
		p = aI
		goto b
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	o = aH
	p = aK
	goto b
g:
	aw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[145])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[146])))
	if ax < 1 {
		goto B
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cj != 12 {
		goto B
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[146]))) = az
	v = *(*int32)(unsafe.Add(a, uint32(ay+913076+az<<2)+2820))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	ck = m.Env.PyObject_Init(m, v, K)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto t
p:
	switch l2 + -1 {
	case 0:
		X = 0
		goto C
	case 1:
		goto ak
	default:
		goto W
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
q:
	b9 = m.G1
	ca = Fn9127(m, l3, l1+l2<<2, b+56, b+72, l2, T, b9+211)
	a = m.M
	if ca < 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		W = an
		goto al
	}
	cb = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ao {
		goto am
	}
	cc = m.G12
	*(*int32)(unsafe.Add(a, uint32(cc))) = ao + 1
am:
	ap = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	W = ap
al:
	if l2 != 0 {
		l = W
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cd != 0 {
		l = W
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 95378
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+94797, b+32)
	a = m.M
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto q
V:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	if X != 0 {
		l = X
		goto g
	}
	ch = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < au {
		goto aq
	}
	ci = m.G12
	*(*int32)(unsafe.Add(a, uint32(ci))) = au + 1
aq:
	av = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	l = av
	goto g
ak:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	X = J
	goto C
X:
	aA = q + 7675
	goto Y
Z:
	aB = 1
	goto aa
ab:
	aC = q + 95378
	goto ac
ae:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto D
	}
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aO, ct)
	a = m.M
	if cu != 0 {
		goto as
	}
	o = 287
	p = c
	goto b
D:
	aP = Fn9040(m, aa)
	a = m.M
	if aP != 0 {
		e = aP
		goto u
	}
	o = 287
	p = c
	goto b
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
k:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		i = F
		k = c
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		i = F
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	i = F
	k = c
	goto a
l:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	bX = m.G1
	Fn9023(m, bX+191, ai, bX+2340)
	a = m.M
	aj = 0
	if Q == aj {
		i = aj
		k = c
		goto a
	}
	E = Q
	F = aj
	goto k
x:
	cI = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[149])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if ba == 0 {
		goto at
	}
	cK = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ac, a9)
	a = m.M
	n = cK
au:
	if n != 0 {
		goto av
	}
	o = 290
	p = c
	goto b
F:
	Q = a1
	D = a2
	ai = 287
	goto l
af:
	aQ = 0
	aR = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aR < aQ {
		a1 = aQ
		a2 = e
		goto F
	}
	aS = aR
	goto ag
ah:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto G
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aX, cC)
	a = m.M
	if cD != 0 {
		goto aw
	}
	o = 287
	p = c
	goto b
G:
	aY = Fn9040(m, ab)
	a = m.M
	if aY != 0 {
		f = aY
		goto y
	}
	o = 287
	p = c
	goto b
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ai:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aZ <= a0 {
		a3 = a0
		goto aj
	}
	a1 = aZ
	a2 = f
	goto F
at:
	cL = m.Env.PyObject_GetAttr(m, ac, a9)
	a = m.M
	n = cL
	goto au
av:
	cM = m.G12
	if l == cM {
		goto H
	}
	cN = m.G11
	if l == cN {
		goto H
	}
	cO = m.G5
	if l != cO {
		goto ax
	}
H:
	cP = m.G12
	bc = base.B2i32(l == cP)
ay:
	if bc != 0 {
		goto az
	}
	d = n
m:
	bf = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[147])))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[148])))
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ad, cV)
	a = m.M
	if z == 0 {
		goto aA
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		g = z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
	g = z
I:
	cZ = m.G12
	if g == cZ {
		goto J
	}
	c0 = m.G11
	if g == c0 {
		goto J
	}
	c1 = m.G5
	if g != c1 {
		goto aB
	}
J:
	c2 = m.G12
	bk = base.B2i32(g == c2)
aC:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	c3 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[147])))
	if bk == 0 {
		goto aD
	}
	c4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[148])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bn, ae, c5)
	a = m.M
	if A == 0 {
		goto aE
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		j = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	j = A
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	da = m.G21
	if c9 == da {
		goto aF
	}
	bv = b + 60
	B = j
	r = 0
	bw = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	O = Fn9033(m, B, bv, bw)
	a = m.M
	if r == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if O == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC == 0 {
		bP = O
		goto N
	}
d:
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		bT = bQ
		goto aH
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	bT = bS
aH:
	E = d
	F = bT
	goto k
c:
	bU = m.G1
	Fn9023(m, bU+191, u, bU+2340)
	a = m.M
	E = t
	F = 0
	goto k
ax:
	bb = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto ay
	}
	t = n
	u = 291
	goto c
az:
	y = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	N = Fn9030(m, y+773100, 0, cQ, c, cR, cS, cT)
	a = m.M
	if N == 0 {
		t = n
		u = 292
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		d = N
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		d = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = N
	goto m
O:
	t = d
	u = 295
	goto c
aA:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aI
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bh, cX)
	a = m.M
	if cY == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bi = Fn9040(m, ad)
	a = m.M
	if bi == 0 {
		goto O
	}
	g = bi
	goto I
aB:
	bj = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto aC
	}
	Q = d
	D = g
	ai = 295
	goto l
o:
	t = d
	u = 296
	goto c
P:
	t = d
	u = 297
	goto c
N:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto d
aD:
	db = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[153])))
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, bn, ah, dc)
	a = m.M
	if C == 0 {
		goto aJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		h = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bD + 1
	h = C
Q:
	dg = m.G12
	if h == dg {
		goto R
	}
	dh = m.G11
	if h == dh {
		goto R
	}
	di = m.G5
	if h != di {
		goto aK
	}
R:
	dj = m.G12
	bH = base.B2i32(h == dj)
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if bH == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bK + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	P = m.Env.PyObject_VectorcallMethod(m, dl, b+56, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	if P != 0 {
		goto aN
	}
	t = d
	u = 298
	goto c
aE:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aO
	}
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bp, c7)
	a = m.M
	if c8 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bq = Fn9040(m, ae)
	a = m.M
	if bq == 0 {
		goto o
	}
	j = bq
	goto L
aF:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = br + 1
aP:
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	bv = b + 56
	B = af
	r = ag
	bw = 2
	goto aG
aJ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aR
	}
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bE, de)
	a = m.M
	if df == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bF = Fn9040(m, ah)
	a = m.M
	if bF == 0 {
		goto P
	}
	h = bF
	goto Q
aK:
	bG = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bG {
		bH = bG
		goto aL
	}
	Q = d
	D = h
	ai = 297
	goto l
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto d
	}
	bP = P
	goto N
}
func Fn9177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b5, b, b6, aj, ak, at, b7, b8, p, S, b9, ca, cb, T, au int32
	var d, av, aw, cc, cd, A, ax, U, ce, cf, cg, ay, az, aA, ch, ci int32
	var e, G, aB, aC, aD, cj, ck, V, q, aE, aF, aG, aH, aI, cl, aJ int32
	var al, aK, cm, aL, aM, H, r, I, aN, aO, c, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, cn, aX, co, aY, cp, cq, h, am, j, aZ, cr, cs, ct int32
	var a0, cu, cv, cw, cx, a1, cy, a2, an, cz, cA, a3, cB, cC, cD, cE int32
	var J, a4, W, a5, a6, a7, a8, a9, ba, cF, bb, cG, bc, cH, cI, f int32
	var g, bd, be, cJ, cK, cL, bf, cM, cN, cO, cP, bg, cQ, bh, ao, cR int32
	var cS, bi, cT, cU, cV, cW, bj, X, bk, bl, bm, bn, bo, bp, bq, Y int32
	var cX, cY, cZ, s, br, c0, c1, Z, bs, bt, bu, bv, bw, bx, by, bz int32
	var c2, c3, t, bA, bB, bC, bD, bE, bF, c4, c5, ap, bG, bH, aa, bI int32
	var bJ, bK, bL, aq, bM, bN, bO, u, v, w, x, y, bP, bQ, K, L int32
	var N, O, k, i, l, n, o, bR, bS, ab, ac, ad, ae, bT, bU, B int32
	var C, P, bV, ar, D, E, F, bW, bX, z, af, ag, bY, bZ, ah, Q int32
	var b0, b1, ai, b2, b3, b4, R int32
	var c6 int64
	_, _ = cb, cg
	as = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	b6 = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	if l3 == as {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto b
	}
	if aj == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 20145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 95378
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, U+94797, b)
	a = m.M
b:
	b4 = m.G1
	Fn9023(m, b4+20135, 719, b4+2340)
	a = m.M
	R = 0
c:
	m.G0 = b + 80
	return R
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		R = Q
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		R = Q
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		R = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	R = Q
	goto c
Q:
	aA = 0
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[156])))
	e = Fn9021(m, A, ci)
	a = m.M
	if e != 0 {
		goto R
	}
	u = 0
	v = A
	w = d
	x = aA
	y = 720
d:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		K = u
		L = w
		N = x
		O = y
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		K = u
		L = w
		N = x
		O = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	K = u
	L = w
	N = x
	O = y
g:
	if N != 0 {
		goto S
	}
	B = K
	C = L
	P = O
e:
	bV = m.G1
	Fn9023(m, bV+20135, P, bV+2340)
	a = m.M
	ar = 0
	if e == ar {
		z = B
		af = ar
		ag = C
		goto h
	}
	D = B
	E = ar
	F = C
i:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		z = D
		af = E
		ag = F
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		z = D
		af = E
		ag = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = D
	af = E
	ag = F
h:
	if z == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	ah = ag
	Q = af
	goto r
T:
	if p == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
U:
	aw = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[157])))
	A = Fn9019(m, cd, b+64, 1)
	a = m.M
	if A != 0 {
		goto Q
	}
	ax = m.G1
	Fn9023(m, ax+20135, 720, ax+2340)
	a = m.M
	ah = d
	Q = 0
	goto r
p:
	if l2 != 1 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	d = T
	goto k
q:
	b7 = m.G1
	b8 = Fn9127(m, l3, l1+l2<<2, b+64, b+60, l2, aj, b7+20145)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b8 < 0 {
		goto T
	}
	if l2 != 0 {
		d = p
		goto k
	}
	if p != 0 {
		d = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 20145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 95378
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, S+94797, b+32)
	a = m.M
	goto b
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto q
t:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		B = ab
		C = ad
		P = ae
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		B = ab
		C = ad
		P = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ab
	C = ad
	P = ae
	goto e
a:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if l == 0 {
		B = k
		C = n
		P = o
		goto e
	}
	ab = k
	ac = l
	ad = n
	ae = o
	goto t
R:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	if G == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
X:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G21
	if cj != ck {
		goto Y
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aI = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[159])))
	if aJ == 0 {
		goto ab
	}
	aM = b + 64
	H = V
	r = aJ
	I = q
	aN = 1
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 1
ad:
	c = m.Env.PyObject_Vectorcall(m, H, aM, aN, r)
	a = m.M
	if I == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if c != 0 {
		goto ae
	}
	aV = m.G1
	Fn9023(m, aV+20135, 722, aV+2340)
	a = m.M
	aW = 0
	D = aW
	E = aW
	F = d
	goto i
z:
	bO = m.G1
	Fn9023(m, bO+20135, bM, bO+2340)
	a = m.M
	D = c
	E = 0
	F = bN
	goto i
n:
	bM = aq
	bN = d
	goto z
o:
	k = 0
	i = V
	l = 0
	n = d
	o = 722
	goto a
af:
	bL = 0
	k = bL
	i = e
	l = bL
	n = d
	o = 722
	goto a
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto o
Y:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aK = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[159])))
	if aL == al {
		goto af
	}
	aM = b + 68
	H = e
	r = aL
	I = al
	aN = -2147483648
	goto ac
ae:
	cn = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[160])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aY == 0 {
		goto ag
	}
	cp = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	h = cp
ah:
	if h != 0 {
		goto ai
	}
	aq = 725
	goto n
ag:
	cq = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	h = cq
	goto ah
ai:
	am = 727
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		u = c
		v = h
		w = d
		x = aA
		y = am
		goto d
	}
	aZ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[161])))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[162])))
	ct = m.Env.PyDict_SetItem(m, j, cr, cs)
	a = m.M
	if ct < 0 {
		J = am
		goto f
	}
	a0 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[163])))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[164])))
	cw = m.Env.PyDict_SetItem(m, j, cu, cv)
	a = m.M
	if cw < 0 {
		J = am
		goto f
	}
	cx = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[165])))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if a2 == 0 {
		goto aj
	}
	an = 725
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+12646)
	a = m.M
	if cA != 0 {
		J = an
		goto f
	}
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, h, a1, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a3 != 0 {
		W = a3
		goto A
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		J = an
		goto f
	}
	cC = m.G1
	cD = m.G14
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+45831)
	a = m.M
	J = an
f:
	u = c
	v = h
	w = d
	x = j
	y = J
	goto d
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[160])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bc == 0 {
		goto ak
	}
	cH = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	f = cH
al:
	if f != 0 {
		goto am
	}
	aq = 730
	goto n
aj:
	a4 = m.Env.PyObject_Call(m, h, a1, j)
	a = m.M
	if a4 != 0 {
		W = a4
		goto A
	}
	u = c
	v = h
	w = d
	x = j
	y = 725
	goto d
ak:
	cI = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	f = cI
	goto al
am:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		ab = c
		ac = f
		ad = d
		ae = 732
		goto t
	}
	bd = 732
	be = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[161])))
	cK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[162])))
	cL = m.Env.PyDict_SetItem(m, g, cJ, cK)
	a = m.M
	if !(0 <= cL) {
		k = c
		i = g
		l = f
		n = d
		o = bd
		goto a
	}
	bf = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[163])))
	cN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[166])))
	cO = m.Env.PyDict_SetItem(m, g, cM, cN)
	a = m.M
	if !(0 <= cO) {
		k = c
		i = g
		l = f
		n = d
		o = bd
		goto a
	}
	cP = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[167])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if bh == 0 {
		goto an
	}
	ao = 730
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12646)
	a = m.M
	if cS == 0 {
		goto ao
	}
	k = c
	i = g
	l = f
	n = d
	o = ao
	goto a
E:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Y = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	s = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[171])))
	if s == 0 {
		bw = c
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
ar:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[160])))
	Z = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483646), s)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if Z != 0 {
		goto as
	}
	bw = 0
aq:
	K = c
	L = d
	N = bw
	O = 735
	goto g
an:
	bj = m.Env.PyObject_Call(m, f, bg, g)
	a = m.M
	if bj != 0 {
		X = bj
		goto E
	}
	k = c
	i = g
	l = f
	n = d
	o = 730
	goto a
ao:
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, f, bg, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bi != 0 {
		X = bi
		goto E
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		k = c
		i = g
		l = f
		n = d
		o = ao
		goto a
	}
	cU = m.G1
	cV = m.G14
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+45831)
	a = m.M
	k = c
	i = g
	l = f
	n = d
	o = ao
	goto a
as:
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if t == 0 {
		aq = 736
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
au:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483647), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if ap == 0 {
		bM = 737
		bN = t
		goto z
	}
	aa = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aa == 0 {
		u = c
		v = ap
		w = t
		x = 0
		y = 737
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = t
	D = c
	E = aa
	F = t
	goto i
S:
	k = K
	i = N
	l = 0
	n = L
	o = O
	goto a
}
func Fn10036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dH = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10824
	dp = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	bP = k + 7248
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
	bR = k + 24961
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, k+94797, b)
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
	Fn9972(m, cq+10697, 329, cq+3962)
	a = m.M
	cr = 0
D:
	m.G0 = b + 160
	return cr
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 95378
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, R+94797, b+32)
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
	Fn9972(m, cj+10697, f, cj+3962)
	a = m.M
	aw = 0
	goto g
m:
	dt = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[180])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[181])))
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
	dl = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e == dl {
		goto o
	}
	dm = m.G11
	if e == dm {
		goto o
	}
	dn = m.G5
	if e != dn {
		goto M
	}
o:
	do = m.G12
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
	cx = Fn10019(m, aC, b+64, X, b+156, cw+10824)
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
	cA = Fn10020(m, l3, b+64, b+112, l2, z, cz+10824, 1)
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
	bP = k + 7675
	goto x
y:
	bQ = 1
	goto z
A:
	bR = k + 95378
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
	g = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[182])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[181])))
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
