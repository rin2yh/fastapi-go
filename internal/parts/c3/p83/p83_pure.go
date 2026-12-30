//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p82"
	"unsafe"
)

func Fn358(m *base.Module, l0 int32) int32 {
	Fn352(m, l0)
	return 0
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 70504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 20997
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, I+99579, b)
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
	Fn942(m, cE+70441, 158, cE+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 70504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 20997
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, R+99579, b+32)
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
	Fn942(m, cl+70441, ci, cl+1742)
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
	cO = Fn1153(m, l3, ay, b+80, b+64, l2, H, cN+70504)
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
	cJ = Fn1153(m, l3, ay, b+80, b+64, l2, H, cI+70504)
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
	Fn942(m, ch+70441, c, ch+1742)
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
	dX = m.G23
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
	cc = Fn931(m, C, b9, ca, cb)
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
	Fn942(m, b4+70441, 159, b4+1742)
	a = m.M
	k = 0
	goto g
Y:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aq
	}
	c0 = m.G18
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aQ, c1)
	a = m.M
	if c2 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aR = Fn945(m, ai)
	a = m.M
	if aR == 0 {
		goto q
	}
	e = aR
	goto w
aa:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = m.G23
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
	d = Fn931(m, w, a1, a2, a3)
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
	f = Fn929(m, do)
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
	du = m.G23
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
	y = Fn931(m, x, bq, br, 0)
	a = m.M
	Fn894(m, an)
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
	Fn983(m, y, bu, bu)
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
	j = Fn929(m, dI)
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
	dO = m.G23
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
	A = Fn931(m, z, bP, bQ, 0)
	a = m.M
	Fn894(m, aq)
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
	Fn983(m, A, bU, bU)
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
	dT = m.G18
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b0, dU)
	a = m.M
	if dV != 0 {
		goto aT
	}
	c = 166
	goto a
R:
	b1 = Fn945(m, ar)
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
func Fn1332(m *base.Module) int32 {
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
	W = Fn1349(m, b+156, b+160, aT, aU, aV, c)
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
	X = Fn1349(m, b+152, b+160, aZ, a0, a1, c)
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
	Y = Fn1349(m, b+148, b+160, a6, a7, a8, c)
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
	Z = Fn1349(m, b+144, b+160, bd, be, bf, c)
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
	aa = Fn1349(m, b+140, b+160, bk, bl, bm, c)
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
	ab = Fn1349(m, b+136, b+160, br, bs, bt, c)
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
	ac = Fn1349(m, b+132, b+160, by, bz, bA, c)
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
	ad = Fn1349(m, b+128, b+160, bD, bE, bF, c)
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
	ae = Fn1349(m, b+124, b+160, bI, bJ, bK, c)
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
	af = Fn1349(m, b+120, b+160, bO, bP, bQ, c)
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
	ag = Fn1349(m, b+116, b+160, bT, bU, bV, c)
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
	ah = Fn1349(m, b+112, b+160, bY, bZ, b0, c)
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
	ai = Fn1349(m, b+108, b+160, b3, b4, b5, c)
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
	ak = Fn1349(m, b+104, b+160, cb, cc, cd, c)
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
	al = Fn1349(m, b+100, b+160, cg, ch, ci, c)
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
	am = Fn1349(m, b+96, b+160, cl, cm, cn, c)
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
	an = Fn1349(m, b+92, b+160, cq, cr, cs, c)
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
	ao = Fn1349(m, b+88, b+160, cw, cx, cy, c)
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
	ap = Fn1349(m, b+84, b+160, cB, cC, cD, c)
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
	aq = Fn1349(m, b+80, b+160, cG, cH, cI, c)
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
	ar = Fn1349(m, b+76, b+160, cQ, cR, cS, c)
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
	as = Fn1349(m, b+72, b+160, cW, cX, cY, c)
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
	at = Fn1349(m, b+68, b+160, c1, c2, c3, c)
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
	au = Fn1349(m, b+64, b+160, c6, c7, c8, c)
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
	aw = Fn1349(m, b+60, b+160, dc, dd, de, c)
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
	ax = Fn1349(m, b+56, b+160, di, dj, dk, c)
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
	ay = Fn1349(m, b+52, b+160, do, dp, dq, c)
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
	az = Fn1349(m, b+48, b+160, dt, du, dv, c)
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
	aA = Fn1349(m, b+44, b+160, dy, dz, dA, c)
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
	aB = Fn1349(m, b+40, b+160, dD, dE, dF, c)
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
	aC = Fn1349(m, b+36, b+160, dI, dJ, dK, c)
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
	aD = Fn1349(m, b+32, b+160, dN, dO, dP, c)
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
	aE = Fn1349(m, b+28, b+160, dS, dT, dU, c)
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
	aF = Fn1349(m, b+24, b+160, dX, dY, dZ, c)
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
	aG = Fn1349(m, b+20, b+160, d2, d3, d4, c)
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
	aH = Fn1349(m, b+16, b+160, eb, ec, ed, c)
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
	aI = Fn1349(m, b+12, b+160, ep, eq, er, c)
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
	aJ = Fn1349(m, b+8, b+160, ev, ew, ex, c)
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
	aK = Fn1349(m, b+4, b+160, eD, eE, eF, c)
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
func Fn2553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ed = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 36525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 20997
	dw = m.G15
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+99579, b)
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
	Fn2362(m, c9+36499, 2852, c9+2486)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 36525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 20997
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ai+99579, b+32)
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
	Fn2362(m, cF+36499, h, cF+2486)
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
	dU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[201])))
	aD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[202])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[201])))
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[202])))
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
	d5 = m.G23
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	l = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[204])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[201])))
	ay = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[205])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[206])))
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
	dc = Fn2467(m, l3, l1+l2<<2, b+96, at, b+64, l2, aq, db+36525, at)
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
	dB = m.G18
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bl, dC)
	a = m.M
	if dD != 0 {
		goto aJ
	}
	h = 2894
	goto a
Q:
	bm = Fn2378(m, ay)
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
	dJ = m.G23
	if dI == dJ {
		goto aK
	}
	i = 0
	bv = b + 96 | 4
	q = e
	bw = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dK = m.G48
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dL
	aB = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[209])))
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
	dW = m.G18
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bM, dX)
	a = m.M
	if dY != 0 {
		goto aR
	}
	h = 2900
	goto a
V:
	bN = Fn2378(m, aD)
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
	d1 = m.G18
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bR = Fn2378(m, aE)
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
	d8 = m.G23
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
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d9
	o = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[211])))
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
func Fn4210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c1, b, c2, ar, as, a3, c3, a4, c4, x, aa, c5, c6, c7, ab int32
	var a5, at, y, c8, au, z, c9, a6, av, ac, da, db, dc, a7, a8, a9 int32
	var aw, ba, dd, A, f, g, bb, de, ax, df, H, bc, bd, dg, dh, di int32
	var be, k, dj, bf, dk, bg, dl, dm, o, ad, bh, dn, do, I, J, bi int32
	var bj, ay, az, bk, bl, r, ae, B, af, bm, p, bn, bo, bp, bq, dp int32
	var br, dq, bs, dr, ds, d, ag, bt, e, dt, aA, bu, du, K, aB, bv int32
	var aC, bw, bx, by, bz, L, bA, aD, aE, aF, dv, dw, aG, bB, dx, dy int32
	var dz, dA, aH, bC, bD, bE, bF, dB, dC, N, bG, ah, O, bH, bI, bJ int32
	var dD, bK, bL, aI, q, bM, P, s, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var aJ, Q, dE, C, t, dF, bV, dG, dH, dI, dJ, dK, aK, bW, bX, aL int32
	var dL, bY, aM, bZ, dM, dN, aN, dO, ai, b0, aj, b1, b2, dP, aO, b3 int32
	var dQ, dR, R, b4, ak, b5, b6, b7, b8, b9, ca, cb, al, cc, cd, ce int32
	var cf, cg, ch, ci, cj, c, h, ck, dS, aP, dT, S, cl, cm, dU, dV int32
	var dW, cn, l, dX, co, dY, cp, dZ, d0, D, am, cq, an, d1, d2, cr int32
	var cs, ct, cu, aQ, i, d3, aR, cv, d4, T, aS, cw, aT, cx, cy, cz int32
	var cA, U, cB, aU, aV, aW, d5, d6, aX, cC, d7, d8, d9, ea, aY, cD int32
	var cE, eb, ec, V, cF, ao, W, cG, cH, cI, ed, cJ, cK, aZ, u, cL int32
	var X, cM, cN, v, cO, cP, G, E, F, cQ, cR, cS, cT, cU, cV, w int32
	var cW, ee, a0, ap, a1, cX, n, j, aq, cY, cZ, c0, Y, Z int32
	var ef int64
	_, _ = c7, dc
	a2 = 0
	c1 = m.G0
	b = c1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	c2 = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	if l3 == a2 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto c
	}
	if ar == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 45457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 100125
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ac+99579, b)
	a = m.M
c:
	c0 = m.G1
	Fn4056(m, c0+45450, 118, c0+2134)
	a = m.M
	Y = 0
	Z = b
h:
	m.G0 = Z + 64
	return Y
G:
	bb = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[213])))
	ax = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[214])))
	df = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, de, ax, df)
	a = m.M
	if H == 0 {
		goto ae
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		k = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bc + 1
	k = H
H:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[215])))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bg == 0 {
		goto af
	}
	dl = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	o = dl
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		goto ah
	}
	if 1073741823 < ad {
		goto I
	}
	bh = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = m.G23
	if dn == do {
		goto ai
	}
	r = 0
	ae = -2147483647
	B = o
	af = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	bm = 0
	p = Fn4081(m, B, af, ae, bm)
	a = m.M
	if r == bm {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if p == 0 {
		goto a
	}
	dp = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[216])))
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bs == 0 {
		goto aj
	}
	dr = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, p, br)
	a = m.M
	d = dr
ak:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto al
	}
	if 1073741823 < ag {
		goto K
	}
	bt = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	e = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if e == 0 {
		goto f
	}
	dt = m.G5
	if e == dt {
		goto L
	}
	aA = 0
	if e == d {
		O = aA
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = m.G12
	if bu != du {
		goto am
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != aB {
		goto an
	}
	L = int32(uint32(K) >> 3)
ao:
	if L == 0 {
		O = aA
		goto i
	}
	if L == 1 {
		goto ap
	}
	bA = L<<2 + 8
	aD = e + bA
	aE = L
	aF = d + bA
aq:
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	dw = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = dv - dw
	if uint32(aE) < 2 {
		N = aG
		goto M
	}
	bB = -4
	if aG == 0 {
		aD = aD + bB
		aE = aE + -1
		aF = aF + bB
		goto aq
	}
	N = aG
M:
	if N == 0 {
		O = aA
		goto i
	}
	if K&2 != 0 {
		goto ar
	}
	bG = N
as:
	ah = bG
q:
	O = base.B2i32(0 < ah)
i:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if O == 0 {
		goto at
	}
	bJ = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if bJ == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = dD
	q = bJ
au:
	if 1073741823 < aI {
		goto O
	}
	bM = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		s = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	if P == 1073741823 {
		s = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		s = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = q
j:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if g == 0 {
		c = s
		h = b
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		c = s
		h = b
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		c = s
		h = b
		goto d
	}
	cj = s
av:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = cj
	h = b
d:
	ck = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[213])))
	aP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[217])))
	dT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aP, dT)
	a = m.M
	if S == 0 {
		goto aw
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		l = S
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cl + 1
	l = S
P:
	dX = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[218])))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if cp == 0 {
		goto ax
	}
	dZ = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, l, co)
	a = m.M
	D = dZ
ay:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if D == 0 {
		goto az
	}
	if 1073741823 < am {
		goto Q
	}
	cq = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	an = 0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[219])))
	cr = Fn4212(m, D, d2)
	a = m.M
	if an <= cr {
		goto aA
	}
	G = D
	E = an
	F = 133
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto R
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if E == 0 {
		w = F
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cS {
		w = F
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	if cT != 0 {
		w = F
		goto b
	}
	cU = E
	cV = F
aB:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	w = cV
b:
	cW = m.G1
	Fn4056(m, cW+45450, w, cW+2134)
	a = m.M
	if c != 0 {
		goto aC
	}
	n = 0
	j = h
e:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aq == 0 {
		Y = n
		Z = j
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cY {
		Y = n
		Z = j
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cZ
	if cZ != 0 {
		Y = n
		Z = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = n
	Z = j
	goto h
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9 + 1
aE:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba + 1
aF:
	dd = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	f = aw
	g = dd
	goto G
aG:
	if x == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
u:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = c8
aH:
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	if z == 0 {
		goto aI
	}
	c9 = m.G5
	if z != c9 {
		goto aD
	}
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if a6 != 0 {
		au = a6
		goto aH
	}
	av = 0
	A = av
	f = av
	g = av
	goto G
E:
	if l2 != 1 {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	at = ab
	goto u
F:
	c3 = m.G1
	a4 = 0
	c4 = Fn4199(m, l3, l1+l2<<2, b+56, b+52, l2, ar, c3+45457, a4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c4 < a4 {
		goto aG
	}
	if l2 != 0 {
		at = x
		goto u
	}
	if x != 0 {
		at = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 45457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 100125
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, aa+99579, b+32)
	a = m.M
	goto c
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	goto F
a:
	Q = *(*int32)(unsafe.Add(a, uint32(y)+88))
	dE = m.G54
	if Q == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int32)(unsafe.Add(a, uint32(dE)))
	if C != t {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	aj = Q
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	dP = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[220])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b3 {
		R = aO
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b3 + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[220])))
	R = dR
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = A
	if ak == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if g == 0 {
		c = R
		h = b
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		c = R
		h = b
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca == 0 {
		cj = R
		goto av
	}
	c = R
	h = b
	goto d
ae:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aO
	}
	dg = m.G18
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bd, dh)
	a = m.M
	if di == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	be = Fn4080(m, ax)
	a = m.M
	if be == 0 {
		goto a
	}
	k = be
	goto H
af:
	dm = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	o = dm
	goto ag
y:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto a
	}
	aJ = d
	goto y
ap:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = dB - dC
	goto M
ah:
	if 1073741823 < ad {
		goto a
	}
	bF = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto a
	}
	aJ = k
	goto y
ai:
	I = *(*int32)(unsafe.Add(a, uint32(o)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bi + 1
aP:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bj + 1
aQ:
	ay = 2
	az = b + 56
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		r = J
		ae = ay
		B = I
		af = az
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		r = J
		ae = ay
		B = I
		af = az
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = J
	ae = ay
	B = I
	af = az
	goto o
aj:
	ds = m.Env.PyObject_GetAttr(m, p, br)
	a = m.M
	d = ds
	goto ak
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
al:
	if 1073741823 < ag {
		goto a
	}
	bC = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC == 0 {
		aJ = p
		goto y
	}
	goto a
S:
	if aH < 0 {
		goto aR
	}
	O = aH
	goto i
L:
	dz = m.Env.PyObject_RichCompare(m, e, d, int32(4))
	a = m.M
	dA = Fn4197(m, dz)
	a = m.M
	aH = dA
	goto S
am:
	dx = m.G34
	if bu != dx {
		goto L
	}
	dy = Fn4211(m, e, d)
	a = m.M
	aH = dy
	goto S
an:
	bv = 3
	aC = K & bv
	bw = aB & bv
	if !(uint32(aC) <= uint32(bw)) {
		ah = -1
		goto q
	}
	if !(uint32(bw) <= uint32(aC)) {
		ah = 1
		goto q
	}
	bx = 3
	by = int32(uint32(K) >> (uint(bx) % 32))
	bz = (by - int32(uint32(aB)>>(uint(bx)%32))) * (1 - aC)
	if bz != 0 {
		ah = bz
		goto q
	}
	L = by
	goto ao
ar:
	bG = 0 - N
	goto as
at:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bK <= 1073741823) {
		s = d
		goto j
	}
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	aI = bL
	q = d
	goto au
k:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = A
	if al == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ci = m.G1
	Fn4056(m, ci+45450, 128, ci+2134)
	a = m.M
	n = 0
	j = b
	goto e
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dF)+84))
	if bV&67108864 == 0 {
		goto aS
	}
	dG = Fn4078(m, C, t)
	a = m.M
	aN = dG
T:
	if aN == 0 {
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+88))
	ai = dO
U:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = b0
	if ai == b0 {
		goto v
	}
	aj = ai
	goto aM
aS:
	dH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+84))
	if -1 < dI {
		goto l
	}
	if -1 < bV {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if dJ&1073741824 == 0 {
		goto l
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if dK&64 == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aK == 0 {
		goto aT
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if bW < 1 {
		goto k
	}
	bX = bW
	aL = aK + 16
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dL == t {
		ai = Q
		goto U
	}
	bY = bX + -1
	if bY == 0 {
		goto k
	}
	bX = bY
	aL = aL + 4
	goto aU
l:
	dN = m.Env.PyErr_GivenExceptionMatches(m, C, t)
	a = m.M
	aN = dN
	goto T
aT:
	aM = C
aV:
	if aM == 0 {
		goto aW
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if bZ != t {
		aM = bZ
		goto aV
	}
	ai = Q
	goto U
aW:
	dM = m.G21
	aN = base.B2i32(t == dM)
	goto T
V:
	if 1073741823 < a0 {
		n = ap
		j = h
		goto e
	}
	cX = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cX
	if cX != 0 {
		n = ap
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	n = ap
	j = h
	goto e
aw:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto W
	}
	dU = m.G18
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, cm, dV)
	a = m.M
	if dW != 0 {
		goto aX
	}
	w = 133
	goto b
W:
	cn = Fn4080(m, aP)
	a = m.M
	if cn != 0 {
		l = cn
		goto P
	}
	w = 133
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
ax:
	d0 = m.Env.PyObject_GetAttr(m, l, co)
	a = m.M
	D = d0
	goto ay
m:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if cO <= 1073741823 {
		goto aY
	}
	n = v
	j = h
	goto e
g:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if W == 0 {
		goto aZ
	}
	cI = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if cI == 0 {
		G = c
		E = an
		F = aQ
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = ed
	u = cI
a0:
	if 1073741823 < aZ {
		goto Y
	}
	cL = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
	if X == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		v = u
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		v = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = u
	goto m
n:
	W = int32(uint32(ao) >> 31)
	goto g
D:
	if V == 0 {
		W = aR
		goto g
	}
	if T&2 != 0 {
		goto a1
	}
	cF = V
a2:
	ao = cF
	goto n
a3:
	eb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = eb - ec
	goto D
az:
	if am <= 1073741823 {
		goto a4
	}
	w = 133
	goto b
aA:
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	if cr == 0 {
		v = c
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
a5:
	aQ = 134
	i = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if i == 0 {
		G = c
		E = an
		F = aQ
		goto t
	}
	d3 = m.G5
	if i == d3 {
		goto aa
	}
	aR = 0
	if i == c {
		W = aR
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G12
	if cv != d4 {
		goto a6
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != aS {
		goto a7
	}
	U = int32(uint32(T) >> 3)
a8:
	if U == 0 {
		W = aR
		goto g
	}
	if U == 1 {
		goto a3
	}
	cB = U<<2 + 8
	aU = U
	aV = i + cB
	aW = c + cB
a9:
	d5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = d5 - d6
	if uint32(aU) < 2 {
		V = aX
		goto D
	}
	cC = -4
	if aX == 0 {
		aU = aU + -1
		aV = aV + cC
		aW = aW + cC
		goto a9
	}
	V = aX
	goto D
ab:
	if 0 <= aY {
		W = aY
		goto g
	}
	G = c
	E = i
	F = aQ
	goto t
aa:
	d9 = m.Env.PyObject_RichCompare(m, i, c, int32(0))
	a = m.M
	ea = Fn4197(m, d9)
	a = m.M
	aY = ea
	goto ab
a6:
	d7 = m.G34
	if cv != d7 {
		goto aa
	}
	d8 = Fn4213(m, i, c)
	a = m.M
	aY = d8
	goto ab
a7:
	cw = 3
	aT = T & cw
	cx = aS & cw
	if !(uint32(aT) <= uint32(cx)) {
		ao = -1
		goto n
	}
	if !(uint32(cx) <= uint32(aT)) {
		ao = 1
		goto n
	}
	cy = 3
	cz = int32(uint32(T) >> (uint(cy) % 32))
	cA = (cz - int32(uint32(aS)>>(uint(cy)%32))) * (1 - aT)
	if cA != 0 {
		ao = cA
		goto n
	}
	U = cz
	goto a8
a4:
	cD = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	cE = 133
	if cD != 0 {
		w = cE
		goto b
	}
	cU = l
	cV = cE
	goto aB
a1:
	cF = 0 - V
	goto a2
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cJ <= 1073741823) {
		n = c
		j = h
		goto e
	}
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	aZ = cK
	u = c
	goto a0
aY:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	a0 = cP
	ap = v
	a1 = v
	goto V
aC:
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = ee
	ap = 0
	a1 = c
	goto V
}
func Fn5044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eY = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 31959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 100125
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ai+99579, b)
	a = m.M
b:
	dC = m.G1
	Fn4880(m, dC+31942, 115, dC+1518)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[222])))
	aG = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[223])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[224])))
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
	Fn4880(m, dw+31942, ay, dw+1518)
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
	dG = Fn5020(m, l3, l1+l2<<2, b+64, b+60, l2, aE, dF+31959)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 31959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 100125
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, af+99579, b+32)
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
	dQ = m.G18
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bs, dR)
	a = m.M
	if dS == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bt = Fn4883(m, aG)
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
	dY = m.G23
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
	d = Fn4873(m, H, bC, bD)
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
	bM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[225])))
	if bL == d0 {
		goto aA
	}
	d2 = m.G33
	if bL != d2 {
		goto aB
	}
aA:
	d3 = Fn5045(m, d, bM)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[222])))
	aP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[226])))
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
	ef = m.G23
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
	aj = Fn4873(m, J, bY, bZ)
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
	eg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[222])))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[227])))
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
	co = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[228])))
	if cn == eq {
		goto aM
	}
	es = m.G33
	if cn != es {
		goto aN
	}
aM:
	et = Fn5045(m, d, co)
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
	en = m.G18
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, cl, eo)
	a = m.M
	if ep == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cm = Fn4883(m, aS)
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
	ei = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[222])))
	aT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[229])))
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
	eb = m.G18
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bS, ec)
	a = m.M
	if ed == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bT = Fn4883(m, aP)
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
	ek = m.G18
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, cj, el)
	a = m.M
	if em == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ck = Fn4883(m, aT)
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
	ct = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[230])))
	if cs == ev {
		goto a4
	}
	ex = m.G33
	if cs != ex {
		goto a5
	}
a4:
	ey = Fn5045(m, d, ct)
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
	eB = m.G23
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
	cA = Fn4873(m, P, cy, cz)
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
	eH = m.G21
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
	eN = m.G21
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
func Fn5633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e3 = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[231])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad + 40012
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 100125
	d4 = m.G15
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ad+99579, b+96)
	a = m.M
a:
	dT = m.G1
	Fn5423(m, dT+39977, 358, dT+1681)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[232])))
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
	ea = m.G32
	if bJ == ea {
		goto ao
	}
	eb = m.G31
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
	Fn5423(m, b8+39977, 360, b8+1681)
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
	bz = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[233])))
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
	dX = Fn5541(m, l3, l1+l2<<2, b+152, aJ, b+148, l2, aH, dW+40012, aJ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab + 40012
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab + 100125
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ab+99579, b+128)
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
	Fn5423(m, dM+39977, dL, dM+1681)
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
	eZ = Fn5550(m)
	a = m.M
	if eZ != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dt
	dw = m.G1
	if B != 0 {
		goto ax
	}
	dx = 20997
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw + dx
	e0 = m.G26
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, dw+42843, b+80)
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
	eV = Fn5550(m)
	a = m.M
	if eV != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	dc = m.G1
	if C != 0 {
		goto aA
	}
	dd = 20997
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc + dd
	eW = m.G26
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, dc+42843, b+32)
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
	Fn5423(m, c8+39977, 359, c8+1681)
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
	ee = m.G26
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+99663, b+48)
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
	bS = 20997
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR + bS
	eh = m.G26
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, bR+42843, b+64)
	a = m.M
	bc = aM
	bd = bQ
	goto q
aH:
	bS = 100125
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
	em = Fn5547(m, el, 2)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[234])))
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
	er = m.G31
	if cb == er {
		goto aL
	}
	es = m.G32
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
	ew = m.G31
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
	eF = m.G32
	if cC == eF {
		goto aR
	}
	eG = m.G31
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
	c3 = Fn5627(m, k, e)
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
	cu = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[234])))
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
	ey = m.G27
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn5458(m, cn, ez)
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
	eJ = m.G26
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, eI+99663, b)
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
	cK = 20997
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cJ + cK
	eM = m.G26
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, cJ+42843, b+16)
	a = m.M
	aq = aZ
	goto f
a8:
	cK = 100125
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
	eR = Fn5547(m, eQ, 2)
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
	dd = 100125
	goto aB
ax:
	dx = 100125
	goto ay
}
func Fn6607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, cq, b, e, cr, cs, au, ct, cu, cv, T, av, cw, cx, aw, cy int32
	var cz, cA, d, cB, y, cC, cD, U, cE, cF, cG, cH, ax, h, cI, cJ int32
	var cK, cL, cM, V, ay, az, aA, aB, cN, z, cO, cP, W, cQ, cR, cS int32
	var aC, i, cT, cU, cV, cW, cX, X, aD, aE, aF, cY, A, aG, aH, s int32
	var aI, cZ, c0, c1, B, aJ, aK, aL, aM, aN, aO, Y, aP, aQ, aR, aS int32
	var c2, Q, aT, aU, aV, aW, aX, c3, aY, Z, c4, aZ, c5, c6, C, c7 int32
	var a0, aa, c8, a1, c9, da, R, n, db, dc, dd, de, a2, a3, ab, a4 int32
	var df, dg, a5, dh, di, dj, f, dk, D, dl, dm, ac, dn, do, dp, a6 int32
	var j, dq, dr, ds, dt, du, ad, a7, a8, dv, E, a9, ba, dw, bb, dx int32
	var ae, dy, F, bc, bd, dz, dA, dB, be, dC, af, dD, G, bf, bg, dE int32
	var dF, dG, bh, k, dH, dI, ag, ah, bi, bj, bk, bl, bm, H, bn, t int32
	var dJ, bo, bp, bq, br, bs, l, dK, dL, ai, aj, bt, bu, bv, bw, bx int32
	var I, by, u, dM, bz, bA, bB, bC, bD, bE, bF, dN, ak, dO, J, bG int32
	var bH, dP, dQ, dR, bI, g, dS, bJ, al, dT, bK, dU, dV, v, dW, dX int32
	var am, an, bL, bM, bN, bO, K, w, bP, bQ, dY, o, bR, bS, bT, bU int32
	var bV, bW, ao, dZ, d0, ap, aq, bX, bY, bZ, b0, b1, x, L, b2, d1 int32
	var N, b3, b4, b5, b6, b7, b8, b9, ar, ca, cb, cc, cd, d2, S, ce int32
	var cf, as, cg, ch, O, P, ci, cj, r, p, q, ck, cl, cm, cn, c int32
	var d3, co, d4, cp int32
	var d5, d6, d7, d8 int64
	at = 0
	cq = m.G0
	b = cq - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cr {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		cp = at
	}
ac:
	m.G0 = b + 32
	return cp
m:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cp = d4
	goto ac
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6505(m, l0)
	a = m.M
	goto m
a:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d3 == 0 {
		goto b
	}
	co = m.G1
	Fn6611(m)
	a = m.M
	Fn6495(m, co+89794, c, co+1380)
	a = m.M
	goto b
c:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if q == 0 {
		c = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		c = p
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = p
	goto a
n:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		c = P
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = P
	goto a
ad:
	as = 63
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		c = as
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		c = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = as
	goto a
ae:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
d:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		goto b
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = cd + 1
	goto b
e:
	c3 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[236])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aZ == 0 {
		goto af
	}
	c5 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, Z, aY)
	a = m.M
	C = c5
ag:
	if C != 0 {
		goto ah
	}
	c = 53
	goto a
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
v:
	r = d
	p = aV
	q = 0
	goto c
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
g:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		goto b
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aS + 1
	goto b
w:
	if aB == 0 {
		goto f
	}
	cN = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[237])))
	cO = m.G5
	if z != cO {
		goto aj
	}
	cP = m.G5
	if d != cP {
		goto h
	}
	A = 0
i:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if A == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ak:
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d5, int64(32))
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	B = m.Env.PyObject_VectorcallMethod(m, c1, b, int32(-2147483644), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	aL = 49
	if B == 0 {
		c = aL
		goto a
	}
	aM = Fn6610(m, l0, B, b+28)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if aM == 1 {
		goto ai
	}
	if aM != 0 {
		c = aL
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
j:
	ax = 48
	h = m.Env.PyObject_RichCompare(m, d, y, int32(3))
	a = m.M
	if h == 0 {
		aV = ax
		goto v
	}
	cI = m.G9
	if h == cI {
		goto A
	}
	cJ = m.G10
	if h == cJ {
		goto A
	}
	cK = m.G5
	if h != cK {
		goto al
	}
A:
	cL = m.G9
	V = base.B2i32(h == cL)
am:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aA = 0
	if V < aA {
		r = d
		p = ax
		q = aA
		goto c
	}
	aB = V
	goto w
ab:
	if l2 != 0 {
		goto d
	}
	c = 63
	goto a
aa:
	if l2 != 0 {
		goto g
	}
	c = 49
	goto a
Z:
	cs = m.G5
	if l2 == cs {
		goto an
	}
	au = 47
	if l2 == 0 {
		c = au
		goto a
	}
	ct = m.G1
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.Env.PyErr_SetString(m, cv, ct+54604)
	a = m.M
	c = au
	goto a
an:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cw = m.G11
	cx = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[235])))
	if av == cw {
		goto ao
	}
	cy = m.G33
	if av != cy {
		goto ap
	}
ao:
	cz = Fn6609(m, T, aw)
	a = m.M
	d = cz
aq:
	if d != 0 {
		goto ar
	}
	c = 48
	goto a
ap:
	cA = m.Env.PyObject_GetItem(m, T, aw)
	a = m.M
	d = cA
	goto aq
ar:
	cB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[239])))
	cC = m.G5
	if y != cC {
		goto as
	}
	cD = m.G5
	if d != cD {
		goto j
	}
	goto f
as:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G34
	if U == cE {
		goto j
	}
	cF = m.G12
	if U != cF {
		goto at
	}
	if d == y {
		goto f
	}
	goto j
at:
	cG = m.G14
	if U != cG {
		goto j
	}
	if d == y {
		goto f
	}
	cH = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	aB = base.B2i32(cH == 0)
	goto w
al:
	cM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	V = cM
	goto am
au:
	cY = m.Env.PyUnicode_Equal(m, d, z)
	a = m.M
	A = base.B2i32(cY == 0)
	goto i
h:
	aC = 48
	i = m.Env.PyObject_RichCompare(m, d, z, int32(3))
	a = m.M
	if i == 0 {
		aV = aC
		goto v
	}
	cT = m.G9
	if i == cT {
		goto C
	}
	cU = m.G10
	if i == cU {
		goto C
	}
	cV = m.G5
	if i != cV {
		goto av
	}
C:
	cW = m.G9
	X = base.B2i32(i == cW)
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aF = 0
	if X < aF {
		r = d
		p = aC
		q = aF
		goto c
	}
	A = X
	goto i
aj:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G34
	if W == cQ {
		goto h
	}
	cR = m.G12
	if W != cR {
		goto ax
	}
	if d != z {
		goto h
	}
	A = 0
	goto i
ax:
	cS = m.G14
	if W != cS {
		goto h
	}
	if d != z {
		goto au
	}
	A = 0
	goto i
av:
	cX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	X = cX
	goto aw
af:
	c6 = m.Env.PyObject_GetAttr(m, Z, aY)
	a = m.M
	C = c6
	goto ag
ah:
	c7 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[240])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a1 == 0 {
		goto ay
	}
	c9 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, aa, a0)
	a = m.M
	R = c9
az:
	if R != 0 {
		goto aA
	}
	r = C
	p = 54
	q = 0
	goto c
ay:
	da = m.Env.PyObject_GetAttr(m, aa, a0)
	a = m.M
	R = da
	goto az
aA:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		r = C
		p = 53
		q = R
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[241])))
	de = m.Env.PyObject_SetItem(m, dc, dd, n)
	a = m.M
	if !(0 <= de) {
		O = n
		P = 52
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	df = m.G11
	dg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[235])))
	if a4 == df {
		goto aB
	}
	dh = m.G33
	if a4 != dh {
		goto aC
	}
aB:
	di = Fn6609(m, ab, a5)
	a = m.M
	f = di
aD:
	if f != 0 {
		goto aE
	}
	c = 58
	goto a
aC:
	dj = m.Env.PyObject_GetItem(m, ab, a5)
	a = m.M
	f = dj
	goto aD
aE:
	dk = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[239])))
	dl = m.G5
	if D != dl {
		goto aF
	}
	dm = m.G5
	if f != dm {
		goto k
	}
	E = 1
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	dw = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[242])))
	if E == 0 {
		goto aG
	}
	dx = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[243])))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, bb, ae, dy)
	a = m.M
	if F == 0 {
		goto aH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		l = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc + 1
	l = F
G:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dL = m.G23
	if dK == dL {
		goto aI
	}
	bx = b | 4
	I = l
	by = -2147483645
	u = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	d7 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d7, int64(32))
	bz = Fn6521(m, I, bx, by)
	a = m.M
	if u == 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if bz != 0 {
		bE = bz
		goto I
	}
	c = 59
	goto a
aK:
	dv = m.Env.PyUnicode_Equal(m, f, D)
	a = m.M
	E = base.B2i32(dv != 0)
	goto l
k:
	a6 = 58
	j = m.Env.PyObject_RichCompare(m, f, D, int32(2))
	a = m.M
	if j == 0 {
		O = f
		P = a6
		goto n
	}
	dq = m.G9
	if j == dq {
		goto J
	}
	dr = m.G10
	if j == dr {
		goto J
	}
	ds = m.G5
	if j != ds {
		goto aL
	}
J:
	dt = m.G9
	ad = base.B2i32(j == dt)
aM:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if ad < 0 {
		O = f
		P = a6
		goto n
	}
	E = ad
	goto l
aF:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dn = m.G34
	if ac == dn {
		goto k
	}
	do = m.G12
	if ac != do {
		goto aN
	}
	if f != D {
		goto k
	}
	E = 1
	goto l
aN:
	dp = m.G14
	if ac != dp {
		goto k
	}
	if f != D {
		goto aK
	}
	E = 1
	goto l
aL:
	du = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ad = du
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bE
	bF = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[242])))
	ak = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[244])))
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ak, dO)
	a = m.M
	if J == 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		g = J
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bG + 1
	g = J
L:
	dS = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[238])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bK == 0 {
		goto aP
	}
	dU = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, al, bJ)
	a = m.M
	v = dU
aQ:
	if v == 0 {
		goto ad
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = m.G23
	if dW == dX {
		goto aR
	}
	K = g
	w = 0
	bP = b + 4
	bQ = -2147483646
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY
	o = Fn6521(m, K, bP, bQ)
	a = m.M
	if w == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	ao = 63
	if o == 0 {
		c = ao
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = m.G23
	if dZ == d0 {
		goto aT
	}
	b1 = b | 4
	x = 0
	L = o
	b2 = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	d8 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d8, int64(32))
	N = Fn6521(m, L, b1, b2)
	a = m.M
	if x == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if N == 0 {
		c = ao
		goto a
	}
	b7 = Fn6610(m, l0, N, b+28)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	if b7 == 1 {
		goto ae
	}
	if b7 != 0 {
		c = ao
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cb
	if cb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto d
aG:
	dC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[245])))
	dD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, bb, af, dD)
	a = m.M
	if G == 0 {
		goto aV
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		k = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	k = G
Q:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G23
	if dH == dI {
		goto aW
	}
	bm = b | 4
	H = k
	bn = -2147483645
	t = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	d6 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d6, int64(32))
	bo = Fn6521(m, H, bm, bn)
	a = m.M
	if t == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if bo != 0 {
		bE = bo
		goto I
	}
	c = 61
	goto a
aH:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto S
	}
	dz = m.G18
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bd, dA)
	a = m.M
	if dB != 0 {
		goto aY
	}
	c = 59
	goto a
S:
	be = Fn6537(m, ae)
	a = m.M
	if be != 0 {
		l = be
		goto G
	}
	c = 59
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aV:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto T
	}
	dE = m.G18
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bg, dF)
	a = m.M
	if dG != 0 {
		goto aZ
	}
	c = 61
	goto a
T:
	bh = Fn6537(m, af)
	a = m.M
	if bh != 0 {
		k = bh
		goto Q
	}
	c = 61
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aW:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bi {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi + 1
a0:
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
a1:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto U
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	bm = b
	H = ag
	bn = 4
	t = ah
	goto aX
aI:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
a2:
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
a3:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	bx = b
	I = ai
	by = 4
	u = aj
	goto aJ
aO:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto W
	}
	dP = m.G18
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bH, dQ)
	a = m.M
	if dR != 0 {
		goto a4
	}
	c = 63
	goto a
W:
	bI = Fn6537(m, ak)
	a = m.M
	if bI != 0 {
		g = bI
		goto L
	}
	c = 63
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aP:
	dV = m.Env.PyObject_GetAttr(m, al, bJ)
	a = m.M
	v = dV
	goto aQ
aR:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bL {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bL + 1
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bM + 1
a6:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	K = am
	w = an
	bP = b
	bQ = 3
	goto aS
aT:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bX + 1
a7:
	bY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bY + 1
a8:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b1 = b
	x = aq
	L = ap
	b2 = 4
	goto aU
}
func Fn6830(m *base.Module, l0 int32) int32 {
	a := m.M
	var cB, e, cC, ar, cD, cE, cF, as, at, O, X, au, av, aw, ax, ay int32
	var az, Y, cG, cH, cI, cJ, Z, aA, aa, aB, cK, aC, ab, cL, aD, cM int32
	var aE, aF, aG, aH, ac, aI, aJ, ad, P, ae, af, aK, cN, aL, aM, Q int32
	var cO, R, cP, aN, aO, aP, aQ, aR, v, t, cQ, aS, ag, cR, cS, cT int32
	var aT, cU, aU, cV, aV, cW, aW, cX, aX, cY, cZ, aY, H, aZ, a0, a1 int32
	var a2, c0, c1, ah, c2, c3, c4, a3, a4, a5, a6, a7, a8, a9, c5, c6 int32
	var c7, c8, c9, ai, da, db, dc, dd, aj, de, df, ba, dg, dh, q, ak int32
	var di, dj, dk, dl, bb, dm, bc, dn, w, bd, do, be, z, bf, dp, dq int32
	var dr, bg, bh, bi, bj, al, ds, dt, bk, am, du, n, bl, bm, S, bn int32
	var A, bo, dv, dw, dx, bp, bq, B, br, dy, dz, dA, bs, bt, bu, bv int32
	var T, dB, dC, dD, j, U, bw, bx, by, u, bz, C, bA, dE, dF, dG int32
	var bB, bC, D, bD, dH, dI, dJ, bE, bF, E, bG, dK, dL, dM, bH, bI int32
	var F, bJ, dN, dO, dP, bK, bL, bM, bN, bO, dQ, dR, d, I, l, bP int32
	var bQ, dS, dT, dU, bR, bS, dV, dW, dX, an, J, dY, dZ, d0, d1, r int32
	var d2, K, d3, d4, d5, bT, d6, d7, bU, bV, bW, bX, x, k, bY, bZ int32
	var d8, d9, ea, b0, b1, eb, ec, ed, b2, b3, ee, ef, eg, ao, b4, eh int32
	var ei, ej, L, ek, el, em, en, s, eo, N, ep, eq, er, b5, es, et int32
	var b6, b7, b8, b9, ca, cb, eu, ev, y, ew, cc, cd, ex, ey, ez, ce int32
	var cf, cg, ch, G, ci, cj, eA, eB, eC, ck, cl, o, p, cm, cn, co int32
	var f, g, i, h, cp, cq, cr, cs, V, ct, cu, cv, b, c, eD, cw int32
	var eE, eF, ap, cx, W, eG, cy, cz, eH, eI, eJ, eK, eL, eM, cA, aq int32
	var eN int64
	_, _, _, _ = cK, d2, eo, ew
	cB = m.G0
	e = cB - 256
	m.G0 = e
	cC = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[246])))
	if ar == 0 {
		goto B
	}
	if ar != l0 {
		goto C
	}
	aq = 0
i:
	m.G0 = e + 256
	return aq
B:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1
D:
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[246]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[247]))) = O
	X = 0
	if O != 0 {
		goto E
	}
	b = X
	c = 1
a:
	eD = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[246])))
	if cw == 0 {
		goto F
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[247])))
	if b^1|base.B2i32(eF == 0) != 0 {
		W = cw
		goto G
	}
	ap = m.G1
	Fn6841(m, ap+9855, c, ap+892)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[246])))
	if cx == 0 {
		goto e
	}
	W = cx
G:
	eG = m.G1
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[246]))) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
e:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[246])))
	if eM != 0 {
		goto H
	}
	cA = -1
I:
	aq = cA
	goto i
C:
	cD = m.G1
	cE = m.G6
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetString(m, cF, cD+94632)
	a = m.M
	aq = -1
	goto i
E:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
J:
	av = m.G1
	aw = m.Env.PyImport_AddModuleRef(m, av+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[248]))) = aw
	if aw == 0 {
		b = X
		c = 1
		goto a
	}
	ax = m.G1
	ay = m.Env.PyImport_AddModuleRef(m, ax+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[249]))) = ay
	if ay == 0 {
		b = X
		c = 1
		goto a
	}
	az = 0
	Y = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[246])))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[248])))
	cI = m.Env.PyObject_SetAttrString(m, cG, Y+80526, cH)
	a = m.M
	if !(az <= cI) {
		b = az
		c = 1
		goto a
	}
	cJ = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if Z&-65536 == 51314688 {
		goto K
	}
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(Z)>>(uint(aA)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa + 9860
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa + 43845
	aB = e + 48
	cK = m.Env.PyOS_snprintf(m, aB, int32(200), aa+65154, e+aA)
	a = m.M
	aC = 1
	ab = 0
	cL = m.Env.PyErr_WarnEx(m, ab, aB, aC)
	a = m.M
	if cL < ab {
		b = ab
		c = aC
		goto a
	}
K:
	aD = 0
	cM = m.G1
	aE = m.Env.PyTuple_New(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[250]))) = aE
	if aE == 0 {
		b = aD
		c = 1
		goto a
	}
	aF = 0
	aG = m.G1
	aH = m.Env.PyBytes_FromStringAndSize(m, aG+100125, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[251]))) = aH
	if aH == 0 {
		b = aF
		c = 1
		goto a
	}
	ac = 0
	aI = m.G1
	aJ = m.Env.PyUnicode_FromStringAndSize(m, aI+100125, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[252]))) = aJ
	if aJ == ac {
		b = ac
		c = 1
		goto a
	}
	ad = 0
	P = ad
	ae = ad
	af = ad
L:
	aK = m.G1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aK+434144+P))))
	aL = cN & 63
	aM = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, aK+434432+ae, aL, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	if Q == aM {
		R = Q
		goto j
	}
	if uint32(af) < 8 {
		R = Q
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	R = cO
j:
	if R != 0 {
		goto M
	}
	b = 0
	c = 1
	goto a
N:
	aP = m.G1
	aQ = aP + 434432 + aN
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[253]))) = aR
	v = 1
	t = 0
	if aR == t {
		b = t
		c = v
		goto a
	}
	cQ = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aQ+14, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[254]))) = aS
	if aS == 0 {
		b = t
		c = v
		goto a
	}
	ag = 112
O:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR+893652+ag)))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = t
		c = v
		goto a
	}
	aT = ag + 4
	if aT != 396 {
		ag = aT
		goto O
	}
	cU = m.G1
	aU = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[255]))) = aU
	if aU == 0 {
		b = t
		c = v
		goto a
	}
	cV = m.G1
	aV = m.Env.PyLong_FromLong(m, int32(307))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[256]))) = aV
	if aV == 0 {
		b = t
		c = v
		goto a
	}
	cW = m.G1
	aW = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[257]))) = aW
	if aW == 0 {
		b = t
		c = v
		goto a
	}
	cX = m.G1
	aX = m.Env.PyLong_FromLong(m, int32(443))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[258]))) = aX
	if aX == 0 {
		b = t
		c = v
		goto a
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto c
	}
	cZ = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	aY = 1
	H = m.Env.PyTuple_Pack(m, aY, e)
	a = m.M
	if H == 0 {
		goto P
	}
	aZ = m.G1
	a0 = Fn6831(m, 0, aZ+753392, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[259]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		ah = a0
		goto Q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[259])))
	ah = c1
Q:
	if ah != 0 {
		a3 = ah
		goto k
	}
P:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto S
	}
	b = aY
	c = 1
	goto a
M:
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(cP+893652+P+112))) = R
	aN = ae + aL
	aO = af + 1
	if aO != 69 {
		P = P + 4
		ae = aN
		af = aO
		goto L
	}
	goto N
c:
	cv = 1
	b = cv
	c = cv
	goto a
k:
	a4 = m.G1
	a5 = 0
	a6 = Fn6831(m, a3, a4+753480, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[260]))) = a6
	if a6 == a5 {
		goto T
	}
	a7 = m.G1
	a8 = 0
	a9 = Fn6831(m, a8, a7+753500, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[261]))) = a9
	if a9 != 0 {
		goto U
	}
T:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		goto c
	}
U:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 != 0 {
		goto c
	}
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 != 0 {
		goto c
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[262])))
	if c9 == 0 {
		goto V
	}
	ai = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[246])))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[263])))
	dc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[264])))
	dd = m.Env.PyObject_SetAttr(m, da, db, dc)
	a = m.M
	if dd < 0 {
		goto c
	}
V:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto c
	}
	de = m.G1
	df = m.Env.PyDict_GetItemString(m, aj, de+9860)
	a = m.M
	if df != 0 {
		goto W
	}
	ba = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[246])))
	dh = m.Env.PyDict_SetItemString(m, aj, ba+9860, dg)
	a = m.M
	if dh < 0 {
		goto c
	}
W:
	q = m.G1
	ak = m.G11
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[265]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[266]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[267]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268]))) = q + 894024
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[269]))) = q + 893940
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[270]))) = q + 893928
	di = Fn6832(m)
	a = m.M
	if di < 0 {
		goto c
	}
	dj = Fn6833(m)
	a = m.M
	if dj < 0 {
		goto c
	}
	dk = Fn6834(m)
	a = m.M
	if dk < 0 {
		goto c
	}
	dl = Fn6835(m)
	a = m.M
	if dl < 0 {
		goto c
	}
	bb = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dm
	bc = 1
	dn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[272])))
	w = Fn6836(m, dn, e+48, bc)
	a = m.M
	if w != 0 {
		goto X
	}
	b = bc
	c = 1
	goto a
S:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[259])))
	a3 = c4
	goto k
X:
	bd = 1
	do = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[271])))
	z = Fn6837(m, w, be)
	a = m.M
	if z == 0 {
		o = bd
		p = w
		goto d
	}
	bf = 0
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[247])))
	dr = m.Env.PyDict_SetItem(m, dq, be, z)
	a = m.M
	if dr < bf {
		f = z
		g = bd
		i = w
		h = bf
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	al = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dt
	bk = 2
	am = 1
	du = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[275])))
	n = Fn6836(m, du, e+48, bk)
	a = m.M
	if n == 0 {
		b = am
		c = bk
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[274])))
	S = 2
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[273])))
	A = Fn6837(m, n, bn)
	a = m.M
	if A == 0 {
		o = S
		p = n
		goto d
	}
	bo = 0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[247])))
	dx = m.Env.PyDict_SetItem(m, dw, bn, A)
	a = m.M
	if dx < bo {
		f = A
		g = S
		i = n
		h = bo
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = Fn6837(m, n, bm)
	a = m.M
	if B == 0 {
		o = S
		p = n
		goto d
	}
	br = 0
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[247])))
	dA = m.Env.PyDict_SetItem(m, dz, bm, B)
	a = m.M
	if dA < br {
		f = B
		g = S
		i = n
		h = br
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	T = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dC
	eN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = eN
	dD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[279])))
	j = Fn6836(m, dD, e+48, 4)
	a = m.M
	if j != 0 {
		goto Y
	}
	b = am
	c = 3
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if f == 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	V = 1
	if h == 0 {
		b = V
		c = g
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		b = V
		c = g
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		b = V
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = V
	c = g
	goto a
r:
	f = 0
	g = cm
	i = cn
	h = co
	goto b
d:
	cm = o
	cn = p
	co = 0
	goto r
Y:
	U = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[280])))
	bx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[278])))
	by = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[277])))
	u = 3
	bz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[276])))
	C = Fn6837(m, j, bz)
	a = m.M
	if C == 0 {
		o = u
		p = j
		goto d
	}
	bA = 0
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[247])))
	dG = m.Env.PyDict_SetItem(m, dF, bz, C)
	a = m.M
	if dG < bA {
		f = C
		g = u
		i = j
		h = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = Fn6837(m, j, by)
	a = m.M
	if D == 0 {
		o = u
		p = j
		goto d
	}
	bD = 0
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[247])))
	dJ = m.Env.PyDict_SetItem(m, dI, by, D)
	a = m.M
	if dJ < bD {
		f = D
		g = u
		i = j
		h = bD
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = Fn6837(m, j, bx)
	a = m.M
	if E == 0 {
		o = u
		p = j
		goto d
	}
	bG = 0
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[247])))
	dM = m.Env.PyDict_SetItem(m, dL, bx, E)
	a = m.M
	if dM < bG {
		f = E
		g = u
		i = j
		h = bG
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	F = Fn6837(m, j, bw)
	a = m.M
	if F == 0 {
		o = u
		p = j
		goto d
	}
	bJ = 0
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[247])))
	dP = m.Env.PyDict_SetItem(m, dO, bw, F)
	a = m.M
	if dP < bJ {
		f = F
		g = u
		i = j
		h = bJ
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bO = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[281])))
	dR = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[282])))
	d = Fn6838(m, dQ, dR)
	a = m.M
	if d == 0 {
		b = am
		c = 6
		goto a
	}
	I = 7
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		o = I
		p = d
		goto d
	}
	bP = 0
	bQ = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[283])))
	dT = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[276])))
	dU = m.Env.PyDict_SetItem(m, l, dS, dT)
	a = m.M
	if dU < bP {
		f = l
		g = I
		i = d
		h = bP
		goto b
	}
	bR = 0
	bS = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[284])))
	dW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[285])))
	dX = m.Env.PyDict_SetItem(m, l, dV, dW)
	a = m.M
	if dX < bR {
		f = l
		g = I
		i = d
		h = bR
		goto b
	}
	an = 0
	J = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[286])))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[282])))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[247])))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287])))
	r = Fn6839(m, J+753360, an, dY, dZ, d0, d1)
	a = m.M
	if r == an {
		f = l
		g = I
		i = d
		h = an
		goto b
	}
	d2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	if K == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G11
	d5 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[288])))
	if d3 != d4 {
		goto Z
	}
	d6 = m.Env.PyDict_SetItem(m, d, bT, r)
	a = m.M
	bU = d6
aa:
	bV = 0
	if bV <= bU {
		goto ab
	}
	f = bV
	g = I
	i = d
	h = r
	goto b
Z:
	d7 = m.Env.PyObject_SetItem(m, d, bT, r)
	a = m.M
	bU = d7
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	x = 10
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		o = x
		p = d
		goto d
	}
	bY = 0
	bZ = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[289])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[278])))
	ea = m.Env.PyDict_SetItem(m, k, d8, d9)
	a = m.M
	if ea < bY {
		f = bY
		g = x
		i = d
		h = k
		goto b
	}
	b0 = 0
	b1 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[290])))
	ec = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[277])))
	ed = m.Env.PyDict_SetItem(m, k, eb, ec)
	a = m.M
	if ed < b0 {
		f = b0
		g = x
		i = d
		h = k
		goto b
	}
	b2 = 0
	b3 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[291])))
	ef = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[280])))
	eg = m.Env.PyDict_SetItem(m, k, ee, ef)
	a = m.M
	if eg < b2 {
		f = b2
		g = x
		i = d
		h = k
		goto b
	}
	ao = 0
	b4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[284])))
	ei = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[285])))
	ej = m.Env.PyDict_SetItem(m, k, eh, ei)
	a = m.M
	if ej < ao {
		f = ao
		g = x
		i = d
		h = k
		goto b
	}
	L = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[292])))
	el = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[282])))
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[247])))
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[293])))
	s = Fn6839(m, L+753376, 8, ek, el, em, en)
	a = m.M
	if s == 0 {
		f = ao
		g = x
		i = d
		h = k
		goto b
	}
	eo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = k
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	if N == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = m.G11
	er = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[294])))
	if ep != eq {
		goto ac
	}
	es = m.Env.PyDict_SetItem(m, d, b5, s)
	a = m.M
	b6 = es
ad:
	b7 = 0
	if b7 <= b6 {
		goto ae
	}
	f = s
	g = x
	i = d
	h = b7
	goto b
ac:
	et = m.Env.PyObject_SetItem(m, d, b5, s)
	a = m.M
	b6 = et
	goto ad
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	ca = 6
	cb = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[281])))
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[250])))
	y = Fn6840(m, eu, ev, d)
	a = m.M
	if y == 0 {
		o = ca
		p = d
		goto d
	}
	ew = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cc = 0
	cd = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[247])))
	ey = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[281])))
	ez = m.Env.PyDict_SetItem(m, ex, ey, y)
	a = m.M
	if ez < cc {
		f = y
		g = ca
		i = d
		h = cc
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto A
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		goto c
	}
	ci = 0
	cj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[247])))
	eB = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[295])))
	eC = m.Env.PyDict_SetItem(m, eA, eB, G)
	a = m.M
	if !(ci <= eC) {
		cm = 1
		cn = G
		co = ci
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
F:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH != 0 {
		goto e
	}
	eI = m.G1
	eJ = m.G3
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	m.Env.PyErr_SetString(m, eK, eI+9855)
	a = m.M
	goto e
H:
	cA = 0
	goto I
}
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[298])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 52384
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	c1 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ad
	}
	a4 = E + 4790
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 4 {
		goto af
	}
	a5 = 5
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, E+99579, b)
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
	Fn8095(m, cQ+52350, 181, cQ+1770)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 52384
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 20997
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ae+99579, b+32)
	a = m.M
	goto k
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[300])))
	aA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[301])))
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
	dd = m.G23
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
	bf = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[302])))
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
	Fn8095(m, bq+52350, 188, bq+1770)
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
	cU = Fn8202(m, l3, l1+l2<<2, b+64, b+96, l2, am, cT+52384)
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
	S = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[299])))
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
	U = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[299])))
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
	a4 = E + 5543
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
	Fn8095(m, cr+52350, P, cr+1770)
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
	Fn8095(m, cq+52350, X, cq+1770)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[304])))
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
	Fn8095(m, b6+52350, 188, b6+1770)
	a = m.M
	i = 0
	goto c
ah:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aH
	}
	c9 = m.G18
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, a9, da)
	a = m.M
	if db == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	ba = Fn8098(m, aA)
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
	bg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[302])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[300])))
	aC = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[303])))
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
	dm = m.G23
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
	t = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[305])))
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
	Fn8095(m, b0+52350, V, b0+1770)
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
	di = m.G18
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bt, dj)
	a = m.M
	if dk == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bu = Fn8098(m, aC)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[304])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[306])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[300])))
	aF = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[307])))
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
	dA = m.G18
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
	bW = Fn8098(m, aF)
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
	dI = m.G23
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
	ch = Fn8101(m, L, cf, cg)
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
func Fn9571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cw, b, cx, H, ay, aa, az, ab, cy, cz, ac, cA, cB, cC, I int32
	var cD, cE, cF, ad, aA, ae, aB, cG, af, cH, A, aC, J, cI, cJ, cK int32
	var aD, cL, cM, cN, ag, B, cO, aE, aF, n, cP, aG, aH, aI, c, aJ int32
	var cQ, aK, aL, o, ah, aM, aN, ai, cR, i, aj, cS, K, ak, aO, aP int32
	var aQ, aR, aS, C, aT, aU, aV, cT, L, aW, aX, aY, aZ, N, a0, a1 int32
	var al, a2, a3, O, cU, am, p, cV, a4, an, a5, ao, a6, cW, q, d int32
	var e, a7, cX, ap, cY, D, a8, a9, cZ, c0, c1, aq, j, ba, c2, ar int32
	var c3, E, bb, bc, c4, c5, c6, as, k, c7, c8, t, F, bd, be, at int32
	var au, bf, bg, l, r, P, Q, bh, u, bi, bj, bk, bl, bm, c9, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, da, by, db, bz, dc, dd int32
	var de, bA, df, dg, dh, di, v, bB, bC, bD, bE, dj, dk, av, bF, bG int32
	var dl, dm, bH, bI, R, bJ, bK, S, bL, bM, bN, h, w, x, y, dn int32
	var bO, do, dp, dq, bP, dr, ds, dt, du, f, bQ, bR, bS, bT, dv, dw int32
	var dx, dy, dz, aw, bU, bV, dA, T, s, bW, U, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, V, ca, cb, cc, cd, ce, cf, cg int32
	var g, W, ch, ci, cj, ck, X, cl, cm, cn, co, cp, cq, z, Y, cr int32
	var cs, Z, ct, cu, cv, G int32
	var dB int64
	_, _ = cF, cK
	ax = 0
	cw = m.G0
	b = cw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cx = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == ax {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto D
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 48627
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 100125
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, J+99579, b)
	a = m.M
b:
	cv = m.G1
	Fn9343(m, cv+48610, 1225, cv+2269)
	a = m.M
	G = 0
f:
	m.G0 = b + 80
	return G
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cu
	if cu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		G = z
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		G = z
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		G = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	G = z
	goto f
c:
	co = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < cp {
		z = co
		goto h
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp + 1
	z = cq
	goto h
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	cn = m.G1
	Fn9343(m, cn+48610, 1227, cn+2269)
	a = m.M
	z = 0
	goto h
F:
	cO = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[309])))
	n = m.Env.X_PyType_Lookup(m, aE, aF)
	a = m.M
	if n == 0 {
		goto ac
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cP)+136))
	if aG != 0 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		c = n
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aH + 1
	c = n
G:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	cQ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[310])))
	o = m.Env.X_PyType_Lookup(m, aK, aL)
	a = m.M
	if o == aJ {
		goto ae
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ah)+136))
	if aM != 0 {
		goto af
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		i = o
		aj = ah
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + 1
	i = o
	aj = ah
H:
	cS = m.G23
	if aj == cS {
		goto ag
	}
	aS = 0
	C = i
	aT = b + 60
	aU = -2147483648
ah:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	cT = Fn9355(m, C, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == aV {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(O)+92))
	am = cU
ai:
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if p == 0 {
		goto aj
	}
	cV = m.G5
	if p != cV {
		goto ak
	}
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a4 != 0 {
		am = a4
		goto ai
	}
	an = 0
	q = an
	d = an
	e = an
al:
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[311])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[312])))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ap, cY)
	a = m.M
	if D == 0 {
		goto am
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	j = D
ao:
	ba = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[311])))
	ar = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[313])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c2, ar, c3)
	a = m.M
	if E == 0 {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	k = E
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = m.G23
	if c7 == c8 {
		goto as
	}
	l = 0
	r = k
	P = b + 60
	Q = -2147483648
l:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	u = Fn9355(m, r, P, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if l == bh {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	if u == bm {
		goto g
	}
	c9 = m.Env.PyObject_DelItem(m, j, u)
	a = m.M
	if c9 < 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	if e == br {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	da = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[314])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(db)+64))
	if bz != 0 {
		goto at
	}
	dc = m.Env.PyObject_Call(m, c, by, int32(0))
	a = m.M
	v = dc
O:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if v == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto c
	}
	cg = v
au:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto c
av:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aw
	}
	cL = m.G18
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aD, cM)
	a = m.M
	if cN == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	ag = Fn9362(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag == 0 {
		goto d
	}
	B = ag
	goto F
r:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	aB = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[311])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[315])))
	cH = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cG, af, cH)
	a = m.M
	if A == ae {
		goto av
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	B = A
	goto F
D:
	if l2 != 1 {
		goto ab
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	goto r
Z:
	ac = 0
	cA = m.G1
	cB = Fn9435(m, l3, ay, b+56, ac, b+52, l2, H, cA+48627, ac)
	a = m.M
	if cB < ac {
		goto E
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cC != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 48627
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 100125
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, I+99579, b+32)
	a = m.M
	goto b
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = 0
	cy = m.G1
	cz = Fn9435(m, l3, ay, b+56, ab, b+52, l2, H, cy+48627, ab)
	a = m.M
	if ab <= cz {
		goto r
	}
	goto E
a:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if g == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	bN = m.G1
	Fn9343(m, bN+48610, 1228, bN+2269)
	a = m.M
	Fn9344(m, O, b+72, b+76, b+68)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if y == 0 {
		s = h
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dn)+64))
	if bO != 0 {
		goto aA
	}
	do = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	f = do
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if f == 0 {
		s = h
		goto v
	}
	dv = m.G9
	if f == dv {
		goto T
	}
	dw = m.G10
	if f == dw {
		goto T
	}
	dx = m.G5
	if f != dx {
		goto aB
	}
T:
	dy = m.G9
	aw = base.B2i32(f == dy)
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	if aw < 0 {
		s = h
		goto v
	}
	if aw != 0 {
		goto aD
	}
	dA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, dA, h, w, x)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	s = T
v:
	bW = *(*int32)(unsafe.Add(a, uint32(O)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = q
	if U == 0 {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if d == 0 {
		g = s
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		g = s
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		g = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = s
	goto a
g:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
q:
	g = 0
	goto a
ac:
	dl = m.G4
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	m.Env.PyErr_SetObject(m, dm, aF)
	a = m.M
	goto q
ad:
	aI = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, n, B, aE)
	a = m.M
	if aI == 0 {
		goto q
	}
	c = aI
	goto G
k:
	av = 0
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		g = av
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		g = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = av
	goto a
ae:
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetObject(m, dk, aL)
	a = m.M
	goto k
af:
	ai = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, o, B, aK)
	a = m.M
	if ai == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i = ai
	aj = cR
	goto H
ag:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aO + 1
aE:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
aF:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto V
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	aS = K
	C = ak
	aT = b + 56
	aU = 1
	goto ah
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
aG:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a6 + 1
aH:
	cW = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	d = cW
	e = ao
	goto al
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aI
	}
	cZ = m.G18
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a9, c0)
	a = m.M
	if c1 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	aq = Fn9362(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	if aq == 0 {
		goto e
	}
	j = aq
	goto ao
ap:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto W
	}
	c4 = m.G18
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bc, c5)
	a = m.M
	if c6 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
W:
	as = Fn9362(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if as == 0 {
		goto g
	}
	k = as
	goto ar
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
as:
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
aK:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	at = 1
	au = b + 56
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		l = F
		r = t
		P = au
		Q = at
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		l = F
		r = t
		P = au
		Q = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = F
	r = t
	P = au
	Q = at
	goto l
at:
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+10430)
	a = m.M
	if de != 0 {
		goto X
	}
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bA != 0 {
		v = bA
		goto O
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		goto X
	}
	dg = m.G1
	dh = m.G19
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+41256)
	a = m.M
X:
	v = 0
	goto O
aD:
	if h == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = q
	if V == 0 {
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
	if d == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto c
	}
	cg = d
	goto au
aA:
	dp = m.G1
	dq = m.Env.Py_EnterRecursiveCall(m, dp+10430)
	a = m.M
	if dq != 0 {
		goto Y
	}
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bP != 0 {
		f = bP
		goto Q
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr != 0 {
		goto Y
	}
	ds = m.G1
	dt = m.G19
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+41256)
	a = m.M
Y:
	f = 0
	goto Q
aB:
	dz = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	aw = dz
	goto aC
}
func Fn9841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ep = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[316])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 14220
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 100125
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, aa+99579, c)
	a = m.M
c:
	aE = m.G1
	Fn9711(m, aE+14171, 333, aE+1923)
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
	Fn9711(m, cx+14171, d, cx+1923)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = eo
	O = 0
	goto f
j:
	cP = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[319])))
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
	cM = m.G18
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
	cH = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[317])))
	af = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[318])))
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
	cD = Fn9813(m, l3, l1+l2<<2, c+56, c+52, l2, ad, cC+14220)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y + 14220
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y + 100125
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Y+99579, c+32)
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
	aD = Fn9714(m, af)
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
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[317])))
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[318])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[320])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[324])))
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
	cY = m.G18
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, aP, cZ)
	a = m.M
	if c0 != 0 {
		goto am
	}
	d = 339
	goto a
u:
	aQ = Fn9714(m, ag)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[321])))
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[325])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[317])))
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[318])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[324])))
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
	da = m.G18
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a1, db)
	a = m.M
	if dc != 0 {
		goto au
	}
	d = 341
	goto a
x:
	a2 = Fn9714(m, ah)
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
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[317])))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[318])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[322])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[324])))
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[325])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[326])))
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
	dv = m.G18
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx != 0 {
		goto aB
	}
	d = 343
	goto a
B:
	bg = Fn9714(m, ak)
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
	dL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[317])))
	an = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[318])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[323])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[327])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[328])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[329])))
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
	dN = m.G18
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bs, dO)
	a = m.M
	if dP == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bt = Fn9714(m, an)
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
	by = Fn9842(m, b, y)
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
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[317])))
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[318])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[330])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[331])))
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
	dW = m.G18
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bD, dX)
	a = m.M
	if dY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bE = Fn9714(m, ap)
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
	bJ = Fn9842(m, b, A)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[317])))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[318])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[332])))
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
	d5 = m.G18
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bO, d6)
	a = m.M
	if d7 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bP = Fn9714(m, ar)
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
	bV = Fn9842(m, b, B)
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[318])))
	v = Fn9701(m, ed)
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[333])))
	ca = Fn9701(m, ej)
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[334])))
	w = Fn9701(m, el)
	a = m.M
	if w == 0 {
		d = cb
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(w)+4))
	en = m.G23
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
	ac = Fn9706(m, W, cg, ch)
	a = m.M
	Fn9688(m, au)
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
func Fn10811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, b, c, aq, ar, as, a4, at, a5, a6, dm, dn, a7, do, a8, dp int32
	var Q, a9, au, av, ba, dq, bb, dr, t, ds, bc, bd, be, dt, du, dv int32
	var R, bf, bg, S, bh, bi, bj, bk, bl, bm, e, h, bn, bo, dw, bp int32
	var dx, bq, dy, dz, l, br, bs, T, dA, dB, dC, U, dD, aw, ax, bt int32
	var bu, bv, dE, bw, dF, dG, dH, dI, d, bx, dJ, dK, by, dL, dM, bz int32
	var bA, ay, o, bB, bC, dN, dO, az, aA, bD, bE, dP, n, u, bF, bG int32
	var aB, p, bH, v, i, j, dQ, dR, V, bI, bJ, aC, bK, bL, aD, bM int32
	var dS, aE, dT, G, bN, bO, dU, dV, dW, bP, f, dX, bQ, dY, bR, dZ int32
	var d0, w, bS, d1, d2, W, aF, bT, bU, bV, bW, bX, x, H, bY, bZ int32
	var y, b0, b1, b2, b3, b4, b5, b6, d3, b7, b8, b9, ca, I, J, K int32
	var cb, cc, cd, d4, z, A, d5, aG, ce, d6, k, aH, cf, d7, q, cg int32
	var ch, ci, cj, ck, cl, cm, d8, aI, d9, L, cn, co, ea, eb, ec, cp int32
	var g, ed, cq, ee, cr, ef, eg, X, aJ, eh, ei, Y, aK, cs, ct, cu int32
	var cv, N, cw, cx, cy, cz, B, Z, cA, cB, aL, cC, cD, cE, cF, cG int32
	var ej, cH, cI, ek, el, cJ, cK, em, en, eo, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, aa, ab, ac, ad, ae, aM, aN, aO, O, aP, aQ, aR, aS, aT int32
	var aU, cT, cU, cV, cW, cX, aV, aW, aX, aY, aZ, a0, a1, af, cY, cZ int32
	var ag, C, ah, ai, a2, D, aj, c0, c1, c2, c3, c4, c5, c6, a3, ak int32
	var al, am, an, c7, c8, r, E, F, s, c9, da, db, dc, dd, de, ao int32
	var df, dg, ap, dh, di, dj, dk, P int32
	_, _, _ = ds, dv, dH
	dl = m.G0
	b = dl - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aa
	}
	P = 0
c:
	m.G0 = b + 96
	return P
aa:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	if l3 == aq {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar <= -1 {
		goto a
	}
	if ar == 0 {
		goto z
	}
	switch l2 + -1 {
	case 0:
		goto A
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49287
	ds = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	bc = t + 4790
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto af
	}
	bd = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto ah
	}
	be = t + 20997
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, t+99579, b)
	a = m.M
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bl = m.G1
	Fn10624(m, bl+49170, 235, bl+2289)
	a = m.M
	P = 0
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
aj:
	dw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[335])))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bq == 0 {
		goto ak
	}
	dy = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	l = dy
al:
	if l != 0 {
		goto am
	}
	cV = e
	cW = 236
	cX = 0
an:
	aV = 0
	aW = aV
	aX = aV
	aY = cV
	aZ = aV
	a0 = cW
	a1 = cX
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cZ
	if cZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = aZ
	C = aX
	ah = aY
	ai = aW
	a2 = a0
	D = a1
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto i
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c2 {
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c3
	if c3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	c6 = m.G1
	Fn10624(m, c6+49170, a2, c6+2289)
	a = m.M
	a3 = 0
	if l == a3 {
		r = ag
		E = a3
		F = ah
		s = ai
		goto l
	}
	ak = ag
	al = a3
	am = ah
	an = ai
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		r = ak
		E = al
		F = am
		s = an
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		r = ak
		E = al
		F = am
		s = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = ak
	E = al
	F = am
	s = an
l:
	if s == 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto E
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ap == 0 {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dh {
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = di
	if di != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= dj {
		P = E
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		P = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = E
	goto c
d:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	e = bm
	goto g
ap:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bf {
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bg
	if bg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
z:
	switch l2 + -1 {
	case 0:
		au = aq
		goto F
	case 1:
		goto aq
	default:
		goto ac
	}
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a5 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	a6 = 0
	dm = m.G1
	dn = Fn10751(m, l3, l1+l2<<2, b+48, c, b+40, a6, ar, dm+49287, 1)
	a = m.M
	if dn < a6 {
		goto ap
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7 != 0 {
		e = a7
		goto g
	}
	do = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a8 {
		goto d
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a8 + 1
	goto d
ab:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	goto A
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	if au != 0 {
		e = au
		goto g
	}
	dq = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bb {
		goto d
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = bb + 1
	goto d
aq:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	au = Q
	goto F
ad:
	bc = t + 5543
	goto ae
af:
	bd = 1
	goto ag
ah:
	be = t + 100125
	goto ai
ak:
	dz = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	l = dz
	goto al
am:
	br = 0
	bs = m.G5
	if e == bs {
		I = br
		J = br
		K = bs
		goto e
	}
	T = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[336])))
	dC = m.Env.PyObject_HasAttrWithError(m, e, dB)
	a = m.M
	switch dC + 1 {
	case 0:
		aW = T
		aX = T
		aY = e
		aZ = T
		a0 = 238
		a1 = T
		goto C
	case 1:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = e
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G11
	dK = m.G1
	if bx == dJ {
		goto ax
	}
	by = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[336])))
	dL = m.G33
	if bx != dL {
		goto ay
	}
ax:
	dM = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dM
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		n = d
		u = 1
		goto b
	}
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + bA
	n = d
	u = bA
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n != 0 {
		p = n
		bH = u
		goto G
	}
	bF = 240
	bG = 0
az:
	aB = 0
	ag = aB
	C = aB
	ah = d
	ai = aB
	a2 = bF
	D = bG
	goto D
q:
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	aW = aP
	aX = aQ
	aY = aU
	aZ = aR
	a0 = aS
	a1 = aT
	goto C
r:
	O = p
	aP = V
	aQ = aM
	aR = aC
	aS = aN
	aT = aO
	aU = d
	goto q
I:
	aM = v
	aN = 241
	aO = 0
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cb = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
aA:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	d4 = m.Env.PyDict_Size(m, c)
	a = m.M
	if cb != d4 {
		cJ = I
		cK = J
		goto J
	}
	z = I
	A = J
aB:
	d5 = m.Env.PyDict_Next(m, c, b+80, b+48, b+92)
	a = m.M
	if d5 == 0 {
		goto aC
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ce {
		k = aG
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = d6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cf {
		q = aH
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = d7
aE:
	if z == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	if A == ci {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[337])))
	aI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[338])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aI, d9)
	a = m.M
	if L == cl {
		goto aF
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		g = L
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cn + 1
	g = L
K:
	ed = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[339])))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cr == 0 {
		goto aG
	}
	ef = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, h, cq)
	a = m.M
	X = ef
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	aJ = 243
	if X != 0 {
		goto aI
	}
	aa = k
	ab = g
	ac = q
	ad = aJ
	ae = 0
u:
	O = c
	aP = aa
	aQ = ab
	aR = ac
	aS = ad
	aT = ae
	aU = K
	goto q
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	dD = m.G11
	aw = Fn10622(m, dD, b+52, -2147483647, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	if aw == 0 {
		ax = 0
		ag = ax
		C = ax
		ah = e
		ai = ax
		a2 = 239
		D = U
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	dE = m.G5
	if aw != dE {
		d = aw
		goto aw
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 15672
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, bw+99830, b+32)
	a = m.M
	dI = m.G5
	cV = dI
	cW = 240
	cX = bv
	goto an
G:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	i = v
	j = v
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dR = Fn10790(m, p, dQ, b+84, b+88, b+76, bH)
	a = m.M
	switch dR + 1 {
	case 0:
		O = p
		aP = i
		aQ = v
		aR = j
		aS = 240
		aT = 0
		aU = d
		goto q
	case 1:
		goto aK
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	bM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[337])))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[338])))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aE, dT)
	a = m.M
	if G == aD {
		goto aL
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		f = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	f = G
M:
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[339])))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bR == 0 {
		goto aM
	}
	dZ = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, h, bQ)
	a = m.M
	w = dZ
aN:
	bS = 241
	if w == 0 {
		aM = v
		aN = bS
		aO = f
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G23
	if d1 == d2 {
		goto aO
	}
	bX = -2147483645
	x = 0
	H = f
	bY = b + 48 | 4
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	bZ = 0
	y = Fn10622(m, H, bY, bX, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if x == bZ {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto O
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	b6 = 0
	if y == b6 {
		goto aQ
	}
	d3 = m.Env.PyObject_SetItem(m, l, V, y)
	a = m.M
	if 0 <= d3 {
		goto aR
	}
aQ:
	aM = 0
	aN = bS
	aO = b6
	goto r
P:
	p = o
	bH = 0
	goto G
ay:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	if by == ay {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	o = m.Env.PyObject_VectorcallMethod(m, by, b+48, int32(-2147483647), int32(0))
	a = m.M
	if o != 0 {
		goto aT
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bF = 240
	bG = bB
	goto az
aS:
	dP = m.Env.PyObject_GetIter(m, d)
	a = m.M
	n = dP
	u = ay
	goto b
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dN = m.G32
	if bC == dN {
		goto P
	}
	dO = m.G31
	if bC == dO {
		goto P
	}
	az = m.Env.PyObject_GetIter(m, o)
	a = m.M
	aA = 0
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		n = az
		u = aA
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		n = az
		u = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = az
	u = aA
	goto b
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		I = i
		J = j
		K = d
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		I = i
		J = j
		K = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = i
	J = j
	K = d
	goto e
aL:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aU
	}
	dU = m.G18
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bO, dV)
	a = m.M
	if dW == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bP = Fn10627(m, aE)
	a = m.M
	if bP == 0 {
		goto I
	}
	f = bP
	goto M
aM:
	d0 = m.Env.PyObject_GetAttr(m, h, bQ)
	a = m.M
	w = d0
	goto aN
aO:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bT + 1
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bX = 4
	x = W
	H = aF
	bY = b + 48
	goto aP
aR:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	i = V
	j = aC
	goto aJ
S:
	cS = 0
	aa = k
	ab = cS
	ac = q
	ad = cR
	ae = cS
	goto u
T:
	cR = 243
	goto S
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto U
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		cQ = cN
		goto aX
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	cQ = cP
aX:
	ak = A
	al = cQ
	am = K
	an = z
	goto ao
J:
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+37622)
	a = m.M
	aa = cJ
	ab = 0
	ac = cK
	ad = 242
	ae = cd
	goto u
V:
	cJ = k
	cK = q
	goto J
aF:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto aY
	}
	ea = m.G18
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, co, eb)
	a = m.M
	if ec == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cp = Fn10627(m, aI)
	a = m.M
	if cp == 0 {
		goto T
	}
	g = cp
	goto K
aG:
	eg = m.Env.PyObject_GetAttr(m, h, cq)
	a = m.M
	X = eg
	goto aH
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ei = m.G23
	if eh == ei {
		goto aZ
	}
	N = g
	cw = -2147483645
	cx = 0
	cy = b + 48 | 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	cz = 0
	B = Fn10622(m, N, cy, cw, cz)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == cz {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if B == 0 {
		cR = aJ
		goto S
	}
	cG = 0
	ej = m.Env.PyObject_SetItem(m, l, k, B)
	a = m.M
	if cG <= ej {
		goto a1
	}
	aa = k
	ab = cG
	ac = q
	ad = aJ
	ae = B
	goto u
aZ:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ct {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ct + 1
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	N = aK
	cw = 4
	cx = Y
	cy = b + 48
	goto a0
a1:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+84))
	el = m.Env.PyDict_Size(m, c)
	a = m.M
	if ek == el {
		z = k
		A = q
		goto aB
	}
	goto V
	goto V
}
func Fn10844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn10624(m, cD+74475, 470, cD+2289)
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
	cG = Fn10751(m, l3, l1+l2<<2, b+52, e, b+40, au, Z, cF+76841, 1)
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
	az = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[340])))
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
	Fn10624(m, ck+74475, f, ck+2289)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 20997
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, Q+99579, b)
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
	cR = m.G9
	if k == cR {
		goto u
	}
	cS = m.G10
	if k == cS {
		goto u
	}
	cT = m.G5
	if k != cT {
		goto ah
	}
u:
	cU = m.G9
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[343])))
	j = Fn10611(m, cW, ae, ae)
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
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[341])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[344])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[345])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[337])))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[346])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[340])))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if a3 == 0 {
		goto ar
	}
	da = m.G9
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
	c5 = m.G18
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a0, c6)
	a = m.M
	if c7 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a1 = Fn10627(m, af)
	a = m.M
	if a1 == 0 {
		goto y
	}
	n = a1
	goto D
ar:
	dc = m.G9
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
	dg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[337])))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[342])))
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
	dm = m.G23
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
	s = Fn10622(m, J, bj, bk, bl)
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
	bq = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[347])))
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
	di = m.G18
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bd, dj)
	a = m.M
	if dk == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	be = Fn10627(m, ah)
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
	bv = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[348])))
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
	by = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[349])))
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
	dz = m.G9
	if e == dz {
		goto J
	}
	dA = m.G10
	if e == dA {
		goto J
	}
	dB = m.G5
	if e != dB {
		goto aK
	}
J:
	dC = m.G9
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
	bG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[350])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[343])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dI)+76))
	if bM == 0 {
		goto aQ
	}
	dJ = m.G9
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
	dL = m.G9
	dM = m.Env.PyObject_SetAttr(m, c, bL, dL)
	a = m.M
	bN = dM
	goto aR
aS:
	dN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[351])))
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
	Fn10845(m)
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
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+25645, b+32)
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
	bU = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[352])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[353])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[346])))
	r = Fn10613(m, d1)
	a = m.M
	if r == 0 {
		f = 485
		g = c
		h = i
		goto a
	}
	d2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[354])))
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if b4 == 0 {
		goto a5
	}
	d4 = m.G9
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
	d6 = m.G9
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
func Fn10853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	en = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[355])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 7888
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 100125
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, X+99579, b+64)
	a = m.M
a:
	dh = m.G1
	Fn10624(m, dh+7871, 536, dh+2289)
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
	Fn10624(m, dc+7871, Q, dc+2289)
	a = m.M
	R = W
	S = P
	goto C
ad:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	ds = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[353])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 15672
	dx = m.G4
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, bh+99830, b)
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
	dl = Fn10751(m, l3, l1+l2<<2, b+120, aF, b+116, l2, aD, dk+7888, aF)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U + 7888
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 100125
	dm = m.G15
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, U+99579, b+96)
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
	dA = m.G11
	dB = m.G1
	if bi == dA {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[336])))
	dC = m.G33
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
	dG = Fn10790(m, l, bs, b+140, b+132, b+136, br)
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
	bA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[343])))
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
	dL = m.G9
	if i == dL {
		goto J
	}
	dM = m.G10
	if i == dM {
		goto J
	}
	dN = m.G5
	if i != dN {
		goto au
	}
J:
	dO = m.G9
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
	dD = m.G32
	if bo == dD {
		goto L
	}
	dE = m.G31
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
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[356])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[347])))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[337])))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[357])))
	E = Fn10618(m, I+817888, aN, dS, aN, dT, dU, dV)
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
	o = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[358])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[359])))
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
	d1 = m.G32
	if cb == d1 {
		goto aM
	}
	d2 = m.G31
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
	d5 = m.G26
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, d4+99663, b+16)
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
	cj = 20997
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	d8 = m.G26
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ci+42843, b+32)
	a = m.M
	ag = aR
	goto i
aW:
	cj = 100125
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
	ec = Fn10791(m)
	a = m.M
	if ec != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	cv = m.G1
	if z != 0 {
		goto a1
	}
	cw = 20997
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv + cw
	ed = m.G26
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, cv+42843, b+48)
	a = m.M
a0:
	ah = z
	ai = 0
	aj = 0
	goto w
aZ:
	eg = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eh = Fn10794(m, eg)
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
	cw = 100125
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
func Fn11204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	ea = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[361])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 20997
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, Q+99579, b)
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
	Fn10885(m, cI+48397, 1351, cI+2805)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 20997
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ab+99579, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[362])))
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
	Fn10885(m, bg+48397, q, bg+2805)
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
	cR = Fn11038(m, l3, aA, b+64, b+56, l2, P, cQ+48604)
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
	cM = Fn11038(m, l3, aA, b+64, b+56, l2, P, cL+48604)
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
	Fn10885(m, cu+48397, cr, cu+2805)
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
	Fn10885(m, cq+48397, g, cq+2805)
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
	bh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[363])))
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
	c1 = m.G9
	if h == c1 {
		goto A
	}
	c2 = m.G10
	if h == c2 {
		goto A
	}
	c3 = m.G5
	if h != c3 {
		goto ao
	}
A:
	c4 = m.G9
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	R = 1353
	c7 = m.G26
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	J = Fn10894(m, c8, b+68, -2147483647)
	a = m.M
	if J == aS {
		p = e
		q = R
		goto b
	}
	al = 0
	Fn10935(m, J, al, al, al)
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
	da = m.G36
	if am == da {
		goto C
	}
	if c9&134217728 != 0 {
		goto C
	}
	db = m.G36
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
	a2 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[365])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[366])))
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
	z = Fn11085(m, y, o, 1)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[365])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[367])))
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[368])))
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
	dr = m.G18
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
	bf = Fn10904(m, ao)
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
	dz = m.G23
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
	A = Fn10894(m, L, bn, bo)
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
	bv = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[363])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[369])))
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
	dI = m.G9
	if i == dI {
		goto M
	}
	dJ = m.G10
	if i == dJ {
		goto M
	}
	dK = m.G5
	if i != dK {
		goto aO
	}
M:
	dL = m.G9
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
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[370])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[369])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[371])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[372])))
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
	B = Fn11205(m, r, I)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[372])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[373])))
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
