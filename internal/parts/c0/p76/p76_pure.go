//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p75"
	"unsafe"
)

func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, b, r, cY, V, W, aD, X, aE, Y, aF, Z, aG, aa, aH, ab int32
	var aI, ac, aJ, ad, aK, ae, cZ, c0, aL, c1, aM, c2, aN, g, c3, af int32
	var c4, ag, c5, ah, c6, ai, c7, aj, c8, ak, c9, z, aO, al, am, aP int32
	var an, aQ, ao, aR, ap, aS, aq, aT, ar, aU, as, aV, da, aW, db, aX int32
	var s, dc, aY, aZ, dd, de, df, e, dg, a0, a1, a2, a3, a4, a5, a6 int32
	var c, dh, a7, di, dj, a8, a9, dk, ba, dl, bb, dm, dn, bc, bd, do int32
	var at, dp, t, be, bf, dq, dr, ds, bg, f, dt, bh, du, bi, dv, dw int32
	var h, A, bj, dx, dy, au, av, bk, bl, bm, bn, bo, u, p, bp, aw int32
	var k, bq, br, bs, bt, dz, bu, dA, bv, dB, dC, bw, bx, by, l, dD int32
	var bz, dE, bA, dF, dG, bB, bC, bD, dH, bE, dI, bF, dJ, dK, bG, dL int32
	var bH, dM, bI, dN, dO, bJ, dP, bK, dQ, bL, dR, dS, bM, dT, bN, dU int32
	var bO, dV, dW, bP, dX, bQ, dY, bR, dZ, d0, bS, d1, bT, d2, bU, d3 int32
	var d4, d5, d6, bV, d7, bW, d8, bX, d9, ea, eb, ec, bY, ax, ed, ee int32
	var i, ef, bZ, eg, b0, eh, ei, j, B, b1, ej, ek, ay, az, b2, b3 int32
	var b4, b5, b6, v, aA, b7, b8, n, b9, ca, el, cb, em, cc, en, eo int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, w, x, cn, co, aB, aC int32
	var d, cp, q, C, cq, cr, D, cs, ct, E, cu, cv, F, cw, cx, G int32
	var cy, cz, H, cA, cB, I, cC, cD, J, cE, cF, o, K, ep, eq, er int32
	var L, cG, cH, N, cI, cJ, O, cK, cL, P, cM, cN, Q, cO, cP, R int32
	var cQ, cR, S, cS, cT, T, cU, cV, cW, y int32
	var U, es, et, eu, ev int64
	_, _, _ = dc, df, er
	cX = m.G0
	b = cX - 144
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	r = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cY
	es = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	dc = base.B2i32(l2 < 7)
	if l2 < 7 {
		goto V
	}
	aY = s + 5792
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 7 {
		goto X
	}
	aZ = 8
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, s+98279, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cI {
		goto g
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cJ
	if cJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cL
	if cL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if P == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Q == 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cO {
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cP
	if cP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if R == 0 {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto k
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	if cR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if S == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if T == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	cW = m.G1
	Fn1958(m, cW+79930, 279, cW+1003)
	a = m.M
	y = 0
e:
	m.G0 = b + 144
	return y
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cH
	if cH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24710
	ep = m.G10
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, K+98279, b+32)
	a = m.M
	goto f
b:
	dg = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[5])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if a7 == 0 {
		goto Z
	}
	di = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, a6)
	a = m.M
	a8 = di
aa:
	a9 = 0
	if a9 <= a8 {
		goto ab
	}
	d = 281
a:
	cp = m.G1
	Fn1958(m, cp+79930, d, cp+1003)
	a = m.M
	q = a9
G:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if J == 0 {
		y = q
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		y = q
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cF
	if cF != 0 {
		y = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = q
	goto e
x:
	switch l2 + -7 {
	case 0:
		al = 0
		goto H
	case 1:
		goto ac
	default:
		goto U
	}
y:
	ae = 0
	cZ = m.G1
	c0 = Fn2256(m, l3, l1+l2<<2, b+64, ae, b+112, l2, V, cZ+81865, ae)
	a = m.M
	if c0 < ae {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aL != 0 {
		g = aL
		goto ad
	}
	c1 = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aM {
		goto ae
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aM + 1
ae:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	g = aN
ad:
	if 6 < uint32(l2) {
		e = g
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if c3 != 0 {
		goto af
	}
	o = l2
	goto c
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	goto y
A:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	goto z
B:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto A
C:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto B
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Z
	goto C
E:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	goto D
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	goto E
T:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	goto F
af:
	af = l2 + 1
	if af == 7 {
		e = g
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+112+af<<2)))
	if c4 == 0 {
		o = af
		goto c
	}
	ag = l2 + 2
	if ag == 7 {
		e = g
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+112+ag<<2)))
	if c5 == 0 {
		o = ag
		goto c
	}
	ah = l2 + 3
	if ah == 7 {
		e = g
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+112+ah<<2)))
	if c6 == 0 {
		o = ah
		goto c
	}
	ai = l2 + 4
	if ai == 7 {
		e = g
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b+112+ai<<2)))
	if c7 == 0 {
		o = ai
		goto c
	}
	aj = l2 + 5
	if aj == 7 {
		e = g
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+112+aj<<2)))
	if c8 == 0 {
		o = aj
		goto c
	}
	ak = l2 + 6
	if ak == 7 {
		e = g
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+112+ak<<2)))
	if c9 == 0 {
		o = ak
		goto c
	}
	e = g
	goto b
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	if al != 0 {
		e = al
		goto b
	}
	da = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aW {
		goto av
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aW + 1
av:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	e = aX
	goto b
ac:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	al = z
	goto H
V:
	aY = s + 6863
	goto W
X:
	aZ = 7
	goto Y
Z:
	dj = m.Env.PyObject_SetAttr(m, c, a0, a6)
	a = m.M
	a8 = dj
	goto aa
ab:
	dk = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[6])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bb == 0 {
		goto ax
	}
	dm = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, a5)
	a = m.M
	bc = dm
ay:
	if 0 <= bc {
		goto az
	}
	d = 282
	goto a
ax:
	dn = m.Env.PyObject_SetAttr(m, c, ba, a5)
	a = m.M
	bc = dn
	goto ay
az:
	bd = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7])))
	at = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if t == 0 {
		goto aA
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		f = t
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
	f = t
I:
	dt = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[9])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bi == 0 {
		goto aB
	}
	dv = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, f, bh)
	a = m.M
	h = dv
aC:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aD
	}
	if 1073741823 < A {
		goto J
	}
	bj = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dy = m.G43
	if dx == dy {
		goto aE
	}
	bo = b + 68
	u = h
	p = 0
	bp = -2147483648
aF:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	k = Fn1968(m, u, bo, bp, aw)
	a = m.M
	if p == aw {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if k != 0 {
		goto aG
	}
	d = 285
	goto a
aA:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto L
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bf, dr)
	a = m.M
	if ds != 0 {
		goto aH
	}
	d = 285
	goto a
L:
	bg = Fn1978(m, at)
	a = m.M
	if bg != 0 {
		f = bg
		goto I
	}
	d = 285
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aB:
	dw = m.Env.PyObject_GetAttr(m, f, bh)
	a = m.M
	h = dw
	goto aC
v:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	goto a
w:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		d = w
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		d = w
		goto a
	}
	aB = w
	aC = x
	goto v
aD:
	if A <= 1073741823 {
		goto aI
	}
	d = 285
	goto a
aE:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bk + 1
aJ:
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bl + 1
aK:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bo = b + 64
	u = au
	p = av
	bp = 1
	goto aF
aG:
	dz = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[10])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bv == 0 {
		goto aL
	}
	dB = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, k)
	a = m.M
	bw = dB
aM:
	if 0 <= bw {
		goto aN
	}
	w = 285
	x = k
	goto w
aL:
	dC = m.Env.PyObject_SetAttr(m, c, bu, k)
	a = m.M
	bw = dC
	goto aM
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		d = 286
		goto a
	}
	dD = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[11])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bA == 0 {
		goto aO
	}
	dF = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, l)
	a = m.M
	bB = dF
aP:
	if 0 <= bB {
		goto aQ
	}
	w = 286
	x = l
	goto w
aO:
	dG = m.Env.PyObject_SetAttr(m, c, bz, l)
	a = m.M
	bB = dG
	goto aP
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	dH = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[12])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dI)+76))
	if bF == 0 {
		goto aR
	}
	dJ = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, a4)
	a = m.M
	bG = dJ
aS:
	if 0 <= bG {
		goto aT
	}
	d = 287
	goto a
aR:
	dK = m.Env.PyObject_SetAttr(m, c, bE, a4)
	a = m.M
	bG = dK
	goto aS
aT:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[13])))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+76))
	if bI == 0 {
		goto aU
	}
	dN = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, a2)
	a = m.M
	bJ = dN
aV:
	if 0 <= bJ {
		goto aW
	}
	d = 288
	goto a
aU:
	dO = m.Env.PyObject_SetAttr(m, c, bH, a2)
	a = m.M
	bJ = dO
	goto aV
aW:
	dP = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[14])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bL == 0 {
		goto aX
	}
	dR = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, a3)
	a = m.M
	bM = dR
aY:
	if 0 <= bM {
		goto aZ
	}
	d = 289
	goto a
aX:
	dS = m.Env.PyObject_SetAttr(m, c, bK, a3)
	a = m.M
	bM = dS
	goto aY
aZ:
	dT = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[15])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bO == 0 {
		goto a0
	}
	dV = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, a1)
	a = m.M
	bP = dV
a1:
	if 0 <= bP {
		goto a2
	}
	d = 290
	goto a
a0:
	dW = m.Env.PyObject_SetAttr(m, c, bN, a1)
	a = m.M
	bP = dW
	goto a1
a2:
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[16])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dY)+76))
	if bR == 0 {
		goto a3
	}
	dZ = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, e)
	a = m.M
	bS = dZ
a4:
	if 0 <= bS {
		goto a5
	}
	d = 291
	goto a
a3:
	d0 = m.Env.PyObject_SetAttr(m, c, bQ, e)
	a = m.M
	bS = d0
	goto a4
a5:
	d1 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[17])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if bU == 0 {
		goto a6
	}
	d3 = m.G30
	d4 = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, d3)
	a = m.M
	bV = d4
a7:
	if 0 <= bV {
		goto a8
	}
	d = 292
	goto a
a6:
	d5 = m.G30
	d6 = m.Env.PyObject_SetAttr(m, c, bT, d5)
	a = m.M
	bV = d6
	goto a7
a8:
	d7 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[18])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if bX == 0 {
		goto a9
	}
	d9 = m.G5
	ea = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, d9)
	a = m.M
	bY = ea
ba:
	if 0 <= bY {
		goto bb
	}
	d = 293
	goto a
a9:
	eb = m.G5
	ec = m.Env.PyObject_SetAttr(m, c, bW, eb)
	a = m.M
	bY = ec
	goto ba
bb:
	ax = 294
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[19])))
	i = Fn1962(m, ee)
	a = m.M
	if i == 0 {
		d = ax
		goto a
	}
	ef = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[20])))
	eg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if b0 == 0 {
		goto bc
	}
	eh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, i, bZ)
	a = m.M
	j = eh
bd:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto be
	}
	if 1073741823 < B {
		goto P
	}
	b1 = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G43
	if ej == ek {
		goto bf
	}
	b6 = b + 68
	v = j
	aA = 0
	b7 = -2147483648
bg:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	n = Fn1968(m, v, b6, b7, b8)
	a = m.M
	Fn1910(m, aA)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if n == 0 {
		d = ax
		goto a
	}
	el = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[21])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cc == 0 {
		goto bh
	}
	en = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, n)
	a = m.M
	cd = en
bi:
	if 0 <= cd {
		goto bj
	}
	w = 294
	x = n
	goto w
bc:
	ei = m.Env.PyObject_GetAttr(m, i, bZ)
	a = m.M
	j = ei
	goto bd
be:
	if 1073741823 < B {
		d = ax
		goto a
	}
	cj = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	ck = 294
	if cj == 0 {
		aB = ck
		aC = i
		goto v
	}
	d = ck
	goto a
bf:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b2 + 1
bk:
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3 + 1
bl:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	b6 = b + 64
	v = ay
	aA = az
	b7 = 1
	goto bg
bh:
	eo = m.Env.PyObject_SetAttr(m, c, cb, n)
	a = m.M
	cd = eo
	goto bi
bj:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		q = cg
		goto G
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	q = ci
	goto G
aI:
	cl = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	cm = 285
	if cl != 0 {
		d = cm
		goto a
	}
	aB = cm
	aC = f
	goto v
}
func Fn3588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dt, b, du, aA, aB, a3, dv, dw, A, X, dx, dy, dz, Y, a4 int32
	var c, a5, dA, a6, dB, a7, dC, Z, dD, dE, dF, a8, a9, dG, x, ba int32
	var aa, dH, ab, dI, dJ, dK, bb, G, bc, bd, dL, dM, be, bf, bg, dN int32
	var dO, dP, dQ, bh, dR, dS, bi, j, bj, aC, dT, dU, bk, bl, B, Q int32
	var bm, bn, dV, bo, dW, bp, dX, dY, h, H, dZ, d0, d1, bq, br, bs int32
	var d2, ac, aD, bt, t, d3, ad, d4, d5, d6, bu, I, bv, bw, d7, d8 int32
	var J, bx, by, bz, bA, bB, aE, bC, bD, d9, bE, ea, bF, eb, ec, k int32
	var bG, ed, ee, ef, eg, bH, bI, bJ, bK, bL, eh, bM, ei, bN, ej, ek int32
	var C, K, aF, bO, bP, R, ae, el, bQ, bR, bS, bT, af, em, bU, bV int32
	var en, aG, bW, aH, eo, r, ag, aI, ah, D, ai, bX, bY, ep, aj, bZ int32
	var ak, al, am, eq, b0, er, b1, es, b2, et, aJ, aK, aL, aM, b3, eu int32
	var b4, b5, ev, b6, u, b7, ew, ex, ey, L, b8, b9, ca, cb, cc, aN int32
	var cd, ce, ez, cf, eA, cg, eB, eC, l, ch, eD, eE, eF, eG, ci, cj int32
	var ck, cl, cm, eH, cn, eI, co, eJ, eK, E, N, aO, cp, cq, S, an int32
	var eL, cr, cs, ct, cu, ao, eM, cv, cw, eN, aP, cx, aQ, eO, s, ap int32
	var aR, aq, F, ar, cy, cz, eP, as, cA, at, au, av, eQ, cB, eR, cC int32
	var eS, cD, eT, aS, aT, aU, aV, cE, eU, cF, cG, eV, cH, v, cI, eW int32
	var eX, eY, O, cJ, cK, cL, cM, cN, aW, cO, cP, eZ, cQ, e0, cR, e1 int32
	var e2, n, cS, e3, e4, e5, e6, cT, cU, cV, cW, cX, e7, cY, e8, cZ int32
	var e9, fa, g, aw, aX, fb, c0, c1, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, ax, fn, ay, aY, c2, y, fo, fp, P, c3, c4, c5, c6 int32
	var c7, aZ, c8, c9, fq, da, fr, db, fs, ft, o, dc, fu, fv, fw, fx int32
	var dd, de, df, dg, dh, fy, fz, di, a0, dj, dk, a1, dl, dm, i, p int32
	var q, d, e, f, dn, fA, T, U, do, dp, w, z, az, dq, dr, ds int32
	var V, W int32
	var fB int64
	_, _, _, _ = dz, dF, en, eN
	a2 = 0
	dt = m.G0
	b = dt - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	du = m.G1
	fB = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fB
	if l3 == a2 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto d
	}
	if aA == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 15865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 98896
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, Z+98279, b)
	a = m.M
d:
	ds = m.G1
	Fn3470(m, ds+15844, 87, ds+1529)
	a = m.M
	V = b
	W = 0
e:
	m.G0 = V + 96
	return W
t:
	ba = 0
	aa = 88
	if x == ba {
		i = aa
		goto b
	}
	dH = m.G1
	ab = m.Env.PyObject_Repr(m, x)
	a = m.M
	if ab != 0 {
		goto Z
	}
	d = 0
	e = x
	f = aa
a:
	Fn3447(m, e)
	a = m.M
	Fn3447(m, d)
	a = m.M
	dn = m.G1
	Fn3470(m, dn+15844, f, dn+1529)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = fA
	U = ba
aa:
	if T == 0 {
		w = b
		z = U
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		w = b
		z = U
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		w = b
		z = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = b
	z = U
f:
	az = *(*int32)(unsafe.Add(a, uint32(w)+60))
	if az == 0 {
		V = w
		W = z
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		V = w
		W = z
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		V = w
		W = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	V = w
	W = z
	goto e
ab:
	dG = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	x = dG
	goto t
ac:
	if A == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
m:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	dA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[23])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if a7 == a5 {
		goto ab
	}
	dC = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	x = dC
	goto t
r:
	if l2 != 1 {
		goto Y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	c = Y
	goto m
s:
	dv = m.G1
	dw = Fn3576(m, l3, l1+l2<<2, b+80, b+60, l2, aA, dv+15865)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dw < 0 {
		goto ac
	}
	if l2 != 0 {
		c = A
		goto m
	}
	if A != 0 {
		c = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 15865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 98896
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, X+98279, b+32)
	a = m.M
	goto d
X:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto s
c:
	d = p
	e = 0
	f = q
	goto a
b:
	p = 0
	q = i
	goto c
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[24])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dK = m.G17
	if dJ == dK {
		G = ab
		goto u
	}
	bb = Fn3589(m, ab, dI)
	a = m.M
	if bb != 0 {
		G = bb
		goto u
	}
	d = 0
	e = x
	f = aa
	goto a
u:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[25])))
	be = m.Env.PyUnicode_Concat(m, dM, G)
	a = m.M
	if be == 0 {
		p = G
		q = aa
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[26])))
	dP = m.Env.PyObject_GetOptionalAttr(m, c, dO, b+80)
	a = m.M
	if dP != 0 {
		goto af
	}
	dQ = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bh {
		goto ag
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bh + 1
ag:
	dS = m.G5
	B = dS
	Q = 0
g:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if Q == 0 {
		goto h
	}
	dV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[26])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bp == 0 {
		goto ah
	}
	dX = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	h = dX
ai:
	H = 90
	if h == 0 {
		i = H
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d0 = m.G20
	if dZ != d0 {
		goto y
	}
	d1 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if d1 == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq <= 1073741823 {
		goto aj
	}
	t = h
n:
	d3 = m.G1
	ad = m.Env.PyObject_Repr(m, t)
	a = m.M
	if ad == 0 {
		p = t
		q = H
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[24])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d6 = m.G17
	if d5 == d6 {
		I = ad
		goto ak
	}
	bu = Fn3589(m, ad, d4)
	a = m.M
	if bu == 0 {
		p = t
		q = H
		goto c
	}
	I = bu
ak:
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[27])))
	J = m.Env.PyUnicode_Concat(m, d8, I)
	a = m.M
	if J != 0 {
		goto al
	}
	d = 0
	e = I
	f = H
	goto a
af:
	bi = 89
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		i = bi
		goto b
	}
	bj = m.G31
	aC = base.B2i32(j == bj)
	if j == bj {
		B = j
		Q = aC
		goto g
	}
	dT = m.G30
	if j == dT {
		B = j
		Q = aC
		goto g
	}
	dU = m.G5
	if j == dU {
		B = j
		Q = aC
		goto g
	}
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bl < bk {
		d = bk
		e = j
		f = bi
		goto a
	}
	B = j
	Q = bl
	goto g
h:
	d9 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[28])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bF == 0 {
		goto am
	}
	eb = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	k = eb
an:
	bG = 91
	if k == 0 {
		i = bG
		goto b
	}
	ed = m.G31
	if k == ed {
		goto A
	}
	ee = m.G30
	if k == ee {
		goto A
	}
	ef = m.G5
	if k != ef {
		goto ao
	}
A:
	eg = m.G31
	bJ = base.B2i32(k == eg)
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto B
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if bJ == 0 {
		goto i
	}
	eh = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[28])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bN == 0 {
		goto aq
	}
	ej = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	C = ej
ar:
	K = 92
	if C == 0 {
		i = K
		goto b
	}
	aF = m.Env.PyObject_Size(m, C)
	a = m.M
	if aF != -1 {
		goto as
	}
	d = 0
	e = C
	f = K
	goto a
ah:
	dY = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	h = dY
	goto ai
C:
	if 1073741823 < aD {
		t = ac
		goto n
	}
	bt = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		t = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = ac
	goto n
y:
	bs = m.Env.PySequence_List(m, h)
	a = m.M
	if bs != 0 {
		goto at
	}
	d = 0
	e = h
	f = H
	goto a
aj:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	ac = h
	aD = br
	goto C
at:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = bs
	aD = d2
	goto C
al:
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	bz = Fn3590(m, b+76, J)
	a = m.M
	if bz == 0 {
		p = J
		q = H
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto h
am:
	ec = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	k = ec
	goto an
ao:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI < bH {
		d = bH
		e = k
		f = bG
		goto a
	}
	bJ = bI
	goto ap
i:
	ez = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[29])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cg == 0 {
		goto au
	}
	eB = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	l = eB
av:
	ch = 93
	if l == 0 {
		i = ch
		goto b
	}
	eD = m.G31
	if l == eD {
		goto F
	}
	eE = m.G30
	if l == eE {
		goto F
	}
	eF = m.G5
	if l != eF {
		goto aw
	}
F:
	eG = m.G31
	ck = base.B2i32(l == eG)
ax:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ck == 0 {
		goto j
	}
	eH = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[29])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if co == 0 {
		goto ay
	}
	eJ = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	E = eJ
az:
	N = 94
	if E == 0 {
		i = N
		goto b
	}
	aO = m.Env.PyObject_Size(m, E)
	a = m.M
	if aO != -1 {
		goto aA
	}
	d = 0
	e = E
	f = N
	goto a
aq:
	ek = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	C = ek
	goto ar
as:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto H
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	R = b + 95
	ae = aF
aB:
	el = m.G1
	bQ = 100
	bR = base.I32_div_s(ae, bQ)
	bS = ae - bR*bQ
	bT = bS >> 31
	af = bS ^ bT - bT
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el+320800+af<<1))))
	*(*uint16)(unsafe.Add(a, uint32(R+-3))) = uint16(em)
	bU = R + -2
	if 198 < uint32(ae+99) {
		R = bU
		ae = bR
		goto aB
	}
	bV = R + -3
	en = base.B2i32(uint32(af) < 10)
	if uint32(af) < 10 {
		goto aC
	}
	aG = bV
aD:
	bW = b + 94 - aG
	if -1 < aF {
		r = bW
		ag = aG
		goto aE
	}
	if uint32(af) < 10 {
		goto aF
	}
	aH = R + -4
aG:
	eo = 45
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(eo)
	r = bW + 1
	ag = aH
aE:
	if r == 1 {
		goto aH
	}
	aI = 0
	if aI < r {
		goto aI
	}
	ah = aI
aJ:
	D = m.Env.PyUnicode_New(m, ah, int32(127))
	a = m.M
	if D == 0 {
		p = aI
		q = K
		goto c
	}
	ai = ah - r
	bX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bX&32 == 0 {
		goto aK
	}
	if bX&64 != 0 {
		goto aL
	}
	bY = 28
aM:
	aj = D + bY
aN:
	if ai < 1 {
		goto I
	}
	if ai == 0 {
		goto I
	}
	base.MemoryFill(m, aj, int32(32), ai)
I:
	if r < 1 {
		u = D
		goto o
	}
	bZ = r & 3
	if uint32(r) < 4 {
		aK = 0
		goto aO
	}
	ak = 0
aP:
	al = aj + ai + ak
	am = ag + ak
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(eq)
	b0 = 1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(am+b0))))
	*(*uint8)(unsafe.Add(a, uint32(al+b0))) = uint8(er)
	b1 = 2
	es = int32(*(*uint8)(unsafe.Add(a, uint32(am+b1))))
	*(*uint8)(unsafe.Add(a, uint32(al+b1))) = uint8(es)
	b2 = 3
	et = int32(*(*uint8)(unsafe.Add(a, uint32(am+b2))))
	*(*uint8)(unsafe.Add(a, uint32(al+b2))) = uint8(et)
	aJ = ak + 4
	if r&2147483644 != aJ {
		ak = aJ
		goto aP
	}
	if bZ == 0 {
		u = D
		goto o
	}
	aK = aJ
aO:
	aL = ag + aK
	aM = aj + (aK + ah - r)
	b3 = bZ
aQ:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(eu)
	b4 = 1
	b5 = b3 + -1
	if b5 != 0 {
		aL = aL + b4
		aM = aM + b4
		b3 = b5
		goto aQ
	}
	u = D
o:
	b7 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ey = *(*int32)(unsafe.Add(a, uint32(u)+8))
	L = Fn3586(m, b+64, 3, ey+11, 0)
	a = m.M
	if L != 0 {
		goto aR
	}
	d = 0
	e = u
	f = K
	goto a
aC:
	aG = bU
	goto aD
aF:
	aH = bV
	goto aG
aH:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	b6 = m.Env.PyUnicode_FromOrdinal(m, ev)
	a = m.M
	if b6 == 0 {
		i = K
		goto b
	}
	u = b6
	goto o
aI:
	ah = r
	goto aJ
aK:
	ep = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aj = ep
	goto aN
aL:
	bY = 20
	goto aM
aR:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto J
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	ca = Fn3590(m, b+76, L)
	a = m.M
	if ca == 0 {
		p = L
		q = K
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto i
au:
	eC = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	l = eC
	goto av
aw:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cj < ci {
		d = ci
		e = l
		f = ch
		goto a
	}
	ck = cj
	goto ax
j:
	eZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[32])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cR == 0 {
		goto aS
	}
	e1 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	n = e1
aT:
	cS = 95
	if n == 0 {
		i = cS
		goto b
	}
	e3 = m.G31
	if n == e3 {
		goto L
	}
	e4 = m.G30
	if n == e4 {
		goto L
	}
	e5 = m.G5
	if n != e5 {
		goto aU
	}
L:
	e6 = m.G31
	cV = base.B2i32(n == e6)
aV:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if cV == 0 {
		goto k
	}
	e7 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[32])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cZ == 0 {
		goto aW
	}
	e9 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	g = e9
aX:
	aw = 96
	if g == 0 {
		i = aw
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G17
	if aX != fb {
		goto aY
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c0 <= 1073741823 {
		goto aZ
	}
	y = g
p:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[33])))
	P = m.Env.PyUnicode_Concat(m, fp, y)
	a = m.M
	if P == 0 {
		p = y
		q = aw
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	c5 = Fn3590(m, b+76, P)
	a = m.M
	if c5 != 0 {
		goto a0
	}
	d = 0
	e = P
	f = aw
	goto a
ay:
	eK = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	E = eK
	goto az
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto O
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	S = b + 95
	an = aO
a1:
	eL = m.G1
	cr = 100
	cs = base.I32_div_s(an, cr)
	ct = an - cs*cr
	cu = ct >> 31
	ao = ct ^ cu - cu
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL+320800+ao<<1))))
	*(*uint16)(unsafe.Add(a, uint32(S+-3))) = uint16(eM)
	cv = S + -2
	if 198 < uint32(an+99) {
		S = cv
		an = cs
		goto a1
	}
	cw = S + -3
	eN = base.B2i32(uint32(ao) < 10)
	if uint32(ao) < 10 {
		goto a2
	}
	aP = cw
a3:
	cx = b + 94 - aP
	if -1 < aO {
		s = cx
		ap = aP
		goto a4
	}
	if uint32(ao) < 10 {
		goto a5
	}
	aQ = S + -4
a6:
	eO = 45
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(eO)
	s = cx + 1
	ap = aQ
a4:
	if s == 1 {
		goto a7
	}
	aR = 0
	if aR < s {
		goto a8
	}
	aq = aR
a9:
	F = m.Env.PyUnicode_New(m, aq, int32(127))
	a = m.M
	if F == 0 {
		p = aR
		q = N
		goto c
	}
	ar = aq - s
	cy = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cy&32 == 0 {
		goto ba
	}
	if cy&64 != 0 {
		goto bb
	}
	cz = 28
bc:
	as = F + cz
bd:
	if ar < 1 {
		goto P
	}
	if ar == 0 {
		goto P
	}
	base.MemoryFill(m, as, int32(32), ar)
P:
	if s < 1 {
		v = F
		goto q
	}
	cA = s & 3
	if uint32(s) < 4 {
		aT = 0
		goto be
	}
	at = 0
bf:
	au = as + ar + at
	av = ap + at
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(eQ)
	cB = 1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(av+cB))))
	*(*uint8)(unsafe.Add(a, uint32(au+cB))) = uint8(eR)
	cC = 2
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(av+cC))))
	*(*uint8)(unsafe.Add(a, uint32(au+cC))) = uint8(eS)
	cD = 3
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(av+cD))))
	*(*uint8)(unsafe.Add(a, uint32(au+cD))) = uint8(eT)
	aS = at + 4
	if s&2147483644 != aS {
		at = aS
		goto bf
	}
	if cA == 0 {
		v = F
		goto q
	}
	aT = aS
be:
	aU = ap + aT
	aV = as + (aT + aq - s)
	cE = cA
bg:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(eU)
	cF = 1
	cG = cE + -1
	if cG != 0 {
		aU = aU + cF
		aV = aV + cF
		cE = cG
		goto bg
	}
	v = F
q:
	cI = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	eY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	O = Fn3586(m, b+64, 3, eY+11, 0)
	a = m.M
	if O != 0 {
		goto bh
	}
	d = 0
	e = v
	f = N
	goto a
a2:
	aP = cv
	goto a3
a5:
	aQ = cw
	goto a6
a7:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	cH = m.Env.PyUnicode_FromOrdinal(m, eV)
	a = m.M
	if cH == 0 {
		i = N
		goto b
	}
	v = cH
	goto q
a8:
	aq = s
	goto a9
ba:
	eP = *(*int32)(unsafe.Add(a, uint32(F)+28))
	as = eP
	goto bd
bb:
	cz = 20
	goto bc
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cL = Fn3590(m, b+76, O)
	a = m.M
	if cL == 0 {
		p = O
		q = N
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cP
	if cP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto j
aS:
	e2 = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	n = e2
	goto aT
aU:
	cT = 0
	cU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cU < cT {
		d = cT
		e = n
		f = cS
		goto a
	}
	cV = cU
	goto aV
k:
	fq = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[35])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if db == 0 {
		goto bi
	}
	fs = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	o = fs
bj:
	dc = 97
	if o == 0 {
		i = dc
		goto b
	}
	fu = m.G31
	if o == fu {
		goto S
	}
	fv = m.G30
	if o == fv {
		goto S
	}
	fw = m.G5
	if o != fw {
		goto bk
	}
S:
	fx = m.G31
	df = base.B2i32(o == fx)
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if df == 0 {
		goto l
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[36])))
	di = Fn3590(m, b+76, fz)
	a = m.M
	if di != 0 {
		goto bm
	}
	p = 0
	q = 98
	goto c
aW:
	fa = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	g = fa
	goto aX
U:
	if 1073741823 < aY {
		y = ay
		goto p
	}
	c2 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	if c2 != 0 {
		y = ay
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	y = ay
	goto p
aY:
	fc = m.G36
	if aX != fc {
		goto bn
	}
	fd = m.G36
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
	ff = m.T0[fe].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ax = ff
V:
	if ax != 0 {
		goto bo
	}
	d = 0
	e = g
	f = aw
	goto a
aZ:
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	ay = g
	aY = c1
	goto U
bn:
	fg = m.G35
	if aX == fg {
		fh = m.G35
		fi = *(*int32)(unsafe.Add(a, uint32(fh)+44))
		fj = m.T0[fi].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ax = fj
		goto V
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[24])))
	fm = m.Env.PyObject_Format(m, g, fl)
	a = m.M
	ax = fm
	goto V
bo:
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = ax
	aY = fn
	goto U
a0:
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c6 {
		goto W
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c7
	if c7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto k
bi:
	ft = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	o = ft
	goto bj
bk:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if de < dd {
		d = o
		e = dd
		f = dc
		goto a
	}
	df = de
	goto bl
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dl {
		w = b
		z = a1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dl + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = dm
	U = dm
	goto aa
bm:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dj {
		goto l
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dk
	if dk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto l
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, dX, b, dY, aY, aZ, bn, dZ, d0, K, aE, d1, d2, d3, aF, bo int32
	var e, bp, d4, a0, d5, af, bq, aG, d6, d7, d8, br, bs, bt, d9, ea int32
	var eb, bu, s, ec, bv, ed, bw, ee, ef, t, ag, bx, by, eg, eh, a1 int32
	var a2, bz, bA, bB, bC, bD, ah, T, bE, c, bF, bG, bH, bI, a3, ei int32
	var ej, ek, el, bJ, bK, bL, bM, bN, bO, bP, em, en, bQ, bR, bS, aH int32
	var eo, bT, a4, j, aI, u, f, ep, eq, bU, er, a5, bV, a6, bW, a7 int32
	var bX, a8, bY, bZ, es, et, eu, b0, b1, b2, b3, ev, a9, ew, ai, b4 int32
	var b5, ex, ey, ez, b6, v, eA, b7, eB, b8, eC, eD, h, L, b9, ca int32
	var cb, cc, eE, eF, cd, ce, cf, i, k, U, eG, eH, eI, eJ, eK, cg int32
	var eL, eM, ch, eN, eO, eP, eQ, ci, aj, cj, ck, cl, cm, cn, co, eR int32
	var eS, aJ, cp, cq, cr, cs, ct, cu, cv, eT, eU, cw, cx, cy, aK, eV int32
	var cz, g, ba, aL, l, n, eW, eX, cA, eY, bb, cB, bc, cC, cD, bd int32
	var be, cE, cF, eZ, e0, e1, cG, cH, cI, cJ, cK, d, V, cL, cM, cN int32
	var cO, e2, e3, p, cP, cQ, cR, bf, e4, e5, e6, e7, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, e8, e9, ak, c0, c1, c2, c3, fa, c4, aM, q, bg int32
	var c5, fb, fc, fd, c6, c7, fe, ff, W, c8, c9, da, fg, fh, fi, db int32
	var dc, dd, fj, fk, fl, fm, fn, aN, de, df, dg, dh, di, dj, bh, bi int32
	var dk, dl, dm, aO, o, dn, do, dp, dq, fo, fp, aP, dr, ds, dt, du int32
	var bj, bk, bl, al, am, an, ao, dv, dw, dx, dy, dz, dA, ap, aq, X int32
	var ar, as, at, au, dB, dC, dD, w, x, y, r, z, A, B, dE, dF int32
	var av, aw, ax, ay, az, aA, aB, dG, dH, Y, Z, aa, ab, ac, ad, ae int32
	var aQ, aR, aS, aT, aU, aV, aW, dI, dJ, N, O, P, Q, R, S, dK int32
	var dL, dM, dN, dO, C, D, E, F, dP, H, I, G, J, dQ, dR, dS int32
	var dT, aX, dU, dV, dW, aC, aD int32
	var fq int64
	_, _ = d3, d8
	bm = 0
	dX = m.G0
	b = dX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	dY = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fq
	if l3 == bm {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto c
	}
	if aY == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 21623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 98896
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aG+98279, b)
	a = m.M
c:
	dW = m.G1
	Fn3649(m, dW+21607, 208, dW+1173)
	a = m.M
	aC = 0
	aD = b
f:
	m.G0 = aD + 64
	return aC
d:
	if J == 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if aX == 0 {
		aC = I
		aD = G
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dU {
		aC = I
		aD = G
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV
	if dV != 0 {
		aC = I
		aD = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aC = I
	aD = G
	goto f
a:
	dP = m.G1
	Fn3649(m, dP+21607, E, dP+1173)
	a = m.M
	H = C
	I = 0
	G = D
	J = F
	goto d
y:
	C = dO
	D = b
	E = 209
	F = 0
	goto a
z:
	dO = 0
	goto y
m:
	ec = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[38])))
	ed = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bw == 0 {
		goto ao
	}
	ee = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, s, bv)
	a = m.M
	t = ee
ap:
	if t != 0 {
		goto aq
	}
	ag = 0
	av = ag
	aw = ag
	ax = s
	ay = ag
	az = 209
	aA = ag
	aB = ag
A:
	dG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dG {
		Y = av
		Z = aw
		aa = b
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dH
	if dH != 0 {
		Y = av
		Z = aw
		aa = b
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	Y = av
	Z = aw
	aa = b
	ab = ay
	ac = az
	ad = aA
	ae = aB
g:
	if ab == 0 {
		N = Y
		O = Z
		P = aa
		Q = ac
		R = ad
		S = ae
		goto n
	}
	aQ = Y
	aR = Z
	aS = aa
	aT = ab
	aU = ac
	aV = ad
	aW = ae
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dI {
		N = aQ
		O = aR
		P = aS
		Q = aU
		R = aV
		S = aW
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dJ
	if dJ != 0 {
		N = aQ
		O = aR
		P = aS
		Q = aU
		R = aV
		S = aW
		goto n
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	N = aQ
	O = aR
	P = aS
	Q = aU
	R = aV
	S = aW
n:
	if S == 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if N == 0 {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		C = O
		D = P
		E = Q
		F = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = O
	D = P
	E = Q
	F = R
	goto a
as:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto at
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bt, ea)
	a = m.M
	if eb == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bu = Fn3651(m, a0)
	a = m.M
	if bu == 0 {
		goto z
	}
	s = bu
	goto m
au:
	if K == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
p:
	bp = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[39])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[40])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, d4, a0, d5)
	a = m.M
	if af == 0 {
		goto as
	}
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bq {
		s = af
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bq + 1
	s = af
	goto m
w:
	if l2 != 1 {
		goto an
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bo {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bo + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	e = aF
	goto p
x:
	dZ = m.G1
	d0 = Fn3737(m, l3, l1+l2<<2, b+56, b+52, l2, aY, dZ+21623)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d0 < 0 {
		goto au
	}
	if l2 != 0 {
		e = K
		goto p
	}
	if K != 0 {
		e = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 21623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 98896
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aE+98279, b+32)
	a = m.M
	goto c
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	goto x
ao:
	ef = m.Env.PyObject_GetAttr(m, s, bv)
	a = m.M
	t = ef
	goto ap
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	eg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eh = m.G43
	if eg == eh {
		goto ax
	}
	bD = b + 60
	ah = t
	T = 0
	bE = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	c = Fn3652(m, ah, bD, bE)
	a = m.M
	if T == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	a3 = 0
	if c == a3 {
		dO = a3
		goto y
	}
	ei = m.G31
	if c == ei {
		goto D
	}
	ej = m.G30
	if c == ej {
		goto D
	}
	ek = m.G5
	if c != ek {
		goto az
	}
D:
	el = m.G31
	bK = base.B2i32(c == el)
aA:
	if bK != 0 {
		goto aB
	}
	bL = 0
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		H = bL
		I = bM
		G = b
		J = c
		goto d
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	H = bL
	I = bO
	G = b
	J = c
	goto d
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bz + 1
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bA + 1
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto E
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	bD = b + 56
	ah = a1
	T = a2
	bE = 2
	goto ay
az:
	bJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aA
	}
	C = 0
	D = b
	E = 210
	F = c
	goto a
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = m.G20
	if bP == em {
		goto aE
	}
	en = m.G21
	if bP != en {
		goto aF
	}
aE:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		a4 = bQ
		j = c
		aI = bQ
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	bS = 0
	a4 = bS
	j = c
	aI = bS
F:
	u = a4
	f = 0
r:
	if aI != 0 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep != eq {
		goto aH
	}
	if bU <= u {
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(er+u<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bV < 1073741824 {
		a7 = a5
		bX = bV
		goto G
	}
	a8 = a5
H:
	aO = u + 1
	o = a8
aI:
	if f == 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto s
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dp + 1
aJ:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	aP = m.Env.PyObject_VectorcallMethod(m, fp, b+56, int32(-2147483647), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if aP != 0 {
		goto aK
	}
	al = o
	am = j
	an = 0
	ao = 214
i:
	dv = al
	dw = am
	dx = an
	dy = 0
	dz = ao
aL:
	dA = 0
	ap = dA
	aq = dv
	X = dw
	ar = dx
	as = dy
	at = dz
	au = dA
t:
	dB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dB {
		goto J
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	dD = 0
	if ar == dD {
		Y = ap
		Z = aq
		aa = b
		ab = as
		ac = at
		ad = c
		ae = au
		goto g
	}
	w = ap
	x = aq
	y = dD
	r = ar
	z = as
	A = at
	B = au
b:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if y == 0 {
		Y = w
		Z = x
		aa = b
		ab = z
		ac = A
		ad = c
		ae = B
		goto g
	}
	av = w
	aw = x
	ax = y
	ay = z
	az = A
	aA = c
	aB = B
	goto A
u:
	al = bj
	am = bk
	an = 0
	ao = bl
	goto i
aF:
	aH = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aH == 0 {
		C = a3
		D = b
		E = 213
		F = c
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	if bT != 0 {
		a4 = -1
		j = aH
		aI = bT
		goto F
	}
	bj = 0
	bk = aH
	bl = 213
	goto u
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
aM:
	b3 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[40])))
	ew = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a9, ew)
	a = m.M
	if ai == 0 {
		goto aN
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b4 {
		v = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4 + 1
	v = ai
M:
	eA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[42])))
	eB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b8 == 0 {
		goto aO
	}
	eC = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, v, b7)
	a = m.M
	h = eC
aP:
	L = 216
	b9 = 0
	if h != 0 {
		goto aQ
	}
	ca = 0
	w = b9
	x = f
	y = ca
	r = v
	z = e
	A = L
	B = ca
	goto b
aG:
	bY = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bY != 0 {
		aO = u
		o = bY
		goto aI
	}
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto h
	}
	es = m.G22
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = Fn3682(m, bZ, et)
	a = m.M
	if eu != 0 {
		goto aR
	}
	bj = f
	bk = j
	bl = 213
	goto u
G:
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
	a8 = a7
	goto H
aH:
	if bU <= u {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+16+u<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bW {
		a8 = a6
		goto H
	}
	a7 = a6
	bX = bW
	goto G
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
N:
	dm = 0
	aQ = dm
	aR = f
	aS = b
	aT = e
	aU = 216
	aV = c
	aW = dm
	goto ar
aN:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aS
	}
	ex = m.G11
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, b5, ey)
	a = m.M
	if ez == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	b6 = Fn3651(m, a9)
	a = m.M
	if b6 == 0 {
		goto N
	}
	v = b6
	goto M
aO:
	eD = m.Env.PyObject_GetAttr(m, v, b7)
	a = m.M
	h = eD
	goto aP
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = m.G21
	if eE != eF {
		goto aT
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		i = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
	i = c
P:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aU
	}
	w = b9
	x = f
	y = h
	r = i
	z = e
	A = L
	B = 0
	goto b
aT:
	ce = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ce != 0 {
		i = ce
		goto P
	}
	cf = 0
	av = cf
	aw = f
	ax = h
	ay = e
	az = 216
	aA = c
	aB = cf
	goto A
aU:
	U = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[43])))
	eI = m.G31
	eJ = m.Env.PyDict_SetItem(m, k, eH, eI)
	a = m.M
	if eJ < U {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eK)+64))
	if cg == 0 {
		goto aV
	}
	eL = m.G1
	eM = m.Env.Py_EnterRecursiveCall(m, eL+15237)
	a = m.M
	if eM != 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, h, i, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ch != 0 {
		aj = ch
		goto Q
	}
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN != 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	eO = m.G1
	eP = m.G12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+46857)
	a = m.M
	w = U
	x = f
	y = h
	r = i
	z = e
	A = L
	B = k
	goto b
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aJ = m.Env.PyObject_VectorcallMethod(m, eS, b+56, int32(-2147483646), int32(0))
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	if aJ != 0 {
		goto aW
	}
	C = f
	D = b
	E = 216
	F = c
	goto a
aV:
	ci = m.Env.PyObject_Call(m, h, i, k)
	a = m.M
	if ci == 0 {
		w = U
		x = f
		y = h
		r = i
		z = e
		A = L
		B = k
		goto b
	}
	aj = ci
	goto Q
aW:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G20
	if cv == eT {
		goto aX
	}
	eU = m.G21
	if cv != eU {
		goto aY
	}
aX:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		g = c
		ba = cw
		aL = cw
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
	cy = 0
	g = c
	ba = cy
	aL = cy
X:
	l = f
	n = ba
e:
	if aL != 0 {
		goto aZ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eX = m.G20
	cA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eW != eX {
		goto a0
	}
	if cA <= n {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eY+n<<2)))
	cB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cB < 1073741824 {
		cD = cB
		bd = bb
		goto Y
	}
	be = bb
Z:
	d = be
	V = n + 1
a1:
	if l == 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto v
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cN + 1
a2:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, e3, b+56, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	cR = 219
	bf = 0
	if p != 0 {
		goto a3
	}
	al = d
	am = g
	an = bf
	ao = cR
	goto i
ab:
	bj = dk
	bk = dl
	bl = 218
	goto u
aY:
	aK = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aK == 0 {
		C = f
		D = b
		E = 218
		F = c
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eV)+112))
	if cz == 0 {
		dk = f
		dl = aK
		goto ab
	}
	g = aK
	ba = -1
	aL = cz
	goto X
a4:
	ap = 0
	aq = d
	X = g
	ar = bh
	as = e
	at = bi
	au = q
	goto t
j:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		H = l
		I = cI
		G = b
		J = c
		goto d
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ + 1
	H = l
	I = cK
	G = b
	J = c
	goto d
aZ:
	cE = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cE != 0 {
		d = cE
		V = n
		goto a1
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto j
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = Fn3682(m, cF, e0)
	a = m.M
	if e1 == 0 {
		dk = l
		dl = g
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(bd))) = cD + 1
	be = bd
	goto Z
a0:
	if cA <= n {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+16+n<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cC {
		be = bc
		goto Z
	}
	cD = cC
	bd = bc
	goto Y
a3:
	e4 = m.G31
	if p == e4 {
		goto ad
	}
	e5 = m.G30
	if p == e5 {
		goto ad
	}
	e6 = m.G5
	if p != e6 {
		goto a5
	}
ad:
	e7 = m.G31
	cV = base.B2i32(p == e7)
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	if cV != 0 {
		l = d
		n = V
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cY + 1
a7:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, e9, b+56, int32(-2147483647), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if ak != 0 {
		goto a8
	}
	al = d
	am = g
	an = bf
	ao = 221
	goto i
a5:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cS <= cT {
		cV = cT
		goto a6
	}
	cU = 0
	ap = p
	aq = d
	X = g
	ar = cU
	as = cU
	at = cR
	au = cS
	goto t
a8:
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	fa = m.G5
	if ak == fa {
		l = d
		n = V
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c4 + 1
a9:
	aM = 223
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		dv = d
		dw = g
		dx = bf
		dy = e
		dz = aM
		goto aL
	}
	bg = 0
	c5 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[47])))
	fc = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[48])))
	fd = m.Env.PyDict_SetItem(m, q, fb, fc)
	a = m.M
	if fd < bg {
		bh = bg
		bi = aM
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c6 + 1
ba:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	W = m.Env.PyObject_VectorcallMethod(m, ff, b+56, int32(-2147483647), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if W != 0 {
		goto bb
	}
	bh = bg
	bi = 224
ah:
	goto a4
bb:
	da = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[46])))
	fi = m.Env.PyDict_SetItem(m, q, fh, W)
	a = m.M
	if !(da <= fi) {
		ap = da
		aq = d
		X = g
		ar = W
		as = e
		at = aM
		au = q
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aj:
	dd = 0
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[49])))
	fl = m.Env.PyDict_SetItem(m, q, fk, d)
	a = m.M
	if fl < dd {
		bh = dd
		bi = aM
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aN = m.Env.PyObject_VectorcallMethod(m, fn, b+56, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	if aN == 0 {
		al = d
		am = g
		an = 0
		ao = 222
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < di {
		l = d
		n = V
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dj
	if dj != 0 {
		l = d
		n = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	l = d
	n = V
	goto e
aK:
	dt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dt {
		u = aO
		f = o
		goto r
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = du
	if du != 0 {
		u = aO
		f = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	u = aO
	f = o
	goto r
}
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, df, b, I, ao, ap, aR, aq, aS, ar, aT, as, aU, at, aV, au int32
	var aW, av, aX, dg, dh, aY, di, aZ, dj, a0, o, a1, dk, a2, dl, a3 int32
	var p, a4, dm, a5, dn, a6, q, do, aw, dp, ax, dq, ay, dr, az, J int32
	var a7, a8, K, a9, ba, bb, L, bc, aA, aB, aC, aD, bd, aE, be, aF int32
	var bf, aG, bg, ds, bh, dt, bi, aH, du, bj, dv, bk, aI, dw, bl, dx int32
	var bm, w, dy, bn, bo, dz, dA, dB, k, h, i, l, dC, dD, dE, c int32
	var bp, dF, dG, dH, bq, br, N, aJ, dI, dJ, dK, bs, bt, dL, dM, e int32
	var bu, bv, bw, bx, dN, dO, O, by, aK, bz, bA, bB, bC, bD, dP, bE int32
	var dQ, bF, dR, dS, bG, bH, bI, bJ, dT, bK, dU, dV, bL, bM, dW, bN int32
	var dX, bO, dY, dZ, f, bP, d0, bQ, d1, bR, d2, d3, r, bS, bT, d4 int32
	var d5, P, bU, bV, bW, bX, bY, bZ, b0, d6, b1, d7, b2, d8, d9, j int32
	var ea, b3, eb, b4, ec, ed, n, ee, b5, ef, b6, eg, eh, s, ei, ej int32
	var Q, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ek, ch, ci, el, aL int32
	var em, x, cj, ck, en, eo, ep, cl, g, eq, cm, er, cn, es, et, t int32
	var co, cp, eu, ev, ew, R, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, aM, aN, aO, S, aP, cD, cE, y, z, A, B, cF, cG int32
	var C, D, E, T, U, V, cH, cI, F, G, W, X, cJ, cK, d, cL int32
	var u, Y, cM, cN, Z, cO, cP, aa, cQ, cR, ab, cS, cT, ac, cU, cV int32
	var ad, cW, cX, ae, cY, cZ, af, ag, ex, ey, ez, ah, c0, c1, ai, c2 int32
	var c3, aj, c4, c5, ak, c6, c7, al, c8, c9, am, da, db, an, dc, dd int32
	var de, H int32
	var aQ, eA, eB, eC, eD int64
	_, _, _ = dy, dB, ez
	v = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	I = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	if l3 == v {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto g
	}
	if ao == 0 {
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
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	dy = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ad
	}
	bn = w + 5792
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 4 {
		goto af
	}
	bo = 7
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, w+98279, b)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c2 {
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	if c3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto j
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto m
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	de = m.G1
	Fn3792(m, de+78931, 1251, de+969)
	a = m.M
	H = 0
d:
	m.G0 = b + 128
	return H
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 24710
	ex = m.G10
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, ag+98279, b+32)
	a = m.M
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto ah
	}
	dC = m.G1
	dD = m.G6
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+46286)
	a = m.M
	d = 1253
a:
	cL = m.G1
	Fn3792(m, cL+78931, d, cL+969)
	a = m.M
	u = 0
E:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ad == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae == 0 {
		H = u
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		H = u
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		H = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	H = u
	goto d
w:
	az = 0
	switch l2 + -4 {
	case 0:
		aA = v
		aB = az
		aC = az
		goto F
	case 1:
		ba = az
		bb = v
		goto G
	case 2:
		a8 = v
		goto H
	case 3:
		goto ai
	default:
		goto ac
	}
x:
	dg = m.G1
	dh = Fn3958(m, l3, l1+l2<<2, b+64, b+96, l2, ao, dg+81865)
	a = m.M
	if dh < 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY != 0 {
		o = aY
		goto aj
	}
	di = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aZ {
		goto ak
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aZ + 1
ak:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	o = a0
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a1 != 0 {
		p = a1
		goto al
	}
	dk = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a2 {
		goto am
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = a2 + 1
am:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	p = a3
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 != 0 {
		q = a4
		goto an
	}
	dm = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a5 {
		goto ao
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = a5 + 1
ao:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	q = a6
an:
	if 3 < uint32(l2) {
		k = q
		h = o
		i = p
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if do != 0 {
		goto ap
	}
	af = l2
	goto e
y:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	goto x
z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	goto y
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	goto z
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	goto A
C:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	goto B
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	goto C
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	goto D
ap:
	aw = l2 + 1
	if aw == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+96+aw<<2)))
	if dp == 0 {
		af = aw
		goto e
	}
	ax = l2 + 2
	if ax == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b+96+ax<<2)))
	if dq == 0 {
		af = ax
		goto e
	}
	ay = l2 + 3
	if ay == 4 {
		k = q
		h = o
		i = p
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+96+ay<<2)))
	if dr == 0 {
		af = ay
		goto e
	}
	k = q
	h = o
	i = p
	goto b
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bd + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = be + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aB != 0 {
		aH = aB
		goto aB
	}
	ds = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bh {
		goto aC
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh + 1
aC:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	aH = bi
aB:
	if aC != 0 {
		aI = aC
		goto aD
	}
	du = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bj {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bj + 1
aE:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	aI = bk
aD:
	if aA != 0 {
		k = aA
		h = aH
		i = aI
		goto b
	}
	dw = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bl {
		goto aF
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bl + 1
aF:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	k = bm
	h = aH
	i = aI
	goto b
G:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	aA = bb
	aB = L
	aC = ba
	goto F
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	ba = K
	bb = a8
	goto G
ai:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	a8 = J
	goto H
ad:
	bn = w + 6863
	goto ae
af:
	bo = 4
	goto ag
ah:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bp + 1
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bq = b + 68
	br = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[55])))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[56])))
	if aJ != dI {
		goto aK
	}
	bs = 24
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(N+bs)))
	if bt == 0 {
		goto I
	}
	dL = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, bq, -2147483646, 0)
	a = m.M
	e = dL
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bw = 1253
	if e == 0 {
		d = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	O = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483643), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto t
	}
	aK = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		bA = aK
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz
aO:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if O == 0 {
		d = bw
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	dP = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[58])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bF == 0 {
		goto aP
	}
	dR = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, h)
	a = m.M
	bG = dR
aQ:
	if 0 <= bG {
		goto aR
	}
	d = 1254
	goto a
I:
	dM = m.Env.PyObject_VectorcallDict(m, N, bq, int32(-2147483646), int32(0))
	a = m.M
	e = dM
	goto aM
aK:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+85)))
	if dJ&8 == 0 {
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	bs = dK
	goto aL
aP:
	dS = m.Env.PyObject_SetAttr(m, c, bE, h)
	a = m.M
	bG = dS
	goto aQ
aR:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[59])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[60])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bK == 0 {
		goto aS
	}
	dU = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, c, bJ, bI)
	a = m.M
	bL = dU
aT:
	if 0 <= bL {
		goto aU
	}
	d = 1255
	goto a
aS:
	dV = m.Env.PyObject_SetAttr(m, c, bJ, bI)
	a = m.M
	bL = dV
	goto aT
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aV:
	dW = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[61])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bO == 0 {
		goto aW
	}
	dY = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	f = dY
aX:
	if f != 0 {
		goto aY
	}
	bP = 0
	y = 1256
	z = c
	A = bP
	B = bP
L:
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		C = y
		D = A
		E = B
		goto u
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		C = y
		D = A
		E = B
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	C = y
	D = A
	E = B
u:
	if E == 0 {
		F = C
		G = D
		goto v
	}
	T = C
	U = D
	V = E
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		F = T
		G = U
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		F = T
		G = U
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = T
	G = U
v:
	if G == 0 {
		d = F
		goto a
	}
	W = F
	X = G
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		d = W
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cK
	if cK != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = W
	goto a
aW:
	dZ = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	f = dZ
	goto aX
aY:
	d0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[62])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bR == 0 {
		goto a1
	}
	d2 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	r = d2
a2:
	if r != 0 {
		goto a3
	}
	cz = 1256
	cA = c
	cB = f
	cC = 0
a4:
	aM = cz
	aN = cA
	aO = 0
	S = cB
	aP = cC
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto M
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	if aN == 0 {
		C = aM
		D = aO
		E = aP
		goto u
	}
	y = aM
	z = aN
	A = aO
	B = aP
	goto L
a1:
	d3 = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	r = d3
	goto a2
a3:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[63])))
	P = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483645), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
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
	if P == 0 {
		d = 1256
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
a6:
	d6 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[64])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if b2 == 0 {
		goto a7
	}
	d8 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	j = d8
a8:
	if j != 0 {
		goto a9
	}
	W = 1258
	X = c
	goto a0
a7:
	d9 = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	j = d9
	goto a8
a9:
	ea = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[65])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b4 == 0 {
		goto ba
	}
	ec = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	n = ec
bb:
	if n != 0 {
		goto bc
	}
	y = 1258
	z = j
	A = c
	B = 0
	goto L
ba:
	ed = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	n = ed
	goto bb
bc:
	ee = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[66])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if b6 == 0 {
		goto bd
	}
	eg = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	s = eg
be:
	if s != 0 {
		goto bf
	}
	aM = 1258
	aN = j
	aO = c
	S = n
	aP = 0
	goto a5
bd:
	eh = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	s = eh
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, ej, b+64, int32(-2147483644), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if Q == 0 {
		d = 1258
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	ek = m.G5
	if i == ek {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
bg:
	ci = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[67])))
	aL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	em = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, el, aL, em)
	a = m.M
	if x == 0 {
		goto bh
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		g = x
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cj + 1
	g = x
W:
	eq = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[69])))
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cn == 0 {
		goto bi
	}
	es = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, g, cm)
	a = m.M
	t = es
bj:
	if t != 0 {
		goto bk
	}
	cz = 1261
	cA = 0
	cB = g
	cC = c
	goto a4
X:
	T = 1261
	U = 0
	V = c
	goto aZ
f:
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		u = cw
		goto E
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	u = cy
	goto E
bh:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bl
	}
	en = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, ck, eo)
	a = m.M
	if ep == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cl = Fn3813(m, aL)
	a = m.M
	if cl == 0 {
		goto X
	}
	g = cl
	goto W
bi:
	et = m.Env.PyObject_GetAttr(m, g, cm)
	a = m.M
	t = et
	goto bj
bk:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	R = m.Env.PyObject_VectorcallMethod(m, ew, b+64, int32(-2147483644), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if R == 0 {
		d = 1261
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
}
func Fn4294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dW, b, dX, aN, aO, be, dY, dZ, O, aw, d0, d1, d2, ax, bf int32
	var d, d3, aP, bg, d4, d5, bh, H, d6, aQ, P, d7, bi, aR, ay, d8 int32
	var d9, ea, bj, bk, bl, aS, bm, eb, Q, u, w, az, h, I, f, J int32
	var v, i, C, j, s, k, e, l, ec, bn, ed, bo, ee, ef, q, bp int32
	var eg, bq, eh, br, ei, ej, aa, ek, el, c, bs, bt, bu, bv, bw, bx int32
	var by, bz, em, en, eo, ep, bA, bB, aT, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, eq, er, es, R, bO, bP, bQ, et, bR, aA, ag int32
	var bS, bT, bU, eu, ev, ew, bV, aB, bW, bX, ex, bY, ey, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, D, E, F, K, L, ah, N int32
	var cb, ai, cc, aj, cd, G, n, ce, ez, aU, eA, ak, cf, cg, eB, eC int32
	var eD, ch, r, eE, eF, eG, eH, ci, eI, cj, aV, ck, aW, aX, cl, cm int32
	var aY, cn, eJ, al, co, aZ, a0, cp, eK, cq, a1, ab, eL, eM, eN, aC int32
	var a2, cr, a3, cs, eO, ct, a4, cu, eP, cv, am, a5, eQ, aD, cw, cx int32
	var eR, eS, aE, cy, cz, cA, cB, cC, cD, a6, aF, cE, cF, cG, cH, aG int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, g, o, p, S, T int32
	var eT, cT, eU, cU, eV, eW, x, cV, eX, eY, eZ, aH, cW, a7, cX, cY int32
	var cZ, c0, c1, e0, c2, e1, c3, e2, e3, t, c4, e4, e5, e6, an, e7 int32
	var e8, aI, c5, c6, c7, c8, c9, da, db, dc, dd, e9, fa, fb, fc, de int32
	var df, dg, dh, fd, fe, aJ, di, dj, dk, dl, dm, dn, ff, fg, aK, do int32
	var dp, dq, dr, ds, dt, du, dv, a8, dw, dx, dy, fh, fi, fj, fk, a9 int32
	var ba, bb, bc, dz, aL, dA, dB, dC, dD, dE, dF, ao, ap, aq, ar, as int32
	var at, au, dG, dH, U, V, W, X, Y, Z, dI, dJ, dK, dL, y, z int32
	var A, B, dM, ac, ad, ae, af, dN, dO, dP, dQ, dR, dS, aM, dT, dU int32
	var dV, av int32
	var fl int64
	_, _, _, _, _, _ = d2, ea, es, ew, eS, fk
	bd = 0
	dW = m.G0
	b = dW - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	dX = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fl
	if l3 == bd {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto d
	}
	if aN == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 73874
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 98896
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ay+98279, b+48)
	a = m.M
d:
	dV = m.G1
	Fn4117(m, dV+73845, 786, dV+1880)
	a = m.M
	av = 0
k:
	m.G0 = b + 112
	return av
L:
	az = 0
	I = az
	J = az
	i = bh
	j = 1
	k = az
	l = az
	h = I
	f = J
	v = i
	C = j
	s = k
	e = l
b:
	ec = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[71])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bo == 0 {
		goto am
	}
	ee = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	q = ee
an:
	if q == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bp + 1
ao:
	eg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[72])))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if br == 0 {
		goto ap
	}
	ei = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	aa = ei
aq:
	if aa == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	c = m.Env.PyObject_VectorcallMethod(m, el, b+104, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if c == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	em = m.G31
	if c == em {
		goto Q
	}
	en = m.G30
	if c == en {
		goto Q
	}
	eo = m.G5
	if c != eo {
		goto as
	}
Q:
	ep = m.G31
	bF = base.B2i32(c == ep)
at:
	if bF == 0 {
		goto au
	}
	if e&1 != 0 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aw:
	bH = 1
	if h == 0 {
		I = c
		i = c
		j = e
		k = bH
		l = bH
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bI = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		I = c
		i = c
		j = e
		k = bI
		l = bI
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	bL = 1
	if bK != 0 {
		I = c
		i = c
		j = e
		k = bL
		l = bL
		h = I
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bM = 1
	I = c
	i = c
	j = e
	k = bM
	l = bM
	h = I
	v = i
	C = j
	s = k
	e = l
	goto b
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
az:
	eb = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	u = aS
	w = eb
	goto L
aA:
	if O == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
n:
	d3 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[74])))
	bg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bg {
		bh = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bg + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[74])))
	bh = d5
aB:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aQ = d6
aC:
	P = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if P == 0 {
		goto aD
	}
	d7 = m.G5
	if P != d7 {
		goto ax
	}
aD:
	bi = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bi != 0 {
		aQ = bi
		goto aC
	}
	aR = 0
	Q = aR
	u = aR
	w = aR
	goto L
J:
	if l2 != 1 {
		goto al
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	d = ax
	goto n
K:
	dY = m.G1
	dZ = Fn4188(m, l3, l1+l2<<2, b+104, b+100, l2, aN, dY+73874)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ < 0 {
		goto aA
	}
	if l2 != 0 {
		d = O
		goto n
	}
	if O != 0 {
		d = O
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + 73874
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw + 98896
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, aw+98279, b+80)
	a = m.M
	goto d
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < be {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = be + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto K
o:
	if ad == 0 {
		goto p
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dN {
		goto p
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	if dO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	if af == 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dP {
		goto q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dQ
	if dQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dR {
		goto r
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dS
	if dS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		av = ac
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dT {
		av = ac
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU
	if dU != 0 {
		av = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	av = ac
	goto k
a:
	dM = m.G1
	Fn4117(m, dM+73845, B, dM+1880)
	a = m.M
	ac = 0
	ad = y
	ae = z
	af = A
	goto o
l:
	if V == 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dI {
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dJ
	if dJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		y = W
		z = X
		A = Y
		B = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	y = W
	z = X
	A = Y
	B = Z
	goto a
t:
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dG {
		U = ao
		V = ap
		W = aq
		X = ar
		Y = as
		Z = au
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dH
	if dH != 0 {
		U = ao
		V = ap
		W = aq
		X = ar
		Y = as
		Z = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	U = ao
	V = ap
	W = aq
	X = ar
	Y = as
	Z = au
	goto l
R:
	dz = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = Q
	if aL == 0 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dA {
		goto u
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dB
	if dB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if bb == 0 {
		U = a9
		V = ba
		W = D
		X = E
		Y = F
		Z = bc
		goto l
	}
	ao = a9
	ap = ba
	aq = D
	ar = E
	as = F
	at = bb
	au = bc
	goto t
c:
	if S == 0 {
		goto aG
	}
	eT = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[75])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cU == 0 {
		goto aH
	}
	eV = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, d, cT)
	a = m.M
	x = eV
aI:
	if x != 0 {
		goto aJ
	}
	y = g
	z = o
	A = p
	B = 808
	goto a
S:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = cO
	o = cP
	p = cQ
	S = cR
	T = cS
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = 0
	if N != 0 {
		goto aK
	}
	cb = 0
	G = cb
	n = cb
x:
	ce = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[77])))
	eA = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aU, eA)
	a = m.M
	if ak == 0 {
		goto aL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		r = ak
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf + 1
	r = ak
T:
	if n == r {
		aD = 1
		goto y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	if -1 < eF {
		goto z
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if eG&64 == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eH)+84))
	if -1 < ci {
		goto U
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if eI&64 == 0 {
		goto U
	}
	cj = 1
	if n == r {
		al = cj
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if aV == 0 {
		goto aM
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if 1 <= ck {
		goto aN
	}
	co = 0
aO:
	aD = co
y:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto V
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if N == 0 {
		goto W
	}
	eR = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if eR == G {
		goto W
	}
	eS = m.Env.PyException_SetTraceback(m, N, G)
	a = m.M
W:
	aE = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = N
	if aE == 0 {
		goto A
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if G == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if aD != 0 {
		goto aP
	}
	a6 = 0
	a9 = a6
	ba = a6
	bb = a6
	bc = ah
	goto R
aQ:
	D = c
	E = b8
	F = b9
	K = 0
	L = 1
	ah = ca
	goto g
am:
	ef = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	q = ef
	goto an
e:
	D = v
	E = f
	F = h
	K = s
	L = e
	ah = 793
	goto g
ap:
	ej = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	aa = ej
	goto aq
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto e
	}
	aT = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		bD = aT
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC
aR:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
as:
	bA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bA {
		bF = bA
		goto at
	}
	D = c
	E = f
	F = h
	K = s
	L = e
	ah = 794
	goto g
X:
	goto aQ
Y:
	J = b5
	i = c
	j = e
	k = b6
	l = b7
	f = J
	v = i
	C = j
	s = k
	e = l
	goto b
au:
	if u == 0 {
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto D
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto E
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if w == 0 {
		g = c
		o = f
		p = h
		S = s
		T = e
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		g = c
		o = f
		p = h
		S = s
		T = e
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 == 0 {
		cO = c
		cP = f
		cQ = h
		cR = s
		cS = e
		goto S
	}
	g = c
	o = f
	p = h
	S = s
	T = e
	goto c
av:
	if C&1 != 0 {
		goto aS
	}
	if h != 0 {
		goto aT
	}
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 5786
	eq = m.G27
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, bN+11032, b+32)
	a = m.M
	b8 = f
	b9 = 0
	ca = 802
	goto X
aS:
	if f != 0 {
		goto aU
	}
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU + 76056
	eu = m.G27
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, bU+11032, b+16)
	a = m.M
	b8 = 0
	b9 = h
	ca = 804
	goto X
aT:
	R = m.Env.PyList_New(m, int32(2))
	a = m.M
	if R == 0 {
		D = c
		E = f
		F = h
		K = 0
		L = 1
		ah = 802
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(bP))) = h
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		bR = bP
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	et = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bR = et
aW:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = c
	aA = 1
	ag = 0
	if f == ag {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		J = R
		i = c
		j = e
		k = ag
		l = aA
		f = J
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b5 = R
	b6 = ag
	b7 = aA
	goto Y
aU:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bV <= aB {
		goto Z
	}
	if aB <= bV>>1 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aX:
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB + bX
	ex = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ex+aB<<2))) = c
	b5 = f
	b6 = 0
	b7 = bX
	goto Y
Z:
	bY = 0
	ey = m.Env.PyList_Append(m, f, c)
	a = m.M
	if ey != -1 {
		i = c
		j = e
		k = bY
		l = 1
		v = i
		C = j
		s = k
		e = l
		goto b
	}
	D = c
	E = f
	F = h
	K = bY
	L = 1
	ah = 804
	goto g
aK:
	ai = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cc + 1
aY:
	aj = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aj == 0 {
		G = 0
		n = ai
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		G = aj
		n = ai
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cd + 1
	G = aj
	n = ai
	goto x
aL:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aZ
	}
	eB = m.G11
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cg, eC)
	a = m.M
	if eD == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	ch = Fn4133(m, aU)
	a = m.M
	if ch != 0 {
		r = ch
		goto T
	}
a0:
	a9 = G
	ba = N
	bb = n
	bc = 805
	goto R
z:
	eQ = m.Env.PyErr_GivenExceptionMatches(m, n, r)
	a = m.M
	aD = eQ
	goto y
U:
	if ci&67108864 == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= aZ {
		goto a1
	}
	a5 = 0
aa:
	aD = a5
	goto y
h:
	co = al
	goto aO
aM:
	aY = n
a2:
	if aY == 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cn != r {
		aY = cn
		goto a2
	}
	al = cj
	goto h
aN:
	aW = aV + 16
	aX = ck + -1
a4:
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	cm = base.B2i32(cl == r)
	if cl == r {
		al = cm
		goto h
	}
	if aX != 0 {
		aW = aW + 4
		aX = aX + -1
		goto a4
	}
	al = cm
	goto h
a3:
	eJ = m.G14
	al = base.B2i32(r == eJ)
	goto h
a1:
	a0 = r + 16
	cp = aZ
a5:
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if n == eK {
		goto a6
	}
	cq = cp + -1
	if cq != 0 {
		a0 = a0 + 4
		cp = cq
		goto a5
	}
	a1 = 0
a7:
	ab = *(*int32)(unsafe.Add(a, uint32(r+16+a1<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto i
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if eN&64 == 0 {
		goto i
	}
	aC = 1
	if n == ab {
		am = aC
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if a2 == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if cr < 1 {
		goto i
	}
	a3 = a2 + 16
	cs = cr
a9:
	eO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eO == ab {
		am = aC
		goto j
	}
	ct = cs + -1
	if ct == 0 {
		goto i
	}
	a3 = a3 + 4
	cs = ct
	goto a9
a6:
	a5 = 1
	goto aa
j:
	a5 = am
	goto aa
ba:
	am = 0
	goto j
i:
	cv = a1 + 1
	if cv != aZ {
		a1 = cv
		goto a7
	}
	goto ba
a8:
	a4 = n
bb:
	if a4 == 0 {
		goto bc
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	if cu != ab {
		a4 = cu
		goto bb
	}
	am = aC
	goto j
bc:
	eP = m.G14
	if ab == eP {
		am = aC
		goto j
	}
	goto i
aP:
	aF = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cE
	if aF == cE {
		goto F
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	cH = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = Q
	if aG == 0 {
		goto G
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if u == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if w == 0 {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		g = D
		o = E
		p = F
		S = K
		T = L
		goto c
	}
	cO = D
	cP = E
	cQ = F
	cR = K
	cS = L
	goto S
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	fh = m.G1
	fi = m.G27
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, fh+11032, b)
	a = m.M
	ao = 0
	ap = a8
	aq = g
	ar = dw
	as = dx
	at = a8
	au = dy
	goto t
f:
	e9 = m.G31
	if g == e9 {
		goto ac
	}
	fa = m.G30
	if g == fa {
		goto ac
	}
	fb = m.G5
	if g != fb {
		goto bd
	}
ac:
	fc = m.G31
	df = base.B2i32(g == fc)
be:
	if df != 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
bf:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aJ = m.Env.PyObject_VectorcallMethod(m, fe, b+104, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto ad
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if aJ != 0 {
		goto bg
	}
	y = g
	z = o
	A = p
	B = 813
	goto a
ae:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	goto f
aG:
	if T&1 == 0 {
		goto f
	}
	e0 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[75])))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if c3 == 0 {
		goto bh
	}
	e2 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	t = e2
bi:
	if t != 0 {
		goto bj
	}
	y = g
	z = o
	A = p
	B = 810
	goto a
aH:
	eW = m.Env.PyObject_GetAttr(m, d, cT)
	a = m.M
	x = eW
	goto aI
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cV + 1
bk:
	eX = m.G1
	if p == 0 {
		dv = eX + 5786
		a8 = x
		dw = o
		dx = 0
		dy = 808
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aH = m.Env.PyObject_VectorcallMethod(m, eZ, b+104, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto I
	}
	a7 = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		cY = a7
		goto bl
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX
bl:
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if aH == 0 {
		y = g
		z = o
		A = p
		B = 808
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1
	if c1 == 0 {
		dd = aH
		goto ae
	}
	goto f
bh:
	e3 = m.Env.PyObject_GetAttr(m, d, c2)
	a = m.M
	t = e3
	goto bi
bj:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c4 + 1
bm:
	e4 = m.G1
	if o == 0 {
		dv = e4 + 76056
		a8 = t
		dw = 0
		dx = p
		dy = 810
		goto ab
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[80])))
	an = m.Env.PyBytes_Join(m, e6, o)
	a = m.M
	if an == 0 {
		ao = 0
		ap = t
		aq = g
		ar = o
		as = p
		at = t
		au = 810
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aI = m.Env.PyObject_VectorcallMethod(m, e8, b+104, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto af
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ag:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	if aI == 0 {
		y = g
		z = o
		A = p
		B = 810
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dc
	if dc != 0 {
		goto f
	}
	dd = aI
	goto ae
bd:
	de = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= de {
		df = de
		goto be
	}
	y = g
	z = o
	A = p
	B = 811
	goto a
m:
	ds = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < dt {
		ac = ds
		ad = g
		ae = o
		af = p
		goto o
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = dt + 1
	ac = du
	ad = g
	ae = o
	af = p
	goto o
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bn:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dn
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aK = m.Env.PyObject_VectorcallMethod(m, fg, b+104, int32(-2147483647), dn)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if aK == 0 {
		y = g
		z = o
		A = p
		B = 814
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto m
}
func Fn4517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, q, l, S, n, T, j, r, s, U, V, W, t, b, X int32
	var u, Y, Z, aa, ab, v, ac, ad, ae, af, ag, o, p, w, x, y int32
	var z, e, d, A, B, ah, h, C, D, E, F, G, H, I, J, k int32
	var K, L, f, g, N, O, i, P, Q int32
	var ai int64
	_, _ = aa, ae
	R = m.G0
	c = R - 32
	m.G0 = c
	q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, S, n, T)
	a = m.M
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	b = j
d:
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if X != 0 {
		goto j
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 12530
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, u+63452, c)
	a = m.M
	f = b
	g = 209
a:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		i = g
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
b:
	P = m.G1
	Fn4344(m, P+76205, i, P+1095)
	a = m.M
	Q = 0
k:
	m.G0 = c + 32
	return Q
i:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s == 0 {
		goto e
	}
	U = m.G11
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_GivenExceptionMatches(m, s, V)
	a = m.M
	if W != 0 {
		goto l
	}
	i = 209
	goto b
e:
	t = Fn4347(m, n)
	a = m.M
	if t != 0 {
		b = t
		goto d
	}
	i = 209
	goto b
l:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ab == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = v + 37479
		ac = m.G15
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, v+63452, c+16)
		a = m.M
		f = b
		g = 210
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = m.G43
	if af == ag {
		goto m
	}
	e = b
	d = 0
	A = c + 24
	B = -2147483648
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	ah = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[84])))
	if h == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
p:
	D = m.Env.PyObject_Vectorcall(m, e, A, B, h)
	a = m.M
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if D != 0 {
		Q = D
		goto k
	}
	i = 209
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	e = o
	d = p
	A = c + 20
	B = 1
	goto n
o:
	k = 209
	if d == 0 {
		f = e
		g = k
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		f = e
		g = k
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		f = e
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	g = k
	goto a
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, c2, b, c3, ao, ap, aK, aq, c4, c5, v, X, c6, c7, c8, Y int32
	var aL, ar, aM, Z, aN, c9, aO, aP, w, da, aa, db, dc, dd, aQ, aR int32
	var as, de, aS, aT, aU, aV, aW, aX, c, aY, df, at, dg, J, aZ, a0 int32
	var dh, di, dj, a1, l, dk, dl, au, av, a2, a3, a4, a5, K, x, a6 int32
	var a7, a8, s, a9, ba, bb, bc, bd, ab, dm, dn, i, be, bf, ac, do int32
	var dp, dq, dr, ad, bg, bh, bi, bj, aw, bk, ds, bl, dt, ax, du, L int32
	var bm, bn, dv, dw, dx, bo, n, dy, bp, dz, bq, dA, dB, o, br, bs int32
	var dC, dD, ay, az, bt, bu, bv, bw, N, bx, y, by, dE, bz, d, bA int32
	var bB, bC, bD, bE, O, dF, dG, bF, bG, bH, dH, bI, dI, aA, dJ, P int32
	var bJ, bK, dK, dL, dM, bL, bM, bN, p, dN, dO, aB, aC, bO, bP, bQ int32
	var bR, Q, bS, z, bT, bU, q, bV, bW, bX, bY, A, bZ, b0, b1, dP int32
	var dQ, b2, dR, aD, dS, R, b3, b4, dT, dU, dV, b5, j, dW, b6, dX int32
	var b7, dY, dZ, k, ae, b8, d0, b9, d1, d2, d3, af, ag, ah, ca, d4 int32
	var d5, aE, aF, cb, cc, cd, ce, cf, S, B, cg, ch, ai, ci, cj, ck int32
	var cl, cm, cn, co, aG, cp, d6, cq, d7, aj, d8, cr, cs, ct, cu, T int32
	var d9, ea, eb, ec, cv, cw, U, ed, ee, ef, eg, cx, cy, V, eh, ei int32
	var ej, ek, t, cz, cA, el, em, en, eo, C, cB, ep, eq, er, ak, cC int32
	var cD, cE, cF, D, cG, es, et, eu, al, cH, cI, cJ, cK, E, cL, ev int32
	var ew, am, cM, cN, cO, cP, aH, cQ, ex, cR, cS, e, f, g, h, cT int32
	var F, G, H, I, cU, cV, cW, cX, r, u, cY, cZ, an, c0, c1, W int32
	var ey, aI, ez int64
	_, _, _, _, _ = c8, da, dd, d3, en
	aJ = 0
	c2 = m.G0
	b = c2 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	c3 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	if l3 == aJ {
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
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 70998
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 98896
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, aa+98279, b+32)
	a = m.M
b:
	aX = m.G1
	Fn4709(m, aX+70984, 942, aX+1425)
	a = m.M
	W = 0
e:
	m.G0 = b + 112
	return W
c:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto s
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		W = r
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		W = r
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		W = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = r
	goto e
g:
	if G == 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if I == 0 {
		r = F
		u = H
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		r = F
		u = H
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		r = F
		u = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = F
	u = H
	goto c
a:
	cT = m.G1
	Fn4709(m, cT+70984, e, cT+1425)
	a = m.M
	F = 0
	G = f
	H = g
	I = h
	goto g
t:
	aY = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[88])))
	at = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[89])))
	dg = *(*int32)(unsafe.Add(a, uint32(at)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, df, at, dg)
	a = m.M
	if J == 0 {
		goto aa
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		l = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ + 1
	l = J
u:
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dl = m.G43
	if dk == dl {
		goto ab
	}
	K = l
	x = 0
	a6 = b + 100
	a7 = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	a8 = 0
	s = Fn4697(m, K, a6, a7, a8)
	a = m.M
	if x == a8 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bd + 1
ad:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	i = m.Env.PyObject_VectorcallMethod(m, dn, b+96, int32(-2147483647), ab)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	ac = 976
	if i != 0 {
		goto ae
	}
	e = ac
	f = ab
	g = c
	h = 0
	goto a
x:
	as = 0
	de = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	aS = m.T0[de].(func(*base.Module, int32, int32) int32)(m, Z, as)
	a = m.M
	if aS != 0 {
		c = aS
		goto t
	}
	aT = 942
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= 1073741823 {
		goto af
	}
	e = aT
	f = as
	g = aU
	h = 0
	goto a
ag:
	if v == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
k:
	aM = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[86])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[87])))
	if aN < 1 {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if c9 != 28 {
		goto x
	}
	aO = m.G1
	aP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[87]))) = aP
	w = *(*int32)(unsafe.Add(a, uint32(aO+810052+aP<<2)+2528))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(w))) = aI
	da = m.Env.PyObject_Init(m, w, Z)
	a = m.M
	m.Env.PyObject_GC_Track(m, w)
	a = m.M
	c = w
	goto t
q:
	if l2 != 1 {
		goto Z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	ar = Y
	goto k
r:
	aq = 0
	c4 = m.G1
	c5 = Fn4877(m, l3, l1+l2<<2, b+96, aq, b+92, l2, ao, c4+70998, aq)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c5 < aq {
		goto ag
	}
	if l2 != 0 {
		ar = v
		goto k
	}
	if v != 0 {
		ar = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 70998
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 98896
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, X+98279, b+64)
	a = m.M
	goto b
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	goto r
af:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	e = aT
	f = as
	g = aW
	h = 0
	goto a
y:
	cS = 0
	e = cR
	f = cS
	g = c
	h = cS
	goto a
j:
	cR = 975
	goto y
aa:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aj
	}
	dh = m.G11
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a0, di)
	a = m.M
	if dj == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a1 = Fn4712(m, at)
	a = m.M
	if a1 == 0 {
		goto j
	}
	l = a1
	goto u
ab:
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	K = au
	x = av
	a6 = b + 96
	a7 = 2
	goto ac
ae:
	do = m.G31
	if i == do {
		goto A
	}
	dp = m.G30
	if i == dp {
		goto A
	}
	dq = m.G5
	if i != dq {
		goto am
	}
A:
	dr = m.G31
	bh = base.B2i32(i == dr)
an:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if bh == 0 {
		goto ao
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bk {
		r = aw
		u = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bk + 1
	ds = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = ds
	u = c
	goto c
C:
	e = 979
	f = ab
	g = c
	h = 0
	goto a
d:
	cu = 0
	T = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	ea = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	eb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[88])))
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	cv = Fn4698(m, T+693208, cu, d9, c, ea, eb, ec)
	a = m.M
	if cv != 0 {
		goto ap
	}
	e = 987
	f = d
	g = c
	h = cu
	goto a
D:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto d
l:
	d6 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < cq {
		goto aq
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = cq + 1
aq:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d8
	if aj == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto d
	}
	ct = aj
	goto D
ar:
	aG = 983
	if 1073741823 < ae {
		e = aG
		f = d
		g = c
		h = A
		goto a
	}
	cp = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		e = aG
		f = d
		g = c
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = aG
	f = d
	g = c
	h = A
	goto a
as:
	co = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co == 0 {
		goto at
	}
	e = af
	f = ag
	g = c
	h = 0
	goto a
au:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d5 = m.G43
	if d4 == d5 {
		goto av
	}
	cf = b + 100
	S = k
	B = 0
	cg = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	ez = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(ez, int64(32))
	ch = 0
	ai = Fn4697(m, S, cf, cg, ch)
	a = m.M
	if B == ch {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if ai != 0 {
		goto ax
	}
	e = 983
	f = d
	g = c
	h = 0
	goto a
F:
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ca <= 1073741823 {
		goto as
	}
	e = af
	f = ag
	g = c
	h = 0
	goto a
n:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dO = m.G43
	if dN == dO {
		goto ay
	}
	Q = p
	bS = b + 100
	z = 0
	bT = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	bU = 0
	q = Fn4697(m, Q, bS, bT, bU)
	a = m.M
	if z == bU {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto G
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	A = 0
	if q != 0 {
		goto aA
	}
	e = 982
	f = d
	g = c
	h = A
	goto a
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if bM <= 1073741823 {
		goto aC
	}
	e = ac
	f = 0
	g = c
	h = ad
	goto a
am:
	ad = 0
	bg = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bg < ad {
		goto aB
	}
	bh = bg
	goto an
ao:
	bl = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[94])))
	du = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ax, du)
	a = m.M
	if L == 0 {
		goto aD
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		n = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	n = L
H:
	dy = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[95])))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bq == 0 {
		goto aE
	}
	dA = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	o = dA
aF:
	if o != 0 {
		goto aG
	}
	af = 979
	ag = 0
	ah = n
	goto F
aD:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aH
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bn, dw)
	a = m.M
	if dx == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bo = Fn4712(m, ax)
	a = m.M
	if bo == 0 {
		goto C
	}
	n = bo
	goto H
aE:
	dB = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	o = dB
	goto aF
aG:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dD = m.G43
	if dC == dD {
		goto aI
	}
	N = o
	bx = b + 100
	y = 0
	by = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	bz = 0
	d = Fn4697(m, N, bx, by, bz)
	a = m.M
	if y == bz {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if d != 0 {
		goto aK
	}
	cR = 979
	goto y
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bt + 1
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bu + 1
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	N = ay
	bx = b + 96
	y = az
	by = 2
	goto aJ
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
aN:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bF = m.Env.PyObject_VectorcallMethod(m, dG, b+96, int32(-2147483647), O)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if bF == 0 {
		e = 980
		f = d
		g = c
		h = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	dH = m.G5
	if d == dH {
		goto l
	}
	bI = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[88])))
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[97])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aA, dJ)
	a = m.M
	if P == 0 {
		goto aO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		p = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	p = P
	goto n
aO:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto M
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bK, dL)
	a = m.M
	if dM != 0 {
		goto aP
	}
	e = 982
	f = d
	g = c
	h = O
	goto a
M:
	bL = Fn4712(m, aA)
	a = m.M
	if bL != 0 {
		p = bL
		goto n
	}
	e = 982
	f = d
	g = c
	h = O
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aC:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		e = ac
		f = 0
		g = c
		h = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = ac
	f = 0
	g = c
	h = ad
	goto a
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bO + 1
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bP {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bP + 1
aR:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	Q = aB
	bS = b + 96
	z = aC
	bT = 2
	goto az
aA:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dP = m.G5
	if q == dP {
		goto l
	}
aT:
	b2 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[88])))
	aD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[94])))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aD, dS)
	a = m.M
	if R == 0 {
		goto aU
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		j = R
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b3 + 1
	j = R
P:
	dW = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[98])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b7 == 0 {
		goto aV
	}
	dY = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, j, b6)
	a = m.M
	k = dY
aW:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto ar
	}
	if 1073741823 < ae {
		goto Q
	}
	b8 = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d0 != 0 {
		goto au
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9 + 48320
	d1 = m.G27
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, b9+11032, b+16)
	a = m.M
	af = 983
	ag = d
	ah = k
	goto F
O:
	dQ = m.G5
	if q == dQ {
		goto l
	}
	goto aT
aU:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto R
	}
	dT = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b4, dU)
	a = m.M
	if dV != 0 {
		goto aX
	}
	e = 983
	f = d
	g = c
	h = A
	goto a
R:
	b5 = Fn4712(m, aD)
	a = m.M
	if b5 != 0 {
		j = b5
		goto P
	}
	e = 983
	f = d
	g = c
	h = A
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aV:
	dZ = m.Env.PyObject_GetAttr(m, j, b6)
	a = m.M
	k = dZ
	goto aW
av:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cb + 1
aY:
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cc {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cc + 1
aZ:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cf = b + 96
	S = aE
	B = aF
	cg = 3
	goto aw
ax:
	cm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cm {
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto d
	}
	ct = ai
	goto D
at:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = af
	f = ag
	g = c
	h = 0
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	cw = 0
	U = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	ee = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	ef = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	eg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
	cx = Fn4698(m, U+693224, cw, ed, c, ee, ef, eg)
	a = m.M
	if cx == 0 {
		e = 990
		f = d
		g = c
		h = cw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx
	cy = 0
	V = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[101])))
	ei = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	ej = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88])))
	ek = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[102])))
	t = Fn4698(m, V+693240, cy, eh, c, ei, ej, ek)
	a = m.M
	if t == 0 {
		e = 1003
		f = d
		g = c
		h = cy
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cz == 0 {
		cA = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cA + 48320
		el = m.G27
		em = *(*int32)(unsafe.Add(a, uint32(el)))
		en = m.Env.PyErr_Format(m, em, cA+11032, b)
		a = m.M
		e = 1010
		f = d
		g = c
		h = t
		goto a
	}
	eo = m.G5
	if cz == eo {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cB + 1
a0:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ep
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	ak = m.Env.PyObject_VectorcallMethod(m, er, b+96, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if ak != 0 {
		goto a1
	}
	e = 1011
	f = d
	g = c
	h = t
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cG + 1
a2:
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = es
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	al = m.Env.PyObject_VectorcallMethod(m, eu, b+96, int32(-2147483646), int32(0))
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	if al != 0 {
		goto a3
	}
	e = 1014
	f = d
	g = c
	h = t
	goto a
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cL + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	am = m.Env.PyObject_VectorcallMethod(m, ew, b+96, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto W
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	if am == 0 {
		e = 1015
		f = d
		g = c
		h = t
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto X
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if !(cQ <= 1073741823) {
		F = aH
		G = d
		H = c
		I = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cQ + 1
	ex = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = ex
	G = d
	H = c
	I = t
	goto g
}
func Fn5336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, de, c, aZ, ao, ap, a0, aq, a1, ar, a2, df, dg, a3, dh, a4 int32
	var di, a5, as, a6, dj, a7, dk, a8, at, dl, S, dm, dn, do, T, a9 int32
	var ba, U, bb, bc, V, bd, au, av, aw, be, dp, bf, dq, bg, ax, dr int32
	var bh, ds, bi, e, o, t, bj, ay, bk, az, dt, du, dv, aA, bl, dw int32
	var dx, W, dy, bm, dz, bn, dA, u, dB, bo, bp, bq, dC, dD, dE, X int32
	var br, bs, Y, bt, bu, bv, bw, dF, dG, bx, aB, by, bz, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, B, dP, dQ, f, dR, dS, dT, bA, aC, bB, bC int32
	var bD, dU, dV, dW, dX, dY, dZ, bE, aD, bF, d0, C, d1, D, d2, bG int32
	var d3, bH, E, d4, bI, d5, bJ, bK, bL, d6, b, d, F, d7, bM, d8 int32
	var d9, ea, eb, bN, ec, G, aE, bO, aF, bP, bQ, bR, bS, H, bT, aG int32
	var aH, aI, ed, ee, aJ, bU, ef, aK, eg, bV, l, eh, ei, ej, ek, el int32
	var Z, bW, bX, em, en, eo, bY, ep, eq, bZ, er, aa, aL, ab, es, et int32
	var aM, b0, eu, ac, b1, ev, ew, ex, b2, ey, ez, eA, eB, n, eC, eD int32
	var eE, eF, eG, ad, b3, b4, p, eH, eI, I, b5, ae, v, eJ, r, eK int32
	var b6, eL, eM, eN, J, aN, b7, aO, b8, b9, ca, cb, K, cc, aP, aQ int32
	var aR, eO, eP, aS, cd, eQ, eR, aT, eS, eT, L, ce, af, cf, eU, cg int32
	var eV, ch, eW, eX, ci, eY, cj, eZ, ck, e0, e1, cl, cm, cn, co, e2 int32
	var cp, ag, e3, e4, e5, cq, k, e6, aU, ah, e7, e8, e9, cr, q, ai int32
	var fa, fb, fc, cs, fd, fe, ct, cu, cv, cw, cx, cy, cz, cA, aV, ff int32
	var j, aj, cB, cC, fg, cD, cE, cF, w, aW, N, O, aX, cG, fh, cH int32
	var cI, cJ, fi, cK, cL, cM, cN, cO, cP, fj, fk, P, cQ, cR, ak, cS int32
	var cT, g, h, i, cU, fl, fm, fn, cV, cW, x, cX, cY, cZ, c0, c1 int32
	var s, y, z, c2, c3, c4, c5, al, c6, c7, am, c8, c9, an, da, db int32
	var Q int32
	var fo, fp, fq, fr, dc, aY, dd int64
	var fs, ft, fu, A float64
	_, _, _ = do, dB, dE
	R = 0
	de = m.G0
	c = de - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aZ = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fp
	if l3 == R {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto s
	}
	if ao == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 18367
	dB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	bo = u + 5792
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bo
	if l2 < 1 {
		goto ad
	}
	bp = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	if l2 < 1 {
		goto af
	}
	bq = u + 24710
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, u+98279, c)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if X == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if Y == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	bv = m.G1
	Fn5247(m, bv+18276, 316, bv+910)
	a = m.M
	Q = 0
i:
	m.G0 = c + 112
	return Q
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto H
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c4 {
		goto I
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c5
	if c5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if am == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if an == 0 {
		Q = s
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		Q = s
		goto i
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		Q = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Q = s
	goto i
x:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto J
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if x == 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	c1 = m.G1
	Fn5247(m, c1+18276, 327, c1+910)
	a = m.M
	s = 0
	y = b
	z = d
	goto j
k:
	x = q
	goto x
K:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
L:
	fl = m.G1
	fm = m.G44
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	m.Env.PyErr_SetString(m, fn, fl+52967)
	a = m.M
	goto K
a:
	cU = m.G1
	Fn5247(m, cU+18276, g, cU+910)
	a = m.M
	s = 0
	y = h
	z = i
	goto j
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = m.G35
	if F != d7 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = m.G35
	if bM != d8 {
		goto ai
	}
	ft = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ge(ft, fu) == 0 {
		goto c
	}
b:
	eJ = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[106])))
	eK = m.G5
	if r == eK {
		goto M
	}
	if b == r {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eL = m.G35
	if b6 != eL {
		goto aj
	}
	eM = Fn5337(m, b, r)
	a = m.M
	aT = eM
ak:
	if 0 <= aT {
		cf = aT
		goto N
	}
	g = 325
	h = b
	i = d
	goto a
O:
	d6 = m.G5
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	b = bK
	d = bL
	goto e
z:
	d4 = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bI {
		b = e
		d = E
		goto e
	}
	d5 = m.G5
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = bJ
	if bJ != 0 {
		b = e
		d = E
		goto e
	}
	bK = e
	bL = E
	goto O
m:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G36
	dT = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[107])))
	if dR != dS {
		goto al
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aC&1 == 0 {
		goto am
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		D = f
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
	D = f
P:
	d2 = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bG {
		b = D
		d = f
		goto e
	}
	d3 = m.G5
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = bH
	if bH == 0 {
		bK = D
		bL = f
		goto O
	}
	b = D
	d = f
	goto e
an:
	dQ = m.G5
	if e != dQ {
		b = e
		d = o
		goto e
	}
	f = o
	goto m
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dF = m.G36
	dG = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[107])))
	if bw != dF {
		goto ap
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB&1 == 0 {
		goto aq
	}
	if 1073741823 < az {
		E = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
	E = e
	goto z
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bj + 1
ar:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		az = ay
		goto as
	}
	bk = ay + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	az = bk
as:
	dt = m.G5
	if o != dt {
		goto an
	}
	du = m.G5
	if e != du {
		goto ao
	}
	dv = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[108])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bl {
		W = aA
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bl + 1
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[108])))
	W = dx
at:
	dy = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bm {
		f = W
		goto m
	}
	dz = m.G5
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = bn
	if bn != 0 {
		f = W
		goto m
	}
	dA = m.G5
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	f = W
	goto m
D:
	switch l2 + -1 {
	case 0:
		au = R
		av = 0
		goto Q
	case 1:
		bc = R
		goto R
	case 2:
		goto au
	default:
		goto aa
	}
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if T == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto h
E:
	df = m.G1
	dg = Fn5288(m, l3, l1+l2<<2, c+80, c+56, l2, ao, df+18367)
	a = m.M
	if dg < 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a3 != 0 {
		as = a3
		goto av
	}
	dh = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a4 {
		goto aw
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a4 + 1
aw:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a5
	as = a5
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if a6 != 0 {
		at = a6
		goto ax
	}
	dj = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < a7 {
		goto ay
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = a7 + 1
ay:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a8
	at = a8
ax:
	if l2 != 0 {
		e = at
		o = as
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dl != 0 {
		e = at
		o = as
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S + 18367
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S + 6863
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S + 98896
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, S+98279, c+32)
	a = m.M
	goto s
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	goto E
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aq
	goto F
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	goto G
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = be + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aw
	if av != 0 {
		ax = av
		goto aD
	}
	dp = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < bf {
		goto aE
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = bf + 1
aE:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bg
	ax = bg
aD:
	if au != 0 {
		e = au
		o = ax
		goto n
	}
	dr = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bh {
		goto aF
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = bh + 1
aF:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bi
	e = bi
	o = ax
	goto n
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	au = bc
	av = V
	goto Q
au:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	bc = U
	goto R
ab:
	bo = u + 6863
	goto ac
ad:
	bp = 1
	goto ae
af:
	bq = u + 98896
	goto ag
o:
	dP = m.G5
	if B != 0 {
		E = B
		goto z
	}
	g = 321
	h = e
	i = dP
	goto a
ap:
	dM = m.G35
	if bw != dM {
		goto aI
	}
	fs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dN = m.Env.PyFloat_FromDouble(m, base.F64_mul(fs, float64(4)))
	a = m.M
	B = dN
	goto o
aq:
	if aB&-8 != 8 {
		goto aJ
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB&2 != 0 {
		goto aK
	}
	bz = by
aL:
	dH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bz)<<2)
	a = m.M
	B = dH
	goto o
aJ:
	dI = m.G36
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+48))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	dL = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, bx, e)
	a = m.M
	B = dL
	goto o
aK:
	bz = 0 - by
	goto aL
aI:
	dO = m.Env.PyNumber_Multiply(m, bx, e)
	a = m.M
	B = dO
	goto o
p:
	d1 = m.G5
	if C != 0 {
		D = C
		goto P
	}
	g = 323
	h = d1
	i = f
	goto a
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bC != 0 {
		goto aN
	}
	aD = bE
aO:
	bF = base.I32_div_s(aD, int32(4))
	d0 = m.Env.PyLong_FromLong(m, bF-base.B2i32(aD < bF<<2))
	a = m.M
	C = d0
	goto p
al:
	dZ = m.Env.PyNumber_FloorDivide(m, f, bA)
	a = m.M
	C = dZ
	goto p
am:
	bC = aC & 2
	bD = int32(uint32(aC) >> 3)
	if bD == 1 {
		goto aM
	}
	if bD != 2 {
		goto aP
	}
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	dc = fq<<30 | fr
	if bC != 0 {
		goto aQ
	}
	aY = dc
aR:
	dd = base.I64_div_s(aY, int64(4))
	dU = m.Env.PyLong_FromLongLong(m, dd-base.I64_extend_i32_u(base.B2i32(aY < dd<<2)))
	a = m.M
	C = dU
	goto p
aP:
	dV = m.G36
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+116))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, f, bA)
	a = m.M
	C = dY
	goto p
aQ:
	aY = 0 - dc
	goto aR
aN:
	aD = 0 - bE
	goto aO
c:
	e2 = m.G1
	cp = 327
	ag = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ag == 0 {
		g = cp
		h = b
		i = d
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[109])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e5 = m.G17
	if e4 == e5 {
		k = ag
		goto aS
	}
	cq = Fn5341(m, ag, e3)
	a = m.M
	if cq == 0 {
		g = cp
		h = b
		i = d
		goto a
	}
	k = cq
aS:
	e6 = m.G1
	aU = 0
	ah = m.Env.PyObject_Repr(m, b)
	a = m.M
	if ah == aU {
		x = aU
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[109])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e9 = m.G17
	if e8 == e9 {
		q = ah
		goto aT
	}
	cr = Fn5341(m, ah, e7)
	a = m.M
	if cr == 0 {
		x = aU
		goto x
	}
	q = cr
aT:
	ai = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = k
	cs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = q
	fd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ct = fd + fe + 38
	cu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cv = 25
	cw = 31
	cx = 2
	cy = 7
	cz = cu<<(uint(cv)%32)>>(uint(cw)%32) + int32(uint32(cu)>>(uint(cx)%32))&cy | (cs<<(uint(cv)%32)>>(uint(cw)%32) + int32(uint32(cs)>>(uint(cx)%32))&cy)
	cA = 4
	if cz < cA {
		goto aU
	}
	aV = cA
aV:
	ff = *(*int32)(unsafe.Add(a, uint32(ai+388960+aV<<2)))
	j = m.Env.PyUnicode_New(m, ct, ff)
	a = m.M
	if j == 0 {
		goto k
	}
	aj = aV >> 1
	cB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cB&32 == 0 {
		goto aW
	}
	if cB&64 != 0 {
		goto aX
	}
	cC = 28
aY:
	cD = j + cC
aZ:
	cE = int32(base.Ui32(int32(2147483647)) >> (uint(aj) % 32))
	if cE < ct {
		goto L
	}
	cF = 0
	w = cF
	aW = cF
a0:
	N = *(*int32)(unsafe.Add(a, uint32(c+80+aW)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O == 0 {
		cK = w
		goto a1
	}
	if cE-O < w {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if aX&32 == 0 {
		goto a2
	}
	if aX&64 != 0 {
		goto a3
	}
	cG = 28
a4:
	cH = N + cG
a5:
	if int32(uint32(aX)>>2)&7 != int32(1)<<(uint(aj)%32) {
		goto a6
	}
	cI = O << (uint(aj) % 32)
	if cI == 0 {
		goto A
	}
	base.MemoryCopy(m, int32(int64(cD)+int64(w<<(uint(aj)%32))), cH, cI)
A:
	cK = O + w
a1:
	cL = aW + 4
	if cL != 20 {
		w = cK
		aW = cL
		goto a0
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto S
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	fj = m.G25
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	P = Fn5254(m, fk, c+76, -2147483647)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		goto U
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	ak = 326
	if P == 0 {
		g = ak
		h = b
		i = d
		goto a
	}
	Fn5295(m, P)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		g = ak
		h = b
		i = d
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	if cT != 0 {
		g = ak
		h = b
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = ak
	h = b
	i = d
	goto a
f:
	if v == 0 {
		goto c
	}
	goto b
q:
	v = int32(uint32(ae^-1) >> 31)
	goto f
B:
	if I == 0 {
		goto b
	}
	if G&2 != 0 {
		goto a7
	}
	b5 = I
a8:
	ae = b5
	goto q
a9:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = eH - eI
	goto B
V:
	v = int32(uint32(bY^-1) >> 31)
	goto f
d:
	if 0 <= p {
		v = p
		goto f
	}
	g = 325
	h = b
	i = d
	goto a
g:
	n = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if n != 0 {
		goto ba
	}
	g = 325
	h = b
	i = d
	goto a
ah:
	eb = m.G36
	if F != eb {
		goto bb
	}
	if d == b {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ec = m.G36
	if bN != ec {
		goto bc
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != aE {
		goto bd
	}
	H = int32(uint32(G) >> 3)
be:
	if H == 0 {
		goto b
	}
	if H == 1 {
		goto a9
	}
	bT = H<<2 + 8
	aG = b + bT
	aH = H
	aI = d + bT
bf:
	ed = *(*int32)(unsafe.Add(a, uint32(aI)))
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = ed - ee
	if uint32(aH) < 2 {
		I = aJ
		goto B
	}
	bU = -4
	if aJ == 0 {
		aG = aG + bU
		aH = aH + -1
		aI = aI + bU
		goto bf
	}
	I = aJ
	goto B
ai:
	d9 = m.G36
	if bM != d9 {
		goto g
	}
	ea = Fn5337(m, d, b)
	a = m.M
	p = ea
	goto d
bb:
	em = m.G17
	if F != em {
		goto bg
	}
	if d == b {
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eo = m.G17
	if en != eo {
		goto g
	}
	bY = m.Env.PyUnicode_Compare(m, d, b)
	a = m.M
	if bY != -1 {
		goto V
	}
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto V
	}
	g = 325
	h = b
	i = d
	goto a
bc:
	ef = m.G35
	if bN != ef {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aK) {
		goto bh
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(A, base.F64_convert_i32_s(eg*(1-aK&3))) == 0 {
		goto c
	}
	goto b
bd:
	bO = 3
	aF = G & bO
	bP = aE & bO
	if !(uint32(aF) <= uint32(bP)) {
		ae = -1
		goto q
	}
	if !(uint32(bP) <= uint32(aF)) {
		ae = 1
		goto q
	}
	bQ = 3
	bR = int32(uint32(G) >> (uint(bQ) % 32))
	bS = (bR - int32(uint32(aE)>>(uint(bQ)%32))) * (1 - aF)
	if bS != 0 {
		ae = bS
		goto q
	}
	H = bR
	goto be
bh:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto bi
	}
	if base.F64_le(A, float64(0)) == 0 {
		goto c
	}
	goto b
bi:
	bV = aK & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(bV) {
		goto c
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		goto b
	}
bk:
	l = m.Env.PyObject_RichCompare(m, d, b, int32(5))
	a = m.M
	if l != 0 {
		goto bl
	}
	g = 325
	h = b
	i = d
	goto a
bj:
	if bV == 0 {
		goto b
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bk
bl:
	eh = m.G31
	if l == eh {
		goto W
	}
	ei = m.G30
	if l == ei {
		goto W
	}
	ej = m.G5
	if l != ej {
		goto bm
	}
W:
	ek = m.G31
	Z = base.B2i32(l == ek)
bn:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		p = Z
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		p = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = Z
	goto d
bm:
	el = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Z = el
	goto bn
bg:
	eq = m.G37
	if F != eq {
		goto bo
	}
	if d == b {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	er = m.G37
	if bZ != er {
		goto bp
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa < aL {
		goto bq
	}
	ab = aL
br:
	if ab != 0 {
		goto bs
	}
	if aa == 0 {
		goto c
	}
	goto b
bo:
	ex = m.G38
	if F != ex {
		goto g
	}
	if d == b {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = m.G38
	if b2 != ey {
		goto bt
	}
	ez = Fn5339(m, d, b)
	a = m.M
	v = ez
	goto f
bp:
	ev = m.G38
	if bZ != ev {
		goto g
	}
	ew = Fn5338(m, d, b)
	a = m.M
	v = ew
	goto f
bs:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aM = es - et
	if ab < 2 {
		ac = aM
		goto X
	}
	if aM != 0 {
		ac = aM
		goto X
	}
	b0 = 16
	eu = m.Env.Memcmp(m, d+b0, b+b0, ab)
	a = m.M
	ac = eu
X:
	if ac != 0 {
		goto bu
	}
	b1 = aa - aL
bv:
	if -1 < b1 {
		goto b
	}
	goto c
bq:
	ab = aa
	goto br
bu:
	b1 = ac
	goto bv
bt:
	eA = m.G37
	if b2 != eA {
		goto g
	}
	eB = Fn5340(m, d, b)
	a = m.M
	v = eB
	goto f
ba:
	eC = m.G31
	if n == eC {
		goto Y
	}
	eD = m.G30
	if n == eD {
		goto Y
	}
	eE = m.G5
	if n != eE {
		goto bw
	}
Y:
	eF = m.G31
	ad = base.B2i32(n == eF)
bx:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		p = ad
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		p = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = ad
	goto d
bw:
	eG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ad = eG
	goto bx
a7:
	b5 = 0 - I
	goto a8
l:
	eU = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[113])))
	eV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eV)+76))
	if ch == 0 {
		goto by
	}
	eW = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, t, cg, d)
	a = m.M
	ci = eW
bz:
	if 0 <= ci {
		goto bA
	}
	g = 329
	h = b
	i = d
	goto a
N:
	if cf == 0 {
		goto c
	}
	goto l
r:
	cf = int32(uint32(af^-1) >> 31)
	goto N
C:
	if L == 0 {
		goto l
	}
	if J&2 != 0 {
		goto bB
	}
	ce = L
bC:
	af = ce
	goto r
bD:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	L = eS - eT
	goto C
M:
	eQ = m.Env.PyObject_RichCompare(m, b, r, int32(5))
	a = m.M
	eR = Fn5332(m, eQ)
	a = m.M
	aT = eR
	goto ak
aj:
	eN = m.G36
	if b6 != eN {
		goto M
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if J != aN {
		goto bE
	}
	K = int32(uint32(J) >> 3)
bF:
	if K == 0 {
		goto l
	}
	if K == 1 {
		goto bD
	}
	cc = K<<2 + 8
	aP = r + cc
	aQ = K
	aR = b + cc
bG:
	eO = *(*int32)(unsafe.Add(a, uint32(aR)))
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = eO - eP
	if uint32(aQ) < 2 {
		L = aS
		goto C
	}
	cd = -4
	if aS == 0 {
		aP = aP + cd
		aQ = aQ + -1
		aR = aR + cd
		goto bG
	}
	L = aS
	goto C
bE:
	b7 = 3
	aO = J & b7
	b8 = aN & b7
	if !(uint32(aO) <= uint32(b8)) {
		af = -1
		goto r
	}
	if !(uint32(b8) <= uint32(aO)) {
		af = 1
		goto r
	}
	b9 = 3
	ca = int32(uint32(J) >> (uint(b9) % 32))
	cb = (ca - int32(uint32(aN)>>(uint(b9)%32))) * (1 - aO)
	if cb != 0 {
		af = cb
		goto r
	}
	K = ca
	goto bF
bB:
	ce = 0 - L
	goto bC
by:
	eX = m.Env.PyObject_SetAttr(m, t, cg, d)
	a = m.M
	ci = eX
	goto bz
bA:
	eY = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[114])))
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if ck == 0 {
		goto bH
	}
	e0 = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, t, cj, b)
	a = m.M
	cl = e0
bI:
	if 0 <= cl {
		goto bJ
	}
	g = 330
	h = b
	i = d
	goto a
bH:
	e1 = m.Env.PyObject_SetAttr(m, t, cj, b)
	a = m.M
	cl = e1
	goto bI
bJ:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		s = cm
		y = b
		z = d
		goto j
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	s = co
	y = b
	z = d
	goto j
aU:
	aV = cz
	goto aV
aW:
	fg = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cD = fg
	goto aZ
aX:
	cC = 20
	goto aY
a2:
	fh = *(*int32)(unsafe.Add(a, uint32(N)+28))
	cH = fh
	goto a5
a3:
	cG = 20
	goto a4
a6:
	cJ = 0
	fi = m.Env.PyUnicode_CopyCharacters(m, j, w, N, cJ, O)
	a = m.M
	if fi < cJ {
		goto K
	}
	goto A
	goto A
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, di, c, dj, aM, aN, a0, aO, dk, dl, v, aq, dm, dn, do, ar int32
	var a1, d, dp, a2, dq, a3, dr, as, ds, dt, du, a4, a5, dv, n, a6 int32
	var dw, a7, dx, a8, dy, dz, at, a9, ba, b, bb, dA, dB, bc, dC, bd int32
	var dD, dE, H, be, bf, dF, bg, au, dG, av, bh, dH, dI, dJ, bi, dK int32
	var bj, dL, dM, l, dN, dO, dP, dQ, bk, bl, bm, bn, bo, aw, dR, ax int32
	var bp, dS, dT, dU, bq, dV, br, dW, dX, j, aP, dY, bs, bt, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ay, ea, az, aQ, bu, s, eb int32
	var ec, o, bv, bw, bx, by, aA, bz, ed, ee, bA, bB, ef, bC, eg, bD int32
	var eh, ei, w, U, ej, ek, el, em, bE, en, eo, bF, e, bG, bH, ep int32
	var bI, eq, bJ, er, es, I, bK, bL, et, eu, bM, ev, aR, ew, V, bN int32
	var bO, ex, ey, ez, bP, eA, bQ, eB, bR, eC, eD, J, bS, bT, bU, K int32
	var bV, eE, eF, aB, bW, bX, bY, eG, eH, aC, bZ, b0, b1, eI, p, eJ int32
	var b2, eK, b3, eL, eM, k, b4, b5, eN, b6, eO, b7, eP, eQ, t, b8 int32
	var b9, eR, aS, eS, W, ca, cb, eT, eU, eV, cc, q, eW, cd, eX, ce int32
	var eY, eZ, L, cf, cg, e0, e1, aT, aU, ch, ci, cj, ck, N, X, cl int32
	var cm, cn, i, co, cp, cq, cr, cs, ct, cu, cv, e2, e3, e4, e5, cw int32
	var cx, cy, O, cz, e6, aD, cA, e7, e8, aE, cB, e9, Y, aF, aG, aH int32
	var Z, P, aa, fa, r, fb, x, cC, fc, fd, ab, fe, ff, ac, cD, cE int32
	var cF, cG, cH, fg, cI, cJ, fh, fi, fj, fk, ad, ae, af, ag, cK, cL int32
	var cM, cN, aV, aI, aW, cO, cP, aX, ah, ai, aj, ak, cQ, cR, y, z int32
	var A, cS, cT, al, cU, f, g, h, cV, B, C, D, cW, cX, cY, aJ int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, aK, am, an, ao, c8, aY, Q int32
	var R, S, T, c9, da, E, F, G, db, dc, dd, de, u, aL, df, dg int32
	var dh, ap int32
	var fl int64
	_, _, _ = do, du, fk
	aZ = 0
	di = m.G0
	c = di - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aZ
	dj = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fl
	if l3 == aZ {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto b
	}
	if aM == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + 85637
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as + 98896
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, as+98279, c+16)
	a = m.M
b:
	dh = m.G1
	Fn5456(m, dh+84402, 527, dh+939)
	a = m.M
	ap = 0
f:
	m.G0 = c + 96
	return ap
v:
	if n != 0 {
		goto ag
	}
	a6 = m.G1
	Fn5456(m, a6+84402, 528, a6+939)
	a = m.M
	u = 0
g:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aL == 0 {
		ap = u
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < df {
		ap = u
		goto f
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dg
	if dg != 0 {
		ap = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ap = u
	goto f
ah:
	dv = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	n = dv
	goto v
ai:
	if v == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
l:
	dp = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[116])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a3 == 0 {
		goto ah
	}
	dr = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	n = dr
	goto v
t:
	if l2 != 1 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	d = ar
	goto l
u:
	aO = 0
	dk = m.G1
	dl = Fn5575(m, l3, l1+l2<<2, c+80, aO, c+76, l2, aM, dk+85637, aO)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if dl < aO {
		goto ai
	}
	if l2 != 0 {
		d = v
		goto l
	}
	if v != 0 {
		d = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq + 85637
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aq + 98896
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, aq+98279, c+48)
	a = m.M
	goto b
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aN
	goto u
ag:
	dw = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[117])))
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a8 == 0 {
		goto al
	}
	dy = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, a7)
	a = m.M
	at = dy
am:
	if at != 0 {
		goto an
	}
	B = 528
	C = 0
	D = n
h:
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if cW <= 1073741823 {
		goto ao
	}
	cX = 0
	aK = B
	am = C
	an = cX
	ao = cX
m:
	c8 = m.G1
	Fn5456(m, c8+84402, aK, c8+939)
	a = m.M
	aY = 0
	if am == aY {
		E = an
		F = ao
		G = aY
		goto n
	}
	Q = am
	R = an
	S = ao
	T = aY
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		E = R
		F = S
		G = T
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		E = R
		F = S
		G = T
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = R
	F = S
	G = T
n:
	if F == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if E == 0 {
		u = G
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		u = G
		goto g
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		u = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = G
	goto g
al:
	dz = m.Env.PyObject_GetAttr(m, n, a7)
	a = m.M
	at = dz
	goto am
w:
	aK = c4
	am = c5
	an = c7
	ao = c6
	goto m
x:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	c4 = cZ
	c5 = c0
	c6 = c2
	c7 = c3
	goto w
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b != 0 {
		goto ap
	}
	bb = 0
	ad = 528
	ae = at
	af = bb
	ag = bb
z:
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		c4 = ad
		c5 = b
		c6 = af
		c7 = ag
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL == 0 {
		cZ = ad
		c0 = b
		c1 = ae
		c2 = af
		c3 = ag
		goto x
	}
	aK = ad
	am = b
	an = ag
	ao = af
	goto m
a:
	cV = m.G1
	Fn5456(m, cV+84402, h, cV+939)
	a = m.M
	Q = b
	R = f
	S = g
	T = 0
	goto o
c:
	cU = 0
	f = cU
	g = cU
	h = al
	goto a
i:
	if y == 0 {
		f = z
		g = e
		h = A
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		f = z
		g = e
		h = A
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		f = z
		g = e
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	f = z
	g = e
	h = A
	goto a
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		y = ah
		z = aj
		A = ak
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		y = ah
		z = aj
		A = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = ah
	z = aj
	A = ak
	goto i
A:
	cO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cO {
		goto B
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cP
	if cP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	aX = 0
	if k == aX {
		y = aV
		z = aX
		A = aW
		goto i
	}
	ah = aV
	ai = k
	aj = aX
	ak = aW
	goto q
C:
	aV = 0
	aI = cM
	aW = cN
	goto A
D:
	cM = t
	cN = 537
	goto C
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dA))) = at
	dB = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[118])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bd == 0 {
		goto aq
	}
	dD = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	H = dD
ar:
	if H != 0 {
		goto as
	}
	al = 529
	goto c
aq:
	dE = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	H = dE
	goto ar
as:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	dF = m.G5
	if H != dF {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[125])))
	if bg <= au {
		goto F
	}
	if au <= bg>>1 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au + 1
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dH+au<<2))) = av
j:
	dU = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[120])))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if br == 0 {
		goto av
	}
	dW = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	j = dW
aw:
	if j != 0 {
		goto ax
	}
	al = 533
	goto c
at:
	dJ = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[119])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bj == 0 {
		goto ay
	}
	dL = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	l = dL
az:
	if l != 0 {
		goto aA
	}
	al = 531
	goto c
F:
	dI = m.Env.PyList_Append(m, b, av)
	a = m.M
	if dI != -1 {
		goto j
	}
	al = 530
	goto c
ay:
	dM = m.Env.PyObject_GetAttr(m, d, bi)
	a = m.M
	l = dM
	goto az
aA:
	dN = m.G31
	if l == dN {
		goto G
	}
	dO = m.G30
	if l == dO {
		goto G
	}
	dP = m.G5
	if l != dP {
		goto aB
	}
G:
	dQ = m.G31
	bl = base.B2i32(l == dQ)
aC:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bl == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[129])))
	if bo <= aw {
		goto I
	}
	if aw <= bo>>1 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dS+aw<<2))) = ax
	goto j
aB:
	bk = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto aC
	}
	B = 531
	C = b
	D = l
	goto h
I:
	dT = m.Env.PyList_Append(m, b, ax)
	a = m.M
	if dT != -1 {
		goto j
	}
	al = 532
	goto c
av:
	dX = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	j = dX
	goto aw
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dY = m.G17
	if aP != dY {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= 1073741823 {
		goto aF
	}
	s = j
r:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[122])))
	o = m.Env.PyUnicode_Concat(m, ec, s)
	a = m.M
	if o != 0 {
		goto aG
	}
	bv = 0
	ad = 533
	ae = s
	af = bv
	ag = bv
	goto z
J:
	if 1073741823 < aQ {
		s = az
		goto r
	}
	bu = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		s = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = az
	goto r
aE:
	dZ = m.G36
	if aP != dZ {
		goto aH
	}
	d0 = m.G36
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+44))
	d2 = m.T0[d1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ay = d2
K:
	if ay != 0 {
		goto aI
	}
	B = 533
	C = b
	D = j
	goto h
aF:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	az = j
	aQ = bt
	goto J
aH:
	d3 = m.G35
	if aP == d3 {
		d4 = m.G35
		d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
		d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ay = d6
		goto K
	}
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[121])))
	d9 = m.Env.PyObject_Format(m, j, d8)
	a = m.M
	ay = d9
	goto K
aI:
	ea = *(*int32)(unsafe.Add(a, uint32(j)))
	az = ay
	aQ = ea
	goto J
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if by <= aA {
		goto M
	}
	if aA <= by>>1 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bz + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ed+aA<<2))) = o
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	ef = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[123])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bD == 0 {
		goto aL
	}
	eh = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	w = eh
aM:
	U = 0
	if w != 0 {
		goto aN
	}
	f = U
	g = 0
	h = 534
	goto a
M:
	ee = m.Env.PyList_Append(m, b, o)
	a = m.M
	if ee != -1 {
		goto aK
	}
	B = 533
	C = b
	D = o
	goto h
aL:
	ei = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	w = ei
	goto aM
aN:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[124])))
	el = m.Env.PyObject_GetOptionalAttr(m, w, ek, c+80)
	a = m.M
	if el != 0 {
		goto aO
	}
	em = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bE {
		goto aP
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bE + 1
aP:
	eo = m.G5
	e = eo
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	ep = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[118])))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bJ == 0 {
		goto aR
	}
	er = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	I = er
aS:
	if I != 0 {
		goto aT
	}
	f = U
	g = e
	h = 535
	goto a
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bF != 0 {
		e = bF
		goto aQ
	}
	B = 534
	C = b
	D = w
	goto h
aR:
	es = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	I = es
	goto aS
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	et = m.G5
	if e == et {
		goto Q
	}
	eu = m.G5
	if I == eu {
		goto Q
	}
	bM = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[130])))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[131])))
	ew = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ev, aR, ew)
	a = m.M
	if V == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		p = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bN + 1
	p = V
R:
	eJ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[132])))
	eK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b3 == 0 {
		goto aV
	}
	eL = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	k = eL
aW:
	if k != 0 {
		goto aX
	}
	cM = p
	cN = 536
	goto C
d:
	fb = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[126])))
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cC {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cC + 1
aY:
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[127])))
	ab = m.Env.PyUnicode_Join(m, fd, b)
	a = m.M
	if ab != 0 {
		goto aZ
	}
	ah = 0
	ai = x
	aj = r
	ak = 546
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fa+P<<2))) = Z
	r = aa
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
	Z = Y
	P = aF
	aa = aH
	goto e
Q:
	eA = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[118])))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if bR == 0 {
		goto a0
	}
	eC = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	J = eC
a1:
	if J != 0 {
		goto a2
	}
	f = U
	g = e
	h = 542
	goto a
aU:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto S
	}
	ex = m.G11
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, bO, ey)
	a = m.M
	if ez != 0 {
		goto a3
	}
	f = U
	g = e
	h = 536
	goto a
S:
	bP = Fn5459(m, aR)
	a = m.M
	if bP != 0 {
		p = bP
		goto R
	}
	f = U
	g = e
	h = 536
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a0:
	eD = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	J = eD
	goto a1
a2:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = base.B2i32(K < bU) & base.B2i32(bU>>1 < K)
	eE = m.G5
	if J == eE {
		goto a4
	}
	eF = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[133])))
	if bV == 0 {
		goto a5
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bX < 1073741824 {
		Y = aB
		aF = K
		aG = bX
		aH = bW
		goto k
	}
	Z = aB
	P = K
	aa = bW
	goto e
a4:
	eH = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[125])))
	if bV == 0 {
		goto a6
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b0 < 1073741824 {
		Y = aC
		aF = K
		aG = b0
		aH = bZ
		goto k
	}
	Z = aC
	P = K
	aa = bZ
	goto e
a5:
	bY = 0
	eG = m.Env.PyList_Append(m, b, aB)
	a = m.M
	if eG != -1 {
		r = bY
		goto d
	}
	f = bY
	g = e
	h = 543
	goto a
a6:
	b1 = 0
	eI = m.Env.PyList_Append(m, b, aC)
	a = m.M
	if eI != -1 {
		r = b1
		goto d
	}
	f = b1
	g = e
	h = 545
	goto a
aV:
	eM = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	k = eM
	goto aW
aX:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	eN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[120])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b7 == 0 {
		goto a7
	}
	eP = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, d, b6)
	a = m.M
	t = eP
a8:
	if t != 0 {
		goto a9
	}
	b8 = 0
	ah = b8
	ai = k
	aj = b8
	ak = 537
	goto q
a7:
	eQ = m.Env.PyObject_GetAttr(m, d, b6)
	a = m.M
	t = eQ
	goto a8
a9:
	b9 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[130])))
	aS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[134])))
	eS = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aS, eS)
	a = m.M
	if W == 0 {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ca + 1
	q = W
V:
	eW = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[135])))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if ce == 0 {
		goto bb
	}
	eY = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, q, cd)
	a = m.M
	L = eY
bc:
	if L != 0 {
		goto bd
	}
	aV = q
	aI = t
	aW = 537
	goto A
ba:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto be
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cb, eU)
	a = m.M
	if eV == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cc = Fn5459(m, aS)
	a = m.M
	if cc == 0 {
		goto D
	}
	q = cc
	goto V
bb:
	eZ = m.Env.PyObject_GetAttr(m, q, cd)
	a = m.M
	L = eZ
	goto bc
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G43
	if e0 == e1 {
		goto bf
	}
	N = 0
	X = k
	cl = c + 80 | 4
	cm = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	cn = 0
	i = Fn5445(m, X, cl, cm, cn)
	a = m.M
	if N == cn {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	if i != 0 {
		goto bh
	}
	f = 0
	g = e
	h = 536
	goto a
bf:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ch {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ch + 1
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ci + 1
bj:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	N = aU
	X = aT
	cl = c + 80
	cm = 4
	goto bg
bh:
	e2 = m.G31
	if i == e2 {
		goto ab
	}
	e3 = m.G30
	if i == e3 {
		goto ab
	}
	e4 = m.G5
	if i != e4 {
		goto bk
	}
ab:
	e5 = m.G31
	cx = base.B2i32(i == e5)
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cz = base.B2i32(O < cy) & base.B2i32(cy>>1 < O)
	if cx == 0 {
		goto bm
	}
	e6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[136])))
	if cz == 0 {
		goto bn
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= cA {
		Z = aD
		P = O
		aa = i
		goto e
	}
	Y = aD
	aF = O
	aG = cA
	aH = i
	goto k
bk:
	cw = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto bl
	}
	f = i
	g = e
	h = 538
	goto a
bm:
	e8 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[137])))
	if cz == 0 {
		goto bo
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cB < 1073741824 {
		Y = aE
		aF = O
		aG = cB
		aH = i
		goto k
	}
	Z = aE
	P = O
	aa = i
	goto e
bn:
	e7 = m.Env.PyList_Append(m, b, aD)
	a = m.M
	if e7 != -1 {
		r = i
		goto d
	}
	f = i
	g = e
	h = 539
	goto a
bo:
	e9 = m.Env.PyList_Append(m, b, aE)
	a = m.M
	if e9 != -1 {
		r = i
		goto d
	}
	f = i
	g = e
	h = 541
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ab
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	ac = m.Env.PyObject_VectorcallMethod(m, ff, c+80, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	if ac == 0 {
		f = r
		g = e
		h = 546
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fg = m.G17
	if cH == fg {
		Q = b
		R = r
		S = e
		T = ac
		goto o
	}
	cI = m.G5
	if ac == cI {
		Q = b
		R = r
		S = e
		T = cI
		goto o
	}
	cJ = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 24846
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fh
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, cJ+24481, c)
	a = m.M
	ad = 546
	ae = ac
	af = e
	ag = r
	goto z
ao:
	cY = cW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cY
	aJ = 0
	if cY != 0 {
		aK = B
		am = C
		an = aJ
		ao = aJ
		goto m
	}
	cZ = B
	c0 = C
	c1 = D
	c2 = aJ
	c3 = aJ
	goto x
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, dz, b, bs, ax, bt, aT, bu, aU, bv, aV, bw, dA, dB, aW, bx int32
	var aX, by, aY, bz, ay, dC, dD, dE, dF, dG, bA, bB, aZ, a0, dH, a1 int32
	var a2, E, F, dI, dJ, dK, dL, bC, dM, c, f, a3, a4, bD, dN, dO int32
	var a5, dP, dQ, dR, dS, dT, bE, bF, bG, dU, U, dV, bH, dW, dX, dY int32
	var dZ, d0, a6, bI, d1, d2, d3, d4, a7, d5, d6, d7, d8, v, az, aA int32
	var bJ, bK, w, G, V, aB, a8, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, d, d9, a9, ea, eb, ec, ed, ee, ef, eg, u, e int32
	var ba, bY, bZ, b0, eh, bb, ei, W, b1, b2, ej, ek, el, b3, h, b4 int32
	var em, bc, en, X, b5, b6, eo, ep, eq, b7, x, Y, b8, b9, ca, er int32
	var es, bd, be, cb, cc, cd, ce, H, Z, cf, cg, j, ch, ci, cj, ck int32
	var cl, cm, cn, et, bf, eu, aa, co, cp, ev, ew, ex, cq, k, ey, ez int32
	var bg, bh, cr, cs, ct, cu, ab, cv, I, cw, y, cx, cy, cz, cA, J int32
	var ac, bi, cB, eA, bj, eB, ad, cC, cD, eC, eD, eE, cE, g, cF, eF int32
	var bk, eG, ae, cG, cH, eH, eI, eJ, cI, z, af, cJ, cK, eK, eL, bl int32
	var bm, cL, cM, cN, cO, ag, K, cP, cQ, bn, cR, cS, cT, cU, cV, cW int32
	var cX, cY, ah, cZ, c0, aC, l, n, o, i, p, q, r, s, c1, c2 int32
	var bo, L, N, O, P, Q, R, S, c3, c4, ai, aj, ak, al, am, an int32
	var aD, aE, aF, aG, aH, aI, c5, c6, A, ao, ap, aJ, B, c7, c8, c9 int32
	var da, db, bp, aK, aL, dc, aq, ar, as, dd, de, C, D, df, dg, at int32
	var T, dh, di, dj, dk, t, aM, dl, dm, aN, dn, do, aO, dp, dq, au int32
	var aP, eM, eN, eO, aQ, dr, ds, aR, dt, du, aS, dv, dw, dx, av int32
	var eP, eQ int64
	var eR, bq, eS, eT, eU, dy, aw, eV, eW float64
	_, _ = dE, eO
	br = 0
	dz = m.G0
	b = dz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bs = m.G1
	eP = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eQ
	if l3 == br {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto f
	}
	if ax == 0 {
		goto A
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 75386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 24710
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ay+98279, b)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aR == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	dx = m.G1
	Fn5999(m, dx+75377, 99, dx+864)
	a = m.M
	av = 0
h:
	m.G0 = b + 96
	return av
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aQ == 0 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dr {
		goto g
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ds
	if ds != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 75386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 24710
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aP+98279, b+32)
	a = m.M
	goto f
ao:
	au = F + 2
	goto b
ap:
	au = F + 3
	goto b
aq:
	au = l2 + a0
	goto b
i:
	dM = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[140])))
	if f == a3 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = m.G35
	if bD != dN {
		goto ar
	}
	eR = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bq = eR
E:
	bG = base.F64_eq(bq, float64(0))
as:
	if bG != 0 {
		goto D
	}
	dU = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[141])))
	dV = m.G5
	if U == dV {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = m.G35
	if bH != dW {
		goto at
	}
	eS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eT = *(*float64)(unsafe.Add(a, uint32(U)+8))
	if base.F64_le(eS, eT) != 0 {
		goto r
	}
au:
	w = Fn6041(m, c, f)
	a = m.M
	if w != 0 {
		goto av
	}
	T = 105
c:
	dh = m.G1
	Fn5999(m, dh+75377, T, dh+864)
	a = m.M
	t = 0
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aM == 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		av = t
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dp {
		av = t
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dq
	if dq != 0 {
		av = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	av = t
	goto h
G:
	bA = 3
	bB = l2 & bA
	if bB == bA {
		a2 = l2
		goto aw
	}
	aZ = b + 64 + l2<<2
	a0 = 0
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dH == 0 {
		goto aq
	}
	a1 = a0 + 1
	if bB^a1 != 3 {
		aZ = aZ + 4
		a0 = a1
		goto ax
	}
	a2 = l2 + a1
aw:
	if uint32(l2) < 3 {
		goto i
	}
	E = b + 64 + a2<<2
	F = a2
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if dI == 0 {
		au = F
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dJ != 0 {
		goto az
	}
	au = F + 1
	goto b
al:
	dF = m.G1
	dG = Fn6039(m, l3, bt, b+80, b+64, l2, ax, dF+75386)
	a = m.M
	if dG < 0 {
		goto f
	}
	goto G
A:
	if l2 != 3 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = by + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	goto i
B:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	dA = m.G1
	dB = Fn6039(m, l3, bt, b+80, b+64, l2, ax, dA+75386)
	a = m.M
	if dB < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto G
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	goto B
am:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	goto C
az:
	dK = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dK == 0 {
		goto ao
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dL == 0 {
		goto ap
	}
	bC = F + 4
	if bC != 3 {
		E = E + 16
		F = bC
		goto ay
	}
	goto i
aG:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = c
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = c
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = c
	t = at
	goto d
D:
	at = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if at != 0 {
		goto aG
	}
	T = 101
	goto c
H:
	bF = Fn6050(m, bE)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto as
	}
	T = 100
	goto c
aK:
	dT = m.Env.PyObject_RichCompare(m, f, a3, int32(2))
	a = m.M
	bE = dT
	goto H
aL:
	dQ = m.G35
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+100))
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, a3, f, 2)
	a = m.M
	bE = dS
	goto H
ar:
	dO = m.G36
	if bD != dO {
		goto aK
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a5&1 != 0 {
		bq = float64(0)
		goto E
	}
	if 15 < uint32(a5) {
		goto aL
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = base.F64_convert_i32_s(dP * (1 - a5&2))
	goto E
j:
	if D == 0 {
		t = C
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		t = C
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		t = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = C
	goto d
u:
	dd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dd {
		C = aq
		D = as
		goto j
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = de
	if de != 0 {
		C = aq
		D = as
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	C = aq
	D = as
	goto j
k:
	dc = m.G1
	Fn5999(m, dc+75377, aK, dc+864)
	a = m.M
	aq = 0
	ar = d
	as = aL
	goto u
l:
	if A == 0 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto w
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = da
	if da != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	db = m.G1
	Fn5999(m, db+75377, aJ, db+864)
	a = m.M
	bp = 0
	if ao == bp {
		C = bp
		D = ap
		goto j
	}
	aq = bp
	ar = ao
	as = ap
	goto u
I:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		A = aD
		ao = aF
		ap = aG
		aJ = aH
		B = aI
		goto l
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		A = aD
		ao = aF
		ap = aG
		aJ = aH
		B = aI
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	A = aD
	ao = aF
	ap = aG
	aJ = aH
	B = aI
	goto l
m:
	if aj == 0 {
		A = ai
		ao = ak
		ap = al
		aJ = am
		B = an
		goto l
	}
	aD = ai
	aE = aj
	aF = ak
	aG = al
	aH = am
	aI = an
	goto I
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c3 {
		ai = L
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c4
	if c4 != 0 {
		ai = L
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ai = L
	aj = O
	ak = P
	al = Q
	am = R
	an = S
	goto m
J:
	bo = 0
	L = bo
	N = h
	O = bo
	P = d
	Q = e
	R = 107
	S = bo
	goto n
a:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if n == 0 {
		ai = l
		aj = o
		ak = p
		al = q
		am = r
		an = s
		goto m
	}
	L = l
	N = n
	O = o
	P = p
	Q = q
	R = r
	S = s
	goto n
e:
	d9 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[142])))
	ea = m.G5
	if a9 == ea {
		goto aM
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G35
	if eb != ec {
		goto aN
	}
	eV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eW = *(*float64)(unsafe.Add(a, uint32(a9)+8))
	ed = m.Env.PyFloat_FromDouble(m, base.F64_mul(eV, eW))
	a = m.M
	u = ed
L:
	if u != 0 {
		goto aO
	}
	aK = 106
	aL = 0
	goto k
M:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	d = bX
	goto e
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bU {
		d = aB
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	if bV != 0 {
		d = aB
		goto e
	}
	bW = G
	bX = aB
	goto M
O:
	bR = 0
	l = bL
	n = bM
	o = bN
	i = bO
	p = bR
	q = bR
	r = bP
	s = bQ
	goto a
r:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d1 = m.G35
	d2 = m.G1
	if bI != d1 {
		goto aQ
	}
	eU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aw = eU
o:
	d8 = m.Env.PyFloat_FromDouble(m, base.F64_add(aw, float64(1)))
	a = m.M
	v = d8
aR:
	if v != 0 {
		goto aS
	}
	T = 103
	goto c
P:
	if 0 <= a6 {
		goto aT
	}
	T = 102
	goto c
F:
	dZ = m.Env.PyObject_RichCompare(m, c, U, int32(1))
	a = m.M
	d0 = Fn6050(m, dZ)
	a = m.M
	a6 = d0
	goto P
at:
	dX = m.G36
	if bH != dX {
		goto F
	}
	if c == U {
		goto r
	}
	dY = Fn6056(m, c, U)
	a = m.M
	a6 = dY
	goto P
aT:
	if a6 == 0 {
		goto au
	}
	goto r
aQ:
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[143])))
	d4 = m.G36
	if bI != d4 {
		goto aU
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7&1 != 0 {
		aw = float64(0)
		goto o
	}
	if 15 < uint32(a7) {
		goto aV
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = base.F64_convert_i32_s(d5 * (1 - a7&2))
	goto o
aU:
	d7 = m.Env.PyNumber_Add(m, d3, f)
	a = m.M
	v = d7
	goto aR
aV:
	dy = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(dy, float64(-1)) != 0 {
		aw = dy
		goto o
	}
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		aw = float64(-1)
		goto o
	}
	T = 103
	goto c
aS:
	az = Fn6070(m, c, v)
	a = m.M
	if az == 0 {
		aA = 0
		bL = aA
		bM = aA
		bN = aA
		bO = v
		bP = 103
		bQ = aA
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		d = az
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK == 0 {
		bW = v
		bX = az
		goto M
	}
	d = az
	goto e
av:
	G = Fn6070(m, c, f)
	a = m.M
	if G == 0 {
		V = 0
		L = V
		N = w
		O = V
		P = V
		Q = V
		R = 105
		S = V
		goto n
	}
	aB = Fn6042(m, w, G)
	a = m.M
	if aB != 0 {
		goto aP
	}
	a8 = 0
	bL = a8
	bM = w
	bN = a8
	bO = G
	bP = 105
	bQ = a8
	goto O
aM:
	ef = m.G5
	eg = m.Env.PyNumber_Multiply(m, ef, c)
	a = m.M
	u = eg
	goto L
aN:
	ee = Fn6040(m, a9, c)
	a = m.M
	u = ee
	goto L
aO:
	e = Fn6042(m, u, d)
	a = m.M
	if e == 0 {
		ba = 0
		aD = ba
		aE = u
		aF = d
		aG = ba
		aH = 106
		aI = ba
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	b0 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[144])))
	bb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[145])))
	ei = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eh, bb, ei)
	a = m.M
	if W == 0 {
		goto aW
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		h = W
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b1 + 1
	h = W
R:
	b4 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[144])))
	bc = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[146])))
	en = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, em, bc, en)
	a = m.M
	if X == 0 {
		goto aX
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b5 {
		x = X
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b5 + 1
	x = X
S:
	Y = Fn6041(m, a4, x)
	a = m.M
	if Y != 0 {
		goto aY
	}
	b8 = 0
	L = x
	N = h
	O = b8
	P = d
	Q = e
	R = 107
	S = b8
	goto n
aW:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto T
	}
	ej = m.G11
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, b2, ek)
	a = m.M
	if el != 0 {
		goto aZ
	}
	aK = 107
	aL = e
	goto k
T:
	b3 = Fn6071(m, bb)
	a = m.M
	if b3 != 0 {
		h = b3
		goto R
	}
	aK = 107
	aL = e
	goto k
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aX:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto a0
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b6, ep)
	a = m.M
	if eq == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b7 = Fn6071(m, bc)
	a = m.M
	if b7 == 0 {
		goto J
	}
	x = b7
	goto S
aY:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	er = *(*int32)(unsafe.Add(a, uint32(h)+4))
	es = m.G43
	if er == es {
		goto a1
	}
	H = 0
	Z = h
	cf = b + 80 | 4
	cg = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	j = Fn6019(m, Z, cf, cg)
	a = m.M
	if H == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if j != 0 {
		goto a3
	}
	aK = 107
	aL = e
	goto k
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cb + 1
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cc + 1
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto X
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	H = be
	Z = bd
	cf = b + 80
	cg = 4
	goto a2
a3:
	cn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[144])))
	bf = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[145])))
	eu = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, et, bf, eu)
	a = m.M
	if aa == 0 {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		k = aa
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = co + 1
	k = aa
Y:
	ey = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ez = m.G43
	if ey == ez {
		goto a7
	}
	ab = k
	cv = b + 80 | 4
	I = 0
	cw = -2147483645
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	y = Fn6019(m, ab, cv, cw)
	a = m.M
	if I == 0 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	J = 107
	ac = 0
	if y != 0 {
		goto a9
	}
	bi = 0
	l = bi
	n = bi
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = bi
	goto a
aa:
	aC = 0
	l = aC
	n = aC
	o = aC
	i = j
	p = d
	q = e
	r = 107
	s = aC
	goto a
a6:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ba
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, cp, ew)
	a = m.M
	if ex == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cq = Fn6071(m, bf)
	a = m.M
	if cq == 0 {
		goto aa
	}
	k = cq
	goto Y
a7:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cr + 1
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cs + 1
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto ab
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	ab = bg
	cv = b + 80
	I = bh
	cw = 4
	goto a8
a9:
	cB = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[144])))
	bj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[145])))
	eB = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eA, bj, eB)
	a = m.M
	if ad == 0 {
		goto bd
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		g = ad
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC + 1
	g = ad
ac:
	cF = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[144])))
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[146])))
	eG = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eF, bk, eG)
	a = m.M
	if ae == 0 {
		goto be
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		z = ae
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG + 1
	z = ae
ad:
	af = Fn6042(m, a4, z)
	a = m.M
	if af == 0 {
		l = g
		n = y
		o = ac
		i = j
		p = d
		q = e
		r = J
		s = z
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eL = m.G43
	if eK == eL {
		goto bf
	}
	ag = g
	K = 0
	cP = b + 80 | 4
	cQ = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bn = Fn6019(m, ag, cP, cQ)
	a = m.M
	if K == 0 {
		goto z
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	cX = 0
	if bn != 0 {
		goto bh
	}
	cY = 0
	l = cY
	n = y
	o = cY
	i = j
	p = d
	q = e
	r = J
	s = cX
	goto a
ah:
	l = 0
	n = y
	o = cZ
	i = j
	p = d
	q = e
	r = J
	s = c0
	goto a
ai:
	cZ = ac
	c0 = 0
	goto ah
bd:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bi
	}
	eC = m.G11
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cD, eD)
	a = m.M
	if eE == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cE = Fn6071(m, bj)
	a = m.M
	if cE == 0 {
		goto ai
	}
	g = cE
	goto ac
be:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto aj
	}
	eH = m.G11
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cH, eI)
	a = m.M
	if eJ != 0 {
		goto bj
	}
	l = g
	n = y
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = 0
	goto a
aj:
	cI = Fn6071(m, bk)
	a = m.M
	if cI != 0 {
		z = cI
		goto ad
	}
	l = g
	n = y
	o = ac
	i = j
	p = d
	q = e
	r = J
	s = 0
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bf:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cL + 1
bk:
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cM + 1
bl:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto ak
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	ag = bl
	K = bm
	cP = b + 80
	cQ = 4
	goto bg
bh:
	ah = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ah == 0 {
		cZ = bn
		c0 = cX
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = j
	aq = ah
	ar = d
	as = e
	goto u
}
func Fn6423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cT, b, cU, am, an, aP, cV, aQ, cW, o, V, cX, cY, cZ, W int32
	var aR, c, ao, c0, aS, c1, aT, c2, X, c3, c4, c5, aU, aV, c6, p int32
	var aW, c7, ap, c8, G, aX, aY, c9, da, db, aZ, q, a0, a1, a2, a3 int32
	var a4, dc, Y, dd, a5, de, df, H, dg, a6, dh, a7, di, dj, Z, r int32
	var dk, a8, dl, dm, dn, a9, do, dp, dq, ba, dr, ds, j, s, n, dt int32
	var bb, bc, t, du, bd, be, bf, d, dv, bg, bh, u, bi, bj, bk, aa int32
	var dw, v, bl, dx, ab, aq, bm, bn, bo, bp, I, C, bq, br, bs, J int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, K, dy, ar, w, dz, bC, as int32
	var bD, at, bE, dA, ac, x, y, dB, bF, dC, bG, dD, dE, z, au, av int32
	var bH, dF, aw, dG, L, bI, bJ, dH, dI, dJ, ax, D, bK, bL, bM, bN int32
	var bO, bP, dK, ad, dL, bQ, dM, dN, E, ay, dO, bR, dP, bS, dQ, dR int32
	var ae, A, dS, bT, dT, dU, dV, bU, dW, dX, az, dY, bV, dZ, d0, i int32
	var N, aA, bW, d1, aB, d2, O, bX, bY, d3, d4, d5, aC, P, bZ, b0 int32
	var b1, b2, b3, d6, aD, d7, Q, b4, b5, d8, d9, ea, aE, b6, b7, eb int32
	var ec, b8, b9, ed, ee, R, ca, cb, cc, cd, ce, cf, ef, aF, cg, eg int32
	var eh, ei, aG, ch, ej, ek, B, ci, af, cj, ck, cl, cm, cn, co, el int32
	var cp, em, cq, en, eo, ep, cr, eq, er, es, et, F, cs, ct, cu, cv int32
	var aH, aI, cw, g, h, eu, ev, cx, aJ, aK, aL, S, l, cy, cz, cA int32
	var cB, ew, ex, ey, ez, eA, aM, cC, cD, eB, aN, cE, cF, cG, e, f int32
	var ag, cH, cI, ah, ai, cJ, cK, T, aj, cL, cM, ak, cN, cO, cP, k int32
	var al, cQ, cR, cS, U int32
	var eC int64
	_, _ = cZ, c5
	aO = 0
	cT = m.G0
	b = cT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	cU = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(cU)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	if l3 == aO {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto c
	}
	if am == 0 {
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
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 9734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 98896
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, X+98279, b)
	a = m.M
c:
	cS = m.G1
	Fn6214(m, cS+9702, 566, cS+2050)
	a = m.M
	U = 0
f:
	m.G0 = b + 80
	return U
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if p != 0 {
		goto Y
	}
	T = 580
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto i
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	cP = m.G1
	Fn6214(m, cP+9702, T, cP+2050)
	a = m.M
	k = 0
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		U = k
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cQ {
		U = k
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cR
	if cR != 0 {
		U = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = k
	goto f
Z:
	c6 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	p = c6
	goto u
aa:
	if o == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	c0 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[148])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aT == ao {
		goto Z
	}
	c2 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	p = c2
	goto u
s:
	if l2 != 1 {
		goto X
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aR + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	c = W
	goto j
t:
	cV = m.G1
	aQ = 0
	cW = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, am, cV+9734, aQ)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cW < aQ {
		goto aa
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 9734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 98896
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, V+98279, b+32)
	a = m.M
	goto c
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto t
Y:
	aW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[149])))
	ap = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[150])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ap, c8)
	a = m.M
	if G == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		q = G
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
	q = G
v:
	a0 = Fn6361(m, p, q)
	a = m.M
	if 0 <= a0 {
		goto ae
	}
	e = q
	f = 580
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if e == 0 {
		T = f
		goto g
	}
	ah = e
	ai = f
af:
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		T = ai
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		T = ai
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	T = ai
	goto g
w:
	e = 0
	f = 580
	goto a
ad:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ag
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, aY, da)
	a = m.M
	if db == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aZ = Fn6217(m, ap)
	a = m.M
	if aZ == 0 {
		goto w
	}
	q = aZ
	goto v
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a0 == 0 {
		goto ah
	}
	dd = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[151])))
	if Y == 0 {
		goto ai
	}
	de = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	H = de
aj:
	if H != 0 {
		goto ak
	}
	e = 0
	f = 581
	goto a
ah:
	dq = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[152])))
	if Y == 0 {
		goto al
	}
	dr = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	j = dr
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	s = 0
	n = 584
	if j == s {
		e = s
		f = n
		goto a
	}
	dt = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[153])))
	t = m.Env.X_PyType_Lookup(m, bb, bc)
	a = m.M
	if t == 0 {
		goto an
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(du)+136))
	if bd != 0 {
		goto ao
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		d = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
	d = t
z:
	dv = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[154])))
	u = m.Env.X_PyType_Lookup(m, bg, bh)
	a = m.M
	if u == 0 {
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+136))
	if bj != 0 {
		goto aq
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	v = u
	bl = bi
as:
	dx = m.G43
	if bl == dx {
		goto at
	}
	I = v
	C = 0
	bq = b + 60
	br = -2147483648
au:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	J = Fn6204(m, I, bq, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	if C == bs {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	if J == bx {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(K)+92))
	ar = dy
av:
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	if w == 0 {
		goto aw
	}
	dz = m.G5
	if w != dz {
		goto ax
	}
aw:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bC != 0 {
		ar = bC
		goto av
	}
	as = 0
	ac = as
	x = as
	y = as
ay:
	dB = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[148])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bG == 0 {
		goto az
	}
	dD = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	z = dD
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	au = 587
	av = 0
	if z == av {
		g = av
		h = au
		goto b
	}
	bH = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[149])))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[150])))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aw, dG)
	a = m.M
	if L == 0 {
		goto aB
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	D = L
aD:
	bK = Fn6361(m, z, D)
	a = m.M
	if 0 <= bK {
		goto aE
	}
	g = D
	h = au
b:
	Fn6185(m, g)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6185(m, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6185(m, ev)
	a = m.M
	cx = m.G1
	Fn6214(m, cx+9702, h, cx+2050)
	a = m.M
	Fn6345(m, K, b+68, b+72, b+76)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	S = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if S == 0 {
		goto n
	}
	l = Fn6211(m, d, S)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if l == 0 {
		goto n
	}
	ew = m.G31
	if l == ew {
		goto F
	}
	ex = m.G30
	if l == ex {
		goto F
	}
	ey = m.G5
	if l != ey {
		goto aF
	}
F:
	ez = m.G31
	aM = base.B2i32(l == ez)
aG:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if aM < 0 {
		goto n
	}
	if aM != 0 {
		goto aH
	}
	eB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, eB, aJ, aK, aL)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
n:
	Fn6346(m, K, x, ac, y)
	a = m.M
	e = 0
	f = n
	goto a
ai:
	df = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	H = df
	goto aj
ak:
	dg = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[155])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a7 == 0 {
		goto aI
	}
	di = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	Z = di
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	if Z != 0 {
		goto aK
	}
	ah = H
	ai = 581
	goto af
aI:
	dj = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	Z = dj
	goto aJ
aK:
	r = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		e = H
		f = 581
		goto a
	}
	dk = m.G31
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a8 {
		goto aL
	}
	dl = m.G31
	*(*int32)(unsafe.Add(a, uint32(dl))) = a8 + 1
aL:
	dm = m.G31
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = dm
	dn = m.G30
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < a9 {
		goto aM
	}
	do = m.G30
	*(*int32)(unsafe.Add(a, uint32(do))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = H
	dp = m.G30
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = dp
	k = r
	goto d
al:
	ds = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	j = ds
	goto am
o:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = cw
	g = cw
	h = aI
	goto b
e:
	ci = *(*int32)(unsafe.Add(a, uint32(K)+92))
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ac
	if af == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if x == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	el = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[156])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(em)+64))
	if cq != 0 {
		goto aN
	}
	en = m.Env.PyObject_Call(m, d, cp, int32(0))
	a = m.M
	F = en
H:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if F != 0 {
		goto aO
	}
	e = 0
	f = n
	goto a
J:
	ei = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[157])))
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ch {
		B = aG
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch + 1
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[157])))
	B = ek
	goto e
K:
	ca = 0
	cb = Fn6361(m, i, R)
	a = m.M
	if cb < ca {
		g = ca
		h = N
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if cb != 0 {
		goto J
	}
	ef = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[158])))
	cg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cg {
		B = aF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cg + 1
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[158])))
	B = eh
	goto e
an:
	ed = m.G4
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetObject(m, ee, bc)
	a = m.M
	e = s
	f = n
	goto a
ao:
	bf = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, t, j, bb)
	a = m.M
	if bf == 0 {
		e = s
		f = n
		goto a
	}
	d = bf
	goto z
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		e = s
		f = n
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		e = s
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = s
	f = n
	goto a
ap:
	eb = m.G4
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetObject(m, ec, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
aq:
	aa = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, u, j, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == 0 {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	v = aa
	bl = dw
	goto as
at:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	I = ab
	C = aq
	bq = b + 56
	br = 1
	goto au
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bD + 1
aR:
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bE + 1
aS:
	dA = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ac = w
	x = at
	y = dA
	goto ay
az:
	dE = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	z = dE
	goto aA
aB:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto O
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bJ, dI)
	a = m.M
	if dJ != 0 {
		goto aT
	}
	aH = b + 76
	aI = 587
	goto o
O:
	ax = Fn6217(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if ax == 0 {
		g = av
		h = au
		goto b
	}
	D = ax
	goto aD
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bK == bP {
		goto aU
	}
	dL = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[151])))
	if ad == 0 {
		goto aV
	}
	dM = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	E = dM
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ay = 588
	if E != 0 {
		goto aX
	}
	g = 0
	h = ay
	goto b
aU:
	dY = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[148])))
	if ad == 0 {
		goto aY
	}
	dZ = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	i = dZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	N = 589
	aA = 0
	if i == aA {
		g = aA
		h = N
		goto b
	}
	bW = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[149])))
	aB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[159])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aB, d2)
	a = m.M
	if O == 0 {
		goto a0
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bX + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = O
a2:
	bZ = 0
	b0 = Fn6361(m, i, P)
	a = m.M
	if b0 < bZ {
		g = bZ
		h = N
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if b0 != 0 {
		goto a3
	}
	b3 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[149])))
	aD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[160])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aD, d7)
	a = m.M
	if Q == 0 {
		goto a4
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = Q
	goto K
aV:
	dN = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	E = dN
	goto aW
aX:
	dO = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[155])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bS == 0 {
		goto a6
	}
	dQ = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	ae = dQ
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ae == 0 {
		g = E
		h = ay
		goto b
	}
	A = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	if A == 0 {
		g = E
		h = ay
		goto b
	}
	dS = m.G31
	bT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bT {
		goto a8
	}
	dT = m.G31
	*(*int32)(unsafe.Add(a, uint32(dT))) = bT + 1
a8:
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dU
	dV = m.G30
	bU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bU {
		goto a9
	}
	dW = m.G30
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = E
	dX = m.G30
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dX
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	B = A
	goto e
a6:
	dR = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	ae = dR
	goto a7
aY:
	d0 = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	i = d0
	goto aZ
a0:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto S
	}
	d3 = m.G11
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bY, d4)
	a = m.M
	if d5 != 0 {
		goto ba
	}
	aH = b + 72
	aI = 589
	goto o
S:
	aC = Fn6217(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if aC == 0 {
		g = aA
		h = N
		goto b
	}
	P = aC
	goto a2
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto J
a4:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto U
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b5, d9)
	a = m.M
	if ea != 0 {
		goto bb
	}
	aH = b + 72
	aI = 589
	goto o
U:
	aE = Fn6217(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE != 0 {
		R = aE
		goto K
	}
	g = 0
	h = N
	goto b
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aN:
	eo = m.G1
	ep = m.Env.Py_EnterRecursiveCall(m, eo+15237)
	a = m.M
	if ep != 0 {
		goto V
	}
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, d, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		F = cr
		goto H
	}
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		goto V
	}
	er = m.G1
	es = m.G12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetString(m, et, er+46857)
	a = m.M
V:
	F = 0
	goto H
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cu {
		k = B
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cv
	if cv != 0 {
		k = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = B
	goto d
aH:
	Fn6185(m, aJ)
	a = m.M
	Fn6185(m, aK)
	a = m.M
	Fn6185(m, aL)
	a = m.M
	Fn6346(m, K, x, ac, y)
	a = m.M
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		k = cE
		goto d
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF + 1
	k = cG
	goto d
aF:
	eA = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aM = eA
	goto aG
}
func Fn6519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, eW, b, k, bN, bO, eX, a9, eY, S, bP, bQ, eZ, e0, e1, bR int32
	var v, e2, bS, e3, bT, e4, e5, s, aC, bU, bV, e6, e7, aD, T, bW int32
	var bX, bY, bZ, e8, e9, b0, fa, ba, fb, b1, b2, z, U, V, b3, b4 int32
	var q, b5, b6, b7, b8, b9, ca, cb, cc, fc, fd, cd, ce, cf, aE, cg int32
	var fe, ch, ci, cj, ck, ff, bb, aF, aG, aH, cl, d, aI, W, cm, e int32
	var l, f, fg, fh, cn, fi, bc, co, bd, cp, be, cq, bf, cr, cs, fj int32
	var fk, fl, ct, cu, cv, cw, g, x, cx, fm, fn, cy, cz, aJ, cA, fo int32
	var cB, bg, cC, cD, X, fp, fq, fr, fs, bh, cE, cF, cG, ft, fu, fv int32
	var aK, cH, bi, cI, cJ, cK, bj, Y, Z, cL, cM, o, cN, cO, fw, bk int32
	var A, aa, fx, fy, cP, cQ, cR, cS, cT, i, j, cU, cV, cW, cX, w int32
	var fz, bl, B, fA, cY, bm, cZ, bn, c0, fB, C, n, p, c1, fC, bo int32
	var fD, ab, c2, c3, fE, fF, fG, c4, t, fH, fI, aL, D, c5, c6, c7 int32
	var c8, fJ, c9, bp, fK, da, ac, db, ad, E, dc, dd, r, de, df, dg int32
	var dh, di, dj, dk, aM, dl, fL, fM, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, aN, dy, dz, dA, y, dB, ae, dC, af, dD, c, u int32
	var dE, fN, bq, fO, ag, dF, dG, fP, fQ, fR, dH, h, fS, fT, fU, fV int32
	var dI, fW, dJ, br, dK, dL, bs, dM, fX, dN, bt, dO, fY, ah, dP, bu int32
	var bv, dQ, fZ, dR, bw, R, f0, f1, f2, aO, bx, dS, by, dT, f3, dU int32
	var bz, dV, f4, dW, ai, bA, f5, aP, dX, dY, f6, f7, aQ, dZ, d0, d1 int32
	var d2, d3, d4, bB, aR, d5, d6, d7, d8, aS, d9, ea, eb, ec, ed, ee int32
	var bC, ef, eg, aT, eh, ei, ej, ek, el, aU, em, en, bD, bE, bF, bG int32
	var eo, aV, ep, eq, er, es, et, eu, ev, ew, ex, f8, ey, ez, f9, ga int32
	var gb, bH, bI, aj, ak, al, am, an, ao, ap, eA, eB, F, G, H, I int32
	var J, K, aW, aX, aY, aZ, a0, a1, eC, eD, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, eE, eF, a2, a3, a4, L, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, bJ, eP, eQ, gc, a5, a6, bK, a7, bL, a8, eR, N, O int32
	var P, Q, eS, eT, eU, eV, aA, aB int32
	_, _, _, _ = fs, fv, f7, gb
	bM = 0
	eW = m.G0
	b = eW - 64
	m.G0 = b
	k = m.Env.PyList_New(m, bM)
	a = m.M
	if k != 0 {
		goto au
	}
	bN = m.G1
	Fn6457(m, bN+46719, 71, bN+2252)
	a = m.M
	aA = b
	aB = bM
g:
	m.G0 = aA + 64
	return aB
au:
	bO = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[161])))
	a9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[162])))
	eY = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a9, eY)
	a = m.M
	if S == 0 {
		goto av
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		v = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bP + 1
	v = S
J:
	e2 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[163])))
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bT == 0 {
		goto aw
	}
	e4 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, v, bS)
	a = m.M
	s = e4
ax:
	if s != 0 {
		goto ay
	}
	aC = 0
	aW = v
	aX = aC
	aY = 72
	aZ = aC
	a0 = aC
	a1 = aC
az:
	eC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eC {
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		goto k
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eD
	if eD != 0 {
		aq = aX
		ar = aY
		as = aZ
		at = a0
		au = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aq = aX
	ar = aY
	as = aZ
	at = a0
	au = a1
k:
	if aq == 0 {
		a2 = ar
		a3 = as
		a4 = at
		L = au
		goto l
	}
	av = aq
	aw = ar
	ax = as
	ay = at
	az = au
K:
	eE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eE {
		a2 = aw
		a3 = ax
		a4 = ay
		L = az
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eF
	if eF != 0 {
		a2 = aw
		a3 = ax
		a4 = ay
		L = az
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	a2 = aw
	a3 = ax
	a4 = ay
	L = az
l:
	if L == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	eI = b
	eJ = k
	eK = a3
	eL = a2
	eM = a4
aA:
	eN = m.G1
	Fn6457(m, eN+46719, eL, eN+2252)
	a = m.M
	eO = eI
	bJ = eJ
	eP = eK
	eQ = eM
aB:
	gc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	a5 = eO
	a6 = 0
	bK = bJ
	a7 = eP
	bL = gc
	a8 = eQ
aC:
	if 1073741823 < bL {
		N = a5
		O = a6
		P = a7
		Q = a8
		goto n
	}
	eR = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eR
	if eR != 0 {
		N = a5
		O = a6
		P = a7
		Q = a8
		goto n
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	N = a5
	O = a6
	P = a7
	Q = a8
n:
	if P == 0 {
		goto o
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eS {
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eT
	if eT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if Q == 0 {
		aA = N
		aB = O
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		aA = N
		aB = O
		goto g
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	if eV != 0 {
		aA = N
		aB = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aA = N
	aB = O
	goto g
c:
	if F == 0 {
		aq = G
		ar = H
		as = I
		at = J
		au = K
		goto k
	}
	aW = F
	aX = G
	aY = H
	aZ = I
	a0 = J
	a1 = K
	goto az
p:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		F = ak
		G = al
		H = am
		I = an
		J = ao
		K = ap
		goto c
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		F = ak
		G = al
		H = am
		I = an
		J = ao
		K = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	F = ak
	G = al
	H = am
	I = an
	J = ao
	K = ap
	goto c
q:
	aj = g
	ak = 0
	al = d
	am = bH
	an = e
	ao = f
	ap = bI
	goto p
L:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	f8 = Fn6521(m)
	a = m.M
	if f8 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ev
	ey = m.G1
	if A != 0 {
		goto aE
	}
	ez = 24710
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey + ez
	f9 = m.G25
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, ey+49421, b+32)
	a = m.M
aD:
	F = A
	G = d
	H = 72
	I = e
	J = f
	K = 0
	goto c
N:
	eo = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = C
	if aV == 0 {
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ep {
		goto r
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eq
	if eq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		goto s
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto t
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if bD == 0 {
		F = bE
		G = d
		H = bF
		I = i
		J = j
		K = bG
		goto c
	}
	aj = bD
	ak = bE
	al = d
	am = bF
	an = i
	ao = j
	ap = bG
	goto p
O:
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < em {
		goto P
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = en
	if en != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	F = eh
	G = el
	H = 72
	I = ei
	J = ej
	K = ek
	goto c
aG:
	aT = 0
	eh = aT
	ei = aT
	ej = aT
	ek = aT
	el = aD
	aU = T
	goto O
Q:
	ef = m.G1
	Fn6457(m, ef+46719, 72, ef+2252)
	a = m.M
	eg = 0
	eO = b
	bJ = k
	eP = eg
	eQ = eg
	goto aB
av:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aH
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bQ, e0)
	a = m.M
	if e1 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bR = Fn6459(m, a9)
	a = m.M
	if bR == 0 {
		goto Q
	}
	v = bR
	goto J
aw:
	e5 = m.Env.PyObject_GetAttr(m, v, bS)
	a = m.M
	s = e5
	goto ax
ay:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e7 = m.G43
	if e6 != e7 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
aK:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	e8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	e9 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[164])))
	if b0 == 0 {
		goto aG
	}
	b2 = b + 52
	z = b0
	U = aD
	V = T
	b3 = 1
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b4 + 1
aM:
	q = m.Env.PyObject_Vectorcall(m, U, b2, b3, z)
	a = m.M
	if V == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto u
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	if q != 0 {
		goto aN
	}
	cb = 0
	eI = b
	eJ = k
	eK = cb
	eL = 72
	eM = cb
	goto aA
aO:
	bC = 0
	av = s
	aw = 72
	ax = bC
	ay = bC
	az = bC
	goto K
aI:
	fa = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	fb = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[164])))
	if b1 == ba {
		goto aO
	}
	b2 = b + 56
	z = b1
	U = s
	V = ba
	b3 = -2147483648
	goto aL
aN:
	cc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G20
	if cc == fc {
		goto aP
	}
	fd = m.G21
	if cc != fd {
		goto aQ
	}
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if cd <= 1073741823 {
		goto aR
	}
	d = q
	aI = 0
	W = 0
v:
	cm = 0
	e = cm
	l = aI
	f = cm
b:
	if W != 0 {
		goto aS
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fg != fh {
		goto aT
	}
	if cn <= l {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(fi+l<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	if co < 1073741824 {
		be = bc
		cq = co
		goto V
	}
	bf = bc
W:
	g = bf
	x = l + 1
aU:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fm = m.G21
	if cx == fm {
		goto aV
	}
	fn = m.G20
	if cx != fn {
		goto aW
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		X = cy
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cA {
		cB = cz
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cA + 1
	fo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fo
aX:
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cC <= 1073741823 {
		cJ = cC
		cK = aJ
		bj = bg
		goto Y
	}
	Y = aJ
	Z = bg
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		i = Y
		j = Z
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cR = g
		cS = Y
		cT = Z
		goto aa
	}
	i = Y
	j = Z
i:
	if e == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto w
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bl = fz
aY:
	B = *(*int32)(unsafe.Add(a, uint32(bl)))
	if B == 0 {
		goto aZ
	}
	fA = m.G5
	if B != fA {
		goto a0
	}
aZ:
	cY = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cY != 0 {
		bl = cY
		goto aY
	}
	bm = 0
	C = bm
	n = bm
	p = bm
a1:
	c1 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[161])))
	bo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[165])))
	fD = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bo, fD)
	a = m.M
	if ab == 0 {
		goto a2
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c2 {
		t = ab
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2 + 1
	t = ab
ab:
	fH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fI = m.G43
	if fH != fI {
		goto a3
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c5 + 1
a4:
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c6 + 1
a5:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		goto ac
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	fJ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[166])))
	if c9 == 0 {
		goto a6
	}
	ac = aL
	db = b + 52
	ad = D
	E = c9
	dc = 2
a7:
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dd + 1
a8:
	r = m.Env.PyObject_Vectorcall(m, ac, db, dc, E)
	a = m.M
	if ad == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dj
	if dj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	if r == 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dk <= aM {
		goto af
	}
	if aM <= dk>>1 {
		goto af
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aM + 1
	fL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(fL+aM<<2))) = r
ba:
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		goto ag
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	if n == 0 {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto A
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if p == 0 {
		e = i
		l = x
		f = j
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		e = i
		l = x
		f = j
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		e = i
		l = x
		f = j
		goto b
	}
bb:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = i
	l = x
	f = j
	goto b
ah:
	if 1073741823 < bb {
		d = aF
		aI = aG
		W = aH
		goto v
	}
	cl = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		d = aF
		aI = aG
		W = aH
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = aF
	aI = aG
	W = aH
	goto v
aQ:
	aE = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aE != 0 {
		goto bc
	}
	cg = 0
	ci = cg
	cj = cg
bd:
	ck = 0
	aj = q
	ak = ck
	al = ci
	am = 72
	an = 0
	ao = cj
	ap = ck
	goto p
aR:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	cf = 0
	bb = ce
	aF = q
	aG = cf
	aH = cf
	goto ah
be:
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	bb = ff
	aF = aE
	aG = -1
	aH = ch
	goto ah
bc:
	fe = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	if ch != 0 {
		goto be
	}
	ci = aE
	cj = 0
	goto bd
h:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if cv <= 1073741823 {
		goto bf
	}
	N = b
	O = k
	P = e
	Q = f
	goto n
aS:
	cr = m.T0[W].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cr != 0 {
		g = cr
		x = l
		goto aU
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto h
	}
	fj = m.G22
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn6517(m, cs, fk)
	a = m.M
	if fl != 0 {
		goto bg
	}
	av = d
	aw = 72
	ax = e
	ay = f
	az = 0
	goto K
V:
	*(*int32)(unsafe.Add(a, uint32(be))) = cq + 1
	bf = be
	goto W
aT:
	if cn <= l {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cp {
		bf = bd
		goto W
	}
	be = bd
	cq = cp
	goto V
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bf:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	a5 = b
	a6 = k
	bK = k
	a7 = e
	bL = cw
	a8 = f
	goto aC
aa:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	i = cS
	j = cT
	goto i
bh:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	fw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	A = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if A != 0 {
		goto bi
	}
	ev = 0
	goto L
ak:
	bH = 72
	bI = 0
	goto q
aW:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bh
	}
	goto ak
Y:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cJ + 1
	Y = cK
	Z = bj
	goto Z
bj:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cH + 1
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cI {
		Y = aK
		Z = bi
		goto Z
	}
	cJ = cI
	cK = aK
	bj = bi
	goto Y
X:
	if X < 3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fp = m.G1
	fq = m.G25
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, fp+98363, b)
	a = m.M
	goto ak
aV:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto bj
	}
	X = cD
	goto X
bl:
	bh = 0
	cE = 72
	if X < bh {
		bH = cE
		bI = bh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cF = m.G1
	if X != 0 {
		goto bm
	}
	cG = 24710
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF + cG
	ft = m.G25
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, cF+49421, b+16)
	a = m.M
	bH = cE
	bI = bh
	goto q
bm:
	cG = 98896
	goto bn
bi:
	aa = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aa == 0 {
		ev = 1
		goto L
	}
	fx = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fy = Fn6520(m, fx)
	a = m.M
	if !(0 <= fy) {
		eh = A
		ei = e
		ej = f
		ek = o
		el = d
		aU = aa
		goto O
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cP {
		i = A
		j = aa
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ
	if cQ != 0 {
		i = A
		j = aa
		goto i
	}
	cR = o
	cS = A
	cT = aa
	goto aa
a0:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ + 1
bo:
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c0 + 1
bp:
	fB = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	n = bn
	p = fB
	goto a1
a:
	y = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = 0
	if y != 0 {
		goto bq
	}
	dB = 0
	c = dB
	u = dB
B:
	dE = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[161])))
	bq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[167])))
	fO = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bq, fO)
	a = m.M
	if ag == 0 {
		goto br
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dF {
		h = ag
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dF + 1
	h = ag
al:
	if c == h {
		aP = 1
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+84))
	if -1 < fT {
		goto C
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fU&64 == 0 {
		goto C
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(fV)+84))
	if -1 < dI {
		goto am
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if fW&64 == 0 {
		goto am
	}
	dJ = 1
	if c == h {
		ah = dJ
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if br == 0 {
		goto bs
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if dL < 1 {
		ah = dK
		goto d
	}
	bs = br + 16
	dM = dL
bt:
	fX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fX == h {
		goto bu
	}
	dN = dM + -1
	if dN == 0 {
		ah = dK
		goto d
	}
	bs = bs + 4
	dM = dN
	goto bt
a2:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bv
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, c3, fF)
	a = m.M
	if fG == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	c4 = Fn6459(m, bo)
	a = m.M
	if c4 == 0 {
		goto a
	}
	t = c4
	goto ab
an:
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	goto a
ao:
	dy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dz
	if dz != 0 {
		goto a
	}
	dA = aN
	goto an
a6:
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	aN = aL
	goto ao
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	fK = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[166])))
	if da == bp {
		aN = t
		goto ao
	}
	ac = t
	db = b + 56
	ad = bp
	E = da
	dc = -2147483647
	goto a7
bw:
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dv
	if dv == 0 {
		dA = r
		goto an
	}
	goto a
af:
	fM = m.Env.PyList_Append(m, k, r)
	a = m.M
	if fM == -1 {
		goto bw
	}
	goto ba
bq:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dC + 1
bx:
	af = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if af == 0 {
		c = ae
		u = 0
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		c = ae
		u = af
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dD + 1
	c = ae
	u = af
	goto B
br:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto by
	}
	fP = m.G11
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, dG, fQ)
	a = m.M
	if fR == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dH = Fn6459(m, bq)
	a = m.M
	if dH != 0 {
		h = dH
		goto al
	}
bz:
	bD = c
	bE = y
	bF = 75
	bG = u
	goto N
j:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if f6 == u {
		goto ar
	}
	f7 = m.Env.PyException_SetTraceback(m, y, u)
	a = m.M
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = y
	if aQ == 0 {
		goto D
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto F
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if aP != 0 {
		goto bA
	}
	bB = 0
	bD = bB
	bE = bB
	bF = 74
	bG = bB
	goto N
C:
	f5 = m.Env.PyErr_GivenExceptionMatches(m, c, h)
	a = m.M
	aP = f5
	goto j
am:
	if dI&67108864 == 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bu {
		goto bB
	}
	bA = 0
as:
	aP = bA
	goto j
at:
	aP = dP
	goto j
d:
	dP = ah
	goto at
bs:
	bt = c
bC:
	if bt == 0 {
		goto bD
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dO != h {
		bt = dO
		goto bC
	}
	ah = dJ
	goto d
bu:
	dP = 1
	goto at
bD:
	fY = m.G14
	ah = base.B2i32(h == fY)
	goto d
bB:
	bv = h + 16
	dQ = bu
bE:
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if c == fZ {
		goto bF
	}
	dR = dQ + -1
	if dR != 0 {
		bv = bv + 4
		dQ = dR
		goto bE
	}
	bw = 0
bG:
	R = *(*int32)(unsafe.Add(a, uint32(h+16+bw<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+84))
	if -1 < f1 {
		goto e
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if f2&64 == 0 {
		goto e
	}
	aO = 1
	if c == R {
		ai = aO
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bx == 0 {
		goto bH
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dS < 1 {
		goto e
	}
	by = bx + 16
	dT = dS
bI:
	f3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if f3 == R {
		ai = aO
		goto f
	}
	dU = dT + -1
	if dU == 0 {
		goto e
	}
	by = by + 4
	dT = dU
	goto bI
bF:
	bA = 1
	goto as
f:
	bA = ai
	goto as
bJ:
	ai = 0
	goto f
e:
	dW = bw + 1
	if dW != bu {
		bw = dW
		goto bG
	}
	goto bJ
bH:
	bz = c
bK:
	if bz == 0 {
		goto bL
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dV != R {
		bz = dV
		goto bK
	}
	ai = aO
	goto f
bL:
	f4 = m.G14
	if R == f4 {
		ai = aO
		goto f
	}
	goto e
bA:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+88))
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = d5
	if aR == d5 {
		goto G
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = C
	if aS == 0 {
		goto H
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d9 {
		goto H
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ea
	if ea != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eb {
		goto I
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ec
	if ec != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	if p == 0 {
		e = i
		l = x
		f = j
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		e = i
		l = x
		f = j
		goto b
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		e = i
		l = x
		f = j
		goto b
	}
	goto bb
aE:
	ez = 98896
	goto aF
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, dq, b, dr, ax, ay, a0, az, ds, dt, y, ab, du, dv, dw, ac int32
	var a1, D, a2, a3, dx, aA, dy, I, a4, ad, dz, dA, dB, a5, a6, a7 int32
	var dC, dD, dE, a8, n, dF, dG, aB, aC, a9, ba, bb, bc, E, J, bd int32
	var be, bf, d, bg, bh, bi, bj, bk, c, e, dH, dI, dJ, dK, bl, bm int32
	var bn, g, bo, dL, bp, dM, dN, dO, dP, K, aD, bq, br, dQ, bs, dR int32
	var dS, dT, dU, dV, bt, dW, bu, dX, L, bv, dY, bw, ae, bx, by, bz int32
	var z, bA, dZ, aE, d0, N, bB, bC, d1, d2, d3, bD, A, bE, bF, bG int32
	var bH, bI, bJ, d4, bK, d5, aF, d6, O, bL, bM, d7, d8, d9, bN, ea int32
	var aG, eb, P, bO, bP, ec, ed, ee, bQ, af, bR, bS, o, ef, eg, aH int32
	var aI, bT, bU, bV, bW, Q, bX, F, bY, f, bZ, b0, b1, b2, b3, eh int32
	var ei, b4, b5, ag, b6, ej, b7, aJ, b8, b9, R, ek, el, em, en, aK int32
	var ca, cb, cc, eo, ep, eq, ah, cd, aL, ce, cf, aM, cg, S, T, ch int32
	var ci, i, cj, ck, er, aN, u, U, cl, es, et, cm, cn, co, cp, cq int32
	var k, h, cr, cs, ct, cu, eu, ev, cv, ai, cw, ew, ex, ey, ez, cx int32
	var aj, cy, cz, cA, cB, cC, cD, eA, cE, cF, eB, eC, eD, l, aO, V int32
	var eE, eF, aP, aQ, cG, cH, cI, cJ, G, cK, W, cL, eG, eH, j, cM int32
	var cN, cO, cP, cQ, cR, eI, eJ, cS, ak, cT, eK, cU, eL, eM, eN, cV int32
	var al, cW, cX, cY, cZ, c0, c1, c2, eO, eP, eQ, eR, eS, eT, eU, am int32
	var c3, c4, c5, p, q, r, c6, c7, aR, aS, aT, aU, an, aV, aW, aX int32
	var aY, c8, c9, ao, ap, aq, ar, da, db, X, Y, Z, v, w, x, dc int32
	var dd, s, t, de, df, B, dg, as, at, H, dh, di, dj, dk, au, av int32
	var dl, dm, C, aw, dn, do, dp, aa int32
	var eV int64
	_, _, _, _, _, _ = dw, dB, en, eq, eD, eS
	aZ = 0
	dq = m.G0
	b = dq - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	dr = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eV
	if l3 == aZ {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto d
	}
	if ax == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 32333
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 98896
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ad+98279, b+64)
	a = m.M
d:
	dp = m.G1
	Fn7966(m, dp+32306, 2300, dp+1698)
	a = m.M
	aa = 0
g:
	m.G0 = b + 144
	return aa
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw == 0 {
		aa = C
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dn {
		aa = C
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = do
	if do != 0 {
		aa = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = C
	goto g
B:
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		C = av
		goto h
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		C = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	C = av
	goto h
m:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if H == 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		goto n
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if as == 0 {
		C = at
		goto h
	}
	au = as
	av = at
	goto B
c:
	dg = m.G1
	Fn7966(m, dg+32306, B, dg+1698)
	a = m.M
	as = c
	at = 0
	H = e
	goto m
e:
	if s == 0 {
		B = t
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < de {
		B = t
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = df
	if df != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	B = t
	goto c
f:
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		s = w
		t = x
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dd
	if dd != 0 {
		s = w
		t = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	s = w
	t = x
	goto e
i:
	if X == 0 {
		s = Y
		t = Z
		goto e
	}
	v = X
	w = Y
	x = Z
	goto f
D:
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < da {
		X = ao
		Y = aq
		Z = ar
		goto i
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = db
	if db != 0 {
		X = ao
		Y = aq
		Z = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	X = ao
	Y = aq
	Z = ar
	goto i
E:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if aW == 0 {
		X = aV
		Y = aX
		Z = aY
		goto i
	}
	ao = aV
	ap = aW
	aq = aX
	ar = aY
	goto D
o:
	an = aR
	aV = aS
	aW = aT
	aX = 0
	aY = aU
	goto E
G:
	c7 = 0
	aR = z
	aS = c7
	aT = c7
	aU = 2309
	goto o
a:
	c6 = m.G1
	Fn7966(m, c6+32306, q, c6+1698)
	a = m.M
	as = p
	at = 0
	H = r
	goto m
H:
	p = c
	q = 2312
	r = e
	goto a
p:
	c5 = m.G1
	Fn7966(m, c5+32306, 2307, c5+1698)
	a = m.M
	au = D
	av = 0
	goto B
q:
	dF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dG = m.G43
	if dF == dG {
		goto an
	}
	E = 0
	J = n
	bd = b + 132
	be = -2147483648
ao:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	d = Fn7958(m, J, bd, be)
	a = m.M
	if E == bf {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if d == 0 {
		goto p
	}
	bk = b + 132
	c = D
	e = 0
b:
	dH = m.G31
	if c == dH {
		goto J
	}
	dI = m.G30
	if c == dI {
		goto J
	}
	dJ = m.G5
	if c != dJ {
		goto ap
	}
J:
	dK = m.G31
	bm = base.B2i32(c == dK)
aq:
	if bm == 0 {
		goto K
	}
	bn = 0
	g = Fn8133(m, c, bn, bn)
	a = m.M
	if g != 0 {
		goto ar
	}
	p = c
	q = 2308
	r = e
	goto a
as:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto at
	}
	dC = m.G11
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, a7, dD)
	a = m.M
	if dE == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a8 = Fn7969(m, aA)
	a = m.M
	if a8 == 0 {
		goto p
	}
	n = a8
	goto q
au:
	if y == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
av:
	a3 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[169])))
	aA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[170])))
	dy = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aA, dy)
	a = m.M
	if I == 0 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		n = I
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
	n = I
	goto q
z:
	if l2 != 1 {
		goto am
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	D = ac
	goto s
A:
	az = 0
	ds = m.G1
	dt = Fn8112(m, l3, l1+l2<<2, b+128, az, b+124, l2, ax, ds+32333, az)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dt < az {
		goto au
	}
	if l2 != 0 {
		D = y
		goto s
	}
	if y != 0 {
		D = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab + 32333
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 98896
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, ab+98279, b+96)
	a = m.M
	goto d
al:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	goto A
an:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a9 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a9 + 1
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ba + 1
az:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	E = aC
	J = aB
	bd = b + 128
	be = 1
	goto ao
ap:
	bl = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto aq
	}
	p = c
	q = 2308
	r = e
	goto a
t:
	aO = 0
	V = Fn8133(m, c, aO, aO)
	a = m.M
	if V != 0 {
		goto aA
	}
	ao = 0
	ap = l
	aq = aO
	ar = 2310
	goto D
u:
	ef = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eg = m.G43
	if ef == eg {
		goto aB
	}
	Q = o
	bX = -2147483647
	F = 0
	bY = bk
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	f = Fn7958(m, Q, bY, bX)
	a = m.M
	if F == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	if f != 0 {
		goto aD
	}
	p = c
	q = 2314
	r = e
	goto a
K:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af != 0 {
		goto aE
	}
	p = c
	q = 2316
	r = e
	goto a
ar:
	bo = 0
	dL = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[171])))
	if g == bp {
		ae = bo
		goto w
	}
	dM = m.G5
	if g == dM {
		goto N
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dO = m.G17
	if dN != dO {
		goto aF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dP != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = K & 32
	bq = int32(uint32(K)>>2) & 7
	if bq == 1 {
		goto aG
	}
	if bq != 2 {
		goto aH
	}
	if aD == 0 {
		goto aI
	}
	if K&64 != 0 {
		goto aJ
	}
	br = 28
aK:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(g+br))))
	L = dQ
j:
	if L == 59 {
		ae = bo
		goto w
	}
N:
	ae = 1
w:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if ae == 0 {
		goto K
	}
	bz = 0
	z = Fn8133(m, c, bz, bz)
	a = m.M
	if z != 0 {
		goto aL
	}
	p = c
	q = 2309
	r = e
	goto a
aF:
	bv = 0
	dY = m.Env.PyObject_RichCompare(m, g, bp, int32(3))
	a = m.M
	bw = Fn8148(m, dY)
	a = m.M
	if bv <= bw {
		ae = bw
		goto w
	}
	aR = g
	aS = 0
	aT = bv
	aU = 2308
	goto o
aH:
	if aD == 0 {
		goto aM
	}
	if K&64 != 0 {
		goto aN
	}
	bt = 28
aO:
	bu = g + bt
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(bu)))
	L = dX
	goto j
aI:
	dU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	L = dV
	goto j
aG:
	if aD == 0 {
		goto aQ
	}
	if K&64 != 0 {
		goto aR
	}
	bs = 28
aS:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(g+bs))))
	L = dR
	goto j
aJ:
	br = 20
	goto aK
aQ:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	L = dT
	goto j
aR:
	bs = 20
	goto aS
aM:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bu = dW
	goto aP
aN:
	bt = 20
	goto aO
aL:
	bA = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[169])))
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[172])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aE, d0)
	a = m.M
	if N == 0 {
		goto aT
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		A = N
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
	A = N
P:
	bE = 0
	bF = m.Env.PySequence_Contains(m, A, z)
	a = m.M
	if bE <= bF {
		goto aU
	}
	aR = z
	aS = A
	aT = bE
	aU = 2309
	goto o
aT:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aV
	}
	d1 = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bC, d2)
	a = m.M
	if d3 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bD = Fn7969(m, aE)
	a = m.M
	if bD == 0 {
		goto G
	}
	A = bD
	goto P
aU:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	d4 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[169])))
	if bF != 1 {
		goto aW
	}
	d5 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[173])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, bK, aF, d6)
	a = m.M
	if O == 0 {
		goto aX
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		l = O
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
	l = O
	goto t
aW:
	ea = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[174])))
	eb = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, bK, aG, eb)
	a = m.M
	if P == 0 {
		goto aY
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		o = P
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
	o = P
	goto u
aX:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto S
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bM, d8)
	a = m.M
	if d9 != 0 {
		goto aZ
	}
	B = 2310
	goto c
S:
	bN = Fn7969(m, aF)
	a = m.M
	if bN != 0 {
		l = bN
		goto t
	}
	B = 2310
	goto c
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aY:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto T
	}
	ec = m.G11
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bP, ed)
	a = m.M
	if ee != 0 {
		goto a0
	}
	p = c
	q = 2314
	r = e
	goto a
T:
	bQ = Fn7969(m, aG)
	a = m.M
	if bQ != 0 {
		o = bQ
		goto u
	}
	p = c
	q = 2314
	r = e
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = d
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = c
	as = c
	at = af
	H = e
	goto m
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bT {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bT + 1
a3:
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	Q = aH
	bX = 2
	F = aI
	bY = b + 128
	goto aC
aD:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eh = m.G21
	if b3 == eh {
		goto a5
	}
	ei = m.G20
	if b3 != ei {
		goto a6
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b4 != 2 {
		R = b4
		goto V
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b6 {
		b7 = b5
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b6 + 1
	ej = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b7 = ej
a7:
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b8 <= 1073741823 {
		cf = b8
		aM = aJ
		cg = ag
		goto W
	}
	S = aJ
	T = ag
X:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		k = S
		h = T
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci == 0 {
		co = f
		cp = S
		cq = T
		goto Y
	}
	k = S
	h = T
k:
	if e == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = m.G20
	if eu != ev {
		goto a8
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cv <= ai {
		goto aa
	}
	if ai <= cv>>1 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai + 1
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+ai<<2))) = h
	c = k
	e = h
	goto b
ab:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto ac
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	cD = 2314
	eA = Fn8220(m)
	a = m.M
	if eA != 0 {
		s = u
		t = cD
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	cE = m.G1
	if u != 0 {
		goto ba
	}
	cF = 24710
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE + cF
	eB = m.G25
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cE+49421, b+48)
	a = m.M
	s = u
	t = cD
	goto e
Y:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	k = cp
	h = cq
	goto k
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	er = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(er)+112))
	u = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto bd
	}
	cA = 0
	goto ab
ae:
	v = f
	w = 0
	x = 2314
	goto f
a6:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto bc
	}
	goto ae
W:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
	S = aM
	T = cg
	goto X
be:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cd + 1
bf:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= ce {
		S = aL
		T = ah
		goto X
	}
	cf = ce
	aM = aL
	cg = ah
	goto W
V:
	if R < 3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ek = m.G1
	el = m.G25
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+98363, b+16)
	a = m.M
	goto ae
a5:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b9 == 2 {
		goto be
	}
	R = b9
	goto V
bg:
	aK = 0
	ca = 2314
	if R < aK {
		v = f
		w = aK
		x = ca
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	cb = m.G1
	if R == 1 {
		goto bh
	}
	cc = 24710
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb + cc
	eo = m.G25
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, cb+49421, b+32)
	a = m.M
	v = f
	w = aK
	x = ca
	goto f
bh:
	cc = 98896
	goto bi
bd:
	U = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if U == 0 {
		cA = 1
		goto ab
	}
	cl = 0
	es = m.T0[aN].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	et = Fn8223(m, es, 2)
	a = m.M
	if !(cl <= et) {
		an = i
		aV = cl
		aW = U
		aX = u
		aY = 2314
		goto E
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		k = U
		h = u
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		k = U
		h = u
		goto k
	}
	co = i
	cp = U
	cq = u
	goto Y
af:
	p = k
	q = 2315
	r = h
	goto a
a8:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	cx = 0
	aj = m.Env.PyObject_VectorcallMethod(m, ez, b+128, int32(-2147483646), cx)
	a = m.M
	if aj == cx {
		goto af
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		c = k
		e = h
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		c = k
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	c = k
	e = h
	goto b
aa:
	ex = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= ex {
		c = k
		e = h
		goto b
	}
	goto af
ba:
	cF = 98896
	goto bb
aA:
	eE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eF = m.G43
	if eE == eF {
		goto bj
	}
	G = 0
	cK = -2147483646
	W = l
	cL = bk
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eH
	j = Fn7958(m, W, cL, cK)
	a = m.M
	if G == 0 {
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cO {
		goto ag
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cP
	if cP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ah:
	if j != 0 {
		goto bl
	}
	B = 2310
	goto c
bj:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cG + 1
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cH + 1
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	G = aQ
	cK = 3
	W = aP
	cL = b + 128
	goto bk
bl:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eJ = m.G20
	if eI != eJ {
		goto bo
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cS <= ak {
		goto aj
	}
	if ak <= cS>>1 {
		goto aj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cT + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak + 1
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(eK+ak<<2))) = j
l:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if c1 == 0 {
		goto bq
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 != 0 {
		goto br
	}
bq:
	eO = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	eP = m.G1
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, eP+67404, b)
	a = m.M
	goto H
bo:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	cV = 0
	al = m.Env.PyObject_VectorcallMethod(m, eN, b+128, int32(-2147483646), cV)
	a = m.M
	if al != 0 {
		goto bs
	}
	v = j
	w = cV
	x = 2310
	goto f
aj:
	cU = 0
	eL = m.Env.PyList_Append(m, d, j)
	a = m.M
	if cU <= eL {
		goto l
	}
	v = j
	w = cU
	x = 2310
	goto f
bs:
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		goto l
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto l
br:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[177])))
	am = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, eU)
	a = m.M
	if am == 0 {
		goto H
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		c = am
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		c = am
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = am
	goto b
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, ek, b, el, bf, bg, bC, em, en, F, aJ, eo, ep, eq, aK, bD int32
	var w, bE, e, bF, aL, er, es, et, bG, bH, eu, bI, ev, bJ, ew, ap int32
	var ex, bK, ey, bL, ez, eA, l, eB, bM, bN, bO, bP, bQ, eC, eD, bR int32
	var bS, bT, bU, bV, eE, aM, bW, eF, bX, eG, eH, aN, bh, aO, aP, bY int32
	var aQ, f, aq, bZ, eI, b0, aR, c, d, aS, aT, x, g, h, eJ, eK int32
	var b1, eL, bi, b2, bj, b3, b4, bk, bl, b5, b6, eM, eN, eO, b7, b8 int32
	var eP, b9, eQ, bm, eR, ar, ca, cb, eS, eT, eU, cc, r, eV, cd, eW int32
	var ce, eX, eY, s, cf, cg, eZ, e0, bn, bo, ch, ci, cj, ck, cl, as int32
	var al, cm, bp, cn, co, cp, cq, o, cr, cs, aU, ct, e1, e2, cu, cv int32
	var e3, cw, e4, cx, e5, e6, cy, cz, cA, cB, cC, cD, cE, cF, am, j int32
	var cG, e7, e8, cH, cI, aV, cJ, e9, cK, bq, cL, cM, at, fa, fb, fc int32
	var fd, cN, cO, cP, fe, ff, fg, aW, cQ, br, cR, cS, bs, cT, au, av int32
	var cU, cV, n, cW, cX, fh, bt, G, aw, fi, fj, cY, cZ, c0, c1, c2 int32
	var i, k, c3, c4, c5, c6, c7, c8, c9, aX, da, fk, fl, fm, db, fn int32
	var bu, fo, ax, dc, dd, fp, fq, fr, de, t, fs, df, ft, dg, fu, fv int32
	var u, dh, di, dj, fw, fx, bv, bw, dk, dl, dm, dn, do, ay, an, dp int32
	var bx, dq, dr, ds, dt, by, p, du, dv, aY, dw, fy, fz, dx, dy, az int32
	var dz, fA, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, bz, dQ, dR, dS, dT, fB, dU, dV, fC, fD, fE, q, y, z int32
	var A, B, C, D, dW, dX, aZ, a0, a1, a2, a3, a4, a5, a6, bA, H int32
	var I, J, K, L, N, O, P, Q, dY, dZ, aA, aB, aC, aD, aE, aF int32
	var aG, R, d0, d1, a7, a8, a9, ba, bb, bc, bd, d2, d3, S, T, U int32
	var V, W, X, d4, d5, Y, Z, aa, ab, ac, ad, ae, d6, af, ag, ah int32
	var ao, ai, aj, ak, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, v, E int32
	var be, eh, ei, ej, aH, aI int32
	var fF int64
	_, _, _, _, _ = eq, et, fd, fg, fE
	bB = 0
	ek = m.G0
	b = ek - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	el = m.G1
	fF = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fF
	if l3 == bB {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto c
	}
	if bf == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 56334
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL + 98896
	er = m.G10
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, aL+98279, b+48)
	a = m.M
c:
	ej = m.G1
	Fn9254(m, ej+56292, 398, ej+1766)
	a = m.M
	aH = b
	aI = 0
f:
	m.G0 = aH + 112
	return aI
d:
	be = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if be == 0 {
		aH = v
		aI = E
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eh {
		aH = v
		aI = E
		goto f
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ei
	if ei != 0 {
		aH = v
		aI = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aH = v
	aI = E
	goto f
ak:
	eu = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < bI {
		goto al
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = bI + 1
al:
	bJ = 0
	ew = m.G5
	ap = m.Env.PyList_New(m, bJ)
	a = m.M
	if ap != 0 {
		goto am
	}
	bM = 403
	bN = 0
	bO = ew
an:
	bP = 0
	dF = bM
	dG = bN
	dH = bO
	dI = bP
	dJ = bP
ao:
	dK = m.G1
	Fn9254(m, dK+56292, dF, dK+1766)
	a = m.M
	af = b
	ag = dG
	ah = bJ
	ao = e
	ai = dH
	aj = dI
	ak = dJ
m:
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d7 {
		goto C
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d8
	if d8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	if ai == 0 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	if ag == 0 {
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eb {
		goto o
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ec
	if ec != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if ak == 0 {
		v = af
		E = ah
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ef {
		v = af
		E = ah
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eg
	if eg != 0 {
		v = af
		E = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	v = af
	E = ah
	goto d
ap:
	if F == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
q:
	bE = 0
	e = m.Env.PyList_New(m, bE)
	a = m.M
	if e != 0 {
		goto ak
	}
	bF = m.G1
	Fn9254(m, bF+56292, 401, bF+1766)
	a = m.M
	v = b
	E = bE
	goto d
A:
	if l2 != 1 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	w = aK
	goto q
B:
	em = m.G1
	en = Fn9343(m, l3, l1+l2<<2, b+104, b+100, l2, bf, em+56334)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if en < 0 {
		goto ap
	}
	if l2 != 0 {
		w = F
		goto q
	}
	if F != 0 {
		w = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 56334
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 98896
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, aJ+98279, b+80)
	a = m.M
	goto c
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto B
b:
	d6 = m.G1
	Fn9254(m, d6+56292, ae, d6+1766)
	a = m.M
	af = Y
	ag = Z
	ah = 0
	ao = aa
	ai = ab
	aj = ac
	ak = ad
	goto m
g:
	if X == 0 {
		Y = b
		Z = S
		aa = e
		ab = T
		ac = U
		ad = V
		ae = W
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d4 {
		Y = b
		Z = S
		aa = e
		ab = T
		ac = U
		ad = V
		ae = W
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d5
	if d5 != 0 {
		Y = b
		Z = S
		aa = e
		ab = T
		ac = U
		ad = V
		ae = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	Y = b
	Z = S
	aa = e
	ab = T
	ac = U
	ad = V
	ae = W
	goto b
D:
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d2 {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d3
	if d3 != 0 {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	S = a8
	T = a9
	U = ba
	V = bb
	W = bc
	X = bd
	goto g
h:
	if R == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if aA == 0 {
		S = aB
		T = aC
		U = aD
		V = aE
		W = aF
		X = aG
		goto g
	}
	a7 = aA
	a8 = aB
	a9 = aC
	ba = aD
	bb = aE
	bc = aF
	bd = aG
	goto D
e:
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dY {
		aA = H
		aB = I
		aC = K
		aD = L
		aE = N
		aF = O
		aG = P
		R = Q
		goto h
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	if dZ != 0 {
		aA = H
		aB = I
		aC = K
		aD = L
		aE = N
		aF = O
		aG = P
		R = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aA = H
	aB = I
	aC = K
	aD = L
	aE = N
	aF = O
	aG = P
	R = Q
	goto h
s:
	bA = 0
	if a0 == bA {
		aA = bA
		aB = aZ
		aC = a1
		aD = a2
		aE = a3
		aF = a4
		aG = a5
		R = a6
		goto h
	}
	H = bA
	I = aZ
	J = a0
	K = a1
	L = a2
	N = a3
	O = a4
	P = a5
	Q = a6
	goto e
a:
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	aZ = y
	a0 = z
	a1 = A
	a2 = B
	a3 = C
	a4 = D
	a5 = 0
	a6 = 0
	goto s
F:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto G
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	fB = Fn9347(m)
	a = m.M
	if fB != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR
	dU = m.G1
	if G != 0 {
		goto at
	}
	dV = 24710
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU + dV
	fC = m.G25
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, dU+49421, b+32)
	a = m.M
as:
	H = 0
	I = c
	J = f
	K = d
	L = g
	N = h
	O = 404
	P = 0
	Q = G
	goto e
t:
	dQ = 0
	H = dQ
	I = c
	J = f
	K = d
	L = i
	N = k
	O = bz
	P = c7
	Q = dQ
	goto e
H:
	bz = 409
	goto t
I:
	aZ = c
	a0 = f
	a1 = d
	a2 = i
	a3 = k
	a4 = dN
	a5 = dO
	a6 = dP
	goto s
J:
	aZ = c
	a0 = f
	a1 = d
	a2 = i
	a3 = k
	a4 = dL
	a5 = 0
	a6 = dM
	goto s
av:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G20
	if bQ == eC {
		goto aw
	}
	eD = m.G21
	if bQ != eD {
		goto ax
	}
aw:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if bR <= 1073741823 {
		goto ay
	}
	aQ = 0
	f = l
	aq = 0
u:
	bZ = b + 108
	eI = m.G5
	b0 = 0
	aR = aQ
	c = ap
	d = eI
	aS = b0
	aT = b0
v:
	x = aR
	g = aS
	h = aT
K:
	if aq != 0 {
		goto az
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eK = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eJ != eK {
		goto aA
	}
	if b1 <= x {
		goto i
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(eL+x<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if b2 < 1073741824 {
		b4 = b2
		bk = bi
		goto L
	}
	bl = bi
M:
	am = x + 1
	j = bl
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e7 = m.G21
	if cG == e7 {
		goto aC
	}
	e8 = m.G20
	if cG != e8 {
		goto aD
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cH != 2 {
		at = cH
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cJ {
		cK = cI
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cJ + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cK = e9
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cL <= 1073741823 {
		cS = aV
		bs = bq
		cT = cL
		goto O
	}
	au = aV
	av = bq
P:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		i = au
		k = av
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV == 0 {
		c0 = au
		c1 = j
		c2 = av
		goto Q
	}
	i = au
	k = av
j:
	if g == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if h == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	c7 = 0
	c8 = Fn9380(m, k, d)
	a = m.M
	if c7 <= c8 {
		goto aF
	}
	bz = 405
	goto t
am:
	ex = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[179])))
	ey = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bL == 0 {
		goto aG
	}
	ez = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, w, bK)
	a = m.M
	l = ez
aH:
	eB = m.G5
	if l != 0 {
		goto av
	}
	bM = 404
	bN = ap
	bO = eB
	goto an
aG:
	eA = m.Env.PyObject_GetAttr(m, w, bK)
	a = m.M
	l = eA
	goto aH
R:
	if 1073741823 < bh {
		aQ = aN
		f = aO
		aq = aP
		goto u
	}
	bY = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		aQ = aN
		f = aO
		aq = aP
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aQ = aN
	f = aO
	aq = aP
	goto u
ax:
	bU = 404
	bV = 0
	eE = m.G5
	aM = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aM != 0 {
		goto aI
	}
	bW = 0
	q = l
	y = ap
	z = bW
	A = eE
	B = bV
	C = bW
	D = bU
	goto a
ay:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	bT = 0
	aN = bT
	bh = bS
	aO = l
	aP = bT
	goto R
aI:
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eF)+112))
	eG = m.G5
	if bX == 0 {
		q = l
		y = ap
		z = aM
		A = eG
		B = bV
		C = 0
		D = bU
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = -1
	bh = eH
	aO = aM
	aP = bX
	goto R
aJ:
	fm = m.G5
	if d == fm {
		goto k
	}
	db = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[180])))
	bu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[181])))
	fo = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, fn, bu, fo)
	a = m.M
	if ax == 0 {
		goto aK
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dc {
		t = ax
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dc + 1
	t = ax
S:
	fs = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[182])))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if dg == 0 {
		goto aL
	}
	fu = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, t, df)
	a = m.M
	u = fu
aM:
	dh = 409
	if u != 0 {
		goto aN
	}
	dN = dh
	dO = 0
	dP = t
	goto I
aO:
	bz = 406
	goto t
T:
	cF = 0
	H = cF
	I = c
	J = cC
	K = d
	L = g
	N = h
	O = cD
	P = cE
	Q = cF
	goto e
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eP == 0 {
		goto l
	}
	b9 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[180])))
	bm = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[181])))
	eR = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, bm, eR)
	a = m.M
	if ar == 0 {
		goto aP
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		r = ar
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca + 1
	r = ar
V:
	eV = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[182])))
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if ce == 0 {
		goto aQ
	}
	eX = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, r, cd)
	a = m.M
	s = eX
aR:
	if s != 0 {
		goto aS
	}
	q = r
	y = c
	z = 0
	A = d
	B = g
	C = h
	D = 413
	goto a
az:
	b5 = m.T0[aq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if b5 != 0 {
		am = x
		j = b5
		goto aB
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto i
	}
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = Fn9276(m, b6, eN)
	a = m.M
	if eO != 0 {
		goto aT
	}
	cC = f
	cD = 404
	cE = 0
	goto T
L:
	*(*int32)(unsafe.Add(a, uint32(bk))) = b4 + 1
	bl = bk
	goto M
aA:
	if b1 <= x {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+16+x<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b3 {
		bl = bj
		goto M
	}
	b4 = b3
	bk = bj
	goto L
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
l:
	e3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[179])))
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cx == 0 {
		goto aU
	}
	e5 = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, w, cw, e)
	a = m.M
	cy = e5
aV:
	if 0 <= cy {
		goto aW
	}
	dF = 414
	dG = c
	dH = d
	dI = g
	dJ = h
	goto ao
aP:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto W
	}
	eS = m.G11
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cb, eT)
	a = m.M
	if eU != 0 {
		goto aX
	}
	Y = b
	Z = c
	aa = e
	ab = d
	ac = g
	ad = h
	ae = 413
	goto b
W:
	cc = Fn9257(m, bm)
	a = m.M
	if cc != 0 {
		r = cc
		goto V
	}
	Y = b
	Z = c
	aa = e
	ab = d
	ac = g
	ad = h
	ae = 413
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aQ:
	eY = m.Env.PyObject_GetAttr(m, r, cd)
	a = m.M
	s = eY
	goto aR
aS:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	eZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e0 = m.G43
	if eZ == e0 {
		goto aY
	}
	cl = -2147483647
	as = s
	al = 0
	cm = bZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	bp = Fn9246(m, as, cm, cl)
	a = m.M
	if al == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	cp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	if bp != 0 {
		goto a0
	}
	Y = b
	Z = c
	aa = e
	ab = d
	ac = g
	ad = h
	ae = 413
	goto b
aY:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ci {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci + 1
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cl = 2
	as = bn
	al = bo
	cm = b + 104
	goto aZ
a0:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		cC = bp
		cD = 413
		cE = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bp
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cs <= aU {
		goto aa
	}
	if aU <= cs>>1 {
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ct + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e1+aU<<2))) = o
a5:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto l
aa:
	e2 = m.Env.PyList_Append(m, e, o)
	a = m.M
	if e2 != -1 {
		goto a5
	}
	a7 = o
	a8 = c
	a9 = d
	ba = g
	bb = h
	bc = 413
	bd = 0
	goto D
aU:
	e6 = m.Env.PyObject_SetAttr(m, w, cw, e)
	a = m.M
	cy = e6
	goto aV
aW:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		af = b
		ag = c
		ah = cz
		ao = e
		ai = d
		aj = g
		ak = h
		goto m
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	af = b
	ag = c
	ah = cB
	ao = e
	ai = d
	aj = g
	ak = h
	goto m
Q:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	i = c0
	k = c2
	goto j
aD:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n != 0 {
		goto a6
	}
	q = j
	y = c
	z = f
	A = d
	B = g
	C = h
	D = 404
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cT + 1
	au = cS
	av = bs
	goto P
a7:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cQ + 1
a8:
	br = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= cR {
		au = aW
		av = br
		goto P
	}
	cS = aW
	bs = br
	cT = cR
	goto O
N:
	if at < 3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fa = m.G1
	fb = m.G25
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, fa+98363, b)
	a = m.M
	q = j
	y = c
	z = f
	A = d
	B = g
	C = h
	D = 404
	goto a
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cM == 2 {
		goto a7
	}
	at = cM
	goto N
a9:
	cN = 404
	if at < 0 {
		q = j
		y = c
		z = f
		A = d
		B = g
		C = h
		D = cN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	cO = m.G1
	if at == 1 {
		goto ba
	}
	cP = 24710
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO + cP
	fe = m.G25
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, cO+49421, b+16)
	a = m.M
	q = j
	y = c
	z = f
	A = d
	B = g
	C = h
	D = cN
	goto a
ba:
	cP = 98896
	goto bb
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	G = m.T0[bt].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if G == 0 {
		dR = 0
		goto F
	}
	aw = m.T0[bt].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aw == 0 {
		dR = 1
		goto F
	}
	fi = m.T0[bt].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fj = Fn9348(m, fi, 2)
	a = m.M
	if !(0 <= fj) {
		H = aw
		I = c
		J = f
		K = d
		L = g
		N = h
		O = 404
		P = n
		Q = G
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		i = G
		k = aw
		goto j
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		i = G
		k = aw
		goto j
	}
	c0 = G
	c1 = n
	c2 = aw
	goto Q
aF:
	if c8 == 0 {
		goto aJ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c9 <= aX {
		goto ac
	}
	if aX <= c9>>1 {
		goto ac
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = da + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX + 1
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fk+aX<<2))) = i
	x = am
	g = i
	h = k
	goto K
ac:
	fl = m.Env.PyList_Append(m, c, i)
	a = m.M
	if fl != -1 {
		x = am
		g = i
		h = k
		goto K
	}
	goto aO
k:
	az = m.Env.PyList_New(m, int32(1))
	a = m.M
	if az != 0 {
		goto bd
	}
	dL = 410
	dM = 0
	goto J
aK:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto be
	}
	fp = m.G11
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, dd, fq)
	a = m.M
	if fr == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	de = Fn9257(m, bu)
	a = m.M
	if de == 0 {
		goto H
	}
	t = de
	goto S
aL:
	fv = m.Env.PyObject_GetAttr(m, t, df)
	a = m.M
	u = fv
	goto aM
aN:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto ad
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	fw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fx = m.G43
	if fw == fx {
		goto bf
	}
	do = -2147483647
	ay = u
	an = 0
	dp = bZ
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	bx = Fn9246(m, ay, dp, do)
	a = m.M
	if an == 0 {
		goto z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto ae
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	by = 0
	if bx == by {
		dL = dh
		dM = by
		goto J
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p != 0 {
		goto bh
	}
	q = bx
	y = c
	z = f
	A = d
	B = i
	C = k
	D = 409
	goto a
bf:
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dk {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dk + 1
bi:
	dl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dl + 1
bj:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	do = 2
	ay = bv
	an = bw
	dp = b + 104
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bx
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < du {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = du + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d
	dv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dv <= aY {
		goto ag
	}
	if aY <= dv>>1 {
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dw + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY + 1
	fy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fy+aY<<2))) = p
bm:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dx {
		goto k
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dy
	if dy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto k
ag:
	fz = m.Env.PyList_Append(m, e, p)
	a = m.M
	if fz != -1 {
		goto bm
	}
	dN = 409
	dO = p
	dP = by
	goto I
bd:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dz + 1
bn:
	fA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(fA))) = i
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dC + 1
bo:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		aR = am
		c = az
		d = k
		aS = i
		aT = k
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		aR = am
		c = az
		d = k
		aS = i
		aT = k
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aR = am
	c = az
	d = k
	aS = i
	aT = k
	goto v
at:
	dV = 98896
	goto au
}
