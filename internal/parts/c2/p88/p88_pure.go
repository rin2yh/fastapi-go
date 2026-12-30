//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p87"
	"unsafe"
)

func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c4, b, f, c5, c6, aP, c7, c8, c9, da, u, aQ, db, dc, dd int32
	var aR, aS, de, df, r, aT, aU, aV, E, dg, aW, aX, y, dh, aY, aZ int32
	var di, dj, a0, g, dk, a1, a2, z, a3, a4, a5, W, dl, a6, A, dm int32
	var X, ai, a7, a8, a9, ba, F, O, bb, bc, bd, P, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, dn, aj, B, do, bn, ak, bo, al, bp, dp, l int32
	var n, o, dq, dr, bq, ds, dt, du, Q, dv, p, br, dw, am, dx, bs int32
	var dy, dz, an, dA, dB, dC, dD, ao, c, bt, bu, dE, ap, dF, dG, dH int32
	var dI, dJ, dK, bv, bw, dL, bx, by, bz, bA, dM, dN, dO, dP, bB, dQ int32
	var dR, Y, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, aq int32
	var ar, as, at, bC, bD, bE, bF, bG, bH, d5, d6, bI, bJ, h, d7, au int32
	var d8, d9, ea, eb, ec, av, bK, bL, ed, ee, ef, eg, eh, ei, aw, bM int32
	var bN, d, ej, bO, ek, el, em, en, eo, ep, bP, bQ, eq, bR, bS, R int32
	var bT, bU, er, bV, es, bW, bX, et, eu, Z, bY, bZ, b0, G, e, ax int32
	var b1, b2, ev, ew, aa, b3, b4, ex, ay, H, az, s, I, b5, ab, b6 int32
	var b7, b8, b9, ca, cb, cc, ey, cd, ez, ce, eA, cf, eB, eC, eD, cg int32
	var eE, eF, eG, eH, J, ch, ci, cj, ck, v, C, w, q, x, D, cl int32
	var cm, eI, eJ, eK, S, t, cn, co, cp, cq, eL, eM, eN, eO, eP, aA int32
	var cr, cs, eQ, eR, eS, eT, aB, eU, aC, eV, eW, ct, cu, eX, k, ac int32
	var cv, cw, ad, cx, cy, ae, cz, cA, eY, cB, cC, eZ, i, e0, j, e1 int32
	var e2, e3, e4, cD, e5, cE, aD, cF, aE, aF, cG, cH, aG, cI, e6, T int32
	var cJ, aH, aI, cK, e7, cL, aJ, K, e8, e9, fa, af, aK, cM, aL, cN int32
	var fb, cO, aM, cP, fc, cQ, U, aN, fd, aO, ag, cR, cS, ah, cT, cU int32
	var cV, fe, ff, L, V, cW, cX, fg, fh, cY, cZ, c0, c1, fi, c2 int32
	var c3 int64
	_, _, _, _ = dd, du, d4, ec
	N = 0
	c4 = m.G0
	b = c4 - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c5 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		c2 = N
	}
ac:
	m.G0 = b + 112
	return c2
A:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = fi
	goto ac
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2128(m, l0)
	a = m.M
	goto A
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eY == 0 {
		goto f
	}
	cB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+88))
	if cC != 0 {
		goto ad
	}
	i = 0
ae:
	e0 = m.G18
	j = *(*int32)(unsafe.Add(a, uint32(e0)))
	if i == j {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+84))
	if -1 < e2 {
		goto o
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e3&64 == 0 {
		goto o
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e4)+84))
	if -1 < cD {
		goto B
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if e5&64 == 0 {
		goto B
	}
	cE = 1
	if i == j {
		T = cE
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aD == 0 {
		goto ag
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= cF {
		goto ah
	}
	cJ = 0
ai:
	aO = cJ
C:
	if aO == 0 {
		goto d
	}
af:
	Fn2227(m, cB, b+76, b+108, b+104)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	cV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 48312
	fe = m.G6
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	L = m.Env.PyObject_CallFunction(m, ff, cV+27185, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L != 0 {
		goto aj
	}
	if V == 0 {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX == 0 {
		c0 = V
		goto D
	}
d:
	c1 = m.G1
	Fn2115(m, c1+41235, k, c1+2373)
	a = m.M
	goto f
c:
	Fn2095(m, C)
	a = m.M
	cl = 0
	Fn2095(m, cl)
	a = m.M
	Fn2095(m, D)
	a = m.M
	cm = m.G1
	Fn2115(m, cm+41172, 54, cm+2373)
	a = m.M
	Fn2227(m, l1, b+92, b+96, b+88)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK
	S = m.Env.PyTuple_FromArray(m, b+76, int32(3))
	a = m.M
	if S == cl {
		goto r
	}
	t = Fn2151(m, q, S, 0)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto F
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	if t == 0 {
		goto r
	}
	eL = m.G22
	if t == eL {
		goto G
	}
	eM = m.G21
	if t == eM {
		goto G
	}
	eN = m.G5
	if t != eN {
		goto ak
	}
G:
	eO = m.G22
	aA = base.B2i32(t == eO)
al:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if aA < 0 {
		goto r
	}
	if aA != 0 {
		goto am
	}
	eQ = m.Env.PyThreadState_Get(m)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2144(m, eQ, eR, eS, eT)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
r:
	Fn2226(m, l1, v, w, x)
	a = m.M
	k = 53
	goto b
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = az
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ab == b6 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	if s == cd {
		goto j
	}
	ez = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[0])))
	eA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if cf != 0 {
		goto an
	}
	eB = m.Env.PyObject_Call(m, s, ce, int32(0))
	a = m.M
	J = eB
I:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if J != 0 {
		goto ao
	}
	k = 53
	goto b
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	if e == 1 {
		goto ap
	}
	if e == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v = l
	C = ew
	w = n
	q = g
	x = o
	D = ev
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	e = 1
	goto a
w:
	ej = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	if bO != ek {
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if el == 0 {
		goto as
	}
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+4631)
	a = m.M
	R = -1
L:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		e = R
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU == 0 {
		b0 = R
		goto M
	}
	e = R
	goto a
k:
	if h != 0 {
		goto at
	}
	Fn2236(m, c)
	a = m.M
	e = -1
	goto a
x:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		k = E
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		k = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = E
	goto b
au:
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetObject(m, d6, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto x
av:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		ay = l2
		H = aq
		az = at
		s = ar
		I = as
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
	ay = l2
	H = aq
	az = at
	s = ar
	I = as
	goto s
N:
	bG = 0
	v = bC
	C = bG
	w = bD
	q = bE
	x = bF
	D = bG
	goto c
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = c3
	as = *(*int32)(unsafe.Add(a, uint32(f)+32))
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = c3
	if l2 != 0 {
		goto av
	}
	bC = aq
	bD = at
	bE = ar
	bF = as
	goto N
aa:
	c6 = m.G5
	if l2 == c6 {
		goto aw
	}
	aP = 51
	if l2 == 0 {
		k = aP
		goto b
	}
	c7 = m.G1
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+62243)
	a = m.M
	k = aP
	goto b
aw:
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if u == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 56383
		db = m.G11
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, aQ+61685, b+16)
		a = m.M
		k = 53
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
ax:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	r = m.Env.PyObject_VectorcallMethod(m, df, b+76, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto O
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	E = 53
	if r == aV {
		k = E
		goto b
	}
	dg = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[3])))
	y = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if y == 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+136))
	if aY != 0 {
		goto az
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		g = y
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	g = y
P:
	dk = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[4])))
	z = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if z == 0 {
		goto au
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto aA
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	a6 = a3
	A = z
aC:
	dm = m.G27
	if a6 == dm {
		goto aD
	}
	F = 0
	O = A
	bb = b + 80
	bc = -2147483648
aE:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	P = Fn2107(m, O, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if F == bd {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto Q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if P == bi {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto S
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aj = dn
aF:
	B = *(*int32)(unsafe.Add(a, uint32(aj)))
	if B == 0 {
		goto aG
	}
	do = m.G5
	if B != do {
		goto aH
	}
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bn != 0 {
		aj = bn
		goto aF
	}
	ak = 0
	l = ak
	n = ak
	o = ak
aI:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if dr != 0 {
		goto aJ
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq + 72201
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, bq+61685, b+32)
	a = m.M
	bC = l
	bD = n
	bE = g
	bF = o
	goto N
az:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, y, r, aW)
	a = m.M
	if a0 == 0 {
		k = E
		goto b
	}
	g = a0
	goto P
ay:
	di = m.G4
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetObject(m, dj, aX)
	a = m.M
	k = E
	goto b
aA:
	W = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, z, r, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a6 = dl
	A = W
	goto aC
aD:
	X = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto T
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	F = ai
	O = X
	bb = b + 76
	bc = 1
	goto aE
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo + 1
aM:
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bp + 1
aN:
	dp = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	l = al
	n = B
	o = dp
	goto aI
aJ:
	Q = 0
	dv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = m.Env.PyDict_Copy(m, dv)
	a = m.M
	if p == 0 {
		v = l
		C = 0
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bs == 0 {
		goto aO
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12537)
	a = m.M
	if dz != 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	an = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, am, br, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if an == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	c = an
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	if ap != dF {
		goto aR
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dG == 0 {
		goto aS
	}
	dH = m.G1
	dI = m.G6
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+4631)
	a = m.M
	e = -1
	goto a
aO:
	ao = m.Env.PyObject_Call(m, am, br, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao == 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	c = ao
	goto aQ
aP:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	dB = m.G1
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+50997)
	a = m.M
	v = l
	C = p
	w = n
	q = g
	x = o
	D = Q
	goto c
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if bz == 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == 0 {
		goto V
	}
	dM = m.T0[bA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	h = dM
	goto k
aS:
	dK = m.G5
	bv = Fn2133(m, c, dK, b+100)
	a = m.M
	if bv != 1 {
		e = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aT:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+40))
	if bx == 0 {
		G = c
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if by == 0 {
		G = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = by
	G = c
	goto e
V:
	dN = m.G45
	if ap != dN {
		goto W
	}
	dO = m.Env.PyGen_GetCode(m, c)
	a = m.M
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+25)))
	if dP&1 == 0 {
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bB {
		d = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
	d = c
	goto w
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[5])))
	Y = m.Env.PyObject_VectorcallMethod(m, dR, b+76, int32(-2147483647), int32(0))
	a = m.M
	if Y != 0 {
		h = Y
		goto k
	}
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_ExceptionMatches(m, dT)
	a = m.M
	if dU == 0 {
		h = Y
		goto k
	}
	dV = m.G1
	dW = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[5])))
	dY = m.Env.PyObject_HasAttr(m, c, dX)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, dW)
	a = m.M
	if dY != 0 {
		h = Y
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = m.G1
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, d1+48518, b+64)
	a = m.M
	e = -1
	goto a
at:
	d7 = m.Env.PyIter_Check(m, h)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d7 != 0 {
		goto aU
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = m.G1
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+122498, b+48)
	a = m.M
	av = -1
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		e = av
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		e = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = av
	goto a
aU:
	ed = m.G46
	ee = m.G1
	if au == ed {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	if au != ef {
		d = h
		goto w
	}
aV:
	eg = m.G1
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+62370)
	a = m.M
	aw = -1
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		e = aw
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aw
	goto a
M:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = b0
	goto a
ar:
	er = *(*int32)(unsafe.Add(a, uint32(bO)+112))
	bV = m.T0[er].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	if bV == 0 {
		goto aW
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(es)+40))
	if bW == 0 {
		G = d
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if bX == 0 {
		G = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bX
	G = d
	goto e
as:
	ep = m.G5
	bP = Fn2133(m, d, ep, b+100)
	a = m.M
	if bP != 1 {
		R = bP
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aX:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eq)+40))
	if bR == 0 {
		goto X
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if bS == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bS
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	R = 1
	goto L
aW:
	et = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eu = Fn2148(m, et, b+100)
	a = m.M
	if eu != 0 {
		goto aY
	}
	Z = 0
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		e = Z
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		e = Z
		goto a
	}
	b0 = Z
	goto M
aY:
	Z = -1
	goto aZ
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ay = ex
	H = l
	az = n
	s = g
	I = o
	goto s
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	goto f
an:
	eC = m.G1
	eD = m.Env.Py_EnterRecursiveCall(m, eC+12537)
	a = m.M
	if eD != 0 {
		goto Y
	}
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, s, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cg != 0 {
		J = cg
		goto I
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE != 0 {
		goto Y
	}
	eF = m.G1
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+50997)
	a = m.M
Y:
	J = 0
	goto I
ao:
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto j
am:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2095(m, eU)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	eV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2095(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	eW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2095(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn2226(m, l1, v, w, x)
	a = m.M
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		goto f
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = cu + 1
	goto f
ak:
	eP = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aA = eP
	goto al
ad:
	eZ = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	i = eZ
	goto ae
o:
	fd = m.Env.PyErr_GivenExceptionMatches(m, i, j)
	a = m.M
	aO = fd
	goto C
B:
	if cD&67108864 == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= aH {
		goto a0
	}
	aN = 0
Z:
	aO = aN
	goto C
g:
	cJ = T
	goto ai
ag:
	aG = i
a1:
	if aG == 0 {
		goto a2
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if cI != j {
		aG = cI
		goto a1
	}
	T = cE
	goto g
ah:
	aE = aD + 16
	aF = cF + -1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(aE)))
	cH = base.B2i32(cG == j)
	if cG == j {
		T = cH
		goto g
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF + -1
		goto a3
	}
	T = cH
	goto g
a2:
	e6 = m.G15
	T = base.B2i32(j == e6)
	goto g
a0:
	aI = j + 16
	cK = aH
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if i == e7 {
		goto a5
	}
	cL = cK + -1
	if cL != 0 {
		aI = aI + 4
		cK = cL
		goto a4
	}
	aJ = 0
a6:
	K = *(*int32)(unsafe.Add(a, uint32(j+16+aJ<<2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+84))
	if -1 < e9 {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if fa&64 == 0 {
		goto h
	}
	af = 1
	if i == K {
		U = af
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aK == 0 {
		goto a7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if cM < 1 {
		goto h
	}
	aL = aK + 16
	cN = cM
a8:
	fb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fb == K {
		U = af
		goto i
	}
	cO = cN + -1
	if cO == 0 {
		goto h
	}
	aL = aL + 4
	cN = cO
	goto a8
a5:
	aN = 1
	goto Z
i:
	aN = U
	goto Z
a9:
	U = 0
	goto i
h:
	cQ = aJ + 1
	if cQ != aH {
		aJ = cQ
		goto a6
	}
	goto a9
a7:
	aM = i
ba:
	if aM == 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cP != K {
		aM = cP
		goto ba
	}
	U = af
	goto i
bb:
	fc = m.G15
	if K == fc {
		U = af
		goto i
	}
	goto h
D:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto d
aj:
	m.Env.PyException_SetCause(m, L, V)
	a = m.M
	fg = m.G6
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetObject(m, fh, L)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto d
	}
	c0 = L
	goto D
}
func Fn2862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ak, b, x, y, g, al, s, t, z, A, B, am, C, an, e int32
	var D, E, F, G, H, I, J, K, L, N, l, O, n, ao, ap, aq int32
	var c, ar, P, as, Q, at, au, f, o, u, h, R, d, S, T, av int32
	var U, aw, ax, v, V, ay, az, aA, aB, w, W, X, Y, Z, aa, ab int32
	var i, j, ac, p, ad, ae, af, ag, q, aC, aD, aE, ah, ai, aj, k int32
	var aF int64
	_, _ = aq, aE
	r = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	x = 1
	if x < l2 {
		goto m
	}
	y = x
n:
	g = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if g == 0 {
		k = r
		goto c
	}
	al = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	if l2 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
o:
	A = 1
	if l2 < A {
		goto q
	}
	B = A
r:
	am = m.G1
	C = 0
	an = Fn2835(m, l3, l1+l2<<2, b+64, 0, b+76, B, s, am+52852, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < C {
		goto s
	}
	if 0 < l2 {
		c = e
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto t
	}
	E = l2
	F = D
u:
	if e == 0 {
		goto f
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto u
	}
	I = G
t:
	if uint32(l2+6) < 7 {
		c = e
		goto d
	}
	J = I + -1
v:
	if e == 0 {
		goto f
	}
	K = J + 8
	if K != 0 {
		J = K
		goto v
	}
	c = e
d:
	ar = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if Q == 0 {
		goto w
	}
	at = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = at
x:
	o = 0
	if f == o {
		i = o
		j = o
		goto b
	}
	u = 0
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == u {
		i = u
		j = u
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	d = m.Env.PyNumber_Add(m, h, g)
	a = m.M
	if d != 0 {
		goto z
	}
	i = 0
	j = h
b:
	Fn2690(m, f)
	a = m.M
	Fn2690(m, j)
	a = m.M
	Fn2690(m, i)
	a = m.M
	ac = m.G1
	Fn2709(m, ac+52798, 173, ac+4148)
	a = m.M
	p = o
A:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = p
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = p
c:
	m.G0 = b + 80
	return k
m:
	y = l2
	goto n
a:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = m.G1
	Fn2709(m, aj+52798, 167, aj+4148)
	a = m.M
	k = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 52852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122704
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+122245, b+32)
	a = m.M
	goto a
e:
	if l2 < 1 {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	c = l
	goto d
q:
	B = l2
	goto r
s:
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 52852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122704
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+122245, b)
	a = m.M
	goto a
w:
	au = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = au
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if U == 0 {
		goto C
	}
	aw = m.G1
	ax = m.Env.Py_EnterRecursiveCall(m, aw+12537)
	a = m.M
	if ax == 0 {
		goto D
	}
	i = d
	j = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	p = X
	goto A
C:
	w = 0
	W = m.Env.PyObject_Call(m, f, d, w)
	a = m.M
	if W == w {
		i = d
		j = w
		goto b
	}
	X = W
	goto j
D:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, f, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay != 0 {
		i = d
		j = v
		goto b
	}
	az = m.G1
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+50997)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, aC, cH, P, aD, af, aE, ag, aF, ah, cI, cJ, ai, aG, aj int32
	var aH, Q, cK, cL, cM, ak, cN, cO, aI, al, am, aJ, cP, aK, aL, an int32
	var v, w, cQ, cR, cS, cT, aM, d, g, aN, cU, aO, cV, aP, cW, cX int32
	var h, cY, cZ, c0, c1, aQ, aR, aS, c2, aT, c3, aU, c4, c5, n, A int32
	var aV, aW, aX, aY, c6, aZ, c7, a0, c8, c9, j, da, db, dc, dd, a1 int32
	var a2, a3, a4, de, a5, df, a6, dg, dh, o, a7, a8, a9, di, ba, dj int32
	var dk, dl, dm, B, ao, bb, bc, dn, bd, do, dp, dq, dr, ds, be, dt int32
	var bf, du, C, bg, dv, bh, dw, bi, R, dx, dy, dz, bj, bk, x, dA int32
	var dB, y, bl, bm, ap, dC, dD, D, bn, bo, S, bp, bq, br, bs, dE int32
	var bt, dF, bu, dG, dH, i, bv, bw, bx, dI, dJ, c, by, bz, bA, bB int32
	var dK, dL, dM, dN, bC, bD, dO, T, dP, dQ, dR, bE, z, dS, bF, bG int32
	var dT, bH, aq, bI, bJ, dU, dV, dW, dX, E, ar, bK, bL, dY, bM, bN int32
	var bO, F, as, bP, bQ, U, dZ, bR, bS, bT, d0, d1, d2, at, d3, d4 int32
	var bU, bV, d5, G, au, bW, bX, k, bY, d6, bZ, d7, b0, d8, d9, l int32
	var V, ea, b1, eb, b2, ec, ed, p, ee, ef, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, q, r, s, cc, cd, av, eg, eh, H, aw, ce, cf, ax int32
	var ei, ej, I, cg, ch, ay, ci, cj, ck, az, aA, cl, J, cm, cn, co int32
	var cp, W, X, Y, e, f, Z, cq, cr, cs, aB, K, L, ct, cu, t int32
	var u, cv, cw, aa, cx, cy, ab, cz, cA, N, ac, ek, el, em, ad, cB int32
	var cC, ae, cD, cE, cF, O int32
	var en int64
	_, _ = cM, em
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	en = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	if l3 == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto w
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto x
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 63183
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 27185
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Q+122245, b)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cF = m.G1
	Fn2709(m, cF+63128, 409, cF+4148)
	a = m.M
	O = 0
h:
	m.G0 = b + 96
	return O
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 63183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27185
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ac+122245, b+32)
	a = m.M
	goto f
X:
	N = v + 2
	goto d
Y:
	N = v + 3
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	cU = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[10])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aP == aN {
		goto Z
	}
	cW = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	h = cW
aa:
	if h != 0 {
		goto ab
	}
	e = 0
	f = 411
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Z == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	cs = m.G1
	Fn2709(m, cs+63128, f, cs+4148)
	a = m.M
	aB = 0
	if h == aB {
		t = aB
		u = e
		goto p
	}
	K = aB
	L = e
y:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		t = K
		u = L
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		t = K
		u = L
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = K
	u = L
p:
	if u == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		O = t
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		O = t
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		O = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = t
	goto h
z:
	aI = (2 - l2) & 3
	if aI == 0 {
		an = l2
		goto ac
	}
	al = l2
	am = b + 56 + l2<<2
	aJ = aI
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if cP == 0 {
		N = al
		goto d
	}
	aK = al + 1
	aL = aJ + -1
	if aL != 0 {
		al = aK
		am = am + 4
		aJ = aL
		goto ad
	}
	an = aK
ac:
	if uint32(l2+1) < 3 {
		goto i
	}
	v = an
	w = b + 56 + an<<2
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cQ == 0 {
		N = v
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cR != 0 {
		goto af
	}
	N = v + 1
	goto d
U:
	ak = 0
	cN = m.G1
	cO = Fn2835(m, l3, aD, b+64, ak, b+56, l2, P, cN+63183, ak)
	a = m.M
	if cO < ak {
		goto f
	}
	goto z
w:
	if l2 != 2 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto i
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = 0
	cI = m.G1
	cJ = Fn2835(m, l3, aD, b+64, ah, b+56, l2, P, cI+63183, ah)
	a = m.M
	if cJ < ah {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto z
V:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto x
af:
	cS = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cS == 0 {
		goto X
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cT == 0 {
		goto Y
	}
	aM = v + 4
	if aM != 2 {
		v = aM
		w = w + 16
		goto ae
	}
	goto i
Z:
	cX = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	h = cX
	goto aa
ab:
	cY = m.G22
	if d == cY {
		goto A
	}
	cZ = m.G21
	if d == cZ {
		goto A
	}
	c0 = m.G5
	if d != c0 {
		goto ak
	}
A:
	c1 = m.G22
	aS = base.B2i32(d == c1)
al:
	if aS == 0 {
		goto c
	}
	c2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[11])))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if aU == 0 {
		goto am
	}
	c4 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	n = c4
an:
	A = 412
	if n != 0 {
		goto ao
	}
	e = 0
	f = A
	goto a
ak:
	aQ = 0
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aQ <= aR {
		aS = aR
		goto al
	}
	e = aQ
	f = 412
	goto a
j:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	e = W
	f = Y
	goto a
s:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		e = aV
		f = A
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	co = 0
	cp = 412
	if cn != 0 {
		e = co
		f = cp
		goto a
	}
	W = co
	X = J
	Y = cp
	goto j
t:
	cl = m.G1
	Fn2709(m, cl+63128, aA, cl+4148)
	a = m.M
	K = 0
	L = az
	goto y
B:
	az = c
	aA = 416
	goto t
C:
	av = 416
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[12])))
	H = Fn2919(m, b+92, eh)
	a = m.M
	if H == 0 {
		e = c
		f = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ei = m.G17
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	I = Fn2720(m, ej, b+68, -2147483647, ax)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto E
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if I == 0 {
		e = c
		f = av
		goto a
	}
	ay = 0
	Fn2757(m, I, ay, ay, ay)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		e = c
		f = av
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	ck = 416
	if cj == 0 {
		W = c
		X = I
		Y = ck
		goto j
	}
	e = c
	f = ck
	goto a
e:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		e = q
		f = s
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd == 0 {
		W = q
		X = r
		Y = s
		goto j
	}
	e = q
	f = s
	goto a
k:
	dE = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[13])))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bu == 0 {
		goto ap
	}
	dG = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	i = dG
aq:
	bv = 414
	if i != 0 {
		goto ar
	}
	e = 0
	f = bv
	goto a
c:
	dw = m.G1
	bi = 413
	R = m.Env.PyObject_Repr(m, d)
	a = m.M
	if R != 0 {
		goto as
	}
	e = 0
	f = bi
	goto a
am:
	c5 = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	n = c5
	goto an
ao:
	aV = 0
	aW = m.Env.PySequence_Contains(m, d, n)
	a = m.M
	if !(aV <= aW) {
		J = n
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if aW == 1 {
		goto c
	}
	c6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[14])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a0 == 0 {
		goto at
	}
	c8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	j = c8
au:
	if j != 0 {
		goto av
	}
	e = 0
	f = A
	goto a
at:
	c9 = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	j = c9
	goto au
av:
	da = m.G22
	if j == da {
		goto G
	}
	db = m.G21
	if j == db {
		goto G
	}
	dc = m.G5
	if j != dc {
		goto aw
	}
G:
	dd = m.G22
	a2 = base.B2i32(j == dd)
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	de = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[14])))
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a6 == 0 {
		goto ay
	}
	dg = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	o = dg
az:
	if o != 0 {
		goto aA
	}
	e = 0
	f = A
	goto a
aw:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ax
	}
	J = j
	goto s
I:
	di = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[15])))
	if d == ba {
		goto c
	}
	dj = m.G5
	if d == dj {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G26
	if dk != dl {
		goto aB
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm != 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = B & 32
	bb = int32(uint32(B)>>2) & 7
	if bb == 1 {
		goto aC
	}
	if bb != 2 {
		goto aD
	}
	if ao == 0 {
		goto aE
	}
	if B&64 != 0 {
		goto aF
	}
	bc = 28
aG:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(d+bc))))
	C = dn
l:
	if C == 46 {
		goto c
	}
	goto k
ay:
	dh = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	o = dh
	goto az
aA:
	a7 = m.Env.PySequence_Contains(m, d, o)
	a = m.M
	if !(0 <= a7) {
		J = o
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if a7 == 1 {
		goto c
	}
	goto I
aB:
	bg = 0
	dv = m.Env.PyObject_RichCompare(m, d, ba, int32(2))
	a = m.M
	bh = Fn2843(m, dv)
	a = m.M
	if bh < bg {
		e = bg
		f = A
		goto a
	}
	if bh == 0 {
		goto k
	}
	goto c
aD:
	if ao == 0 {
		goto aH
	}
	if B&64 != 0 {
		goto aI
	}
	be = 28
aJ:
	bf = d + be
aK:
	du = *(*int32)(unsafe.Add(a, uint32(bf)))
	C = du
	goto l
aE:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	C = ds
	goto l
aC:
	if ao == 0 {
		goto aL
	}
	if B&64 != 0 {
		goto aM
	}
	bd = 28
aN:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d+bd))))
	C = do
	goto l
aF:
	bc = 20
	goto aG
aL:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	C = dq
	goto l
aM:
	bd = 20
	goto aN
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = dt
	goto aK
aI:
	be = 20
	goto aJ
as:
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[16])))
	dy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dz = m.G26
	if dy == dz {
		x = R
		goto aO
	}
	bj = 0
	bk = Fn2859(m, R, dx)
	a = m.M
	if bk == bj {
		e = bj
		f = bi
		goto a
	}
	x = bk
aO:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[17])))
	y = m.Env.PyUnicode_Concat(m, dB, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y == 0 {
		q = 0
		r = x
		s = 413
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	dC = m.G17
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	D = Fn2720(m, dD, b+68, -2147483647, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if D == 0 {
		az = ap
		aA = 413
		goto t
	}
	S = 0
	Fn2757(m, D, S, S, S)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(bp <= 1073741823) {
		e = S
		f = 413
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	br = 0
	bs = 413
	if bq != 0 {
		e = br
		f = bs
		goto a
	}
	W = br
	X = D
	Y = bs
	goto j
ap:
	dH = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	i = dH
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
aP:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if c == 0 {
		e = 0
		f = bv
		goto a
	}
	dK = m.G22
	if c == dK {
		goto O
	}
	dL = m.G21
	if c == dL {
		goto O
	}
	dM = m.G5
	if c != dM {
		goto aQ
	}
O:
	dN = m.G22
	bD = base.B2i32(c == dN)
aR:
	if bD != 0 {
		goto aS
	}
	dO = m.G1
	T = m.Env.PyObject_Repr(m, g)
	a = m.M
	if T != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto B
aQ:
	bC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bC {
		bD = bC
		goto aR
	}
	e = c
	f = 415
	goto a
aS:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G28
	if z != dS {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bF == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bG + 1
aV:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = dT + bF<<2 + -4
	aq = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = d
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bY + 1
aW:
	d6 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[19])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if b0 == 0 {
		goto aX
	}
	d8 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, g, bZ)
	a = m.M
	l = d8
aY:
	V = 418
	if l == 0 {
		q = c
		r = g
		s = V
		goto e
	}
	ea = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[20])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b2 == 0 {
		goto aZ
	}
	ec = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, g, b1)
	a = m.M
	p = ec
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	b3 = m.Env.PyObject_VectorcallMethod(m, ef, b+64, int32(-2147483644), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if b3 != 0 {
		K = b3
		L = c
		goto y
	}
	az = c
	aA = 418
	goto t
aT:
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[16])))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dR = m.G26
	if dQ == dR {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
		goto C
	}
	bE = Fn2859(m, T, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	if bE == 0 {
		goto B
	}
	goto C
b:
	if 0 <= k {
		goto u
	}
	e = c
	f = 417
	goto a
m:
	G = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if G != 0 {
		goto a2
	}
	e = c
	f = 417
	goto a
aU:
	dU = m.G9
	if z != dU {
		goto a3
	}
	dV = m.G9
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	E = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if E != 0 {
		goto a4
	}
	e = c
	f = 417
	goto a
a3:
	dY = *(*int32)(unsafe.Add(a, uint32(z)+84))
	bM = dY & 96
	if bM == 32 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bN == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if bO == 0 {
		goto v
	}
	F = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if F != 0 {
		goto a5
	}
	e = c
	f = 417
	goto a
a4:
	ar = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, c, E, d)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		k = ar
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		k = ar
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = ar
	goto b
v:
	U = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if U == 0 {
		goto S
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dZ == 0 {
		goto S
	}
	bR = -1
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if bS == 0 {
		at = bR
		goto T
	}
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bT < 0 {
		goto a6
	}
	at = bT + -1
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, c, at, d)
	a = m.M
	k = d4
	goto b
a5:
	as = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, F, d)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		k = as
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		k = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = as
	goto b
S:
	if bM != 32 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bU == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV == 0 {
		goto m
	}
	d5 = Fn2918(m, c, bV, -1, d)
	a = m.M
	k = d5
	goto b
a6:
	d0 = m.G34
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_ExceptionMatches(m, d1)
	a = m.M
	if d2 == 0 {
		e = c
		f = 417
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	at = bR
	goto T
a2:
	au = m.Env.PyObject_SetItem(m, c, G, d)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		k = au
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		k = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = au
	goto b
aX:
	d9 = m.Env.PyObject_GetAttr(m, g, bZ)
	a = m.M
	l = d9
	goto aY
aZ:
	ed = m.Env.PyObject_GetAttr(m, g, b1)
	a = m.M
	p = ed
	goto a0
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		q = c
		r = g
		s = V
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		q = c
		r = g
		s = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = c
	r = g
	s = V
	goto e
}
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, dk, b, dl, aG, aH, bc, aI, dm, dn, p, ao, do, dp, dq, ap int32
	var bd, c, aq, dr, ds, i, dt, aJ, be, du, dv, E, bf, aK, dw, dx int32
	var q, bg, dy, dz, ar, bh, bi, bj, bk, as, at, dA, dB, dC, bl, bm int32
	var bn, bo, bp, r, dD, dE, j, bq, br, dF, dG, dH, dI, bs, bt, N int32
	var bu, bv, bw, bx, au, dJ, dK, av, dL, dM, O, F, by, bz, dN, bA int32
	var dO, bB, dP, dQ, d, bC, bD, dR, aw, f, dS, bE, aL, dT, dU, dV int32
	var dW, P, aM, bF, bG, dX, bH, dY, dZ, d0, d1, d2, bI, d3, bJ, d4 int32
	var Q, bK, d5, bL, R, bM, bN, d6, d7, G, bO, aN, d8, d9, s, bP int32
	var bQ, bR, bS, bT, ea, eb, ec, ed, ee, ef, eg, ax, bU, bV, eh, ei int32
	var ej, ek, bW, bX, bY, el, aO, bZ, em, en, aP, b0, aQ, eo, ep, b1 int32
	var b2, b3, eq, aR, b4, er, es, ay, et, eu, b5, b6, b7, b8, b9, g int32
	var h, ca, ev, ew, H, ex, ey, e, S, cb, cc, cd, ce, ez, aS, eA int32
	var T, cf, cg, eB, eC, eD, ch, k, eE, ci, eF, cj, eG, eH, l, ck int32
	var cl, cm, eI, eJ, aT, aU, cn, co, cp, cq, I, U, cr, cs, ct, V int32
	var cu, cv, cw, cx, eK, eL, W, X, cy, cz, aV, aW, cA, cB, n, az int32
	var aA, t, cC, J, cD, cE, cF, cG, cH, cI, aB, cJ, cK, aX, aY, Y int32
	var aC, Z, aa, ab, ac, ad, cL, cM, cN, cO, cP, aD, cQ, cR, cS, ae int32
	var af, ag, ah, cT, cU, cV, aE, cW, cX, cY, cZ, c0, c1, aZ, a0, a1 int32
	var a2, a3, ai, aj, ak, al, am, c2, a4, a5, c3, K, L, a6, u, v int32
	var w, x, y, c4, a7, a8, a9, ba, z, A, B, C, D, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, o, aF, dh, di, dj, an int32
	var eM int64
	_, _, _ = dq, dC, ee
	bb = 0
	dk = m.G0
	b = dk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	dl = m.G1
	eM = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == bb {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 52734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 122704
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, at+122245, b+16)
	a = m.M
b:
	dj = m.G1
	Fn2709(m, dj+52697, 522, dj+4148)
	a = m.M
	an = 0
g:
	m.G0 = b + 96
	return an
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		an = o
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dh {
		an = o
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = di
	if di != 0 {
		an = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	an = o
	goto g
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if E == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		o = z
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < df {
		o = z
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dg
	if dg != 0 {
		o = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = z
	goto d
o:
	z = 0
	A = a7
	B = a8
	C = a9
	D = ba
	goto h
a:
	c4 = m.G1
	Fn2709(m, c4+52697, y, c4+4148)
	a = m.M
	a7 = u
	a8 = v
	a9 = w
	ba = x
	goto o
c:
	a6 = 0
	u = a6
	v = a6
	w = K
	x = a6
	y = L
	goto a
p:
	c3 = 0
	u = d
	v = a4
	w = c3
	x = c3
	y = a5
	goto a
e:
	c2 = m.G1
	Fn2709(m, c2+52697, ak, c2+4148)
	a = m.M
	a7 = ai
	a8 = aj
	a9 = al
	ba = am
	goto o
q:
	ai = aZ
	aj = a3
	ak = a0
	al = a1
	am = a2
	goto e
A:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aZ = cX
	a0 = cY
	a1 = cZ
	a2 = c0
	a3 = c1
	goto q
r:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cT <= 1073741823 {
		goto ae
	}
	cU = 0
	ai = af
	aj = cU
	ak = ag
	al = cU
	am = ah
	goto e
B:
	ae = s
	af = d
	ag = 535
	ah = G
	goto r
C:
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		goto D
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	cS = m.G1
	Fn2709(m, cS+52697, cP, cS+4148)
	a = m.M
	a7 = d
	a8 = g
	a9 = e
	ba = h
	goto o
E:
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cL {
		goto F
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cM
	if cM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	if Y == 0 {
		aZ = Z
		a0 = aa
		a1 = ab
		a2 = ac
		a3 = ad
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		aZ = Z
		a0 = aa
		a1 = ab
		a2 = ac
		a3 = ad
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		ai = Z
		aj = ad
		ak = aa
		al = ab
		am = ac
		goto e
	}
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	goto A
G:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bv != 0 {
		goto af
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dK
	av = 529
	dL = m.G17
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	O = Fn2720(m, dM, b+84, -2147483647, au)
	a = m.M
	if O == au {
		K = au
		L = av
		goto c
	}
	F = 0
	Fn2757(m, O, F, F, F)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		K = F
		L = av
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		K = F
		L = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	K = F
	L = av
	goto c
ag:
	bu = m.G1
	Fn2709(m, bu+52697, 524, bu+4148)
	a = m.M
	o = aq
	goto d
ah:
	N = 0
	Y = N
	aC = i
	Z = N
	aa = 527
	ab = N
	ac = N
	ad = N
	goto E
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
I:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aj:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dE, b+80, int32(-2147483647), r)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if j != 0 {
		goto ak
	}
	K = r
	L = 528
	goto c
al:
	if p == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	aq = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[22])))
	i = Fn2704(m, ds, aq, aq)
	a = m.M
	if i == aq {
		goto ag
	}
	dt = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[23])))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		E = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[23])))
	E = dv
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	aK = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[26])))
	if q == 0 {
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ao:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[29])))
	ar = m.Env.PyObject_VectorcallMethod(m, dz, b+80, int32(-2147483645), q)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	if ar != 0 {
		goto ai
	}
	as = 0
	ai = as
	aj = as
	ak = 527
	al = as
	am = as
	goto e
x:
	if l2 != 1 {
		goto ad
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	c = ap
	goto s
y:
	aI = 0
	dm = m.G1
	dn = Fn2835(m, l3, l1+l2<<2, b+80, aI, b+76, l2, aG, dm+52734, aI)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dn < aI {
		goto al
	}
	if l2 != 0 {
		c = p
		goto s
	}
	if p != 0 {
		c = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 52734
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 122704
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ao+122245, b+48)
	a = m.M
	goto b
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bc + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto y
ak:
	dF = m.G22
	if j == dF {
		goto M
	}
	dG = m.G21
	if j == dG {
		goto M
	}
	dH = m.G5
	if j != dH {
		goto ar
	}
M:
	dI = m.G22
	bv = base.B2i32(j == dI)
	goto G
ar:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bs <= bt {
		bv = bt
		goto G
	}
	ae = j
	af = bs
	ag = 528
	ah = 0
	goto r
af:
	dN = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[19])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bB == 0 {
		goto as
	}
	dP = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	d = dP
at:
	if d != 0 {
		goto au
	}
	K = r
	L = 531
	goto c
as:
	dQ = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	d = dQ
	goto at
au:
	bC = 532
	bD = 0
	dR = m.Env.PyObject_Size(m, d)
	a = m.M
	switch dR + 1 {
	case 0:
		u = d
		v = bD
		w = r
		x = bD
		y = bC
		goto a
	default:
	case 3:
		goto av
	}
aw:
	eh = m.G22
	if d == eh {
		goto N
	}
	ei = m.G21
	if d == ei {
		goto N
	}
	ej = m.G5
	if d != ej {
		goto ax
	}
N:
	ek = m.G22
	bY = base.B2i32(d == ek)
ay:
	if bY == 0 {
		goto az
	}
	el = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[30])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bZ {
		aP = aO
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ + 1
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[30])))
	aP = en
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
aB:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	b1 = m.Env.PyObject_VectorcallMethod(m, ep, b+80, int32(-2147483647), aQ)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if b1 == 0 {
		goto aC
	}
	g = b1
	h = aP
f:
	ca = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[33])))
	H = Fn2704(m, ew, b+80, 1)
	a = m.M
	if H != 0 {
		goto aD
	}
	u = d
	v = g
	w = r
	x = h
	y = 544
	goto a
P:
	u = d
	v = b7
	w = 0
	x = b8
	y = b9
	goto a
av:
	aw = 0
	f = Fn2852(m, d, 1, aw)
	a = m.M
	if f == aw {
		a4 = aw
		a5 = bC
		goto p
	}
	dS = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[34])))
	if f == bE {
		goto Q
	}
	aL = 0
	dT = m.G5
	if f == dT {
		R = aL
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G26
	if dU != dV {
		goto aE
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dW != 1 {
		R = aL
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = P & 32
	bF = int32(uint32(P)>>2) & 7
	if bF == 1 {
		goto aF
	}
	if bF != 2 {
		goto aG
	}
	if aM == 0 {
		goto aH
	}
	if P&64 != 0 {
		goto aI
	}
	bG = 28
aJ:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(f+bG))))
	Q = dX
j:
	if Q == 58 {
		goto Q
	}
	R = aL
i:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if R == 0 {
		goto aw
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[35])))
	G = m.Env.PyNumber_Add(m, d7, d)
	a = m.M
	if G != 0 {
		goto aK
	}
	a4 = aw
	a5 = 534
	goto p
Q:
	R = 1
	goto i
aE:
	bK = 0
	d5 = m.Env.PyObject_RichCompare(m, f, bE, int32(2))
	a = m.M
	bL = Fn2843(m, d5)
	a = m.M
	if bK <= bL {
		R = bL
		goto i
	}
	ae = f
	af = d
	ag = 532
	ah = bK
	goto r
aG:
	if aM == 0 {
		goto aL
	}
	if P&64 != 0 {
		goto aM
	}
	bI = 28
aN:
	bJ = f + bI
aO:
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Q = d4
	goto j
aH:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	Q = d2
	goto j
aF:
	if aM == 0 {
		goto aP
	}
	if P&64 != 0 {
		goto aQ
	}
	bH = 28
aR:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+bH))))
	Q = dY
	goto j
aI:
	bG = 20
	goto aJ
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	Q = d0
	goto j
aQ:
	bH = 20
	goto aR
aL:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bJ = d3
	goto aO
aM:
	bI = 20
	goto aN
aK:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aS:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, d9, b+80, int32(-2147483647), aN)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if s == 0 {
		b7 = aN
		b8 = G
		b9 = 535
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bS == 0 {
		goto aT
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 0 {
		goto aU
	}
aT:
	ea = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	eb = m.G1
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+64768, b)
	a = m.M
	goto B
aU:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[36])))
	ax = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, s, eg)
	a = m.M
	if ax == 0 {
		goto B
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		g = ax
		h = G
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		g = ax
		h = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = ax
	h = G
	goto f
ax:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bW <= bX {
		bY = bX
		goto ay
	}
	a4 = bW
	a5 = 536
	goto p
aC:
	b7 = aQ
	b8 = aP
	b9 = 539
	goto P
az:
	eq = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[37])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b4 {
		ay = aR
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b4 + 1
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[37])))
	ay = es
aV:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = m.G26
	if et != eu {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aX:
	g = c
	h = ay
	goto f
aW:
	b6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b6 != 0 {
		g = b6
		h = ay
		goto f
	}
	u = d
	v = 0
	w = r
	x = ay
	y = 543
	goto a
aD:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[32])))
	e = Fn2706(m, H, ey)
	a = m.M
	if e == 0 {
		cP = 544
		aD = H
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	if S == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aY:
	ce = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[38])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[39])))
	eA = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aS, eA)
	a = m.M
	if T == 0 {
		goto aZ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		k = T
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf + 1
	k = T
U:
	eE = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[40])))
	eF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cj == 0 {
		goto a0
	}
	eG = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	l = eG
a1:
	ck = 545
	if l == 0 {
		aX = k
		aY = ck
		goto V
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	eI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eJ = m.G27
	if eI == eJ {
		goto a2
	}
	I = 0
	U = l
	cr = b + 84
	cs = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	ct = 0
	V = Fn2720(m, U, cr, cs, ct)
	a = m.M
	if I == ct {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	if V != 0 {
		goto a4
	}
	aX = 0
	aY = ck
V:
	Y = aX
	aC = e
	Z = d
	aa = aY
	ab = e
	ac = h
	ad = g
	goto E
Y:
	aX = 0
	aY = 545
	goto V
aZ:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a5
	}
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cg, eC)
	a = m.M
	if eD == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	ch = Fn2728(m, aS)
	a = m.M
	if ch == 0 {
		goto Y
	}
	k = ch
	goto U
a0:
	eH = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	l = eH
	goto a1
a2:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cn + 1
a6:
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = co + 1
a7:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	I = aU
	U = aT
	cr = b + 80
	cs = 2
	goto a3
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = m.G27
	if eK == eL {
		goto a8
	}
	n = 0
	az = b + 84
	aA = -2147483647
	t = e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	cC = 0
	J = Fn2720(m, t, az, aA, cC)
	a = m.M
	if n == cC {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if J != 0 {
		goto a9
	}
	u = d
	v = g
	w = e
	x = h
	y = 545
	goto a
a8:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cz + 1
bb:
	aV = 2
	aW = b + 80
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		n = X
		az = aW
		aA = aV
		t = W
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		n = X
		az = aW
		aA = aV
		t = W
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = X
	az = aW
	aA = aV
	t = W
	goto v
a9:
	aB = Fn2899(m, h, J)
	a = m.M
	if aB == 0 {
		cP = 545
		aD = J
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cJ {
		z = aB
		A = d
		B = g
		C = e
		D = h
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cK
	if cK != 0 {
		z = aB
		A = d
		B = g
		C = e
		D = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = aB
	A = d
	B = g
	C = e
	D = h
	goto h
ae:
	cV = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	aE = 0
	if cV != 0 {
		ai = af
		aj = aE
		ak = ag
		al = aE
		am = ah
		goto e
	}
	cW = ae
	cX = af
	cY = ag
	cZ = aE
	c0 = ah
	c1 = aE
	goto A
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dk, b, a6, aH, aI, a7, aJ, a8, aK, dl, dm, a9, dn, ba, do int32
	var bb, al, dp, aL, dq, aM, bc, aN, bd, dr, be, ds, bf, am, dt, du int32
	var dv, n, k, bg, c, bh, aO, dw, dx, dy, bi, dz, dA, bj, bk, bl int32
	var bm, bn, bo, d, dB, dC, bp, dD, bq, dE, dF, v, dG, br, dH, aP int32
	var dI, X, bs, bt, dJ, dK, dL, dM, dN, bu, z, bv, bw, bx, by, dO int32
	var dP, A, bz, dQ, bA, dR, bB, dS, e, dT, bC, dU, bD, dV, dW, g int32
	var dX, dY, dZ, d0, bE, bF, bG, bH, bI, bJ, d1, d2, bK, bL, d3, aQ int32
	var bM, d4, d5, f, d6, bN, d7, bO, d8, d9, h, bP, ea, eb, ec, ed int32
	var bQ, bR, bS, bT, bU, ee, ef, bV, bW, bX, eg, aR, bY, eh, ei, aS int32
	var ej, bZ, aT, b0, l, b1, ek, aU, el, Y, b2, b3, em, en, eo, b4 int32
	var i, ep, b5, eq, b6, er, es, o, b7, b8, et, b9, eu, ca, ev, ew int32
	var w, cb, cc, ex, ey, aV, aW, cd, ce, cf, cg, x, ch, B, ci, ez int32
	var eA, y, cj, j, ck, cl, cm, cn, co, cp, cq, cr, aX, cs, ct, cu int32
	var an, ao, ap, aq, ar, as, cv, eB, eC, p, cw, cx, cy, eD, eE, aY int32
	var aZ, cz, cA, cB, cC, C, Z, cD, cE, cF, aa, cG, cH, cI, cJ, cK int32
	var cL, eF, eG, eH, ab, cM, cN, a0, at, au, av, aw, ax, ay, az, cO int32
	var cP, ac, ad, ae, af, ag, ah, cQ, D, E, F, ai, G, H, I, cR int32
	var cS, cT, cU, q, r, s, t, u, cV, cW, J, K, L, N, a1, a2 int32
	var a3, a4, O, P, Q, R, S, cX, T, U, aj, V, W, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, aA, c6, c7, aB, c8, c9, aC, da, db, dc, aD int32
	var eI, eJ, eK, aE, dd, de, aF, df, dg, aG, dh, di, dj, ak int32
	var eL, eM int64
	_, _ = dv, eK
	a5 = 0
	dk = m.G0
	b = dk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a6 = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == a5 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto j
	}
	if aH == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 53850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27185
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, am+122245, b)
	a = m.M
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < df {
		goto k
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dg
	if dg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	dj = m.G1
	Fn2709(m, dj+53794, 547, dj+4148)
	a = m.M
	ak = 0
e:
	m.G0 = b + 96
	return ak
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dd {
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = de
	if de != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 53850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 27185
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aD+122245, b+32)
	a = m.M
	goto j
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ae:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh + 1
af:
	aO = 0
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[7])))
	dy = m.Env.PyObject_HasAttrWithError(m, k, dx)
	a = m.M
	switch dy + 1 {
	case 0:
		O = k
		P = aO
		Q = n
		R = 552
		S = aO
		goto b
	case 1:
		goto ag
	default:
		d = k
	}
ah:
	dB = m.G5
	if n != dB {
		e = n
		goto g
	}
	dC = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[10])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bq == 0 {
		goto ai
	}
	dE = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	v = dE
aj:
	dG = m.G5
	if v != 0 {
		goto ak
	}
	a1 = d
	a2 = 0
	a3 = dG
	a4 = 555
A:
	O = a1
	P = a2
	Q = a3
	R = a4
	S = 0
b:
	cX = m.G1
	Fn2709(m, cX+53794, R, cX+4148)
	a = m.M
	T = O
	U = P
	aj = Q
	V = aO
	W = S
B:
	if W == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	if U == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aA == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aB == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		ak = V
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		ak = V
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		ak = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ak = V
	goto e
w:
	if l2 != 2 {
		goto ad
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bc {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	dr = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < be {
		goto an
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = be + 1
an:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	n = bf
	goto f
x:
	aK = 0
	dl = m.G1
	dm = Fn2835(m, l3, l1+l2<<2, b+80, aK, b+64, l2, aH, dl+53850, aK)
	a = m.M
	if dm < aK {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 != 0 {
		al = a9
		goto ao
	}
	dn = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ba {
		goto ap
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = ba + 1
ap:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	al = bb
ao:
	if 1 < uint32(l2) {
		n = al
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dp == 0 {
		dc = l2
		goto z
	}
	aL = l2 + 1
	if aL == 2 {
		n = al
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if dq == 0 {
		dc = aL
		goto z
	}
	n = al
	goto f
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a8 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a8 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	goto x
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	goto y
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bj = 0
	bk = m.Env.PyObject_VectorcallMethod(m, dA, b+80, int32(-2147483646), bj)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if bk == 0 {
		a1 = k
		a2 = bj
		a3 = n
		a4 = 553
		goto A
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	d = bk
	goto ah
a:
	O = J
	P = 0
	Q = K
	R = L
	S = N
	goto b
c:
	if u == 0 {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	J = q
	K = r
	L = s
	N = t
	goto a
r:
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	if D == 0 {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = E
	r = F
	s = G
	t = H
	u = I
	goto c
h:
	cQ = 0
	if ae == cQ {
		q = ac
		r = ad
		s = af
		t = ag
		u = ah
		goto c
	}
	D = cQ
	E = ac
	F = ad
	ai = ae
	G = af
	H = ag
	I = ah
	goto r
G:
	cO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cO {
		ac = au
		ad = av
		ae = aw
		af = ax
		ag = ay
		ah = az
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cP
	if cP != 0 {
		ac = au
		ad = av
		ae = aw
		af = ax
		ag = ay
		ah = az
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = au
	ad = av
	ae = aw
	af = ax
	ag = ay
	ah = az
	goto h
H:
	a0 = 0
	at = v
	au = d
	av = cN
	aw = a0
	ax = 555
	ay = a0
	az = a0
	goto G
g:
	dT = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[43])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bD == 0 {
		goto at
	}
	dV = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	g = dV
au:
	if g == 0 {
		goto I
	}
	dX = m.G22
	if g == dX {
		goto J
	}
	dY = m.G21
	if g == dY {
		goto J
	}
	dZ = m.G5
	if g != dZ {
		goto av
	}
J:
	d0 = m.G22
	bH = base.B2i32(g == d0)
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if bH == 0 {
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G26
	if d1 != d2 {
		goto ay
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
	f = c
i:
	d6 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[43])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bO == 0 {
		goto az
	}
	d8 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	h = d8
aA:
	bP = 560
	if h == 0 {
		J = d
		K = e
		L = bP
		N = f
		goto a
	}
	ea = m.G22
	if h == ea {
		goto L
	}
	eb = m.G21
	if h == eb {
		goto L
	}
	ec = m.G5
	if h != ec {
		goto aB
	}
L:
	ed = m.G22
	bS = base.B2i32(h == ed)
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if bS == 0 {
		goto aD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = m.G26
	if ee != ef {
		goto aE
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		l = d
		goto aF
	}
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	bZ = d
	aT = bW
aG:
	if 1073741823 < aT {
		goto N
	}
	b0 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	l = bZ
aF:
	b1 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[38])))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[44])))
	el = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aU, el)
	a = m.M
	if Y == 0 {
		goto aH
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		i = Y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2 + 1
	i = Y
O:
	ep = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[10])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b6 == 0 {
		goto aI
	}
	er = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	o = er
aJ:
	b7 = 561
	if o != 0 {
		goto aK
	}
	b8 = 0
	D = b8
	E = l
	F = e
	ai = i
	G = b7
	H = f
	I = b8
	goto r
ai:
	dF = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	v = dF
	goto aj
ak:
	br = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[38])))
	aP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[45])))
	dI = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aP, dI)
	a = m.M
	if X == 0 {
		goto aL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		z = X
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
	z = X
P:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto Q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	dO = m.G21
	dP = m.G22
	if v == z {
		goto aM
	}
	A = dO
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bz + 1
aO:
	dQ = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bA {
		e = A
		goto g
	}
	dR = m.G5
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = bB
	if bB != 0 {
		e = A
		goto g
	}
	dS = m.G5
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	e = A
	goto g
aL:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aP
	}
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.G5
	dM = m.Env.PyErr_GivenExceptionMatches(m, bt, dK)
	a = m.M
	if dM == 0 {
		cN = dL
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	dN = m.G5
	bu = Fn2728(m, aP)
	a = m.M
	if bu == 0 {
		cN = dN
		goto H
	}
	z = bu
	goto P
aM:
	A = dP
	goto aN
at:
	dW = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	g = dW
	goto au
I:
	a1 = d
	a2 = 0
	a3 = e
	a4 = 559
	goto A
S:
	O = l
	P = 0
	Q = e
	R = 561
	S = f
	goto b
aQ:
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	p = m.Env.PyObject_VectorcallMethod(m, eC, b+80, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto T
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	cy = 562
	if p == 0 {
		O = l
		P = j
		Q = e
		R = cy
		S = f
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eE = m.G27
	if eD == eE {
		goto aS
	}
	C = 0
	Z = p
	cD = b + 84
	cE = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	cF = 0
	aa = Fn2720(m, Z, cD, cE, cF)
	a = m.M
	if C == cF {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		goto U
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	if aa == 0 {
		O = l
		P = j
		Q = e
		R = cy
		S = f
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	eF = m.G5
	eG = m.G22
	eH = m.G21
	if aa == eF {
		goto aU
	}
	ab = eG
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		T = l
		U = j
		aj = e
		V = ab
		W = f
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM + 1
	T = l
	U = j
	aj = e
	V = ab
	W = f
	goto B
t:
	if an == 0 {
		ac = ao
		ad = e
		ae = ap
		af = aq
		ag = ar
		ah = as
		goto h
	}
	at = an
	au = ao
	av = e
	aw = ap
	ax = aq
	ay = ar
	az = as
	goto G
av:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bE <= bF {
		bH = bF
		goto aw
	}
	bG = 0
	an = g
	ao = d
	ap = bE
	aq = 559
	ar = bG
	as = bG
	goto t
ax:
	d3 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[47])))
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bM {
		f = aQ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[47])))
	f = d5
	goto i
ay:
	bL = m.Env.PyObject_Str(m, c)
	a = m.M
	if bL == 0 {
		goto I
	}
	f = bL
	goto i
az:
	d9 = m.Env.PyObject_GetAttr(m, d, bN)
	a = m.M
	h = d9
	goto aA
aB:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bQ <= bR {
		bS = bR
		goto aC
	}
	an = h
	ao = d
	ap = bQ
	aq = 560
	ar = f
	as = 0
	goto t
u:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = aS
	aT = ej
	goto aG
aD:
	eg = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[47])))
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bY {
		aS = aR
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY + 1
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[47])))
	aS = ei
	goto u
aE:
	bX = m.Env.PyObject_Str(m, d)
	a = m.M
	if bX != 0 {
		aS = bX
		goto u
	}
	J = d
	K = e
	L = bP
	N = f
	goto a
aH:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aW
	}
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, b3, en)
	a = m.M
	if eo == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b4 = Fn2728(m, aU)
	a = m.M
	if b4 == 0 {
		goto S
	}
	i = b4
	goto O
aI:
	es = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	o = es
	goto aJ
aK:
	et = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[11])))
	eu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if ca == 0 {
		goto aX
	}
	ev = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, o, b9)
	a = m.M
	w = ev
aY:
	if w != 0 {
		goto aZ
	}
	D = o
	E = l
	F = e
	ai = i
	G = b7
	H = f
	I = 0
	goto r
aX:
	ew = m.Env.PyObject_GetAttr(m, o, b9)
	a = m.M
	w = ew
	goto aY
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ex = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = m.G27
	if ex == ey {
		goto a0
	}
	x = 0
	ch = b + 80 | 4
	B = i
	ci = -2147483646
a1:
	ez = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	eA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[48])))
	if y == 0 {
		cs = x
		ct = B
		cu = w
		goto a2
	}
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cj + 1
a3:
	j = m.Env.PyObject_Vectorcall(m, B, ch, ci, y)
	a = m.M
	if x == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	if j != 0 {
		goto aQ
	}
	aX = 0
	cs = aX
	ct = aX
	cu = aX
a2:
	an = cs
	ao = l
	ap = ct
	aq = 561
	ar = f
	as = cu
	goto t
a0:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cd + 1
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce + 1
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto aa
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	x = aW
	ch = b + 80
	B = aV
	ci = 3
	goto a1
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cz + 1
a6:
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cA + 1
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	C = aZ
	Z = aY
	cD = b + 80
	cE = 2
	goto aT
aU:
	ab = eH
	goto aV
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dI, c, b, dJ, dK, bh, dL, dM, dN, bi, dO, aC, dP, J, bj, bk int32
	var dQ, dR, dS, bl, ad, aD, bm, bn, dT, i, dU, bo, dV, bp, dW, dX int32
	var j, bq, br, dY, dZ, aE, aF, bs, bt, bu, bv, A, K, bw, bx, d0 int32
	var d1, d2, by, ae, bz, bA, bB, bC, bD, bE, B, d3, d4, bF, bG, aG int32
	var L, d5, d6, d7, d8, bH, bI, bJ, d9, aH, ea, N, bK, bL, eb, ec int32
	var ed, bM, k, ee, bN, ef, bO, eg, eh, aI, af, bP, bQ, aJ, bR, bS int32
	var bT, ei, aK, ej, O, bU, bV, ek, el, em, bW, l, en, bX, eo, bY int32
	var ep, eq, n, aL, bZ, b0, er, es, aM, aN, b1, b2, b3, b4, C, P int32
	var b5, b6, et, eu, b7, s, b8, b9, ca, cb, ag, ev, ew, cc, cd, ah int32
	var ex, ce, cf, aO, v, t, ey, cg, ez, aP, ch, aQ, ci, aR, cj, aS int32
	var ck, D, aT, cl, cm, eA, eB, eC, cn, E, co, cp, cq, cr, cs, d int32
	var ct, g, cu, cv, eD, eE, cw, cx, ai, cy, eF, aU, aj, cz, eG, cA int32
	var aV, cB, cC, Q, eH, eI, eJ, eK, cD, cE, cF, eL, eM, eN, ak, cG int32
	var al, cH, aW, cI, aX, cJ, cK, cL, R, S, T, cM, cN, f, cO, cP int32
	var eO, cQ, eP, am, w, eQ, F, eR, U, eS, eT, cR, cS, cT, cU, cV int32
	var cW, V, W, X, an, cX, cY, ao, cZ, c0, ap, c1, c2, eU, h, eV int32
	var eW, eX, Y, aY, c3, c4, eY, c5, eZ, e0, e1, e2, e3, c6, e4, c7 int32
	var e5, Z, c8, c9, da, db, e6, e7, e8, e9, fa, fb, fc, dc, dd, aZ int32
	var de, df, G, dg, fd, fe, ff, dh, a0, di, dj, dk, dl, aa, a1, dm int32
	var fg, dn, a2, do, fh, dp, aq, dq, dr, ar, a3, a4, ds, dt, fi, fj int32
	var fk, fl, fm, du, ab, a5, a6, a7, a8, ac, a9, dv, dw, ba, bb, bc int32
	var bd, be, as, at, au, av, aw, dx, dy, u, H, I, dz, dA, o, p int32
	var q, r, ax, ay, az, aA, dB, dC, x, y, z, dD, dE, dF, dG, e int32
	var bf, fn, dH, aB, bg int32
	var fo, fp int64
	_, _, _, _ = eK, eN, fa, fm
	dI = m.G0
	c = dI - 96
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dJ {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		bg = 0
	}
v:
	m.G0 = c + 96
	return bg
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2736(m, l0)
	a = m.M
	bg = aB
	goto v
a:
	bf = 0
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fn == bf {
		aB = bf
		goto e
	}
	dH = m.G1
	Fn2850(m)
	a = m.M
	Fn2709(m, dH+52483, e, dH+4148)
	a = m.M
	aB = bf
	goto e
f:
	if y == 0 {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		e = z
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		e = z
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = z
	goto a
w:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dB {
		x = ax
		y = ay
		z = az
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC
	if dC != 0 {
		x = ax
		y = ay
		z = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	x = ax
	y = ay
	z = az
	goto f
b:
	if r == 0 {
		x = o
		y = p
		z = q
		goto f
	}
	ax = o
	ay = p
	az = q
	aA = r
	goto w
c:
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto x
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dA
	if dA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	o = 0
	p = 0
	q = H
	r = I
	goto b
y:
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		o = at
		p = au
		q = av
		r = aw
		goto b
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		o = at
		p = au
		q = av
		r = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	o = at
	p = au
	q = av
	r = aw
	goto b
z:
	if ba == 0 {
		o = bb
		p = bc
		q = bd
		r = be
		goto b
	}
	as = ba
	at = bb
	au = bc
	av = bd
	aw = be
	goto y
l:
	dv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dv {
		goto A
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw
	if dw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	ba = a5
	bb = a9
	bc = a6
	bd = a7
	be = a8
	goto z
m:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	fi = Fn2904(m)
	a = m.M
	if fi != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	fj = m.G1
	fk = m.G17
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+52540, c+48)
	a = m.M
af:
	du = 1088
	ab = 0
	if w == ab {
		ba = ar
		bb = ab
		bc = ab
		bd = du
		be = g
		goto z
	}
	a5 = ar
	a6 = ab
	a7 = du
	a8 = g
	ac = w
	a9 = ab
	goto l
ag:
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto ah
	}
	u = a0
	H = 1091
	I = g
	goto c
C:
	o = 0
	p = dk
	q = 1091
	r = dl
	goto b
D:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eD = m.G29
	if cv == eD {
		goto ai
	}
	eE = m.G28
	if cv != eE {
		goto aj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw != 3 {
		Q = cw
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		aU = cx
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy + 1
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = eF
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		cA = aU
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz + 1
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = eG
al:
	aV = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cB <= 1073741823 {
		aX = aV
		cJ = ai
		cK = cB
		cL = aj
		goto F
	}
	R = aV
	S = ai
	T = aj
G:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		V = R
		W = S
		X = T
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN == 0 {
		cT = d
		cU = R
		cV = S
		cW = T
		goto H
	}
	V = R
	W = S
	X = T
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if an == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if ao == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	if ap == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[15])))
	if h == eV {
		goto am
	}
	eW = m.G5
	if h == eW {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eX != 1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = Y & 32
	c3 = int32(uint32(Y)>>2) & 7
	if c3 == 1 {
		goto an
	}
	if c3 != 2 {
		goto ao
	}
	if aY == 0 {
		goto ap
	}
	if Y&64 != 0 {
		goto aq
	}
	c4 = 28
ar:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(h+c4))))
	Z = eY
h:
	if Z != 46 {
		goto d
	}
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+56))
	if da == 0 {
		goto as
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if db != 0 {
		goto at
	}
as:
	e6 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = e6
	e7 = m.G1
	e8 = m.G10
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, e7+64768, c)
	a = m.M
au:
	dd = 0
	o = dd
	p = dd
	q = 1090
	r = g
	goto b
i:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto I
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		aB = cq
		goto e
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	aB = cs
	goto e
J:
	cl = m.T0[aT].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if cl != 0 {
		d = cl
		ct = ck
		g = D
		cu = aT
		goto D
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		E = D
		goto i
	}
	eA = m.G18
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn2747(m, cm, eB)
	a = m.M
	if eC != 0 {
		goto av
	}
	cn = 0
	o = cn
	p = cn
	q = 1088
	r = D
	goto b
q:
	ey = m.G28
	cg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aO != ey {
		goto aw
	}
	if cg <= v {
		E = t
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ez+v<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ch < 1073741824 {
		aR = aP
		cj = ch
		goto K
	}
	aS = aP
L:
	d = aS
	ct = v + 1
	g = t
	cu = 0
	goto D
r:
	dU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[50])))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bp == 0 {
		goto ax
	}
	dW = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, i, bo)
	a = m.M
	j = dW
ay:
	if j != 0 {
		goto az
	}
	u = i
	H = 1083
	I = 0
	goto c
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	if l2 == aD {
		dk = aD
		dl = ad
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn != 0 {
		ck = bm
		D = ad
		aT = bn
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aO = dT
	v = bm
	t = ad
	goto q
ad:
	dK = m.G5
	if l2 == dK {
		goto aA
	}
	bh = 1081
	if l2 == 0 {
		e = bh
		goto a
	}
	dL = m.G1
	dM = m.G10
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+36199)
	a = m.M
	e = bh
	goto a
aA:
	bi = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[38])))
	aC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[49])))
	dP = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aC, dP)
	a = m.M
	if J == 0 {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		i = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bj + 1
	i = J
	goto r
aB:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto M
	}
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bk, dR)
	a = m.M
	if dS != 0 {
		goto aC
	}
	e = 1083
	goto a
M:
	bl = Fn2728(m, aC)
	a = m.M
	if bl != 0 {
		i = bl
		goto r
	}
	e = 1083
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ax:
	dX = m.Env.PyObject_GetAttr(m, i, bo)
	a = m.M
	j = dX
	goto ay
az:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dZ = m.G27
	if dY == dZ {
		goto aD
	}
	A = 0
	K = j
	bw = -2147483644
	bx = c + 64 | 4
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d2
	fo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = base.I64_rotl(fo, int64(32))
	by = 0
	ae = Fn2720(m, K, bx, bw, by)
	a = m.M
	if A == by {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	if ae != 0 {
		goto aF
	}
	e = 1083
	goto a
aD:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	A = aF
	K = aE
	bw = 5
	bx = c + 64
	goto aE
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d4 = m.G26
	if d3 != d4 {
		goto aI
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		aG = B
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bF + 1
	aG = B
R:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = m.G22
	if L == d5 {
		goto S
	}
	d6 = m.G21
	if L == d6 {
		goto S
	}
	d7 = m.G5
	if L != d7 {
		goto aJ
	}
S:
	d8 = m.G22
	bI = base.B2i32(L == d8)
aK:
	if bI != 0 {
		goto j
	}
	bJ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[38])))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[39])))
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aH, ea)
	a = m.M
	if N == 0 {
		goto aL
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		k = N
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
	k = N
T:
	ee = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[53])))
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bO == 0 {
		goto aM
	}
	eg = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, k, bN)
	a = m.M
	aI = eg
aN:
	if aI != 0 {
		goto aO
	}
	af = 0
	a5 = af
	a6 = af
	a7 = 1086
	a8 = af
	ac = k
	a9 = af
	goto l
aI:
	bG = m.Env.PyObject_Str(m, B)
	a = m.M
	if bG != 0 {
		aG = bG
		goto R
	}
	e = 1084
	goto a
aJ:
	bH = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= bH {
		bI = bH
		goto aK
	}
	e = 1085
	goto a
j:
	bT = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[38])))
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[39])))
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aK, ej)
	a = m.M
	if O == 0 {
		goto aP
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		l = O
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bU + 1
	l = O
U:
	en = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[52])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bY == 0 {
		goto aQ
	}
	ep = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, l, bX)
	a = m.M
	n = ep
aR:
	if n != 0 {
		goto aS
	}
	aL = 0
	as = l
	at = aL
	au = aL
	av = 1087
	aw = aL
	goto y
aL:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto V
	}
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bL, ec)
	a = m.M
	if ed != 0 {
		goto aT
	}
	e = 1086
	goto a
V:
	bM = Fn2728(m, aH)
	a = m.M
	if bM != 0 {
		k = bM
		goto T
	}
	e = 1086
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aM:
	eh = m.Env.PyObject_GetAttr(m, k, bN)
	a = m.M
	aI = eh
	goto aN
aO:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto j
aP:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto X
	}
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bV, el)
	a = m.M
	if em != 0 {
		goto aU
	}
	e = 1087
	goto a
X:
	bW = Fn2728(m, aK)
	a = m.M
	if bW != 0 {
		l = bW
		goto U
	}
	e = 1087
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aQ:
	eq = m.Env.PyObject_GetAttr(m, l, bX)
	a = m.M
	n = eq
	goto aR
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	er = *(*int32)(unsafe.Add(a, uint32(n)+4))
	es = m.G27
	if er == es {
		goto aV
	}
	C = 0
	P = n
	b5 = -2147483644
	b6 = c + 64 | 4
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eu
	fp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = base.I64_rotl(fp, int64(32))
	b7 = 0
	s = Fn2720(m, P, b6, b5, b7)
	a = m.M
	if C == b7 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	if s != 0 {
		goto aX
	}
	e = 1087
	goto a
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b1 + 1
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	C = aN
	P = aM
	b5 = 5
	b6 = c + 64
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ev = m.G28
	if ag == ev {
		goto a0
	}
	ew = m.G29
	if ag != ew {
		goto a1
	}
a0:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		aO = ag
		v = cc
		t = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cd + 1
	aO = ag
	v = cc
	t = s
	goto q
a1:
	ah = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if ah == 0 {
		e = 1088
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	if ce != 0 {
		ck = -1
		D = ah
		aT = ce
		goto J
	}
	cf = 0
	ax = cf
	ay = cf
	az = 1088
	aA = ah
	goto w
K:
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
	aS = aR
	goto L
aw:
	if cg <= v {
		E = t
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t+v<<2+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ci {
		aS = aQ
		goto L
	}
	aR = aQ
	cj = ci
	goto K
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	E = D
	goto i
H:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	V = cU
	W = cV
	X = cW
	goto g
aj:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto a2
	}
	u = d
	H = 1088
	I = g
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	R = aX
	S = cJ
	T = cL
	goto G
a3:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG + 1
a4:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cH + 1
a5:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= cI {
		R = aW
		S = ak
		T = al
		goto G
	}
	aX = aW
	cJ = ak
	cK = cI
	cL = al
	goto F
E:
	if Q < 4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3
	eH = m.G1
	eI = m.G17
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, eH+122329, c+16)
	a = m.M
	u = d
	H = 1088
	I = g
	goto c
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cC == 3 {
		goto a3
	}
	Q = cC
	goto E
a6:
	cD = 1088
	if Q < 0 {
		u = d
		H = cD
		I = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	cE = m.G1
	if Q == 1 {
		goto a7
	}
	cF = 27185
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cE + cF
	eL = m.G17
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cE+52540, c+32)
	a = m.M
	u = d
	H = cD
	I = g
	goto c
a7:
	cF = 122704
	goto a8
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	eO = m.G1
	cQ = 0
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	w = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w == 0 {
		ar = cQ
		a3 = eO + 27185
		a4 = 0
		goto m
	}
	eQ = m.G1
	F = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		ar = cQ
		a3 = eQ + 122704
		a4 = 1
		goto m
	}
	eR = m.G1
	U = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if U == 0 {
		ar = F
		a3 = eR + 27185
		a4 = 2
		goto m
	}
	eS = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eT = Fn2903(m, eS, 3)
	a = m.M
	if !(0 <= eT) {
		a5 = F
		a6 = U
		a7 = 1088
		a8 = g
		ac = w
		a9 = f
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		V = U
		W = w
		X = F
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		V = U
		W = w
		X = F
		goto g
	}
	cT = f
	cU = U
	cV = w
	cW = F
	goto H
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dg + 1
a9:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fd
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	dh = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, ff, c+64, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto ac
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	if a0 != 0 {
		goto ag
	}
	dk = dh
	dl = g
	goto C
ao:
	if aY == 0 {
		goto ba
	}
	if Y&64 != 0 {
		goto bb
	}
	c6 = 28
bc:
	c7 = h + c6
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(c7)))
	Z = e5
	goto h
ap:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e2))))
	Z = e3
	goto h
an:
	if aY == 0 {
		goto be
	}
	if Y&64 != 0 {
		goto bf
	}
	c5 = 28
bg:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+c5))))
	Z = eZ
	goto h
aq:
	c4 = 20
	goto ar
be:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	Z = e1
	goto h
bf:
	c5 = 20
	goto bg
ba:
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c7 = e4
	goto bd
bb:
	c6 = 20
	goto bc
bh:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < de {
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df
	if df != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto d
at:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[36])))
	dc = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c8, fc)
	a = m.M
	if dc != 0 {
		goto bh
	}
	goto au
ah:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dm {
		dn = a1
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dm + 1
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dn = fg
bi:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dn
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		dp = a2
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dp = fh
bj:
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = aa
	goto v
}
func Fn3349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, b, aA, cL, K, aB, af, aC, ag, aD, ah, cM, cN, ai, aE, aj int32
	var aF, L, cO, cP, cQ, ak, cR, cS, aG, al, am, aH, cT, aI, aJ, an int32
	var t, u, cU, cV, cW, cX, aK, cY, cZ, ao, l, ap, aL, c0, aq, c1 int32
	var C, aM, aN, c2, c3, c4, aO, ar, k, c5, c6, N, O, aP, aQ, aR int32
	var aS, D, v, aT, aU, aV, c7, n, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, c8, o, a5, a6, p, c9, a7, a8, a9, d, da, ba, bb, q, bc int32
	var bd, be, P, db, bf, r, dc, Q, as, bg, bh, bi, bj, w, E, bk int32
	var bl, at, c, bm, bn, bo, bp, bq, br, bs, F, dd, au, s, de, bt int32
	var av, bu, aw, bv, df, R, e, f, bw, dg, dh, S, bx, by, bz, bA int32
	var T, bB, bC, bD, bE, bF, bG, bH, di, bI, dj, bJ, dk, bK, x, y int32
	var z, A, dl, bL, dm, dn, do, bM, dp, dq, dr, ds, h, bN, bO, bP int32
	var bQ, dt, du, dv, dw, dx, ax, bR, bS, dy, ay, bT, U, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, V, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, dz, dA, cj, dB, dC, dD, dE, B, ck int32
	var cl, cm, cn, dF, dG, az, co, cp, dH, dI, g, W, X, cq, cr, G int32
	var H, Y, cs, ct, Z, cu, cv, cw, i, j, cx, cy, cz, cA, aa, cB int32
	var cC, ab, cD, cE, I, ac, dJ, dK, dL, ad, cF, cG, ae, cH, cI, cJ int32
	var J int32
	var dM int64
	_, _ = cQ, dL
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	dM = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	if l3 == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto E
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto F
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 22902
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27185
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, L+122245, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	cJ = m.G1
	Fn3186(m, cJ+22849, 431, cJ+2222)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 22902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27185
	dJ = m.G10
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ac+122245, b+32)
	a = m.M
	goto e
ac:
	I = t + 2
	goto b
ad:
	I = t + 3
	goto b
h:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	l = m.Env.PyMemoryView_FromObject(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto ae
	}
	G = 436
	H = ao
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto k
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct
	if ct != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	cw = m.G1
	Fn3186(m, cw+22849, G, cw+2222)
	a = m.M
	i = 0
	j = H
c:
	if l == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		J = i
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		J = i
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		J = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	J = i
	goto g
G:
	aG = (2 - l2) & 3
	if aG == 0 {
		an = l2
		goto af
	}
	al = l2
	am = b + 64 + l2<<2
	aH = aG
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if cT == 0 {
		I = al
		goto b
	}
	aI = al + 1
	aJ = aH + -1
	if aJ != 0 {
		al = aI
		am = am + 4
		aH = aJ
		goto ag
	}
	an = aI
af:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = an
	u = b + 64 + an<<2
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if cU == 0 {
		I = t
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cV != 0 {
		goto ai
	}
	I = t + 1
	goto b
Z:
	ak = 0
	cR = m.G1
	cS = Fn3269(m, l3, aB, b+72, ak, b+64, l2, K, cR+22902, ak)
	a = m.M
	if cS < ak {
		goto e
	}
	goto G
E:
	if l2 != 2 {
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto h
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = 0
	cM = m.G1
	cN = Fn3269(m, l3, aB, b+72, ah, b+64, l2, K, cM+22902, ah)
	a = m.M
	if cN < ah {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
aa:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto F
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cW == 0 {
		goto ac
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cX == 0 {
		goto ad
	}
	aK = t + 4
	if aK != 2 {
		t = aK
		u = u + 16
		goto ah
	}
	goto h
ae:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aL = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[57])))
	aq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[58])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aq, c1)
	a = m.M
	if C == ap {
		goto an
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	k = C
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c6 = m.G27
	if c5 == c6 {
		goto aq
	}
	D = k
	v = 0
	aT = b + 76
	aU = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	aV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	n = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[60])))
	if n == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
as:
	aX = m.Env.PyObject_Vectorcall(m, D, aT, aU, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	if v == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto H
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	if aX == a4 {
		goto d
	}
	c8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[61])))
	p = m.Env.X_PyType_Lookup(m, a5, a6)
	a = m.M
	if p == 0 {
		goto at
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c9)+136))
	if a7 != 0 {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		d = p
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 + 1
	d = p
J:
	da = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[62])))
	q = m.Env.X_PyType_Lookup(m, ba, bb)
	a = m.M
	if q == 0 {
		goto av
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+136))
	if bd != 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	bf = bc
	r = q
ay:
	dc = m.G27
	if bf == dc {
		goto az
	}
	w = 0
	E = r
	bk = b + 76
	bl = -2147483648
aA:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	c = Fn3185(m, E, bk, bl, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	if w == at {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if c == bq {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(F)+92))
	au = dd
aB:
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	if s == 0 {
		goto aC
	}
	de = m.G5
	if s != de {
		goto aD
	}
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bt != 0 {
		au = bt
		goto aB
	}
	av = 0
	R = av
	e = av
	f = av
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	S = m.Env.PyObject_VectorcallMethod(m, dh, b+72, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	if S == bz {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = R
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	if T == bB {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	di = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[64])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dj)+64))
	if bJ != 0 {
		goto aH
	}
	dk = m.Env.PyObject_Call(m, d, bI, int32(0))
	a = m.M
	B = dk
N:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto O
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if B == 0 {
		g = c
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		i = S
		j = c
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		i = S
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = S
	j = c
	goto c
a:
	W = 437
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		G = W
		H = g
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		G = W
		H = g
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		G = W
		H = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	G = W
	H = g
	goto i
d:
	g = 0
	goto a
an:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto P
	}
	c2 = m.G13
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aN, c3)
	a = m.M
	if c4 != 0 {
		goto aI
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	g = aO
	goto a
P:
	ar = Fn3193(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	if ar == 0 {
		goto d
	}
	k = ar
	goto ap
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aq:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
aJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	D = O
	v = N
	aT = b + 72
	aU = 2
	goto ar
at:
	dH = m.G4
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetObject(m, dI, a6)
	a = m.M
	goto d
au:
	a9 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, p, o, a5)
	a = m.M
	if a9 == 0 {
		goto d
	}
	d = a9
	goto J
r:
	az = 0
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		g = az
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		g = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = az
	goto a
av:
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetObject(m, dG, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto r
aw:
	P = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, q, o, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	if P == 0 {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bf = db
	r = P
	goto ay
az:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
aL:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto R
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	w = as
	E = Q
	bk = b + 72
	bl = 1
	goto aA
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aO:
	df = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	R = s
	e = aw
	f = df
	goto aE
aH:
	dz = m.G1
	dA = m.Env.Py_EnterRecursiveCall(m, dz+12537)
	a = m.M
	if dA != 0 {
		goto S
	}
	cj = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, bI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cj != 0 {
		B = cj
		goto N
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB != 0 {
		goto S
	}
	dC = m.G1
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+50997)
	a = m.M
S:
	B = 0
	goto N
aG:
	bK = m.G1
	Fn3186(m, bK+22849, 438, bK+2222)
	a = m.M
	Fn3294(m, F, b+88, b+92, b+84)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if A == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bL != 0 {
		goto aP
	}
	dm = m.Env.PyObject_Call(m, d, A, int32(0))
	a = m.M
	h = dm
T:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if h == 0 {
		goto v
	}
	dt = m.G22
	if h == dt {
		goto W
	}
	du = m.G21
	if h == du {
		goto W
	}
	dv = m.G5
	if h != dv {
		goto aQ
	}
W:
	dw = m.G22
	ax = base.B2i32(h == dw)
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto X
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if ax < 0 {
		goto v
	}
	if ax != 0 {
		goto aS
	}
	dy = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3209(m, dy, x, y, z)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
v:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = R
	if U == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		g = c
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		g = c
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = c
	goto a
aS:
	if x == 0 {
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	if y == b2 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	if z == b5 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = R
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	if V == b9 {
		goto B
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto B
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto C
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		i = cg
		j = c
		goto c
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	i = ci
	j = c
	goto c
aP:
	dn = m.G1
	do = m.Env.Py_EnterRecursiveCall(m, dn+12537)
	a = m.M
	if do != 0 {
		goto Y
	}
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, d, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		h = bM
		goto T
	}
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp != 0 {
		goto Y
	}
	dq = m.G1
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.Env.PyErr_SetString(m, ds, dq+50997)
	a = m.M
Y:
	h = 0
	goto T
aQ:
	dx = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ax = dx
	goto aR
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dy, b, aZ, dz, ai, a0, aw, a1, ax, a2, dA, dB, ay, a3, az, a4 int32
	var aj, dC, dD, dE, dF, dG, a5, aA, aB, a6, dH, a7, a8, aC, L, N int32
	var dI, dJ, dK, dL, a9, W, X, ba, bb, dM, dN, bc, bd, ak, aD, dO int32
	var be, aE, e, aF, bf, aG, o, d, p, f, h, dP, dQ, bg, dR, aH int32
	var bh, aI, bi, bj, aJ, aK, bk, bl, dS, dT, dU, aL, bm, bn, bo, c int32
	var al, bp, bq, br, dV, aM, dW, Y, bs, bt, dX, dY, dZ, bu, j, d0 int32
	var bv, d1, bw, d2, d3, q, am, aN, d4, bx, d5, by, d6, d7, r, d8 int32
	var bz, d9, bA, ea, eb, z, bB, bC, ec, ed, aO, aP, bD, bE, bF, bG int32
	var bH, A, O, bI, bJ, ee, B, bK, g, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, an, bV, bW, bX, bY, bZ, b0, ef, eg, eh, ei, b1, b2 int32
	var b3, b4, b5, aQ, b6, b7, aR, b8, b9, ca, cb, ej, i, cc, cd, ce int32
	var ek, aS, el, Z, cf, cg, em, en, eo, ch, k, ep, ci, eq, cj, er int32
	var es, s, aa, aT, aU, et, ck, eu, cl, ev, ew, ao, cm, cn, n, co int32
	var cp, cq, cr, cs, ct, ex, ey, ez, eA, l, cu, cv, cw, cx, eB, cy int32
	var eC, cz, eD, eE, P, cA, eF, eG, aV, aW, cB, cC, cD, cE, ab, Q int32
	var cF, cG, ap, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aX, cS int32
	var cT, cU, cV, cW, cX, aY, C, D, E, F, G, H, I, J, K, cY int32
	var t, R, u, v, w, x, y, S, T, U, V, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, ac, aq, ad int32
	var ae, af, dh, di, dj, dk, dl, dm, dn, do, ar, dp, dq, as, dr, ds int32
	var ag, at, eH, eI, eJ, au, dt, du, av, dv, dw, dx, ah int32
	var eK int64
	_, _ = dE, eJ
	dy = m.G0
	b = dy - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dz
	eK = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	if l3 == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto d
	}
	if ai == 0 {
		goto y
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto z
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 16933
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 27185
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, aj+122245, b)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dw
	if dw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
i:
	dx = m.G1
	Fn4944(m, dx+16897, 2671, dx+3579)
	a = m.M
	ah = 0
f:
	m.G0 = b + 80
	return ah
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dt {
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = du
	if du != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 16933
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27185
	eH = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, at+122245, b+32)
	a = m.M
	goto d
ag:
	ag = L + 2
	goto b
ah:
	ag = L + 3
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dM = m.G28
	if bb == dM {
		goto aj
	}
	dN = m.G29
	if bb != dN {
		goto ak
	}
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		bd = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	bd = 0
al:
	e = W
	aF = bd
	bf = 0
am:
	aG = 0
	o = aG
	d = X
	p = bf
	f = aG
	h = aG
j:
	if aF != 0 {
		goto an
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G28
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dP != dQ {
		goto ao
	}
	if bg <= p {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dR+p<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bh < 1073741824 {
		bj = bh
		aJ = aH
		goto A
	}
	aK = aH
B:
	c = aK
	al = p + 1
ap:
	if o == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	br = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[67])))
	aM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[68])))
	dW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aM, dW)
	a = m.M
	if Y == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bs {
		j = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
	j = Y
C:
	d0 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[69])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bw == 0 {
		goto ar
	}
	d2 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	q = d2
as:
	am = 2689
	aN = 0
	if q != 0 {
		goto at
	}
	C = 0
	D = c
	E = aN
	F = j
	G = e
	H = f
	I = am
	J = h
	K = d
a:
	cY = 0
	t = C
	R = D
	u = cY
	v = cY
	w = E
	x = F
	y = G
	S = H
	T = I
	U = J
	V = K
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if w == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto n
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	db = R
	dc = V
	dd = S
	de = T
	df = U
au:
	dg = m.G1
	Fn4944(m, dg+16897, de, dg+3579)
	a = m.M
	ac = db
	aq = dc
	ad = dd
	ae = df
	af = 0
av:
	if ac == 0 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		goto q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dj {
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dk
	if dk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		ah = af
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dr {
		ah = af
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ds
	if ds != 0 {
		ah = af
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ah = af
	goto f
F:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aC = l2
		goto aw
	}
	aA = l2
	aB = b + 56 + l2<<2
	a6 = a5
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dH == 0 {
		ag = aA
		goto b
	}
	a7 = aA + 1
	a8 = a6 + -1
	if a8 != 0 {
		aA = a7
		aB = aB + 4
		a6 = a8
		goto ax
	}
	aC = a7
aw:
	if uint32(l2+1) < 3 {
		goto g
	}
	L = aC
	N = b + 56 + aC<<2
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(N)))
	if dI == 0 {
		ag = L
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dJ != 0 {
		goto az
	}
	ag = L + 1
	goto b
ad:
	dF = m.G1
	dG = Fn5146(m, l3, a0, b+64, b+56, l2, ai, dF+16933)
	a = m.M
	if dG < 0 {
		goto d
	}
	goto F
y:
	if l2 != 2 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto g
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	dA = m.G1
	dB = Fn5146(m, l3, a0, b+64, b+56, l2, ai, dA+16933)
	a = m.M
	if dB < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto F
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto z
az:
	dK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dK == 0 {
		goto ag
	}
	dL = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dL == 0 {
		goto ah
	}
	a9 = L + 4
	if a9 != 2 {
		L = a9
		N = N + 16
		goto ay
	}
	goto g
G:
	aY = 0
	C = aY
	D = cS
	E = aY
	F = aY
	G = cT
	H = cU
	I = cV
	J = cW
	K = cX
	goto a
ak:
	ak = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if ak == 0 {
		aD = 0
		db = aD
		dc = X
		dd = aD
		de = 2686
		df = aD
		goto au
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	if be != 0 {
		e = ak
		aF = be
		bf = -1
		goto am
	}
	aE = 0
	cS = aE
	cT = ak
	cU = aE
	cV = 2686
	cW = aE
	cX = X
	goto G
H:
	cS = c
	cT = e
	cU = f
	cV = 2689
	cW = h
	cX = d
	goto G
I:
	aX = 0
	C = aX
	D = c
	E = aX
	F = aX
	G = e
	H = i
	I = cR
	J = g
	K = d
	goto a
J:
	cR = 2692
	goto I
aE:
	cQ = 0
	t = cQ
	R = c
	u = cP
	v = k
	w = aT
	x = cQ
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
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
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aF:
	ac = o
	aq = d
	ad = f
	ae = h
	af = d
	goto av
an:
	bk = m.T0[aF].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bk != 0 {
		c = bk
		al = p
		goto ap
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto h
	}
	dS = m.G18
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn4968(m, bl, dT)
	a = m.M
	if dU != 0 {
		goto aG
	}
	aL = 0
	C = aL
	D = o
	E = aL
	F = aL
	G = e
	H = f
	I = 2686
	J = h
	K = d
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
	aK = aJ
	goto B
ao:
	if bg <= p {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		aK = aI
		goto B
	}
	bj = bi
	aJ = aI
	goto A
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aq:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aH
	}
	dX = m.G13
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bt, dY)
	a = m.M
	if dZ == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bu = Fn4947(m, aM)
	a = m.M
	if bu == 0 {
		goto H
	}
	j = bu
	goto C
ar:
	d3 = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	q = d3
	goto as
at:
	d4 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[70])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if by == 0 {
		goto aI
	}
	d6 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	r = d6
aJ:
	if r == 0 {
		C = q
		D = c
		E = aN
		F = j
		G = e
		H = f
		I = am
		J = h
		K = d
		goto a
	}
	d8 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[71])))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bA == 0 {
		goto aK
	}
	ea = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, r, bz)
	a = m.M
	z = ea
aL:
	if z != 0 {
		goto aM
	}
	t = q
	R = c
	u = 0
	v = r
	w = aN
	x = j
	y = e
	S = f
	T = am
	U = h
	V = d
	goto c
aI:
	d7 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	r = d7
	goto aJ
aK:
	eb = m.Env.PyObject_GetAttr(m, r, bz)
	a = m.M
	z = eb
	goto aL
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = m.G27
	if ec == ed {
		goto aN
	}
	bH = -2147483647
	A = 0
	O = j
	bI = b + 64 | 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	bJ = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ee
	B = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[73])))
	if B == 0 {
		bV = q
		bW = z
		bX = A
		bY = O
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bK + 1
aQ:
	g = m.Env.PyObject_Vectorcall(m, O, bI, bH, B)
	a = m.M
	if A == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if g != 0 {
		goto aR
	}
	an = 0
	bV = an
	bW = an
	bX = an
	bY = an
aP:
	t = bV
	R = c
	u = bW
	v = 0
	w = bX
	x = bY
	y = e
	S = f
	T = am
	U = h
	V = d
	goto c
aN:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bD + 1
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bE {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
aT:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	bH = 2
	A = aP
	O = aO
	bI = b + 64
	goto aO
aR:
	if h == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ef = m.G22
	if g == ef {
		goto R
	}
	eg = m.G21
	if g == eg {
		goto R
	}
	eh = m.G5
	if g != eh {
		goto aU
	}
R:
	ei = m.G22
	b4 = base.B2i32(g == ei)
aV:
	if b4 == 0 {
		goto aW
	}
	b5 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[74])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= b6 {
		i = aQ
		goto S
	}
	b9 = b5 + 942656
	ca = b6
	cb = aQ
aX:
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	ej = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ej
S:
	if f == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ce = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[67])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[75])))
	el = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aS, el)
	a = m.M
	if Z == 0 {
		goto aY
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		k = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf + 1
	k = Z
T:
	ep = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[70])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if cj == 0 {
		goto aZ
	}
	er = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	s = er
a0:
	aa = 2692
	aT = 0
	if s != 0 {
		goto a1
	}
	aU = 0
	t = aU
	R = c
	u = aU
	v = k
	w = aT
	x = aU
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
aU:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b1 <= b2 {
		b4 = b2
		goto aV
	}
	b3 = 0
	C = b3
	D = c
	E = b1
	F = b3
	G = e
	H = f
	I = 2690
	J = g
	K = d
	goto a
aW:
	b7 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[76])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b8 {
		i = aR
		goto S
	}
	b9 = b7 + 942416
	ca = b8
	cb = aR
	goto aX
aY:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a2
	}
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, cg, en)
	a = m.M
	if eo == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ch = Fn4947(m, aS)
	a = m.M
	if ch == 0 {
		goto J
	}
	k = ch
	goto T
aZ:
	es = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	s = es
	goto a0
a1:
	et = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[71])))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cl == 0 {
		goto a3
	}
	ev = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, s, ck)
	a = m.M
	ao = ev
a4:
	if ao == 0 {
		cP = s
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto a5
	}
	co = 0
	t = ao
	R = c
	u = co
	v = k
	w = aT
	x = co
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
a3:
	ew = m.Env.PyObject_GetAttr(m, s, ck)
	a = m.M
	ao = ew
	goto a4
U:
	goto aE
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ao
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cp + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = i
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	cs = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if cs == 0 {
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if ct == 0 {
		goto W
	}
	ex = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, k, n)
	a = m.M
	l = ex
X:
	if l == 0 {
		cP = n
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	eB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[69])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cz == 0 {
		goto a7
	}
	eD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	P = eD
a8:
	if P != 0 {
		goto a9
	}
	cA = 0
	C = l
	D = c
	E = cA
	F = cA
	G = e
	H = i
	I = aa
	J = g
	K = d
	goto a
W:
	if cr == 0 {
		goto ba
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if ey != 0 {
		ez = Fn4948(m, k, n)
		a = m.M
		l = ez
		goto X
	}
ba:
	eA = Fn4949(m, k, n)
	a = m.M
	l = eA
	goto X
a7:
	eE = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	P = eE
	goto a8
a9:
	eF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eG = m.G27
	if eF == eG {
		goto bb
	}
	ab = l
	Q = 0
	cF = -2147483646
	cG = b + 68
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ap = Fn4931(m, ab, cG, cF)
	a = m.M
	if Q == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if ap == 0 {
		cR = aa
		goto I
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		o = c
		d = ap
		p = al
		f = i
		h = g
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		o = c
		d = ap
		p = al
		f = i
		h = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = c
	d = ap
	p = al
	f = i
	h = g
	goto j
bb:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cB + 1
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cC + 1
be:
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	ab = aV
	Q = aW
	cF = 3
	cG = b + 64
	goto bc
}
func Fn5386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, aR, dk, aa, aS, at, aT, au, aU, dl, dm, av, aV, aw, aW int32
	var ab, dn, do, dp, dq, dr, aX, ax, ay, aY, ds, aZ, a0, az, A, B int32
	var dt, du, dv, dw, a1, dx, a2, C, c, dy, a3, dz, dA, e, dB, dC int32
	var dD, dE, a4, a5, a6, a7, a8, a9, ba, dF, aA, dG, J, bb, bc, dH int32
	var dI, dJ, bd, dK, be, dL, bf, dM, dN, t, bg, dO, aB, dP, K, bh int32
	var bi, dQ, dR, dS, bj, D, bk, bl, bm, bn, bo, dT, aC, dU, L, bp int32
	var bq, dV, dW, dX, br, bs, l, dY, bt, dZ, bu, d0, d1, f, bv, bw int32
	var d2, bx, d3, by, d4, d5, o, bz, d6, bA, d7, bB, d8, d9, u, ea int32
	var eb, aD, aE, bC, bD, bE, bF, E, v, bG, bH, ec, w, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW, bX, aF, aG int32
	var aH, aI, aJ, aK, ad, ae, af, ag, ah, bY, bZ, n, ed, b0, ee, b1 int32
	var ef, eg, d, b2, b3, b4, eh, b5, ei, b6, ej, ek, h, b7, b8, el int32
	var aL, em, N, b9, ca, en, eo, ep, cb, i, eq, cc, er, cd, es, et int32
	var F, eu, ev, aM, aN, ce, cf, cg, ch, O, ci, G, cj, x, ck, cl int32
	var cm, cn, co, cp, aO, ew, cq, ex, cr, ey, ez, y, eA, eB, aP, aQ int32
	var cs, ct, cu, cv, j, H, cw, cx, eC, z, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, P int32
	var Q, I, R, S, cT, cU, ai, aj, ak, al, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, p, q, k, r, c3, c4, T, U, V, c5, c6, W, X, am int32
	var an, c7, c8, g, c9, s, ao, da, db, ap, dc, dd, Y, aq, eD, eE int32
	var eF, ar, de, df, as, dg, dh, di, Z int32
	var eG int64
	_, _ = dp, eF
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	eG = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto d
	}
	if aa == 0 {
		goto r
	}
	aS = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto s
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 9451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 27185
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ab+122245, b)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto i
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	di = m.G1
	Fn4944(m, di+9415, 2768, di+3579)
	a = m.M
	Z = 0
f:
	m.G0 = b + 96
	return Z
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 9451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27185
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, aq+122245, b+32)
	a = m.M
	goto d
ag:
	Y = A + 2
	goto c
ah:
	Y = A + 3
	goto c
g:
	dx = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[79])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if a3 == 0 {
		goto ai
	}
	dz = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	e = dz
aj:
	if e != 0 {
		goto ak
	}
	g = 2778
a:
	c9 = m.G1
	Fn4944(m, c9+9415, g, c9+3579)
	a = m.M
	s = 0
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		Z = s
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		Z = s
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		Z = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Z = s
	goto f
t:
	aX = (2 - l2) & 3
	if aX == 0 {
		az = l2
		goto al
	}
	ax = l2
	ay = b + 56 + l2<<2
	aY = aX
am:
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ds == 0 {
		Y = ax
		goto c
	}
	aZ = ax + 1
	a0 = aY + -1
	if a0 != 0 {
		ax = aZ
		ay = ay + 4
		aY = a0
		goto am
	}
	az = aZ
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = az
	B = b + 56 + az<<2
an:
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if dt == 0 {
		Y = A
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if du != 0 {
		goto ao
	}
	Y = A + 1
	goto c
ad:
	dq = m.G1
	dr = Fn5146(m, l3, aS, b+64, b+56, l2, aa, dq+9451)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto g
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	dl = m.G1
	dm = Fn5146(m, l3, aS, b+64, b+56, l2, aa, dl+9451)
	a = m.M
	if dm < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
ae:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto s
ao:
	dv = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dv == 0 {
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dw == 0 {
		goto ah
	}
	a1 = A + 4
	if a1 != 2 {
		A = a1
		B = B + 16
		goto an
	}
	goto g
ai:
	dA = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	e = dA
	goto aj
ak:
	dB = m.G22
	if e == dB {
		goto u
	}
	dC = m.G21
	if e == dC {
		goto u
	}
	dD = m.G5
	if e != dD {
		goto at
	}
u:
	dE = m.G22
	a7 = base.B2i32(e == dE)
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if a7 == 0 {
		goto av
	}
	ba = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[67])))
	aA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[80])))
	dG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aA, dG)
	a = m.M
	if J == 0 {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		n = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	n = J
w:
	ed = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[81])))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if b1 == 0 {
		goto ax
	}
	ef = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, n, b0)
	a = m.M
	d = ef
ay:
	b2 = 2779
	if d != 0 {
		goto az
	}
	cP = 0
	cQ = n
	cR = b2
aA:
	cS = 0
	P = cS
	Q = cP
	I = cQ
	R = cS
	S = cR
k:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if Q != 0 {
		ai = P
		aj = Q
		ak = R
		al = S
		goto y
	}
	p = P
	q = 0
	k = R
	r = S
b:
	if k == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if p == 0 {
		W = q
		X = r
		goto m
	}
	T = p
	U = q
	V = r
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c5 {
		W = U
		X = V
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c6
	if c6 != 0 {
		W = U
		X = V
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	W = U
	X = V
m:
	if W == 0 {
		g = X
		goto a
	}
	am = W
	an = X
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		g = an
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		g = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	g = an
	goto a
A:
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	p = cY
	q = c0
	k = c1
	r = c2
	goto b
B:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bY {
		p = ad
		q = af
		k = ag
		r = ah
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bZ
	if bZ == 0 {
		cY = ad
		cZ = ae
		c0 = af
		c1 = ag
		c2 = ah
		goto A
	}
	p = ad
	q = af
	k = ag
	r = ah
	goto b
C:
	aK = 0
	ad = aK
	ae = t
	af = aK
	ag = aK
	ah = 2785
	goto B
D:
	if aG == 0 {
		p = aF
		q = aH
		k = aI
		r = aJ
		goto b
	}
	ad = aF
	ae = aG
	af = aH
	ag = aI
	ah = aJ
	goto B
at:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a4 <= a5 {
		a7 = a5
		goto au
	}
	a6 = 0
	aF = a6
	aG = e
	aH = a4
	aI = a6
	aJ = 2778
	goto D
av:
	dK = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[82])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bf == 0 {
		goto aC
	}
	dM = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	t = dM
aD:
	if t != 0 {
		goto aE
	}
	g = 2785
	goto a
aw:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	dH = m.G13
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bc, dI)
	a = m.M
	if dJ != 0 {
		goto aF
	}
	g = 2779
	goto a
E:
	bd = Fn4947(m, aA)
	a = m.M
	if bd != 0 {
		n = bd
		goto w
	}
	g = 2779
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aC:
	dN = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	t = dN
	goto aD
aE:
	bg = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[67])))
	aB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[83])))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aB, dP)
	a = m.M
	if K == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		D = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	D = K
F:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if t == D {
		goto aH
	}
	bo = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[67])))
	aC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[80])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aC, dU)
	a = m.M
	if L == 0 {
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		l = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bp + 1
	l = L
I:
	dY = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[81])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bu == 0 {
		goto aJ
	}
	d0 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l, bt)
	a = m.M
	f = d0
aK:
	if f != 0 {
		goto aL
	}
	am = l
	an = 2786
	goto aB
aG:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aM
	}
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bj = Fn4947(m, aB)
	a = m.M
	if bj == 0 {
		goto C
	}
	D = bj
	goto F
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		s = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
	s = C
	goto h
aI:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto J
	}
	dV = m.G13
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bq, dW)
	a = m.M
	if dX != 0 {
		goto aN
	}
	g = 2786
	goto a
J:
	br = Fn4947(m, aC)
	a = m.M
	if br != 0 {
		l = br
		goto I
	}
	g = 2786
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aJ:
	d1 = m.Env.PyObject_GetAttr(m, l, bt)
	a = m.M
	f = d1
	goto aK
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	d2 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[82])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if by == 0 {
		goto aO
	}
	d4 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	o = d4
aP:
	bz = 2787
	if o != 0 {
		goto aQ
	}
	T = f
	U = 0
	V = bz
	goto z
aO:
	d5 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	o = d5
	goto aP
aQ:
	d6 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[84])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bB == 0 {
		goto aR
	}
	d8 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	u = d8
aS:
	if u == 0 {
		T = f
		U = o
		V = bz
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G27
	if ea == eb {
		goto aT
	}
	E = f
	v = 0
	bG = b + 64 | 4
	bH = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ec = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[85])))
	if w == 0 {
		bU = E
		bV = v
		bW = o
		bX = u
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 1
aW:
	bJ = m.Env.PyObject_Vectorcall(m, E, bG, bH, w)
	a = m.M
	if v == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if bJ != 0 {
		s = bJ
		goto h
	}
	ac = 0
	bU = ac
	bV = ac
	bW = ac
	bX = ac
aV:
	aF = bU
	aG = bV
	aH = bW
	aI = bX
	aJ = 2786
	goto D
aR:
	d9 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	u = d9
	goto aS
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bC + 1
aX:
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bD + 1
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto P
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	E = aD
	v = aE
	bG = b + 64
	bH = 2
	goto aU
ax:
	eg = m.Env.PyObject_GetAttr(m, n, b0)
	a = m.M
	d = eg
	goto ay
y:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cV <= 1073741823 {
		goto aZ
	}
	p = ai
	q = 0
	k = ak
	r = al
	goto b
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	eh = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[79])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if b6 == 0 {
		goto a0
	}
	ej = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	h = ej
a1:
	if h != 0 {
		goto a2
	}
	b7 = 0
	ai = b7
	aj = d
	ak = b7
	al = 2781
	goto y
a0:
	ek = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	h = ek
	goto a1
a2:
	b8 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[67])))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[86])))
	em = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, el, aL, em)
	a = m.M
	if N == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		i = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9 + 1
	i = N
R:
	eq = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[79])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cd == 0 {
		goto a4
	}
	es = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	F = es
a5:
	if F == 0 {
		cO = i
		goto S
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ev = m.G27
	if eu == ev {
		goto a6
	}
	O = i
	ci = b + 68
	G = 0
	cj = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	x = Fn4931(m, O, ci, cj)
	a = m.M
	if G == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	aO = 0
	if x == aO {
		cO = aO
		goto S
	}
	ew = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[84])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cr == 0 {
		goto a8
	}
	ey = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	y = ey
a9:
	if y != 0 {
		goto ba
	}
	P = aO
	Q = d
	I = h
	R = x
	S = 2783
	goto k
V:
	cP = d
	cQ = h
	cR = 2782
	goto aA
a3:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bb
	}
	en = m.G13
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, ca, eo)
	a = m.M
	if ep == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cb = Fn4947(m, aL)
	a = m.M
	if cb == 0 {
		goto V
	}
	i = cb
	goto R
a4:
	et = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	F = et
	goto a5
S:
	P = cO
	Q = d
	I = h
	R = 0
	S = 2782
	goto k
a6:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce + 1
bc:
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	O = aM
	ci = b + 64
	G = aN
	cj = 2
	goto a7
a8:
	ez = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	y = ez
	goto a9
ba:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = m.G27
	if eA == eB {
		goto be
	}
	j = 0
	H = d
	cw = b + 64 | 4
	cx = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eC = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[87])))
	if z == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cy + 1
bh:
	cz = m.Env.PyObject_Vectorcall(m, H, cw, cx, z)
	a = m.M
	if j == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if cz != 0 {
		s = cz
		goto h
	}
	g = 2779
	goto a
be:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cs {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cs + 1
bi:
	ct = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ct {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ct + 1
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	j = aQ
	H = aP
	cw = b + 64
	cx = 2
	goto bf
bg:
	if j == 0 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	P = y
	Q = H
	I = h
	R = x
	S = b2
	goto k
aZ:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	cX = 0
	if cW != 0 {
		p = ai
		q = cX
		k = ak
		r = al
		goto b
	}
	cY = ai
	cZ = aj
	c0 = cX
	c1 = ak
	c2 = al
	goto A
}
func Fn6857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, b, a0, cY, V, a1, as, a2, at, a3, cZ, c0, au, a4, av, a5 int32
	var W, c1, c2, c3, c4, c5, a6, aw, ax, a7, c6, a8, a9, ay, w, x int32
	var c7, c8, c9, da, ba, d, c, az, bb, D, db, aA, r, dc, bc, aB int32
	var bd, aC, be, dd, aD, i, j, E, de, bf, df, dg, dh, di, bg, dj int32
	var F, aE, bh, aF, bi, bj, bk, bl, G, bm, aG, aH, aI, dk, dl, aJ int32
	var bn, dm, dn, do, dp, dq, bo, dr, ds, bp, dt, X, aK, Y, du, dv int32
	var aL, bq, dw, Z, br, dx, dy, dz, bs, dA, dB, dC, dD, k, dE, dF int32
	var dG, dH, dI, aa, bt, bu, y, dJ, dK, H, bv, ab, z, bw, dL, aM int32
	var dM, I, bx, by, dN, dO, dP, bz, e, g, bA, dQ, aN, dR, J, bB int32
	var bC, dS, dT, dU, bD, l, dV, dW, aO, aP, bE, bF, bG, bH, K, bI int32
	var bJ, A, s, bK, bL, bM, bN, dX, dY, dZ, ac, bO, d0, d1, ad, aQ int32
	var bP, bQ, bR, bS, bT, aR, bU, L, d2, d3, B, bV, bW, bX, bY, ae int32
	var aS, bZ, b0, n, b1, b2, b3, b4, b5, af, b6, b7, t, N, b8, d4 int32
	var o, h, d5, b9, d6, d7, d8, d9, ea, ca, aT, cb, aU, aV, cc, cd int32
	var aW, ce, eb, O, cf, ec, aX, cg, aY, ed, ch, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ag, u, P, ep, eq, Q, ci, cj, ck, er int32
	var es, R, cl, cm, C, cn, co, f, p, cp, ah, cq, cr, cs, ct, cu int32
	var cv, ai, cw, cx, aj, cy, cz, ak, cA, cB, cC, cD, cE, aZ, cF, cG int32
	var cH, al, cI, cJ, cK, cL, cM, cN, am, an, cO, cP, q, v, ao, cQ int32
	var cR, S, ap, et, eu, ev, aq, cS, cT, ar, cU, cV, cW, T, U int32
	var ew int64
	var ex, ey float64
	_, _ = c3, ev
	cX = m.G0
	b = cX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	ew = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	if l3 == 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto j
	}
	if V == 0 {
		goto F
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto G
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 37530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27185
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, W+122245, b)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	cW = m.G1
	Fn6726(m, cW+37499, 276, cW+1482)
	a = m.M
	T = b
	U = 0
l:
	m.G0 = T + 96
	return U
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 37530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 27185
	et = m.G10
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, ap+122245, b+32)
	a = m.M
	goto j
ad:
	S = w + 2
	goto g
ae:
	S = w + 3
	goto g
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	bb = b + 76
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aA = db
af:
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	if r == 0 {
		goto ag
	}
	dc = m.G5
	if r != dc {
		goto ah
	}
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bc != 0 {
		aA = bc
		goto af
	}
	aB = 0
	aD = aB
	i = aB
	j = aB
ai:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G25
	if E != de {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = m.G25
	if bf != df {
		goto ak
	}
	ex = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ey = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(ex, ey) != 0 {
		goto a
	}
r:
	bw = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[90])))
	aM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[91])))
	dM = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aM, dM)
	a = m.M
	if I == 0 {
		goto al
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		e = I
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bx + 1
	e = I
H:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto c
	}
	bA = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[90])))
	aN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[92])))
	dR = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aN, dR)
	a = m.M
	if J == 0 {
		goto am
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		l = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bB + 1
	l = J
I:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G27
	if dV == dW {
		goto an
	}
	K = l
	bI = bb
	bJ = -2147483647
	A = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	s = Fn6723(m, K, bI, bJ)
	a = m.M
	if A == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if s == 0 {
		goto c
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[93])))
	dZ = m.Env.PyDict_SetItem(m, g, dY, s)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if dZ < 0 {
		goto ap
	}
	if 1073741823 < ac {
		goto K
	}
	bO = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d1 = m.G27
	if d0 == d1 {
		goto aq
	}
	bT = -2147483646
	aR = 0
	bU = bb
	L = e
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	B = Fn6723(m, L, bU, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	Fn6709(m, aR)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	ae = 279
	if B == 0 {
		n = ae
		goto b
	}
	aS = 0
	Fn6759(m, B, aS, aS, aS)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		n = ae
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		n = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = ae
b:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1
	t = n
n:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+88))
	d4 = m.G10
	if b8 == N {
		f = N
		p = t
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d4)))
	if o == h {
		goto as
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	if b9&67108864 == 0 {
		goto at
	}
	d6 = Fn6823(m, o, h)
	a = m.M
	aX = d6
N:
	if aX == 0 {
		f = N
		p = t
		goto d
	}
as:
	cg = m.G1
	Fn6726(m, cg+37499, t, cg+1482)
	a = m.M
	Fn6824(m, D, b+92, b+88, b+84)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = m.G26
	if aY != ed {
		goto au
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		u = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
	u = c
O:
	P = 282
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[95])))
	Q = m.Env.PyUnicode_Concat(m, eq, u)
	a = m.M
	if Q != 0 {
		goto av
	}
	f = u
	p = P
d:
	cp = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD
	if ah == 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		goto t
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cu {
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv
	if cv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cE = m.G1
	Fn6726(m, cE+37499, p, cE+1482)
	a = m.M
	aZ = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cF == aZ {
		q = b
		v = aZ
		goto A
	}
	am = cF
	an = aZ
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		q = b
		v = an
		goto A
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		q = b
		v = an
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = b
	v = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if ao == 0 {
		T = q
		U = v
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		T = q
		U = v
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		T = q
		U = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	T = q
	U = v
	goto l
P:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		ay = l2
		goto ax
	}
	aw = l2
	ax = b + 64 + l2<<2
	a7 = a6
ay:
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c6 == 0 {
		S = aw
		goto g
	}
	a8 = aw + 1
	a9 = a7 + -1
	if a9 != 0 {
		aw = a8
		ax = ax + 4
		a7 = a9
		goto ay
	}
	ay = a8
ax:
	if uint32(l2+1) < 3 {
		goto m
	}
	w = ay
	x = b + 64 + ay<<2
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c7 == 0 {
		S = w
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if c8 != 0 {
		goto aA
	}
	S = w + 1
	goto g
aa:
	c4 = m.G1
	c5 = Fn6817(m, l3, a1, b+72, b+64, l2, V, c4+37530)
	a = m.M
	if c5 < 0 {
		goto j
	}
	goto P
F:
	if l2 != 2 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	goto m
G:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	cZ = m.G1
	c0 = Fn6817(m, l3, a1, b+72, b+64, l2, V, cZ+37530)
	a = m.M
	if c0 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto P
ab:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a2 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	goto G
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if c9 == 0 {
		goto ad
	}
	da = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if da == 0 {
		goto ae
	}
	ba = w + 4
	if ba != 2 {
		w = ba
		x = x + 16
		goto az
	}
	goto m
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
aF:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = be + 1
aG:
	dd = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	aD = r
	i = aC
	j = dd
	goto ai
a:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cG + 1
aH:
	cH = *(*int32)(unsafe.Add(a, uint32(D)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aD
	if al == 0 {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if i == 0 {
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	am = c
	an = c
	goto aw
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	af = 279
	if g == b5 {
		t = af
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		t = af
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		t = af
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = af
	goto n
ap:
	if 1073741823 < ac {
		goto c
	}
	b2 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
e:
	if z != 0 {
		goto a
	}
	goto r
o:
	z = int32(uint32(ab^-1) >> 31)
	goto e
E:
	if H == 0 {
		goto a
	}
	if F&2 != 0 {
		goto aI
	}
	bv = H
aJ:
	ab = bv
	goto o
aK:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = dJ - dK
	goto E
R:
	z = int32(uint32(bo^-1) >> 31)
	goto e
h:
	if 0 <= y {
		z = y
		goto e
	}
	n = 278
	goto b
f:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if k != 0 {
		goto aL
	}
	n = 278
	goto b
aj:
	di = m.G24
	if E != di {
		goto aM
	}
	if c == d {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G24
	if bg != dj {
		goto aN
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != aE {
		goto aO
	}
	G = int32(uint32(F) >> 3)
aP:
	if G == 0 {
		goto a
	}
	if G == 1 {
		goto aK
	}
	bm = G<<2 + 8
	aG = G
	aH = c + bm
	aI = d + bm
aQ:
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	dl = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dk - dl
	if uint32(aG) < 2 {
		H = aJ
		goto E
	}
	bn = -4
	if aJ == 0 {
		aG = aG + -1
		aH = aH + bn
		aI = aI + bn
		goto aQ
	}
	H = aJ
	goto E
ak:
	dg = m.G24
	if bf != dg {
		goto f
	}
	dh = Fn6858(m, c, d)
	a = m.M
	y = dh
	goto h
aM:
	do = m.G26
	if E != do {
		goto aR
	}
	if c == d {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = m.G26
	if dp != dq {
		goto f
	}
	bo = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if bo != -1 {
		goto R
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto R
	}
	n = 278
	goto b
aN:
	dm = m.G25
	if bg != dm {
		goto f
	}
	dn = Fn6859(m, c, d)
	a = m.M
	y = dn
	goto h
aO:
	bh = 3
	aF = F & bh
	bi = aE & bh
	if !(uint32(aF) <= uint32(bi)) {
		ab = -1
		goto o
	}
	if !(uint32(bi) <= uint32(aF)) {
		ab = 1
		goto o
	}
	bj = 3
	bk = int32(uint32(F) >> (uint(bj) % 32))
	bl = (bk - int32(uint32(aE)>>(uint(bj)%32))) * (1 - aF)
	if bl != 0 {
		ab = bl
		goto o
	}
	G = bk
	goto aP
aR:
	ds = m.G30
	if E != ds {
		goto aS
	}
	if c == d {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = m.G30
	if bp != dt {
		goto aT
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X < aK {
		goto aU
	}
	Y = aK
aV:
	if Y != 0 {
		goto aW
	}
	if X != 0 {
		goto a
	}
	goto r
aS:
	dz = m.G31
	if E != dz {
		goto f
	}
	if c == d {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G31
	if bs != dA {
		goto aX
	}
	dB = Fn6861(m, c, d)
	a = m.M
	z = dB
	goto e
aT:
	dx = m.G31
	if bp != dx {
		goto f
	}
	dy = Fn6860(m, c, d)
	a = m.M
	z = dy
	goto e
aW:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aL = du - dv
	if Y < 2 {
		Z = aL
		goto S
	}
	if aL != 0 {
		Z = aL
		goto S
	}
	bq = 16
	dw = m.Env.Memcmp(m, c+bq, d+bq, Y)
	a = m.M
	Z = dw
S:
	if Z != 0 {
		goto aY
	}
	br = X - aK
aZ:
	if br <= -1 {
		goto r
	}
	goto a
aU:
	Y = X
	goto aV
aY:
	br = Z
	goto aZ
aX:
	dC = m.G30
	if bs != dC {
		goto f
	}
	dD = Fn6862(m, c, d)
	a = m.M
	z = dD
	goto e
aL:
	dE = m.G22
	if k == dE {
		goto T
	}
	dF = m.G21
	if k == dF {
		goto T
	}
	dG = m.G5
	if k != dG {
		goto a0
	}
T:
	dH = m.G22
	aa = base.B2i32(k == dH)
a1:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		y = aa
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		y = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = aa
	goto h
a0:
	dI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aa = dI
	goto a1
aI:
	bv = 0 - H
	goto aJ
al:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto U
	}
	dN = m.G13
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, by, dO)
	a = m.M
	if dP != 0 {
		goto a2
	}
	n = 279
	goto b
U:
	bz = Fn6733(m, aM)
	a = m.M
	if bz != 0 {
		e = bz
		goto H
	}
	n = 279
	goto b
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
am:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto a3
	}
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bC, dT)
	a = m.M
	if dU == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bD = Fn6733(m, aN)
	a = m.M
	if bD == 0 {
		goto c
	}
	l = bD
	goto I
an:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bE {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bE + 1
a4:
	bF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bF {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bF + 1
a5:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto V
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	K = aO
	bI = b + 72
	bJ = 2
	A = aP
	goto ao
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bP {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bP + 1
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bQ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bQ + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	bT = 3
	aR = aQ
	bU = b + 72
	L = ad
	goto ar
at:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	if -1 < d8 {
		goto p
	}
	if -1 < b9 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if d9&1073741824 == 0 {
		goto p
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ea&64 == 0 {
		goto p
	}
	ca = 1
	if o == h {
		O = ca
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if aT == 0 {
		goto a8
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 1 <= cb {
		goto a9
	}
	cf = 0
ba:
	aX = cf
	goto N
p:
	ec = m.Env.PyErr_GivenExceptionMatches(m, o, h)
	a = m.M
	aX = ec
	goto N
i:
	cf = O
	goto ba
a8:
	aW = o
bb:
	if aW == 0 {
		goto bc
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if ce != h {
		aW = ce
		goto bb
	}
	O = ca
	goto i
a9:
	aU = aT + 16
	aV = cb + -1
bd:
	cc = *(*int32)(unsafe.Add(a, uint32(aU)))
	cd = base.B2i32(cc == h)
	if cc == h {
		O = cd
		goto i
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV + -1
		goto bd
	}
	O = cd
	goto i
bc:
	eb = m.G15
	O = base.B2i32(h == eb)
	goto i
au:
	ee = m.G24
	if aY != ee {
		goto be
	}
	ef = m.G24
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ag = eh
X:
	if ag == 0 {
		f = N
		p = 282
		goto d
	}
	u = ag
	goto O
be:
	ei = m.G25
	if aY == ei {
		ej = m.G25
		ek = *(*int32)(unsafe.Add(a, uint32(ej)+44))
		el = m.T0[ek].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ag = el
		goto X
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[96])))
	eo = m.Env.PyObject_Format(m, c, en)
	a = m.M
	ag = eo
	goto X
av:
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	er = m.G10
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	R = Fn6723(m, es, b+76, -2147483647)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if R == 0 {
		f = ck
		p = P
		goto d
	}
	C = 0
	Fn6759(m, R, C, C, C)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		f = C
		p = P
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		f = C
		p = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = C
	p = P
	goto d
}
func Fn7731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, as, dk, at, au, aT, av, aU, aw, aV, ax, aW, ay, dl, dm int32
	var aX, dn, aY, do, aZ, Y, a0, dp, a1, dq, a2, Z, dr, az, ds, aA int32
	var aa, a3, a4, ab, a5, aB, aC, aD, a6, aE, a7, dt, a8, du, a9, aF int32
	var dv, ba, dw, bb, C, dx, bc, bd, dy, dz, dA, D, E, be, dB, e int32
	var dC, aG, dD, F, bf, bg, dE, dF, dG, bh, j, dH, bi, dI, bj, dJ int32
	var dK, i, bk, bl, bm, dL, bn, dM, bo, dN, dO, u, dP, dQ, aH, aI int32
	var bp, bq, br, bs, G, v, bt, bu, bv, f, bw, bx, by, bz, bA, bB int32
	var bC, dR, aJ, dS, H, bD, bE, dT, dU, dV, bF, k, dW, bG, dX, bH int32
	var dY, dZ, l, bI, bJ, d0, d1, aK, aL, bK, bL, bM, bN, w, I, bO int32
	var bP, bQ, c, bR, bS, bT, bU, bV, d2, d3, bW, bX, ac, bY, d4, bZ int32
	var aM, b0, b1, J, d5, d6, d7, d8, aN, b2, b3, b4, d9, ea, eb, ad int32
	var b5, aO, b6, b7, aP, b8, K, L, b9, ca, h, cb, cc, ec, aQ, n int32
	var N, ed, ee, cd, ce, cf, cg, ch, d, g, ci, cj, ef, ck, eg, cl int32
	var eh, ei, cm, ej, ek, el, em, cn, co, cp, en, cq, eo, cr, ep, eq int32
	var er, es, cs, et, ct, eu, cu, ev, ew, o, ex, cv, ey, cw, ez, eA int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, eB, cG, cH, eC, eD, eE, cI int32
	var cJ, cK, aR, aS, cL, cM, cN, O, P, Q, R, cO, cP, S, T, U int32
	var ae, af, ag, cQ, cR, ah, V, cS, ai, x, y, z, A, cT, cU, p int32
	var q, r, cV, W, s, t, cW, cX, cY, cZ, B, aj, c0, c1, ak, c2 int32
	var c3, al, c4, c5, am, c6, c7, c8, an, eF, eG, eH, ao, c9, da, ap int32
	var db, dc, aq, dd, de, ar, df, dg, dh, X int32
	var di, eI, eJ int64
	_, _, _, _, _, _ = dx, dA, d8, eb, eE, eH
	dj = m.G0
	b = dj - 160
	m.G0 = b
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	as = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	eI = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	if l3 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto i
	}
	if at == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 45165
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27185
	dx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto af
	}
	bc = C + 6388
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 2 {
		goto ah
	}
	bd = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, C+122245, b)
	a = m.M
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap == 0 {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dd {
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = de
	if de != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ar == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	dh = m.G1
	Fn7562(m, dh+45139, 950, dh+2283)
	a = m.M
	X = 0
d:
	m.G0 = b + 160
	return X
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c9 {
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = da
	if da != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 45165
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 27185
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, an+122245, b+80)
	a = m.M
	goto i
b:
	be = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	e = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100])))
	aG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[101])))
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dC, aG, dD)
	a = m.M
	if F == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		j = F
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
	j = F
C:
	dH = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[102])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bj == 0 {
		goto ak
	}
	dJ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, bi)
	a = m.M
	i = dJ
al:
	if i != 0 {
		goto am
	}
	bk = 0
	O = j
	P = bk
	Q = 971
	R = bk
D:
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		S = P
		T = Q
		U = R
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		S = P
		T = Q
		U = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	S = P
	T = Q
	U = R
m:
	if S == 0 {
		ah = T
		V = U
		goto n
	}
	ae = S
	af = T
	ag = U
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		ah = af
		V = ag
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		ah = af
		V = ag
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ah = af
	V = ag
n:
	cS = m.G1
	Fn7562(m, cS+45139, ah, cS+2283)
	a = m.M
	ai = 0
	if V == ai {
		B = ai
		goto E
	}
	W = ai
	s = ai
	t = V
e:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if s == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	B = W
E:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aj == 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto p
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ak == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if al == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		X = B
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		X = B
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c7
	if c7 != 0 {
		X = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	X = B
	goto d
w:
	aA = 0
	switch l2 + -2 {
	case 0:
		aB = aA
		aC = aA
		goto G
	case 1:
		a4 = aA
		goto H
	case 2:
		goto ao
	default:
		goto ae
	}
x:
	ay = 0
	dl = m.G1
	dm = Fn7687(m, l3, l1+l2<<2, b+112, ay, b+144, l2, at, dl+45165, ay)
	a = m.M
	if dm < ay {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aX != 0 {
		Y = aX
		goto ap
	}
	dn = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aY {
		goto aq
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aY + 1
aq:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	Y = aZ
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a0 != 0 {
		Z = a0
		goto ar
	}
	dp = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a1 {
		goto as
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a1 + 1
as:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	Z = a2
ar:
	if 1 < uint32(l2) {
		D = Y
		E = Z
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dr == 0 {
		c8 = l2
		goto B
	}
	az = l2 + 1
	if az == 2 {
		D = Y
		E = Z
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b+144+az<<2)))
	if ds == 0 {
		c8 = az
		goto B
	}
	D = Y
	E = Z
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	goto x
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	goto y
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	goto z
ad:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	goto A
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	if aB != 0 {
		aF = aB
		goto az
	}
	dt = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < a8 {
		goto aA
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = a8 + 1
aA:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	aF = a9
az:
	if aC != 0 {
		D = aF
		E = aC
		goto b
	}
	dv = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ba {
		goto aB
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = ba + 1
aB:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bb
	D = aF
	E = bb
	goto b
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	aB = ab
	aC = a4
	goto G
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	a4 = aa
	goto H
af:
	bc = C + 6849
	goto ag
ah:
	bd = 2
	goto ai
a:
	cV = m.G1
	Fn7562(m, cV+45139, p, cV+2283)
	a = m.M
	W = 0
	s = q
	t = r
	goto e
s:
	p = 972
	q = 0
	r = f
	goto a
f:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cT {
		p = x
		q = y
		r = z
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cU
	if cU != 0 {
		p = x
		q = y
		r = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = x
	q = y
	r = z
	goto a
I:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	cN = 972
	if aR == 0 {
		S = aS
		T = cN
		U = f
		goto m
	}
	O = aR
	P = aS
	Q = cN
	R = f
	goto D
K:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	eB = Fn7697(m)
	a = m.M
	if eB != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	cG = m.G1
	if n != 0 {
		goto aF
	}
	cH = 27185
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG + cH
	eC = m.G17
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, cG+52540, b+64)
	a = m.M
aE:
	cI = 0
	if n != 0 {
		aR = cI
		aS = cI
		goto I
	}
	cJ = m.G1
	Fn7562(m, cJ+45139, 972, cJ+2283)
	a = m.M
	cK = 0
	W = cK
	s = cK
	t = f
	goto e
M:
	if cp != 0 {
		goto g
	}
	en = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[104])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eo)+76))
	if cr == 0 {
		goto aH
	}
	ep = m.G21
	eq = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, e, cq, ep)
	a = m.M
	cs = eq
aI:
	if 0 <= cs {
		goto aJ
	}
	p = 975
	q = d
	r = g
	goto a
t:
	co = m.G1
	Fn7562(m, co+45139, 971, co+2283)
	a = m.M
	B = 0
	goto E
aj:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dE = m.G13
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bg, dF)
	a = m.M
	if dG == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bh = Fn7565(m, aG)
	a = m.M
	if bh == 0 {
		goto t
	}
	j = bh
	goto C
ak:
	dK = m.Env.PyObject_GetAttr(m, j, bi)
	a = m.M
	i = dK
	goto al
am:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dL = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[103])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bo == 0 {
		goto aL
	}
	dN = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	u = dN
aM:
	if u != 0 {
		goto aN
	}
	ae = i
	af = 971
	ag = 0
	goto an
aL:
	dO = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	u = dO
	goto aM
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dQ = m.G27
	if dP == dQ {
		goto aO
	}
	G = i
	v = 0
	bt = b + 116
	bu = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	bv = 0
	f = Fn7547(m, G, bt, bu, bv)
	a = m.M
	if v == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	if f == 0 {
		goto t
	}
	bC = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[100])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[105])))
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aJ, dS)
	a = m.M
	if H == 0 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	k = H
Q:
	dW = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[106])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bH == 0 {
		goto aR
	}
	dY = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	l = dY
aS:
	if l != 0 {
		goto aT
	}
	O = k
	P = 0
	Q = 972
	R = f
	goto D
aO:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq + 1
aV:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	G = aH
	v = aI
	bt = b + 112
	bu = 3
	goto aP
aQ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aW
	}
	dT = m.G13
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bE, dU)
	a = m.M
	if dV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bF = Fn7565(m, aJ)
	a = m.M
	if bF == 0 {
		goto s
	}
	k = bF
	goto Q
aR:
	dZ = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	l = dZ
	goto aS
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = m.G27
	if d0 == d1 {
		goto aX
	}
	w = 0
	I = l
	bO = b + 112 | 4
	bP = -2147483645
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	bQ = 0
	c = Fn7547(m, I, bO, bP, bQ)
	a = m.M
	if w == bQ {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	if c == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G29
	if bV == d2 {
		goto aZ
	}
	d3 = m.G28
	if bV != d3 {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW != 2 {
		J = bW
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		bZ = bX
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = d4
a1:
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b0 <= 1073741823 {
		b7 = b0
		aP = aM
		b8 = ac
		goto V
	}
	K = aM
	L = ac
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		d = K
		g = L
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca == 0 {
		cf = K
		cg = c
		ch = L
		goto X
	}
	d = K
	g = L
h:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	ef = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[103])))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if cl == 0 {
		goto a2
	}
	eh = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, e, ck, g)
	a = m.M
	cm = eh
a3:
	if 0 <= cm {
		goto a4
	}
	p = 973
	q = d
	r = g
	goto a
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
a5:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bL + 1
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	w = aL
	I = aK
	bO = b + 112
	bP = 4
	goto aY
X:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	d = cf
	g = ch
	goto h
a7:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	n = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto a8
	}
	cD = 0
	goto K
ab:
	x = 972
	y = 0
	z = f
	A = c
	goto f
a0:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto a7
	}
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
	K = aP
	L = b8
	goto W
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5 + 1
ba:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= b6 {
		K = aO
		L = ad
		goto W
	}
	b7 = b6
	aP = aO
	b8 = ad
	goto V
U:
	if J < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	d5 = m.G1
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, d5+122329, b+32)
	a = m.M
	goto ab
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 == 2 {
		goto a9
	}
	J = b1
	goto U
bb:
	aN = 0
	b2 = 972
	if J < aN {
		x = b2
		y = aN
		z = f
		A = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	b3 = m.G1
	if J == 1 {
		goto bc
	}
	b4 = 27185
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + b4
	d9 = m.G17
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, b3+52540, b+48)
	a = m.M
	x = b2
	y = aN
	z = f
	A = c
	goto f
bc:
	b4 = 122704
	goto bd
a8:
	N = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if N == 0 {
		cD = 1
		goto K
	}
	ed = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ee = Fn7701(m, ed, 2)
	a = m.M
	if ee < 0 {
		aR = h
		aS = N
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		d = N
		g = n
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		d = N
		g = n
		goto h
	}
	cf = N
	cg = h
	ch = n
	goto X
a2:
	ei = m.Env.PyObject_SetAttr(m, e, ck, g)
	a = m.M
	cm = ei
	goto a3
a4:
	ej = m.G22
	if d == ej {
		goto ac
	}
	ek = m.G21
	if d == ek {
		goto ac
	}
	el = m.G5
	if d != el {
		goto be
	}
ac:
	em = m.G22
	cp = base.B2i32(d == em)
	goto M
be:
	cn = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cn {
		cp = cn
		goto M
	}
	p = 974
	q = d
	r = g
	goto a
g:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB <= 1073741823 {
		goto bf
	}
	W = cA
	s = d
	t = g
	goto e
aH:
	er = m.G21
	es = m.Env.PyObject_SetAttr(m, e, cq, er)
	a = m.M
	cs = es
	goto aI
aJ:
	et = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[103])))
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cu == 0 {
		goto bg
	}
	ev = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	o = ev
bh:
	if o != 0 {
		goto bi
	}
	p = 976
	q = d
	r = g
	goto a
bg:
	ew = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	o = ew
	goto bh
bi:
	ex = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[107])))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if cw == 0 {
		goto bj
	}
	ez = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, e, cv, o)
	a = m.M
	cx = ez
bk:
	if 0 <= cx {
		goto bl
	}
	x = 976
	y = d
	z = g
	A = o
	goto f
bj:
	eA = m.Env.PyObject_SetAttr(m, e, cv, o)
	a = m.M
	cx = eA
	goto bk
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
bf:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	W = cC
	s = d
	t = g
	goto e
aF:
	cH = 122704
	goto aG
}
func Fn8308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, aH, cK, Z, aI, aq, aJ, ar, aK, cL, cM, as, aL, at, aM int32
	var aa, cN, cO, cP, cQ, cR, aN, au, av, aO, cS, aP, aQ, aw, D, E int32
	var cT, cU, cV, cW, aR, cX, aS, ax, c, cY, aT, cZ, c0, ab, aU, e int32
	var ay, aV, c1, aW, c2, aX, c3, c4, n, aY, aZ, c5, c6, f, a0, az int32
	var a1, a2, a3, aA, c7, c8, a4, c9, a5, da, db, p, a6, a7, a8, a9 int32
	var ba, dc, dd, de, df, q, bb, bc, bd, be, F, bf, dg, dh, di, ac int32
	var bg, bh, bi, dj, dk, aB, d, bj, bk, dl, dm, bl, dn, bm, do, dp int32
	var y, dq, bn, dr, bo, bp, ds, bq, dt, br, du, dv, z, dw, bs, dx int32
	var bt, bu, bv, dy, aC, dz, O, bw, bx, dA, dB, dC, dD, dE, by, bz int32
	var bA, bB, bC, o, dF, bD, dG, bE, dH, dI, k, dJ, bF, bG, dK, A int32
	var bH, dL, dM, P, bI, bJ, bK, bL, bM, bN, bO, dN, Q, ad, r, ae int32
	var aD, bP, bQ, bR, aE, bS, bT, bU, bV, G, dO, dP, aF, aG, bW, bX int32
	var bY, bZ, R, b0, H, b1, l, b2, b3, b4, b5, b6, b7, b8, dQ, dR int32
	var b9, dS, ca, dT, dU, B, dV, dW, cb, cc, dX, cd, dY, ce, dZ, d0 int32
	var C, d1, d2, cf, cg, d3, s, d4, d5, d6, d7, af, ch, ci, d8, t int32
	var u, v, w, cj, ck, cl, cm, cn, co, g, h, i, j, I, J, K int32
	var L, N, cp, ag, ah, ai, aj, ak, cq, cr, S, T, U, V, W, cs int32
	var ct, cu, cv, cw, cx, cy, cz, x, al, cA, cB, am, cC, cD, X, an int32
	var d9, ea, eb, ao, cE, cF, ap, cG, cH, cI, Y int32
	var ec int64
	_, _ = cP, eb
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aH = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	ec = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	if l3 == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto e
	}
	if Z == 0 {
		goto t
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto u
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 80347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 27185
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aa+122245, b)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	cI = m.G1
	Fn8000(m, cI+80307, 2474, cI+3548)
	a = m.M
	Y = 0
g:
	m.G0 = b + 80
	return Y
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 80347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 27185
	d9 = m.G10
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, an+122245, b+32)
	a = m.M
	goto e
T:
	X = D + 2
	goto d
U:
	X = D + 3
	goto d
h:
	cX = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[110])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aT == 0 {
		goto V
	}
	cZ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	ab = cZ
W:
	if ab != 0 {
		goto X
	}
	aU = m.G1
	Fn8000(m, aU+80307, 2484, aU+3548)
	a = m.M
	x = 0
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		Y = x
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cC {
		Y = x
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	if cD != 0 {
		Y = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Y = x
	goto g
v:
	aN = (2 - l2) & 3
	if aN == 0 {
		aw = l2
		goto Y
	}
	au = l2
	av = b + 72 + l2<<2
	aO = aN
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	if cS == 0 {
		X = au
		goto d
	}
	aP = au + 1
	aQ = aO + -1
	if aQ != 0 {
		au = aP
		av = av + 4
		aO = aQ
		goto Z
	}
	aw = aP
Y:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = aw
	E = b + 72 + aw<<2
aa:
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if cT == 0 {
		X = D
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if cU != 0 {
		goto ab
	}
	X = D + 1
	goto d
Q:
	cQ = m.G1
	cR = Fn8137(m, l3, aI, b+56, b+72, l2, Z, cQ+80347)
	a = m.M
	if cR < 0 {
		goto e
	}
	goto v
t:
	if l2 != 2 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aL + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aM + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	goto h
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	cL = m.G1
	cM = Fn8137(m, l3, aI, b+56, b+72, l2, Z, cL+80347)
	a = m.M
	if cM < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
R:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto u
ab:
	cV = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cV == 0 {
		goto T
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if cW == 0 {
		goto U
	}
	aR = D + 4
	if aR != 2 {
		D = aR
		E = E + 16
		goto aa
	}
	goto h
V:
	c0 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	ab = c0
	goto W
X:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto ag
	}
	ay = 0
	Q = ab
	ad = ay
	r = ay
	ae = ay
	aD = 2484
w:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if r == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto j
	}
	aE = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		bT = aE
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS
ah:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	bV = m.G1
	Fn8000(m, bV+80307, aD, bV+3548)
	a = m.M
	G = 0
	if e != 0 {
		ag = ad
		ah = G
		ai = ae
		aj = G
		ak = G
		goto k
	}
	S = G
	T = ad
	U = G
	V = G
	W = ae
ai:
	if T == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if V == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto p
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if U == 0 {
		x = S
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		x = S
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		x = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = S
	goto i
k:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	S = ak
	T = ag
	U = aj
	V = ah
	W = ai
	goto ai
b:
	cp = m.G1
	Fn8000(m, cp+80307, N, cp+3548)
	a = m.M
	ag = I
	ah = J
	ai = K
	aj = L
	ak = aY
	goto k
a:
	I = g
	J = h
	K = i
	L = 0
	N = j
	goto b
z:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	g = f
	h = cm
	i = cn
	j = co
	goto a
c:
	cj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cj {
		g = f
		h = u
		i = v
		j = w
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ck
	if ck != 0 {
		g = f
		h = u
		i = v
		j = w
		goto a
	}
	cl = t
	cm = u
	cn = v
	co = w
	goto z
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dP = m.G27
	if dO == dP {
		goto ak
	}
	R = o
	b0 = b + 60
	H = 0
	b1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	l = Fn7993(m, R, b0, b1)
	a = m.M
	if H == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	b8 = 0
	dQ = m.G5
	if l != 0 {
		goto am
	}
	I = dQ
	J = 0
	K = d
	L = b8
	N = 2496
	goto b
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	c1 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[111])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aX == 0 {
		goto ao
	}
	c3 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	n = c3
ap:
	aY = 0
	if n == aY {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = m.Env.PyObject_VectorcallMethod(m, c6, b+56, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto r
	}
	az = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		a2 = az
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1
as:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if f != 0 {
		goto at
	}
aq:
	aA = 0
	g = aA
	h = aA
	i = aA
	j = 2485
	goto a
ao:
	c4 = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	n = c4
	goto ap
at:
	c7 = m.G5
	if f == c7 {
		goto au
	}
	c8 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[113])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a5 == 0 {
		goto av
	}
	da = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	p = da
aw:
	if p != 0 {
		goto ax
	}
	a6 = 0
	g = f
	h = a6
	i = a6
	j = 2487
	goto a
s:
	dF = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[114])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bE == 0 {
		goto ay
	}
	dH = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	k = dH
az:
	dJ = m.G5
	bF = 2496
	if k != 0 {
		goto aA
	}
	Q = o
	ad = dJ
	r = 0
	ae = d
	aD = bF
	goto w
C:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		g = f
		h = q
		i = bf
		j = be
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	bB = 2488
	bC = 0
	if bA != 0 {
		g = f
		h = q
		i = bC
		j = bB
		goto a
	}
	cl = F
	cm = q
	cn = bC
	co = bB
	goto z
au:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = 0
	d = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), aB)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	dl = m.G5
	if d != 0 {
		goto aC
	}
	g = dl
	h = aB
	i = 0
	j = 2490
	goto a
av:
	db = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	p = db
	goto aw
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)+56))
	if a9 == 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if ba == 0 {
		goto E
	}
	dc = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, p, e)
	a = m.M
	q = dc
F:
	if q != 0 {
		goto aD
	}
	bb = 0
	t = p
	u = bb
	v = bb
	w = 2487
	goto c
E:
	if a8 == 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if dd != 0 {
		de = Fn8004(m, p, e)
		a = m.M
		q = de
		goto F
	}
aE:
	df = Fn8005(m, p, e)
	a = m.M
	q = df
	goto F
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	be = 2488
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g = f
		h = q
		i = 0
		j = be
		goto a
	}
	bf = 0
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[116])))
	di = m.Env.PyDict_SetItem(m, F, dh, q)
	a = m.M
	if di < bf {
		goto C
	}
	ac = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ac == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = f
	bh = 0
	ag = f
	ah = q
	ai = bh
	aj = bh
	ak = ac
	goto k
aC:
	dm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[111])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bm == 0 {
		goto aG
	}
	do = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	y = do
aH:
	dq = m.G5
	if y != 0 {
		goto aI
	}
	g = dq
	h = aB
	i = d
	j = 2493
	goto a
aG:
	dp = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	y = dp
	goto aH
aI:
	bn = 0
	dr = m.Env.PyObject_SetItem(m, y, e, d)
	a = m.M
	if !(bn <= dr) {
		t = y
		u = bn
		v = d
		w = 2493
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	ds = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[117])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if br == 0 {
		goto aJ
	}
	du = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	z = du
aK:
	dw = m.G5
	if z != 0 {
		goto aL
	}
	g = dw
	h = 0
	i = d
	j = 2494
	goto a
aJ:
	dv = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	z = dv
	goto aK
aL:
	bs = 0
	dx = m.Env.PyObject_SetItem(m, z, d, e)
	a = m.M
	if !(bs <= dx) {
		t = z
		u = bs
		v = d
		w = 2494
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	bv = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[119])))
	dz = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aC, dz)
	a = m.M
	if O == 0 {
		goto aM
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		o = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bw + 1
	o = O
	goto s
aM:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto J
	}
	dA = m.G13
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.G5
	dD = m.Env.PyErr_GivenExceptionMatches(m, bx, dB)
	a = m.M
	if dD != 0 {
		goto aN
	}
	g = dC
	h = 0
	i = d
	j = 2496
	goto a
J:
	dE = m.G5
	by = Fn8003(m, aC)
	a = m.M
	if by != 0 {
		o = by
		goto s
	}
	g = dE
	h = 0
	i = d
	j = 2496
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ay:
	dI = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	k = dI
	goto az
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	dK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[120])))
	if A == 0 {
		bO = k
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
aQ:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[121])))
	P = m.Env.PyObject_VectorcallMethod(m, dM, b+56, int32(-2147483647), A)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if P != 0 {
		goto aj
	}
	bO = 0
aP:
	dN = m.G5
	Q = o
	ad = dN
	r = bO
	ae = d
	aD = bF
	goto w
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW + 1
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	R = aF
	b0 = b + 56
	H = aG
	b1 = 2
	goto al
am:
	dR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[113])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if ca == 0 {
		goto aT
	}
	dT = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	B = dT
aU:
	dV = m.G5
	if B != 0 {
		goto aV
	}
	I = dV
	J = l
	K = d
	L = b8
	N = 2497
	goto b
aT:
	dU = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	B = dU
	goto aU
aV:
	dW = m.Env.PyObject_SetItem(m, B, e, l)
	a = m.M
	if !(0 <= dW) {
		t = B
		u = l
		v = d
		w = 2497
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	dX = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[122])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ce == 0 {
		goto aW
	}
	dZ = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, c, cd)
	a = m.M
	C = dZ
aX:
	d1 = m.G5
	if C != 0 {
		goto aY
	}
	I = d1
	J = l
	K = d
	L = 0
	N = 2498
	goto b
aW:
	d0 = m.Env.PyObject_GetAttr(m, c, cd)
	a = m.M
	C = d0
	goto aX
aY:
	d2 = m.Env.PyObject_SetItem(m, C, l, d)
	a = m.M
	if !(0 <= d2) {
		t = C
		u = l
		v = d
		w = 2498
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cf {
		goto P
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	if cg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	d3 = m.G5
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		I = d3
		J = l
		K = d
		L = 0
		N = 2499
		goto b
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[116])))
	d6 = m.Env.PyDict_SetItem(m, s, d5, l)
	a = m.M
	if !(0 <= d6) {
		t = s
		u = l
		v = d
		w = 2499
		goto c
	}
	d7 = m.G5
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af == 0 {
		I = d7
		J = l
		K = d
		L = s
		N = 2500
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = d
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = s
	d8 = m.G5
	ag = d8
	ah = l
	ai = d
	aj = s
	ak = af
	goto k
}
func Fn9654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, aP, cV, an, ao, aQ, cW, cX, aR, cY, aS, cZ, aT, ap, c0 int32
	var U, c1, c2, c3, V, aU, aV, aq, aW, c4, aX, c5, aY, v, c, h int32
	var c6, aZ, c7, a0, c8, W, c9, da, db, X, a1, a2, a3, dc, i, a4 int32
	var ar, dd, a5, de, a6, df, dg, w, Y, a7, a8, a9, dh, ba, di, as int32
	var dj, K, bb, bc, dk, dl, dm, at, au, bd, be, av, dn, do, aw, bf int32
	var bg, bh, Z, bi, r, bj, dp, ax, dq, L, bk, bl, dr, ds, dt, bm int32
	var g, e, ay, bn, du, C, dv, bo, dw, bp, dx, dy, bq, br, bs, bt int32
	var dz, dA, dB, dC, s, bu, bv, bw, bx, by, az, dD, dE, D, bz, bA int32
	var dF, dG, aa, aA, bB, bC, bD, bE, E, N, bF, bG, d, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, dH, F, dI, aB, x, dJ, bP, aC, bQ, aD, bR int32
	var dK, ab, y, z, bS, dL, aE, dM, O, bT, bU, dN, dO, dP, bV, aF int32
	var bW, p, bX, bY, bZ, b0, dQ, dR, dS, dT, t, b1, b2, b3, ac, aG int32
	var b4, b5, b6, b7, b8, b9, aH, ad, dU, dV, dW, dX, ca, f, cb, dY int32
	var dZ, d0, d1, cc, cd, ce, cf, d2, d3, cg, ch, ci, cj, ck, aI, cl int32
	var cm, aJ, cn, co, cp, cq, cr, d4, d5, ae, d6, d7, P, cs, ct, cu int32
	var G, af, cv, cw, d8, d9, ea, eb, ec, ed, H, cx, cy, Q, R, ag int32
	var cz, cA, cB, cC, cD, aK, aL, aM, ah, ai, cE, j, k, l, n, aj int32
	var cF, cG, cH, cI, q, I, J, ak, cJ, cK, cL, cM, cN, aN, aO, A int32
	var B, cO, cP, o, u, al, cQ, cR, am, cS, cT, S, T int32
	var ee int64
	_, _ = c3, db
	cU = m.G0
	b = cU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aP = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	ee = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	if l3 == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto i
	}
	if an == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 70269
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 122704
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, W+122245, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	a3 = m.G1
	Fn9512(m, a3+70245, 92, a3+2533)
	a = m.M
	S = b
	T = 0
e:
	m.G0 = S + 112
	return T
v:
	a4 = 93
	ar = 0
	if i == ar {
		ah = ar
		ai = a4
		goto f
	}
	dd = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[125])))
	de = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a6 == 0 {
		goto ab
	}
	df = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	w = df
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto ad
	}
	if 1073741823 < Y {
		goto w
	}
	a7 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dh = m.G5
	if w != dh {
		goto ae
	}
	ba = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[126])))
	as = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[127])))
	dj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, di, as, dj)
	a = m.M
	if K == 0 {
		goto af
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bb + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	r = K
ah:
	bj = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[126])))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[128])))
	dq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ax, dq)
	a = m.M
	if L == 0 {
		goto ai
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		g = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bk + 1
	g = L
y:
	e = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	ay = 94
	bn = 0
	if e != 0 {
		goto aj
	}
	j = g
	k = bn
	l = 0
	n = ay
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if j == 0 {
		q = k
		I = l
		J = n
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		q = k
		I = l
		J = n
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		q = k
		I = l
		J = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = k
	I = l
	J = n
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto l
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	cN = m.G1
	Fn9512(m, cN+70245, J, cN+2533)
	a = m.M
	aN = 0
	aO = I
ak:
	if aO == 0 {
		o = b
		u = aN
		goto g
	}
	A = aN
	B = aO
h:
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		o = b
		u = A
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	if cP != 0 {
		o = b
		u = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = b
	u = A
g:
	al = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if al == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if am == 0 {
		S = o
		T = u
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		S = o
		T = u
		goto e
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		S = o
		T = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = o
	T = u
	goto e
al:
	dc = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	i = dc
	goto v
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[129])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a0 == h {
		goto al
	}
	c8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	i = c8
	goto v
t:
	if l2 != 1 {
		goto aa
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	c4 = m.G21
	aX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aX {
		goto an
	}
	c5 = m.G21
	*(*int32)(unsafe.Add(a, uint32(c5))) = aX + 1
an:
	aY = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	v = aY
	goto o
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
u:
	cW = m.G1
	cX = Fn9645(m, l3, l1+l2<<2, b+64, b+56, l2, an, cW+70269)
	a = m.M
	if cX < 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR != 0 {
		ap = aR
		goto ao
	}
	cY = m.G21
	aS = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aS {
		goto ap
	}
	cZ = m.G21
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aS + 1
ap:
	aT = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	ap = aT
ao:
	if l2 != 0 {
		v = ap
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c0 != 0 {
		v = ap
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 70269
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 122704
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, U+122245, b+32)
	a = m.M
	goto i
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	goto u
f:
	cE = 0
	j = cE
	k = ah
	l = cE
	n = ai
	goto a
ab:
	dg = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	w = dg
	goto ac
z:
	ah = 0
	ai = 94
	goto f
p:
	j = 0
	k = aK
	l = aL
	n = aM
	goto a
A:
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	aK = 0
	aL = cC
	aM = cD
	goto p
ad:
	if 1073741823 < Y {
		ah = ar
		ai = a4
		goto f
	}
	bh = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	Z = 0
	bi = 93
	if bh != 0 {
		j = Z
		k = Z
		l = Z
		n = bi
		goto a
	}
	cB = i
	cC = Z
	cD = bi
	goto A
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ar:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, do, b+64, int32(-2147483647), av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aw != 0 {
		o = b
		u = aw
		goto g
	}
	ah = av
	ai = 103
	goto f
af:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto C
	}
	dk = m.G13
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bc, dl)
	a = m.M
	if dm != 0 {
		goto as
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	q = at
	I = at
	J = 94
	goto b
C:
	au = Fn9515(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if au != 0 {
		r = au
		goto ah
	}
	bd = 0
	q = bd
	I = bd
	J = 94
	goto b
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ai:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto at
	}
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bl, ds)
	a = m.M
	if dt == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bm = Fn9515(m, ax)
	a = m.M
	if bm == 0 {
		goto z
	}
	g = bm
	goto y
aj:
	du = m.G24
	C = *(*int32)(unsafe.Add(a, uint32(du)))
	if C < 1073741824 {
		goto au
	}
	dv = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dv
av:
	dw = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dw
D:
	dy = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dy
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto E
	}
	dz = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	s = dz
F:
	if s != 0 {
		goto aw
	}
	j = g
	k = bn
	l = 0
	n = ay
	goto a
ax:
	bp = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(bp))) = C + 2
	if 1073741821 < C {
		goto D
	}
	dx = m.G24
	*(*int32)(unsafe.Add(a, uint32(dx))) = C + 3
	goto D
au:
	bo = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo))) = C + 1
	if C != 1073741823 {
		goto ax
	}
	goto av
E:
	if br == 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if dA != 0 {
		dB = Fn9516(m, g, e)
		a = m.M
		s = dB
		goto F
	}
ay:
	dC = Fn9517(m, g, e)
	a = m.M
	s = dC
	goto F
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
az:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, dE, b+64, int32(-2147483647), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if D == 0 {
		j = az
		k = s
		l = 0
		n = ay
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dG = m.G27
	if dF == dG {
		goto aA
	}
	E = 0
	N = r
	bF = b + 68
	bG = -2147483646
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	d = Fn9505(m, N, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if E == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto aC
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = dH
	R = 94
aD:
	ag = 0
	if Q == ag {
		aK = ag
		aL = d
		aM = R
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		aK = ag
		aL = d
		aM = R
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA
	if cA != 0 {
		j = 0
		k = ag
		l = d
		n = R
		goto a
	}
	cB = Q
	cC = d
	cD = R
	goto A
aA:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bB + 1
aE:
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	E = aA
	N = aa
	bF = b + 64
	bG = 3
	goto aB
aC:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aB = dI
aG:
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	if x == 0 {
		goto aH
	}
	dJ = m.G5
	if x != dJ {
		goto aI
	}
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bP != 0 {
		aB = bP
		goto aG
	}
	aC = 0
	ab = aC
	y = aC
	z = aC
aJ:
	bS = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[126])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[132])))
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aE, dM)
	a = m.M
	if O == 0 {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	p = O
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto N
	}
	dQ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, d)
	a = m.M
	t = dQ
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t != 0 {
		goto aN
	}
	aH = p
P:
	Fn9478(m, aH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	dU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9478(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	dV = m.G39
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = Fn9655(m, F, dW)
	a = m.M
	if dX != 0 {
		goto aO
	}
	cx = ad
	cy = 96
aP:
	Fn9657(m, F, y, ab, z)
	a = m.M
	Q = cx
	R = cy
	goto aD
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bR + 1
aR:
	dK = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ab = x
	y = aD
	z = dK
	goto aJ
aK:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto Q
	}
	dN = m.G13
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bU, dO)
	a = m.M
	if dP != 0 {
		goto aS
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	aH = bV
	goto P
Q:
	aF = Fn9515(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	bW = 0
	if aF == bW {
		aH = bW
		goto P
	}
	p = aF
	goto aM
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
N:
	if bY == 0 {
		goto aT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if dR != 0 {
		dS = Fn9516(m, p, d)
		a = m.M
		t = dS
		goto O
	}
aT:
	dT = Fn9517(m, p, d)
	a = m.M
	t = dT
	goto O
aN:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	if ac == aG {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if z == 0 {
		A = t
		B = d
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		A = t
		B = d
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		A = t
		B = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = t
	B = d
	goto h
aO:
	ca = m.G1
	Fn9512(m, ca+70245, 96, ca+2533)
	a = m.M
	Fn9656(m, F, b+104, b+108, b+100)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
aU:
	dY = m.G22
	if v == dY {
		goto S
	}
	dZ = m.G21
	if v == dZ {
		goto S
	}
	d0 = m.G5
	if v != d0 {
		goto aV
	}
S:
	d1 = m.G22
	cd = base.B2i32(v == d1)
aW:
	if cd == 0 {
		goto aX
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
aY:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cg = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483647), cf)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto T
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if cg != 0 {
		goto aZ
	}
	G = 99
c:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn9658(m, af, b+84, b+80, b+76)
	a = m.M
	Fn9656(m, af, b+96, b+92, b+88)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9657(m, af, d8, d9, ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9540(m, af, eb, ec, ed)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	cx = f
	cy = G
	goto aP
aV:
	cc = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto aW
	}
	G = 98
	goto c
aX:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	ae = 101
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	P = Fn9505(m, d7, b+68, -2147483647)
	a = m.M
	if P == cr {
		G = ae
		goto c
	}
	cs = 0
	Fn9550(m, P, cs, cs, f)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		G = ae
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		G = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	G = ae
	goto c
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn9657(m, F, y, ab, z)
	a = m.M
	aN = cg
	aO = d
	goto ak
}
func Fn9701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cU, b, cV, as, at, aR, cW, cX, A, X, cY, cZ, c0, Y, aS int32
	var c, c1, aT, aU, aV, Z, c2, c3, c4, aW, aX, au, aa, c5, av, B int32
	var c6, aY, aw, aZ, ax, a0, c7, F, g, h, a1, c8, a2, a3, c9, da int32
	var d, a4, a5, db, dc, dd, de, a6, a7, a8, a9, ay, ba, bb, df, dg int32
	var dh, di, dj, dk, dl, i, bc, dm, dn, do, bd, be, az, dp, dq, dr int32
	var bf, bg, bh, bi, bj, bk, bl, bm, ds, aA, dt, P, bn, bo, du, dv int32
	var dw, bp, aB, q, Q, dx, dy, ab, ac, bq, br, bs, bt, G, bu, R int32
	var bv, dz, dA, f, bw, bx, by, bz, bA, bB, bC, bD, dB, dC, dD, dE int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, aC, bN, dF, dG, r, dH, dI int32
	var ad, aD, bO, bP, bQ, bR, bS, H, aE, bT, bU, dJ, s, bV, I, bW int32
	var bX, bY, bZ, b0, b1, ae, b2, b3, af, ag, b4, aF, aG, b5, ah, ai int32
	var b6, b7, e, t, b8, dK, C, u, dL, b9, dM, dN, dO, dP, dQ, aH int32
	var ca, cb, aI, dR, cc, aJ, cd, dS, dT, aK, aj, dU, aL, dV, S, ce int32
	var cf, dW, dX, dY, cg, j, dZ, d0, aM, aN, ch, ci, cj, ck, J, D int32
	var cl, cm, cn, d1, E, co, T, cp, cq, cr, cs, ct, cu, ak, aO, aP int32
	var cv, cw, v, w, K, L, N, cx, al, cy, cz, cA, cB, U, cC, cD int32
	var k, l, n, o, am, cE, cF, x, y, z, V, an, cG, cH, ao, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, p, ap, cR, cS, cT, W int32
	var d2 int64
	var d3, d4, d5, aq, d6, d7, d8, ar, O float64
	_, _, _ = c0, c4, dj
	aQ = 0
	cU = m.G0
	b = cU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	cV = m.G1
	d2 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d2
	if l3 == aQ {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto b
	}
	if as == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 84345
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 122704
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+122245, b+16)
	a = m.M
b:
	cT = m.G1
	Fn9512(m, cT+84327, 299, cT+2533)
	a = m.M
	W = 0
f:
	m.G0 = b + 96
	return W
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		W = p
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		W = p
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		W = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = p
	goto f
af:
	au = b + 76
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	av = c5
ag:
	B = *(*int32)(unsafe.Add(a, uint32(av)))
	if B == 0 {
		goto ah
	}
	c6 = m.G5
	if B != c6 {
		goto ai
	}
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aY != 0 {
		av = aY
		goto ag
	}
	aw = 0
	F = aw
	g = aw
	h = aw
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if c8&16 == 0 {
		az = a1
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
ak:
	a3 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, da, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d != 0 {
		goto al
	}
	e = 306
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	dK = m.G17
	if b8 == t {
		v = t
		w = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	u = *(*int32)(unsafe.Add(a, uint32(dK)))
	if C == u {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dL)+84))
	if b9&67108864 == 0 {
		goto am
	}
	dM = Fn9659(m, C, u)
	a = m.M
	aK = dM
D:
	if aK == 0 {
		v = t
		w = e
		goto a
	}
i:
	aj = m.G1
	Fn9512(m, aj+84327, e, aj+2533)
	a = m.M
	Fn9656(m, aa, b+92, b+88, b+84)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[126])))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[137])))
	dV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aL, dV)
	a = m.M
	if S == 0 {
		goto an
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		j = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ce + 1
	j = S
E:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d0 = m.G27
	if dZ == d0 {
		goto ao
	}
	J = j
	D = 0
	cl = au
	cm = -2147483648
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	cn = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d1
	E = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[139])))
	if E != 0 {
		goto aq
	}
	K = D
	L = J
	N = 311
F:
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = F
	if al == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto k
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	U = 0
	if h == U {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = U
	l = K
	n = L
	o = N
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	x = k
	y = l
	z = n
	V = o
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	cQ = m.G1
	Fn9512(m, cQ+84327, V, cQ+2533)
	a = m.M
	p = 0
	goto c
ar:
	if A == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c1 = m.G5
	if c != c1 {
		goto af
	}
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		p = aT
		goto c
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	p = aV
	goto c
z:
	if l2 != 1 {
		goto ae
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	c = Y
	goto q
A:
	cW = m.G1
	cX = Fn9645(m, l3, l1+l2<<2, b+72, b+68, l2, as, cW+84345)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cX < 0 {
		goto ar
	}
	if l2 != 0 {
		c = A
		goto q
	}
	if A != 0 {
		c = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 84345
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 122704
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, X+122245, b+48)
	a = m.M
	goto b
ad:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto A
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
au:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0 + 1
av:
	c7 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	F = B
	g = ax
	h = c7
	goto aj
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		e = ai
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	if b7 != 0 {
		e = ai
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = ai
	goto d
r:
	if g == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[126])))
	aA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[140])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if P == bl {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	q = P
ay:
	Q = m.Env.PyFloat_FromDouble(m, O)
	a = m.M
	if Q != 0 {
		goto az
	}
	af = 0
	ag = 313
v:
	b4 = 0
	k = b4
	l = af
	n = b4
	o = ag
	goto e
B:
	dp = m.G25
	if az != dp {
		goto aA
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ar = d6
H:
	if base.F64_ne(ar, float64(-1)) != 0 {
		O = ar
		goto r
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		O = float64(-1)
		goto r
	}
	e = 309
	goto d
al:
	db = m.G22
	if d == db {
		goto I
	}
	dc = m.G21
	if d == dc {
		goto I
	}
	dd = m.G5
	if d != dd {
		goto aB
	}
I:
	de = m.G22
	a7 = base.B2i32(d == de)
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 == 0 {
		az = ay
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if ba == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bb != 0 {
		goto aE
	}
aD:
	df = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	dg = m.G1
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+64768, b)
	a = m.M
	e = 307
	goto d
aB:
	a6 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aC
	}
	ah = d
	ai = 306
	goto G
aE:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[141])))
	i = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	if i == 0 {
		e = 307
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = m.G25
	if bc != dm {
		goto aF
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	aq = d3
K:
	if base.F64_ne(aq, float64(-1)) != 0 {
		goto L
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto L
	}
	ah = i
	ai = 307
	goto G
aF:
	dn = m.G24
	if bc == dn {
		d4 = m.Env.PyLong_AsDouble(m, i)
		a = m.M
		aq = d4
		goto K
	}
	d5 = Fn9694(m, i)
	a = m.M
	aq = d5
	goto K
L:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	O = base.F64_div(aq, float64(100))
	goto r
aA:
	dq = m.G24
	if az == dq {
		d7 = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		ar = d7
		goto H
	}
	d8 = Fn9694(m, c)
	a = m.M
	ar = d8
	goto H
w:
	b5 = 0
	x = aF
	y = b5
	z = b5
	V = aG
	goto g
aG:
	dB = m.G22
	if f == dB {
		goto N
	}
	dC = m.G21
	if f == dC {
		goto N
	}
	dD = m.G5
	if f != dD {
		goto aH
	}
N:
	dE = m.G22
	bG = base.B2i32(f == dE)
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	if bG == bJ {
		goto aJ
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		p = bK
		goto c
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	p = bM
	goto c
P:
	aF = bD
	aG = 313
	goto w
aw:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto Q
	}
	du = m.G13
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bo, dv)
	a = m.M
	if dw != 0 {
		goto aK
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bD = bp
	goto P
Q:
	aB = Fn9515(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if aB != 0 {
		q = aB
		goto ay
	}
	aF = 0
	aG = 313
	goto w
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
az:
	dx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dy = m.G27
	if dx == dy {
		goto aL
	}
	G = 0
	bu = -2147483646
	R = q
	bv = au
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	f = Fn9505(m, R, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	if G == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	if f != 0 {
		goto aG
	}
	bD = bC
	goto P
aL:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bq + 1
aN:
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	G = ab
	bu = 3
	R = ac
	bv = b + 72
	goto aM
aH:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bE <= bF {
		bG = bF
		goto aI
	}
	af = bE
	ag = 313
	goto v
aJ:
	if base.F64_ge(O, float64(0)) == 0 {
		goto U
	}
	if base.F64_le(O, float64(1)) == 0 {
		goto U
	}
	aC = m.Env.PyFloat_FromDouble(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC != 0 {
		p = aC
		goto c
	}
	af = 0
	ag = 316
	goto v
U:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[137])))
	r = Fn9498(m, dG)
	a = m.M
	if r == 0 {
		aF = bN
		aG = 318
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dI = m.G27
	if dH == dI {
		goto aP
	}
	bS = -2147483648
	H = r
	aE = 0
	bT = au
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	bU = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	s = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	if s != 0 {
		goto aR
	}
	b0 = H
aS:
	b1 = 0
	k = b0
	l = b1
	n = b1
	o = 318
	goto e
aP:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO + 1
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	bS = 1
	H = aD
	aE = ad
	bT = b + 72
	goto aQ
aV:
	ae = 0
	Fn9550(m, I, ae, ae, ae)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	af = ae
	ag = 318
	goto v
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bV + 1
aW:
	I = m.Env.PyObject_Vectorcall(m, H, bT, bS, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	Fn9478(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	if I != 0 {
		goto aV
	}
	b0 = 0
	goto aS
a:
	K = 0
	L = v
	N = w
	goto F
am:
	dN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+84))
	if -1 < dO {
		goto h
	}
	if -1 < b9 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if dP&1073741824 == 0 {
		goto h
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if dQ&64 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aH == 0 {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if ca < 1 {
		v = t
		w = e
		goto a
	}
	cb = ca
	aI = aH + 16
aY:
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dR == u {
		goto i
	}
	cc = cb + -1
	if cc == 0 {
		v = t
		w = e
		goto a
	}
	cb = cc
	aI = aI + 4
	goto aY
h:
	dT = m.Env.PyErr_GivenExceptionMatches(m, C, u)
	a = m.M
	aK = dT
	goto D
aX:
	aJ = C
aZ:
	if aJ == 0 {
		goto a0
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if cd != u {
		aJ = cd
		goto aZ
	}
	goto i
a0:
	dS = m.G15
	aK = base.B2i32(u == dS)
	goto D
Z:
	v = t
	w = 311
	goto a
an:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a1
	}
	dW = m.G13
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, cf, dX)
	a = m.M
	if dY == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cg = Fn9515(m, aL)
	a = m.M
	if cg == 0 {
		goto Z
	}
	j = cg
	goto E
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ch + 1
a2:
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci + 1
a3:
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	J = aM
	D = aN
	cl = b + 72
	cm = 1
	goto ap
aq:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = co + 1
a4:
	T = m.Env.PyObject_Vectorcall(m, J, cl, cm, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	ak = 0
	if T == 0 {
		K = 0
		L = ak
		N = 311
		goto F
	}
	aO = 0
	Fn9550(m, T, aO, aO, aO)
	a = m.M
	aP = 311
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		v = ak
		w = aP
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		v = ak
		w = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	v = ak
	w = aP
	goto a
}
func Fn10981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, cS, b, aY, V, aZ, ao, a0, ap, a1, aq, a2, ar, cT, cU, as int32
	var a3, at, a4, au, a5, W, cV, cW, cX, av, cY, cZ, a6, a7, aw, ax int32
	var c0, ay, az, w, x, c1, c2, c3, c4, a8, y, aA, aB, z, c5, a9 int32
	var c6, ba, c7, c8, c, aC, c9, d, da, db, dc, dd, de, aD, bb, bc int32
	var bd, be, bf, df, aE, dg, H, bg, bh, dh, di, dj, bi, aF, I, aG int32
	var bj, bk, bl, bm, bn, bo, dk, aH, dl, J, bp, bq, dm, dn, do, br int32
	var o, bs, X, bt, bu, bv, bw, dp, aI, dq, K, bx, by, dr, ds, dt int32
	var bz, p, bA, bB, bC, bD, bE, bF, L, bG, du, dv, bH, bI, bJ, dw int32
	var aJ, dx, N, bK, bL, dy, dz, dA, bM, aK, A, B, bN, bO, aL, aM int32
	var bP, bQ, q, O, Y, Z, bR, aN, bS, bT, aa, dB, dC, dD, aO, bU int32
	var dE, bV, dF, dG, g, h, dH, ab, dI, dJ, dK, bW, C, bX, bY, dL int32
	var dM, P, bZ, b0, aP, dN, dO, Q, b1, b2, R, dP, b3, b4, r, s int32
	var aQ, aR, aS, dQ, dR, dS, dT, dU, dV, i, dW, b5, dX, b6, dY, dZ int32
	var t, b7, d0, d1, ac, aT, b8, b9, ca, cb, S, D, cc, cd, ce, aU int32
	var cf, cg, ch, ci, cj, ck, cl, ad, aV, E, F, cm, j, k, l, n int32
	var ae, cn, co, cp, cq, cr, cs, ct, e, f, G, af, cu, cv, ag, cw int32
	var cx, cy, cz, cA, cB, cC, aW, u, cD, cE, v, ah, cF, cG, ai, cH int32
	var cI, aj, cJ, cK, T, ak, d2, d3, d4, al, cL, cM, am, cN, cO, an int32
	var cP, cQ, cR, U int32
	var d5, d6 int64
	_, _ = cX, d4
	aX = 0
	cS = m.G0
	b = cS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aY = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	if l3 == aX {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
		goto x
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 58344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27185
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, W+122245, b)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	cR = m.G1
	Fn10771(m, cR+58314, 1035, cR+2309)
	a = m.M
	U = 0
h:
	m.G0 = b + 128
	return U
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto g
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 58344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 27185
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ak+122245, b+32)
	a = m.M
	goto f
ac:
	T = x + 2
	goto c
ad:
	T = x + 3
	goto c
ae:
	T = l2 + ax
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	c5 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[146])))
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if ba == z {
		goto af
	}
	c7 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, aB, a9)
	a = m.M
	c = c7
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto ah
	}
	cs = 1040
ai:
	ct = 0
	e = ct
	f = ct
	G = cs
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	cC = m.G1
	Fn10771(m, cC+58314, G, cC+2309)
	a = m.M
	aW = 0
	if c == aW {
		v = aW
		goto r
	}
	u = aW
j:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		v = u
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		v = u
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = u
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		U = v
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		U = v
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cK
	if cK != 0 {
		U = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	U = v
	goto h
A:
	a6 = 3
	a7 = l2 & a6
	if a7 == a6 {
		az = l2
		goto aj
	}
	aw = b + 88 + l2<<2
	ax = 0
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if c0 == 0 {
		goto ae
	}
	ay = ax + 1
	if a7^ay != 3 {
		aw = aw + 4
		ax = ay
		goto ak
	}
	az = l2 + ay
aj:
	if uint32(l2) < 3 {
		goto i
	}
	w = b + 88 + az<<2
	x = az
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c1 == 0 {
		T = x
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c2 != 0 {
		goto am
	}
	T = x + 1
	goto c
Z:
	av = 0
	cY = m.G1
	cZ = Fn10889(m, l3, aZ, b+64, av, b+88, l2, V, cY+58344, av)
	a = m.M
	if cZ < av {
		goto f
	}
	goto A
x:
	if l2 != 3 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a4 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	goto i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = 0
	cT = m.G1
	cU = Fn10889(m, l3, aZ, b+64, ar, b+88, l2, V, cT+58344, ar)
	a = m.M
	if cU < ar {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto A
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	goto y
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	goto z
am:
	c3 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if c3 == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if c4 == 0 {
		goto ad
	}
	a8 = x + 4
	if a8 != 3 {
		w = w + 16
		x = a8
		goto al
	}
	goto i
af:
	c8 = m.Env.PyObject_GetAttr(m, aB, a9)
	a = m.M
	c = c8
	goto ag
ah:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	c9 = m.G9
	d = m.Env.PyObject_RichCompare(m, c, c9, int32(2))
	a = m.M
	if d == aC {
		cr = aC
		goto B
	}
	da = m.G22
	if d == da {
		goto C
	}
	db = m.G21
	if d == db {
		goto C
	}
	dc = m.G5
	if d != dc {
		goto at
	}
C:
	dd = m.G22
	aD = base.B2i32(d == dd)
au:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	bd = 0
	be = 1042
	if aD < bd {
		E = bd
		F = be
		goto a
	}
	if aD != 0 {
		goto av
	}
	bf = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[147])))
	aE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[148])))
	dg = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, df, aE, dg)
	a = m.M
	if H == 0 {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	I = H
ay:
	aG = 0
	bj = Fn10956(m, c, I)
	a = m.M
	if bj < aG {
		E = aG
		F = be
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if bj == 0 {
		goto az
	}
av:
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		u = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm + 1
	u = y
	goto j
B:
	e = 0
	f = cr
	G = 1042
	goto d
at:
	de = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	aD = de
	goto au
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	if j == 0 {
		e = k
		f = l
		G = n
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		e = k
		f = l
		G = n
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		e = k
		f = l
		G = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	f = l
	G = n
	goto d
a:
	cm = 0
	j = cm
	k = cm
	l = E
	n = F
	goto e
az:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	bo = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[147])))
	aH = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[149])))
	dl = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aH, dl)
	a = m.M
	if J == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		o = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bp + 1
	o = J
F:
	bs = 0
	X = 1044
	bt = Fn10956(m, c, o)
	a = m.M
	if bs <= bt {
		goto aC
	}
	j = o
	k = 0
	l = bs
	n = X
	goto e
aw:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto G
	}
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bh, di)
	a = m.M
	if dj != 0 {
		goto aD
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	cr = bi
	goto B
G:
	aF = Fn10774(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	if aF != 0 {
		I = aF
		goto ay
	}
	cs = 1042
	goto ai
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
H:
	E = aG
	F = 1044
	goto a
aB:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aE
	}
	dm = m.G13
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bq, dn)
	a = m.M
	if do == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	br = Fn10774(m, aH)
	a = m.M
	if br == 0 {
		goto H
	}
	o = br
	goto F
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if bt != 0 {
		goto aF
	}
	bw = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[147])))
	aI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[150])))
	dq = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dp, aI, dq)
	a = m.M
	if K == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		p = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
	p = K
J:
	bA = 0
	bB = Fn10956(m, c, p)
	a = m.M
	if bA <= bB {
		goto aH
	}
	j = p
	k = 0
	l = bA
	n = X
	goto e
v:
	E = 0
	F = aV
	goto a
K:
	dW = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[151])))
	dX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b6 == 0 {
		goto aI
	}
	dY = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, aA, b5)
	a = m.M
	t = dY
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	b7 = 1045
	if t == 0 {
		aV = b7
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d1 = m.G27
	if d0 == d1 {
		goto aK
	}
	S = i
	D = 0
	cc = b + 68
	cd = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	ce = 0
	aU = Fn10758(m, S, cc, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if D == ce {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto w
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	if aU == ad {
		j = ad
		k = ad
		l = cj
		n = b7
		goto e
	}
	u = aU
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bR = 0
	aN = Fn10758(m, q, Y, Z, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	Fn10740(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if aN != 0 {
		goto aM
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	dB = m.G10
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = Fn10924(m, L, dC)
	a = m.M
	if dD != 0 {
		goto aN
	}
	r = 0
	s = 1049
b:
	aQ = 0
	aR = r
	aS = s
O:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10925(m, L, dQ, dR, dS)
	a = m.M
	j = aa
	k = aQ
	l = aR
	n = aS
	goto e
aO:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bO + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	aL = 2
	aM = b + 64
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		q = B
		O = A
		Y = aM
		Z = aL
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		q = B
		O = A
		Y = aM
		Z = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = B
	O = A
	Y = aM
	Z = aL
	goto k
P:
	bJ = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[147])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[149])))
	dx = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aJ, dx)
	a = m.M
	if N == 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	i = N
	goto K
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto P
aG:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aT
	}
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, by, ds)
	a = m.M
	if dt == 0 {
		aV = X
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bz = Fn10774(m, aI)
	a = m.M
	if bz == 0 {
		aV = X
		goto v
	}
	p = bz
	goto J
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bB != 0 {
		goto P
	}
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10926(m, L, b+112, b+108, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G27
	if du == dv {
		goto aO
	}
	q = c
	O = 0
	Y = b + 68
	Z = -2147483647
	goto k
aR:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto T
	}
	dy = m.G13
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bL, dz)
	a = m.M
	if dA != 0 {
		goto aV
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	E = bM
	F = 1045
	goto a
T:
	aK = Fn10774(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	if aK != 0 {
		i = aK
		goto K
	}
	E = 0
	F = 1045
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10925(m, L, dT, dU, dV)
	a = m.M
	u = aN
	goto j
aN:
	aO = m.G1
	Fn10771(m, aO+58314, 1049, aO+2309)
	a = m.M
	Fn10917(m, L, b+124, b+116, b+120)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[152])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bV == 0 {
		goto aW
	}
	dF = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	g = dF
aX:
	h = 1051
	if g != 0 {
		goto aY
	}
	r = 0
	s = h
	goto b
aW:
	dG = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	g = dG
	goto aX
aY:
	dH = m.G1
	ab = m.Env.PyObject_Repr(m, g)
	a = m.M
	if ab == 0 {
		aQ = g
		aR = 0
		aS = h
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[153])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dK = m.G26
	if dJ == dK {
		C = ab
		goto U
	}
	bW = Fn10936(m, ab, dI)
	a = m.M
	if bW != 0 {
		C = bW
		goto U
	}
	aQ = g
	aR = 0
	aS = h
	goto O
U:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[154])))
	P = m.Env.PyUnicode_Concat(m, dM, C)
	a = m.M
	if P == 0 {
		r = C
		s = h
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	dN = m.G6
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	Q = Fn10758(m, dO, b+68, -2147483647, aP)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	if Q == 0 {
		r = aP
		s = h
		goto b
	}
	R = 0
	dP = m.G5
	Fn10806(m, Q, R, R, dP)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		r = R
		s = h
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		r = R
		s = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	r = R
	s = h
	goto b
aI:
	dZ = m.Env.PyObject_GetAttr(m, aA, b5)
	a = m.M
	t = dZ
	goto aJ
aK:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	S = ac
	D = aT
	cc = b + 64
	cd = 3
	goto aL
}
