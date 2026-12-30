//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p71"
	"unsafe"
)

func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 62800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 18628
	cK = m.G13
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, I+88888, b)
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
	Fn363(m, cE+62737, 158, cE+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 62800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 18628
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, R+88888, b+32)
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
	Fn363(m, cl+62737, ci, cl+1587)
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
	cO = Fn574(m, l3, ay, b+80, b+64, l2, H, cN+62800)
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
	cJ = Fn574(m, l3, ay, b+80, b+64, l2, H, cI+62800)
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
	Fn363(m, ch+62737, c, ch+1587)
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
	dX = m.G28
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
	cc = Fn352(m, C, b9, ca, cb)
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
	Fn363(m, b4+62737, 159, b4+1587)
	a = m.M
	k = 0
	goto g
Y:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aq
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aQ, c1)
	a = m.M
	if c2 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aR = Fn366(m, ai)
	a = m.M
	if aR == 0 {
		goto q
	}
	e = aR
	goto w
aa:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = m.G28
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
	d = Fn352(m, w, a1, a2, a3)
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
	f = Fn350(m, do)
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
	du = m.G28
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
	y = Fn352(m, x, bq, br, 0)
	a = m.M
	Fn315(m, an)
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
	Fn404(m, y, bu, bu)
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
	j = Fn350(m, dI)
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
	dO = m.G28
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
	A = Fn352(m, z, bP, bQ, 0)
	a = m.M
	Fn315(m, aq)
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
	Fn404(m, A, bU, bU)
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
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b0, dU)
	a = m.M
	if dV != 0 {
		goto aT
	}
	c = 166
	goto a
R:
	b1 = Fn366(m, ar)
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
func Fn753(m *base.Module) int32 {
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
	W = Fn770(m, b+156, b+160, aT, aU, aV, c)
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
	X = Fn770(m, b+152, b+160, aZ, a0, a1, c)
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
	Y = Fn770(m, b+148, b+160, a6, a7, a8, c)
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
	Z = Fn770(m, b+144, b+160, bd, be, bf, c)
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
	aa = Fn770(m, b+140, b+160, bk, bl, bm, c)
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
	ab = Fn770(m, b+136, b+160, br, bs, bt, c)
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
	ac = Fn770(m, b+132, b+160, by, bz, bA, c)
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
	ad = Fn770(m, b+128, b+160, bD, bE, bF, c)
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
	ae = Fn770(m, b+124, b+160, bI, bJ, bK, c)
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
	af = Fn770(m, b+120, b+160, bO, bP, bQ, c)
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
	ag = Fn770(m, b+116, b+160, bT, bU, bV, c)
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
	ah = Fn770(m, b+112, b+160, bY, bZ, b0, c)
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
	ai = Fn770(m, b+108, b+160, b3, b4, b5, c)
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
	ak = Fn770(m, b+104, b+160, cb, cc, cd, c)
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
	al = Fn770(m, b+100, b+160, cg, ch, ci, c)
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
	am = Fn770(m, b+96, b+160, cl, cm, cn, c)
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
	an = Fn770(m, b+92, b+160, cq, cr, cs, c)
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
	ao = Fn770(m, b+88, b+160, cw, cx, cy, c)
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
	ap = Fn770(m, b+84, b+160, cB, cC, cD, c)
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
	aq = Fn770(m, b+80, b+160, cG, cH, cI, c)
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
	ar = Fn770(m, b+76, b+160, cQ, cR, cS, c)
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
	as = Fn770(m, b+72, b+160, cW, cX, cY, c)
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
	at = Fn770(m, b+68, b+160, c1, c2, c3, c)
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
	au = Fn770(m, b+64, b+160, c6, c7, c8, c)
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
	aw = Fn770(m, b+60, b+160, dc, dd, de, c)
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
	ax = Fn770(m, b+56, b+160, di, dj, dk, c)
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
	ay = Fn770(m, b+52, b+160, do, dp, dq, c)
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
	az = Fn770(m, b+48, b+160, dt, du, dv, c)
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
	aA = Fn770(m, b+44, b+160, dy, dz, dA, c)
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
	aB = Fn770(m, b+40, b+160, dD, dE, dF, c)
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
	aC = Fn770(m, b+36, b+160, dI, dJ, dK, c)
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
	aD = Fn770(m, b+32, b+160, dN, dO, dP, c)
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
	aE = Fn770(m, b+28, b+160, dS, dT, dU, c)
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
	aF = Fn770(m, b+24, b+160, dX, dY, dZ, c)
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
	aG = Fn770(m, b+20, b+160, d2, d3, d4, c)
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
	aH = Fn770(m, b+16, b+160, eb, ec, ed, c)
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
	aI = Fn770(m, b+12, b+160, ep, eq, er, c)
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
	aJ = Fn770(m, b+8, b+160, ev, ew, ex, c)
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
	aK = Fn770(m, b+4, b+160, eD, eE, eF, c)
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
func Fn1419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 23882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 18628
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, Z+88888, b)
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
	Fn1227(m, cR+23859, 307, cR+1069)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 23882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 18628
	d7 = m.G13
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ao+88888, b+32)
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
	bJ = dz + 1069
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
	Fn1227(m, d6+23859, T, U)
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
	cZ = Fn1354(m, l3, a0, b+64, b+88, l2, Y, cY+23882)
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
	cU = Fn1354(m, l3, a0, b+64, b+88, l2, Y, cT+23882)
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
	R = dO + 1069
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
	dg = m.G38
	if br == 0 {
		ad = bq
		ae = df + 1069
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
	aH = db + 1069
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
	di = Fn1367(m, t, l)
	a = m.M
	aL = di
M:
	if aL == 0 {
		goto L
	}
C:
	aM = m.G1
	Fn1227(m, aM+23859, aG, aH)
	a = m.M
	Fn1364(m, aa, b+108, b+104, b+100)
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
	ae = dn + 1069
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
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, by, dv)
	a = m.M
	if dw != 0 {
		goto aQ
	}
	ad = 312
	ae = dt + 1069
	goto h
N:
	dx = m.G1
	bz = Fn1230(m, aN)
	a = m.M
	if bz != 0 {
		k = bz
		goto B
	}
	ad = 312
	ae = dx + 1069
	goto h
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
am:
	dA = m.G11
	if e == dA {
		goto O
	}
	dB = m.G12
	if e == dB {
		goto O
	}
	dC = m.G5
	if e != dC {
		goto aR
	}
O:
	dD = m.G11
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
	bJ = dJ + 1069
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
	bL = dE + 1069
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
	R = dT + 1069
	goto b
aX:
	dS = m.Env.PyObject_GetAttr(m, g, bQ)
	a = m.M
	c = dS
	goto aY
aZ:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = m.G20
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
	d0 = m.G28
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
	H = d2 + 1069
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
	R = dX + 1069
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
	Fn1264(m, L, aU, aU)
	a = m.M
	d3 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if ce <= 1073741823 {
		goto a9
	}
	aV = d3 + 1069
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
		aV = d4 + 1069
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d5 = m.G1
	aV = d5 + 1069
	goto U
}
func Fn1965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 32771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 18628
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+88888, b)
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
	Fn1783(m, c9+32745, 2549, c9+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 32771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 18628
	ea = m.G13
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ai+88888, b+32)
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
	Fn1783(m, cF+32745, h, cF+2303)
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
	d5 = m.G28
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
	dc = Fn1888(m, l3, l1+l2<<2, b+96, at, b+64, l2, aq, db+32771, at)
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
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bl, dC)
	a = m.M
	if dD != 0 {
		goto aJ
	}
	h = 2590
	goto a
Q:
	bm = Fn1799(m, ay)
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
	dJ = m.G28
	if dI == dJ {
		goto aK
	}
	i = 0
	bv = b + 96 | 4
	q = e
	bw = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dK = m.G44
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
	dW = m.G15
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bM, dX)
	a = m.M
	if dY != 0 {
		goto aR
	}
	h = 2596
	goto a
V:
	bN = Fn1799(m, aD)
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
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bR = Fn1799(m, aE)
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
	d8 = m.G28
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
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 32301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 18628
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+88888, b)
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
	Fn1783(m, c9+32275, 2852, c9+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 32301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 18628
	ea = m.G13
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ai+88888, b+32)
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
	Fn1783(m, cF+32275, h, cF+2303)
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
	d5 = m.G28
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
	dc = Fn1888(m, l3, l1+l2<<2, b+96, at, b+64, l2, aq, db+32301, at)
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
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bl, dC)
	a = m.M
	if dD != 0 {
		goto aJ
	}
	h = 2894
	goto a
Q:
	bm = Fn1799(m, ay)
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
	dJ = m.G28
	if dI == dJ {
		goto aK
	}
	i = 0
	bv = b + 96 | 4
	q = e
	bw = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dK = m.G44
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
	dW = m.G15
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bM, dX)
	a = m.M
	if dY != 0 {
		goto aR
	}
	h = 2900
	goto a
V:
	bN = Fn1799(m, aD)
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
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bR = Fn1799(m, aE)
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
	d8 = m.G28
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
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cg, b, ch, ai, aj, aM, ci, cj, v, Q, ck, cl, cm, R, aN int32
	var d, S, cn, co, aO, T, cp, cq, cr, aP, aQ, y, cs, ak, w, ct int32
	var aR, al, aS, am, aT, cu, z, i, j, aU, aV, cv, cw, f, aW, aX int32
	var cx, cy, aY, aZ, a0, an, U, ao, a1, x, ap, a2, a3, a4, a5, a6 int32
	var a7, a8, V, aq, cz, o, p, cA, a9, cB, cC, cD, cE, cF, ar, ba int32
	var as, bb, cG, bc, at, bd, cH, cI, au, cJ, av, cK, q, cL, r, cM int32
	var be, cN, cO, cP, cQ, cR, aw, bf, ax, bg, cS, bh, ay, bi, cT, cU int32
	var az, cV, cW, cX, aA, A, bj, cY, cZ, s, bk, bl, bm, bn, c0, c1 int32
	var bo, c2, c3, c4, c5, bp, c6, c7, G, bq, br, W, c8, bs, bt, H int32
	var B, C, bu, X, bv, bw, bx, by, I, bz, bA, bB, c, c9, k, da int32
	var bC, db, aB, dc, bD, bE, l, dd, de, df, dg, dh, Y, bF, bG, di int32
	var J, aC, bH, aD, bI, bJ, bK, bL, K, bM, aE, aF, aG, dj, dk, aH int32
	var bN, dl, dm, L, bO, dn, do, N, bP, Z, bQ, dp, D, bR, dq, dr int32
	var t, bS, bT, aa, aI, bU, ds, dt, bV, du, dv, dw, dx, ab, dy, dz int32
	var E, bW, bX, bY, bZ, b0, b1, g, h, e, ac, b2, b3, ad, b4, b5 int32
	var ae, b6, b7, b8, b9, ca, dA, cb, cc, aJ, aK, af, ag, cd, u, n int32
	var ah, ce, cf, O, P int32
	var dB int64
	var F float64
	_, _, _, _ = cm, cr, c5, dx
	aL = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	ch = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dB
	if l3 == aL {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto d
	}
	if ai == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 56797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 89434
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, T+88888, b+32)
	a = m.M
d:
	bB = m.G1
	Fn3185(m, bB+56787, 21, bB+1049)
	a = m.M
	O = 0
	P = b
h:
	m.G0 = P + 112
	return O
f:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if ah == 0 {
		O = u
		P = n
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ce {
		O = u
		P = n
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf
	if cf != 0 {
		O = u
		P = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = u
	P = n
	goto h
C:
	if 1073741823 < aK {
		u = af
		n = ag
		goto f
	}
	cd = aK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cd
	if cd != 0 {
		u = af
		n = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	u = af
	n = ag
	goto f
c:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb <= 1073741823 {
		goto U
	}
	u = c
	n = b
	goto f
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ca = m.G1
	Fn3185(m, ca+56787, h, ca+1049)
	a = m.M
	if g != 0 {
		goto V
	}
	u = 0
	n = b
	goto f
e:
	c9 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[229])))
	da = m.G5
	if k == da {
		goto D
	}
	if c == k {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = m.G27
	if bC != db {
		goto W
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(aB) {
		goto X
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if base.F64_lt(F, base.F64_convert_i32_s(dc*(1-aB&3))) == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dp = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[230])))
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bR + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	t = m.Env.PyObject_VectorcallMethod(m, dr, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto E
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	aa = 42
	aI = 0
	if t == aI {
		g = c
		h = aa
		e = aI
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = m.G10
	if bU == ds {
		goto F
	}
	dt = m.G5
	if t == dt {
		goto F
	}
	bV = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du
	dv = m.G13
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bV+18399, b+16)
	a = m.M
	g = c
	h = aa
	e = aI
	goto a
Z:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ak = cs
aa:
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	if w == 0 {
		goto ab
	}
	ct = m.G5
	if w != ct {
		goto ac
	}
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aR != 0 {
		ak = aR
		goto aa
	}
	al = 0
	z = al
	i = al
	j = al
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
ae:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cw, b+88, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if f == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G26
	if cx != cy {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto ag
	}
	x = f
t:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	if i == ap {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if j == 0 {
		c = x
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		c = x
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		c = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = x
	goto e
ah:
	if v == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
w:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+87)))
	if co&1 == S {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	c = d
	goto e
A:
	if l2 != 1 {
		goto T
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	d = R
	goto w
B:
	ci = m.G1
	cj = Fn3225(m, l3, l1+l2<<2, b+88, b+84, l2, ai, ci+56797)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cj < 0 {
		goto ah
	}
	if l2 != 0 {
		d = v
		goto w
	}
	if v != 0 {
		d = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q + 56797
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q + 89434
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+88888, b+64)
	a = m.M
	goto d
S:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto B
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
ak:
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aT + 1
al:
	cu = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	z = w
	i = am
	j = cu
	goto ad
j:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	aq = *(*int32)(unsafe.Add(a, uint32(y)+88))
	cz = m.G4
	if aq == V {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	p = *(*int32)(unsafe.Add(a, uint32(cz)))
	if o == p {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cA)+84))
	if a9&67108864 == 0 {
		goto am
	}
	cB = Fn3226(m, o, p)
	a = m.M
	au = cB
H:
	if au != 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+88))
	av = cJ
an:
	if av == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(av)+4))
	q = cK
ao:
	cL = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(cL)))
	if q == r {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	if be&67108864 == 0 {
		goto ap
	}
	cN = Fn3226(m, q, r)
	a = m.M
	az = cN
I:
	if az != 0 {
		goto b
	}
k:
	cV = m.G38
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = Fn3227(m, y, cW)
	a = m.M
	if cX != 0 {
		goto b
	}
	B = 37
	C = V
J:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = z
	if X == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	I = 0
	if j == I {
		g = I
		h = B
		e = C
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		g = I
		h = B
		e = C
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		g = I
		h = B
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = I
	h = B
	e = C
	goto a
aq:
	if 1073741823 < an {
		goto j
	}
	a8 = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
K:
	if 1073741823 < ao {
		x = U
		goto t
	}
	a1 = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		x = U
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = U
	goto t
af:
	a0 = m.Env.PyNumber_Long(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if a0 == 0 {
		goto aq
	}
	U = a0
	ao = an
	goto K
ag:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	U = f
	ao = aZ
	goto K
b:
	aA = m.G1
	Fn3185(m, aA+56787, 37, aA+1049)
	a = m.M
	Fn3228(m, y, b+104, b+108, b+100)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[233])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	s = m.Env.PyObject_VectorcallMethod(m, cZ, b+88, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bm = 40
	if s == 0 {
		H = bm
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c0 = m.G10
	if bn == c0 {
		goto M
	}
	c1 = m.G5
	if s == c1 {
		goto M
	}
	bo = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = m.G13
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+18399, b)
	a = m.M
	B = bm
	C = s
	goto J
am:
	cC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+84))
	if -1 < cD {
		goto l
	}
	if -1 < a9 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if cE&1073741824 == 0 {
		goto l
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if cF&64 == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ar == 0 {
		goto as
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if ba < 1 {
		q = o
		goto ao
	}
	as = ar + 16
	bb = ba
at:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if cG == p {
		goto b
	}
	bc = bb + -1
	if bc == 0 {
		av = aq
		goto an
	}
	as = as + 4
	bb = bc
	goto at
l:
	cI = m.Env.PyErr_GivenExceptionMatches(m, o, p)
	a = m.M
	au = cI
	goto H
as:
	at = o
au:
	if at == 0 {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bd == p {
		goto b
	}
	at = bd
	goto au
av:
	cH = m.G18
	au = base.B2i32(p == cH)
	goto H
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+84))
	if -1 < cP {
		goto m
	}
	if -1 < be {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cQ&1073741824 == 0 {
		goto m
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if cR&64 == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aw == 0 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bf < 1 {
		goto k
	}
	ax = aw + 16
	bg = bf
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cS == r {
		goto b
	}
	bh = bg + -1
	if bh == 0 {
		goto k
	}
	ax = ax + 4
	bg = bh
	goto ax
m:
	cU = m.Env.PyErr_GivenExceptionMatches(m, q, r)
	a = m.M
	az = cU
	goto I
aw:
	ay = q
ay:
	if ay == 0 {
		goto az
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bi == r {
		goto b
	}
	ay = bi
	goto ay
az:
	cT = m.G18
	az = base.B2i32(r == cT)
	goto I
g:
	B = H
	C = 0
	goto J
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	c6 = m.G38
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	G = Fn3178(m, c7, b+92, -2147483647, bp)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	W = 39
	if G == 0 {
		H = W
		goto g
	}
	c8 = m.G5
	Fn3229(m, G, c8)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		H = W
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		H = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = W
	goto g
O:
	if bQ == 0 {
		goto c
	}
	goto i
n:
	bQ = int32(uint32(Z) >> 31)
	goto O
z:
	if N == 0 {
		goto c
	}
	if J&2 != 0 {
		goto aA
	}
	bP = N
aB:
	Z = bP
	goto n
aC:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = dn - do
	goto z
o:
	bO = 0
	if bO <= L {
		bQ = L
		goto O
	}
	g = c
	h = 41
	e = bO
	goto a
D:
	dl = m.Env.PyObject_RichCompare(m, c, k, int32(0))
	a = m.M
	dm = Fn3230(m, dl)
	a = m.M
	L = dm
	goto o
W:
	di = m.G26
	if bC != di {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J != aC {
		goto aD
	}
	K = int32(uint32(J) >> 3)
aE:
	if K == 0 {
		goto c
	}
	if K == 1 {
		goto aC
	}
	bM = K<<2 + 8
	aE = c + bM
	aF = K
	aG = k + bM
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = dj - dk
	if uint32(aF) < 2 {
		N = aH
		goto z
	}
	bN = -4
	if aH == 0 {
		aE = aE + bN
		aF = aF + -1
		aG = aG + bN
		goto aF
	}
	N = aH
	goto z
X:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aG
	}
	if base.F64_lt(F, float64(0)) == 0 {
		goto c
	}
	goto i
aG:
	bD = aB & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aH
	}
	if 1 < uint32(bD) {
		goto c
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto i
	}
aI:
	bE = 0
	l = m.Env.PyObject_RichCompare(m, c, k, bE)
	a = m.M
	if l != 0 {
		goto aJ
	}
	g = c
	h = 41
	e = bE
	goto a
aH:
	if bD == 0 {
		goto i
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aI
aJ:
	dd = m.G11
	if l == dd {
		goto P
	}
	de = m.G12
	if l == de {
		goto P
	}
	df = m.G5
	if l != df {
		goto aK
	}
P:
	dg = m.G11
	Y = base.B2i32(l == dg)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		L = Y
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		L = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = Y
	goto o
aK:
	dh = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Y = dh
	goto aL
aD:
	bH = 3
	aD = J & bH
	bI = aC & bH
	if !(uint32(aD) <= uint32(bI)) {
		Z = -1
		goto n
	}
	if !(uint32(bI) <= uint32(aD)) {
		Z = 1
		goto n
	}
	bJ = 3
	bK = int32(uint32(J) >> (uint(bJ) % 32))
	bL = (bK - int32(uint32(aC)>>(uint(bJ)%32))) * (1 - aD)
	if bL != 0 {
		Z = bL
		goto n
	}
	K = bK
	goto aE
aA:
	bP = 0 - N
	goto aB
F:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	dy = m.G38
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	E = Fn3178(m, dz, b+92, -2147483647, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	if E == bY {
		g = c
		h = aa
		e = ab
		goto a
	}
	bZ = 0
	Fn3229(m, E, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = c
	h = aa
	e = bZ
	goto a
V:
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = g
	aK = dA
	af = 0
	ag = b
	goto C
U:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	aJ = c
	aK = cc
	af = c
	ag = b
	goto C
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, dU, b, dV, aH, aI, bx, aJ, dW, dX, A, ab, dY, dZ, d0, ac int32
	var by, q, d1, bz, d2, bA, d3, ad, d4, d5, d6, bB, bC, d7, r, bD int32
	var bE, d8, d9, c, bF, aK, bG, bH, bI, bJ, ea, eb, bK, bL, ae, bM int32
	var ec, bN, aL, bO, bP, G, ed, ee, ef, eg, aM, bQ, bR, bS, eh, ei int32
	var ej, af, bT, aN, bU, bV, bW, aO, H, I, bX, bY, l, bZ, b0, ek int32
	var aP, B, J, b1, el, em, aQ, b2, b3, b4, b5, b6, e, g, b7, f int32
	var b8, en, b9, eo, ca, ep, eq, h, aR, ag, cb, er, es, cc, cd, ce int32
	var ah, et, cf, eu, aS, ai, aj, ak, cg, al, n, K, ch, s, i, j int32
	var ev, ew, ci, ex, aT, cj, aU, ck, cl, aV, aW, cm, cn, ey, ez, eA int32
	var aX, co, cp, cq, cr, cs, ct, eB, cu, eC, cv, eD, eE, cw, cx, cy int32
	var cz, am, cA, cB, d, an, cC, eF, eG, cD, cE, ao, cF, eH, cG, aY int32
	var cH, cI, L, eI, eJ, eK, eL, aZ, cJ, cK, eM, eN, eO, ap, cL, a0 int32
	var cM, a1, cN, cO, N, O, cP, cQ, o, cR, cS, eP, a2, C, P, cT int32
	var eQ, eR, cU, cV, cW, cX, cY, p, k, cZ, c0, c1, c2, a3, c3, t int32
	var c4, c5, eS, a4, eT, eU, c6, c7, a5, c8, a6, c9, da, db, eV, dc int32
	var dd, eW, eX, eY, aq, de, df, dg, dh, ar, as, at, au, a7, Q, a8 int32
	var a9, ba, bb, di, dj, dk, R, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, eZ, dw, dx, e0, e1, e2, av, bc, bd, aw, be, bf, bg, bh int32
	var bi, bj, bk, dy, bl, bm, ax, bn, bo, bp, bq, br, bs, dz, dA, ay int32
	var az, aA, aB, aC, aD, aE, aF, dB, dC, S, T, v, U, w, x, y int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, bt, bu, dL, dM, bv, V, W, X int32
	var Y, dN, dO, D, E, F, dP, dQ, z, u, aG, dR, dS, dT, Z, aa int32
	var e3 int64
	_, _, _, _, _, _, _, _ = d0, d6, eg, ej, eL, eO, eY, e2
	bw = 0
	dU = m.G0
	b = dU - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	dV = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e3
	if l3 == bw {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto a
	}
	if aH == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad + 35604
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 89434
	d4 = m.G13
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ad+88888, b+96)
	a = m.M
a:
	dT = m.G1
	Fn4649(m, dT+35569, 358, dT+1526)
	a = m.M
	Z = 0
	aa = b
c:
	m.G0 = aa + 160
	return Z
C:
	if r == 0 {
		goto D
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bD + 1
am:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bE
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	c = m.Env.PyObject_VectorcallMethod(m, d9, b+152, int32(-2147483647), bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto i
	}
	aK = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		bH = aK
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG
an:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if c == 0 {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = m.G21
	if bJ == ea {
		goto ao
	}
	eb = m.G20
	if bJ != eb {
		goto ap
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bK != 2 {
		G = bK
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bM {
		bN = bL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM + 1
	ec = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = ec
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bO <= 1073741823 {
		bV = bO
		bW = ae
		aO = aL
		goto F
	}
	H = ae
	I = aL
G:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		e = H
		g = I
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY == 0 {
		b4 = c
		b5 = H
		b6 = I
		goto H
	}
	e = H
	g = I
d:
	b7 = 0
	f = m.Env.PyList_New(m, b7)
	a = m.M
	if f != 0 {
		goto ar
	}
	b8 = m.G1
	Fn4649(m, b8+35569, 360, b8+1526)
	a = m.M
	V = b7
	W = b
	X = e
	Y = g
I:
	dN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dN {
		D = V
		E = W
		F = Y
		goto j
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dO
	if dO != 0 {
		D = V
		E = W
		F = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	D = V
	E = W
	F = Y
j:
	if F == 0 {
		z = D
		u = E
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		z = D
		u = E
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		z = D
		u = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = D
	u = E
e:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+148))
	if aG == 0 {
		Z = z
		aa = u
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dR {
		Z = z
		aa = u
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dS
	if dS != 0 {
		Z = z
		aa = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	Z = z
	aa = u
	goto c
as:
	d7 = m.Env.PyObject_GetAttr(m, q, bz)
	a = m.M
	r = d7
	goto C
at:
	if A == 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
k:
	d1 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[236])))
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bA == 0 {
		goto as
	}
	d3 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, q, bz)
	a = m.M
	r = d3
	goto C
A:
	if l2 != 1 {
		goto al
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	q = ac
	goto k
B:
	aJ = 0
	dW = m.G1
	dX = Fn4767(m, l3, l1+l2<<2, b+152, aJ, b+148, l2, aH, dW+35604, aJ)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dX < aJ {
		goto at
	}
	if l2 != 0 {
		q = A
		goto k
	}
	if A != 0 {
		q = A
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab + 35604
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab + 89434
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ab+88888, b+128)
	a = m.M
	goto a
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bx {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bx + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	goto B
J:
	dM = m.G1
	Fn4649(m, dM+35569, dL, dM+1526)
	a = m.M
	bv = 0
	if bt == bv {
		D = bv
		E = b
		F = bu
		goto j
	}
	V = bv
	W = b
	X = bt
	Y = bu
	goto I
b:
	if v == 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto l
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if w == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto o
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bt = T
	bu = S
	dL = U
	goto J
K:
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		S = ay
		T = az
		v = aA
		U = aC
		w = aD
		x = aE
		y = aF
		goto b
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC
	if dC != 0 {
		S = ay
		T = az
		v = aA
		U = aC
		w = aD
		x = aE
		y = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	S = ay
	T = az
	v = aA
	U = aC
	w = aD
	x = aE
	y = aF
	goto b
L:
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	if bo == 0 {
		S = bl
		T = bm
		v = bn
		U = bp
		w = bq
		x = br
		y = bs
		goto b
	}
	ay = bl
	az = bm
	aA = bn
	aB = bo
	aC = bp
	aD = bq
	aE = br
	aF = bs
	goto K
p:
	dy = 0
	bl = be
	bm = bf
	ax = bg
	bn = bh
	bo = bi
	bp = bj
	bq = bk
	br = dy
	bs = dy
	goto L
q:
	aw = 0
	be = aw
	bf = bc
	bg = c
	bh = aw
	bi = aw
	bj = bd
	bk = aw
	goto p
N:
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < du {
		goto O
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dv
	if dv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	eZ = Fn4776(m)
	a = m.M
	if eZ != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dt
	dw = m.G1
	if B != 0 {
		goto ax
	}
	dx = 18628
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw + dx
	e0 = m.G38
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, dw+37992, b+80)
	a = m.M
aw:
	av = 0
	S = av
	T = av
	v = B
	U = 359
	w = av
	x = 0
	y = av
	goto b
P:
	be = g
	bf = e
	bg = f
	bh = 0
	bi = dr
	bj = aR
	bk = ds
	goto p
Q:
	dr = 0
	ds = dq
	goto P
R:
	if R == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	bl = g
	bm = e
	ax = f
	bn = n
	bo = dk
	bp = aR
	bq = dl
	br = dm
	bs = dn
	goto L
s:
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto S
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	dk = a8
	R = a7
	dl = a9
	dm = ba
	dn = bb
	goto R
t:
	if j == 0 {
		dk = ar
		R = i
		dl = as
		dm = at
		dn = au
		goto R
	}
	a7 = i
	Q = j
	a8 = ar
	a9 = as
	ba = at
	bb = au
	goto s
T:
	ar = 0
	as = df
	at = dg
	au = dh
	goto t
f:
	de = 0
	ar = d
	as = de
	at = aq
	au = de
	goto t
U:
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto V
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	eV = Fn4776(m)
	a = m.M
	if eV != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	dc = m.G1
	if C != 0 {
		goto aA
	}
	dd = 18628
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc + dd
	eW = m.G38
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, dc+37992, b+32)
	a = m.M
az:
	df = C
	dg = 0
	dh = 0
	goto T
W:
	a6 = 0
	a7 = p
	Q = k
	a8 = a6
	a9 = a3
	ba = a6
	bb = a6
	goto s
D:
	c8 = m.G1
	Fn4649(m, c8+35569, 359, c8+1526)
	a = m.M
	z = 0
	u = b
	goto e
H:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	e = b5
	g = b6
	goto d
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ek)+112))
	B = m.T0[aP].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if B != 0 {
		goto aD
	}
	dt = 0
	goto N
Y:
	bc = 0
	bd = 359
	goto q
ap:
	l = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if l != 0 {
		goto aC
	}
	goto Y
F:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bV + 1
	H = bW
	I = aO
	goto G
aE:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bT + 1
aF:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741824 <= bU {
		H = af
		I = aN
		goto G
	}
	bV = bU
	bW = af
	aO = aN
	goto F
E:
	if G < 3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ed = m.G1
	ee = m.G38
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+88972, b+48)
	a = m.M
	goto Y
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP == 2 {
		goto aE
	}
	G = bP
	goto E
aG:
	aM = 0
	bQ = 359
	if G < aM {
		bc = aM
		bd = bQ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bR = m.G1
	if G == 1 {
		goto aH
	}
	bS = 18628
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR + bS
	eh = m.G38
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, bR+37992, b+64)
	a = m.M
	bc = aM
	bd = bQ
	goto q
aH:
	bS = 89434
	goto aI
aD:
	J = m.T0[aP].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if J == 0 {
		dt = 1
		goto N
	}
	b1 = 0
	el = m.T0[aP].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	em = Fn4773(m, el, 2)
	a = m.M
	if !(b1 <= em) {
		aQ = 0
		ay = aQ
		az = aQ
		aA = B
		aB = J
		aC = 359
		aD = l
		aE = b1
		aF = aQ
		goto K
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		e = B
		g = J
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		e = B
		g = J
		goto d
	}
	b4 = l
	b5 = B
	b6 = J
	goto H
ar:
	en = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[237])))
	eo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if ca == 0 {
		goto aJ
	}
	ep = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, q, b9)
	a = m.M
	h = ep
aK:
	aR = 360
	ag = 0
	if h == ag {
		dq = ag
		goto Q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	er = m.G20
	if cb == er {
		goto aL
	}
	es = m.G21
	if cb != es {
		goto aM
	}
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc <= 1073741823 {
		goto aN
	}
	al = 0
	n = h
	K = 0
u:
	ch = 0
	s = al
	i = ch
	j = ch
v:
	if K != 0 {
		goto aO
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ew = m.G20
	ci = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ev != ew {
		goto aP
	}
	if ci <= s {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ex+s<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cj < 1073741824 {
		cl = cj
		aV = aT
		goto Z
	}
	aW = aT
aa:
	d = aW
	an = s + 1
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G21
	if cC == eF {
		goto aR
	}
	eG = m.G20
	if cC != eG {
		goto aS
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cD != 2 {
		L = cD
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		cG = cE
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF + 1
	eH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = eH
aT:
	aY = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cH <= 1073741823 {
		a1 = aY
		cN = ao
		cO = cH
		goto ac
	}
	N = aY
	O = ao
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		p = N
		k = O
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ == 0 {
		cW = N
		cX = O
		cY = d
		goto ae
	}
	p = N
	k = O
h:
	if j == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a3 = 0
	c3 = Fn4853(m, k, e)
	a = m.M
	if c3 < a3 {
		goto W
	}
	if c3 == 0 {
		s = an
		i = p
		j = k
		goto v
	}
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t == 0 {
		goto W
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c4 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	eS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eS <= a4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4 + 1
	eT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(eT+a4<<2))) = t
	s = an
	i = p
	j = k
	goto v
aJ:
	eq = m.Env.PyObject_GetAttr(m, q, b9)
	a = m.M
	h = eq
	goto aK
af:
	if 1073741823 < aS {
		al = ai
		n = aj
		K = ak
		goto u
	}
	cg = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		al = ai
		n = aj
		K = ak
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	al = ai
	n = aj
	K = ak
	goto u
aM:
	ah = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ah != 0 {
		goto aX
	}
	dr = h
	ds = ag
	goto P
aN:
	cd = cc + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	ce = 0
	aS = cd
	ai = ce
	aj = h
	ak = ce
	goto af
aX:
	et = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(et)+112))
	if cf == 0 {
		be = g
		bf = e
		bg = f
		bh = ah
		bi = h
		bj = aR
		bk = ag
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = eu
	ai = -1
	aj = ah
	ak = cf
	goto af
g:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto ag
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	if j == 0 {
		goto y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	eB = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[237])))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eC)+76))
	if cv == 0 {
		goto aY
	}
	eD = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, q, cu, f)
	a = m.M
	cw = eD
aZ:
	cx = 0
	if cw < cx {
		dq = cx
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto ah
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	am = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if am != 0 {
		goto a0
	}
	bt = e
	bu = g
	dL = 361
	goto J
aO:
	cm = m.T0[K].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cm != 0 {
		d = cm
		an = s
		goto aQ
	}
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto g
	}
	ey = m.G37
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn4684(m, cn, ez)
	a = m.M
	if eA != 0 {
		goto a1
	}
	aX = 0
	df = aX
	dg = aX
	dh = aX
	goto T
Z:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cl + 1
	aW = aV
	goto aa
aP:
	if ci <= s {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n+16+s<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ck {
		aW = aU
		goto aa
	}
	cl = ck
	aV = aU
	goto Z
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aY:
	eE = m.Env.PyObject_SetAttr(m, q, cu, f)
	a = m.M
	cw = eE
	goto aZ
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cA + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = e
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cB + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = g
	V = am
	W = b
	X = e
	Y = g
	goto I
ae:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	p = cW
	k = cX
	goto h
aS:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o != 0 {
		goto a4
	}
	aq = 0
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(a1))) = cO + 1
	N = a1
	O = cN
	goto ad
a5:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL + 1
a6:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= cM {
		N = a0
		O = ap
		goto ad
	}
	a1 = a0
	cN = ap
	cO = cM
	goto ac
ab:
	if L < 3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eI = m.G1
	eJ = m.G38
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+88972, b)
	a = m.M
	aq = 0
	goto f
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI == 2 {
		goto a5
	}
	L = cI
	goto ab
a7:
	aZ = 0
	if L < aZ {
		aq = aZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cJ = m.G1
	if L == 1 {
		goto a8
	}
	cK = 18628
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cJ + cK
	eM = m.G38
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, cJ+37992, b+16)
	a = m.M
	aq = aZ
	goto f
a8:
	cK = 89434
	goto a9
a4:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	eP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	C = m.T0[a2].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if C == 0 {
		c9 = 0
		goto U
	}
	P = m.T0[a2].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if P == 0 {
		c9 = 1
		goto U
	}
	cT = 0
	eQ = m.T0[a2].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eR = Fn4773(m, eQ, 2)
	a = m.M
	if !(cT <= eR) {
		ar = cT
		as = C
		at = P
		au = o
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		p = P
		k = C
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		p = P
		k = C
		goto h
	}
	cW = P
	cX = C
	cY = o
	goto ae
aW:
	eU = m.Env.PyList_Append(m, f, t)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	a5 = 0
	if eU == a5 {
		s = an
		i = p
		j = k
		goto v
	}
	a7 = p
	Q = k
	a8 = t
	a9 = a3
	ba = a5
	bb = a5
	goto s
aA:
	dd = 89434
	goto aB
ax:
	dx = 89434
	goto ay
}
func Fn6815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[240])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 46700
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 18628
	c1 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ad
	}
	a4 = E + 4318
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 4 {
		goto af
	}
	a5 = 5
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c2 = m.G13
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, E+88888, b)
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
	Fn6677(m, cQ+46666, 181, cQ+1615)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 46700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 18628
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ae+88888, b+32)
	a = m.M
	goto k
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[242])))
	aA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[243])))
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
	dd = m.G28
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
	bf = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[244])))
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
	Fn6677(m, bq+46666, 188, bq+1615)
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
	cU = Fn6784(m, l3, l1+l2<<2, b+64, b+96, l2, am, cT+46700)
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
	S = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[241])))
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
	U = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[241])))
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
	a4 = E + 5029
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
	Fn6677(m, cr+46666, P, cr+1615)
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
	Fn6677(m, cq+46666, X, cq+1615)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[246])))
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
	Fn6677(m, b6+46666, 188, b6+1615)
	a = m.M
	i = 0
	goto c
ah:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aH
	}
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, a9, da)
	a = m.M
	if db == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	ba = Fn6680(m, aA)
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
	bg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[244])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[242])))
	aC = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[245])))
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
	dm = m.G28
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
	t = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[247])))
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
	Fn6677(m, b0+46666, V, b0+1615)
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
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bt, dj)
	a = m.M
	if dk == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bu = Fn6680(m, aC)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[246])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[248])))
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
	du = m.G11
	if d == du {
		goto V
	}
	dv = m.G12
	if d == dv {
		goto V
	}
	dw = m.G5
	if d != dw {
		goto aX
	}
V:
	dx = m.G11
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
	dy = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[242])))
	aF = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[249])))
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
	dA = m.G15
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
	bW = Fn6680(m, aF)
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
	dI = m.G28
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
	ch = Fn6683(m, L, cf, cg)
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
func Fn6951(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6953(m, l0)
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
	ag = Fn6968(m, e)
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
	ah = m.G39
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn6956(m, l0, G, l1, H)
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
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[250])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[251])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 7148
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
	ak = m.G39
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G37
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
	ac = 7142
	goto r
s:
	ad = 7180
	goto t
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn6953(m, l0)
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
	aD = m.G39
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
	aR = Fn6968(m, c)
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
	bi = Fn6956(m, l0, t, b, t)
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
	Fn6970(m, l1, l2, l3)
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[251])))
	if ab != aT {
		goto O
	}
	ac = Fn6962(m, c, l1, l2, l3, l4, l5)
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
	Fn6957(m, l0)
	a = m.M
	goto g
O:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[252])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn6962(m, aW, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[253])))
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
	a9 = Fn6937(m, e, b|4, aj+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = a9
	goto k
T:
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+9520)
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
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+36487)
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
	bc = Fn6969(m, bb, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	bd = Fn6956(m, l0, n, b+28, aq)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[250])))
	at = 0
	Fn6960(m, i, base.B2i32(bg == bh), at)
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
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[250])))
	aw = 0
	Fn6960(m, j, base.B2i32(bk == bl), aw)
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
func Fn6968(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[251])))
	if h != A {
		goto e
	}
	B = Fn6951(m, l0, b+4)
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
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[252])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn6951(m, F, b+8)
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
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[254])))
	if h == H {
		I = Fn6972(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	if h == K {
		L = Fn6973(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[256])))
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
	l = Fn6937(m, f, b+8|4, -2147483648)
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
func Fn6972(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G39
	k = Fn6976(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G37
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G39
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
	aA = m.G76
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
	m.Env.PyErr_SetString(m, aR, aP+7180)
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
func Fn6973(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = m.G39
	k = Fn6977(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G37
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G39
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
	aA = m.G76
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
	m.Env.PyErr_SetString(m, aR, aP+7180)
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
func Fn6976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G13
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+10881)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn6978(m, F, k, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4121
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+39742, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+89090)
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
	B = Fn6962(m, g, A, i, j, 0, 1)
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
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+10881)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn6978(m, au, G, 0)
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
	z = 45009
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+39742, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+89043)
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
	z = 3299
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G76
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G39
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
	aL = m.G37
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
	m.Env.PyErr_SetString(m, az, ax+7142)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn6962(m, B, al, D, E, 0, 1)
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
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[257])))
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
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ep = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[258])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 12567
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 89434
	cJ = m.G13
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, aa+88888, c)
	a = m.M
c:
	aE = m.G1
	Fn8293(m, aE+12518, 333, aE+1768)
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
	Fn8293(m, cx+12518, d, cx+1768)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = eo
	O = 0
	goto f
j:
	cP = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[261])))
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
	cM = m.G15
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
	cH = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[259])))
	af = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[260])))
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
	cD = Fn8395(m, l3, l1+l2<<2, c+56, c+52, l2, ad, cC+12567)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y + 12567
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y + 89434
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Y+88888, c+32)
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
	aD = Fn8296(m, af)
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
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[259])))
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[260])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[262])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[266])))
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
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, aP, cZ)
	a = m.M
	if c0 != 0 {
		goto am
	}
	d = 339
	goto a
u:
	aQ = Fn8296(m, ag)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[263])))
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[267])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[259])))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[260])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[266])))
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
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a1, db)
	a = m.M
	if dc != 0 {
		goto au
	}
	d = 341
	goto a
x:
	a2 = Fn8296(m, ah)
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
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[259])))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[260])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[264])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[266])))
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[267])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[268])))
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
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx != 0 {
		goto aB
	}
	d = 343
	goto a
B:
	bg = Fn8296(m, ak)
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
	dL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[259])))
	an = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[260])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[265])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[269])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[270])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[271])))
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
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bs, dO)
	a = m.M
	if dP == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bt = Fn8296(m, an)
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
	by = Fn8424(m, b, y)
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
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[259])))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[260])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[272])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[273])))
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
	dW = m.G15
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bD, dX)
	a = m.M
	if dY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bE = Fn8296(m, ap)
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
	bJ = Fn8424(m, b, A)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[259])))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[260])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[274])))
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
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bO, d6)
	a = m.M
	if d7 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bP = Fn8296(m, ar)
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
	bV = Fn8424(m, b, B)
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[260])))
	v = Fn8283(m, ed)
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[275])))
	ca = Fn8283(m, ej)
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[276])))
	w = Fn8283(m, el)
	a = m.M
	if w == 0 {
		d = cb
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(w)+4))
	en = m.G28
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
	ac = Fn8288(m, W, cg, ch)
	a = m.M
	Fn8270(m, au)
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
func Fn9426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, cE, b, e, am, an, l, ao, ap, aq, Z, aa, ar, ab, as, ac int32
	var at, au, cF, cG, cH, cI, cJ, N, av, O, aw, P, ax, d, ad, ay int32
	var cK, az, cL, aA, cM, Q, cN, cO, cP, R, aB, aC, S, aD, aE, T int32
	var aF, aG, aH, cQ, k, aI, cR, cS, cT, cU, aJ, aK, aL, aM, aN, ae int32
	var cV, cW, j, aO, cX, aP, cY, aQ, cZ, c0, B, c1, c2, U, aR, aS int32
	var aT, aU, aV, aW, aX, aY, c3, af, c4, H, aZ, a0, c5, c6, c7, a1 int32
	var n, c8, a2, c9, a3, da, db, dc, dd, a4, a5, a6, a7, i, a8, ag int32
	var de, df, c, a9, ba, bb, dg, ah, dh, I, bc, bd, di, dj, dk, be int32
	var o, dl, dm, ai, aj, bf, bg, bh, bi, bj, J, bk, C, bl, s, bm int32
	var bn, bo, bp, dn, bq, do, br, dp, dq, bs, bt, bu, dr, bv, ds, bw int32
	var dt, du, bx, dv, by, dw, bz, dx, dy, bA, dz, dA, dB, dC, bB, bC int32
	var bD, ak, bE, al, bF, p, dD, bG, dE, bH, dF, dG, bI, bJ, bK, dH int32
	var bL, dI, bM, dJ, dK, dL, dM, bN, dN, bO, dO, bP, dP, dQ, q, bQ int32
	var bR, t, bS, bT, dR, bU, dS, bV, dT, dU, bW, bX, bY, dV, bZ, dW int32
	var b0, dX, dY, u, dZ, b1, b2, d0, d1, r, d2, b3, d3, b4, d4, d5 int32
	var d6, d7, b5, b6, b7, b8, b9, ca, cb, d8, d9, ea, eb, ec, D, E int32
	var F, G, cc, cd, v, w, x, y, ce, cf, cg, ch, ci, cj, f, g int32
	var h, ck, K, V, L, cl, cm, cn, co, W, cp, cq, X, cr, cs, Y int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, z int32
	_, _ = cP, ec
	A = 0
	cE = m.G0
	b = cE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == A {
		z = A
		goto b
	}
	am = 3
	if am < l2 {
		goto R
	}
	an = am
S:
	l = m.Env.PyTuple_FromArray(m, l1+12, an+-3)
	a = m.M
	if l != 0 {
		goto T
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		z = A
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap == 0 {
		cz = A
		goto p
	}
	z = A
b:
	m.G0 = b + 64
	return z
f:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	cD = m.G1
	Fn9206(m, cD+66355, 470, cD+2134)
	a = m.M
	z = 0
	goto b
U:
	cA = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
p:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = cz
	goto b
T:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	if l3 == aq {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z <= -1 {
		goto c
	}
	if Z == 0 {
		goto r
	}
	if uint32(l2) < 3 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	au = 0
	cF = m.G1
	cG = Fn9333(m, l3, l1+l2<<2, b+52, e, b+40, au, Z, cF+68419, 1)
	a = m.M
	if cG < au {
		goto Y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = cJ
	ad = cH
	ay = cI
Z:
	cK = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[277])))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aA == 0 {
		goto aa
	}
	cM = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	k = cM
ab:
	if k != 0 {
		goto ac
	}
	aI = 0
	f = 471
	g = aI
	h = aI
a:
	ck = m.G1
	Fn9206(m, ck+66355, f, ck+2134)
	a = m.M
	K = g
	V = 0
	L = h
ad:
	if L == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	if K == 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cn {
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = co
	if co != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W == 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cp {
		goto i
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cq
	if cq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= cv {
		goto t
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		z = V
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		z = V
		goto b
	}
	cz = V
	goto p
R:
	an = l2
	goto S
aa:
	cQ = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	k = cQ
	goto ab
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if aH < 1073741824 {
		goto U
	}
	goto f
Y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 18628
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, Q+88888, b)
	a = m.M
	goto c
r:
	if l2 < 3 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	d = N
	ad = P
	ay = O
	goto Z
ac:
	cR = m.G11
	if k == cR {
		goto u
	}
	cS = m.G12
	if k == cS {
		goto u
	}
	cT = m.G5
	if k != cT {
		goto ah
	}
u:
	cU = m.G11
	aL = base.B2i32(k == cU)
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aL != 0 {
		i = 0
		goto w
	}
	ae = 0
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[281])))
	j = Fn9193(m, cW, ae, ae)
	a = m.M
	if j != 0 {
		goto aj
	}
	f = 474
	g = ae
	h = 0
	goto a
x:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	f = ch
	g = ci
	h = cj
	goto a
d:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		f = w
		g = x
		h = y
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		f = w
		g = x
		h = y
		goto a
	}
	cg = v
	ch = w
	ci = x
	cj = y
	goto x
ah:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto ai
	}
	v = k
	w = 471
	x = 0
	y = aJ
	goto d
e:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		f = E
		g = F
		h = G
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd == 0 {
		cg = D
		ch = E
		ci = F
		cj = G
		goto x
	}
	f = E
	g = F
	h = G
	goto a
y:
	f = 476
	g = aV
	h = j
	goto a
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
ak:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	c = m.Env.PyObject_VectorcallMethod(m, df, b+52, int32(-2147483647), ag)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c != 0 {
		goto al
	}
	f = 477
	g = ag
	h = i
	goto a
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
am:
	cX = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[282])))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aQ == 0 {
		goto an
	}
	cZ = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	B = cZ
ao:
	if B != 0 {
		goto ap
	}
	D = j
	E = 475
	F = 0
	G = j
	goto e
an:
	c0 = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	B = c0
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	U = m.Env.PyObject_VectorcallMethod(m, c2, b+52, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	aV = 0
	if U == 0 {
		f = 475
		g = aV
		h = j
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	aY = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[279])))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[284])))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c3, af, c4)
	a = m.M
	if H == 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		n = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ + 1
	n = H
D:
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[277])))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if a3 == 0 {
		goto ar
	}
	da = m.G11
	db = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, n, a2, da)
	a = m.M
	a4 = db
as:
	a5 = 0
	if a5 <= a4 {
		goto at
	}
	v = n
	w = 476
	x = a5
	y = j
	goto d
aq:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto au
	}
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a0, c6)
	a = m.M
	if c7 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a1 = Fn9209(m, af)
	a = m.M
	if a1 == 0 {
		goto y
	}
	n = a1
	goto D
ar:
	dc = m.G11
	dd = m.Env.PyObject_SetAttr(m, n, a2, dc)
	a = m.M
	a4 = dd
	goto as
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	i = j
	goto w
al:
	bb = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[279])))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[280])))
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ah, dh)
	a = m.M
	if I == 0 {
		goto av
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		o = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
	o = I
F:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G28
	if dl == dm {
		goto aw
	}
	bj = b + 56
	J = o
	bk = -2147483646
	C = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	bl = 0
	s = Fn9204(m, J, bj, bk, bl)
	a = m.M
	if C == bl {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if s == 0 {
		goto o
	}
	dn = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[285])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if br == 0 {
		goto ay
	}
	dp = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, s)
	a = m.M
	bs = dp
az:
	if 0 <= bs {
		goto aA
	}
	v = s
	w = 478
	x = c
	y = i
	goto d
o:
	f = 478
	g = c
	h = i
	goto a
av:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aB
	}
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bd, dj)
	a = m.M
	if dk == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	be = Fn9209(m, ah)
	a = m.M
	if be == 0 {
		goto o
	}
	o = be
	goto F
aw:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf + 1
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bj = b + 52
	J = ai
	bk = 3
	C = aj
	goto ax
ay:
	dq = m.Env.PyObject_SetAttr(m, c, bq, s)
	a = m.M
	bs = dq
	goto az
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	dr = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[286])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bw == 0 {
		goto aE
	}
	dt = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, ad)
	a = m.M
	bx = dt
aF:
	if 0 <= bx {
		goto aG
	}
	f = 479
	g = c
	h = i
	goto a
aE:
	du = m.Env.PyObject_SetAttr(m, c, bv, ad)
	a = m.M
	bx = du
	goto aF
aG:
	dv = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[287])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bz == 0 {
		goto aH
	}
	dx = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, l)
	a = m.M
	bA = dx
aI:
	if 0 <= bA {
		goto aJ
	}
	f = 480
	g = c
	h = i
	goto a
aH:
	dy = m.Env.PyObject_SetAttr(m, c, by, l)
	a = m.M
	bA = dy
	goto aI
aJ:
	dz = m.G11
	if e == dz {
		goto J
	}
	dA = m.G12
	if e == dA {
		goto J
	}
	dB = m.G5
	if e != dB {
		goto aK
	}
J:
	dC = m.G11
	bC = base.B2i32(e == dC)
aL:
	if bC == 0 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if bD < 1073741824 {
		al = e
		bF = bD
		goto K
	}
	p = e
L:
	dD = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[288])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bH == 0 {
		goto aN
	}
	dF = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, p)
	a = m.M
	bI = dF
aO:
	if 0 <= bI {
		goto aP
	}
	v = p
	w = 481
	x = c
	y = i
	goto d
aK:
	bB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aL
	}
	f = 481
	g = c
	h = i
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 1
	p = al
	goto L
aM:
	ak = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		p = ak
		goto L
	}
	al = ak
	bF = bE
	goto K
aN:
	dG = m.Env.PyObject_SetAttr(m, c, bG, p)
	a = m.M
	bI = dG
	goto aO
aP:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	dH = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[281])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dI)+76))
	if bM == 0 {
		goto aQ
	}
	dJ = m.G11
	dK = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, dJ)
	a = m.M
	bN = dK
aR:
	if 0 <= bN {
		goto aS
	}
	f = 482
	g = c
	h = i
	goto a
aQ:
	dL = m.G11
	dM = m.Env.PyObject_SetAttr(m, c, bL, dL)
	a = m.M
	bN = dM
	goto aR
aS:
	dN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[289])))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bP == 0 {
		goto aT
	}
	dP = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	q = dP
aU:
	if q != 0 {
		goto aV
	}
	f = 483
	g = c
	h = i
	goto a
aT:
	dQ = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	q = dQ
	goto aU
aV:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	if bR == 0 {
		goto aW
	}
	t = m.T0[bR].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if t != 0 {
		goto aX
	}
	Fn9427(m)
	a = m.M
aY:
	v = q
	w = 483
	x = c
	y = i
	goto d
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	d9 = m.G1
	ea = m.G13
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+22310, b+32)
	a = m.M
	goto aY
aX:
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
	dR = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[290])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dS)+76))
	if bV == 0 {
		goto aZ
	}
	dT = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, c, bU, t)
	a = m.M
	bW = dT
a0:
	if 0 <= bW {
		goto a1
	}
	D = t
	E = 483
	F = c
	G = i
	goto e
aZ:
	dU = m.Env.PyObject_SetAttr(m, c, bU, t)
	a = m.M
	bW = dU
	goto a0
a1:
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	dV = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[291])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b0 == 0 {
		goto a2
	}
	dX = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	u = dX
a3:
	if u != 0 {
		goto a4
	}
	f = 484
	g = c
	h = i
	goto a
a2:
	dY = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	u = dY
	goto a3
a4:
	dZ = m.Env.PyObject_SetItem(m, u, d, c)
	a = m.M
	if !(0 <= dZ) {
		D = u
		E = 484
		F = c
		G = i
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[284])))
	r = Fn9195(m, d1)
	a = m.M
	if r == 0 {
		f = 485
		g = c
		h = i
		goto a
	}
	d2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[292])))
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if b4 == 0 {
		goto a5
	}
	d4 = m.G11
	d5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, r, b3, d4)
	a = m.M
	b5 = d5
a6:
	if 0 <= b5 {
		goto a7
	}
	D = r
	E = 485
	F = c
	G = i
	goto e
a5:
	d6 = m.G11
	d7 = m.Env.PyObject_SetAttr(m, r, b3, d6)
	a = m.M
	b5 = d7
	goto a6
a7:
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		cb = b8
		goto a8
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9 + 1
	cb = ca
a8:
	K = c
	V = cb
	L = i
	goto ad
}
func Fn9435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, di, b, dj, aD, aE, ba, aF, dk, dl, u, U, dm, dn, do, V int32
	var bb, G, W, c, X, dp, dq, dr, bc, bd, be, ds, bf, dt, bg, du int32
	var dv, e, aG, dw, bh, dx, dy, dz, bi, dA, dB, bj, dC, bk, bl, bm int32
	var bn, v, aH, bo, dD, dE, aI, aJ, bp, bq, dF, Y, Z, H, aK, aL int32
	var l, br, bs, bt, bu, aa, g, h, dG, w, bv, bw, bx, j, by, bz int32
	var dH, bA, dI, bB, dJ, dK, i, dL, dM, dN, dO, bC, bD, bE, bF, bG int32
	var n, bH, bI, dP, aM, dQ, dR, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var aN, I, dS, dT, dU, dV, E, dW, o, bS, dX, dY, ab, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, p, aO, b5, b6, dZ, b7, ac int32
	var b8, x, y, aP, b9, d0, d, ca, cb, d1, d2, cc, cd, ad, ce, d3 int32
	var cf, aQ, cg, ch, J, d4, d5, d6, d7, aR, ci, cj, d8, d9, ea, ae int32
	var ck, aS, cl, cm, aT, cn, aU, aV, co, cp, f, cq, cr, aW, eb, aX int32
	var z, K, cs, ct, cu, ec, cv, cw, ed, ee, ef, eg, eh, cx, cy, k int32
	var F, cz, cA, cB, cC, ei, aY, cD, ej, ek, aZ, cE, af, el, em, L int32
	var a0, a1, N, cF, cG, cH, cI, cJ, cK, ag, cL, ah, ai, aj, ak, al int32
	var am, an, ao, cM, cN, ap, A, aq, ar, cO, cP, a2, a3, as, at, cQ int32
	var cR, B, O, cS, cT, C, D, cU, cV, cW, au, cX, cY, cZ, c0, c1 int32
	var a4, a5, a6, a7, a8, av, aw, ax, ay, az, c2, c3, q, r, s, t int32
	var aA, c4, c5, aB, c6, c7, c8, c9, da, db, P, Q, dc, R, S, dd int32
	var de, aC, df, dg, dh, T int32
	var en int64
	_, _, _, _, _, _ = do, dr, dz, d7, ea, ef
	a9 = 0
	di = m.G0
	b = di - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	dj = m.G1
	en = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = en
	if l3 == a9 {
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto a
	}
	if aD == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 7101
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 89434
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, X+88888, b+64)
	a = m.M
a:
	dh = m.G1
	Fn9206(m, dh+7084, 536, dh+2134)
	a = m.M
	T = 0
d:
	m.G0 = b + 144
	return T
C:
	if S == 0 {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dd {
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = de
	if de != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		T = R
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < df {
		T = R
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dg
	if dg != 0 {
		T = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	T = R
	goto d
c:
	dc = m.G1
	Fn9206(m, dc+7084, Q, dc+2134)
	a = m.M
	R = W
	S = P
	goto C
ad:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	ds = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[291])))
	dt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bg == be {
		goto ae
	}
	du = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, G, bf)
	a = m.M
	e = du
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	aG = 0
	if e == aG {
		goto D
	}
	dw = m.G5
	if e != dw {
		goto ag
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 13808
	dx = m.G4
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, bh+89139, b)
	a = m.M
	C = 0
	D = aG
b:
	cU = 0
	cV = C
	cW = D
	au = c
	cX = 539
	cY = cU
	cZ = cU
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	a4 = cV
	a5 = cW
	a6 = cX
	a7 = cY
	a8 = cZ
ai:
	if a4 == 0 {
		q = a5
		r = a6
		s = a7
		t = a8
		goto e
	}
	av = a4
	aw = a5
	ax = a6
	ay = a7
	az = a8
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c2 {
		q = aw
		r = ax
		s = ay
		t = az
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c3
	if c3 != 0 {
		q = aw
		r = ax
		s = ay
		t = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	q = aw
	r = ax
	s = ay
	t = az
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aB == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c6 {
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7
	if c7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if t == 0 {
		P = q
		Q = r
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < da {
		P = q
		Q = r
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = db
	if db != 0 {
		P = q
		Q = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	P = q
	Q = r
	goto c
ak:
	if u == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
n:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	c = m.Env.PyList_New(m, W)
	a = m.M
	if c != 0 {
		goto ad
	}
	P = 0
	Q = 539
	goto c
A:
	if l2 != 1 {
		goto ac
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bb + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	G = V
	goto n
B:
	aF = 0
	dk = m.G1
	dl = Fn9333(m, l3, l1+l2<<2, b+120, aF, b+116, l2, aD, dk+7101, aF)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dl < aF {
		goto ak
	}
	if l2 != 0 {
		G = u
		goto n
	}
	if u != 0 {
		G = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U + 7101
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 89434
	dm = m.G13
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, U+88888, b+96)
	a = m.M
	goto a
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ba {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ba + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	goto B
ae:
	dv = m.Env.PyObject_GetAttr(m, G, bf)
	a = m.M
	e = dv
	goto af
D:
	C = 0
	D = aG
	goto b
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G9
	dB = m.G1
	if bi == dA {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[294])))
	dC = m.G22
	if bi != dC {
		goto ao
	}
an:
	bk = m.Env.PyDict_Size(m, e)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl <= 1073741823 {
		goto ap
	}
	H = e
	aK = 1
	aL = bk
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	if H == 0 {
		goto D
	}
	l = H
	br = aK
	bs = aL
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	g = aa
	h = aa
H:
	dG = Fn9372(m, l, bs, b+140, b+132, b+136, br)
	a = m.M
	switch dG + 1 {
	case 0:
		a2 = g
		a3 = h
		goto I
	case 1:
		goto ar
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if g == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if h == bx {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	dH = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[281])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bB == 0 {
		goto as
	}
	dJ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, j, bA)
	a = m.M
	i = dJ
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	if i == 0 {
		goto q
	}
	dL = m.G11
	if i == dL {
		goto J
	}
	dM = m.G12
	if i == dM {
		goto J
	}
	dN = m.G5
	if i != dN {
		goto au
	}
J:
	dO = m.G11
	bD = base.B2i32(i == dO)
av:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	if bD == bG {
		g = w
		h = j
		goto H
	}
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	if n == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = j
	dP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dP <= aM {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dQ+aM<<2))) = n
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	g = w
	h = j
	goto H
L:
	l = v
	br = bn
	bs = 0
	goto aq
ao:
	if bj == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	bn = 0
	v = m.Env.PyObject_VectorcallMethod(m, bj, b+120, int32(-2147483647), bn)
	a = m.M
	if v != 0 {
		goto aB
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aH
	C = aH
	D = aH
	goto b
ap:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + bm
	H = e
	aK = bm
	aL = bk
	goto F
f:
	H = Y
	aK = 0
	aL = Z
	goto F
aA:
	dF = m.Env.PyObject_GetIter(m, e)
	a = m.M
	Y = dF
	Z = 0
	goto f
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dD = m.G21
	if bo == dD {
		goto L
	}
	dE = m.G20
	if bo == dE {
		goto L
	}
	aI = m.Env.PyObject_GetIter(m, v)
	a = m.M
	aJ = 0
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		Y = aI
		Z = aJ
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		Y = aI
		Z = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	Y = aI
	Z = aJ
	goto f
g:
	O = 0
	if B == O {
		C = l
		D = O
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		C = l
		D = O
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		C = l
		D = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = l
	D = O
	goto b
M:
	cQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cQ {
		B = at
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cR
	if cR != 0 {
		B = at
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = at
	goto g
I:
	if a2 == 0 {
		B = a3
		goto g
	}
	as = a2
	at = a3
	goto M
q:
	a2 = w
	a3 = j
	goto I
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if g == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aC:
	aN = 0
	I = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[295])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[285])))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[279])))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[296])))
	E = Fn9200(m, I+736528, aN, dS, aN, dT, dU, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	if E != 0 {
		goto aD
	}
	av = c
	aw = c
	ax = 540
	ay = aN
	az = 0
	goto aj
as:
	dK = m.Env.PyObject_GetAttr(m, j, bA)
	a = m.M
	i = dK
	goto at
au:
	bC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bC < 0 {
		goto q
	}
	bD = bC
	goto av
ay:
	dR = m.Env.PyList_Append(m, c, n)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	if dR == 0 {
		goto az
	}
	as = w
	at = j
	goto M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dW = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	if o == 0 {
		b0 = c
		goto aE
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bS + 1
aF:
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[298])))
	ab = m.Env.PyObject_VectorcallMethod(m, dY, b+120, int32(-2147483647), o)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ab != 0 {
		goto aG
	}
	b0 = bX
aE:
	b1 = 0
	a4 = b0
	a5 = c
	a6 = 540
	a7 = b1
	a8 = b1
	goto ai
aG:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	b4 = 0
	p = m.Env.PyList_New(m, b4)
	a = m.M
	if p == 0 {
		q = c
		r = 541
		s = b4
		t = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		b6 = aO
		goto aH
	}
	b5 = aO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	b6 = b5
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= dZ {
		goto aI
	}
	b7 = 0
	L = b7
	a0 = c
	a1 = b6
	N = b7
aJ:
	if 1073741823 < a1 {
		goto T
	}
	cF = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cG
	if L == cG {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if N == 0 {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	R = p
	S = c
	goto C
h:
	if A == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	cV = ap
	cW = c
	au = p
	cX = 541
	cY = aq
	cZ = ar
	goto ah
U:
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		ap = ak
		A = am
		aq = an
		ar = ao
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		ap = ak
		A = am
		aq = an
		ar = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ap = ak
	A = am
	aq = an
	ar = ao
	goto h
w:
	if x == 0 {
		ap = ah
		A = y
		aq = ai
		ar = aj
		goto h
	}
	ak = ah
	al = x
	am = y
	an = ai
	ao = aj
	goto U
i:
	cL = 0
	ah = cL
	ai = ag
	aj = cL
	goto w
aI:
	ac = 0
	b8 = c
	x = ac
	y = ac
	aP = ac
	b9 = ac
aK:
	d0 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	d = *(*int32)(unsafe.Add(a, uint32(d0+aP)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = m.G21
	if cb == d1 {
		goto aM
	}
	d2 = m.G20
	if cb != d2 {
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cc != 2 {
		J = cc
		goto V
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ce {
		cf = cd
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = d3
aO:
	aQ = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cg <= 1073741823 {
		cm = ad
		aT = aQ
		cn = cg
		goto W
	}
	aU = ad
	aV = aQ
X:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	k = aU
	F = aV
x:
	if x == 0 {
		goto y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		goto z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	ei = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ei <= aY {
		goto aP
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cD + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aY + 1
	ej = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(ej+aY<<2))) = k
aR:
	cE = b9 + 1
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	el = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cE < el {
		b8 = af
		x = k
		y = F
		aP = aP + 4
		b9 = cE
		goto aK
	}
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	L = k
	a0 = af
	a1 = em
	N = F
	goto aJ
aN:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aS
	}
	ag = 0
	goto i
W:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn + 1
	aU = cm
	aV = aT
	goto X
aT:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck + 1
aU:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741824 <= cl {
		aU = ae
		aV = aS
		goto X
	}
	cm = ae
	aT = aS
	cn = cl
	goto W
V:
	if J < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d4 = m.G1
	d5 = m.G38
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, d4+88972, b+16)
	a = m.M
	ag = 0
	goto i
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ch == 2 {
		goto aT
	}
	J = ch
	goto V
aV:
	aR = 0
	if J < aR {
		ag = aR
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	ci = m.G1
	if J == 1 {
		goto aW
	}
	cj = 18628
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	d8 = m.G38
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ci+37992, b+32)
	a = m.M
	ag = aR
	goto i
aW:
	cj = 89434
	goto aX
aS:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(eb)+112))
	z = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if z == aW {
		cs = aW
		goto aY
	}
	K = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if K != 0 {
		goto aZ
	}
	cs = 1
aY:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	ec = Fn9373(m)
	a = m.M
	if ec != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	cv = m.G1
	if z != 0 {
		goto a1
	}
	cw = 18628
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv + cw
	ed = m.G38
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, cv+37992, b+48)
	a = m.M
a0:
	ah = z
	ai = 0
	aj = 0
	goto w
aZ:
	eg = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eh = Fn9376(m, eg)
	a = m.M
	if eh < 0 {
		ah = z
		ai = K
		aj = f
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		k = z
		F = K
		goto x
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		k = z
		F = K
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = z
	F = K
	goto x
a1:
	cw = 89434
	goto a2
aP:
	ek = m.Env.PyList_Append(m, p, k)
	a = m.M
	if ek == 0 {
		goto aR
	}
	aZ = 0
	ak = aZ
	al = k
	am = F
	an = aZ
	ao = aZ
	goto U
}
func Fn9786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, az, cK, P, aA, ae, aB, af, aC, cL, cM, ag, aD, ah, aE int32
	var Q, cN, cO, cP, cQ, cR, aF, ai, aj, aG, cS, aH, aI, ak, D, E int32
	var cT, cU, cV, cW, aJ, c, e, aK, cX, aL, cY, aM, cZ, c0, h, c1 int32
	var c2, c3, c4, aN, aO, aP, aQ, aR, aS, c5, c6, R, c7, c8, J, al int32
	var aT, aU, am, c9, da, db, dc, aV, aW, aX, F, aY, aZ, dd, a0, de int32
	var a1, df, dg, an, d, o, dh, a2, di, a3, dj, dk, y, z, a4, a5 int32
	var dl, a6, dm, a7, dn, do, a8, a9, ba, bb, bc, dp, ao, dq, K, bd int32
	var be, dr, ds, dt, bf, p, q, bg, l, du, bh, dv, bi, dw, dx, G int32
	var dy, dz, ap, aq, bj, bk, bl, bm, L, bn, H, bo, A, bp, bq, br int32
	var bs, bt, bu, dA, bv, dB, bw, dC, dD, bx, by, bz, bA, dE, bB, dF int32
	var bC, dG, dH, i, dI, dJ, dK, dL, bD, bE, bF, bG, bH, dM, bI, dN int32
	var bJ, dO, dP, j, bK, bL, dQ, dR, n, bM, ar, bN, bO, bP, bQ, bR int32
	var dS, bS, dT, bT, dU, dV, r, bU, as, bV, I, B, bW, bX, bY, bZ int32
	var dW, b0, dX, b1, dY, dZ, b2, b3, b4, v, d0, b5, d1, b6, d2, d3 int32
	var k, b7, b8, d4, d5, S, b9, at, ca, cb, cc, cd, ce, cf, cg, T int32
	var U, V, ch, ci, s, t, w, u, cj, ck, cl, cm, cn, co, cp, f int32
	var g, cq, cr, au, W, av, cs, ct, cu, cv, aw, d6, ax, X, Y, ay int32
	var cw, cx, C, x, cy, cz, Z, cA, cB, aa, cC, cD, N, ab, d7, d8 int32
	var d9, ac, cE, cF, ad, cG, cH, cI, O int32
	var ea int64
	_, _ = cP, d9
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	az = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	ea = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if l3 == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
		goto q
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto r
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 18628
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, Q+88888, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		goto j
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	cI = m.G1
	Fn9467(m, cI+43301, 1351, cI+2593)
	a = m.M
	O = 0
g:
	m.G0 = b + 80
	return O
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 18628
	d7 = m.G13
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ab+88888, b+32)
	a = m.M
	goto e
V:
	N = D + 2
	goto d
W:
	N = D + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
X:
	cX = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[301])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aM == 0 {
		goto Y
	}
	cZ = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	h = cZ
Z:
	if h != 0 {
		goto aa
	}
	p = e
	q = 1352
b:
	bg = m.G1
	Fn9467(m, bg+43301, q, bg+2593)
	a = m.M
	cx = p
ab:
	C = cx
	x = 0
i:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cA {
		goto k
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB
	if cB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		O = x
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		O = x
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		O = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = x
	goto g
t:
	aF = (2 - l2) & 3
	if aF == 0 {
		ak = l2
		goto ac
	}
	ai = l2
	aj = b + 56 + l2<<2
	aG = aF
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cS == 0 {
		N = ai
		goto d
	}
	aH = ai + 1
	aI = aG + -1
	if aI != 0 {
		ai = aH
		aj = aj + 4
		aG = aI
		goto ad
	}
	ak = aH
ac:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = ak
	E = b + 56 + ak<<2
ae:
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if cT == 0 {
		N = D
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if cU != 0 {
		goto af
	}
	N = D + 1
	goto d
S:
	cQ = m.G1
	cR = Fn9620(m, l3, aA, b+64, b+56, l2, P, cQ+43508)
	a = m.M
	if cR < 0 {
		goto e
	}
	goto t
q:
	if l2 != 2 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto h
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	cL = m.G1
	cM = Fn9620(m, l3, aA, b+64, b+56, l2, P, cL+43508)
	a = m.M
	if cM < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto r
af:
	cV = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cV == 0 {
		goto V
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if cW == 0 {
		goto W
	}
	aJ = D + 4
	if aJ != 2 {
		D = aJ
		E = E + 16
		goto ae
	}
	goto h
Y:
	c0 = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	h = c0
	goto Z
u:
	if 1073741823 < ax {
		C = X
		x = Y
		goto i
	}
	cw = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cw
	if cw != 0 {
		C = X
		x = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	C = X
	x = Y
	goto i
v:
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = d6
	X = cv
	Y = 0
	ay = aw
	goto u
w:
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto x
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	cu = m.G1
	Fn9467(m, cu+43301, cr, cu+2593)
	a = m.M
	if av == 0 {
		cx = au
		goto ab
	}
	cv = au
	aw = av
	goto v
a:
	cq = m.G1
	Fn9467(m, cq+43301, g, cq+2593)
	a = m.M
	cv = f
	aw = o
	goto v
y:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	f = cn
	g = cp
	goto a
c:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if t == 0 {
		f = s
		g = u
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		f = s
		g = u
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		f = s
		g = u
		goto a
	}
	cn = s
	co = t
	cp = u
	goto y
l:
	du = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[302])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bi == 0 {
		goto ak
	}
	dw = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	G = dw
al:
	if G != 0 {
		goto am
	}
	T = d
	U = l
	V = 1363
an:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		f = T
		g = V
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		f = T
		g = V
		goto a
	}
	cn = T
	co = U
	cp = V
	goto y
aa:
	c1 = m.G11
	if h == c1 {
		goto A
	}
	c2 = m.G12
	if h == c2 {
		goto A
	}
	c3 = m.G5
	if h != c3 {
		goto ao
	}
A:
	c4 = m.G11
	aP = base.B2i32(h == c4)
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if aP == 0 {
		goto aq
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	R = 1353
	c7 = m.G38
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	J = Fn9476(m, c8, b+68, -2147483647)
	a = m.M
	if J == aS {
		p = e
		q = R
		goto b
	}
	al = 0
	Fn9517(m, J, al, al, al)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		p = e
		q = R
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	if aU != 0 {
		p = e
		q = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	p = e
	q = R
	goto b
ao:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aN <= aO {
		aP = aO
		goto ap
	}
	cr = 1352
	au = e
	W = h
	av = aN
	goto w
aq:
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+84))
	da = m.G41
	if am == da {
		goto C
	}
	if c9&134217728 != 0 {
		goto C
	}
	db = m.G41
	dc = m.Env.PyType_IsSubtype(m, am, db)
	a = m.M
	if dc == 0 {
		goto ar
	}
C:
	aV = 1357
	aW = m.Env.PyObject_Size(m, e)
	a = m.M
	if aW == -1 {
		p = e
		q = aV
		goto b
	}
	aX = m.Env.PyLong_FromSsize_t(m, aW)
	a = m.M
	if aX != 0 {
		d = e
		o = aX
		goto D
	}
	p = e
	q = aV
	goto b
as:
	p = F
	q = 1360
	goto b
D:
	dh = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[304])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if a3 == 0 {
		goto at
	}
	dj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	y = dj
au:
	if y != 0 {
		goto av
	}
	f = d
	g = 1361
	goto a
ar:
	F = m.Env.PyMemoryView_FromObject(m, e)
	a = m.M
	if F == 0 {
		p = e
		q = 1359
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	dd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[305])))
	de = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a1 == 0 {
		goto aw
	}
	df = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, F, a0)
	a = m.M
	an = df
ax:
	if an == 0 {
		goto as
	}
	d = F
	o = an
	goto D
aw:
	dg = m.Env.PyObject_GetAttr(m, F, a0)
	a = m.M
	an = dg
	goto ax
at:
	dk = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	y = dk
	goto au
av:
	z = Fn9667(m, y, o, 1)
	a = m.M
	if z == 0 {
		cr = 1361
		au = d
		W = y
		av = o
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dl = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[304])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dm)+76))
	if a7 == 0 {
		goto ay
	}
	dn = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, z)
	a = m.M
	a8 = dn
az:
	a9 = 0
	if a9 <= a8 {
		goto aA
	}
	s = d
	t = a9
	w = z
	u = 1361
	goto c
ay:
	do = m.Env.PyObject_SetAttr(m, c, a6, z)
	a = m.M
	a8 = do
	goto az
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	bc = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[306])))
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[307])))
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ao, dq)
	a = m.M
	if K == 0 {
		goto aB
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		l = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
	l = K
	goto l
aB:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto H
	}
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, be, ds)
	a = m.M
	if dt != 0 {
		goto aC
	}
	f = d
	g = 1363
	goto a
H:
	bf = Fn9486(m, ao)
	a = m.M
	if bf != 0 {
		l = bf
		goto l
	}
	f = d
	g = 1363
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ak:
	dx = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	G = dx
	goto al
am:
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dz = m.G28
	if dy == dz {
		goto aD
	}
	L = l
	bn = b + 68
	H = 0
	bo = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	A = Fn9476(m, L, bn, bo)
	a = m.M
	if H == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if A != 0 {
		goto aF
	}
	f = d
	g = 1363
	goto a
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bj + 1
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bk + 1
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	L = ap
	bn = b + 64
	H = aq
	bo = 3
	goto aE
aF:
	dA = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[302])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dB)+76))
	if bw == 0 {
		goto aI
	}
	dC = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, A)
	a = m.M
	bx = dC
aJ:
	by = 0
	if by <= bx {
		goto aK
	}
	s = d
	t = by
	w = A
	u = 1363
	goto c
aI:
	dD = m.Env.PyObject_SetAttr(m, c, bv, A)
	a = m.M
	bx = dD
	goto aJ
aK:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	dE = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[308])))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bC == 0 {
		goto aL
	}
	dG = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	i = dG
aM:
	if i != 0 {
		goto aN
	}
	f = d
	g = 1364
	goto a
aL:
	dH = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	i = dH
	goto aM
aN:
	dI = m.G11
	if i == dI {
		goto M
	}
	dJ = m.G12
	if i == dJ {
		goto M
	}
	dK = m.G5
	if i != dK {
		goto aO
	}
M:
	dL = m.G11
	bF = base.B2i32(i == dL)
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if bF != 0 {
		goto aQ
	}
	v = d
n:
	d0 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[309])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b6 == 0 {
		goto aR
	}
	d2 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	k = d2
aS:
	b7 = 1367
	if k != 0 {
		goto aT
	}
	f = v
	g = b7
	goto a
aO:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aP
	}
	s = d
	t = bD
	w = i
	u = 1364
	goto c
aQ:
	dM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[308])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bJ == 0 {
		goto aU
	}
	dO = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	j = dO
aV:
	bK = 1365
	if j == 0 {
		f = d
		g = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bL + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	n = m.Env.PyObject_VectorcallMethod(m, dR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto o
	}
	ar = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		bO = ar
		goto aX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN
aX:
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if n == 0 {
		f = d
		g = bK
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	dS = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[311])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bT == 0 {
		goto aY
	}
	dU = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	r = dU
aZ:
	if r != 0 {
		goto a0
	}
	f = n
	g = 1366
	goto a
aU:
	dP = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	j = dP
	goto aV
aY:
	dV = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	r = dV
	goto aZ
a0:
	bU = 0
	as = 1366
	bV = m.Env.PyObject_Size(m, n)
	a = m.M
	if bV == -1 {
		s = n
		t = bU
		w = r
		u = as
		goto c
	}
	I = m.Env.PyLong_FromSsize_t(m, bV)
	a = m.M
	if I == 0 {
		s = n
		t = bU
		w = r
		u = as
		goto c
	}
	B = Fn9787(m, r, I)
	a = m.M
	if B == 0 {
		s = n
		t = I
		w = r
		u = as
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	dW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[311])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dX)+76))
	if b1 == 0 {
		goto a1
	}
	dY = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, c, b0, B)
	a = m.M
	b2 = dY
a2:
	if 0 <= b2 {
		goto a3
	}
	T = n
	U = B
	V = 1366
	goto an
a1:
	dZ = m.Env.PyObject_SetAttr(m, c, b0, B)
	a = m.M
	b2 = dZ
	goto a2
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		v = n
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		v = n
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto n
aR:
	d3 = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	k = d3
	goto aS
aT:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	S = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483646), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto p
	}
	at = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		cb = at
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca
a5:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if S == 0 {
		f = v
		g = b7
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(cf <= 1073741823) {
		C = v
		x = o
		goto i
	}
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	ax = cg
	X = v
	Y = o
	ay = o
	goto u
}
func Fn9802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dS = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	ff = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[314])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 26009
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	by = Q + 4318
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
	bA = Q + 18628
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, Q+88888, b)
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
	Fn9467(m, bD+25993, 1651, bD+2593)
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
	Fn9467(m, dI+25993, P, dI+2593)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[315])))
	ea = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[316])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[317])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[318])))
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
	dU = Fn9620(m, l3, l1+l2<<2, b+96, b+72, l2, aU, dT+26009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 26009
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 89434
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, at+88888, b+48)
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
	by = Q + 5029
	goto af
ag:
	bz = 1
	goto ah
ai:
	bA = Q + 89434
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
	bK = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[319])))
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
	R = Fn9703(m, b+96, 5, ee+ef+eg+ax, bM<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bM)>>(uint(ax)%32))&a3|(bL<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bL)>>(uint(ax)%32))&a3)|(bN<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bN)>>(uint(ax)%32))&a3))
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
	eb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[320])))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[321])))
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
	v = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[322])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[323])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[324])))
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
	eo = m.G20
	if b5 == eo {
		goto aH
	}
	ep = m.G21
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
	et = m.G20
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
	cs = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[325])))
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
	ev = m.G37
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = Fn9507(m, ck, ew)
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
	eE = m.G13
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+52105, b+32)
	a = m.M
	goto F
aU:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[326])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[327])))
	eK = m.G5
	if ba == eK {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cA)+84))
	eM = m.G10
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
	cF = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[328])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[318])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[329])))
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[330])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[319])))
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
	S = Fn9703(m, b+96, 5, e9+fa+fb+aG, cY<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cY)>>(uint(aG)%32))&bd|(cX<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cX)>>(uint(aG)%32))&bd)|(cZ<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cZ)>>(uint(aG)%32))&bd))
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
	e1 = m.G26
	if e0 == e1 {
		w = aF
		goto v
	}
	cR = Fn9720(m, aF)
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
	e4 = m.G13
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+57143)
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
	x = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[322])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[323])))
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
func Fn9847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aQ, c7, c8, aq, c9, G, aR, aS, da, db, dc, aT, l, dd int32
	var aU, de, aV, df, dg, g, V, aW, aX, dh, di, W, n, aY, ar, aZ int32
	var a0, a1, dj, dk, dl, dm, a2, a3, as, at, a4, a5, a6, a7, a8, a9 int32
	var dn, au, do, H, ba, bb, dp, dq, dr, bc, x, ds, dt, X, bd, be int32
	var bf, bg, bh, bi, av, bj, du, aw, dv, I, bk, bl, dw, dx, dy, bm int32
	var p, dz, bn, dA, bo, dB, dC, h, bp, bq, br, bs, dD, dE, bt, o int32
	var bu, ax, bv, bw, bx, dF, dG, dH, dI, by, bz, bA, bB, bC, dJ, dK int32
	var dL, dM, bD, bE, bF, bG, dN, dO, bH, Y, bI, bJ, bK, bL, bM, dP int32
	var ay, dQ, J, bN, bO, dR, dS, dT, bP, q, dU, bQ, dV, bR, dW, dX int32
	var r, az, bS, bT, dY, dZ, aA, aB, bU, bV, bW, bX, y, bY, K, bZ int32
	var z, b0, b1, b2, b3, c, b4, b5, b6, d0, L, d1, aC, N, aD, b7 int32
	var d2, i, b8, b9, ca, cb, d3, aE, d4, O, cc, cd, d5, d6, d7, ce int32
	var s, d8, cf, d9, cg, ea, eb, j, aF, ch, ci, cj, ec, ed, u, ck int32
	var aG, cl, cm, cn, co, ee, aH, ef, P, cp, cq, eg, eh, ei, cr, t int32
	var ej, cs, ek, ct, el, em, k, cu, cv, cw, en, eo, A, cx, aI, cy int32
	var cz, cA, cB, cC, ep, eq, er, Z, cD, cE, cF, cG, cH, cI, cJ, es int32
	var aa, cK, cL, cM, cN, v, cO, cP, cQ, cR, cS, cT, ab, ac, ad, cU int32
	var aJ, aK, aL, aM, aN, ae, af, Q, ag, ah, ai, cV, cW, aj, ak, al int32
	var am, an, cX, cY, R, S, T, U, B, C, D, E, cZ, c0, ao, ap int32
	var w, c1, c2, d, e, f, c3, aO, aP, F, c4, c5 int32
	_ = er
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	aQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[306])))
	aq = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[331])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c8, aq, c9)
	a = m.M
	if G == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		l = G
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
	l = G
u:
	dd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[332])))
	de = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aV == 0 {
		goto ae
	}
	df = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l, aU)
	a = m.M
	g = df
af:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		goto ag
	}
	if 1073741823 < V {
		goto v
	}
	aW = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	W = 0
	n = m.Env.PyObject_VectorcallMethod(m, di, b+16, int32(-2147483646), W)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto h
	}
	ar = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		a0 = ar
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ
ai:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if n != 0 {
		goto aj
	}
	d = b
	e = W
	f = 2419
a:
	c3 = m.G1
	Fn9467(m, c3+29975, f, c3+2593)
	a = m.M
	aO = 0
	aP = d
	F = e
w:
	if F == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	m.G0 = aP + 32
	return aO
x:
	d = b
	e = 0
	f = 2419
	goto a
ad:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ak
	}
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, aS, db)
	a = m.M
	if dc == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aT = Fn9486(m, aq)
	a = m.M
	if aT == 0 {
		goto x
	}
	l = aT
	goto u
ae:
	dg = m.Env.PyObject_GetAttr(m, l, aU)
	a = m.M
	g = dg
	goto af
c:
	if w == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	d = b
	e = ao
	f = ap
	goto a
d:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		ao = C
		ap = D
		w = E
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		ao = C
		ap = D
		w = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ao = C
	ap = D
	w = E
	goto c
e:
	if R == 0 {
		ao = S
		ap = T
		w = U
		goto c
	}
	B = R
	C = S
	D = T
	E = U
	goto d
y:
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		R = ak
		S = al
		T = am
		U = an
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		R = ak
		S = al
		T = am
		U = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = ak
	S = al
	T = am
	U = an
	goto e
k:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if ae == 0 {
		R = af
		S = ag
		T = ah
		U = ai
		goto e
	}
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
	goto y
l:
	ae = aJ
	af = 0
	Q = aK
	ag = aL
	ah = aM
	ai = aN
	goto k
f:
	cU = 0
	aJ = cU
	aK = ab
	aL = ac
	aM = ad
	aN = cU
	goto l
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if a5 == 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8 + 1
am:
	a9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[306])))
	au = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[334])))
	do = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dn, au, do)
	a = m.M
	if H == 0 {
		goto an
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		x = H
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ba + 1
	x = H
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	X = m.Env.PyObject_VectorcallMethod(m, dt, b+16, int32(-2147483644), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
D:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if X != 0 {
		goto ao
	}
	d = b
	e = 0
	f = 2420
	goto a
ag:
	as = 2419
	at = 0
	if 1073741823 < V {
		d = b
		e = at
		f = as
		goto a
	}
	a4 = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		d = b
		e = at
		f = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = b
	e = at
	f = as
	goto a
aj:
	dj = m.G11
	if n == dj {
		goto F
	}
	dk = m.G12
	if n == dk {
		goto F
	}
	dl = m.G5
	if n != dl {
		goto ap
	}
F:
	dm = m.G11
	a5 = base.B2i32(n == dm)
	goto A
ap:
	a2 = 0
	a3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if a2 <= a3 {
		a5 = a3
		goto A
	}
	ab = n
	ac = a2
	ad = 2419
	goto f
G:
	cT = 0
	B = l1
	C = cT
	D = 2420
	E = cT
	goto d
m:
	d = b
	e = 0
	f = 2424
	goto a
H:
	cS = 0
	aJ = cS
	aK = c
	aL = i
	aM = 2426
	aN = cS
	goto l
I:
	ae = cR
	af = u
	Q = c
	ag = i
	ah = aF
	ai = 0
	goto k
n:
	cR = 0
	goto I
b:
	cO = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP <= 1073741823 {
		goto aq
	}
	aO = cO
	aP = b
	F = v
	goto w
J:
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	v = cN
	goto b
al:
	bj = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[306])))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[331])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, du, aw, dv)
	a = m.M
	if I == 0 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		p = I
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bk + 1
	p = I
K:
	dz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[332])))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bo == 0 {
		goto as
	}
	dB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, p, bn)
	a = m.M
	h = dB
at:
	if h != 0 {
		goto au
	}
	bp = 0
	B = p
	C = bp
	D = 2421
	E = bp
	goto d
an:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto av
	}
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bb, dq)
	a = m.M
	if dr == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bc = Fn9486(m, au)
	a = m.M
	if bc == 0 {
		goto G
	}
	x = bc
	goto C
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(bh <= 1073741823) {
		v = 0
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bi
	av = 0
	if bi == av {
		cM = X
		cN = av
		goto J
	}
	v = av
	goto b
ar:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto L
	}
	dw = m.G15
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bl, dx)
	a = m.M
	if dy != 0 {
		goto aw
	}
	d = b
	e = W
	f = 2421
	goto a
L:
	bm = Fn9486(m, aw)
	a = m.M
	if bm != 0 {
		p = bm
		goto K
	}
	d = b
	e = W
	f = 2421
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
as:
	dC = m.Env.PyObject_GetAttr(m, p, bn)
	a = m.M
	h = dC
	goto at
au:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	bt = 0
	o = m.Env.PyObject_VectorcallMethod(m, dE, b+16, int32(-2147483646), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto o
	}
	ax = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		bw = ax
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv
ay:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if o == 0 {
		d = b
		e = bt
		f = 2421
		goto a
	}
	dF = m.G11
	if o == dF {
		goto N
	}
	dG = m.G12
	if o == dG {
		goto N
	}
	dH = m.G5
	if o != dH {
		goto az
	}
N:
	dI = m.G11
	bA = base.B2i32(o == dI)
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if bA != 0 {
		goto aB
	}
	v = 0
	goto b
az:
	by = 0
	bz = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if by <= bz {
		bA = bz
		goto aA
	}
	ab = o
	ac = by
	ad = 2421
	goto f
aB:
	dJ = m.G11
	if l3 == dJ {
		goto P
	}
	dK = m.G12
	if l3 == dK {
		goto P
	}
	dL = m.G5
	if l3 != dL {
		goto aC
	}
P:
	dM = m.G11
	bF = base.B2i32(l3 == dM)
aD:
	if bF == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	bH = 0
	Y = m.Env.PyObject_VectorcallMethod(m, dO, b+16, int32(-2147483645), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
Q:
	if Y != 0 {
		goto aF
	}
	d = b
	e = bH
	f = 2423
	goto a
aC:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aD
	}
	d = b
	e = bD
	f = 2422
	goto a
g:
	bM = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[306])))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[331])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dP, ay, dQ)
	a = m.M
	if J == 0 {
		goto aG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		q = J
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bN + 1
	q = J
R:
	dU = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[336])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bR == 0 {
		goto aH
	}
	dW = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, q, bQ)
	a = m.M
	r = dW
aI:
	if r != 0 {
		goto aJ
	}
	az = 0
	aj = q
	ak = az
	al = az
	am = 2424
	an = az
	goto y
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
aG:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aK
	}
	dR = m.G15
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bO, dS)
	a = m.M
	if dT == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bP = Fn9486(m, ay)
	a = m.M
	if bP == 0 {
		goto m
	}
	q = bP
	goto R
aH:
	dX = m.Env.PyObject_GetAttr(m, q, bQ)
	a = m.M
	r = dX
	goto aI
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = m.G28
	if dY == dZ {
		goto aL
	}
	y = 0
	bY = b + 20
	K = r
	bZ = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = Fn9476(m, K, bY, bZ)
	a = m.M
	if y == 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if z == 0 {
		goto m
	}
	c = m.Env.PySequence_List(m, z)
	a = m.M
	if c != 0 {
		goto aN
	}
	ab = z
	ac = 0
	ad = 2424
	goto f
aL:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bU + 1
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bV {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bV + 1
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	y = aB
	bY = b + 16
	K = aA
	bZ = 2
	goto aM
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	b6 = 0
	d0 = m.Env.PyList_Sort(m, c)
	a = m.M
	if !(b6 <= d0) {
		B = c
		C = 0
		D = 2424
		E = b6
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	if L == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= d1 {
		goto aQ
	}
	aa = 0
aR:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		v = aa
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		v = aa
		goto b
	}
	cM = c
	cN = aa
	goto J
aQ:
	aC = 0
	N = aC
	aD = aC
	b7 = aC
aS:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d2+aD)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b8 + 1
aT:
	if N == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	cb = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[306])))
	aE = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[331])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aE, d4)
	a = m.M
	if O == 0 {
		goto aU
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		s = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cc + 1
	s = O
W:
	d8 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[332])))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cg == 0 {
		goto aV
	}
	ea = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, s, cf)
	a = m.M
	j = ea
aW:
	aF = 2426
	if j != 0 {
		goto aX
	}
	aJ = s
	aK = c
	aL = i
	aM = aF
	aN = 0
	goto l
aY:
	aa = i
	goto aR
aU:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto aZ
	}
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, cd, d6)
	a = m.M
	if d7 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	ce = Fn9486(m, aE)
	a = m.M
	if ce == 0 {
		goto H
	}
	s = ce
	goto W
aV:
	eb = m.Env.PyObject_GetAttr(m, s, cf)
	a = m.M
	j = eb
	goto aW
aX:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	u = m.Env.PyObject_VectorcallMethod(m, ed, b+16, int32(-2147483645), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto s
	}
	aG = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		cm = aG
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl
a1:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if u == 0 {
		ab = c
		ac = i
		ad = aF
		goto f
	}
	co = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[306])))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[331])))
	ef = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aH, ef)
	a = m.M
	if P == 0 {
		goto a2
	}
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cp {
		t = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cp + 1
	t = P
Y:
	ej = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[332])))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if ct == 0 {
		goto a3
	}
	el = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, t, cs)
	a = m.M
	k = el
a4:
	if k != 0 {
		goto a5
	}
	cR = t
	goto I
a2:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a6
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, cq, eh)
	a = m.M
	if ei == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cr = Fn9486(m, aH)
	a = m.M
	if cr == 0 {
		goto n
	}
	t = cr
	goto Y
a3:
	em = m.Env.PyObject_GetAttr(m, t, cs)
	a = m.M
	k = em
	goto a4
a5:
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cw + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	A = m.Env.PyObject_VectorcallMethod(m, eo, b+16, int32(-2147483645), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto t
	}
	aI = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		cz = aI
		goto a8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto t
	}
	cz = cy
a8:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if A == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if cB != 0 {
		goto a9
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 29988
	ep = m.G19
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, cC+48262, b)
	a = m.M
ba:
	ae = 0
	af = u
	Q = c
	ag = i
	ah = 2425
	ai = A
	goto k
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	cJ = b7 + 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cJ < es {
		N = i
		aD = aD + 4
		b7 = cJ
		goto aS
	}
	goto aY
a9:
	Z = Fn9847(m, cB, l1, u, A)
	a = m.M
	if Z != 0 {
		goto bb
	}
	goto ba
aq:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	aO = cQ
	aP = b
	F = v
	goto w
}
