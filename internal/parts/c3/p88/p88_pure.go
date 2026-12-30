//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p87"
	"unsafe"
)

func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, W, cH, H, ay, X, az, Y, aA, Z, aB, aa, aC, cI, cJ int32
	var ab, aD, ac, aE, ad, aF, ae, aG, I, cK, cL, cM, cN, cO, aH, aI int32
	var af, aJ, ag, cP, aK, aL, ah, l, n, cQ, cR, cS, cT, aM, aN, aO int32
	var cU, cV, cW, cX, cY, ai, cZ, u, aP, aQ, c0, c1, c2, aR, e, c3 int32
	var aS, c4, c5, c6, aT, aU, v, aV, c7, aW, c8, c9, da, aj, ak, aX int32
	var aY, aZ, a0, a1, o, w, a2, db, dc, a3, d, a4, a5, a6, a7, a8 int32
	var a9, dd, ba, de, bb, df, dg, p, bc, bd, be, dh, di, bf, dj, bg int32
	var dk, dl, q, bh, bi, dm, J, dn, do, f, dp, bj, dq, bk, dr, ds int32
	var g, K, bl, dt, du, al, am, bm, bn, bo, bp, x, bq, an, br, dv int32
	var dw, y, bs, bt, bu, bv, bw, bx, dx, by, dy, bz, dz, dA, r, bA int32
	var bB, bC, dB, dC, bD, dD, bE, dE, dF, s, bF, bG, dG, dH, dI, j int32
	var dJ, bH, dK, bI, dL, dM, h, bJ, bK, dN, dO, ao, ap, bL, bM, bN int32
	var bO, aq, z, bP, bQ, dP, dQ, A, bR, bS, bT, bU, bV, bW, bX, bY int32
	var dR, ar, dS, B, bZ, b0, dT, dU, dV, b1, b2, b3, b4, i, dW, dX int32
	var as, at, b5, b6, b7, b8, t, C, b9, ca, cb, cc, cd, ce, cf, cg int32
	var au, av, c, ch, aw, ci, L, cj, ck, cl, ax, D, E, cm, cn, k int32
	var N, co, cp, O, cq, cr, P, cs, ct, Q, cu, cv, F, R, dY, dZ int32
	var d0, S, cw, cx, T, cy, cz, U, cA, cB, V, cC, cD, cE, G int32
	var cF, d1, d2 int64
	_, _ = cM, d0
	cG = m.G0
	b = cG - 112
	m.G0 = b
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	W = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	d1 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d2
	if l3 == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto s
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21920
	cK = m.G12
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, I+104287, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	cE = m.G1
	Fn1222(m, cE+73757, 158, cE+1806)
	a = m.M
	G = 0
e:
	m.G0 = b + 112
	return G
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21920
	dY = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, R+104287, b+32)
	a = m.M
	goto c
W:
	F = n + 2
	goto b
X:
	F = n + 3
	goto b
f:
	aO = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ai, cZ)
	a = m.M
	if u == 0 {
		goto Y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		e = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
	e = u
w:
	c3 = m.G8
	aS = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aS {
		goto Z
	}
	c4 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c4))) = aS + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[5])))
	aT = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = 0
	v = m.Env.PyObject_VectorcallMethod(m, c6, b+80, int32(-2147483643), aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aV {
		goto x
	}
	c7 = m.G8
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = aW
	if aW != 0 {
		goto x
	}
	c8 = m.G8
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
x:
	if v != 0 {
		goto aa
	}
	aw = aU
	ci = 159
	L = e
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	cl = m.G1
	Fn1222(m, cl+73757, ci, cl+1806)
	a = m.M
	ax = 0
	if aw == ax {
		k = ax
		goto g
	}
	D = aw
	E = ax
z:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		k = E
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		k = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = E
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cs {
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ct
	if ct != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		G = k
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cu {
		G = k
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv
	if cv != 0 {
		G = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = k
	goto e
A:
	aH = 0
	aI = (aH - l2) & 3
	if aI == aH {
		ah = l2
		goto ac
	}
	af = b + 64 + l2<<2
	aJ = aI
	ag = l2
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if cP == 0 {
		F = ag
		goto b
	}
	aK = ag + 1
	aL = aJ + -1
	if aL != 0 {
		af = af + 4
		aJ = aL
		ag = aK
		goto ad
	}
	ah = aK
ac:
	if uint32(l2+-1) < 3 {
		goto f
	}
	l = b + 64 + ah<<2
	n = ah
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if cQ == 0 {
		F = n
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cR != 0 {
		goto af
	}
	F = n + 1
	goto b
T:
	cN = m.G1
	cO = Fn1434(m, l3, ay, b+80, b+64, l2, H, cN+73820)
	a = m.M
	if cO < 0 {
		goto c
	}
	goto A
s:
	if l2 != 4 {
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto f
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	cI = m.G1
	cJ = Fn1434(m, l3, ay, b+80, b+64, l2, H, cI+73820)
	a = m.M
	if cJ < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto A
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto t
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto u
U:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto v
af:
	cS = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cS == 0 {
		goto W
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cT == 0 {
		goto X
	}
	aM = 4
	aN = n + aM
	if aN != aM {
		l = l + 16
		n = aN
		goto ae
	}
	goto f
a:
	ch = m.G1
	Fn1222(m, ch+73757, c, ch+1806)
	a = m.M
	D = d
	E = 0
	goto z
n:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	c = au
	goto a
o:
	dW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dX = m.G21
	if dW == dX {
		goto ao
	}
	t = 0
	C = i
	b9 = b + 84
	ca = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cb = 0
	cc = Fn1211(m, C, b9, ca, cb)
	a = m.M
	if t == cb {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	if cc != 0 {
		D = d
		E = cc
		goto z
	}
	c = 166
	goto a
q:
	b4 = m.G1
	Fn1222(m, b4+73757, 159, b4+1806)
	a = m.M
	k = 0
	goto g
Y:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aq
	}
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aQ, c1)
	a = m.M
	if c2 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aR = Fn1225(m, ai)
	a = m.M
	if aR == 0 {
		goto q
	}
	e = aR
	goto w
aa:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = m.G21
	if c9 == da {
		goto ar
	}
	a1 = b + 84
	o = 0
	w = e
	a2 = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	a3 = 0
	d = Fn1211(m, w, a1, a2, a3)
	a = m.M
	if o == a3 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto C
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if d == 0 {
		goto q
	}
	dd = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[7])))
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bb == 0 {
		goto at
	}
	df = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	p = df
au:
	bc = 161
	if p == 0 {
		c = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	dh = m.G5
	if p == dh {
		goto F
	}
	di = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[8])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bg == 0 {
		goto av
	}
	dk = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	q = dk
aw:
	if q == 0 {
		c = bc
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	dm = m.G5
	if q == dm {
		goto F
	}
	J = 162
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[9])))
	f = Fn1209(m, do)
	a = m.M
	if f == 0 {
		c = J
		goto a
	}
	dp = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[10])))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bk == 0 {
		goto ax
	}
	dr = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, f, bj)
	a = m.M
	g = dr
ay:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto az
	}
	if 1073741823 < K {
		goto H
	}
	bl = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = m.G21
	if dt == du {
		goto aA
	}
	x = g
	bq = b + 84
	an = 0
	br = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	y = Fn1211(m, x, bq, br, 0)
	a = m.M
	Fn1174(m, an)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if y == 0 {
		c = J
		goto a
	}
	bu = 0
	Fn1263(m, y, bu, bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		c = J
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	bx = 162
	if bw != 0 {
		c = bx
		goto a
	}
	au = bx
	av = y
	goto n
ar:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
aC:
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY + 1
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	a1 = b + 80
	o = ak
	w = aj
	a2 = 3
	goto as
at:
	dg = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	p = dg
	goto au
az:
	if 1073741823 < K {
		c = J
		goto a
	}
	b2 = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	b3 = 162
	if b2 == 0 {
		au = b3
		av = f
		goto n
	}
	c = b3
	goto a
F:
	dx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[12])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bz == 0 {
		goto aE
	}
	dz = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	r = dz
aF:
	bA = 163
	if r == 0 {
		c = bA
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	dB = m.G5
	if r == dB {
		goto L
	}
	dC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[13])))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bE == 0 {
		goto aG
	}
	dE = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	s = dE
aH:
	if s == 0 {
		c = bA
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	dG = m.G5
	if s == dG {
		goto L
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[9])))
	j = Fn1209(m, dI)
	a = m.M
	if j != 0 {
		goto aI
	}
	c = 164
	goto a
av:
	dl = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	q = dl
	goto aw
ax:
	ds = m.Env.PyObject_GetAttr(m, f, bj)
	a = m.M
	g = ds
	goto ay
aA:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bm {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bm + 1
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bn {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bn + 1
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	x = al
	bq = b + 80
	an = am
	br = 2
	goto aB
aE:
	dA = m.Env.PyObject_GetAttr(m, d, by)
	a = m.M
	r = dA
	goto aF
L:
	bY = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[3])))
	ar = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[14])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dR, ar, dS)
	a = m.M
	if B == 0 {
		goto aL
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		i = B
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ + 1
	i = B
	goto o
aG:
	dF = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	s = dF
	goto aH
aI:
	dJ = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[10])))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bI == 0 {
		goto aM
	}
	dL = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, j, bH)
	a = m.M
	h = dL
aN:
	if h != 0 {
		goto aO
	}
	aw = d
	ci = 164
	L = j
	goto ab
aM:
	dM = m.Env.PyObject_GetAttr(m, j, bH)
	a = m.M
	h = dM
	goto aN
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dO = m.G21
	if dN == dO {
		goto aP
	}
	aq = 0
	z = h
	bP = b + 84
	bQ = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ
	A = Fn1211(m, z, bP, bQ, 0)
	a = m.M
	Fn1174(m, aq)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bT = 164
	if A == 0 {
		c = bT
		goto a
	}
	bU = 0
	Fn1263(m, A, bU, bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		c = bT
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	bX = 164
	if bW == 0 {
		au = bX
		av = A
		goto n
	}
	c = bX
	goto a
aP:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
aR:
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	aq = ap
	z = ao
	bP = b + 80
	bQ = 2
	goto aQ
aL:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto R
	}
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b0, dU)
	a = m.M
	if dV != 0 {
		goto aT
	}
	c = 166
	goto a
R:
	b1 = Fn1225(m, ar)
	a = m.M
	if b1 != 0 {
		i = b1
		goto o
	}
	c = 166
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ao:
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b5 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b5 + 1
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	t = at
	C = as
	b9 = b + 80
	ca = 2
	goto ap
}
func Fn1613(m *base.Module) int32 {
	a := m.M
	var aQ, b, V, c, v, aR, aS, aT, aU, aV, W, p, aW, aX, aY, aZ int32
	var a0, a1, X, i, a2, a3, a4, a5, a6, a7, a8, Y, j, a9, ba, bb int32
	var bc, bd, be, bf, Z, k, bg, bh, bi, bj, bk, bl, bm, aa, l, bn int32
	var bo, bp, bq, br, bs, bt, ab, n, bu, bv, bw, bx, by, bz, bA, ac int32
	var w, bB, bC, bD, bE, bF, ad, x, bG, bH, bI, bJ, bK, ae, q, bL int32
	var bM, bN, bO, bP, bQ, af, y, bR, bS, bT, bU, bV, ag, z, bW, bX int32
	var bY, bZ, b0, ah, A, b1, b2, b3, b4, b5, ai, f, b6, b7, b8, b9 int32
	var aj, ca, cb, cc, cd, ak, B, ce, cf, cg, ch, ci, al, C, cj, ck int32
	var cl, cm, cn, am, D, co, cp, cq, cr, cs, an, r, ct, cu, cv, cw int32
	var cx, cy, ao, E, cz, cA, cB, cC, cD, ap, F, cE, cF, cG, cH, cI int32
	var aq, e, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ar, G, cU int32
	var cV, cW, cX, cY, as, H, cZ, c0, c1, c2, c3, at, I, c4, c5, c6 int32
	var c7, c8, au, o, c9, da, av, db, dc, dd, de, aw, s, df, dg, dh int32
	var di, dj, dk, ax, t, dl, dm, dn, do, dp, dq, ay, J, dr, ds, dt int32
	var du, dv, az, K, dw, dx, dy, dz, dA, aA, L, dB, dC, dD, dE, dF int32
	var aB, N, dG, dH, dI, dJ, dK, aC, O, dL, dM, dN, dO, dP, aD, P int32
	var dQ, dR, dS, dT, dU, aE, Q, dV, dW, dX, dY, dZ, aF, R, d0, d1 int32
	var d2, d3, d4, aG, g, d5, d6, d7, d8, d9, ea, eb, ec, ed, aH, d int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, aI, u int32
	var es, et, eu, ev, ew, ex, aJ, h, ey, ez, eA, eB, eC, eD, eE, eF int32
	var aK, aL, aM, T, aN, U, aO, aP, S int32
	aQ = m.G0
	b = aQ - 208
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	v = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	W = Fn1630(m, b+156, b+160, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21]))) = W
	if W == 0 {
		goto a
	}
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	X = Fn1630(m, b+152, b+160, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26]))) = X
	if X == 0 {
		goto a
	}
	i = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	Y = Fn1630(m, b+148, b+160, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33]))) = Y
	if Y == 0 {
		goto a
	}
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	Z = Fn1630(m, b+144, b+160, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36]))) = Z
	if Z == 0 {
		goto a
	}
	k = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	aa = Fn1630(m, b+140, b+160, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = aa
	if aa == 0 {
		goto a
	}
	l = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	ab = Fn1630(m, b+136, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42]))) = ab
	if ab == 0 {
		goto a
	}
	n = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	ac = Fn1630(m, b+132, b+160, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))) = ac
	if ac == 0 {
		goto a
	}
	w = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	ad = Fn1630(m, b+128, b+160, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52]))) = ad
	if ad == 0 {
		goto a
	}
	x = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	ae = Fn1630(m, b+124, b+160, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56]))) = ae
	if ae == 0 {
		goto a
	}
	q = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	af = Fn1630(m, b+120, b+160, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61]))) = af
	if af == 0 {
		goto a
	}
	y = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	ag = Fn1630(m, b+116, b+160, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65]))) = ag
	if ag == 0 {
		goto a
	}
	z = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	ah = Fn1630(m, b+112, b+160, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68]))) = ah
	if ah == 0 {
		goto a
	}
	A = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	ai = Fn1630(m, b+108, b+160, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72]))) = ai
	if ai == 0 {
		goto a
	}
	f = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	ak = Fn1630(m, b+104, b+160, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = ak
	if ak == 0 {
		goto a
	}
	B = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	al = Fn1630(m, b+100, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82]))) = al
	if al == 0 {
		goto a
	}
	C = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	cn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	am = Fn1630(m, b+96, b+160, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[85]))) = am
	if am == 0 {
		goto a
	}
	D = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	an = Fn1630(m, b+92, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89]))) = an
	if an == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	ao = Fn1630(m, b+88, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93]))) = ao
	if ao == 0 {
		goto a
	}
	E = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	cD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	ap = Fn1630(m, b+84, b+160, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95]))) = ap
	if ap == 0 {
		goto a
	}
	F = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	cH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	cI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	aq = Fn1630(m, b+80, b+160, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cT
	ar = Fn1630(m, b+76, b+160, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))) = ar
	if ar == 0 {
		goto a
	}
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[112])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[113])))
	as = Fn1630(m, b+72, b+160, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114]))) = as
	if as == 0 {
		goto a
	}
	H = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	at = Fn1630(m, b+68, b+160, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118]))) = at
	if at == 0 {
		goto a
	}
	I = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	c7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	c8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	au = Fn1630(m, b+64, b+160, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[122]))) = au
	if au == 0 {
		goto a
	}
	o = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	aw = Fn1630(m, b+60, b+160, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127]))) = aw
	if aw == 0 {
		goto a
	}
	s = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	dj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	dk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	ax = Fn1630(m, b+56, b+160, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132]))) = ax
	if ax == 0 {
		goto a
	}
	t = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	dp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	dq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	ay = Fn1630(m, b+52, b+160, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136]))) = ay
	if ay == 0 {
		goto a
	}
	J = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	du = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[138])))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[139])))
	az = Fn1630(m, b+48, b+160, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[140]))) = az
	if az == 0 {
		goto a
	}
	K = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	dz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	dA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	aA = Fn1630(m, b+44, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144]))) = aA
	if aA == 0 {
		goto a
	}
	L = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	dE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	dF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	aB = Fn1630(m, b+40, b+160, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148]))) = aB
	if aB == 0 {
		goto a
	}
	N = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150])))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	aC = Fn1630(m, b+36, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[152]))) = aC
	if aC == 0 {
		goto a
	}
	O = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	dO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	dP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[155])))
	aD = Fn1630(m, b+32, b+160, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[156]))) = aD
	if aD == 0 {
		goto a
	}
	P = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[18])))
	dT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158])))
	dU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[159])))
	aE = Fn1630(m, b+28, b+160, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[160]))) = aE
	if aE == 0 {
		goto a
	}
	Q = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[163])))
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	aF = Fn1630(m, b+24, b+160, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[165]))) = aF
	if aF == 0 {
		goto a
	}
	R = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	aG = Fn1630(m, b+20, b+160, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[169]))) = aG
	if aG == 0 {
		goto a
	}
	g = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	aH = Fn1630(m, b+16, b+160, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176]))) = aH
	if aH == 0 {
		goto a
	}
	d = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = el
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = em
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	aI = Fn1630(m, b+12, b+160, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188]))) = aI
	if aI == 0 {
		goto a
	}
	u = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	aJ = Fn1630(m, b+8, b+160, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192]))) = aJ
	if aJ == 0 {
		goto a
	}
	h = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	eE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	eF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	aK = Fn1630(m, b+4, b+160, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196]))) = aK
	if aK == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		S = 0
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	T = 0
	if aM == T {
		aP = T
		goto c
	}
	S = T
b:
	m.G0 = b + 208
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aP
	goto b
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		S = V
		goto b
	}
	U = -1
	aO = aN + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		S = U
		goto b
	}
	aP = U
	goto c
}
func Fn2282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, cS, b, aZ, Y, a0, as, a1, at, a2, au, a3, cT, cU, av, a4 int32
	var aw, a5, ax, a6, Z, cV, cW, cX, cY, cZ, a7, a8, ay, az, c0, aA int32
	var aB, x, y, c1, c2, c3, c4, a9, aC, g, c5, ba, aa, c6, aD, s int32
	var c7, bb, aE, bc, aF, bd, c8, z, i, j, be, c9, da, d, bf, bg int32
	var bh, db, bi, bj, bk, bl, bm, bn, dc, bo, dd, bp, de, bq, A, df int32
	var br, dg, aG, aH, t, l, dh, bs, di, dj, dk, dl, dm, aI, dn, bt int32
	var aJ, bu, do, bv, aK, bw, dp, dq, aL, aM, dr, aN, ds, J, bx, by int32
	var dt, du, dv, dw, dx, bz, dy, e, dz, dA, dB, dC, dD, dE, bA, bB int32
	var bC, bD, bE, bF, dF, bG, dG, bH, dH, dI, ab, dJ, bI, aO, bJ, bK int32
	var bL, aP, k, dK, bM, dL, bN, dM, dN, f, dO, K, bO, bP, dP, bQ int32
	var dQ, bR, dR, dS, c, dT, dU, dV, dW, bS, bT, dX, bU, dY, aQ, ac int32
	var bV, n, dZ, d0, aR, aS, bW, bX, bY, bZ, u, b0, B, b1, d1, v int32
	var b2, L, b3, b4, b5, b6, b7, b8, b9, ca, aT, cb, cc, cd, d2, aU int32
	var d3, ce, cf, d4, d5, aV, cg, aW, ad, ae, ch, N, O, P, Q, R int32
	var C, D, E, F, G, H, ci, af, cj, ck, cl, cm, S, cn, co, I int32
	var o, p, q, T, r, U, ag, cp, cq, ah, cr, cs, ai, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, d6, aX, aj, ak, cD, cE, w, h, al int32
	var cF, cG, am, cH, cI, an, cJ, cK, V, ao, d7, d8, d9, ap, cL, cM int32
	var aq, cN, cO, ar, cP, cQ, cR, W, X int32
	var ea, eb int64
	_, _ = cX, d9
	aY = 0
	cS = m.G0
	b = cS - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aZ = m.G1
	ea = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eb
	if l3 == aY {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto G
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 28420
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21920
	cV = m.G12
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, Z+104287, b)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aq == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	cR = m.G1
	Fn2089(m, cR+28397, 307, cR+1200)
	a = m.M
	W = 0
	X = b
e:
	m.G0 = X + 112
	return W
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	if cM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 28420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 21920
	d7 = m.G12
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ao+104287, b+32)
	a = m.M
	goto c
ab:
	V = y + 2
	goto a
ac:
	V = y + 3
	goto a
ad:
	V = l2 + az
	goto a
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	aD = c6
ae:
	s = *(*int32)(unsafe.Add(a, uint32(aD)))
	if s == 0 {
		goto af
	}
	c7 = m.G5
	if s != c7 {
		goto ag
	}
af:
	bb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bb != 0 {
		aD = bb
		goto ae
	}
	aE = 0
	z = aE
	i = aE
	j = aE
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483646), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	db = m.G1
	if d == bh {
		goto aj
	}
	if i == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	dc = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[200])))
	dd = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bp == 0 {
		goto ak
	}
	de = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aC, bo)
	a = m.M
	e = de
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	dz = m.G1
	if e != 0 {
		goto am
	}
	bJ = dz + 1200
an:
	bK = 0
	bL = bJ
ao:
	aP = 0
	I = d
	o = bK
	p = aP
	q = aP
	T = 313
	r = aP
	U = bL
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p == 0 {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	d6 = m.G1
	Fn2089(m, d6+28397, T, U)
	a = m.M
	aX = 0
	if I == aX {
		w = aX
		h = b
		goto v
	}
	aj = I
	ak = aX
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		w = ak
		h = b
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		w = ak
		h = b
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	w = ak
	h = b
v:
	al = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if al == 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	am = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if am == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if an == 0 {
		W = w
		X = h
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cJ {
		W = w
		X = h
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cK
	if cK != 0 {
		W = w
		X = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = w
	X = h
	goto e
K:
	a7 = 3
	a8 = l2 & a7
	if a8 == a7 {
		aB = l2
		goto aq
	}
	ay = b + 88 + l2<<2
	az = 0
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c0 == 0 {
		goto ad
	}
	aA = az + 1
	if a8^aA != 3 {
		ay = ay + 4
		az = aA
		goto ar
	}
	aB = l2 + aA
aq:
	if uint32(l2) < 3 {
		goto f
	}
	x = b + 88 + aB<<2
	y = aB
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c1 == 0 {
		V = y
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if c2 != 0 {
		goto at
	}
	V = y + 1
	goto a
Y:
	cY = m.G1
	cZ = Fn2217(m, l3, a0, b+64, b+88, l2, Y, cY+28420)
	a = m.M
	if cZ < 0 {
		goto c
	}
	goto K
G:
	if l2 != 3 {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	goto f
H:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	cT = m.G1
	cU = Fn2217(m, l3, a0, b+64, b+88, l2, Y, cT+28420)
	a = m.M
	if cU < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto K
I:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	goto H
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	goto I
at:
	c3 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if c3 == 0 {
		goto ab
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if c4 == 0 {
		goto ac
	}
	a9 = y + 4
	if a9 != 3 {
		x = x + 16
		y = a9
		goto as
	}
	goto f
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bc + 1
aA:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bd + 1
aB:
	c8 = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	z = s
	i = aF
	j = c8
	goto ah
y:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = z
	if af == 0 {
		goto z
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	S = 0
	if j == S {
		I = S
		o = C
		p = D
		q = E
		T = F
		r = G
		U = H
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		I = S
		o = C
		p = D
		q = E
		T = F
		r = G
		U = H
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		I = S
		o = C
		p = D
		q = E
		T = F
		r = G
		U = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	I = S
	o = C
	p = D
	q = E
	T = F
	r = G
	U = H
	goto g
b:
	C = 0
	D = N
	E = O
	F = P
	G = Q
	H = R
	goto y
h:
	ch = 0
	N = ch
	O = ch
	P = ad
	Q = A
	R = ae
	goto b
L:
	aW = 0
	C = aW
	D = aW
	E = aW
	F = aG
	G = A
	H = aH
	goto y
B:
	dK = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[201])))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bN == 0 {
		goto aC
	}
	dM = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, k, bM)
	a = m.M
	f = dM
aD:
	dO = m.G1
	K = 312
	if f != 0 {
		goto aE
	}
	N = k
	O = 0
	P = K
	Q = A
	R = dO + 1200
	goto b
ak:
	dy = m.Env.PyObject_GetAttr(m, aC, bo)
	a = m.M
	e = dy
	goto al
aj:
	bq = 309
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	df = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	dg = m.G22
	if br == 0 {
		ad = bq
		ae = df + 1200
		goto h
	}
	if d != 0 {
		goto aF
	}
	aG = 309
aG:
	if d != 0 {
		goto aH
	}
	aH = db + 1200
aI:
	t = *(*int32)(unsafe.Add(a, uint32(br)+4))
	l = *(*int32)(unsafe.Add(a, uint32(dg)))
	if t == l {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if bs&67108864 == 0 {
		goto aJ
	}
	di = Fn2230(m, t, l)
	a = m.M
	aL = di
M:
	if aL == 0 {
		goto L
	}
C:
	aM = m.G1
	Fn2089(m, aM+28397, aG, aH)
	a = m.M
	Fn2227(m, aa, b+108, b+104, b+100)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[202])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[203])))
	ds = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aN, ds)
	a = m.M
	if J == 0 {
		goto aK
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		k = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	k = J
	goto B
aF:
	aG = 0
	goto aG
aH:
	aH = 0
	goto aI
aJ:
	dj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if -1 < dk {
		goto i
	}
	if -1 < bs {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dl&1073741824 == 0 {
		goto i
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if dm&64 == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aI == 0 {
		goto aL
	}
	dn = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if 1 <= bt {
		goto aM
	}
	ad = bq
	ae = dn + 1200
	goto h
i:
	dq = m.Env.PyErr_GivenExceptionMatches(m, t, l)
	a = m.M
	aL = dq
	goto M
aL:
	aK = t
aN:
	if aK == 0 {
		goto aO
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if bw != l {
		aK = bw
		goto aN
	}
	goto C
aM:
	aJ = aI + 16
	bu = bt
aP:
	do = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if do == l {
		goto C
	}
	bv = bu + -1
	if bv != 0 {
		aJ = aJ + 4
		bu = bv
		goto aP
	}
	goto L
aO:
	dp = m.G18
	aL = base.B2i32(l == dp)
	goto M
aK:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto N
	}
	dt = m.G1
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, by, dv)
	a = m.M
	if dw != 0 {
		goto aQ
	}
	ad = 312
	ae = dt + 1200
	goto h
N:
	dx = m.G1
	bz = Fn2092(m, aN)
	a = m.M
	if bz != 0 {
		k = bz
		goto B
	}
	ad = 312
	ae = dx + 1200
	goto h
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
am:
	dA = m.G9
	if e == dA {
		goto O
	}
	dB = m.G10
	if e == dB {
		goto O
	}
	dC = m.G5
	if e != dC {
		goto aR
	}
O:
	dD = m.G9
	bC = base.B2i32(e == dD)
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	if bC == bF {
		goto aT
	}
	dF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[204])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bH == 0 {
		goto aU
	}
	dH = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, bG)
	a = m.M
	ab = dH
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dJ = m.G1
	if ab != 0 {
		goto aW
	}
	bJ = dJ + 1200
	goto an
aR:
	dE = m.G1
	bA = 0
	bB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bA <= bB {
		bC = bB
		goto aS
	}
	bK = bA
	bL = dE + 1200
	goto ao
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aj = d
	ak = aO
	goto ap
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		aO = d
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
	aO = d
	goto D
aU:
	dI = m.Env.PyObject_GetAttr(m, d, bG)
	a = m.M
	ab = dI
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aO = ab
	goto D
aC:
	dN = m.Env.PyObject_GetAttr(m, k, bM)
	a = m.M
	f = dN
	goto aD
aE:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[199])))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bR == 0 {
		goto aX
	}
	dR = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, g, bQ)
	a = m.M
	c = dR
aY:
	dT = m.G1
	if c != 0 {
		goto aZ
	}
	N = 0
	O = f
	P = K
	Q = A
	R = dT + 1200
	goto b
aX:
	dS = m.Env.PyObject_GetAttr(m, g, bQ)
	a = m.M
	c = dS
	goto aY
aZ:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = m.G32
	if dU != dV {
		goto R
	}
	dW = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if dW == 0 {
		goto R
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS <= 1073741823 {
		goto a0
	}
	n = c
E:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d0 = m.G21
	if dZ == d0 {
		goto a1
	}
	u = 0
	b0 = -2147483648
	B = f
	b1 = b + 68
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	d1 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[205])))
	if v != 0 {
		goto a3
	}
	cb = u
	cc = B
	cd = n
a4:
	d2 = m.G1
	C = cb
	D = 0
	E = cc
	F = K
	G = cd
	H = d2 + 1200
	goto y
S:
	if 1073741823 < aQ {
		n = ac
		goto E
	}
	bV = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		n = ac
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = ac
	goto E
R:
	dX = m.G1
	bU = m.Env.PySequence_List(m, c)
	a = m.M
	if bU != 0 {
		goto a5
	}
	N = c
	O = f
	P = K
	Q = A
	R = dX + 1200
	goto b
a0:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	aQ = bT
	ac = c
	goto S
a5:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = dY
	ac = bU
	goto S
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW + 1
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
a7:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	u = aS
	b0 = 1
	B = aR
	b1 = b + 64
	goto a2
a8:
	aU = 0
	Fn2126(m, L, aU, aU)
	a = m.M
	d3 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if ce <= 1073741823 {
		goto a9
	}
	aV = d3 + 1200
U:
	cg = 0
	N = aU
	O = cg
	P = K
	Q = cg
	R = aV
	goto b
a3:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b2 + 1
ba:
	L = m.Env.PyObject_Vectorcall(m, B, b1, b0, v)
	a = m.M
	if u == 0 {
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto F
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	if L != 0 {
		goto a8
	}
	aT = 0
	cb = aT
	cc = aT
	cd = aT
	goto a4
a9:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	d4 = m.G1
	if cf != 0 {
		aV = d4 + 1200
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d5 = m.G1
	aV = d5 + 1200
	goto U
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, da, b, W, aq, ar, aU, as, aV, at, db, dc, aW, dd, aX, de int32
	var aY, v, aZ, df, a0, dg, a1, w, a2, dh, a3, di, a4, x, a5, dj int32
	var a6, dk, a7, y, a8, dl, a9, dm, ba, z, dn, au, do, bb, X, Y int32
	var g, av, bc, aw, bd, dp, p, dq, be, bf, dr, bg, ds, dt, bh, ax int32
	var du, dv, bi, Z, dw, dx, dy, bj, dz, ay, dA, A, bk, bl, dB, dC int32
	var dD, bm, d, dE, bn, dF, bo, dG, dH, e, bp, bq, dI, dJ, az, aA int32
	var br, bs, bt, bu, i, bv, q, bw, dK, dL, aB, dM, dN, j, bx, aa int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, dO, dP, aC, dQ, dR int32
	var r, dS, dT, bJ, B, C, D, E, F, G, H, I, J, bK, dU, aD int32
	var dV, K, bL, bM, dW, dX, dY, bN, c, bO, dZ, aE, d0, L, bP, bQ int32
	var d1, d2, d3, bR, f, d4, d5, aF, aG, bS, bT, bU, bV, bW, s, k int32
	var bX, bY, d6, l, bZ, t, b0, b1, b2, b3, b4, b5, b6, b7, b8, d7 int32
	var d8, aH, aI, b9, ca, cb, cc, cd, u, n, ce, cf, d9, o, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, aJ, cq, cr, cs, N, aK, aL, aM int32
	var ct, cu, O, cv, cw, aN, aO, P, aP, aQ, aR, cx, cy, Q, R, S int32
	var T, cz, cA, cB, cC, cD, cE, h, cF, U, ab, cG, cH, ac, cI, cJ int32
	var ad, cK, cL, ae, cM, cN, af, cO, cP, ag, cQ, cR, ah, cS, cT, cU int32
	var ai, ea, eb, ec, aj, cV, cW, ak, cX, cY, al, cZ, c0, am, c1, c2 int32
	var an, c3, c4, ao, c5, c6, ap, c7, c8, c9, V int32
	var aS, ed, ee, ef, eg int64
	_, _ = dy, ec
	aT = 0
	da = m.G0
	b = da - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	W = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eg
	if l3 == aT {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 38847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21920
	dw = m.G12
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+104287, b)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto h
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto j
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	c9 = m.G1
	Fn2648(m, c9+38821, 2549, c9+2613)
	a = m.M
	V = 0
d:
	m.G0 = b + 128
	return V
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 38847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 21920
	ea = m.G12
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ai+104287, b+32)
	a = m.M
	goto e
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		V = U
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		V = U
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		V = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	V = U
	goto d
a:
	cF = m.G1
	Fn2648(m, cF+38821, h, cF+2613)
	a = m.M
	U = 0
	goto C
D:
	if S == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	if R == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if Q == 0 {
		h = T
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		h = T
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		h = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = T
	goto a
t:
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	Q = aO
	R = aQ
	S = aP
	T = aR
	goto D
F:
	aN = 0
	aO = aN
	P = cv
	aP = aN
	aQ = aN
	aR = cw
	goto t
G:
	cv = c
	cw = 2598
	goto F
H:
	if N == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = 0
	if aK == O {
		Q = O
		R = O
		S = aL
		T = aM
		goto D
	}
	aO = O
	P = aK
	aP = aL
	aQ = O
	aR = aM
	goto t
b:
	bK = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[210])))
	aD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[211])))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aD, dV)
	a = m.M
	if K == 0 {
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		c = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
	c = K
I:
	bO = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[210])))
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[211])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aE, d0)
	a = m.M
	if L == 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		f = L
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bP + 1
	f = L
J:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d5 = m.G21
	if d4 == d5 {
		goto af
	}
	bW = -2147483648
	s = f
	k = 0
	bX = I
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	bY = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	l = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[213])))
	if l == 0 {
		b7 = s
		b8 = k
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ + 1
ai:
	t = m.Env.PyObject_Vectorcall(m, s, bX, bW, l)
	a = m.M
	if k == 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto v
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if t != 0 {
		goto aj
	}
	b6 = 0
	b7 = b6
	b8 = b6
ah:
	aO = b7
	P = c
	aP = 0
	aQ = b8
	aR = 2598
	goto t
M:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ
	if 1073741823 < aC {
		goto ak
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aC + 1
ak:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bJ = b + 96 | 4
	B = r
	C = r
	D = r
	E = r
	F = r
	G = dT
	H = dS
	I = bJ
	J = bJ
	goto b
N:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aC = dP
	goto M
al:
	bj = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[210])))
	ay = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[214])))
	dA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dz, ay, dA)
	a = m.M
	if A == 0 {
		goto am
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		d = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bk + 1
	d = A
O:
	dE = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[215])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bo == 0 {
		goto an
	}
	dG = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	e = dG
ao:
	if e != 0 {
		goto ap
	}
	cv = d
	cw = 2590
	goto F
y:
	if l2 != 2 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	dp = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(dp)))
	if p < 1073741824 {
		goto as
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
at:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	dr = *(*int32)(unsafe.Add(a, uint32(bf)))
	ax = dr
au:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = du
	if 1073741823 < ax {
		goto N
	}
	dv = m.G5
	bi = ax + 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = bi
	aC = bi
	goto M
z:
	at = 0
	db = m.G1
	dc = Fn2754(m, l3, l1+l2<<2, b+96, at, b+64, l2, aq, db+38847, at)
	a = m.M
	if dc < at {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aW != 0 {
		v = aW
		goto av
	}
	dd = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aX {
		goto aw
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = aX + 1
aw:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	v = aY
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aZ != 0 {
		w = aZ
		goto ax
	}
	df = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < a0 {
		goto ay
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = a0 + 1
ay:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	w = a1
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a2 != 0 {
		x = a2
		goto az
	}
	dh = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aA
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aA:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	x = a4
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 != 0 {
		y = a5
		goto aB
	}
	dj = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < a6 {
		goto aC
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = a6 + 1
aC:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	y = a7
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 != 0 {
		z = a8
		goto aD
	}
	dl = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a9 {
		goto aE
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = a9 + 1
aE:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	z = ba
aD:
	if 1 < uint32(l2) {
		goto P
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dn == 0 {
		cU = l2
		goto B
	}
	au = l2 + 1
	if au == 2 {
		goto P
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+64+au<<2)))
	if do == 0 {
		cU = au
		goto B
	}
P:
	bb = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = b + 96 | 4
	if v != bb {
		goto al
	}
	B = bb
	C = w
	D = x
	E = y
	F = z
	G = X
	H = Y
	I = g
	J = g
	goto b
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	goto z
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto A
aH:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = p + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	if p < 1073741822 {
		goto aI
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	goto N
as:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if p != 1073741823 {
		goto aH
	}
	goto at
aI:
	dt = m.G5
	bh = p + 3
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	ax = bh
	goto au
am:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto Q
	}
	dB = m.G16
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bl, dC)
	a = m.M
	if dD != 0 {
		goto aJ
	}
	h = 2590
	goto a
Q:
	bm = Fn2664(m, ay)
	a = m.M
	if bm != 0 {
		d = bm
		goto O
	}
	h = 2590
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
an:
	dH = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	e = dH
	goto ao
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dJ = m.G21
	if dI == dJ {
		goto aK
	}
	i = 0
	bv = b + 96 | 4
	q = e
	bw = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dK = m.G42
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dL
	aB = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[218])))
	if j == 0 {
		bF = i
		bG = q
		goto aM
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bx + 1
aN:
	aa = m.Env.PyObject_Vectorcall(m, q, bv, bw, j)
	a = m.M
	if i == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if aa != 0 {
		goto aO
	}
	bE = 0
	bF = bE
	bG = bE
aM:
	N = bF
	aK = 0
	aL = bG
	aM = 2590
	goto H
aK:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aP:
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	i = aA
	bv = b + 96
	q = az
	bw = 3
	goto aL
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = X
		H = Y
		I = g
		J = g
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bI
	if bI != 0 {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = X
		H = Y
		I = g
		J = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	B = v
	C = w
	D = x
	E = y
	F = z
	G = X
	H = Y
	I = g
	J = g
	goto b
ad:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto V
	}
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bM, dX)
	a = m.M
	if dY != 0 {
		goto aR
	}
	h = 2596
	goto a
V:
	bN = Fn2664(m, aD)
	a = m.M
	if bN != 0 {
		c = bN
		goto I
	}
	h = 2596
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
ae:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aS
	}
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bR = Fn2664(m, aE)
	a = m.M
	if bR == 0 {
		goto G
	}
	f = bR
	goto J
af:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bS + 1
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bT + 1
aU:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto W
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	bW = 1
	s = aF
	k = aG
	bX = b + 96
	goto ag
aj:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = m.G21
	if d7 == d8 {
		goto aV
	}
	cd = -2147483648
	u = c
	n = 0
	ce = J
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	cf = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d9
	o = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[220])))
	if o == 0 {
		cq = t
		cr = u
		cs = n
		goto aX
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cg + 1
aY:
	ch = m.Env.PyObject_Vectorcall(m, u, ce, cd, o)
	a = m.M
	if n == 0 {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ch != 0 {
		U = ch
		goto C
	}
	aJ = 0
	cq = aJ
	cr = aJ
	cs = aJ
aX:
	N = cq
	aK = cr
	aL = cs
	aM = 2596
	goto H
aV:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b9 + 1
aZ:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
a0:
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
	cd = 1
	u = aH
	n = aI
	ce = b + 96
	goto aW
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, da, b, W, aq, ar, aU, as, aV, at, db, dc, aW, dd, aX, de int32
	var aY, v, aZ, df, a0, dg, a1, w, a2, dh, a3, di, a4, x, a5, dj int32
	var a6, dk, a7, y, a8, dl, a9, dm, ba, z, dn, au, do, bb, X, Y int32
	var g, av, bc, aw, bd, dp, p, dq, be, bf, dr, bg, ds, dt, bh, ax int32
	var du, dv, bi, Z, dw, dx, dy, bj, dz, ay, dA, A, bk, bl, dB, dC int32
	var dD, bm, d, dE, bn, dF, bo, dG, dH, e, bp, bq, dI, dJ, az, aA int32
	var br, bs, bt, bu, i, bv, q, bw, dK, dL, aB, dM, dN, j, bx, aa int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, dO, dP, aC, dQ, dR int32
	var r, dS, dT, bJ, B, C, D, E, F, G, H, I, J, bK, dU, aD int32
	var dV, K, bL, bM, dW, dX, dY, bN, c, bO, dZ, aE, d0, L, bP, bQ int32
	var d1, d2, d3, bR, f, d4, d5, aF, aG, bS, bT, bU, bV, bW, s, k int32
	var bX, bY, d6, l, bZ, t, b0, b1, b2, b3, b4, b5, b6, b7, b8, d7 int32
	var d8, aH, aI, b9, ca, cb, cc, cd, u, n, ce, cf, d9, o, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, aJ, cq, cr, cs, N, aK, aL, aM int32
	var ct, cu, O, cv, cw, aN, aO, P, aP, aQ, aR, cx, cy, Q, R, S int32
	var T, cz, cA, cB, cC, cD, cE, h, cF, U, ab, cG, cH, ac, cI, cJ int32
	var ad, cK, cL, ae, cM, cN, af, cO, cP, ag, cQ, cR, ah, cS, cT, cU int32
	var ai, ea, eb, ec, aj, cV, cW, ak, cX, cY, al, cZ, c0, am, c1, c2 int32
	var an, c3, c4, ao, c5, c6, ap, c7, c8, c9, V int32
	var aS, ed, ee, ef, eg int64
	_, _ = dy, ec
	aT = 0
	da = m.G0
	b = da - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	W = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eg
	if l3 == aT {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 38377
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21920
	dw = m.G12
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+104287, b)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto h
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto j
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	c9 = m.G1
	Fn2648(m, c9+38351, 2852, c9+2613)
	a = m.M
	V = 0
d:
	m.G0 = b + 128
	return V
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 38377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 21920
	ea = m.G12
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ai+104287, b+32)
	a = m.M
	goto e
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		V = U
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		V = U
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		V = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	V = U
	goto d
a:
	cF = m.G1
	Fn2648(m, cF+38351, h, cF+2613)
	a = m.M
	U = 0
	goto C
D:
	if S == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	if R == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if Q == 0 {
		h = T
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		h = T
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		h = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = T
	goto a
t:
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	Q = aO
	R = aQ
	S = aP
	T = aR
	goto D
F:
	aN = 0
	aO = aN
	P = cv
	aP = aN
	aQ = aN
	aR = cw
	goto t
G:
	cv = c
	cw = 2902
	goto F
H:
	if N == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = 0
	if aK == O {
		Q = O
		R = O
		S = aL
		T = aM
		goto D
	}
	aO = O
	P = aK
	aP = aL
	aQ = O
	aR = aM
	goto t
b:
	bK = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[210])))
	aD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[211])))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aD, dV)
	a = m.M
	if K == 0 {
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		c = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
	c = K
I:
	bO = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[210])))
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[211])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aE, d0)
	a = m.M
	if L == 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		f = L
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bP + 1
	f = L
J:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d5 = m.G21
	if d4 == d5 {
		goto af
	}
	bW = -2147483648
	s = f
	k = 0
	bX = I
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	bY = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	l = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[213])))
	if l == 0 {
		b7 = s
		b8 = k
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ + 1
ai:
	t = m.Env.PyObject_Vectorcall(m, s, bX, bW, l)
	a = m.M
	if k == 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto v
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if t != 0 {
		goto aj
	}
	b6 = 0
	b7 = b6
	b8 = b6
ah:
	aO = b7
	P = c
	aP = 0
	aQ = b8
	aR = 2902
	goto t
M:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ
	if 1073741823 < aC {
		goto ak
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aC + 1
ak:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bJ = b + 96 | 4
	B = r
	C = r
	D = r
	E = r
	F = r
	G = dT
	H = dS
	I = bJ
	J = bJ
	goto b
N:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aC = dP
	goto M
al:
	bj = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[210])))
	ay = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[214])))
	dA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dz, ay, dA)
	a = m.M
	if A == 0 {
		goto am
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		d = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bk + 1
	d = A
O:
	dE = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[215])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bo == 0 {
		goto an
	}
	dG = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	e = dG
ao:
	if e != 0 {
		goto ap
	}
	cv = d
	cw = 2894
	goto F
y:
	if l2 != 2 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	dp = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(dp)))
	if p < 1073741824 {
		goto as
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
at:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	dr = *(*int32)(unsafe.Add(a, uint32(bf)))
	ax = dr
au:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = du
	if 1073741823 < ax {
		goto N
	}
	dv = m.G5
	bi = ax + 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = bi
	aC = bi
	goto M
z:
	at = 0
	db = m.G1
	dc = Fn2754(m, l3, l1+l2<<2, b+96, at, b+64, l2, aq, db+38377, at)
	a = m.M
	if dc < at {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aW != 0 {
		v = aW
		goto av
	}
	dd = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aX {
		goto aw
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = aX + 1
aw:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	v = aY
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aZ != 0 {
		w = aZ
		goto ax
	}
	df = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < a0 {
		goto ay
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = a0 + 1
ay:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	w = a1
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a2 != 0 {
		x = a2
		goto az
	}
	dh = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aA
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aA:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	x = a4
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 != 0 {
		y = a5
		goto aB
	}
	dj = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < a6 {
		goto aC
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = a6 + 1
aC:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	y = a7
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 != 0 {
		z = a8
		goto aD
	}
	dl = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a9 {
		goto aE
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = a9 + 1
aE:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	z = ba
aD:
	if 1 < uint32(l2) {
		goto P
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dn == 0 {
		cU = l2
		goto B
	}
	au = l2 + 1
	if au == 2 {
		goto P
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+64+au<<2)))
	if do == 0 {
		cU = au
		goto B
	}
P:
	bb = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = b + 96 | 4
	if v != bb {
		goto al
	}
	B = bb
	C = w
	D = x
	E = y
	F = z
	G = X
	H = Y
	I = g
	J = g
	goto b
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	goto z
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto A
aH:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = p + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	if p < 1073741822 {
		goto aI
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	goto N
as:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if p != 1073741823 {
		goto aH
	}
	goto at
aI:
	dt = m.G5
	bh = p + 3
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	ax = bh
	goto au
am:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto Q
	}
	dB = m.G16
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bl, dC)
	a = m.M
	if dD != 0 {
		goto aJ
	}
	h = 2894
	goto a
Q:
	bm = Fn2664(m, ay)
	a = m.M
	if bm != 0 {
		d = bm
		goto O
	}
	h = 2894
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
an:
	dH = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	e = dH
	goto ao
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dJ = m.G21
	if dI == dJ {
		goto aK
	}
	i = 0
	bv = b + 96 | 4
	q = e
	bw = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dK = m.G42
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dL
	aB = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[218])))
	if j == 0 {
		bF = i
		bG = q
		goto aM
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bx + 1
aN:
	aa = m.Env.PyObject_Vectorcall(m, q, bv, bw, j)
	a = m.M
	if i == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if aa != 0 {
		goto aO
	}
	bE = 0
	bF = bE
	bG = bE
aM:
	N = bF
	aK = 0
	aL = bG
	aM = 2894
	goto H
aK:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aP:
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	i = aA
	bv = b + 96
	q = az
	bw = 3
	goto aL
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = X
		H = Y
		I = g
		J = g
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bI
	if bI != 0 {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = X
		H = Y
		I = g
		J = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	B = v
	C = w
	D = x
	E = y
	F = z
	G = X
	H = Y
	I = g
	J = g
	goto b
ad:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto V
	}
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bM, dX)
	a = m.M
	if dY != 0 {
		goto aR
	}
	h = 2900
	goto a
V:
	bN = Fn2664(m, aD)
	a = m.M
	if bN != 0 {
		c = bN
		goto I
	}
	h = 2900
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
ae:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aS
	}
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bR = Fn2664(m, aE)
	a = m.M
	if bR == 0 {
		goto G
	}
	f = bR
	goto J
af:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bS + 1
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bT + 1
aU:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto W
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	bW = 1
	s = aF
	k = aG
	bX = b + 96
	goto ag
aj:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = m.G21
	if d7 == d8 {
		goto aV
	}
	cd = -2147483648
	u = c
	n = 0
	ce = J
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	cf = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d9
	o = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[227])))
	if o == 0 {
		cq = t
		cr = u
		cs = n
		goto aX
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cg + 1
aY:
	ch = m.Env.PyObject_Vectorcall(m, u, ce, cd, o)
	a = m.M
	if n == 0 {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ch != 0 {
		U = ch
		goto C
	}
	aJ = 0
	cq = aJ
	cr = aJ
	cs = aJ
aX:
	N = cq
	aK = cr
	aL = cs
	aM = 2900
	goto H
aV:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b9 + 1
aZ:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
a0:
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
	cd = 1
	u = aH
	n = aI
	ce = b + 96
	goto aW
}
func Fn5190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn5192(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn5206(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G24
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn5195(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 8338
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G18
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G18
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G18
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 8332
	goto r
s:
	ad = 8370
	goto t
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, b, aB, aC, c, G, aD, d, aE, aF, aG, aH, H, aI, I, u int32
	var J, v, w, K, L, x, N, aJ, k, O, y, z, P, aK, Q, A int32
	var g, aL, aM, aN, p, B, R, C, S, aO, T, D, U, aP, V, l int32
	var E, aQ, q, aR, W, X, Y, r, Z, aa, aS, ab, aT, ac, aU, aV int32
	var aW, ad, aX, aY, aZ, e, ae, af, a0, ag, a1, ah, a2, a3, a4, ai int32
	var a5, a6, a7, a8, aj, a9, f, ak, al, h, am, an, ba, F, s, ao int32
	var ap, bb, bc, n, aq, bd, ar, as, be, i, bf, bg, bh, at, au, av int32
	var t, bi, j, bj, bk, bl, aw, ax, ay, az, o int32
	_, _ = aZ, bc
	aA = m.G0
	b = aA - 32
	m.G0 = b
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	if aB == 0 {
		goto v
	}
	Fn5192(m, l0)
	a = m.M
a:
	o = 0
e:
	m.G0 = b + 32
	return o
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
w:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		q = 1
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto n
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto n
	}
	I = 1
	if l1 == d {
		k = I
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= J {
		goto y
	}
	O = 0
z:
	q = O
h:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aR = Fn5206(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= aR {
		goto g
	}
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bi = Fn5195(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bi {
	case 0:
		goto B
	case 1:
		o = j
		goto e
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
g:
	Fn5208(m, l1, l2, l3, 0)
	a = m.M
	goto A
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aQ
	goto h
n:
	if H&67108864 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto C
	}
	E = 0
r:
	q = E
	goto h
b:
	O = k
	goto z
x:
	x = l1
D:
	if x == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if N != d {
		x = N
		goto D
	}
	k = I
	goto b
y:
	v = u + 16
	w = J + -1
F:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = base.B2i32(K == d)
	if K == d {
		k = L
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	k = L
	goto b
E:
	aJ = m.G18
	k = base.B2i32(d == aJ)
	goto b
C:
	z = d + 16
	P = y
G:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aK {
		goto H
	}
	Q = P + -1
	if Q != 0 {
		z = z + 4
		P = Q
		goto G
	}
	A = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aN&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R < 1 {
		goto c
	}
	C = B + 16
	S = R
K:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if aO == g {
		l = p
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	C = C + 4
	S = T
	goto K
H:
	E = 1
	goto r
d:
	E = l
	goto r
L:
	l = 0
	goto d
c:
	V = A + 1
	if V != y {
		A = V
		goto I
	}
	goto L
J:
	D = l1
M:
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if U != g {
		D = U
		goto M
	}
	l = p
	goto d
N:
	aP = m.G18
	if g == aP {
		l = p
		goto d
	}
	goto c
o:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[229])))
	if ab != aT {
		goto O
	}
	ac = Fn5200(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	h = ac
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ba)
	o = h
	goto e
Q:
	Fn5196(m, l0)
	a = m.M
	goto g
O:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[230])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn5200(m, aW, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[231])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto Q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	o = ag
	goto e
R:
	if l4 == 0 {
		goto S
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	if ah != 0 {
		goto T
	}
	a2 = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = a2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = f
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		h = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	aj = 1
V:
	a9 = Fn5166(m, e, b|4, aj+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = a9
	goto k
T:
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+11065)
	a = m.M
	if a4 != 0 {
		goto u
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		f = ai
		goto k
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto u
	}
	a6 = m.G1
	a7 = m.G19
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+43629)
	a = m.M
u:
	f = 0
	goto k
U:
	aj = 2
	goto V
P:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = Fn5207(m, bb, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	bd = Fn5195(m, l0, n, b+28, aq)
	a = m.M
	if n == aq {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(be)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bd {
	case 0:
	case 1:
		o = i
		goto e
	default:
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[228])))
	at = 0
	Fn5198(m, i, base.B2i32(bg == bh), at)
	a = m.M
	if i == at {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av == 0 {
		az = i
		goto q
	}
	goto a
B:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[228])))
	aw = 0
	Fn5198(m, j, base.B2i32(bk == bl), aw)
	a = m.M
	if j == aw {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	az = j
	goto q
}
func Fn5206(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, h, A, B, C, D, E, e, F, i, j, o, p, G int32
	var H, I, J, K, L, N, O, P, f, k, Q, q, l, r, s, c int32
	var d, t, u, n, v, g, w, x int32
	_ = P
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	if h != A {
		goto e
	}
	B = Fn5190(m, l0, b+4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
	d = C
a:
	t = -1
	if c == t {
		goto f
	}
	u = 0
g:
	v = u
	g = d
h:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	g = n
	goto h
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[230])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn5190(m, F, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[232])))
	if h == H {
		I = Fn5210(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[233])))
	if h == K {
		L = Fn5211(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[234])))
	P = m.Env.PyObject_GetOptionalAttr(m, l0, O, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn5166(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = 0
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	u = t
	goto g
}
func Fn5210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G24
	k = Fn5215(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+8370)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn5211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G24
	k = Fn5216(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+8370)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn5215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+13111)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn5217(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4784
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+47277, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+104489)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn5200(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn5216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+13111)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn5217(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 53414
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+47277, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+104442)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 3925
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G75
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G24
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G23
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+8332)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn5200(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[235])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G18
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G18
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G18
	c = base.B2i32(d == aI)
	goto a
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, dD, b, dE, aE, aF, bj, dF, dG, v, af, dH, dI, dJ, ag, bk int32
	var ah, dK, bl, bm, bn, ai, dL, dM, dN, bo, bp, bq, dO, aG, dP, G int32
	var br, bs, dQ, dR, dS, bt, n, dT, bu, dU, bv, dV, dW, o, aH, bw int32
	var bx, dX, dY, aI, aJ, by, bz, bA, bB, bC, B, H, bD, d, bE, bF int32
	var bG, bH, aK, dZ, bI, bJ, aL, bK, bL, d0, d1, bM, d2, d3, d4, j int32
	var d5, p, d6, aM, w, d7, bN, aN, bO, aO, bP, d8, x, f, g, bQ int32
	var d9, aP, ea, I, bR, bS, eb, ec, ed, bT, q, ee, ef, aQ, aR, bU int32
	var bV, bW, bX, J, C, bY, bZ, aj, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, eg, aS, eh, K, cd, r, ce, L, cf, N, cg int32
	var c, k, ch, ei, aT, ej, O, ci, cj, ek, el, em, ck, cl, en, eo int32
	var ep, cm, h, cn, eq, er, co, es, et, eu, y, cp, cq, cr, cs, ev int32
	var ew, ct, ex, ey, ez, D, eA, eB, aU, aV, cu, cv, cw, cx, cy, P int32
	var E, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, e, eC, eD, eE, eF int32
	var cJ, eG, cK, aW, cL, aX, aY, cM, cN, aZ, cO, eH, Q, cP, a0, a1 int32
	var cQ, eI, cR, a2, F, eJ, eK, eL, ak, a3, cS, a4, cT, eM, cU, a5 int32
	var cV, eN, cW, R, a6, eO, al, cX, cY, eP, eQ, am, cZ, c0, c1, c2 int32
	var c3, c4, a7, an, c5, c6, c7, eR, c8, eS, c9, ao, da, db, dc, dd int32
	var eT, de, eU, df, eV, eW, S, a8, a9, ba, bb, dg, ap, dh, di, dj int32
	var dk, dl, dm, bc, T, U, V, W, X, dn, do, Y, Z, aa, z, dp int32
	var dq, aq, ar, as, at, au, dr, ds, av, aw, ax, A, dt, du, dv, ab int32
	var ac, ay, dw, bd, be, az, bf, eX, aA, bg, aB, aC, bh, dx, s, t int32
	var u, dy, dz, l, i, aD, dA, dB, dC, ad, ae int32
	var eY int64
	_, _, _ = dJ, dN, eQ
	bi = 0
	dD = m.G0
	b = dD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	dE = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eY
	if l3 == bi {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto b
	}
	if aE == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 33378
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 104833
	dL = m.G12
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ai+104287, b)
	a = m.M
b:
	dC = m.G1
	Fn5173(m, dC+33361, 115, dC+1582)
	a = m.M
	ad = 0
	ae = b
f:
	m.G0 = ae + 80
	return ad
a:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if aD == 0 {
		ad = l
		ae = i
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dA {
		ad = l
		ae = i
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dB
	if dB != 0 {
		ad = l
		ae = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ad = l
	ae = i
	goto f
ak:
	bq = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[237])))
	aG = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[238])))
	dP = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aG, dP)
	a = m.M
	if G == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		n = G
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = br + 1
	n = G
L:
	dT = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[239])))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bv == 0 {
		goto am
	}
	dV = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, n, bu)
	a = m.M
	o = dV
an:
	if o != 0 {
		goto ao
	}
	aH = 0
	aq = aH
	ar = n
	as = aH
	at = 123
	au = aH
ap:
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		av = aq
		aw = as
		ax = at
		A = au
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		av = aq
		aw = as
		ax = at
		A = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	av = aq
	aw = as
	ax = at
	A = au
i:
	if A == 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto j
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	ab = av
	ac = aw
	ay = ax
k:
	dw = m.G1
	Fn5173(m, dw+33361, ay, dw+1582)
	a = m.M
	bd = 0
	if ab == bd {
		s = bd
		t = ac
		u = b
		goto g
	}
	be = bd
	az = ab
	bf = ac
M:
	eX = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = be
	bg = az
	aB = bf
	aC = b
	bh = eX
aq:
	if 1073741823 < bh {
		s = aA
		t = aB
		u = aC
		goto g
	}
	dx = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dx
	if dx != 0 {
		s = aA
		t = aB
		u = aC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	s = aA
	t = aB
	u = aC
g:
	if t == 0 {
		l = s
		i = u
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		l = s
		i = u
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		l = s
		i = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = s
	i = u
	goto a
ar:
	if v == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
l:
	dK = m.G5
	if ah != dK {
		goto ak
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		l = bl
		i = b
		goto a
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	l = bn
	i = b
	goto a
J:
	if l2 != 1 {
		goto aj
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bk {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bk + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = ag
	goto l
K:
	dF = m.G1
	dG = Fn5314(m, l3, l1+l2<<2, b+64, b+60, l2, aE, dF+33378)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dG < 0 {
		goto ar
	}
	if l2 != 0 {
		ah = v
		goto l
	}
	if v != 0 {
		ah = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 33378
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 104833
	dH = m.G12
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, af+104287, b+32)
	a = m.M
	goto b
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto K
N:
	ab = 0
	ac = dv
	ay = 123
	goto k
O:
	dv = 0
	goto N
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto au
	}
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bs, dR)
	a = m.M
	if dS == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bt = Fn5176(m, aG)
	a = m.M
	if bt == 0 {
		goto O
	}
	n = bt
	goto L
am:
	dW = m.Env.PyObject_GetAttr(m, n, bu)
	a = m.M
	o = dW
	goto an
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dY = m.G21
	if dX == dY {
		goto av
	}
	bC = b + 68
	B = 0
	H = o
	bD = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	d = Fn5166(m, H, bC, bD)
	a = m.M
	if B == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	aK = 0
	if d == aK {
		dv = aK
		goto N
	}
	dZ = m.G5
	if d != dZ {
		goto ax
	}
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		l = bI
		i = b
		goto a
	}
	aL = m.G5
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK
	aA = aL
	bg = aL
	aB = 0
	aC = b
	bh = bK
	goto aq
av:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = by + 1
ay:
	bz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bz {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bz + 1
az:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	bC = b + 64
	B = aJ
	H = aI
	bD = 2
	goto aw
ax:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = m.G11
	d1 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[240])))
	if bL == d0 {
		goto aA
	}
	d2 = m.G33
	if bL != d2 {
		goto aB
	}
aA:
	d3 = Fn5339(m, d, bM)
	a = m.M
	j = d3
aC:
	if j != 0 {
		goto aD
	}
	ab = d
	ac = aK
	ay = 127
	goto k
aB:
	d4 = m.Env.PyObject_GetItem(m, d, bM)
	a = m.M
	j = d4
	goto aC
aD:
	d5 = m.G5
	if j == d5 {
		goto h
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aM = d6
aE:
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	if w == 0 {
		goto aF
	}
	d7 = m.G5
	if w != d7 {
		goto aG
	}
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if bN != 0 {
		aM = bN
		goto aE
	}
	aN = 0
	x = aN
	f = aN
	g = aN
aH:
	bQ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[237])))
	aP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[241])))
	ea = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aP, ea)
	a = m.M
	if I == 0 {
		goto aI
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		q = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bR + 1
	q = I
S:
	ee = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ef = m.G21
	if ee == ef {
		goto aJ
	}
	J = q
	C = 0
	bY = b + 68
	bZ = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	aj = Fn5166(m, J, bY, bZ)
	a = m.M
	if C == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if aj == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	if f == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if x == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	if g == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	cc = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[237])))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[242])))
	eh = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aS, eh)
	a = m.M
	if K == 0 {
		goto aL
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		h = K
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cd + 1
	h = K
V:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = m.G11
	er = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[243])))
	if cn == eq {
		goto aM
	}
	es = m.G33
	if cn != es {
		goto aN
	}
aM:
	et = Fn5339(m, d, co)
	a = m.M
	y = et
aO:
	cp = 134
	cq = 0
	if y != 0 {
		goto aP
	}
	cr = 0
	T = cr
	U = h
	V = cp
	W = cq
	X = cr
W:
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		Y = T
		Z = V
		aa = W
		z = X
		goto r
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		Y = T
		Z = V
		aa = W
		z = X
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	Y = T
	Z = V
	aa = W
	z = X
r:
	if z == 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if Y == 0 {
		av = d
		aw = j
		ax = Z
		A = aa
		goto i
	}
	aq = d
	ar = Y
	as = j
	at = Z
	au = aa
	goto ap
X:
	dg = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = x
	if ap == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dh {
		goto t
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = di
	if di != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto u
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto v
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bc = 0
	if a8 == bc {
		Y = bc
		Z = a9
		aa = ba
		z = bb
		goto r
	}
	T = bc
	U = a8
	V = a9
	W = ba
	X = bb
	goto W
w:
	if c == e {
		al = 1
		goto x
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+84))
	if -1 < eD {
		goto y
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if eE&64 == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(eF)+84))
	if -1 < cJ {
		goto Y
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eG&64 == 0 {
		goto Y
	}
	cK = 1
	if c == e {
		Q = cK
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aW == 0 {
		goto aQ
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if 1 <= cL {
		goto aR
	}
	cP = 0
aS:
	al = cP
x:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if r == 0 {
		goto aa
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eP == k {
		goto aa
	}
	eQ = m.Env.PyException_SetTraceback(m, r, k)
	a = m.M
aa:
	am = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = r
	if am == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if al != 0 {
		goto aT
	}
	a7 = 0
	a8 = a7
	a9 = 130
	ba = a7
	bb = a7
	goto X
ab:
	a8 = c
	a9 = 131
	ba = k
	bb = r
	goto X
C:
	ab = d
	ac = j
	ay = 134
	goto k
aL:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aU
	}
	en = m.G16
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, cl, eo)
	a = m.M
	if ep == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cm = Fn5176(m, aS)
	a = m.M
	if cm == 0 {
		goto C
	}
	h = cm
	goto V
o:
	r = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
	if r != 0 {
		goto aV
	}
	ce = 0
	c = ce
	k = ce
D:
	ch = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[237])))
	aT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[244])))
	ej = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aT, ej)
	a = m.M
	if O == 0 {
		goto aW
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		e = O
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ci + 1
	e = O
	goto w
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bO + 1
aX:
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bP {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bP + 1
aY:
	d8 = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	f = aO
	g = d8
	goto aH
aI:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aZ
	}
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bS, ec)
	a = m.M
	if ed == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bT = Fn5176(m, aP)
	a = m.M
	if bT == 0 {
		goto o
	}
	q = bT
	goto S
aJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bU {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU + 1
a0:
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bV {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bV + 1
a1:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto ac
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	J = aQ
	C = aR
	bY = b + 64
	bZ = 2
	goto aK
aV:
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cf + 1
a2:
	N = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if N == 0 {
		c = L
		k = 0
		goto D
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		c = L
		k = N
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cg + 1
	c = L
	k = N
	goto D
aW:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a3
	}
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, cj, el)
	a = m.M
	if em == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ck = Fn5176(m, aT)
	a = m.M
	if ck != 0 {
		e = ck
		goto w
	}
	goto ab
aN:
	eu = m.Env.PyObject_GetItem(m, d, co)
	a = m.M
	y = eu
	goto aO
aP:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = m.G11
	ew = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[245])))
	if cs == ev {
		goto a4
	}
	ex = m.G33
	if cs != ex {
		goto a5
	}
a4:
	ey = Fn5339(m, d, ct)
	a = m.M
	D = ey
a6:
	if D != 0 {
		goto a7
	}
	T = y
	U = h
	V = cp
	W = cq
	X = 0
	goto W
a5:
	ez = m.Env.PyObject_GetItem(m, d, ct)
	a = m.M
	D = ez
	goto a6
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eB = m.G21
	if eA == eB {
		goto a8
	}
	cy = b + 68
	P = h
	E = 0
	cz = -2147483646
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	cA = Fn5166(m, P, cy, cz)
	a = m.M
	if E == 0 {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto ae
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto af
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	if cA == 0 {
		goto C
	}
	be = cA
	az = d
	bf = j
	goto M
a8:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cu + 1
ba:
	cv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cv + 1
bb:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	cy = b + 64
	P = aU
	E = aV
	cz = 3
	goto a9
y:
	eO = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	al = eO
	goto x
Y:
	if cJ&67108864 == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= a0 {
		goto bc
	}
	a6 = 0
ah:
	al = a6
	goto x
c:
	cP = Q
	goto aS
aQ:
	aZ = c
bd:
	if aZ == 0 {
		goto be
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if cO != e {
		aZ = cO
		goto bd
	}
	Q = cK
	goto c
aR:
	aX = aW + 16
	aY = cL + -1
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	cN = base.B2i32(cM == e)
	if cM == e {
		Q = cN
		goto c
	}
	if aY != 0 {
		aX = aX + 4
		aY = aY + -1
		goto bf
	}
	Q = cN
	goto c
be:
	eH = m.G18
	Q = base.B2i32(e == eH)
	goto c
bc:
	a1 = e + 16
	cQ = a0
bg:
	eI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if c == eI {
		goto bh
	}
	cR = cQ + -1
	if cR != 0 {
		a1 = a1 + 4
		cQ = cR
		goto bg
	}
	a2 = 0
bi:
	F = *(*int32)(unsafe.Add(a, uint32(e+16+a2<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	if -1 < eK {
		goto d
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if eL&64 == 0 {
		goto d
	}
	ak = 1
	if c == F {
		R = ak
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a3 == 0 {
		goto bj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if cS < 1 {
		goto d
	}
	a4 = a3 + 16
	cT = cS
bk:
	eM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eM == F {
		R = ak
		goto e
	}
	cU = cT + -1
	if cU == 0 {
		goto d
	}
	a4 = a4 + 4
	cT = cU
	goto bk
bh:
	a6 = 1
	goto ah
e:
	a6 = R
	goto ah
bl:
	R = 0
	goto e
d:
	cW = a2 + 1
	if cW != a0 {
		a2 = cW
		goto bi
	}
	goto bl
bj:
	a5 = c
bm:
	if a5 == 0 {
		goto bn
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cV != F {
		a5 = cV
		goto bm
	}
	R = ak
	goto e
bn:
	eN = m.G18
	if F == eN {
		R = ak
		goto e
	}
	goto d
aT:
	an = *(*int32)(unsafe.Add(a, uint32(p)+88))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = c5
	if an == c5 {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto F
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	eR = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < c8 {
		goto bo
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = c8 + 1
bo:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = x
	if ao == 0 {
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto G
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	eT = m.G5
	if g == 0 {
		S = eT
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	eU = m.G5
	if 1073741823 < de {
		S = eU
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = df
	eV = m.G5
	if df != 0 {
		S = eV
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	eW = m.G5
	S = eW
I:
	if d != 0 {
		be = S
		az = d
		bf = j
		goto M
	}
	s = S
	t = j
	u = b
	goto g
}
func Fn6539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn6541(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn6556(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G24
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn6544(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[246])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[247])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 8338
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G18
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G18
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G18
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 8332
	goto r
s:
	ad = 8370
	goto t
}
func Fn6550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, b, aB, aC, c, G, aD, d, aE, aF, aG, aH, H, aI, I, u int32
	var J, v, w, K, L, x, N, aJ, k, O, y, z, P, aK, Q, A int32
	var g, aL, aM, aN, p, B, R, C, S, aO, T, D, U, aP, V, l int32
	var E, aQ, q, aR, W, X, Y, r, Z, aa, aS, ab, aT, ac, aU, aV int32
	var aW, ad, aX, aY, aZ, e, ae, af, a0, ag, a1, ah, a2, a3, a4, ai int32
	var a5, a6, a7, a8, aj, a9, f, ak, al, h, am, an, ba, F, s, ao int32
	var ap, bb, bc, n, aq, bd, ar, as, be, i, bf, bg, bh, at, au, av int32
	var t, bi, j, bj, bk, bl, aw, ax, ay, az, o int32
	_, _ = aZ, bc
	aA = m.G0
	b = aA - 32
	m.G0 = b
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	if aB == 0 {
		goto v
	}
	Fn6541(m, l0)
	a = m.M
a:
	o = 0
e:
	m.G0 = b + 32
	return o
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
w:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		q = 1
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto n
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto n
	}
	I = 1
	if l1 == d {
		k = I
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= J {
		goto y
	}
	O = 0
z:
	q = O
h:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aR = Fn6556(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= aR {
		goto g
	}
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bi = Fn6544(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bi {
	case 0:
		goto B
	case 1:
		o = j
		goto e
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
g:
	Fn6558(m, l1, l2, l3, 0)
	a = m.M
	goto A
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aQ
	goto h
n:
	if H&67108864 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto C
	}
	E = 0
r:
	q = E
	goto h
b:
	O = k
	goto z
x:
	x = l1
D:
	if x == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if N != d {
		x = N
		goto D
	}
	k = I
	goto b
y:
	v = u + 16
	w = J + -1
F:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = base.B2i32(K == d)
	if K == d {
		k = L
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	k = L
	goto b
E:
	aJ = m.G18
	k = base.B2i32(d == aJ)
	goto b
C:
	z = d + 16
	P = y
G:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aK {
		goto H
	}
	Q = P + -1
	if Q != 0 {
		z = z + 4
		P = Q
		goto G
	}
	A = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aN&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R < 1 {
		goto c
	}
	C = B + 16
	S = R
K:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if aO == g {
		l = p
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	C = C + 4
	S = T
	goto K
H:
	E = 1
	goto r
d:
	E = l
	goto r
L:
	l = 0
	goto d
c:
	V = A + 1
	if V != y {
		A = V
		goto I
	}
	goto L
J:
	D = l1
M:
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if U != g {
		D = U
		goto M
	}
	l = p
	goto d
N:
	aP = m.G18
	if g == aP {
		l = p
		goto d
	}
	goto c
o:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[247])))
	if ab != aT {
		goto O
	}
	ac = Fn6550(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	h = ac
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ba)
	o = h
	goto e
Q:
	Fn6545(m, l0)
	a = m.M
	goto g
O:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[248])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn6550(m, aW, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[249])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto Q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	o = ag
	goto e
R:
	if l4 == 0 {
		goto S
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	if ah != 0 {
		goto T
	}
	a2 = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = a2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = f
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		h = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	aj = 1
V:
	a9 = Fn6515(m, e, b|4, aj+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = a9
	goto k
T:
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+11065)
	a = m.M
	if a4 != 0 {
		goto u
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		f = ai
		goto k
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto u
	}
	a6 = m.G1
	a7 = m.G19
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+43629)
	a = m.M
u:
	f = 0
	goto k
U:
	aj = 2
	goto V
P:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = Fn6557(m, bb, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	bd = Fn6544(m, l0, n, b+28, aq)
	a = m.M
	if n == aq {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(be)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bd {
	case 0:
	case 1:
		o = i
		goto e
	default:
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[246])))
	at = 0
	Fn6548(m, i, base.B2i32(bg == bh), at)
	a = m.M
	if i == at {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av == 0 {
		az = i
		goto q
	}
	goto a
B:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[246])))
	aw = 0
	Fn6548(m, j, base.B2i32(bk == bl), aw)
	a = m.M
	if j == aw {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	az = j
	goto q
}
func Fn6556(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, h, A, B, C, D, E, e, F, i, j, o, p, G int32
	var H, I, J, K, L, N, O, P, f, k, Q, q, l, r, s, c int32
	var d, t, u, n, v, g, w, x int32
	_ = P
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[247])))
	if h != A {
		goto e
	}
	B = Fn6539(m, l0, b+4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
	d = C
a:
	t = -1
	if c == t {
		goto f
	}
	u = 0
g:
	v = u
	g = d
h:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	g = n
	goto h
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[248])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn6539(m, F, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[250])))
	if h == H {
		I = Fn6560(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[251])))
	if h == K {
		L = Fn6561(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[252])))
	P = m.Env.PyObject_GetOptionalAttr(m, l0, O, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn6515(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = 0
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	u = t
	goto g
}
func Fn6560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G24
	k = Fn6565(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+8370)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn6561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G24
	k = Fn6566(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+8370)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn6565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+13111)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn6567(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4784
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+47277, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+104489)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn6550(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn6566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+13111)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn6567(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 53414
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+47277, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+104442)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 3925
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G75
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G24
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G23
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+8332)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn6550(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[253])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G18
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G18
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G18
	c = base.B2i32(d == aI)
	goto a
}
func Fn7848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn7850(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn7864(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G24
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn7853(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[254])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 8338
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G18
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G18
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G18
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 8332
	goto r
s:
	ad = 8370
	goto t
}
func Fn7859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, G, aE, d, aF, aG, aH, aI, H, aJ, I, u int32
	var J, v, w, K, L, x, N, aK, k, O, y, z, P, aL, Q, A int32
	var g, aM, aN, aO, p, B, R, C, S, aP, T, D, U, aQ, V, l int32
	var E, aR, q, aS, W, X, Y, r, Z, aa, aT, ab, aU, ac, aV, aW int32
	var aX, ad, aY, aZ, a0, e, ae, af, a1, ag, a2, ah, a3, a4, a5, ai int32
	var a6, a7, a8, a9, aj, ak, ba, f, al, am, h, an, ao, bb, F, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto v
	}
	Fn7850(m, l0)
	a = m.M
a:
	o = 0
e:
	m.G0 = b + 32
	return o
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
w:
	aE = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < H {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto n
	}
	I = 1
	if l1 == d {
		k = I
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= J {
		goto y
	}
	O = 0
z:
	q = O
h:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aS = Fn7864(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= aS {
		goto g
	}
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn7853(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto B
	case 1:
		o = j
		goto e
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
g:
	Fn7866(m, l1, l2, l3)
	a = m.M
	goto A
i:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
	goto h
n:
	if H&67108864 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto C
	}
	E = 0
r:
	q = E
	goto h
b:
	O = k
	goto z
x:
	x = l1
D:
	if x == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if N != d {
		x = N
		goto D
	}
	k = I
	goto b
y:
	v = u + 16
	w = J + -1
F:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = base.B2i32(K == d)
	if K == d {
		k = L
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	k = L
	goto b
E:
	aK = m.G18
	k = base.B2i32(d == aK)
	goto b
C:
	z = d + 16
	P = y
G:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
		goto H
	}
	Q = P + -1
	if Q != 0 {
		z = z + 4
		P = Q
		goto G
	}
	A = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R < 1 {
		goto c
	}
	C = B + 16
	S = R
K:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
		l = p
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	C = C + 4
	S = T
	goto K
H:
	E = 1
	goto r
d:
	E = l
	goto r
L:
	l = 0
	goto d
c:
	V = A + 1
	if V != y {
		A = V
		goto I
	}
	goto L
J:
	D = l1
M:
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if U != g {
		D = U
		goto M
	}
	l = p
	goto d
N:
	aQ = m.G18
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	aT = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[255])))
	if ab != aU {
		goto O
	}
	ac = Fn7859(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	h = ac
f:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto e
Q:
	Fn7854(m, l0)
	a = m.M
	goto g
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[256])))
	if ab == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn7859(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[257])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	o = ag
	goto e
R:
	if l4 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ah != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = a3
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		h = f
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		h = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	aj = 1
V:
	ak = 0
	ba = Fn7827(m, e, b|4, aj+base.B2i32(l3 != ak)|-2147483648, ak)
	a = m.M
	f = ba
	goto k
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+11065)
	a = m.M
	if a5 != 0 {
		goto u
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		f = ai
		goto k
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		goto u
	}
	a7 = m.G1
	a8 = m.G19
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+43629)
	a = m.M
u:
	f = 0
	goto k
U:
	aj = 2
	goto V
P:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn7865(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn7853(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto e
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[254])))
	au = 0
	Fn7857(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
B:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[254])))
	ax = 0
	Fn7857(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn7864(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, A, h, B, C, D, E, F, e, G, i, j, o, p, H int32
	var I, J, K, L, N, O, P, Q, f, k, R, q, r, l, s, t int32
	var c, d, u, v, n, w, g, x, y int32
	_ = Q
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	A = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	if h != B {
		goto e
	}
	C = Fn7848(m, l0, b+4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = C
	d = D
a:
	u = -1
	if c == u {
		goto f
	}
	v = 0
g:
	w = v
	g = d
h:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	w = 0
	g = n
	goto h
e:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[256])))
	if h != F {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn7848(m, G, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[258])))
	if h == I {
		J = Fn7868(m, l0, b)
		a = m.M
		n = J
		goto c
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[259])))
	if h == L {
		N = Fn7869(m, l0, b)
		a = m.M
		n = N
		goto c
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[260])))
	Q = m.Env.PyObject_GetOptionalAttr(m, l0, P, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	r = 0
	l = Fn7827(m, f, b+8|4, -2147483648, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = r
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	v = u
	goto g
}
func Fn7868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G24
	k = Fn7873(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+8370)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn7869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G24
	k = Fn7874(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+8370)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+13111)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn7875(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4784
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+47277, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+104489)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn7859(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+13111)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn7875(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 53414
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+47277, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+104442)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 3925
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G75
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G24
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G23
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+8332)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn7859(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[261])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G18
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G18
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G18
	c = base.B2i32(d == aI)
	goto a
}
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, cx, b, d, cy, cz, aA, cA, cB, cC, cD, aB, ad, cE, aC, cF int32
	var cG, e, cH, cI, cJ, cK, aD, ae, af, ag, ah, aE, aF, aG, aH, aI int32
	var aJ, aK, cL, ai, cM, J, aL, aM, cN, cO, cP, aj, o, cQ, aN, cR int32
	var aO, cS, cT, g, p, aP, aQ, cU, cV, T, ak, aR, aS, aT, aU, K int32
	var y, aV, aW, al, j, aX, aY, aZ, a0, a1, cW, a2, a3, q, cX, a4 int32
	var a5, a6, h, cY, a7, a8, r, a9, ba, bb, U, cZ, bc, s, c0, V int32
	var am, bd, be, bf, bg, z, L, bh, bi, an, i, bj, bk, bl, bm, bn int32
	var bo, bp, c1, ao, t, c2, bq, ap, br, aq, bs, c3, A, B, C, bt int32
	var bu, c4, c5, W, bv, bw, bx, by, u, bz, bA, c6, c7, D, bB, bC int32
	var bD, bE, bF, bG, bH, c8, ar, E, F, k, G, as, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, c9, bR, da, bS, db, dc, dd, bT, de, df, dg int32
	var dh, H, bU, bV, bW, bX, di, dj, bY, bZ, dk, dl, X, N, O, v int32
	var P, b0, dm, dn, do, Q, l, b1, b2, b3, b4, dp, dq, dr, ds, dt int32
	var at, b5, b6, du, dv, dw, dx, au, dy, av, dz, dA, w, b7, b8, dB int32
	var dC, f, b9, ca, dD, R, dE, dF, aw, dG, dH, dI, dJ, cb, n, dK int32
	var dL, dM, dN, dO, ax, cc, cd, S, ce, cf, cg, dP, ch, ay, dQ, ci int32
	var dR, dS, dT, dU, cj, dV, ck, az, dW, cl, dX, dY, Y, Z, cm, cn int32
	var c, aa, co, cp, x, ab, cq, cr, ac, cs, ct, dZ, cu, d0, cv int32
	var cw int64
	I = 0
	cx = m.G0
	b = cx - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cy {
	case 0:
		goto U
	case 1:
		goto V
	default:
		cv = I
	}
W:
	m.G0 = b + 32
	return cv
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cv = d0
	goto W
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7844(m, l0)
	a = m.M
	goto s
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ac == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dZ == 0 {
		goto c
	}
	Fn8037(m, 0)
	a = m.M
	cu = m.G1
	Fn7816(m, cu+67033, x, cu+1028)
	a = m.M
	goto c
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		x = c
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		x = c
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		x = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	x = c
	goto b
j:
	dV = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[262])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if cl == 0 {
		goto X
	}
	dX = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, az, ck)
	a = m.M
	Y = dX
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if Y != 0 {
		goto Z
	}
	c = 346
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b7 + 1
aa:
	b8 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	f = m.Env.PyObject_VectorcallMethod(m, dC, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if f != 0 {
		goto ab
	}
	x = 343
	goto b
e:
	b0 = m.G1
	Fn7816(m, b0+67006, X, b0+1028)
	a = m.M
	Fn7817(m, l1, b+20, b+24, b+16)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = do
	Q = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if Q == 0 {
		goto k
	}
	l = Fn7870(m, v, Q, 0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if l == 0 {
		goto k
	}
	dp = m.G9
	if l == dp {
		goto w
	}
	dq = m.G10
	if l == dq {
		goto w
	}
	dr = m.G5
	if l != dr {
		goto ac
	}
w:
	ds = m.G9
	at = base.B2i32(l == ds)
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if at < 0 {
		goto k
	}
	if at != 0 {
		goto ae
	}
	du = m.Env.PyThreadState_Get(m)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn7862(m, du, dv, dw, dx)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
k:
	Fn7818(m, l1, O, N, P)
	a = m.M
	c = 339
	goto a
af:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, a3)
	a = m.M
	c = p
	goto a
l:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		c = p
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = p
	goto a
ag:
	di = m.G4
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetObject(m, dj, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto l
m:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
y:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK
	if F == bK {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	if k == 0 {
		goto d
	}
	c9 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[265])))
	da = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(da)+64))
	if bS != 0 {
		goto ah
	}
	db = m.Env.PyObject_Call(m, k, bR, int32(0))
	a = m.M
	H = db
z:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if H != 0 {
		goto ai
	}
	c = 339
	goto a
B:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aF != 0 {
		goto j
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI != 0 {
		goto aj
	}
	x = 336
	goto b
V:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cw
	ag = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cw
	if l2 != 0 {
		goto ak
	}
	X = 341
	N = ah
	O = ae
	v = af
	P = ag
	goto e
U:
	cz = m.G5
	if l2 == cz {
		goto al
	}
	aA = 334
	if l2 == 0 {
		c = aA
		goto a
	}
	cA = m.G1
	cB = m.G12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.Env.PyErr_SetString(m, cC, cA+57674)
	a = m.M
	c = aA
	goto a
al:
	cD = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[262])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aC == 0 {
		goto am
	}
	cF = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, ad, aB)
	a = m.M
	e = cF
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto ao
	}
	x = 335
	goto b
am:
	cG = m.Env.PyObject_GetAttr(m, ad, aB)
	a = m.M
	e = cG
	goto an
ao:
	cH = m.G9
	if e == cH {
		goto D
	}
	cI = m.G10
	if e == cI {
		goto D
	}
	cJ = m.G5
	if e != cJ {
		goto ap
	}
D:
	cK = m.G9
	aF = base.B2i32(e == cK)
	goto B
ap:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aD {
		aF = aD
		goto B
	}
	c = 335
	goto a
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aE {
		ar = l2
		E = ah
		F = ae
		k = af
		G = ag
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE + 1
	ar = l2
	E = ah
	F = ae
	k = af
	G = ag
	goto m
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[266])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[267])))
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ai, cM)
	a = m.M
	if J == aJ {
		goto aq
	}
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	o = J
as:
	cQ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[268])))
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aO == 0 {
		goto at
	}
	cS = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, aN)
	a = m.M
	g = cS
au:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	p = 339
	if g == 0 {
		c = p
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = m.G21
	if cU == cV {
		goto av
	}
	K = g
	y = 0
	aV = b + 8
	aW = -2147483648
aw:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	j = Fn7827(m, K, aV, aW, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if y == al {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	if j == a1 {
		c = p
		goto a
	}
	cW = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[269])))
	q = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if q == 0 {
		goto af
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cX)+136))
	if a4 != 0 {
		goto ax
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		h = q
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a5 + 1
	h = q
G:
	cY = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[270])))
	r = m.Env.X_PyType_Lookup(m, a7, a8)
	a = m.M
	if r == 0 {
		goto ag
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+136))
	if ba != 0 {
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	bc = a9
	s = r
aA:
	c0 = m.G21
	if bc == c0 {
		goto aB
	}
	z = 0
	L = s
	bh = b + 8
	bi = -2147483648
aC:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	i = Fn7827(m, L, bh, bi, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if z == an {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	if i == bn {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ao = c1
aD:
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	if t == 0 {
		goto aE
	}
	c2 = m.G5
	if t != c2 {
		goto aF
	}
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bq != 0 {
		ao = bq
		goto aD
	}
	ap = 0
	A = ap
	B = ap
	C = ap
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
aH:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	W = m.Env.PyObject_VectorcallMethod(m, c5, b+4, int32(-2147483647), bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if W != 0 {
		goto aI
	}
	X = 340
	N = A
	O = B
	v = h
	P = C
	goto e
aq:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto K
	}
	cN = m.G16
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aM, cO)
	a = m.M
	if cP != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c = 339
	goto a
K:
	aj = Fn7832(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	if aj != 0 {
		o = aj
		goto as
	}
	c = 339
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
at:
	cT = m.Env.PyObject_GetAttr(m, o, aN)
	a = m.M
	g = cT
	goto au
av:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aR {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR + 1
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	K = T
	y = ak
	aV = b + 4
	aW = 1
	goto aw
ax:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, q, j, a2)
	a = m.M
	if a6 == 0 {
		c = p
		goto a
	}
	h = a6
	goto G
ay:
	U = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, r, j, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	if U == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bc = cZ
	s = U
	goto aA
aB:
	V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bd + 1
aM:
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < be {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = be + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	z = am
	L = V
	bh = b + 4
	bi = 1
	goto aC
aF:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = br + 1
aO:
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs + 1
aP:
	c3 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	A = t
	B = aq
	C = c3
	goto aG
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bz + 1
aQ:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	D = m.Env.PyObject_VectorcallMethod(m, c7, b+4, int32(-2147483647), bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = 341
	if D == bD {
		X = bE
		N = A
		O = B
		v = h
		P = C
		goto e
	}
	bF = Fn8045(m, l0, D, b+28)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if bF == 1 {
		goto aR
	}
	if bF != 0 {
		X = bE
		N = A
		O = B
		v = h
		P = C
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ar = c8
	E = A
	F = B
	k = h
	G = C
	goto m
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	Fn7855(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
ah:
	dc = m.G1
	dd = m.Env.Py_EnterRecursiveCall(m, dc+11065)
	a = m.M
	if dd != 0 {
		goto Q
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, k, bR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bT != 0 {
		H = bT
		goto z
	}
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de != 0 {
		goto Q
	}
	df = m.G1
	dg = m.G19
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetString(m, dh, df+43629)
	a = m.M
Q:
	H = 0
	goto z
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
ae:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn7793(m, dy)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7793(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn7793(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	Fn7818(m, l1, O, N, P)
	a = m.M
	goto d
ac:
	dt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	at = dt
	goto ad
ab:
	dD = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[273])))
	dE = m.G5
	if R != dE {
		goto aS
	}
	dF = m.G5
	if f != dF {
		goto f
	}
	S = 1
g:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cg
	if S == cg {
		goto j
	}
	dP = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[262])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if ci == 0 {
		goto aT
	}
	dR = m.G9
	dS = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, ay, ch, dR)
	a = m.M
	cj = dS
aU:
	if 0 <= cj {
		goto j
	}
	c = 344
	goto a
f:
	cb = 343
	n = m.Env.PyObject_RichCompare(m, f, R, int32(2))
	a = m.M
	if n == 0 {
		c = cb
		goto a
	}
	dK = m.G9
	if n == dK {
		goto S
	}
	dL = m.G10
	if n == dL {
		goto S
	}
	dM = m.G5
	if n != dM {
		goto aV
	}
S:
	dN = m.G9
	ax = base.B2i32(n == dN)
aW:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if ax < 0 {
		c = cb
		goto a
	}
	S = ax
	goto g
aS:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G29
	if aw == dG {
		goto f
	}
	dH = m.G28
	if aw != dH {
		goto aX
	}
	if f != R {
		goto f
	}
	S = 1
	goto g
aX:
	dI = m.G27
	if aw != dI {
		goto f
	}
	if f == R {
		S = 1
		goto g
	}
	dJ = m.Env.PyUnicode_Equal(m, f, R)
	a = m.M
	S = base.B2i32(dJ != 0)
	goto g
aV:
	dO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ax = dO
	goto aW
aT:
	dT = m.G9
	dU = m.Env.PyObject_SetAttr(m, ay, ch, dT)
	a = m.M
	cj = dU
	goto aU
X:
	dY = m.Env.PyObject_GetAttr(m, az, ck)
	a = m.M
	Y = dY
	goto Y
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	if Z == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto c
}
func Fn8949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, bW, b, d, bX, bY, ac, bZ, b0, b1, J, ad, b2, b3, ae, b4 int32
	var b5, b6, e, b7, v, b8, b9, K, ca, cb, cc, af, g, cd, ce, cf int32
	var cg, ch, L, ag, ah, ci, w, ai, aj, ak, cj, N, ck, x, al, am int32
	var cl, cm, cn, an, co, cp, O, ao, cq, cr, ap, cs, ct, cu, k, cv int32
	var cw, aq, ar, as, cx, cy, at, cz, au, P, cA, av, cB, cC, f, cD int32
	var cE, cF, cG, aw, ax, ay, az, aA, l, aB, aC, cH, cI, y, aD, aE int32
	var aF, aG, aH, aI, Q, aJ, aK, cJ, aL, R, cK, aM, cL, cM, cN, cO int32
	var aN, n, aO, cP, cQ, cR, S, aP, aQ, o, aR, cS, aS, cT, cU, cV int32
	var z, aT, aU, aV, aW, aX, aY, cW, G, aZ, a0, p, a1, cX, i, cY int32
	var cZ, T, U, a2, a3, a4, a5, A, q, a6, a7, c0, c1, c2, B, a8 int32
	var a9, ba, bb, bc, bd, be, bf, V, bg, bh, bi, bj, c3, H, bk, bl int32
	var r, s, bm, bn, h, c4, c5, W, X, bo, bp, bq, br, C, bs, t int32
	var bt, bu, D, bv, bw, bx, by, bz, c6, j, c7, c8, Y, Z, bA, bB int32
	var bC, bD, u, E, bE, bF, c9, da, db, F, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, aa, bO, bP, bQ, bR, dc, I, bS, bT, c, dd, bU, de, bV int32
	ab = 0
	bW = m.G0
	b = bW - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bX {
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
	default:
		bV = ab
	}
V:
	m.G0 = b + 32
	return bV
c:
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bV = de
	goto V
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8842(m, l0)
	a = m.M
	goto c
a:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dd == 0 {
		goto b
	}
	bU = m.G1
	Fn8954(m)
	a = m.M
	Fn8828(m, bU+93909, c, bU+1834)
	a = m.M
	goto b
W:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
d:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		goto b
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bR + 1
	goto b
j:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c5 = m.G21
	if c4 == c5 {
		goto X
	}
	C = h
	bs = b + 4
	t = 0
	bt = -2147483648
Y:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	D = Fn8834(m, C, bs, bt)
	a = m.M
	if t == bu {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if D != 0 {
		goto Z
	}
	c = 93
	goto a
e:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		c = s
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
aa:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
f:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		goto b
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = bj + 1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		i = p
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a1 + 1
	cX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = cX
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = m.G21
	if cY == cZ {
		goto ac
	}
	A = i
	q = 0
	a6 = b | 4
	a7 = -2147483645
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	B = Fn8834(m, A, a6, a7)
	a = m.M
	if q == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bc = 105
	if B == 0 {
		c = bc
		goto a
	}
	bd = Fn8953(m, l0, B, b+28)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if bd == 1 {
		goto aa
	}
	if bd != 0 {
		c = bc
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
t:
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aO + 1
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	S = m.Env.PyObject_VectorcallMethod(m, cR, b, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if S != 0 {
		goto af
	}
	c = 103
	goto a
v:
	if 0 <= aN {
		goto t
	}
	c = 101
	goto a
ag:
	cN = m.G9
	cO = m.Env.PyObject_SetAttr(m, R, aL, cN)
	a = m.M
	aN = cO
	goto v
ah:
	Fn8852(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
w:
	cJ = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[276])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if aM == 0 {
		goto ag
	}
	cL = m.G9
	cM = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, R, aL, cL)
	a = m.M
	aN = cM
	goto v
x:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if ay != 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 1
ai:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	y = m.Env.PyObject_VectorcallMethod(m, cI, b, int32(-2147483647), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aF = 100
	if y == 0 {
		c = aF
		goto a
	}
	aG = Fn8953(m, l0, y, b+28)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if aG == 1 {
		goto ah
	}
	if aG != 0 {
		c = aF
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto w
U:
	if l2 != 0 {
		goto f
	}
	c = 105
	goto a
T:
	if l2 != 0 {
		goto aj
	}
	c = 104
	goto a
S:
	if l2 != 0 {
		goto w
	}
	c = 100
	goto a
ak:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[278])))
	if cp == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cq = m.G11
	cr = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[274])))
	if ao == cq {
		goto al
	}
	cs = m.G33
	if ao != cs {
		goto am
	}
al:
	ct = Fn8951(m, O, ap)
	a = m.M
	k = ct
an:
	if k != 0 {
		goto ao
	}
	c = 97
	goto a
R:
	if l2 != 0 {
		goto d
	}
	c = 94
	goto a
Q:
	bY = m.G5
	if l2 == bY {
		goto ap
	}
	ac = 88
	if l2 == 0 {
		c = ac
		goto a
	}
	bZ = m.G1
	b0 = m.G12
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+57674)
	a = m.M
	c = ac
	goto a
ap:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b2 = m.G11
	b3 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[274])))
	if ad == b2 {
		goto aq
	}
	b4 = m.G33
	if ad != b4 {
		goto ar
	}
aq:
	b5 = Fn8951(m, J, ae)
	a = m.M
	e = b5
as:
	if e != 0 {
		goto at
	}
	c = 92
	goto a
ar:
	b6 = m.Env.PyObject_GetItem(m, J, ae)
	a = m.M
	e = b6
	goto as
at:
	b7 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[279])))
	b8 = m.G5
	if v != b8 {
		goto au
	}
	b9 = m.G5
	if e != b9 {
		goto g
	}
	w = 1
h:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto D
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if w == 0 {
		goto ak
	}
	ak = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[280])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[281])))
	ck = *(*int32)(unsafe.Add(a, uint32(N)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cj, N, ck)
	a = m.M
	if x == 0 {
		goto av
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		h = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	h = x
	goto j
aw:
	ci = m.Env.PyUnicode_Equal(m, e, v)
	a = m.M
	w = base.B2i32(ci != 0)
	goto h
g:
	af = 92
	g = m.Env.PyObject_RichCompare(m, e, v, int32(2))
	a = m.M
	if g == 0 {
		r = e
		s = af
		goto e
	}
	cd = m.G9
	if g == cd {
		goto E
	}
	ce = m.G10
	if g == ce {
		goto E
	}
	cf = m.G5
	if g != cf {
		goto ax
	}
E:
	cg = m.G9
	L = base.B2i32(g == cg)
ay:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto F
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if 0 <= L {
		w = L
		goto h
	}
	r = e
	s = af
	goto e
au:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G29
	if K == ca {
		goto g
	}
	cb = m.G28
	if K != cb {
		goto az
	}
	if e != v {
		goto g
	}
	w = 1
	goto h
az:
	cc = m.G27
	if K != cc {
		goto g
	}
	if e != v {
		goto aw
	}
	w = 1
	goto h
ax:
	ch = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	L = ch
	goto ay
av:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto G
	}
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, am, cm)
	a = m.M
	if cn != 0 {
		goto aA
	}
	c = 93
	goto a
G:
	an = Fn8831(m, N)
	a = m.M
	if an != 0 {
		h = an
		goto j
	}
	c = 93
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
C:
	cz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[276])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if av == 0 {
		goto aB
	}
	cB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, P, au)
	a = m.M
	f = cB
aC:
	if f != 0 {
		goto aD
	}
	c = 99
	goto a
am:
	cu = m.Env.PyObject_GetItem(m, O, ap)
	a = m.M
	k = cu
	goto an
ao:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[282])))
	aq = Fn8952(m, k, cw)
	a = m.M
	if !(0 <= aq) {
		r = k
		s = 97
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto H
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if aq != 0 {
		goto C
	}
	cx = m.G40
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	at = 0
	Fn8864(m, cy, at, at)
	a = m.M
	c = 97
	goto a
aB:
	cC = m.Env.PyObject_GetAttr(m, P, au)
	a = m.M
	f = cC
	goto aC
aD:
	cD = m.G9
	if f == cD {
		goto I
	}
	cE = m.G10
	if f == cE {
		goto I
	}
	cF = m.G5
	if f != cF {
		goto aE
	}
I:
	cG = m.G9
	ay = base.B2i32(f == cG)
	goto x
aE:
	aw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aw {
		ay = aw
		goto x
	}
	r = f
	s = 99
	goto e
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ax {
		p = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax + 1
	p = l2
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		aS = S
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR + 1
	cS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = cS
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	z = m.Env.PyObject_VectorcallMethod(m, cV, b, int32(-2147483645), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto J
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	aV = 104
	if z == 0 {
		c = aV
		goto a
	}
	aW = Fn8953(m, l0, z, b+28)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	if aW == 1 {
		goto aG
	}
	if aW != 0 {
		c = aV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = cW
	goto m
aG:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
ac:
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a2 + 1
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a3 + 1
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	A = T
	q = U
	a6 = b
	a7 = 4
	goto ad
X:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bo + 1
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bp + 1
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	C = W
	bs = b
	t = X
	bt = 1
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		j = D
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	j = c6
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = m.G21
	if c7 == c8 {
		goto aM
	}
	u = 0
	E = j
	bE = b | 4
	bF = -2147483645
aN:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	db = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	F = Fn8834(m, E, bE, bF)
	a = m.M
	if u == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	bK = 94
	if F == 0 {
		c = bK
		goto a
	}
	bL = Fn8953(m, l0, F, b+28)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if bL == 1 {
		goto W
	}
	if bL != 0 {
		c = bK
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto d
aM:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	u = Z
	E = Y
	bE = b
	bF = 4
	goto aN
}
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, cS, b, al, am, an, aR, ao, aS, ap, aT, aq, aU, ar, aV, cT int32
	var cU, aW, cV, S, aX, w, cW, as, cX, at, cY, au, cZ, T, aY, av int32
	var aw, aZ, ax, a0, ay, a1, az, a2, c0, U, a3, E, c1, a4, a5, c2 int32
	var c3, c4, o, a6, a7, c5, c6, p, c7, aA, c8, F, a8, a9, c9, da int32
	var db, ba, f, dc, dd, G, q, bb, bc, bd, be, de, bf, aB, df, bg int32
	var H, r, bh, I, bi, bj, e, bk, bl, bm, bn, bo, bp, bq, br, dg int32
	var aC, dh, J, bs, bt, di, dj, dk, bu, h, dl, dm, aD, aE, bv, bw int32
	var bx, by, j, s, bz, bA, dn, t, bB, c, bC, bD, bE, bF, bG, bH int32
	var bI, do, bJ, dp, bK, dq, dr, x, ds, dt, d, bL, bM, bN, bO, du int32
	var dv, dw, dx, bP, bQ, bR, bS, bT, dy, aF, dz, K, bU, bV, dA, dB int32
	var dC, bW, bX, aG, bY, bZ, V, b0, b1, b2, b3, b4, b5, b6, aH, aI int32
	var aJ, W, aK, aL, aM, b7, b8, aN, g, dD, b9, dE, ca, dF, dG, y int32
	var dH, dI, aO, aP, cb, cc, cd, ce, cf, L, z, cg, ch, ci, cj, ck int32
	var cl, cm, cn, A, B, C, D, co, cp, N, O, X, cq, aQ, P, Q int32
	var cr, k, l, n, cs, ct, u, v, cu, cv, i, Y, cw, cx, Z, cy int32
	var cz, aa, cA, cB, ab, cC, cD, ac, cE, cF, ad, ae, dJ, dK, dL, af int32
	var cG, cH, ag, cI, cJ, ah, cK, cL, ai, cM, cN, aj, cO, cP, cQ, R int32
	var cR, dM, dN, dO int64
	_, _, _ = c1, c4, dL
	ak = 0
	cS = m.G0
	b = cS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cR
	al = m.G1
	dM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	if l3 == ak {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto k
	}
	if am == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 55380
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21920
	c1 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ad
	}
	a4 = E + 5130
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 4 {
		goto af
	}
	a5 = 5
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c2 = m.G12
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, E+104287, b)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	cQ = m.G1
	Fn8828(m, cQ+55346, 181, cQ+1834)
	a = m.M
	R = 0
f:
	m.G0 = b + 128
	return R
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cH
	if cH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 55380
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 21920
	dJ = m.G12
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ae+104287, b+32)
	a = m.M
	goto k
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[280])))
	aA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[288])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c7, aA, c8)
	a = m.M
	if F == 0 {
		goto ah
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		f = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
	f = F
F:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G21
	if dc != dd {
		goto ai
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bc + 1
ak:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	de = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[289])))
	if bf == 0 {
		goto al
	}
	H = G
	r = bf
	bh = b + 64
	I = q
	bi = 1
am:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + 1
an:
	e = m.Env.PyObject_Vectorcall(m, H, bh, bi, r)
	a = m.M
	if I == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if e != 0 {
		goto ao
	}
	bq = m.G1
	Fn8828(m, bq+55346, 188, bq+1834)
	a = m.M
	i = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac == 0 {
		R = i
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		R = i
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		R = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	R = i
	goto f
z:
	switch l2 + -4 {
	case 0:
		av = ak
		goto J
	case 1:
		goto ap
	default:
		goto ac
	}
A:
	cT = m.G1
	cU = Fn8936(m, l3, l1+l2<<2, b+64, b+96, l2, am, cT+55380)
	a = m.M
	if cU < 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aW != 0 {
		w = aW
		goto aq
	}
	cV = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[287])))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	w = S
aq:
	if 3 < uint32(l2) {
		o = w
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cW != 0 {
		goto as
	}
	ad = l2
	goto g
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	goto A
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	goto B
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	goto C
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	goto D
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	goto E
as:
	as = l2 + 1
	if as == 4 {
		o = w
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b+96+as<<2)))
	if cX == 0 {
		ad = as
		goto g
	}
	at = l2 + 2
	if at == 4 {
		o = w
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+96+at<<2)))
	if cY == 0 {
		ad = at
		goto g
	}
	au = l2 + 3
	if au == 4 {
		o = w
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b+96+au<<2)))
	if cZ == 0 {
		ad = au
		goto g
	}
	o = w
	goto a
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	if av != 0 {
		o = av
		goto a
	}
	c0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[287])))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a3 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	o = U
	goto a
ap:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	av = T
	goto J
ad:
	a4 = E + 5883
	goto ae
af:
	a5 = 4
	goto ag
h:
	if v == 0 {
		i = u
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		i = u
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		i = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = u
	goto c
b:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		u = k
		v = l
		goto h
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		u = k
		v = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = k
	v = l
	goto h
d:
	cr = m.G1
	Fn8828(m, cr+55346, P, cr+1834)
	a = m.M
	k = 0
	l = Q
	n = e
	goto b
K:
	P = 190
	Q = 0
	goto d
i:
	cq = m.G1
	Fn8828(m, cq+55346, X, cq+1834)
	a = m.M
	aQ = 0
	if O == aQ {
		u = aQ
		v = N
		goto h
	}
	k = aQ
	l = N
	n = O
	goto b
j:
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < co {
		N = B
		O = C
		X = D
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	if cp != 0 {
		N = B
		O = C
		X = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	N = B
	O = C
	X = D
	goto i
u:
	dD = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[291])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if ca == 0 {
		goto aE
	}
	dF = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	y = dF
aF:
	if y != 0 {
		goto aG
	}
	A = g
	B = c
	C = e
	D = 192
	goto j
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		goto M
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b8
	if b8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	aN = 0
	if aK == aN {
		N = aN
		O = aL
		X = aM
		goto i
	}
	A = aK
	B = aN
	C = aL
	D = aM
	goto j
v:
	W = aH
	aK = 0
	aL = aI
	aM = aJ
	goto L
N:
	aH = G
	aI = b2
	aJ = b1
	goto v
O:
	b6 = m.G1
	Fn8828(m, b6+55346, 188, b6+1834)
	a = m.M
	i = 0
	goto c
ah:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aH
	}
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, a9, da)
	a = m.M
	if db == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	ba = Fn8831(m, aA)
	a = m.M
	if ba == 0 {
		goto O
	}
	f = ba
	goto F
aI:
	aH = f
	aI = 0
	aJ = 188
	goto v
aJ:
	b5 = 190
	if j == 0 {
		goto aK
	}
	W = j
	aK = s
	aL = e
	aM = b5
	goto L
al:
	b1 = 188
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto N
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aH = G
	aI = b2
	aJ = b1
	goto v
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	df = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[289])))
	if bg == aB {
		goto aI
	}
	H = f
	r = bg
	bh = b + 68
	I = aB
	bi = -2147483648
	goto am
ao:
	br = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[280])))
	aC = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[290])))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aC, dh)
	a = m.M
	if J == 0 {
		goto aL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		h = J
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bs + 1
	h = J
P:
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dm = m.G21
	if dl == dm {
		goto aM
	}
	j = 0
	s = h
	bz = b + 64 | 4
	bA = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	dn = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[292])))
	if t == 0 {
		goto aJ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bB + 1
aO:
	c = m.Env.PyObject_Vectorcall(m, s, bz, bA, t)
	a = m.M
	if j == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto w
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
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
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if c != 0 {
		goto aP
	}
	V = 190
x:
	b0 = m.G1
	Fn8828(m, b0+55346, V, b0+1834)
	a = m.M
	k = 0
	l = c
	n = e
	goto b
aL:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aQ
	}
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bt, dj)
	a = m.M
	if dk == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bu = Fn8831(m, aC)
	a = m.M
	if bu == 0 {
		goto K
	}
	h = bu
	goto P
aM:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + 1
aR:
	bw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bw + 1
aS:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	j = aE
	s = aD
	bz = b + 64
	bA = 2
	goto aN
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bI + 1
aT:
	do = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[291])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bK == 0 {
		goto aU
	}
	dq = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, bJ)
	a = m.M
	x = dq
aV:
	if x != 0 {
		goto aW
	}
	A = p
	B = c
	C = e
	D = 191
	goto j
aU:
	dr = m.Env.PyObject_GetAttr(m, c, bJ)
	a = m.M
	x = dr
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d = m.Env.PyObject_VectorcallMethod(m, dt, b+64, int32(-2147483645), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	if d == 0 {
		P = 191
		Q = c
		goto d
	}
	du = m.G9
	if d == du {
		goto V
	}
	dv = m.G10
	if d == dv {
		goto V
	}
	dw = m.G5
	if d != dw {
		goto aX
	}
V:
	dx = m.G9
	bQ = base.B2i32(d == dx)
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if bQ == 0 {
		goto aZ
	}
	bT = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[280])))
	aF = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[294])))
	dz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aF, dz)
	a = m.M
	if K == 0 {
		goto a0
	}
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		g = K
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bU + 1
	g = K
	goto u
a1:
	aG = 191
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		V = aG
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		V = aG
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	V = aG
	goto x
aX:
	bP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bP < 0 {
		goto a1
	}
	bQ = bP
	goto aY
aZ:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX <= 1073741823 {
		goto a2
	}
	k = c
	l = c
	n = e
	goto b
a0:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto X
	}
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bV, dB)
	a = m.M
	if dC != 0 {
		goto a3
	}
	P = 192
	Q = c
	goto d
X:
	bW = Fn8831(m, aF)
	a = m.M
	if bW != 0 {
		g = bW
		goto u
	}
	P = 192
	Q = c
	goto d
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a2:
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
	k = c
	l = c
	n = e
	goto b
aK:
	A = s
	B = 0
	C = e
	D = b5
	goto j
aE:
	dG = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	y = dG
	goto aF
aG:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = m.G21
	if dH == dI {
		goto a4
	}
	cf = b + 68
	L = g
	z = 0
	cg = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ch = Fn8834(m, L, cf, cg)
	a = m.M
	if z == 0 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto Z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	if ch != 0 {
		k = ch
		l = c
		n = e
		goto b
	}
	P = 192
	Q = c
	goto d
a4:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cb {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cb + 1
a6:
	cc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc + 1
a7:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		goto aa
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	cf = b + 64
	L = aO
	z = aP
	cg = 2
	goto a5
}
func Fn9103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn9105(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn9120(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G24
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn9108(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[295])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[296])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 8338
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G23
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G18
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G18
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G18
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 8332
	goto r
s:
	ad = 8370
	goto t
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, b, aB, aC, c, G, aD, d, aE, aF, aG, aH, H, aI, I, u int32
	var J, v, w, K, L, x, N, aJ, k, O, y, z, P, aK, Q, A int32
	var g, aL, aM, aN, p, B, R, C, S, aO, T, D, U, aP, V, l int32
	var E, aQ, q, aR, W, X, Y, r, Z, aa, aS, ab, aT, ac, aU, aV int32
	var aW, ad, aX, aY, aZ, e, ae, af, a0, ag, a1, ah, a2, a3, a4, ai int32
	var a5, a6, a7, a8, aj, a9, f, ak, al, h, am, an, ba, F, s, ao int32
	var ap, bb, bc, n, aq, bd, ar, as, be, i, bf, bg, bh, at, au, av int32
	var t, bi, j, bj, bk, bl, aw, ax, ay, az, o int32
	_, _ = aZ, bc
	aA = m.G0
	b = aA - 32
	m.G0 = b
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	if aB == 0 {
		goto v
	}
	Fn9105(m, l0)
	a = m.M
a:
	o = 0
e:
	m.G0 = b + 32
	return o
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
w:
	aD = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		q = 1
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto n
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto n
	}
	I = 1
	if l1 == d {
		k = I
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= J {
		goto y
	}
	O = 0
z:
	q = O
h:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aR = Fn9120(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= aR {
		goto g
	}
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bi = Fn9108(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bi {
	case 0:
		goto B
	case 1:
		o = j
		goto e
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
g:
	Fn9122(m, l1, l2, l3)
	a = m.M
	goto A
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aQ
	goto h
n:
	if H&67108864 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto C
	}
	E = 0
r:
	q = E
	goto h
b:
	O = k
	goto z
x:
	x = l1
D:
	if x == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if N != d {
		x = N
		goto D
	}
	k = I
	goto b
y:
	v = u + 16
	w = J + -1
F:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = base.B2i32(K == d)
	if K == d {
		k = L
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	k = L
	goto b
E:
	aJ = m.G18
	k = base.B2i32(d == aJ)
	goto b
C:
	z = d + 16
	P = y
G:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aK {
		goto H
	}
	Q = P + -1
	if Q != 0 {
		z = z + 4
		P = Q
		goto G
	}
	A = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aN&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R < 1 {
		goto c
	}
	C = B + 16
	S = R
K:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if aO == g {
		l = p
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	C = C + 4
	S = T
	goto K
H:
	E = 1
	goto r
d:
	E = l
	goto r
L:
	l = 0
	goto d
c:
	V = A + 1
	if V != y {
		A = V
		goto I
	}
	goto L
J:
	D = l1
M:
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if U != g {
		D = U
		goto M
	}
	l = p
	goto d
N:
	aP = m.G18
	if g == aP {
		l = p
		goto d
	}
	goto c
o:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[296])))
	if ab != aT {
		goto O
	}
	ac = Fn9114(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	h = ac
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ba)
	o = h
	goto e
Q:
	Fn9109(m, l0)
	a = m.M
	goto g
O:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[297])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn9114(m, aW, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[298])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto Q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	o = ag
	goto e
R:
	if l4 == 0 {
		goto S
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	if ah != 0 {
		goto T
	}
	a2 = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = a2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = f
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		h = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	aj = 1
V:
	a9 = Fn9089(m, e, b|4, aj+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = a9
	goto k
T:
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+11065)
	a = m.M
	if a4 != 0 {
		goto u
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		f = ai
		goto k
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto u
	}
	a6 = m.G1
	a7 = m.G19
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+43629)
	a = m.M
u:
	f = 0
	goto k
U:
	aj = 2
	goto V
P:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = Fn9121(m, bb, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	bd = Fn9108(m, l0, n, b+28, aq)
	a = m.M
	if n == aq {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(be)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bd {
	case 0:
	case 1:
		o = i
		goto e
	default:
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[295])))
	at = 0
	Fn9112(m, i, base.B2i32(bg == bh), at)
	a = m.M
	if i == at {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av == 0 {
		az = i
		goto q
	}
	goto a
B:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[295])))
	aw = 0
	Fn9112(m, j, base.B2i32(bk == bl), aw)
	a = m.M
	if j == aw {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	az = j
	goto q
}
func Fn9120(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, h, A, B, C, D, E, e, F, i, j, o, p, G int32
	var H, I, J, K, L, N, O, P, f, k, Q, q, l, r, s, c int32
	var d, t, u, n, v, g, w, x int32
	_ = P
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[296])))
	if h != A {
		goto e
	}
	B = Fn9103(m, l0, b+4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
	d = C
a:
	t = -1
	if c == t {
		goto f
	}
	u = 0
g:
	v = u
	g = d
h:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	g = n
	goto h
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[297])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn9103(m, F, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[299])))
	if h == H {
		I = Fn9124(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[300])))
	if h == K {
		L = Fn9125(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[301])))
	P = m.Env.PyObject_GetOptionalAttr(m, l0, O, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9089(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = 0
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	u = t
	goto g
}
func Fn9124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G24
	k = Fn9128(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+8370)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn9125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G24
	k = Fn9129(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G23
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G24
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+8370)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+13111)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn9130(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4784
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+47277, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+104489)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn9114(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn9129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+13111)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn9130(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 53414
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+47277, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+104442)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 3925
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G75
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G24
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G23
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+8332)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn9114(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[302])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G18
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G18
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G18
	c = base.B2i32(d == aI)
	goto a
}
func Fn10579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cA, c, cB, ad, ae, aw, cC, cD, x, Y, cE, cF, cG, Z, ax int32
	var b, ay, cH, af, cI, P, az, aa, cJ, cK, cL, aA, aB, aC, cM, cN int32
	var cO, aD, aE, i, cP, aF, cQ, aG, cR, cS, G, aH, aI, aJ, aK, aL int32
	var aM, ab, cT, cU, cV, aN, cW, ag, cX, Q, aO, aP, cY, cZ, c0, aQ int32
	var j, c1, aR, c2, aS, c3, c4, H, aT, aU, aV, aW, aX, I, aY, c5 int32
	var c6, c7, aZ, c8, ah, c9, R, a0, a1, da, db, dc, a2, ai, dd, de int32
	var df, k, dg, a3, dh, a4, di, dj, J, a5, a6, a7, a8, a9, ba, t int32
	var aj, dk, dl, dm, bb, dn, do, dp, bc, dq, dr, ds, bd, dt, ak, du int32
	var S, be, bf, dv, dw, dx, bg, l, dy, bh, dz, bi, dA, dB, K, bj int32
	var bk, bl, bm, bn, u, al, dC, dD, dE, bo, dF, dG, dH, am, dI, dJ int32
	var dK, bp, bq, dL, an, dM, T, br, bs, dN, dO, dP, bt, n, dQ, bu int32
	var dR, bv, dS, dT, y, z, bw, bx, ao, by, bz, bA, bB, dU, ap, dV int32
	var U, bC, bD, dW, dX, dY, bE, o, dZ, bF, d0, bG, d1, d2, A, bH int32
	var bI, aq, bJ, bK, bL, bM, d3, ar, d4, V, bN, bO, d5, d6, d7, bP int32
	var p, d8, bQ, d9, bR, ea, eb, B, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var ec, ed, v, b0, b1, b2, ee, b3, ef, b4, eg, eh, L, b5, b6, b7 int32
	var b8, b9, ei, ej, ca, cb, ek, el, w, em, en, as, at, cc, cd, ce int32
	var cf, cg, W, au, ch, ac, ci, cj, ck, cl, cm, cn, co, cp, cq, f int32
	var e, g, h, cr, cs, q, r, s, ct, cu, C, D, cv, cw, d, cx int32
	var eo, N, O, E, F, cy, cz, X int32
	var ep int64
	_, _ = cG, cL
	av = 0
	cA = m.G0
	c = cA - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	cB = m.G1
	ep = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ep
	if l3 == av {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 14974
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 104833
	cJ = m.G12
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, aa+104287, c)
	a = m.M
c:
	aE = m.G1
	Fn10448(m, aE+14925, 333, aE+1987)
	a = m.M
	X = 0
g:
	m.G0 = c + 64
	return X
e:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		X = F
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		X = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	X = F
	goto g
f:
	if N == 0 {
		X = O
		goto g
	}
	E = N
	F = O
	goto e
a:
	cx = m.G1
	Fn10448(m, cx+14925, d, cx+1987)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = eo
	O = 0
	goto f
j:
	cP = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[306])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aG == 0 {
		goto Y
	}
	cR = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, i, aF)
	a = m.M
	G = cR
Z:
	if G != 0 {
		goto aa
	}
	aH = 0
	f = aH
	e = i
	g = aH
	h = 337
b:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		C = g
		D = h
		goto k
	}
	q = f
	r = g
	s = h
d:
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		C = r
		D = s
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	if cu != 0 {
		C = r
		D = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	C = r
	D = s
k:
	if C == 0 {
		d = D
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		d = D
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		d = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = D
	goto a
ab:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto q
	}
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aC, cN)
	a = m.M
	if cO != 0 {
		goto ac
	}
	d = 337
	goto a
ad:
	if x == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
l:
	ay = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[304])))
	af = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[305])))
	cI = *(*int32)(unsafe.Add(a, uint32(af)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cH, af, cI)
	a = m.M
	if P == 0 {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < az {
		i = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
	i = P
	goto j
n:
	if l2 != 1 {
		goto X
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	b = Z
	goto l
o:
	cC = m.G1
	cD = Fn10551(m, l3, l1+l2<<2, c+56, c+52, l2, ad, cC+14974)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cD < 0 {
		goto ad
	}
	if l2 != 0 {
		b = x
		goto l
	}
	if x != 0 {
		b = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y + 14974
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y + 104833
	cE = m.G12
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Y+104287, c+32)
	a = m.M
	goto c
W:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	goto o
q:
	aD = Fn10451(m, af)
	a = m.M
	if aD != 0 {
		i = aD
		goto j
	}
	d = 337
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
Y:
	cS = m.Env.PyObject_GetAttr(m, i, aF)
	a = m.M
	G = cS
	goto Z
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if b != G {
		goto ag
	}
	aM = 0
	ab = m.Env.PySet_New(m, aM)
	a = m.M
	if ab != 0 {
		goto ah
	}
	d = 338
	goto a
ag:
	aN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[304])))
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[305])))
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ag, cX)
	a = m.M
	if Q == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		j = Q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
	j = Q
t:
	c1 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[307])))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aS == 0 {
		goto aj
	}
	c3 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, j, aR)
	a = m.M
	H = c3
ak:
	if H != 0 {
		goto al
	}
	q = j
	r = 0
	s = 339
	goto d
ah:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[311])))
	cV = m.Env.PySet_Add(m, ab, cU)
	a = m.M
	if !(cV < 0) {
		N = b
		O = ab
		goto f
	}
	q = ab
	r = aM
	s = 338
	goto d
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto u
	}
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, aP, cZ)
	a = m.M
	if c0 != 0 {
		goto am
	}
	d = 339
	goto a
u:
	aQ = Fn10451(m, ag)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto t
	}
	d = 339
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aj:
	c4 = m.Env.PyObject_GetAttr(m, j, aR)
	a = m.M
	H = c4
	goto ak
al:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if b != H {
		goto an
	}
	aX = 0
	I = m.Env.PySet_New(m, aX)
	a = m.M
	if I != 0 {
		goto ao
	}
	d = 340
	goto a
m:
	dg = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[308])))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a4 == 0 {
		goto ap
	}
	di = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	J = di
aq:
	if J != 0 {
		goto ar
	}
	a5 = 0
	f = a5
	e = k
	g = a5
	h = 341
	goto b
as:
	ai = 0
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[312])))
	df = m.Env.PySet_Add(m, I, de)
	a = m.M
	if ai <= df {
		N = b
		O = I
		goto f
	}
	f = ai
	e = I
	g = ai
	h = aY
	goto b
an:
	aZ = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[304])))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[305])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ah, c9)
	a = m.M
	if R == 0 {
		goto at
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		k = R
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
	k = R
	goto m
ao:
	aY = 340
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[311])))
	c7 = m.Env.PySet_Add(m, I, c6)
	a = m.M
	if 0 <= c7 {
		goto as
	}
	f = 0
	e = I
	g = aX
	h = aY
	goto b
at:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto x
	}
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a1, db)
	a = m.M
	if dc != 0 {
		goto au
	}
	d = 341
	goto a
x:
	a2 = Fn10451(m, ah)
	a = m.M
	if a2 != 0 {
		k = a2
		goto m
	}
	d = 341
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ap:
	dj = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	J = dj
	goto aq
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if b != J {
		goto av
	}
	ba = 0
	t = m.Env.PySet_New(m, ba)
	a = m.M
	if t != 0 {
		goto aw
	}
	d = 342
	goto a
av:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[304])))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[305])))
	du = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ak, du)
	a = m.M
	if S == 0 {
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < be {
		l = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = be + 1
	l = S
A:
	dy = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[309])))
	dz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bi == 0 {
		goto ay
	}
	dA = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, l, bh)
	a = m.M
	K = dA
az:
	if K != 0 {
		goto aA
	}
	q = l
	r = 0
	s = 343
	goto d
aw:
	aj = 342
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[311])))
	dm = m.Env.PySet_Add(m, t, dl)
	a = m.M
	if dm < 0 {
		q = t
		r = ba
		s = aj
		goto d
	}
	bb = 0
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[312])))
	dp = m.Env.PySet_Add(m, t, do)
	a = m.M
	if dp < bb {
		q = t
		r = bb
		s = aj
		goto d
	}
	bc = 0
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[313])))
	ds = m.Env.PySet_Add(m, t, dr)
	a = m.M
	if ds < bc {
		q = t
		r = bc
		s = aj
		goto d
	}
	N = b
	O = t
	goto f
ax:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto B
	}
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx != 0 {
		goto aB
	}
	d = 343
	goto a
B:
	bg = Fn10451(m, ak)
	a = m.M
	if bg != 0 {
		l = bg
		goto A
	}
	d = 343
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ay:
	dB = m.Env.PyObject_GetAttr(m, l, bh)
	a = m.M
	K = dB
	goto az
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto C
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if b != K {
		goto aC
	}
	bn = 0
	u = m.Env.PySet_New(m, bn)
	a = m.M
	if u != 0 {
		goto aD
	}
	d = 344
	goto a
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bp + 1
aE:
	bq = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[304])))
	an = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[305])))
	dM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dL, an, dM)
	a = m.M
	if T == 0 {
		goto aF
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		n = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = br + 1
	n = T
E:
	dQ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[310])))
	dR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bv == 0 {
		goto aG
	}
	dS = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, n, bu)
	a = m.M
	y = dS
aH:
	z = 345
	if y != 0 {
		goto aI
	}
	f = n
	e = b
	g = 0
	h = z
	goto b
aD:
	al = 344
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[314])))
	dE = m.Env.PySet_Add(m, u, dD)
	a = m.M
	if !(0 <= dE) {
		f = 0
		e = u
		g = bn
		h = al
		goto b
	}
	bo = 0
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[315])))
	dH = m.Env.PySet_Add(m, u, dG)
	a = m.M
	if !(bo <= dH) {
		f = 0
		e = u
		g = bo
		h = al
		goto b
	}
	am = 0
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[316])))
	dK = m.Env.PySet_Add(m, u, dJ)
	a = m.M
	if dK < am {
		f = am
		e = u
		g = am
		h = al
		goto b
	}
	N = b
	O = u
	goto f
F:
	f = 0
	e = b
	g = cp
	h = cq
	goto b
G:
	cp = 0
	cq = 345
	goto F
aF:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aJ
	}
	dN = m.G16
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bs, dO)
	a = m.M
	if dP == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bt = Fn10451(m, an)
	a = m.M
	if bt == 0 {
		goto G
	}
	n = bt
	goto E
aG:
	dT = m.Env.PyObject_GetAttr(m, n, bu)
	a = m.M
	y = dT
	goto aH
aI:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	ao = 0
	by = Fn10580(m, b, y)
	a = m.M
	if !(ao <= by) {
		f = ao
		e = b
		g = y
		h = z
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if by != 0 {
		goto J
	}
	bB = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[304])))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[305])))
	dV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dU, ap, dV)
	a = m.M
	if U == 0 {
		goto aK
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		o = U
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bC + 1
	o = U
K:
	dZ = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[317])))
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bG == 0 {
		goto aL
	}
	d1 = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, o, bF)
	a = m.M
	A = d1
aM:
	if A != 0 {
		goto aN
	}
	f = ao
	e = b
	g = o
	h = z
	goto b
h:
	cp = 0
	cq = z
	goto F
aO:
	ee = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[318])))
	ef = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if b4 == 0 {
		goto aP
	}
	eg = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, v, b3)
	a = m.M
	L = eg
aQ:
	if L != 0 {
		goto aR
	}
	b5 = 0
	f = b5
	e = v
	g = b5
	h = 347
	goto b
i:
	b2 = m.Env.PySet_New(m, int32(0))
	a = m.M
	if b2 != 0 {
		E = b
		F = b2
		goto e
	}
	d = 346
	goto a
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto i
aK:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aS
	}
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bD, dX)
	a = m.M
	if dY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bE = Fn10451(m, ap)
	a = m.M
	if bE == 0 {
		goto h
	}
	o = bE
	goto K
aL:
	d2 = m.Env.PyObject_GetAttr(m, o, bF)
	a = m.M
	A = d2
	goto aM
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	aq = 0
	bJ = Fn10580(m, b, A)
	a = m.M
	if !(aq <= bJ) {
		f = A
		e = b
		g = aq
		h = z
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	if bJ != 0 {
		goto J
	}
	bM = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[304])))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[305])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d3, ar, d4)
	a = m.M
	if V == 0 {
		goto aT
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		p = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bN + 1
	p = V
N:
	d8 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[319])))
	d9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bR == 0 {
		goto aU
	}
	ea = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, p, bQ)
	a = m.M
	B = ea
aV:
	if B != 0 {
		goto aW
	}
	f = p
	e = b
	g = aq
	h = z
	goto b
aT:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aX
	}
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bO, d6)
	a = m.M
	if d7 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bP = Fn10451(m, ar)
	a = m.M
	if bP == 0 {
		goto h
	}
	p = bP
	goto N
aU:
	eb = m.Env.PyObject_GetAttr(m, p, bQ)
	a = m.M
	B = eb
	goto aV
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bU = 0
	bV = Fn10580(m, b, B)
	a = m.M
	if !(bU <= bV) {
		f = bU
		e = b
		g = B
		h = z
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Q:
	if bV != 0 {
		goto i
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[305])))
	v = Fn10438(m, ed)
	a = m.M
	if v != 0 {
		goto aO
	}
	d = 347
	goto a
aP:
	eh = m.Env.PyObject_GetAttr(m, v, b3)
	a = m.M
	L = eh
	goto aQ
aR:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	if b != L {
		goto aY
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[320])))
	ca = Fn10438(m, ej)
	a = m.M
	if ca != 0 {
		E = b
		F = ca
		goto e
	}
	d = 348
	goto a
aY:
	cb = 350
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[321])))
	w = Fn10438(m, el)
	a = m.M
	if w == 0 {
		d = cb
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(w)+4))
	en = m.G21
	if em == en {
		goto aZ
	}
	cg = c + 60
	W = w
	au = 0
	ch = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = au
	ac = Fn10443(m, W, cg, ch)
	a = m.M
	Fn10425(m, au)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if ac == 0 {
		d = cb
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		E = b
		F = cm
		goto e
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	E = b
	F = co
	goto e
aZ:
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cc + 1
a1:
	cd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cd {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cd + 1
a2:
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	cg = c + 56
	W = as
	au = at
	ch = 2
	goto a0
}
func Fn11962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bk, dS, aU, aV, bl, aW, bm, dT, dU, bn, dV, bo, dW, bp int32
	var aX, dX, at, dY, dZ, d0, au, bq, br, av, bs, aY, aZ, bt, d1, bu int32
	var d2, bv, ad, bw, a0, k, d3, d4, l, bx, Q, d5, by, bz, bA, d6 int32
	var d7, d8, aw, bB, bC, bD, bE, bF, bG, d9, ea, n, bH, eb, ec, p int32
	var bI, bJ, ed, bK, bL, bM, ee, ef, eg, ax, a1, a2, a3, bN, R, bO int32
	var bP, bQ, bR, bS, bT, a4, eh, v, bU, ei, ej, ay, bV, bW, bX, bY int32
	var bZ, b0, b1, ek, b2, el, b3, em, en, g, b4, b5, eo, ep, b6, b7 int32
	var b8, b9, ca, az, cb, eq, cc, er, a5, aA, aB, aC, cd, aD, d, ae int32
	var ce, j, h, o, es, et, cf, eu, a6, cg, a7, ch, a8, ci, a9, cj int32
	var ck, ev, ew, ex, cl, cm, cn, co, cp, c, aE, cq, cr, ey, cs, ez int32
	var ct, eA, eB, q, cu, cv, cw, cx, eC, eD, eE, eF, eG, eH, eI, r int32
	var cy, cz, eJ, ba, eK, cA, eL, eM, eN, eO, f, cB, cC, cD, cE, eP int32
	var cF, eQ, cG, eR, eS, s, af, eT, eU, i, cH, cI, cJ, cK, eV, cL int32
	var eW, cM, eX, eY, e, cN, eZ, cO, cP, cQ, aF, e0, e1, cR, e2, e3 int32
	var e4, e5, w, e6, e7, t, cS, cT, cU, cV, e8, cW, cX, cY, e9, fa int32
	var fb, aG, bb, bc, bd, cZ, S, c0, c1, c2, c3, c4, fc, x, c5, fd int32
	var fe, aH, c6, c7, c8, c9, da, db, be, y, z, dc, dd, de, ag, ah int32
	var ai, aj, ak, al, df, dg, dh, di, dj, dk, dl, dm, bf, bg, bh, bi int32
	var bj, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, dn, do, dp, am, an int32
	var ao, ap, aq, dq, dr, ds, dt, du, dv, dw, A, B, C, D, dx, dy int32
	var dz, dA, dB, dC, dD, T, U, V, W, X, Y, Z, dE, dF, E, F int32
	var G, H, I, J, dG, dH, K, L, N, O, P, dI, aa, u, ab, ac int32
	var dJ, dK, dL, dM, aS, dN, dO, aT, dP, dQ, ar, as int32
	var ff int64
	_, _, _, _ = d0, d5, d8, eG
	dR = m.G0
	b = dR - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bk = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	ff = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	if l3 == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto j
	}
	if aU == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 30772
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	by = Q + 5130
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 1 {
		goto ag
	}
	bz = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	if l2 < 1 {
		goto ai
	}
	bA = Q + 21920
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	d6 = m.G12
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, Q+104287, b)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	bD = m.G1
	Fn11626(m, bD+30756, 1651, bD+2932)
	a = m.M
	ar = b
	as = 0
e:
	m.G0 = ar + 128
	return as
l:
	if aa == 0 {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dJ {
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dK
	if dK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	if ab == 0 {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dL {
		goto n
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dM
	if dM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+72))
	if aS == 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dN {
		goto o
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dO
	if dO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
o:
	aT = *(*int32)(unsafe.Add(a, uint32(u)+76))
	if aT == 0 {
		ar = u
		as = ac
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dP {
		ar = u
		as = ac
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dQ
	if dQ != 0 {
		ar = u
		as = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ar = u
	as = ac
	goto e
a:
	dI = m.G1
	Fn11626(m, dI+30756, P, dI+2932)
	a = m.M
	aa = K
	u = L
	ab = N
	ac = O
	goto l
ak:
	bE = 1653
	bF = 0
	bG = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[324])))
	ea = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[325])))
	n = m.Env.PyObject_Format(m, d9, ea)
	a = m.M
	if n != 0 {
		goto al
	}
	bI = 0
am:
	bJ = 0
	ag = bJ
	ah = l
	ai = bI
	aj = bF
	ak = bE
	al = bJ
A:
	df = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < df {
		bf = ag
		bg = ai
		bh = aj
		bi = ak
		bj = al
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg
	if dg != 0 {
		aI = ag
		aJ = ai
		aK = aj
		aL = ak
		aM = al
		goto C
	}
	dh = ag
	di = ah
	dj = ai
	dk = aj
	dl = ak
	dm = al
an:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	bf = dh
	bg = dj
	bh = dk
	bi = dl
	bj = dm
B:
	aI = bf
	aJ = bg
	aK = bh
	aL = bi
	aM = bj
C:
	if aJ == 0 {
		A = aI
		B = aK
		C = aL
		D = aM
		goto b
	}
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dn {
		A = aN
		B = aP
		C = aQ
		D = aR
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = do
	if do != 0 {
		A = aN
		B = aP
		C = aQ
		D = aR
		goto b
	}
	ds = aN
	dt = aO
	du = aP
	dv = aQ
	dw = aR
ap:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	A = ds
	B = du
	C = dv
	D = dw
b:
	if D != 0 {
		goto aq
	}
	K = A
	L = b
	N = B
	O = k
	P = C
	goto a
f:
	bw = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[326])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[327])))
	l = m.Env.PyObject_Format(m, d3, d4)
	a = m.M
	if l != 0 {
		goto ak
	}
	bx = 0
	K = bx
	L = b
	N = bx
	O = k
	P = 1653
	goto a
x:
	switch l2 + -1 {
	case 0:
		aY = 0
		goto D
	case 1:
		goto ar
	default:
		goto ad
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto d
y:
	dT = m.G1
	dU = Fn11780(m, l3, l1+l2<<2, b+96, b+72, l2, aU, dT+30772)
	a = m.M
	if dU < 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn != 0 {
		aX = bn
		goto as
	}
	dV = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bo {
		goto at
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bo + 1
at:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	aX = bp
as:
	if l2 != 0 {
		ad = aX
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX != 0 {
		ad = aX
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 30772
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 104833
	dY = m.G12
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, at+104287, b+48)
	a = m.M
	goto j
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bm + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	goto y
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	goto z
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bt {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bt + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	if aY != 0 {
		ad = aY
		goto f
	}
	d1 = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bu {
		goto ax
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bu + 1
ax:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bv
	ad = bv
	goto f
ar:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aY = av
	goto D
ae:
	by = Q + 5883
	goto af
ag:
	bz = 1
	goto ah
ai:
	bA = Q + 104833
	goto aj
g:
	if J == 0 {
		K = E
		L = F
		N = G
		O = H
		P = I
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dG {
		K = E
		L = F
		N = G
		O = H
		P = I
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dH
	if dH != 0 {
		K = E
		L = F
		N = G
		O = H
		P = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = E
	L = F
	N = G
	O = H
	P = I
	goto a
h:
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		E = T
		F = U
		G = V
		H = W
		I = X
		J = Z
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		E = T
		F = U
		G = V
		H = W
		I = X
		J = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	E = T
	F = U
	G = V
	H = W
	I = X
	J = Z
	goto g
E:
	T = dx
	U = dy
	V = dz
	W = dA
	X = dB
	Y = dC
	Z = dD
	goto h
p:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		A = am
		B = ao
		C = ap
		D = aq
		goto b
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		A = am
		B = ao
		C = ap
		D = aq
		goto b
	}
	ds = am
	dt = an
	du = ao
	dv = ap
	dw = aq
	goto ap
F:
	am = c
	an = q
	ao = h
	ap = 1656
	aq = d
	goto p
G:
	T = c
	U = b
	V = f
	W = k
	X = 1657
	Y = d
	Z = dp
	goto h
az:
	ed = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	bM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	ee = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = 2
	a1 = 25
	a2 = 31
	a3 = 7
	bN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	R = Fn11863(m, b+96, 5, ee+ef+eg+ax, bM<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bM)>>(uint(ax)%32))&a3|(bL<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bL)>>(uint(ax)%32))&a3)|(bN<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bN)>>(uint(ax)%32))&a3))
	a = m.M
	if R != 0 {
		goto aA
	}
	ag = 0
	ah = l
	ai = n
	aj = bF
	ak = bE
	al = p
	goto A
al:
	bH = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[329])))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[330])))
	p = m.Env.PyObject_Format(m, eb, ec)
	a = m.M
	if p != 0 {
		goto az
	}
	bI = n
	goto am
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto H
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	eh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[331])))
	if v == a4 {
		bZ = R
		goto aB
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bU + 1
aC:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[332])))
	ay = m.Env.PyObject_Vectorcall(m, ej, b+88, int32(-2147483647), v)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto L
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if ay != 0 {
		goto aD
	}
	bZ = 0
aB:
	E = a4
	F = b
	G = 0
	H = k
	I = 1653
	J = bZ
	goto g
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	ek = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[333])))
	el = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if b3 == 0 {
		goto aE
	}
	em = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, a0, b2)
	a = m.M
	g = em
aF:
	if g != 0 {
		goto aG
	}
	b4 = 0
	K = b4
	L = b
	N = b4
	O = k
	P = 1655
	goto a
aE:
	en = m.Env.PyObject_GetAttr(m, a0, b2)
	a = m.M
	g = en
	goto aF
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G32
	if b5 == eo {
		goto aH
	}
	ep = m.G31
	if b5 != ep {
		goto aI
	}
aH:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b6 <= 1073741823 {
		goto aJ
	}
	aD = 0
	d = g
	ae = 0
q:
	ce = 0
	j = ce
	h = ce
	o = aD
r:
	if ae != 0 {
		goto aK
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = m.G32
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if es != et {
		goto aL
	}
	if cf <= o {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(eu+o<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cg < 1073741824 {
		a8 = a6
		ci = cg
		goto N
	}
	a9 = a6
O:
	c = a9
	aE = o + 1
aM:
	if j == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	ey = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[334])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if ct == 0 {
		goto aN
	}
	eA = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	q = eA
aO:
	cu = 0
	if q != 0 {
		goto aP
	}
	dx = c
	dy = b
	dz = h
	dA = k
	dB = 1656
	dC = d
	dD = cu
	goto E
P:
	if 1073741823 < a5 {
		aD = aA
		d = aB
		ae = aC
		goto q
	}
	cd = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		aD = aA
		d = aB
		ae = aC
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = aA
	d = aB
	ae = aC
	goto q
aI:
	b9 = 1655
	ca = 0
	az = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if az != 0 {
		goto aQ
	}
	cb = 0
	am = cb
	an = g
	ao = ca
	ap = b9
	aq = cb
	goto p
aJ:
	b7 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	b8 = 0
	a5 = b7
	aA = b8
	aB = g
	aC = b8
	goto P
aQ:
	eq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eq)+112))
	if cc == 0 {
		am = 0
		an = g
		ao = ca
		ap = b9
		aq = az
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = er
	aA = -1
	aB = az
	aC = cc
	goto P
c:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		bf = c
		bg = z
		bh = f
		bi = 1657
		bj = d
		goto B
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	de = 1657
	if dd != 0 {
		aI = c
		aJ = z
		aK = f
		aL = de
		aM = d
		goto C
	}
	dh = c
	di = y
	dj = z
	dk = f
	dl = de
	dm = d
	goto an
aR:
	y = be
	z = 0
	goto c
i:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto Q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		aa = j
		u = b
		ab = h
		ac = cn
		goto l
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	aa = j
	u = b
	ab = h
	ac = cp
	goto l
aK:
	cj = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cj != 0 {
		c = cj
		aE = o
		goto aM
	}
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto i
	}
	ev = m.G23
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = Fn11666(m, ck, ew)
	a = m.M
	if ex != 0 {
		goto aS
	}
	T = j
	U = b
	V = h
	W = k
	X = 1655
	Y = d
	Z = 0
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ci + 1
	a9 = a8
	goto O
aL:
	if cf <= o {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+16+o<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		a9 = a7
		goto O
	}
	a8 = a7
	ci = ch
	goto N
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aN:
	eB = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	q = eB
	goto aO
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	if cw == 0 {
		goto aT
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cx != 0 {
		goto aU
	}
aT:
	eC = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eC
	eD = m.G1
	eE = m.G12
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+61493, b+32)
	a = m.M
	goto F
aU:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[335])))
	r = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, q, eI)
	a = m.M
	if r == 0 {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	eJ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[336])))
	eK = m.G5
	if ba == eK {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cA)+84))
	eM = m.G27
	if cA == eM {
		goto S
	}
	if eL&268435456 == 0 {
		goto S
	}
aV:
	eN = m.Env.PyNumber_Remainder(m, ba, r)
	a = m.M
	f = eN
aW:
	if f != 0 {
		goto aX
	}
	T = c
	U = b
	V = h
	W = k
	X = 1656
	Y = d
	Z = r
	goto h
S:
	eO = m.Env.PyUnicode_Format(m, ba, r)
	a = m.M
	f = eO
	goto aW
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if h == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	eP = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[337])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cG == 0 {
		goto aY
	}
	eR = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	s = eR
aZ:
	if s == 0 {
		dp = cu
		goto G
	}
	af = m.Env.PyObject_Str(m, s)
	a = m.M
	if af == 0 {
		be = s
		goto u
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[327])))
	i = m.Env.PyObject_Format(m, af, eU)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	if i == 0 {
		be = s
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	eV = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[338])))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cM == 0 {
		goto a0
	}
	eX = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	e = eX
a1:
	if e != 0 {
		goto a2
	}
	aN = c
	aO = i
	aP = f
	aQ = 1657
	aR = d
	goto ao
aY:
	eS = m.Env.PyObject_GetAttr(m, c, cF)
	a = m.M
	s = eS
	goto aZ
u:
	goto aR
a0:
	eY = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	e = eY
	goto a1
a2:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+87)))
	if eZ&1 == 0 {
		goto a3
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		w = e
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cO + 1
	w = e
v:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[339])))
	t = m.Env.PyObject_Format(m, w, e7)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto W
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	if t == 0 {
		y = e
		z = i
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	e8 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	cX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	cY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aG = 2
	bb = 25
	bc = 31
	bd = 7
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	S = Fn11863(m, b+96, 5, e9+fa+fb+aG, cY<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cY)>>(uint(aG)%32))&bd|(cX<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cX)>>(uint(aG)%32))&bd)|(cZ<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cZ)>>(uint(aG)%32))&bd))
	a = m.M
	if S != 0 {
		goto a4
	}
	ag = c
	ah = t
	ai = i
	aj = f
	ak = 1657
	al = d
	goto A
a3:
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	if cP == 0 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	if cQ == 0 {
		goto w
	}
	aF = m.T0[cQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aF == 0 {
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e1 = m.G28
	if e0 == e1 {
		w = aF
		goto v
	}
	cR = Fn11880(m, aF)
	a = m.M
	if cR != 0 {
		w = cR
		goto v
	}
	y = e
	z = i
	goto c
w:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		y = e
		z = i
		goto c
	}
	e3 = m.G1
	e4 = m.G12
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+67229)
	a = m.M
	y = e
	z = i
	goto c
a4:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c4
	fc = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[331])))
	if x == c4 {
		be = S
		goto u
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c5 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c5 + 1
a5:
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[332])))
	aH = m.Env.PyObject_Vectorcall(m, fe, b+88, int32(-2147483647), x)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto aa
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c7
	if c7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if aH == 0 {
		dp = 0
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < da {
		j = c
		h = f
		o = aE
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = db
	if db != 0 {
		j = c
		h = f
		o = aE
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	j = c
	h = f
	o = aE
	goto r
aq:
	dx = A
	dy = b
	dz = B
	dA = k
	dB = C
	dC = D
	dD = 0
	goto E
}
