//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p95"
	"unsafe"
)

func Fn749(m *base.Module) int32 {
	a := m.M
	var l, b, e, n, g, c, o, p, q, h, f, i, d, r, j, k int32
	var s, t, u, v, w int64
	l = m.G0
	b = l - 32
	m.G0 = b
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	s = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	g = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = h
	if h == 0 {
		goto a
	}
	f = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	i = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	v = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	j = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = j
	if j != 0 {
		k = 0
		goto b
	}
a:
	k = -1
b:
	m.G0 = b + 32
	return k
}
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, cq, b, T, z, U, aB, V, aC, W, aD, X, aE, Y, aF, cr int32
	var cs, Z, aG, aa, ab, ac, aH, aI, aJ, ad, ae, ct, aK, aL, cu, cv int32
	var af, aM, ag, aN, cw, aO, cx, cy, aP, cz, aQ, cA, aR, A, aS, cB int32
	var aT, cC, aU, B, aV, cD, aW, cE, aX, C, aY, ah, ai, aZ, cF, a0 int32
	var a1, aj, h, i, cG, cH, cI, cJ, a2, ak, D, a3, a4, E, a5, a6 int32
	var a7, F, a8, al, am, an, ao, a9, ap, ba, cK, bb, cL, bc, aq, cM int32
	var bd, cN, be, ar, cO, bf, cP, bg, j, k, l, bh, bi, cQ, as, cR int32
	var r, bj, s, cS, bk, bl, cT, cU, cV, bm, cW, cX, cY, bn, c, cZ int32
	var c0, c1, c2, c3, bo, at, au, bp, bq, c4, br, c5, av, c6, t, bs int32
	var bt, c7, c8, c9, bu, da, aw, db, u, bv, bw, dc, dd, de, bx, by int32
	var bz, f, df, dg, ax, ay, bA, bB, bC, bD, bE, v, n, bF, bG, bH int32
	var bI, bJ, bK, e, dh, bL, di, bM, dj, dk, g, G, bN, dl, dm, az int32
	var aA, bO, bP, bQ, bR, bS, w, o, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, d, b3, p, H, b4, b5, I, b6, b7, J, b8, b9, K, ca int32
	var cb, L, cc, cd, x, N, dn, do, dp, O, ce, cf, P, cg, ch, Q int32
	var ci, cj, R, ck, cl, S, cm, cn, co, y int32
	var cp, dq, dr, ds int64
	_, _, _ = cS, cV, dp
	q = 0
	cq = m.G0
	b = cq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	T = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	if l3 == q {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 44825
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27635
	cS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	bk = s + 6745
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	if l2 < 2 {
		goto T
	}
	bl = 5
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, s+124861, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ch
	if ch != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	co = m.G1
	Fn2093(m, co+44658, 248, co+4405)
	a = m.M
	y = 0
f:
	m.G0 = b + 128
	return y
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 44825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27635
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, N+124861, b+32)
	a = m.M
	goto d
V:
	x = i + 2
	goto b
W:
	x = i + 3
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		y = p
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		y = p
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		y = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = p
	goto f
a:
	b3 = m.G1
	Fn2093(m, b3+44658, d, b3+4405)
	a = m.M
	p = 0
	goto k
p:
	cZ = m.G18
	if c == cZ {
		goto z
	}
	c0 = m.G17
	if c == c0 {
		goto z
	}
	c1 = m.G5
	if c != c1 {
		goto X
	}
z:
	c2 = m.G18
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = c3
	bp = base.B2i32(c == c2)
Y:
	if 1073741823 < au {
		goto A
	}
	bq = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	c4 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[17])))
	if bp == 0 {
		goto Z
	}
	c5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[18])))
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, br, av, c6)
	a = m.M
	if t == 0 {
		goto aa
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		e = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
	e = t
B:
	dh = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[19])))
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bM == 0 {
		goto ab
	}
	dj = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, e, bL)
	a = m.M
	g = dj
ac:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto ad
	}
	if 1073741823 < G {
		goto C
	}
	bN = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dm = m.G12
	if dl == dm {
		goto ae
	}
	bS = b + 64 | 4
	w = g
	o = 0
	bT = -2147483644
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bU = Fn2079(m, w, bS, bT)
	a = m.M
	if o == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bX {
		goto D
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if bU != 0 {
		p = bU
		goto k
	}
	d = 257
	goto a
ag:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto E
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bm, cX)
	a = m.M
	if cY != 0 {
		goto ah
	}
	d = 256
	goto a
c:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[17])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[18])))
	cR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, as, cR)
	a = m.M
	if r == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		c = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + 1
	c = r
	goto p
t:
	ak = 0
	switch l2 + -2 {
	case 0:
		al = q
		am = ak
		an = ak
		goto F
	case 1:
		a6 = ak
		a7 = q
		goto G
	case 2:
		a4 = q
		goto H
	case 3:
		goto ai
	default:
		goto Q
	}
u:
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+87)))
	if cs&4 == 0 {
		goto aj
	}
	Z = l2 << 2
	aG = l1 + Z
	aa = b + 64 + Z
	ab = 0
ak:
	ac = ab << 2
	aH = *(*int32)(unsafe.Add(a, uint32(l3+16+ac)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aI == 0 {
		goto al
	}
	aJ = aI
	ad = aa + 4
	ae = b + 96 + Z
am:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ct == aH {
		goto an
	}
	aK = 4
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aL != 0 {
		aJ = aL
		ad = ad + aK
		ae = ae + aK
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cu = m.G1
	cv = Fn2197(m, aH, b+64, aa, b+124, cu+44825)
	a = m.M
	switch cv + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ao
	}
I:
	aO = ab + 1
	if aO != z {
		ab = aO
		goto ak
	}
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP != 0 {
		A = aP
		goto aq
	}
	cz = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aQ {
		goto ar
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aQ + 1
ar:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	A = aR
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aS != 0 {
		B = aS
		goto as
	}
	cB = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aT {
		goto at
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aT + 1
at:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	B = aU
as:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV != 0 {
		C = aV
		goto au
	}
	cD = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aW {
		goto av
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aW + 1
av:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	C = aX
au:
	if 1 < l2 {
		j = C
		k = A
		l = B
		goto c
	}
	aY = (2 - l2) & 3
	if aY == 0 {
		aj = l2
		goto aw
	}
	ah = b + 96 + l2<<2
	ai = l2
	aZ = aY
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cF == 0 {
		x = ai
		goto b
	}
	a0 = ai + 1
	a1 = aZ + -1
	if a1 != 0 {
		ah = ah + 4
		ai = a0
		aZ = a1
		goto ax
	}
	aj = a0
aw:
	if uint32(l2+1) < 3 {
		j = C
		k = A
		l = B
		goto c
	}
	h = b + 96 + aj<<2
	i = aj
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if cG == 0 {
		x = i
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if cH != 0 {
		goto az
	}
	x = i + 1
	goto b
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto v
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto w
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto x
P:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto y
aj:
	cx = m.G1
	cy = Fn2199(m, l3, b+64, b+96, l2, z, cx+44825, 1)
	a = m.M
	if cy < 0 {
		goto d
	}
	goto ap
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(aG+ac)))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+cw<<2))) = ag
	goto I
an:
	af = *(*int32)(unsafe.Add(a, uint32(aG+ac)))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	goto I
az:
	cI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if cI == 0 {
		goto V
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cJ == 0 {
		goto W
	}
	a2 = i + 4
	if a2 != 2 {
		h = h + 16
		i = a2
		goto ay
	}
	j = C
	k = A
	l = B
	goto c
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	if am != 0 {
		aq = am
		goto aJ
	}
	cK = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bb {
		goto aK
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = bb + 1
aK:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	aq = bc
aJ:
	if an != 0 {
		ar = an
		goto aL
	}
	cM = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bd {
		goto aM
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bd + 1
aM:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	ar = be
aL:
	if al != 0 {
		j = al
		k = aq
		l = ar
		goto c
	}
	cO = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < bf {
		goto aN
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = bf + 1
aN:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	j = bg
	k = aq
	l = ar
	goto c
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	al = a7
	am = F
	an = a6
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	a6 = E
	a7 = a4
	goto G
ai:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	a4 = D
	goto H
R:
	bk = s + 7219
	goto S
T:
	bl = 2
	goto U
E:
	bn = Fn2096(m, as)
	a = m.M
	if bn != 0 {
		c = bn
		goto p
	}
	d = 256
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
J:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	d = b2
	goto a
r:
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dg = m.G12
	if df == dg {
		goto aR
	}
	bE = b + 64 | 4
	v = f
	n = 0
	bF = -2147483644
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bG = Fn2079(m, v, bE, bF)
	a = m.M
	if n == 0 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if bG != 0 {
		p = bG
		goto k
	}
	d = 263
	goto a
aT:
	if at <= 1073741823 {
		goto aU
	}
	d = 256
	goto a
X:
	bo = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo < 0 {
		goto aT
	}
	au = at
	bp = bo
	goto Y
Z:
	da = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[20])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, br, aw, db)
	a = m.M
	if u == 0 {
		goto aV
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		f = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
	f = u
	goto r
aa:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto L
	}
	c7 = m.G22
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bt, c8)
	a = m.M
	if c9 != 0 {
		goto aW
	}
	d = 257
	goto a
L:
	bu = Fn2096(m, av)
	a = m.M
	if bu != 0 {
		e = bu
		goto B
	}
	d = 257
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aV:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto M
	}
	dc = m.G22
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bw, dd)
	a = m.M
	if de != 0 {
		goto aX
	}
	d = 263
	goto a
M:
	bx = Fn2096(m, aw)
	a = m.M
	if bx != 0 {
		f = bx
		goto r
	}
	d = 263
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aU:
	by = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	bz = 256
	if by == 0 {
		b1 = c
		b2 = bz
		goto J
	}
	d = bz
	goto a
aR:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA + 1
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB + 1
aZ:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bE = b + 64
	v = ax
	n = ay
	bF = 5
	goto aS
ab:
	dk = m.Env.PyObject_GetAttr(m, e, bL)
	a = m.M
	g = dk
	goto ac
ad:
	if G <= 1073741823 {
		goto a0
	}
	d = 257
	goto a
ae:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bO + 1
a1:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bP + 1
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bS = b + 64
	w = az
	o = aA
	bT = 5
	goto af
a0:
	bZ = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	b0 = 257
	if bZ != 0 {
		d = b0
		goto a
	}
	b1 = e
	b2 = b0
	goto J
}
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cg, b, as, I, at, Z, au, aa, av, ab, aw, ac, ch, ci, ad int32
	var ax, ae, ay, af, az, J, cj, ck, cl, ag, cm, cn, aA, aB, ah, ai int32
	var co, aj, ak, v, w, cp, cq, cr, cs, aC, aD, K, aE, L, al, aF int32
	var ct, aG, aH, A, cu, cv, aI, aJ, aK, aL, aM, c, aN, N, aO, x int32
	var aP, cw, cx, h, aQ, aR, t, cy, cz, cA, cB, aS, aT, aU, aV, aW int32
	var cC, am, cD, B, aX, aY, cE, cF, cG, aZ, i, cH, a0, cI, a1, cJ int32
	var cK, o, O, a2, cL, cM, an, ao, a3, a4, a5, a6, C, a7, y, a8 int32
	var j, a9, ba, bb, bc, cN, cO, cP, cQ, bd, be, bf, bg, bh, cR, cS int32
	var cT, cU, bi, cV, cW, f, bj, ap, cX, cY, bk, D, u, bl, bm, bn int32
	var bo, bp, cZ, bq, c0, br, c1, c2, p, bs, bt, bu, c3, c4, c5, c6 int32
	var c7, aq, c8, c9, k, bv, bw, bx, P, by, da, bz, bA, z, db, dc int32
	var bB, bC, bD, bE, s, bF, bG, dd, E, de, df, dg, dh, di, l, bH int32
	var bI, bJ, bK, dj, dk, bL, dl, dm, dn, F, Q, bM, bN, bO, bP, bQ int32
	var do, dp, bR, R, bS, bT, q, r, bU, bV, d, e, bW, bX, bY, bZ int32
	var n, g, b0, b1, S, b2, b3, T, b4, b5, U, b6, b7, G, V, dq int32
	var dr, ds, W, b8, b9, X, ca, cb, Y, cc, cd, ce, H int32
	var dt, du, cf int64
	_, _, _, _, _, _ = cl, cu, c7, db, dp, ds
	ar = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	as = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	if l3 == ar {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 69283
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 27635
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, J+124861, b+16)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	ce = m.G1
	Fn2724(m, ce+69256, 93, ce+1481)
	a = m.M
	H = 0
g:
	m.G0 = b + 112
	return H
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 69283
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 27635
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, V+124861, b+48)
	a = m.M
	goto e
P:
	G = w + 2
	goto d
Q:
	G = w + 3
	goto d
R:
	G = l2 + ai
	goto d
h:
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[23])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[24])))
	if aF < 1 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if ct != 12 {
		goto s
	}
	aG = m.G1
	aH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[24]))) = aH
	A = *(*int32)(unsafe.Add(a, uint32(aG+972996+aH<<2)+740))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	cu = m.Env.PyObject_Init(m, A, K)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	c = A
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		x = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aN + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		x = N
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aO + 1
	x = N
t:
	aP = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	h = m.Env.PyObject_VectorcallMethod(m, cx, b+80, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	t = 94
	if h == 0 {
		d = c
		e = t
		goto a
	}
	cy = m.G18
	if h == cy {
		goto v
	}
	cz = m.G17
	if h == cz {
		goto v
	}
	cA = m.G5
	if h != cA {
		goto T
	}
v:
	cB = m.G18
	aT = base.B2i32(h == cB)
U:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aT != 0 {
		goto x
	}
	aW = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[27])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	cD = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, am, cD)
	a = m.M
	if B == 0 {
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		i = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	i = B
y:
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[29])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto W
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, i, a0)
	a = m.M
	o = cJ
X:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 0 {
		goto Y
	}
	if 1073741823 < O {
		goto z
	}
	a2 = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cM = m.G12
	if cL == cM {
		goto Z
	}
	C = o
	a7 = b + 84
	y = 0
	a8 = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	j = Fn2715(m, C, a7, a8)
	a = m.M
	if y == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if j == 0 {
		d = c
		e = t
		goto a
	}
	cN = m.G18
	if j == cN {
		goto B
	}
	cO = m.G17
	if j == cO {
		goto B
	}
	cP = m.G5
	if j != cP {
		goto ab
	}
B:
	cQ = m.G18
	bf = base.B2i32(j == cQ)
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if bf == 0 {
		goto x
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[30])))
	cT = m.Env.PyObject_GetOptionalAttr(m, aE, cS, b+80)
	a = m.M
	if cT != 0 {
		goto ad
	}
	cU = m.G17
	bi = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < bi {
		goto ae
	}
	cV = m.G17
	*(*int32)(unsafe.Add(a, uint32(cV))) = bi + 1
ae:
	cW = m.G17
	D = 0
	u = cW
i:
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if D == 0 {
		goto af
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = c
		g = bn
		goto b
	}
	bp = m.G17
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = c
	g = bp
b:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		H = g
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		H = g
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = g
	goto g
F:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		ak = l2
		goto ag
	}
	ah = b + 96 + l2<<2
	ai = 0
ah:
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if co == 0 {
		goto R
	}
	aj = ai + 1
	if aB^aj != 3 {
		ah = ah + 4
		ai = aj
		goto ah
	}
	ak = l2 + aj
ag:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 96 + ak<<2
	w = ak
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if cp == 0 {
		G = w
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cq != 0 {
		goto aj
	}
	G = w + 1
	goto d
M:
	ag = 0
	cm = m.G1
	cn = Fn2813(m, l3, at, b+80, ag, b+96, l2, I, cm+69283, ag)
	a = m.M
	if cn < ag {
		goto e
	}
	goto F
p:
	if l2 != 3 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	goto h
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = 0
	ch = m.G1
	ci = Fn2813(m, l3, at, b+80, ac, b+96, l2, I, ch+69283, ac)
	a = m.M
	if ci < ac {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto F
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto q
N:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	goto r
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cr == 0 {
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cs == 0 {
		goto Q
	}
	aC = w + 4
	if aC != 3 {
		v = v + 16
		w = aC
		goto ai
	}
	goto h
x:
	bX = m.G17
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		n = c
		g = bX
		goto b
	}
	bZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	n = c
	g = bZ
	goto b
a:
	bW = m.G1
	Fn2724(m, bW+69256, e, bW+1481)
	a = m.M
	n = d
	g = 0
	goto b
s:
	cv = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aI = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, K, 0)
	a = m.M
	if aI != 0 {
		c = aI
		goto S
	}
	aJ = 93
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		d = aK
		e = aJ
		goto a
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	d = aM
	e = aJ
	goto a
c:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		d = c
		e = r
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		d = c
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = c
	e = r
	goto a
T:
	aS = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto U
	}
	q = h
	r = 94
	goto c
V:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aq
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aY, cF)
	a = m.M
	if cG == 0 {
		d = c
		e = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aZ = Fn2727(m, am)
	a = m.M
	if aZ == 0 {
		d = c
		e = t
		goto a
	}
	i = aZ
	goto y
W:
	cK = m.Env.PyObject_GetAttr(m, i, a0)
	a = m.M
	o = cK
	goto X
Y:
	if 1073741823 < O {
		d = c
		e = t
		goto a
	}
	be = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		d = c
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = t
	goto a
Z:
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	C = an
	a7 = b + 80
	y = ao
	a8 = 2
	goto aa
ab:
	bd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bd {
		bf = bd
		goto ac
	}
	q = j
	r = 94
	goto c
ad:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		d = c
		e = 96
		goto a
	}
	bj = m.G18
	ap = base.B2i32(f == bj)
	if f == bj {
		D = ap
		u = f
		goto i
	}
	cX = m.G17
	if f == cX {
		D = ap
		u = f
		goto i
	}
	cY = m.G5
	if f == cY {
		D = ap
		u = f
		goto i
	}
	bk = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bk {
		D = bk
		u = f
		goto i
	}
	q = f
	r = 96
	goto c
af:
	cZ = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[31])))
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if br == 0 {
		goto at
	}
	c1 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, al, bq)
	a = m.M
	p = c1
au:
	if p != 0 {
		goto av
	}
	d = c
	e = 100
	goto a
at:
	c2 = m.Env.PyObject_GetAttr(m, al, bq)
	a = m.M
	p = c2
	goto au
av:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bt == 0 {
		goto aw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu != 0 {
		goto ax
	}
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = m.G1
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+65850, b)
	a = m.M
	q = p
	r = 100
	goto c
ax:
	aq = 100
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[32])))
	k = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, p, c9)
	a = m.M
	if k == 0 {
		q = p
		r = aq
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[33])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[34])))
	if by < 1 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if da != 20 {
		goto I
	}
	bz = m.G1
	bA = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[34]))) = bA
	z = *(*int32)(unsafe.Add(a, uint32(bz+972996+bA<<2)+776))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(z))) = cf
	db = m.Env.PyObject_Init(m, z, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	s = z
ay:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
az:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
aA:
	dd = m.G2
	E = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	df = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	l = Fn2822(m, de, dd+1396, df, s, dg, dh, di)
	a = m.M
	if l == 0 {
		F = s
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(dk)
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	if dj != bL {
		dl = m.G1
		dm = m.G9
		dn = *(*int32)(unsafe.Add(a, uint32(dm)))
		m.Env.PyErr_SetString(m, dn, dl+54900)
		a = m.M
		q = l
		r = aq
		goto c
	}
	do = m.G5
	dp = Fn2740(m, l, do, b+80)
	a = m.M
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(bR)
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == bR {
		q = l
		r = aq
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		n = c
		g = R
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		n = c
		g = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = c
	g = R
	goto b
o:
	Q = 100
	bM = m.G1
	Fn2724(m, bM+34510, Q, bM+1481)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		d = c
		e = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		d = c
		e = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = c
	e = Q
	goto a
I:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+152))
	bB = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if bB != 0 {
		s = bB
		goto ay
	}
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		F = bC
		goto o
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	F = bE
	goto o
}
func Fn3722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cE, b, w, cF, aa, ab, aE, ac, aF, ad, aG, ae, aH, af, aI, ag int32
	var aJ, ah, cG, cH, aK, cI, x, aL, ai, aM, cJ, y, aN, aj, aO, cK int32
	var aP, cL, aQ, ak, aR, cM, aS, cN, aT, al, aU, cO, aV, cP, aW, am int32
	var cQ, z, cR, cS, cT, A, aX, aY, d, B, aZ, a0, C, a1, a2, a3 int32
	var D, a4, a5, a6, a7, E, a8, a9, ba, bb, bc, F, bd, an, ao, ap int32
	var aq, ar, as, be, cU, G, bf, at, cV, H, bg, au, cW, bh, cX, bi int32
	var av, cY, bj, cZ, bk, aw, c0, bl, c1, bm, p, c, I, J, K, c2 int32
	var bn, bo, c3, c4, bp, l, c5, bq, br, bs, c6, c7, c8, L, bt, bu int32
	var N, bv, bw, O, bx, by, P, bz, bA, Q, bB, bC, bD, bE, c9, ax int32
	var da, q, bF, bG, db, dc, dd, bH, g, de, bI, df, bJ, dg, dh, i int32
	var R, bK, di, dj, ay, az, bL, bM, bN, bO, n, r, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, j, bZ, dk, aA, dl, s, b0, b1, dm, dn int32
	var do, b2, b3, b4, h, dp, b5, dq, b6, dr, ds, k, S, b7, dt, du int32
	var aB, aC, b8, b9, ca, cb, o, t, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, e, f, cp, T, u, cq, cr, U, cs, ct, V int32
	var cu, cv, W, cw, cx, X, cy, cz, Y, cA, cB, Z, cC, cD, v int32
	var aD, dv, dw, dx int64
	_, _, _ = cT, c5, c8
	cE = m.G0
	b = cE - 128
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	w = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cF
	dv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	if l3 == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto e
	}
	if aa == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49954
	c5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	bq = l + 6745
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	if l2 < 1 {
		goto W
	}
	br = 6
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	if l2 < 1 {
		goto Y
	}
	bs = l + 27635
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, l+124861, b)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto h
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bD = m.G1
	Fn3457(m, bD+49941, 962, bD+4472)
	a = m.M
	v = 0
c:
	m.G0 = b + 128
	return v
z:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto A
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto k
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		v = u
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		v = u
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	v = u
	goto c
a:
	cp = m.G1
	Fn3457(m, cp+49941, e, cp+4472)
	a = m.M
	T = f
	u = bo
	goto z
aa:
	if bp != 0 {
		j = c
		goto B
	}
	bE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[47])))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[48])))
	da = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ax, da)
	a = m.M
	if q == 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		g = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bF + 1
	g = q
C:
	de = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[50])))
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bJ == 0 {
		goto ac
	}
	dg = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, g, bI)
	a = m.M
	i = dg
ad:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto ae
	}
	if 1073741823 < R {
		goto D
	}
	bK = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	di = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dj = m.G12
	if di == dj {
		goto af
	}
	n = 0
	r = i
	bP = b + 100
	bQ = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	bR = 0
	bS = Fn3468(m, r, bP, bQ, bR)
	a = m.M
	if n == bR {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if bS != 0 {
		goto ah
	}
	e = 969
	f = c
	goto a
d:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ai:
	bo = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[46])))
	bp = m.Env.PySequence_Contains(m, p, c4)
	a = m.M
	if bo <= bp {
		goto aa
	}
	e = 968
	f = c
	goto a
s:
	d = 0
	switch l2 + -1 {
	case 0:
		an = d
		ao = d
		ap = d
		aq = d
		ar = d
		goto F
	case 1:
		a9 = d
		ba = d
		bb = d
		bc = d
		goto G
	case 2:
		a5 = d
		a6 = d
		a7 = d
		goto H
	case 3:
		a2 = d
		a3 = d
		goto I
	case 4:
		a0 = d
		goto J
	case 5:
		goto aj
	default:
		goto T
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
t:
	ah = 0
	cG = m.G1
	cH = Fn3584(m, l3, l1+l2<<2, b+96, ah, b+64, l2, aa, cG+49954, ah)
	a = m.M
	if cH < ah {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK != 0 {
		ai = aK
		goto ak
	}
	cI = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[44])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ai = x
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		aj = aM
		goto am
	}
	cJ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[45])))
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aj = y
am:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO != 0 {
		ak = aO
		goto ao
	}
	cK = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aP {
		goto ap
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aP + 1
ap:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	ak = aQ
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR != 0 {
		al = aR
		goto aq
	}
	cM = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aS {
		goto ar
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aS + 1
ar:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	al = aT
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU != 0 {
		am = aU
		goto as
	}
	cO = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aV {
		goto at
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aV + 1
at:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	am = aW
as:
	if l2 != 0 {
		p = ai
		c = ak
		I = aj
		J = al
		K = am
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cQ != 0 {
		p = ai
		c = ak
		I = aj
		J = al
		K = am
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 49954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, z+124861, b+32)
	a = m.M
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	goto t
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto u
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto v
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aG + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	goto x
S:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto y
F:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	if an != 0 {
		at = an
		goto aB
	}
	cU = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[44])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	at = G
aB:
	if ap != 0 {
		au = ap
		goto aD
	}
	cV = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[45])))
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	au = H
aD:
	if ao != 0 {
		av = ao
		goto aF
	}
	cW = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < bh {
		goto aG
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = bh + 1
aG:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	av = bi
aF:
	if aq != 0 {
		aw = aq
		goto aH
	}
	cY = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < bj {
		goto aI
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bj + 1
aI:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	aw = bk
aH:
	if ar != 0 {
		p = at
		c = av
		I = au
		J = aw
		K = ar
		goto d
	}
	c0 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < bl {
		goto aJ
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = bl + 1
aJ:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	p = at
	c = av
	I = au
	J = aw
	K = bm
	goto d
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	an = F
	ao = bb
	ap = bc
	aq = ba
	ar = a9
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a9 = a5
	ba = a6
	bb = a7
	bc = E
	goto G
I:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	a5 = a2
	a6 = a3
	a7 = D
	goto H
J:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a1 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	a2 = a0
	a3 = C
	goto I
aj:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	a0 = B
	goto J
U:
	bq = l + 7219
	goto V
W:
	br = 1
	goto X
Y:
	bs = l + 125320
	goto Z
K:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	e = cn
	f = co
	goto a
q:
	dp = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[49])))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if b6 == 0 {
		goto aP
	}
	dr = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, h, b5)
	a = m.M
	k = dr
aQ:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		goto aR
	}
	if 1073741823 < S {
		goto L
	}
	b7 = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	du = m.G12
	if dt == du {
		goto aS
	}
	o = 0
	t = k
	cc = b + 96 | 4
	cd = -2147483642
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ce = 0
	cf = Fn3468(m, t, cc, cd, ce)
	a = m.M
	if o == ce {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	if cf == 0 {
		goto aU
	}
	T = j
	u = cf
	goto z
ae:
	if R <= 1073741823 {
		goto aV
	}
	e = 969
	f = c
	goto a
B:
	bZ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[48])))
	dl = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aA, dl)
	a = m.M
	if s == 0 {
		goto aW
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		h = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b0 + 1
	h = s
	goto q
ab:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto N
	}
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bG, dc)
	a = m.M
	if dd != 0 {
		goto aX
	}
	e = 969
	f = c
	goto a
N:
	bH = Fn3476(m, ax)
	a = m.M
	if bH != 0 {
		g = bH
		goto C
	}
	e = 969
	f = c
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
ac:
	dh = m.Env.PyObject_GetAttr(m, g, bI)
	a = m.M
	i = dh
	goto ad
af:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bL + 1
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bM + 1
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	n = az
	r = ay
	bP = b + 96
	bQ = 2
	goto ag
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	j = bS
	goto B
aW:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto Q
	}
	dm = m.G22
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, b1, dn)
	a = m.M
	if do != 0 {
		goto a0
	}
	e = 970
	f = j
	goto a
Q:
	b2 = Fn3476(m, aA)
	a = m.M
	if b2 != 0 {
		h = b2
		goto q
	}
	e = 970
	f = j
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aV:
	b3 = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	b4 = 969
	if b3 != 0 {
		e = b4
		f = c
		goto a
	}
	cm = g
	cn = b4
	co = c
	goto K
aP:
	ds = m.Env.PyObject_GetAttr(m, h, b5)
	a = m.M
	k = ds
	goto aQ
aR:
	if S <= 1073741823 {
		goto a1
	}
	e = 970
	f = j
	goto a
aS:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8 + 1
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b9 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b9 + 1
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	o = aC
	t = aB
	cc = b + 96
	cd = 7
	goto aT
aU:
	e = 970
	f = j
	goto a
a1:
	ck = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	cl = 970
	if ck != 0 {
		e = cl
		f = j
		goto a
	}
	cm = h
	cn = cl
	co = j
	goto K
}
func Fn4063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, b, aF, ct, O, aG, ag, aH, ah, aI, ai, cu, cv, aj, aJ, ak int32
	var aK, P, cw, cx, cy, al, cz, cA, aL, am, an, aM, cB, aN, aO, ao int32
	var p, q, cC, cD, cE, cF, aP, cG, aQ, ap, g, cH, aR, cI, cJ, i int32
	var aS, cK, aT, cL, aU, cM, cN, c, aV, aW, aX, cO, cP, B, C, aY int32
	var aZ, aq, ar, a0, a1, Q, k, n, R, a2, r, a3, a4, a5, a6, as int32
	var h, a7, a8, cQ, cR, cS, cT, a9, ba, bb, bc, bd, cU, at, be, S int32
	var cV, cW, cX, bf, s, cY, cZ, D, bg, bh, au, c0, c1, E, bi, bj int32
	var bk, av, bl, bm, bn, bo, bp, c2, aw, c3, F, bq, br, c4, c5, c6 int32
	var bs, j, c7, c8, ax, ay, bt, bu, bv, bw, bx, t, G, by, bz, d int32
	var bA, bB, bC, bD, bE, bF, c9, da, H, I, bG, bH, az, aA, bI, bJ int32
	var l, o, T, U, bK, u, bL, bM, bN, bO, bP, J, bQ, bR, db, dc int32
	var v, bS, bT, bU, bV, V, bW, bX, bY, bZ, b0, dd, de, b1, b2, b3 int32
	var W, X, Y, b4, b5, K, w, x, y, b6, b7, b8, b9, aB, aC, aD int32
	var e, f, ca, Z, cb, cc, cd, ce, aa, z, aE, cf, cg, ch, ci, A int32
	var ab, cj, ck, ac, cl, cm, L, ad, df, dg, dh, ae, cn, co, af, cp int32
	var cq, cr, N int32
	var di int64
	_, _ = cy, dh
	cs = m.G0
	b = cs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aF = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	di = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	if l3 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto p
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto q
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 64240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27635
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, P+124861, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	cr = m.G1
	Fn3936(m, cr+64212, 152, cr+2454)
	a = m.M
	N = 0
e:
	m.G0 = b + 80
	return N
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 64240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 27635
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ad+124861, b+32)
	a = m.M
	goto c
U:
	L = p + 2
	goto b
V:
	L = p + 3
	goto b
f:
	cG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[53])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aR == 0 {
		goto W
	}
	cI = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	i = cI
X:
	if i != 0 {
		goto Y
	}
	aS = m.G1
	Fn3936(m, aS+64212, 154, aS+2454)
	a = m.M
	A = 0
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		N = A
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		N = A
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		N = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	N = A
	goto e
s:
	aL = (2 - l2) & 3
	if aL == 0 {
		ao = l2
		goto Z
	}
	am = l2
	an = b + 72 + l2<<2
	aM = aL
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if cB == 0 {
		L = am
		goto b
	}
	aN = am + 1
	aO = aM + -1
	if aO != 0 {
		am = aN
		an = an + 4
		aM = aO
		goto aa
	}
	ao = aN
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ao
	q = b + 72 + ao<<2
ab:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if cC == 0 {
		L = p
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cD != 0 {
		goto ac
	}
	L = p + 1
	goto b
R:
	al = 0
	cz = m.G1
	cA = Fn4020(m, l3, aG, b+56, al, b+72, l2, O, cz+64240, al)
	a = m.M
	if cA < al {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto f
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = 0
	cu = m.G1
	cv = Fn4020(m, l3, aG, b+56, ai, b+72, l2, O, cu+64240, ai)
	a = m.M
	if cv < ai {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
S:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto q
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cE == 0 {
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cF == 0 {
		goto V
	}
	aP = p + 4
	if aP != 2 {
		p = aP
		q = q + 16
		goto ab
	}
	goto f
W:
	cJ = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	i = cJ
	goto X
Y:
	cK = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[54])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aU == 0 {
		goto ah
	}
	cM = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, i, aT)
	a = m.M
	c = cM
ai:
	if c != 0 {
		goto aj
	}
	Z = i
	cb = 154
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	ce = m.G1
	Fn3936(m, ce+64212, cb, ce+2454)
	a = m.M
	aa = 0
	if c == aa {
		A = aa
		goto r
	}
	z = aa
	aE = aa
u:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if z == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = aE
	goto r
ah:
	cN = m.Env.PyObject_GetAttr(m, i, aT)
	a = m.M
	c = cN
	goto ai
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
al:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G12
	if cO == cP {
		goto am
	}
	Q = b + 60
	k = 0
	n = c
	R = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	a2 = 0
	r = Fn3935(m, n, Q, R, a2)
	a = m.M
	if k == a2 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if r != 0 {
		goto an
	}
	e = 0
	f = 155
a:
	ca = m.G1
	Fn3936(m, ca+64212, f, ca+2454)
	a = m.M
	z = e
	aE = 0
	goto u
am:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
ap:
	aq = 2
	ar = b + 56
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		Q = ar
		k = C
		n = B
		R = aq
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		Q = ar
		k = C
		n = B
		R = aq
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = ar
	k = C
	n = B
	R = aq
	goto j
an:
	as = 0
	h = Fn4052(m, r, as, as)
	a = m.M
	if h != 0 {
		goto aq
	}
	K = r
	w = 0
	x = as
	y = 155
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b7
	if b7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	if x == 0 {
		e = w
		f = y
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		e = w
		f = y
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		e = w
		f = y
		goto a
	}
	aB = w
	aC = x
	aD = y
A:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	e = aB
	f = aD
	goto a
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cQ = m.G18
	if h == cQ {
		goto C
	}
	cR = m.G17
	if h == cR {
		goto C
	}
	cS = m.G5
	if h != cS {
		goto ar
	}
C:
	cT = m.G18
	bb = base.B2i32(h == cT)
as:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if bb == 0 {
		goto at
	}
	cU = m.G1
	at = 0
	be = 156
	S = m.Env.PyObject_Repr(m, ap)
	a = m.M
	if S == at {
		e = at
		f = be
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[55])))
	cW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cX = m.G27
	if cW == cX {
		s = S
		goto au
	}
	bf = Fn4064(m, S, cV)
	a = m.M
	if bf == 0 {
		e = at
		f = be
		goto a
	}
	s = bf
au:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[56])))
	D = m.Env.PyUnicode_Concat(m, cZ, s)
	a = m.M
	if D != 0 {
		goto av
	}
	Z = s
	cb = 156
	goto ak
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		e = W
		f = Y
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 == 0 {
		aB = W
		aC = X
		aD = Y
		goto A
	}
	e = W
	f = Y
	goto a
ar:
	a9 = 0
	ba = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a9 <= ba {
		bb = ba
		goto as
	}
	W = a9
	X = h
	Y = 155
	goto E
at:
	bp = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[57])))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[58])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aw, c3)
	a = m.M
	if F == 0 {
		goto aw
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		j = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bq + 1
	j = F
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = m.G12
	if c7 == c8 {
		goto ax
	}
	bx = b + 60
	t = 0
	G = j
	by = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	bz = 0
	d = Fn3935(m, G, bx, by, bz)
	a = m.M
	if t == bz {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if d == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
az:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = m.G12
	if c9 == da {
		goto aB
	}
	l = 0
	o = c
	T = b + 60
	U = -2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bK = 0
	u = Fn3935(m, o, T, U, bK)
	a = m.M
	if l == bK {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bP = 158
	if u != 0 {
		goto aC
	}
	K = d
	w = d
	x = 0
	y = bP
	goto y
av:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	c0 = m.G9
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	E = Fn3935(m, c1, b+60, -2147483647, au)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bk = 156
	if E == 0 {
		e = au
		f = bk
		goto a
	}
	av = 0
	Fn3969(m, E, av, av)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		e = av
		f = bk
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	bn = 0
	bo = 156
	if bm != 0 {
		e = bn
		f = bo
		goto a
	}
	aB = bn
	aC = E
	aD = bo
	goto A
m:
	e = 0
	f = 157
	goto a
aw:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aD
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, br, c5)
	a = m.M
	if c6 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bs = Fn3943(m, aw)
	a = m.M
	if bs == 0 {
		goto m
	}
	j = bs
	goto F
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bx = b + 56
	t = ay
	G = ax
	by = 2
	goto ay
aB:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bH + 1
aH:
	az = 2
	aA = b + 56
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		l = I
		o = H
		T = aA
		U = az
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		l = I
		o = H
		T = aA
		U = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = I
	o = H
	T = aA
	U = az
	goto n
aC:
	J = Fn4052(m, u, 1, 0)
	a = m.M
	if J == 0 {
		K = d
		w = d
		x = u
		y = bP
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	v = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if v == 0 {
		e = d
		f = 158
		goto a
	}
	V = Fn4047(m, v, ap)
	a = m.M
	if V == 0 {
		W = d
		X = v
		Y = 158
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	b1 = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483646), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if b1 != 0 {
		z = V
		aE = b1
		goto u
	}
	e = V
	f = 159
	goto a
}
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, b, aJ, cs, ab, aK, an, aL, ao, aM, ct, cu, ap, aN, aq, aO int32
	var ac, cv, cw, cx, cy, cz, aP, ar, as, aQ, cA, aR, aS, at, n, o int32
	var cB, cC, cD, cE, aT, cF, aU, ad, p, cG, aV, cH, cI, k, ae, cJ int32
	var cK, aW, aX, aY, aZ, cL, au, cM, C, a0, a1, cN, cO, cP, a2, cQ int32
	var a3, cR, a4, cS, cT, e, cU, cV, cW, cX, a5, a6, a7, a8, a9, cY int32
	var cZ, ba, c0, bb, c1, av, c2, D, bc, bd, c3, c4, c5, be, c6, aw int32
	var c7, E, bf, bg, c8, c9, da, bh, bi, db, ax, dc, F, bj, bk, dd int32
	var de, df, bl, f, l, dg, bm, dh, di, dj, dk, q, bn, bo, r, bp int32
	var bq, br, bs, dl, dm, af, bt, bu, bv, g, bw, dn, ay, do, G, bx int32
	var by, dp, dq, dr, bz, h, ds, dt, az, aA, bA, bB, bC, bD, H, s int32
	var bE, bF, du, dv, t, bG, bH, bI, bJ, bK, ag, bL, bM, bN, bO, i int32
	var bP, dw, aB, dx, I, bQ, bR, dy, dz, dA, bS, j, dB, dC, aC, aD int32
	var bT, bU, bV, bW, J, bX, u, bY, dD, dE, v, bZ, b0, b1, b2, b3 int32
	var b4, ah, b5, b6, b7, b8, aE, aF, aG, aH, K, L, N, b9, ca, O int32
	var P, Q, aI, w, x, y, z, cb, cc, R, S, T, U, V, W, cd int32
	var ce, X, Y, A, B, cf, cg, c, ch, d, ai, ci, cj, aj, ck, cl int32
	var Z, ak, dF, dG, dH, al, cm, cn, am, co, cp, cq, aa int32
	var dI int64
	_, _, _ = cx, dj, dH
	cr = m.G0
	b = cr - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	dI = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	if l3 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto t
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto u
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 6741
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 27635
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, ac+124861, b+16)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
h:
	cq = m.G1
	Fn4121(m, cq+6725, 541, cq+3506)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 6741
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 27635
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ak+124861, b+48)
	a = m.M
	goto d
X:
	Z = n + 2
	goto c
Y:
	Z = n + 3
	goto c
g:
	cF = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[63])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aV == 0 {
		goto Z
	}
	cH = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, aU)
	a = m.M
	k = cH
aa:
	if k != 0 {
		goto ab
	}
	c = 542
a:
	ch = m.G1
	Fn4121(m, ch+6725, c, ch+3506)
	a = m.M
	d = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		aa = d
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ck {
		aa = d
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cl
	if cl != 0 {
		aa = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aa = d
	goto f
v:
	aP = (2 - l2) & 3
	if aP == 0 {
		at = l2
		goto ac
	}
	ar = l2
	as = b + 72 + l2<<2
	aQ = aP
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if cA == 0 {
		Z = ar
		goto c
	}
	aR = ar + 1
	aS = aQ + -1
	if aS != 0 {
		ar = aR
		as = as + 4
		aQ = aS
		goto ad
	}
	at = aR
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = at
	o = b + 72 + at<<2
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if cB == 0 {
		Z = n
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cC != 0 {
		goto af
	}
	Z = n + 1
	goto c
U:
	cy = m.G1
	cz = Fn4214(m, l3, aK, b+80, b+72, l2, ab, cy+6741)
	a = m.M
	if cz < 0 {
		goto d
	}
	goto v
t:
	if l2 != 2 {
		goto W
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto g
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ct = m.G1
	cu = Fn4214(m, l3, aK, b+80, b+72, l2, ab, ct+6741)
	a = m.M
	if cu < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
V:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto u
af:
	cD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cD == 0 {
		goto X
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cE == 0 {
		goto Y
	}
	aT = n + 4
	if aT != 2 {
		n = aT
		o = o + 16
		goto ae
	}
	goto g
Z:
	cI = m.Env.PyObject_GetAttr(m, p, aU)
	a = m.M
	k = cI
	goto aa
ab:
	ae = 0
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[64])))
	aW = Fn4293(m, k, cK)
	a = m.M
	if ae <= aW {
		goto ak
	}
	aG = k
	aH = 542
w:
	K = aG
	L = 0
	N = aH
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b9 {
		O = ae
		P = L
		Q = N
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ca
	if ca != 0 {
		O = ae
		P = L
		Q = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	O = ae
	P = L
	Q = N
j:
	aI = 0
	if P == aI {
		R = O
		S = aI
		T = Q
		goto k
	}
	w = O
	x = aI
	y = P
	z = Q
l:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		R = w
		S = x
		T = z
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		R = w
		S = x
		T = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	R = w
	S = x
	T = z
k:
	if R == 0 {
		X = S
		Y = T
		goto m
	}
	U = R
	V = S
	W = T
y:
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		X = V
		Y = W
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		X = V
		Y = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	X = V
	Y = W
m:
	if X == 0 {
		c = Y
		goto a
	}
	A = X
	B = Y
n:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		c = B
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	c = B
	goto a
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aW == 0 {
		goto al
	}
	aZ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	au = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66])))
	cM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, au, cM)
	a = m.M
	if C == 0 {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		d = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
	d = C
	goto b
al:
	cQ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[67])))
	cR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a4 == 0 {
		goto an
	}
	cS = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, p, a3)
	a = m.M
	e = cS
ao:
	if e != 0 {
		goto ap
	}
	c = 544
	goto a
am:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto A
	}
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a1, cO)
	a = m.M
	if cP != 0 {
		goto aq
	}
	c = 543
	goto a
A:
	a2 = Fn4134(m, au)
	a = m.M
	if a2 != 0 {
		d = a2
		goto b
	}
	c = 543
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	cT = m.Env.PyObject_GetAttr(m, p, a3)
	a = m.M
	e = cT
	goto ao
ap:
	cU = m.G18
	if e == cU {
		goto B
	}
	cV = m.G17
	if e == cV {
		goto B
	}
	cW = m.G5
	if e != cW {
		goto ar
	}
B:
	cX = m.G18
	a7 = base.B2i32(e == cX)
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if a7 == 0 {
		goto at
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[68])))
	ba = Fn4239(m, ad, cZ)
	a = m.M
	if 0 <= ba {
		goto au
	}
	c = 545
	goto a
ar:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a5 <= a6 {
		a7 = a6
		goto as
	}
	K = e
	L = a5
	N = 544
	goto x
D:
	aG = i
	aH = 546
	goto w
o:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = aE
	goto b
p:
	bP = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[65])))
	aB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[69])))
	dx = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aB, dx)
	a = m.M
	if I == 0 {
		goto av
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		j = I
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ + 1
	j = I
E:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dC = m.G12
	if dB == dC {
		goto aw
	}
	J = j
	bX = b + 84
	u = 0
	bY = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	v = Fn4130(m, J, bX, bY)
	a = m.M
	if u == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto F
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	b3 = 546
	if v == 0 {
		aG = i
		aH = b3
		goto w
	}
	b4 = 0
	ah = Fn4233(m, i, v, b4)
	a = m.M
	if ah == b4 {
		K = i
		L = v
		N = b3
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		d = ah
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		d = ah
		goto b
	}
	aE = ah
	aF = v
	goto o
r:
	bw = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[69])))
	do = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ay, do)
	a = m.M
	if G == 0 {
		goto ay
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		h = G
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
	h = G
H:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = m.G12
	if ds == dt {
		goto az
	}
	H = h
	s = 0
	bE = b + 84
	bF = -2147483646
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	t = Fn4130(m, H, bE, bF)
	a = m.M
	if s == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if t != 0 {
		goto aB
	}
	A = g
	B = 548
	goto n
at:
	bi = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[65])))
	ax = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[72])))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, db, ax, dc)
	a = m.M
	if F == 0 {
		goto aC
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		f = F
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bj + 1
	f = F
J:
	l = m.Env.PyObject_Repr(m, ad)
	a = m.M
	if l != 0 {
		goto aD
	}
	U = f
	V = 0
	W = 550
	goto y
au:
	c0 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[65])))
	if ba == 0 {
		goto aE
	}
	c1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[73])))
	c2 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, bb, av, c2)
	a = m.M
	if D == 0 {
		goto aF
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		i = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
	i = D
	goto p
aE:
	c6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[74])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bb, aw, c7)
	a = m.M
	if E == 0 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		g = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + 1
	g = E
	goto r
aF:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto K
	}
	c3 = m.G22
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bd, c4)
	a = m.M
	if c5 != 0 {
		goto aH
	}
	c = 546
	goto a
K:
	be = Fn4134(m, av)
	a = m.M
	if be != 0 {
		i = be
		goto p
	}
	c = 546
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aG:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto L
	}
	c8 = m.G22
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bg, c9)
	a = m.M
	if da != 0 {
		goto aI
	}
	c = 548
	goto a
L:
	bh = Fn4134(m, aw)
	a = m.M
	if bh != 0 {
		g = bh
		goto r
	}
	c = 548
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aC:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto M
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bk, de)
	a = m.M
	if df != 0 {
		goto aJ
	}
	c = 550
	goto a
M:
	bl = Fn4134(m, ax)
	a = m.M
	if bl != 0 {
		f = bl
		goto J
	}
	c = 550
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aD:
	dg = m.G5
	if l == dg {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 67157
		dh = m.G4
		di = *(*int32)(unsafe.Add(a, uint32(dh)))
		dj = m.Env.PyErr_Format(m, di, bm+125025, b)
		a = m.M
		dk = m.G5
		w = f
		x = 0
		y = dk
		z = 550
		goto l
	}
	q = m.Env.PyUnicode_AsASCIIString(m, l)
	a = m.M
	if q == 0 {
		O = f
		P = l
		Q = 550
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	r = m.Env.PyNumber_Add(m, f, q)
	a = m.M
	if r == 0 {
		U = f
		V = q
		W = 550
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[75])))
	af = m.Env.PyNumber_Add(m, r, dm)
	a = m.M
	if af == 0 {
		bt = 0
		w = bt
		x = bt
		y = r
		z = 550
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		d = af
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		d = af
		goto b
	}
	aE = af
	aF = r
	goto o
ay:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto Q
	}
	dp = m.G22
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, by, dq)
	a = m.M
	if dr != 0 {
		goto aK
	}
	A = g
	B = 548
	goto n
Q:
	bz = Fn4134(m, ay)
	a = m.M
	if bz != 0 {
		h = bz
		goto H
	}
	A = g
	B = 548
	goto n
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
az:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bA + 1
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bB + 1
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	H = az
	s = aA
	bE = b + 80
	bF = 3
	goto aA
aB:
	bK = 0
	ag = Fn4233(m, g, t, bK)
	a = m.M
	if ag == 0 {
		w = bK
		x = g
		y = t
		z = 548
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		d = ag
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO == 0 {
		aE = ag
		aF = t
		goto o
	}
	d = ag
	goto b
av:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aN
	}
	dy = m.G22
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bR, dz)
	a = m.M
	if dA == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bS = Fn4134(m, aB)
	a = m.M
	if bS == 0 {
		goto D
	}
	j = bS
	goto E
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	J = aC
	bX = b + 80
	u = aD
	bY = 3
	goto ax
}
func Fn5580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, cf, b, ac, ad, cg, ch, ci, av, cj, aw, ck, ax, ae, ay, cl int32
	var az, cm, aA, p, af, K, q, ag, aB, cn, co, cp, cq, cr, w, aC int32
	var aD, ah, cs, ct, cu, cv, cw, cx, cy, cz, cA, aE, L, cB, cC, cD int32
	var aF, cE, cF, cG, cH, aG, aH, cI, ai, cJ, x, aI, aJ, cK, cL, cM int32
	var aK, aL, aM, cN, N, cO, g, aN, aO, cP, cQ, cR, aP, aQ, aR, cS int32
	var cT, cU, aS, h, cV, cW, aj, ak, aT, aU, aV, aW, r, aX, y, aY int32
	var cX, cY, d, aZ, a0, a1, a2, a3, cZ, c0, z, A, a4, a5, al, am int32
	var a6, a7, n, k, O, P, a8, a9, ba, bb, bc, bd, i, c1, c2, an int32
	var ao, be, bf, bg, bh, s, bi, B, bj, c3, c4, c, bk, bl, bm, bn int32
	var c5, bo, c6, c7, Q, c8, c9, C, bp, bq, br, bs, da, db, D, E int32
	var bt, bu, ap, aq, bv, bw, o, l, R, S, bx, by, bz, bA, bB, t int32
	var u, bC, F, G, bD, bE, bF, dc, ar, dd, H, bG, bH, de, df, dg int32
	var bI, j, dh, di, as, at, bJ, bK, bL, bM, v, I, bN, bO, bP, bQ int32
	var bR, bS, bT, e, bU, f, T, bV, bW, U, bX, bY, V, bZ, b0, W int32
	var b1, b2, X, b3, b4, Y, b5, b6, Z, b7, b8, aa, b9, ca, ab, cb int32
	var cc, cd, J int32
	var ce, dj, dk, dl int64
	_, _, _ = cr, cv, cD
	au = 0
	cf = m.G0
	b = cf - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	ac = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	if l3 == au {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	cg = m.G1
	ch = Fn5520(m, l3, l1+l2<<2, b+64, b+96, 0, ad, cg+58680)
	a = m.M
	if -1 < ch {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+96))
	w = ci
Q:
	if w == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b9 {
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ca
	if ca != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	cd = m.G1
	Fn5410(m, cd+58653, 887, cd+2478)
	a = m.M
	J = 0
e:
	m.G0 = b + 128
	return J
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		J = f
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		J = f
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		J = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = f
	goto e
a:
	bU = m.G1
	Fn5410(m, bU+58653, e, bU+2478)
	a = m.M
	f = 0
	goto b
R:
	bF = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[80])))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[81])))
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dc, ar, dd)
	a = m.M
	if H == 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		j = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bG + 1
	j = H
x:
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	di = m.G12
	if dh == di {
		goto T
	}
	v = 0
	I = j
	bN = b + 68
	bO = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bP = Fn5407(m, I, bN, bO)
	a = m.M
	if v == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if bP != 0 {
		f = bP
		goto b
	}
	e = 897
	goto a
z:
	if aF == 0 {
		goto V
	}
	cE = m.G18
	if q == cE {
		goto A
	}
	cF = m.G17
	if q == cF {
		goto A
	}
	cG = m.G5
	if q != cG {
		goto W
	}
A:
	cH = m.G18
	aL = base.B2i32(q == cH)
X:
	aM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[80])))
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[82])))
	cO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, cN, N, cO)
	a = m.M
	if aL == 0 {
		goto Y
	}
	if g == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		i = g
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
	i = g
B:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = m.G12
	if c1 == c2 {
		goto aa
	}
	s = 0
	bi = b + 68
	B = i
	bj = -2147483646
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	c = Fn5407(m, B, bi, bj)
	a = m.M
	if s == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if c != 0 {
		goto ac
	}
	e = 900
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 58680
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 27635
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, L+124861, b+16)
	a = m.M
	goto c
ad:
	cw = m.G5
	if K == cw {
		goto R
	}
	cx = m.G18
	if p == cx {
		goto D
	}
	cy = m.G17
	if p == cy {
		goto D
	}
	cz = m.G5
	if p != cz {
		goto ae
	}
D:
	cA = m.G18
	aF = base.B2i32(p == cA)
	goto z
v:
	if l2 != 0 {
		goto w
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 58680
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, ah+109862, b)
	a = m.M
	goto c
P:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		ae = av
		goto af
	}
	cj = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aw {
		goto ag
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = aw + 1
ag:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	ae = ax
af:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != 0 {
		p = ay
		goto ah
	}
	cl = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < az {
		goto ai
	}
	cm = m.G17
	*(*int32)(unsafe.Add(a, uint32(cm))) = az + 1
ai:
	aA = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	p = aA
ah:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af != 0 {
		goto aj
	}
	ag = b + 64
E:
	aB = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 58680
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, aB+109862, b+48)
	a = m.M
	w = af
	goto Q
aj:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		ag = b + 64 | 4
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q != 0 {
		goto ad
	}
	ag = b + 64 | 8
	goto E
ae:
	aE = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto z
	}
	e = 898
	goto a
V:
	aH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[80])))
	ai = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[84])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ai, cJ)
	a = m.M
	if x == 0 {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		f = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	f = x
	goto b
W:
	aG = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= aG {
		aL = aG
		goto X
	}
	e = 899
	goto a
ak:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto al
	}
	cK = m.G22
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aJ, cL)
	a = m.M
	if cM == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aK = Fn5413(m, ai)
	a = m.M
	if aK != 0 {
		f = aK
		goto b
	}
am:
	e = 910
	goto a
p:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		f = G
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		f = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = G
	goto b
d:
	bC = m.G1
	Fn5410(m, bC+58653, u, bC+2478)
	a = m.M
	F = t
	G = 0
	goto p
Y:
	if g == 0 {
		goto an
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		h = g
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
	h = g
F:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cW = m.G12
	if cV == cW {
		goto ao
	}
	r = 0
	aX = b + 68
	y = h
	aY = -2147483646
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	d = Fn5407(m, y, aX, aY)
	a = m.M
	if r == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if d != 0 {
		goto aq
	}
	e = 907
	goto a
Z:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto H
	}
	cP = m.G22
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aO, cQ)
	a = m.M
	if cR != 0 {
		goto ar
	}
	e = 900
	goto a
H:
	aP = Fn5413(m, N)
	a = m.M
	if aP != 0 {
		i = aP
		goto B
	}
	e = 900
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
an:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto I
	}
	cS = m.G22
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aR, cT)
	a = m.M
	if cU != 0 {
		goto as
	}
	e = 907
	goto a
I:
	aS = Fn5413(m, N)
	a = m.M
	if aS != 0 {
		h = aS
		goto F
	}
	e = 907
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ao:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
at:
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	r = ak
	aX = b + 64
	y = aj
	aY = 3
	goto ap
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = m.G12
	if cZ == c0 {
		goto aw
	}
	n = d
	k = 0
	O = b + 68
	P = -2147483648
r:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	a9 = Fn5407(m, n, O, P)
	a = m.M
	if k == a8 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if a9 != 0 {
		F = d
		G = a9
		goto p
	}
	t = d
	u = 908
	goto d
aw:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5 + 1
ay:
	al = 1
	am = b + 64
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		n = z
		k = A
		O = am
		P = al
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		n = z
		k = A
		O = am
		P = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = z
	k = A
	O = am
	P = al
	goto r
aa:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = be + 1
az:
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bf + 1
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	s = ao
	bi = b + 64
	B = an
	bj = 3
	goto ab
ac:
	c5 = m.G5
	if ae != c5 {
		goto aB
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	Q = 902
	c8 = m.G9
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	C = Fn5407(m, c9, b+68, -2147483647)
	a = m.M
	if C == bo {
		t = c
		u = Q
		goto d
	}
	bp = 0
	Fn5443(m, C, bp, bp)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		t = c
		u = Q
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		t = c
		u = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = c
	u = Q
	goto d
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aC:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = m.G12
	if da == db {
		goto aD
	}
	o = c
	l = 0
	R = b + 68
	S = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bx = Fn5407(m, o, R, S)
	a = m.M
	if l == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if bx != 0 {
		F = c
		G = bx
		goto p
	}
	t = c
	u = 905
	goto d
aD:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bt + 1
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu + 1
aF:
	ap = 2
	aq = b + 64
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		o = D
		l = E
		R = aq
		S = ap
		goto t
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		o = D
		l = E
		R = aq
		S = ap
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = D
	l = E
	R = aq
	S = ap
	goto t
S:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto N
	}
	de = m.G22
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bH, df)
	a = m.M
	if dg != 0 {
		goto aG
	}
	e = 897
	goto a
N:
	bI = Fn5413(m, ar)
	a = m.M
	if bI != 0 {
		j = bI
		goto x
	}
	e = 897
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
T:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bJ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bJ + 1
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bK + 1
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	v = at
	I = as
	bN = b + 64
	bO = 2
	goto U
}
func Fn6173(m *base.Module, l0 int32) int32 {
	a := m.M
	var b8, d, b9, am, ca, cb, cc, an, ao, J, W, ap, aq, ar, as, at int32
	var au, X, cd, ce, cf, cg, Y, av, Z, aw, ch, ax, aa, ci, ay, cj int32
	var az, aA, aB, aC, ab, aD, aE, ac, K, ad, ae, aF, ck, aG, aH, L int32
	var cl, N, cm, aI, aJ, aK, aL, aM, af, O, cn, aN, aO, ag, co, cp int32
	var cq, aP, cr, aQ, D, aR, aS, aT, aU, cs, ct, aV, cu, cv, cw, cx int32
	var ah, cy, cz, cA, cB, ai, cC, cD, aW, cE, cF, u, aX, cG, cH, aY int32
	var cI, cJ, o, aZ, cK, a0, v, cL, cM, cN, a1, a2, a3, a4, a5, cO int32
	var e, cP, p, a6, cQ, a7, w, cR, cS, cT, a8, a9, ba, bb, cU, cV int32
	var h, cW, cX, cY, cZ, bc, bd, be, bf, bg, bh, c0, c1, q, bi, c2 int32
	var bj, x, c3, c4, c5, bk, bl, bm, bn, bo, c6, c7, r, bp, c8, bq int32
	var y, c9, da, db, br, bs, bt, bu, z, dc, dd, l, f, bv, de, df int32
	var dg, E, dh, di, dj, dk, s, dl, F, A, bw, bx, by, bz, bA, bB int32
	var dm, dn, do, bC, bD, dp, dq, n, k, bE, bF, dr, ds, dt, G, du int32
	var dv, dw, dx, t, dy, H, B, bG, bH, bI, bJ, bK, bL, dz, dA, dB int32
	var bM, bN, C, bO, bP, dC, dD, dE, bQ, bR, bS, bT, bU, bV, P, Q int32
	var g, i, j, bW, bX, R, I, S, bY, bZ, T, U, aj, b0, b1, b2 int32
	var b, c, dF, b3, dG, dH, ak, b4, V, dI, b5, b6, dJ, dK, dL, dM int32
	var dN, dO, b7, al int32
	_, _, _ = ch, dl, dy
	b8 = m.G0
	d = b8 - 256
	m.G0 = d
	b9 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
	if am == 0 {
		goto G
	}
	if am != l0 {
		goto H
	}
	al = 0
k:
	m.G0 = d + 256
	return al
G:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = an + 1
I:
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[87]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[88]))) = J
	W = 0
	if J != 0 {
		goto J
	}
	b = W
	c = 1
a:
	dF = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[87])))
	if b3 == 0 {
		goto K
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[88])))
	if b^1|base.B2i32(dH == 0) != 0 {
		V = b3
		goto L
	}
	ak = m.G1
	Fn6182(m, ak+20538, c, ak+1927)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[87])))
	if b4 == 0 {
		goto c
	}
	V = b4
L:
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[87]))) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
c:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[87])))
	if dO != 0 {
		goto M
	}
	b7 = -1
N:
	al = b7
	goto k
H:
	ca = m.G1
	cb = m.G6
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+119663)
	a = m.M
	al = -1
	goto k
J:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
O:
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[89]))) = ar
	if ar == 0 {
		b = W
		c = 1
		goto a
	}
	as = m.G1
	at = m.Env.PyImport_AddModuleRef(m, as+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90]))) = at
	if at == 0 {
		b = W
		c = 1
		goto a
	}
	au = 0
	X = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[89])))
	cf = m.Env.PyObject_SetAttrString(m, cd, X+95811, ce)
	a = m.M
	if !(au <= cf) {
		b = au
		c = 1
		goto a
	}
	cg = m.G7
	Y = *(*int32)(unsafe.Add(a, uint32(cg)))
	if Y&-65536 == 51314688 {
		goto P
	}
	av = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(Y) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(Y)>>(uint(av)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z + 20543
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z + 54375
	aw = d + 48
	ch = m.Env.PyOS_snprintf(m, aw, int32(200), Z+72655, d+av)
	a = m.M
	ax = 1
	aa = 0
	ci = m.Env.PyErr_WarnEx(m, aa, aw, ax)
	a = m.M
	if ci < aa {
		b = aa
		c = ax
		goto a
	}
P:
	ay = 0
	cj = m.G1
	az = m.Env.PyTuple_New(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[91]))) = az
	if az == 0 {
		b = ay
		c = 1
		goto a
	}
	aA = 0
	aB = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, aB+125320, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[92]))) = aC
	if aC == 0 {
		b = aA
		c = 1
		goto a
	}
	ab = 0
	aD = m.G1
	aE = m.Env.PyUnicode_FromStringAndSize(m, aD+125320, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[93]))) = aE
	if aE == ab {
		b = ab
		c = 1
		goto a
	}
	ac = 0
	K = ac
	ad = ac
	ae = ac
Q:
	aF = m.G1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aF+439312+K))))
	aG = ck & 63
	aH = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aF+439440+ad, aG, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	if L == aH {
		N = L
		goto l
	}
	if uint32(ae) < 5 {
		N = L
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	N = cl
l:
	if N != 0 {
		goto R
	}
	b = 0
	c = 1
	goto a
S:
	aK = m.G1
	aL = aK + 439440 + aI
	aM = m.Env.PyBytes_FromStringAndSize(m, aL, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94]))) = aM
	af = 1
	O = 0
	if aM == O {
		b = O
		c = af
		goto a
	}
	cn = m.G1
	aN = 18
	aO = m.Env.PyBytes_FromStringAndSize(m, aL+aN, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[95]))) = aO
	if aO == 0 {
		b = O
		c = af
		goto a
	}
	ag = 72
T:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co+1008116+ag)))
	cq = m.Env.PyObject_Hash(m, cp)
	a = m.M
	if cq == -1 {
		b = O
		c = af
		goto a
	}
	aP = ag + 4
	if aP != 204 {
		ag = aP
		goto T
	}
	cr = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	aQ = 1
	D = m.Env.PyTuple_Pack(m, aQ, d)
	a = m.M
	if D == 0 {
		goto U
	}
	aR = m.G1
	aS = Fn6174(m, 0, aR+859040, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[96]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		aV = aS
		goto V
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[96])))
	aV = ct
V:
	if aV != 0 {
		goto m
	}
U:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto m
	}
	b = aQ
	c = 1
	goto a
R:
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(cm+1008116+K+72))) = N
	aI = ad + aG
	aJ = ae + 1
	if aJ != 31 {
		K = K + 4
		ad = aI
		ae = aJ
		goto Q
	}
	goto S
m:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv != 0 {
		goto d
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[97])))
	if cx == 0 {
		goto X
	}
	ah = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[87])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[98])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	cB = m.Env.PyObject_SetAttr(m, cy, cz, cA)
	a = m.M
	if cB < 0 {
		goto d
	}
X:
	ai = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ai == 0 {
		goto d
	}
	cC = m.G1
	cD = m.Env.PyDict_GetItemString(m, ai, cC+20543)
	a = m.M
	if cD != 0 {
		goto Y
	}
	aW = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[87])))
	cF = m.Env.PyDict_SetItemString(m, ai, aW+20543, cE)
	a = m.M
	if cF < 0 {
		goto d
	}
Y:
	u = m.G1
	aX = m.G16
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100]))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102]))) = u + 1008308
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103]))) = u + 1008280
	cG = Fn6175(m)
	a = m.M
	if cG < 0 {
		goto d
	}
	cH = Fn6176(m)
	a = m.M
	if cH < 0 {
		goto d
	}
	aY = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[105])))
	o = Fn6177(m, cJ, d+48)
	a = m.M
	if o == 0 {
		goto d
	}
	aZ = 1
	cK = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[104])))
	v = Fn6178(m, o, a0)
	a = m.M
	if v == 0 {
		P = o
		Q = aZ
		goto e
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[88])))
	cN = m.Env.PyDict_SetItem(m, cM, a0, v)
	a = m.M
	if cN < 0 {
		g = o
		i = aZ
		j = v
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	a5 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cO
	e = 1
	cP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107])))
	p = Fn6177(m, cP, d+48)
	a = m.M
	if p != 0 {
		goto Z
	}
	b = e
	c = 2
	goto a
d:
	b2 = 1
	b = b2
	c = b2
	goto a
p:
	aj = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		b = aj
		c = T
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		b = aj
		c = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	b = aj
	c = T
	goto a
g:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if S != 0 {
		T = R
		U = S
		goto p
	}
	b = 1
	c = R
	goto a
b:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto r
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if j != 0 {
		R = i
		I = j
		S = 0
		goto g
	}
	b = 1
	c = i
	goto a
e:
	g = P
	i = Q
	j = 0
	goto b
Z:
	a6 = 2
	cQ = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[106])))
	w = Fn6178(m, p, a7)
	a = m.M
	if w == 0 {
		P = p
		Q = a6
		goto e
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[88])))
	cT = m.Env.PyDict_SetItem(m, cS, a7, w)
	a = m.M
	if cT < 0 {
		g = p
		i = a6
		j = w
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[106])))
	h = Fn6179(m, cV)
	a = m.M
	if h == 0 {
		b = e
		c = 4
		goto a
	}
	cW = m.G18
	if h == cW {
		goto u
	}
	cX = m.G17
	if h == cX {
		goto u
	}
	cY = m.G5
	if h != cY {
		goto aa
	}
u:
	cZ = m.G18
	be = base.B2i32(h == cZ)
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if be == 0 {
		goto f
	}
	bh = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	q = Fn6177(m, c1, d+48)
	a = m.M
	if q != 0 {
		goto ac
	}
	b = e
	c = 5
	goto a
aa:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bc <= bd {
		be = bd
		goto ab
	}
	g = h
	i = 4
	j = bc
	goto b
f:
	z = 9
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[104])))
	l = Fn6179(m, dd)
	a = m.M
	if l == 0 {
		b = e
		c = z
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto h
	}
	bv = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[110])))
	df = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[111])))
	dg = m.Env.PyDict_SetItem(m, f, de, df)
	a = m.M
	if dg < 0 {
		goto h
	}
	E = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[113])))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	s = Fn6180(m, E+859008, dh, di, dj, dk)
	a = m.M
	if s == 0 {
		goto h
	}
	dl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = f
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	if F == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	A = Fn6181(m, l, d+52)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if A == 0 {
		b = e
		c = z
		goto a
	}
	bA = 0
	bB = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[88])))
	dn = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[112])))
	do = m.Env.PyDict_SetItem(m, dm, dn, A)
	a = m.M
	if bA <= do {
		goto ad
	}
	g = A
	i = 9
	j = bA
	goto b
ac:
	bi = 5
	c2 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[108])))
	x = Fn6178(m, q, bj)
	a = m.M
	if x == 0 {
		P = q
		Q = bi
		goto e
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[88])))
	c5 = m.Env.PyDict_SetItem(m, c4, bj, x)
	a = m.M
	if c5 < 0 {
		g = q
		i = bi
		j = x
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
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
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[116])))
	r = Fn6177(m, c7, d+48)
	a = m.M
	if r == 0 {
		b = e
		c = 6
		goto a
	}
	bp = 6
	c8 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[115])))
	y = Fn6178(m, r, bq)
	a = m.M
	if y == 0 {
		P = r
		Q = bp
		goto e
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[88])))
	db = m.Env.PyDict_SetItem(m, da, bq, y)
	a = m.M
	if db < 0 {
		g = r
		i = bp
		j = y
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto A
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
h:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto B
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if f == 0 {
		b = e
		c = z
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		b = e
		c = z
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		b = e
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = e
	c = z
	goto a
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[104])))
	n = Fn6179(m, dq)
	a = m.M
	if n == 0 {
		b = e
		c = 16
		goto a
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		T = 16
		U = n
		goto p
	}
	bE = 16
	bF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[110])))
	ds = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[117])))
	dt = m.Env.PyDict_SetItem(m, k, dr, ds)
	a = m.M
	if dt < 0 {
		R = bE
		I = k
		S = n
		goto g
	}
	G = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[118])))
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[113])))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[119])))
	t = Fn6180(m, G+859024, du, dv, dw, dx)
	a = m.M
	if t == 0 {
		R = bE
		I = k
		S = n
		goto g
	}
	dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = k
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	if H == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t
	B = Fn6181(m, n, d+52)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto D
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if B == 0 {
		b = e
		c = 16
		goto a
	}
	bK = 0
	bL = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[88])))
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[118])))
	dB = m.Env.PyDict_SetItem(m, dz, dA, B)
	a = m.M
	if !(bK <= dB) {
		g = B
		i = 16
		j = bK
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto d
	}
	bO = 0
	bP = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[88])))
	dD = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[120])))
	dE = m.Env.PyDict_SetItem(m, dC, dD, C)
	a = m.M
	if !(bO <= dE) {
		g = C
		i = 1
		j = bO
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
K:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ != 0 {
		goto c
	}
	dK = m.G1
	dL = m.G3
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	m.Env.PyErr_SetString(m, dM, dK+20538)
	a = m.M
	goto c
M:
	b7 = 0
	goto N
}
func Fn6348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c1, c, b, c2, c3, aM, c4, c5, c6, aN, c7, Z, c8, C, aO int32
	var aP, c9, da, db, aQ, aR, aa, aS, ab, dc, dd, aT, aU, aV, aW, ac int32
	var de, df, l, dg, dh, ad, ae, aX, aY, aZ, a0, a1, u, D, a2, af int32
	var a3, a4, a5, a6, a7, E, a8, di, dj, a9, ba, O, dk, bb, ag, d int32
	var p, q, dl, dm, bc, dn, ah, bd, ai, be, bf, aj, ak, bg, bh, do int32
	var dp, dq, bi, bj, bk, bl, dr, v, bm, P, bn, bo, bp, ds, al, dt int32
	var F, bq, br, du, dv, dw, bs, n, dx, dy, am, an, bt, bu, bv, bw int32
	var bx, by, G, w, dz, bz, j, bA, bB, bC, bD, x, bE, dA, dB, dC int32
	var dD, bF, bG, bH, bI, bJ, bK, ao, bL, bM, Q, bN, bO, dE, dF, dG int32
	var bP, ap, dH, bQ, dI, dJ, y, bR, bS, bT, bU, aq, bV, bW, bX, H int32
	var bY, bZ, dK, ar, dL, I, b0, b1, dM, dN, dO, b2, o, dP, dQ, as int32
	var at, b3, b4, b5, b6, J, z, b7, b8, dR, b9, ca, cb, cc, cd, ce int32
	var au, cf, cg, av, ch, r, dS, ci, aw, dT, cj, dU, dV, ck, cl, cm int32
	var ax, cn, dW, co, R, cp, cq, ay, cr, dX, cs, ct, cu, e, f, g int32
	var S, T, U, cv, cw, s, t, cx, cy, k, dY, cz, cA, dZ, h, d0 int32
	var i, d1, d2, d3, d4, cB, d5, cC, az, cD, aA, aB, cE, cF, aC, cG int32
	var d6, K, cH, aD, aE, cI, d7, cJ, aF, A, d8, d9, ea, V, aG, cK int32
	var aH, cL, eb, cM, aI, cN, ec, cO, L, aJ, ed, aK, W, cP, cQ, X int32
	var cR, cS, cT, ee, ef, B, N, cU, cV, eg, eh, cW, cX, cY, cZ, ei int32
	var Y, c0 int32
	aL = 0
	c1 = m.G0
	c = c1 - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	default:
		Y = aL
	}
j:
	m.G0 = c + 32
	return Y
k:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = ei
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6261(m, l0)
	a = m.M
	goto k
b:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dY == 0 {
		goto g
	}
	cz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+88))
	if cA != 0 {
		goto ae
	}
	h = 0
af:
	d0 = m.G25
	i = *(*int32)(unsafe.Add(a, uint32(d0)))
	if h == i {
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	if -1 < d2 {
		goto l
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if d3&64 == 0 {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(d4)+84))
	if -1 < cB {
		goto y
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if d5&64 == 0 {
		goto y
	}
	cC = 1
	if h == i {
		K = cC
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if az == 0 {
		goto ah
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if 1 <= cD {
		goto ai
	}
	cH = 0
aj:
	aK = cH
z:
	if aK == 0 {
		goto c
	}
ag:
	Fn6350(m, cz, c+12, c+28, c+24)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 48752
	ee = m.G6
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	B = m.Env.PyObject_CallFunction(m, ef, cT+27635, c)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		goto ak
	}
	if N == 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cU {
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV == 0 {
		cY = N
		goto A
	}
c:
	cZ = m.G1
	Fn6245(m, cZ+75010, k, cZ+3732)
	a = m.M
	goto g
h:
	if t == 0 {
		k = s
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		k = s
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		k = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto b
B:
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		s = S
		t = U
		goto h
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		s = S
		t = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	s = S
	t = U
	goto h
a:
	if f == 0 {
		s = e
		t = g
		goto h
	}
	S = e
	T = f
	U = g
	goto B
C:
	e = 136
	f = d
	g = 0
	goto a
o:
	e = 145
	f = H
	g = 0
	goto a
D:
	e = 137
	f = ct
	g = cu
	goto a
al:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cr {
		cs = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + 1
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cs = dX
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn6272(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	Y = cs
	goto j
E:
	bZ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[121])))
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[122])))
	dL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ar, dL)
	a = m.M
	if I == 0 {
		goto an
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		o = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b0 + 1
	o = I
F:
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dQ = m.G12
	if dP == dQ {
		goto ao
	}
	J = o
	z = 0
	b7 = c + 16
	b8 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dR
	b9 = 0
	ca = Fn6238(m, J, b7, b8, b9)
	a = m.M
	if z == b9 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if ca == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ca
	cf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	av = 0
	ch = 146
	r = m.Env.PyList_New(m, av)
	a = m.M
	if r == av {
		e = ch
		f = H
		g = av
		goto a
	}
	dS = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[123])))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if cj == 0 {
		goto aq
	}
	dU = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, aw, ci, r)
	a = m.M
	ck = dU
ar:
	if 0 <= ck {
		goto as
	}
	e = ch
	f = H
	g = r
	goto a
q:
	c0 = 16
	q = ag
at:
	if p != 0 {
		goto au
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G14
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl != dm {
		goto av
	}
	if bc <= q {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(dn+q<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bd < 1073741824 {
		bf = bd
		aj = ah
		goto I
	}
	ak = ah
J:
	v = q + 1
	bm = ak
aw:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	if P == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	bp = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[121])))
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[124])))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ds, al, dt)
	a = m.M
	if F == 0 {
		goto ax
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		n = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bq + 1
	n = F
K:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dy = m.G12
	if dx == dy {
		goto ay
	}
	bx = -2147483647
	by = c + c0
	G = n
	w = 0
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	dz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dz
	bz = 0
	j = Fn6238(m, G, by, bx, bz)
	a = m.M
	if w == bz {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	x = 0
	bE = 136
	if j == x {
		e = bE
		f = d
		g = x
		goto a
	}
	dA = m.G18
	if j == dA {
		goto M
	}
	dB = m.G17
	if j == dB {
		goto M
	}
	dC = m.G5
	if j != dC {
		goto aA
	}
M:
	dD = m.G18
	bG = base.B2i32(j == dD)
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bG == 0 {
		goto aC
	}
	bK = Fn6349(m, l0, bJ, c+20)
	a = m.M
	if bK == 1 {
		goto aD
	}
	if bK != 0 {
		ct = d
		cu = x
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	q = v
	goto at
t:
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dh = m.G12
	if dg == dh {
		goto aE
	}
	a1 = c + 16
	u = 0
	D = l
	a2 = -2147483648
aF:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	a3 = Fn6238(m, D, a1, a2, af)
	a = m.M
	if u == af {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto P
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if a3 != 0 {
		goto aG
	}
	k = 133
	goto b
v:
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = df
	d = ac
	p = de
	goto q
aH:
	e = 139
	f = aS
	g = ab
	goto a
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	if l2 != 0 {
		ac = aV
		goto v
	}
	e = 149
	f = aV
	g = aW
	goto a
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	if l2 != 0 {
		ac = aT
		goto v
	}
	e = 147
	f = aT
	g = aU
	goto a
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if l2 == ab {
		goto aH
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = dd
	H = aS
	bY = dc
	goto E
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if l2 == aa {
		ct = aR
		cu = aa
		goto D
	}
	ac = aR
	goto v
Z:
	c3 = m.G5
	if l2 == c3 {
		goto aI
	}
	aM = 114
	if l2 == 0 {
		k = aM
		goto b
	}
	c4 = m.G1
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+36591)
	a = m.M
	k = aM
	goto b
aI:
	aN = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[121])))
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[125])))
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c7, Z, c8)
	a = m.M
	if C == 0 {
		goto aJ
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		l = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	l = C
	goto t
aJ:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto Q
	}
	c9 = m.G22
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, aP, da)
	a = m.M
	if db != 0 {
		goto aK
	}
	k = 133
	goto b
Q:
	aQ = Fn6248(m, Z)
	a = m.M
	if aQ != 0 {
		l = aQ
		goto t
	}
	k = 133
	goto b
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aE:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aX + 1
aL:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY + 1
aM:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto R
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	a1 = c + 12
	u = ae
	D = ad
	a2 = 1
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	di = m.G14
	if a8 == di {
		goto aN
	}
	dj = m.G13
	if a8 != dj {
		goto aO
	}
aN:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		ba = 0
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
	ba = 0
aP:
	ag = 0
	d = E
	p = ba
	goto q
aO:
	O = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if O == 0 {
		k = 135
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	if bb != 0 {
		ag = -1
		d = O
		p = bb
		goto q
	}
	S = 135
	T = O
	U = 0
	goto B
aC:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dF = m.Env.PyObject_IsInstance(m, bJ, dE)
	a = m.M
	switch dF + 1 {
	case 0:
		e = 138
		f = d
		g = x
		goto a
	case 1:
		goto al
	default:
	}
	dG = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[123])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bQ == 0 {
		goto aQ
	}
	dI = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, ap, bP)
	a = m.M
	y = dI
aR:
	bR = 139
	if y == 0 {
		e = bR
		f = d
		g = x
		goto a
	}
	bS = Fn6349(m, l0, y, c+20)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if bS == 1 {
		goto aS
	}
	if bS != 0 {
		e = bR
		f = d
		g = x
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bX = v
	H = d
	bY = p
	goto E
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
i:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto U
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		goto g
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = bl + 1
	goto g
au:
	bg = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bg != 0 {
		v = q
		bm = bg
		goto aw
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto i
	}
	do = m.G25
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = Fn6240(m, bh, dp)
	a = m.M
	if dq != 0 {
		goto aT
	}
	e = 135
	f = d
	g = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf + 1
	ak = aj
	goto J
av:
	if bc <= q {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+c0+q<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		ak = ai
		goto J
	}
	bf = be
	aj = ai
	goto I
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ax:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, br, dv)
	a = m.M
	if dw == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bs = Fn6248(m, al)
	a = m.M
	if bs == 0 {
		goto C
	}
	n = bs
	goto K
ay:
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bt {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bt + 1
aV:
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aW:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bx = 2
	by = c + 12
	G = am
	w = an
	goto az
aA:
	bF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto aB
	}
	e = bE
	f = d
	g = j
	goto a
aQ:
	dJ = m.Env.PyObject_GetAttr(m, ap, bP)
	a = m.M
	y = dJ
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn6272(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
an:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aX
	}
	dM = m.G22
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, b1, dN)
	a = m.M
	if dO == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b2 = Fn6248(m, ar)
	a = m.M
	if b2 == 0 {
		goto o
	}
	o = b2
	goto F
ao:
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b4 + 1
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	J = as
	z = at
	b7 = c + 12
	b8 = 2
	goto ap
aq:
	dV = m.Env.PyObject_SetAttr(m, aw, ci, r)
	a = m.M
	ck = dV
	goto ar
as:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cn {
		co = ax
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cn + 1
	dW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = dW
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto x
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = co
	goto j
ae:
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	h = dZ
	goto af
l:
	ed = m.Env.PyErr_GivenExceptionMatches(m, h, i)
	a = m.M
	aK = ed
	goto z
y:
	if cB&67108864 == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= aD {
		goto a1
	}
	aJ = 0
Y:
	aK = aJ
	goto z
d:
	cH = K
	goto aj
ah:
	aC = h
a2:
	if aC == 0 {
		goto a3
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if cG != i {
		aC = cG
		goto a2
	}
	K = cC
	goto d
ai:
	aA = az + 16
	aB = cD + -1
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(aA)))
	cF = base.B2i32(cE == i)
	if cE == i {
		K = cF
		goto d
	}
	if aB != 0 {
		aA = aA + 4
		aB = aB + -1
		goto a4
	}
	K = cF
	goto d
a3:
	d6 = m.G24
	K = base.B2i32(i == d6)
	goto d
a1:
	aE = i + 16
	cI = aD
a5:
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if h == d7 {
		goto a6
	}
	cJ = cI + -1
	if cJ != 0 {
		aE = aE + 4
		cI = cJ
		goto a5
	}
	aF = 0
a7:
	A = *(*int32)(unsafe.Add(a, uint32(i+16+aF<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if -1 < d9 {
		goto e
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if ea&64 == 0 {
		goto e
	}
	V = 1
	if h == A {
		L = V
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if aG == 0 {
		goto a8
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if cK < 1 {
		goto e
	}
	aH = aG + 16
	cL = cK
a9:
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eb == A {
		L = V
		goto f
	}
	cM = cL + -1
	if cM == 0 {
		goto e
	}
	aH = aH + 4
	cL = cM
	goto a9
a6:
	aJ = 1
	goto Y
f:
	aJ = L
	goto Y
ba:
	L = 0
	goto f
e:
	cO = aF + 1
	if cO != aD {
		aF = cO
		goto a7
	}
	goto ba
a8:
	aI = h
bb:
	if aI == 0 {
		goto bc
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if cN != A {
		aI = cN
		goto bb
	}
	L = V
	goto f
bc:
	ec = m.G24
	if A == ec {
		L = V
		goto f
	}
	goto e
A:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto c
ak:
	m.Env.PyException_SetCause(m, B, N)
	a = m.M
	eg = m.G6
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetObject(m, eh, B)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto c
	}
	cY = B
	goto A
}
func Fn6722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b8, b, aj, Q, R, ak, S, al, T, am, U, b9, ca, an, cb int32
	var ao, cc, ap, C, cd, V, ce, D, aq, W, X, ar, Y, as, cf, at int32
	var cg, au, x, ch, av, aw, ci, cj, ck, r, cl, d, y, cm, ax, cn int32
	var ay, co, cp, s, az, aA, cq, cr, E, cs, aB, ct, cu, g, aC, aD int32
	var cv, cw, cx, aE, aF, Z, aG, aH, aI, cy, aJ, cz, cA, t, aa, aK int32
	var cB, cC, z, aL, aM, ab, aN, aO, aP, aQ, cD, ac, cE, A, aR, aS int32
	var cF, cG, cH, aT, l, cI, aU, cJ, aV, cK, cL, i, aW, aX, cM, aY int32
	var cN, aZ, cO, cP, j, cQ, cR, ad, ae, a0, a1, a2, a3, n, k, a4 int32
	var a5, cS, cT, a6, cU, p, a7, F, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, cV, bi, cW, bj, cX, cY, u, bk, bl, cZ, c0, bm, c1, bn int32
	var c2, c3, h, bo, bp, c4, c5, bq, br, af, bs, bt, bu, c6, bv, c7 int32
	var bw, c8, c9, e, ag, da, bx, db, by, dc, dd, f, bz, bA, bB, bC int32
	var de, df, dg, dh, v, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var q, w, bO, bP, G, bQ, bR, bS, ah, ai, c, bT, o, H, bU, bV int32
	var I, bW, bX, J, bY, bZ, b0, K, di, dj, dk, L, b1, b2, N, b3 int32
	var b4, O, b5, b6, b7, B int32
	var dl, dm int64
	_, _, _ = ch, ck, dk
	P = 0
	b8 = m.G0
	b = b8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dm
	if l3 == P {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto g
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	av = x + 6745
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 2 {
		goto R
	}
	aw = 3
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, x+124861, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	b7 = m.G1
	Fn6546(m, b7+94466, 726, b7+2985)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 94621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27635
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, K+124861, b+32)
	a = m.M
	goto g
b:
	cl = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cl != y {
		goto T
	}
	cm = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[134])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if ay == 0 {
		goto U
	}
	co = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = co
V:
	if s != 0 {
		goto W
	}
	c = 728
a:
	bT = m.G1
	Fn6546(m, bT+94466, c, bT+2985)
	a = m.M
	o = 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		B = o
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		B = o
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		B = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	B = o
	goto e
p:
	switch l2 + -2 {
	case 0:
		W = P
		goto u
	case 1:
		goto X
	default:
		goto O
	}
q:
	U = 0
	b9 = m.G1
	ca = Fn6648(m, l3, l1+l2<<2, b+80, U, b+64, l2, Q, b9+94621, U)
	a = m.M
	if ca < U {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an != 0 {
		C = an
		goto Y
	}
	cb = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ao {
		goto Z
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = ao + 1
Z:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	C = ap
Y:
	if 1 < uint32(l2) {
		r = C
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cd == 0 {
		b0 = l2
		goto t
	}
	V = l2 + 1
	if V == 2 {
		r = C
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+64+V<<2)))
	if ce == 0 {
		b0 = V
		goto t
	}
	r = C
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	goto q
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto r
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto s
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	if W != 0 {
		r = W
		goto b
	}
	cf = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < at {
		goto af
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = at + 1
af:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	r = au
	goto b
X:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	W = D
	goto u
P:
	av = x + 7219
	goto Q
R:
	aw = 2
	goto S
l:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ai
	goto a
T:
	aQ = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[128])))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ac, cE)
	a = m.M
	if A == 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		l = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aR + 1
	l = A
v:
	cI = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[130])))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aV == 0 {
		goto ai
	}
	cK = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l, aU)
	a = m.M
	i = cK
aj:
	if i != 0 {
		goto ak
	}
	q = l
	w = 0
f:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if w != 0 {
		G = w
		goto x
	}
	c = 732
	goto a
U:
	cp = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = cp
	goto V
W:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if s == cq {
		goto al
	}
	cs = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[134])))
	if E == 0 {
		goto am
	}
	ct = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	g = ct
an:
	aC = 729
	if g == 0 {
		c = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aE = m.Env.PyObject_VectorcallMethod(m, cx, b+80, int32(-2147483645), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto m
	}
	Z = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		aH = Z
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG
ap:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if aE == 0 {
		c = aC
		goto a
	}
	o = aE
	goto c
al:
	cy = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[136])))
	if E == 0 {
		goto aq
	}
	cz = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, aJ)
	a = m.M
	t = cz
ar:
	aa = 730
	if t == 0 {
		c = aa
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	cB = m.G4
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	z = Fn6537(m, cC, b+84, -2147483647, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if z == 0 {
		c = aa
		goto a
	}
	ab = 0
	Fn6579(m, z, ab, ab, ab)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		c = aa
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	aP = 730
	if aO == 0 {
		ah = z
		ai = aP
		goto l
	}
	c = aP
	goto a
am:
	cu = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	g = cu
	goto an
aq:
	cA = m.Env.PyObject_GetAttr(m, d, aJ)
	a = m.M
	t = cA
	goto ar
ah:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto A
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aS, cG)
	a = m.M
	if cH != 0 {
		goto as
	}
	c = 732
	goto a
A:
	aT = Fn6549(m, ac)
	a = m.M
	if aT != 0 {
		l = aT
		goto v
	}
	c = 732
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ai:
	cL = m.Env.PyObject_GetAttr(m, l, aU)
	a = m.M
	i = cL
	goto aj
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if bQ <= 1073741823 {
		goto at
	}
	c = 732
	goto a
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	cM = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[131])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aZ == 0 {
		goto au
	}
	cO = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	j = cO
av:
	if j == 0 {
		G = i
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cR = m.G12
	if cQ == cR {
		goto aw
	}
	n = i
	k = 0
	a4 = b + 80 | 4
	a5 = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cS = m.G65
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
	a6 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cU
	p = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[133])))
	if p == 0 {
		goto ay
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a7 + 1
az:
	F = m.Env.PyObject_Vectorcall(m, n, a4, a5, p)
	a = m.M
	if k == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if F != 0 {
		goto aA
	}
	c = 732
	goto a
au:
	cP = m.Env.PyObject_GetAttr(m, d, aY)
	a = m.M
	j = cP
	goto av
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1 + 1
aC:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	n = ad
	k = ae
	a4 = b + 80
	a5 = 3
	goto ax
ay:
	if k == 0 {
		q = j
		w = n
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		q = j
		w = n
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		q = j
		w = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = j
	w = n
	goto f
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	cV = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[134])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bj == 0 {
		goto aD
	}
	cX = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	u = cX
aE:
	if u != 0 {
		goto aF
	}
	c = 734
	goto a
aD:
	cY = m.Env.PyObject_GetAttr(m, d, bi)
	a = m.M
	u = cY
	goto aE
aF:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cZ = m.G5
	if u == cZ {
		goto aG
	}
	c0 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[134])))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bn == 0 {
		goto aH
	}
	c2 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, d, bm)
	a = m.M
	h = c2
aI:
	bo = 735
	if h == 0 {
		c = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bp + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bq = m.Env.PyObject_VectorcallMethod(m, c5, b+80, int32(-2147483645), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto o
	}
	af = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		bt = af
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs
aK:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if bq == 0 {
		c = bo
		goto a
	}
	o = bq
	goto c
aG:
	c6 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[137])))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bw == 0 {
		goto aL
	}
	c8 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, y, bv)
	a = m.M
	e = c8
aM:
	ag = 736
	if e == 0 {
		c = ag
		goto a
	}
	da = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[136])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if by == 0 {
		goto aN
	}
	dc = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, bx)
	a = m.M
	f = dc
aO:
	if f == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if bB == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC == 0 {
		goto J
	}
	de = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	v = de
K:
	if v == 0 {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		o = v
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		o = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = v
	goto c
aH:
	c3 = m.Env.PyObject_GetAttr(m, d, bm)
	a = m.M
	h = c3
	goto aI
aL:
	c9 = m.Env.PyObject_GetAttr(m, y, bv)
	a = m.M
	e = c9
	goto aM
aN:
	dd = m.Env.PyObject_GetAttr(m, d, bx)
	a = m.M
	f = dd
	goto aO
I:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		c = ag
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		c = ag
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	bL = 736
	if bK == 0 {
		ah = f
		ai = bL
		goto l
	}
	c = bL
	goto a
J:
	if bA == 0 {
		goto aP
	}
	df = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if df != 0 {
		dg = Fn6683(m, e, f)
		a = m.M
		v = dg
		goto K
	}
aP:
	dh = Fn6684(m, e, f)
	a = m.M
	v = dh
	goto K
at:
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	bS = 732
	if bR != 0 {
		c = bS
		goto a
	}
	ah = G
	ai = bS
	goto l
}
func Fn7010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c7, c, b, c8, c9, a0, da, db, dc, s, a1, a2, dd, de, t, a3 int32
	var a4, df, dg, a5, a6, a7, Q, a8, a9, dh, az, ba, di, dj, bb, R int32
	var bc, bd, u, be, bf, dk, dl, e, bg, bh, bi, dm, dn, bj, bk, bl int32
	var S, aA, do, bm, bn, bo, bp, aB, dp, T, U, aC, V, bq, br, aD int32
	var dq, dr, bs, bt, ds, dt, du, aE, bu, dv, dw, bv, W, bw, bx, by int32
	var bz, dx, dy, dz, aF, bA, dA, dB, bB, X, bC, bD, bE, aG, dC, dD int32
	var dE, aH, bF, dF, dG, bG, Y, bH, bI, bJ, bK, bL, C, i, v, w int32
	var j, dH, dI, bM, dJ, aI, bN, aJ, bO, aK, bP, aL, bQ, bR, dK, dL int32
	var dM, x, bS, bT, dN, aM, bU, dO, dP, bV, Z, bW, bX, aN, d, l int32
	var aO, bY, dQ, dR, bZ, b0, aa, b1, dS, b2, aP, b3, b4, D, dT, dU int32
	var dV, dW, aQ, b5, b6, b7, dX, dY, dZ, ab, b8, aR, b9, ca, aS, cb int32
	var E, F, cc, cd, aT, f, ce, cf, d0, aU, n, G, cg, d1, d2, ch int32
	var ci, cj, ck, cl, H, I, ac, cm, cn, ad, co, cp, cq, d3, d4, d5 int32
	var cr, cs, ct, cu, aV, cv, aW, cw, d6, k, d7, d8, aX, aY, cx, cy int32
	var cz, cA, cB, J, y, cC, d9, cD, cE, cF, cG, cH, ae, cI, cJ, z int32
	var A, B, cK, cL, cM, cN, ea, cO, cP, eb, ec, ed, cQ, cR, cS, cT int32
	var cU, af, ag, cV, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var cW, cX, K, L, N, O, P, at, au, av, aw, ax, cY, cZ, o, p int32
	var q, r, c0, c1, c2, c3, c4, c5, g, aZ, ee, c6, ay, h int32
	_, _, _ = dW, dZ, ed
	c7 = m.G0
	c = c7 - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c8 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	default:
		h = 0
	}
b:
	m.G0 = c + 48
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6899(m, l0)
	a = m.M
	h = ay
	goto b
a:
	aZ = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ee == aZ {
		ay = aZ
		goto d
	}
	c6 = m.G1
	Fn7001(m)
	a = m.M
	Fn6885(m, c6+86229, g, c6+2570)
	a = m.M
	ay = aZ
	goto d
e:
	if r == 0 {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if p == 0 {
		g = o
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		g = o
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
	goto a
x:
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		o = au
		p = av
		q = aw
		r = ax
		goto e
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	if cZ != 0 {
		o = au
		p = av
		q = aw
		r = ax
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	o = au
	p = av
	q = aw
	r = ax
	goto e
f:
	if K == 0 {
		o = L
		p = N
		q = O
		r = P
		goto e
	}
	at = K
	au = L
	av = N
	aw = O
	ax = P
	goto x
y:
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		K = an
		L = ao
		N = aq
		O = ar
		P = as
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		K = an
		L = ao
		N = aq
		O = ar
		P = as
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	K = an
	L = ao
	N = aq
	O = ar
	P = as
	goto f
m:
	if aj == 0 {
		K = ah
		L = ai
		N = ak
		O = al
		P = am
		goto f
	}
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	goto y
g:
	cV = 0
	ah = d
	ai = af
	aj = l
	ak = ag
	al = cV
	am = cV
	goto m
z:
	ah = 0
	ai = cQ
	aj = cR
	ak = cS
	al = cT
	am = cU
	goto m
A:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ea = Fn7000(m)
	a = m.M
	if ea != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cL
	cO = m.G1
	if n != 0 {
		goto af
	}
	cP = 27635
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cO + cP
	eb = m.G9
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, cO+53039, c+32)
	a = m.M
ae:
	cQ = aT
	cR = l
	cS = 0
	cT = 0
	cU = n
	goto z
c:
	cK = 0
	cQ = z
	cR = A
	cS = B
	cT = cK
	cU = cK
	goto z
C:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		k = aW
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = d6
ah:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d8 = m.G12
	if d7 == d8 {
		goto ai
	}
	cB = c + 44
	J = k
	y = 0
	cC = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d9
	cD = Fn6891(m, J, cB, cC)
	a = m.M
	if y == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	if cD != 0 {
		goto ak
	}
	z = 69
	A = aV
	B = 0
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn6910(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	h = cr
	goto b
E:
	z = 68
	A = cs
	B = ct
	goto c
F:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G13
	if bY == dQ {
		goto am
	}
	dR = m.G14
	if bY != dR {
		goto an
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bZ != 2 {
		D = bZ
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		b2 = b0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = dS
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b3 <= 1073741823 {
		ca = b3
		aS = aP
		cb = aa
		goto H
	}
	E = aP
	F = aa
I:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		H = E
		I = F
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd == 0 {
		cj = d
		ck = E
		cl = F
		goto J
	}
	H = E
	I = F
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	if ac == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	if ad == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = m.G5
	if cq == d3 {
		cu = aN
		aV = l
		cv = aO
		goto C
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[140])))
	cr = m.Env.PyNumber_Add(m, cq, d5)
	a = m.M
	if cr != 0 {
		goto al
	}
	cs = l
	ct = 0
	goto E
i:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	dN = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[141])))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bU {
		bV = aM
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU + 1
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[141])))
	bV = dP
ap:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	h = bV
	goto b
aq:
	bQ = m.T0[v].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if bQ != 0 {
		aN = C
		d = bQ
		l = i
		aO = v
		goto F
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		x = i
		goto i
	}
	dK = m.G25
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = Fn6911(m, bR, dL)
	a = m.M
	if dM != 0 {
		goto ar
	}
	z = 66
	A = i
	B = 0
	goto c
L:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dI = m.G14
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dH != dI {
		goto as
	}
	if bM <= w {
		x = j
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dJ+w<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bN < 1073741824 {
		aK = aI
		bP = bN
		goto M
	}
	aL = aI
N:
	aN = w + 1
	d = aL
	l = j
	aO = 0
	goto F
j:
	if v != 0 {
		goto aq
	}
	w = C
	j = i
	goto L
ad:
	if l2 != 0 {
		goto at
	}
	g = 73
	goto a
ac:
	if l2 != 0 {
		goto au
	}
	g = 72
	goto a
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	if l2 == aG {
		goto av
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = dD
	i = bE
	v = dC
	goto j
aa:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bz
	if l2 != 0 {
		goto aw
	}
	z = 70
	A = by
	B = bz
	goto c
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if l2 != 0 {
		goto ax
	}
	z = 69
	A = bs
	B = bt
	goto c
Y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	if l2 == aD {
		cs = br
		ct = aD
		goto E
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cu = dr
	aV = br
	cv = dq
	goto C
O:
	if 1073741823 < aC {
		C = T
		i = U
		v = V
		goto j
	}
	bq = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		C = T
		i = U
		v = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = T
	i = U
	v = V
	goto j
ay:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	T = -1
	U = S
	aC = dp
	V = bm
	goto O
P:
	aB = 0
	an = bn
	ao = bo
	ap = bp
	aq = aB
	ar = aB
	as = aB
	goto y
X:
	if l2 != 0 {
		goto az
	}
	g = 65
	goto a
W:
	if l2 != 0 {
		goto aA
	}
	g = 64
	goto a
V:
	c9 = m.G5
	if l2 == c9 {
		goto aB
	}
	a0 = 62
	if l2 == 0 {
		g = a0
		goto a
	}
	da = m.G1
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetString(m, dc, da+36591)
	a = m.M
	g = a0
	goto a
aB:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
aC:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	t = m.Env.PyObject_VectorcallMethod(m, de, c+40, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto Q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if t == 0 {
		g = 64
		goto a
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[139])))
	a5 = m.Env.PyNumber_Add(m, t, dg)
	a = m.M
	if a5 == 0 {
		bn = 0
		bo = 64
		bp = t
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto R
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	h = a5
	goto b
aA:
	dh = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[142])))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		bb = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[142])))
	bb = dj
aD:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	h = bb
	goto b
az:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = be + 1
aE:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	e = m.Env.PyObject_VectorcallMethod(m, dl, c+40, int32(-2147483647), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto S
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if e == 0 {
		g = 66
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G14
	if bi == dm {
		goto aF
	}
	dn = m.G13
	if bi != dn {
		goto aG
	}
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj <= 1073741823 {
		goto aH
	}
	w = 0
	j = e
	goto L
aG:
	S = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if S != 0 {
		goto aI
	}
	aA = 0
	at = e
	au = 66
	av = aA
	aw = aA
	ax = aA
	goto x
aH:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	bl = 0
	T = bl
	U = e
	aC = bk
	V = bl
	goto O
aI:
	do = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(do)+112))
	if bm != 0 {
		goto ay
	}
	bn = e
	bo = 66
	bp = S
	goto P
ax:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	du = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[144])))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		bv = aE
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[144])))
	bv = dw
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dt
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	h = bv
	goto b
aw:
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[145])))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bA {
		bB = aF
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA + 1
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[145])))
	bB = dB
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dy
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	h = bB
	goto b
av:
	z = 71
	A = bE
	B = aG
	goto c
au:
	dE = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[146])))
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bF {
		bG = aH
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bF + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[146])))
	bG = dG
aL:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	h = bG
	goto b
at:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		ay = bJ
		goto d
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	ay = bL
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
	aL = aK
	goto N
as:
	if bM <= w {
		x = j
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+w<<2+16)))
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bO {
		aL = aJ
		goto N
	}
	aK = aJ
	bP = bO
	goto M
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	x = i
	goto i
J:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	H = ck
	I = cl
	goto h
an:
	aT = 66
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aM
	}
	af = aT
	ag = 0
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca + 1
	E = aS
	F = cb
	goto I
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8 + 1
aO:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= b9 {
		E = aR
		F = ab
		goto I
	}
	ca = b9
	aS = aR
	cb = ab
	goto H
G:
	if D < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	dT = m.G1
	dU = m.G9
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, dT+124945, c)
	a = m.M
	af = 66
	ag = 0
	goto g
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 == 2 {
		goto aN
	}
	D = b4
	goto G
aP:
	aQ = 0
	b5 = 66
	if D < aQ {
		af = b5
		ag = aQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	b6 = m.G1
	if D != 0 {
		goto aQ
	}
	b7 = 27635
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b6 + b7
	dX = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, b6+53039, c+16)
	a = m.M
	af = b5
	ag = aQ
	goto g
aQ:
	b7 = 125320
	goto aR
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	n = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		cL = 0
		goto A
	}
	G = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if G == 0 {
		cL = 1
		goto A
	}
	cg = 0
	d1 = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d2 = Fn6999(m, d1)
	a = m.M
	if d2 < cg {
		ah = cg
		ai = aT
		aj = l
		ak = f
		al = G
		am = n
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		H = G
		I = n
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		H = G
		I = n
		goto h
	}
	cj = f
	ck = G
	cl = n
	goto J
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cx + 1
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cy {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cy + 1
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cB = c + 40
	J = aX
	y = aY
	cC = 2
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	h = cD
	goto b
af:
	cP = 125320
	goto ag
}
func Fn7337(m *base.Module) int32 {
	a := m.M
	var aB, b, P, c, D, aC, aD, aE, aF, aG, Q, E, aH, aI, aJ, aK int32
	var aL, R, r, aM, aN, aO, aP, aQ, aR, S, s, aS, aT, aU, aV, aW int32
	var aX, T, t, aY, aZ, a0, a1, a2, a3, U, F, a4, a5, a6, a7, a8 int32
	var V, f, a9, ba, bb, bc, bd, be, bf, bg, W, h, bh, bi, bj, bk int32
	var bl, bm, bn, bo, X, g, bp, bq, br, bs, bt, bu, bv, bw, Y, j int32
	var bx, by, bz, bA, bB, bC, bD, Z, u, bE, bF, bG, bH, bI, bJ, aa int32
	var v, bK, bL, bM, bN, bO, bP, ab, k, bQ, bR, bS, bT, bU, bV, bW int32
	var ac, d, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ad, e, b8 int32
	var b9, ca, cb, L, cc, cd, ce, cf, cg, ae, w, ch, ci, cj, ck, cl int32
	var cm, af, x, cn, co, cp, cq, cr, cs, ag, G, ct, cu, cv, cw, cx int32
	var ah, H, cy, cz, cA, cB, cC, ai, y, cD, cE, cF, cG, cH, cI, aj int32
	var l, cJ, cK, cL, cM, cN, cO, cP, ak, I, cQ, cR, cS, cT, cU, al int32
	var n, cV, cW, cX, cY, cZ, c0, c1, am, J, c2, c3, c4, c5, an, i int32
	var c6, c7, c8, c9, da, db, dc, dd, ao, z, de, df, dg, dh, di, dj int32
	var ap, A, dk, dl, dm, dn, do, dp, aq, B, dq, dr, ds, dt, du, dv int32
	var ar, C, dw, dx, dy, dz, dA, dB, as, o, dC, dD, dE, dF, dG, dH int32
	var dI, at, p, dJ, dK, dL, dM, dN, dO, dP, au, q, dQ, dR, dS, dT int32
	var dU, dV, dW, av, aw, ax, N, ay, O, az, aA, K int32
	var dX, dY, dZ, d0, d1 int64
	aB = m.G0
	b = aB - 176
	m.G0 = b
	P = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = P
		goto b
	}
	D = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[149])))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[150])))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[151])))
	Q = Fn7354(m, b+124, b+128, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152]))) = Q
	if Q == 0 {
		goto a
	}
	E = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[156])))
	R = Fn7354(m, b+120, b+128, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	S = Fn7354(m, b+116, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163]))) = S
	if S == 0 {
		goto a
	}
	s = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	T = Fn7354(m, b+112, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168]))) = T
	if T == 0 {
		goto a
	}
	t = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[171])))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	U = Fn7354(m, b+108, b+128, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173]))) = U
	if U == 0 {
		goto a
	}
	F = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[149])))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[176])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	V = Fn7354(m, b+104, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[178]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	dX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	W = Fn7354(m, b+100, b+128, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186]))) = W
	if W == 0 {
		goto a
	}
	h = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	X = Fn7354(m, b+96, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191]))) = X
	if X == 0 {
		goto a
	}
	g = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	dY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	Y = Fn7354(m, b+92, b+128, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199]))) = Y
	if Y == 0 {
		goto a
	}
	j = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	Z = Fn7354(m, b+88, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206]))) = Z
	if Z == 0 {
		goto a
	}
	u = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[149])))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209])))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[210])))
	aa = Fn7354(m, b+84, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211]))) = aa
	if aa == 0 {
		goto a
	}
	v = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	ab = Fn7354(m, b+80, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215]))) = ab
	if ab == 0 {
		goto a
	}
	k = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	ac = Fn7354(m, b+76, b+128, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	dZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dZ
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	ad = Fn7354(m, b+72, b+128, b6, b5, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229]))) = ad
	if ad == 0 {
		goto a
	}
	e = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cb
	d0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	ae = Fn7354(m, b+68, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238]))) = ae
	if ae == 0 {
		goto a
	}
	w = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[149])))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[241])))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	af = Fn7354(m, b+64, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[243]))) = af
	if af == 0 {
		goto a
	}
	x = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149])))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[245])))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[246])))
	ag = Fn7354(m, b+60, b+128, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[247]))) = ag
	if ag == 0 {
		goto a
	}
	G = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[149])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[249])))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[250])))
	ah = Fn7354(m, b+56, b+128, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[251]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[253])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[254])))
	ai = Fn7354(m, b+52, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[255]))) = ai
	if ai == 0 {
		goto a
	}
	y = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[149])))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[259])))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	aj = Fn7354(m, b+48, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261]))) = aj
	if aj == 0 {
		goto a
	}
	l = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	ak = Fn7354(m, b+44, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264]))) = ak
	if ak == 0 {
		goto a
	}
	I = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[201])))
	cU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266])))
	al = Fn7354(m, b+40, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[267]))) = al
	if al == 0 {
		goto a
	}
	n = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[272])))
	am = Fn7354(m, b+36, b+128, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273]))) = am
	if am == 0 {
		goto a
	}
	J = m.G1
	d1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d1
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[149])))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[276])))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[277])))
	an = Fn7354(m, b+32, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278]))) = an
	if an == 0 {
		goto a
	}
	i = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	ao = Fn7354(m, b+28, b+128, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286]))) = ao
	if ao == 0 {
		goto a
	}
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[290])))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[291])))
	ap = Fn7354(m, b+24, b+128, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[292]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[149])))
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[295])))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[296])))
	aq = Fn7354(m, b+20, b+128, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[297]))) = aq
	if aq == 0 {
		goto a
	}
	B = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[149])))
	du = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[299])))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[300])))
	ar = Fn7354(m, b+16, b+128, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[301]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204])))
	dB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[304])))
	as = Fn7354(m, b+12, b+128, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[305]))) = as
	if as == 0 {
		goto a
	}
	o = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	dH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[271])))
	dI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	at = Fn7354(m, b+8, b+128, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309]))) = at
	if at == 0 {
		goto a
	}
	p = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	dO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[311])))
	au = Fn7354(m, b+4, b+128, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[312]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	dW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[314])))
	av = Fn7354(m, b, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[315]))) = av
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		K = 0
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	N = 0
	if ax == N {
		aA = N
		goto c
	}
	K = N
b:
	m.G0 = b + 176
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aA
	goto b
a:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		K = P
		goto b
	}
	O = -1
	az = ay + O
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		K = O
		goto b
	}
	aA = O
	goto c
}
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, b, aP, cq, aQ, al, am, aR, an, cr, cs, aS, P, aT, ao, ct int32
	var Q, cu, cv, cw, R, aU, aV, ap, aW, S, aX, s, G, aq, e, aY int32
	var T, cx, cy, cz, U, aZ, a0, a1, g, a2, cA, cB, a3, a4, V, cC int32
	var a5, ar, a6, f, as, at, a7, r, q, k, cD, cE, a8, cF, au, a9 int32
	var av, ba, aw, bb, ax, bc, bd, cG, cH, cI, be, bf, bg, bh, x, c int32
	var bi, bj, bk, cJ, cK, H, I, bl, bm, ay, az, bn, bo, v, W, y int32
	var X, d, bp, bq, br, bs, bt, bu, u, bv, bw, Y, bx, cL, cM, cN int32
	var Z, cO, aa, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aA, z, by, bz int32
	var bA, cY, cZ, c0, ab, bB, bC, bD, ac, aB, c1, c2, c3, bE, bF, c4 int32
	var c5, c6, h, A, c7, c8, bG, bH, bI, bJ, c9, J, aC, bK, bL, E int32
	var da, l, bM, bN, F, db, bO, aD, bP, dc, bQ, aE, bR, bS, dd, de int32
	var df, dg, K, aF, bT, bU, dh, bV, bW, bX, L, aG, bY, bZ, ad, di int32
	var b0, b1, dj, dk, dl, ae, dm, dn, b2, b3, do, N, aH, b4, b5, t int32
	var b6, b7, af, b8, dp, dq, n, o, j, p, i, b9, ca, cb, cc, aI int32
	var aJ, aK, cd, dr, aL, aM, aN, aO, ce, ag, ah, ai, cf, cg, B, C int32
	var D, ch, ci, cj, ck, w, aj, cl, cm, ak, cn, co, O int32
	var ds int64
	_, _ = cw, cz
	cp = m.G0
	b = cp - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	ds = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 7166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 125320
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, T+124861, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	a1 = m.G1
	Fn7353(m, a1+7140, 149, a1+2057)
	a = m.M
	O = 0
g:
	m.G0 = b + 96
	return O
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		O = w
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		O = w
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		O = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = w
	goto g
S:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto T
	}
	aI = aq
	aJ = 159
	aK = 0
C:
	cd = m.G1
	Fn7353(m, cd+7140, aJ, cd+2057)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = aI
	aM = dr
	aN = 0
	aO = aK
U:
	if 1073741823 < aM {
		goto D
	}
	ce = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if g == 0 {
		B = aL
		C = aN
		D = aO
		goto n
	}
	ag = aL
	ah = aN
	ai = aO
V:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		B = ag
		C = ah
		D = ai
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cg
	if cg != 0 {
		B = ag
		C = ah
		D = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = ag
	C = ah
	D = ai
n:
	if B == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		w = C
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		w = C
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		w = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = C
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = 0
	e = m.Env.PyList_New(m, aq)
	a = m.M
	if e != 0 {
		goto S
	}
	aY = m.G1
	Fn7353(m, aY+7140, 158, aY+2057)
	a = m.M
	w = 0
	goto e
A:
	if l2 != 1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	s = S
	goto p
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
B:
	an = 0
	cr = m.G1
	cs = Fn7404(m, l3, l1+l2<<2, b+80, an, b+64, l2, al, cr+7166, an)
	a = m.M
	if cs < an {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS != 0 {
		ao = aS
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ao = P
Y:
	if l2 != 0 {
		s = ao
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		s = ao
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 7166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 125320
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, Q+124861, b+32)
	a = m.M
	goto k
Q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto B
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cA = m.G14
	if a2 == cA {
		goto ab
	}
	cB = m.G13
	if a2 != cB {
		goto ac
	}
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		a4 = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	a4 = 0
ad:
	a6 = 0
	f = G
	as = a4
ae:
	at = b + 84
	a7 = 0
	r = a6
	q = a7
	k = a7
d:
	if as != 0 {
		goto af
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G14
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cD != cE {
		goto ag
	}
	if a8 <= r {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cF+r<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a9 < 1073741824 {
		aw = au
		bb = a9
		goto E
	}
	ax = au
F:
	x = r + 1
	c = ax
ah:
	if q == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bk + 1
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cK = m.G12
	if cJ == cK {
		goto aj
	}
	v = 0
	W = -2147483647
	y = s
	X = at
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	d = Fn7346(m, y, X, W)
	a = m.M
	if v == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if d != 0 {
		goto ak
	}
	n = c
	o = k
	j = f
	p = 161
	i = 0
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto H
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if i == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aI = n
	aJ = p
	aK = o
	goto C
ac:
	V = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if V == 0 {
		aI = aq
		aJ = 160
		aK = 0
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	if a5 != 0 {
		a6 = -1
		f = V
		as = a5
		goto ae
	}
	ar = 0
	n = ar
	o = ar
	j = V
	p = 160
	i = ar
	goto a
I:
	n = c
	o = d
	j = f
	p = 164
	i = u
	goto a
h:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= 1073741823 {
		goto al
	}
	ag = q
	ah = e
	ai = k
	goto V
af:
	bc = m.T0[as].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bc != 0 {
		x = r
		c = bc
		goto ah
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto h
	}
	cG = m.G25
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = Fn7424(m, bd, cH)
	a = m.M
	if cI != 0 {
		goto am
	}
	n = q
	o = k
	j = f
	p = 160
	i = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
	ax = aw
	goto F
ag:
	if a8 <= r {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+16+r<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		ax = av
		goto F
	}
	aw = av
	bb = ba
	goto E
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
al:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	aL = q
	aM = bh
	aN = e
	aO = k
	goto U
aj:
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
an:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
ao:
	ay = 2
	az = b + 80
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = I
	W = ay
	y = H
	X = az
	goto r
ak:
	if k == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	u = 0
	bv = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if !(u <= bv) {
		n = c
		o = d
		j = f
		p = 162
		i = u
		goto a
	}
	if bv != 0 {
		goto ap
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bw <= Y {
		goto K
	}
	if Y <= bw>>1 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y + 1
	cL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cL+Y<<2))) = d
ar:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 <= af {
		goto L
	}
	if af <= b7>>1 {
		goto L
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dp+af<<2))) = c
	r = x
	q = c
	k = d
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cN = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[318])))
	if Z == 0 {
		goto at
	}
	cO = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[319])))
	switch aa + -128 {
	case 0:
		goto au
	case 1:
		aA = aa
		goto v
	case 2:
		goto av
	default:
	}
	if aa != 8 {
		aA = aa
		goto v
	}
	cP = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	h = cP
c:
	A = 166
	if h == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+87)))
	if c8&1 == 0 {
		goto aw
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = int32(uint32(bG) >> 3)
	switch bH {
	case 0:
		l = bH
		goto w
	case 1:
		goto ax
	default:
	}
	c9 = m.Env.PyLong_AsSsize_t(m, h)
	a = m.M
	E = c9
i:
	if E != -1 {
		l = E
		goto w
	}
ay:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		l = -1
		goto w
	}
	n = c
	o = d
	j = f
	p = A
	i = h
	goto a
K:
	cM = m.Env.PyList_Append(m, g, d)
	a = m.M
	if cM != -1 {
		goto ar
	}
	n = c
	o = d
	j = f
	p = 163
	i = u
	goto a
M:
	n = c
	o = d
	j = f
	p = 166
	i = u
	goto a
au:
	c6 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, g, b+76, 1)
	a = m.M
	h = c6
	goto c
x:
	bD = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[321])))
	if aB != c1 {
		goto az
	}
	bE = 24
aA:
	bF = *(*int32)(unsafe.Add(a, uint32(ac+bE)))
	if bF == 0 {
		goto N
	}
	c4 = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, at, -2147483646, 0)
	a = m.M
	h = c4
	goto c
v:
	if aA&1 == 0 {
		goto x
	}
	z = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if z == 0 {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[318])))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[319]))))
	if cY&2 == 0 {
		goto aC
	}
	cZ = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, g, z, 0)
	a = m.M
	ab = cZ
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		h = ab
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		h = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = ab
	goto c
at:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[320])))
	if cS != 0 {
		goto x
	}
	cT = Fn7437(m)
	a = m.M
	if cT < 0 {
		goto M
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[318])))
	if cV == 0 {
		goto x
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[319])))
	aA = cX
	goto v
av:
	cQ = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+76, 1, 0)
	a = m.M
	h = cQ
	goto c
aC:
	c0 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	ab = c0
	goto aD
N:
	c5 = m.Env.PyObject_VectorcallDict(m, ac, at, int32(-2147483646), int32(0))
	a = m.M
	h = c5
	goto c
az:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+85)))
	if c2&8 == 0 {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	bE = c3
	goto aA
w:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G14
	if F != db {
		goto aE
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < l {
		aD = l
		goto aF
	}
	aD = bO + l
aF:
	if uint32(bO) <= uint32(aD) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = dc + aD<<2
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bR {
		r = x
		q = c
		k = d
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bS
	if bS != 0 {
		r = x
		q = c
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	r = x
	q = c
	k = d
	goto d
aw:
	J = m.Env.PyNumber_Index(m, h)
	a = m.M
	if J == 0 {
		goto ay
	}
	aC = Fn7400(m, J)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		E = aC
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		E = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	E = aC
	goto i
ax:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bG&2 != 0 {
		goto aH
	}
	bJ = bI
aI:
	E = bJ
	goto i
aH:
	bJ = 0 - bI
	goto aI
b:
	b6 = 0
	if b6 <= t {
		r = x
		q = c
		k = d
		goto d
	}
	n = c
	o = d
	j = f
	p = A
	i = b6
	goto a
j:
	N = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if N == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aH = m.Env.PyObject_SetItem(m, e, N, c)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		t = aH
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		t = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	t = aH
	goto b
aE:
	dd = m.G16
	if F != dd {
		goto aJ
	}
	de = m.G16
	df = *(*int32)(unsafe.Add(a, uint32(de)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	K = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if K == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aF = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, e, K, c)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		t = aF
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		t = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = aF
	goto b
aJ:
	dh = *(*int32)(unsafe.Add(a, uint32(F)+84))
	bV = dh & 96
	if bV == 32 {
		goto y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if bW == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if bX == 0 {
		goto y
	}
	L = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if L == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aG = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, e, L, c)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		t = aG
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		t = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = aG
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ad == 0 {
		goto P
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if di == 0 {
		goto P
	}
	if -1 < l {
		ae = l
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b0 == 0 {
		ae = l
		goto z
	}
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b1 < 0 {
		goto aK
	}
	ae = b1 + l
z:
	dm = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, e, ae, c)
	a = m.M
	t = dn
	goto b
P:
	if bV != 32 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if b2 == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b3 == 0 {
		goto j
	}
	do = Fn7438(m, e, b3, l, c)
	a = m.M
	t = do
	goto b
aK:
	dj = m.G34
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_ExceptionMatches(m, dk)
	a = m.M
	if dl == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ae = l
	goto z
L:
	dq = m.Env.PyList_Append(m, e, c)
	a = m.M
	if dq != -1 {
		r = x
		q = c
		k = d
		goto d
	}
	goto I
	goto I
}
func Fn7475(m *base.Module) int32 {
	a := m.M
	var aE, b, O, c, P, K, aF, aG, aH, aI, Q, v, aJ, aK, aL, aM int32
	var aN, R, h, aO, aP, S, aQ, aR, aS, aT, aU, aV, T, i, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, U, n, a4, a5, a6, a7, a8, a9, V, d int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, W, w, bn int32
	var bo, bp, bq, br, X, x, bs, bt, bu, bv, bw, Y, y, bx, by, bz int32
	var bA, bB, Z, z, bC, bD, bE, bF, bG, aa, A, bH, bI, bJ, bK, bL int32
	var ab, B, bM, bN, bO, bP, bQ, ac, C, bR, bS, bT, bU, bV, ad, D int32
	var bW, bX, bY, bZ, b0, ae, E, b1, b2, b3, b4, b5, af, F, b6, b7 int32
	var b8, b9, ca, ag, G, cb, cc, cd, ce, cf, ah, H, cg, ch, ci, cj int32
	var ck, ai, o, cl, cm, cn, co, cp, cq, aj, p, cr, cs, ct, cu, cv int32
	var cw, ak, q, cx, cy, cz, cA, cB, cC, al, r, cD, cE, cF, cG, cH int32
	var cI, am, s, cJ, cK, cL, cM, cN, cO, an, t, cP, cQ, cR, cS, cT int32
	var cU, ao, u, cV, cW, cX, cY, cZ, c0, ap, k, c1, c2, c3, c4, c5 int32
	var c6, c7, aq, e, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var ar, j, dk, dl, dm, dn, do, dp, dq, as, f, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, at, l, dB, dC, dD, dE, dF, dG, au, g, dH int32
	var dI, dJ, av, dK, dL, aw, dM, dN, dO, dP, ax, I, dQ, dR, dS, dT int32
	var dU, ay, az, aA, L, aB, N, aC, aD, J int32
	var dV, dW, dX int64
	aE = m.G0
	b = aE - 176
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		J = O
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[323])))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[324])))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[325])))
	Q = Fn7488(m, b+124, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[326]))) = Q
	if Q == P {
		goto a
	}
	v = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[323])))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[329])))
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[330])))
	R = Fn7488(m, b+120, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[331]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[337])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	T = Fn7488(m, b+116, b+128, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[339]))) = T
	if T == 0 {
		goto a
	}
	i = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[323])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[345])))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346])))
	U = Fn7488(m, b+112, b+128, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[347]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[323])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[351])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[352])))
	V = Fn7488(m, b+108, b+128, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[353]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	W = Fn7488(m, b+104, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365]))) = W
	if W == 0 {
		goto a
	}
	w = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[323])))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[367])))
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[368])))
	X = Fn7488(m, b+100, b+128, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[369]))) = X
	if X == 0 {
		goto a
	}
	x = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[323])))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[371])))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[372])))
	Y = Fn7488(m, b+96, b+128, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[373]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[323])))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[375])))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[376])))
	Z = Fn7488(m, b+92, b+128, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[377]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[323])))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[380])))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[381])))
	aa = Fn7488(m, b+88, b+128, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[382]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[323])))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[384])))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[385])))
	ab = Fn7488(m, b+84, b+128, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[386]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[323])))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[388])))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[385])))
	ac = Fn7488(m, b+80, b+128, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[389]))) = ac
	if ac == 0 {
		goto a
	}
	C = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[323])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[391])))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[392])))
	ad = Fn7488(m, b+76, b+128, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[393]))) = ad
	if ad == 0 {
		goto a
	}
	D = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[323])))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[395])))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[392])))
	ae = Fn7488(m, b+72, b+128, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[396]))) = ae
	if ae == 0 {
		goto a
	}
	E = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[323])))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[398])))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[399])))
	af = Fn7488(m, b+68, b+128, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[400]))) = af
	if af == 0 {
		goto a
	}
	F = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[323])))
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[402])))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[399])))
	ag = Fn7488(m, b+64, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[403]))) = ag
	if ag == 0 {
		goto a
	}
	G = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[323])))
	ce = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[406])))
	cf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[407])))
	ah = Fn7488(m, b+60, b+128, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[408]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[323])))
	cj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[410])))
	ck = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[411])))
	ai = Fn7488(m, b+56, b+128, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[412]))) = ai
	if ai == 0 {
		goto a
	}
	o = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[323])))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[415])))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[416])))
	aj = Fn7488(m, b+52, b+128, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[417]))) = aj
	if aj == 0 {
		goto a
	}
	p = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[323])))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[420])))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[421])))
	ak = Fn7488(m, b+48, b+128, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[422]))) = ak
	if ak == 0 {
		goto a
	}
	q = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[323])))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[425])))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[426])))
	al = Fn7488(m, b+44, b+128, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[427]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[323])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[430])))
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[431])))
	am = Fn7488(m, b+40, b+128, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[432]))) = am
	if am == 0 {
		goto a
	}
	s = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[323])))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[435])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[436])))
	an = Fn7488(m, b+36, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[437]))) = an
	if an == 0 {
		goto a
	}
	t = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[323])))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[440])))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[441])))
	ao = Fn7488(m, b+32, b+128, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[442]))) = ao
	if ao == 0 {
		goto a
	}
	u = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[323])))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[445])))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[446])))
	ap = Fn7488(m, b+28, b+128, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[447]))) = ap
	if ap == 0 {
		goto a
	}
	k = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[323])))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[452])))
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[453])))
	aq = Fn7488(m, b+24, b+128, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[454]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	db = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[461])))
	di = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[462])))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	ar = Fn7488(m, b+20, b+128, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[464]))) = ar
	if ar == 0 {
		goto a
	}
	j = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	dV = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = base.I64_rotl(dV, int64(32))
	do = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323])))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[469])))
	dq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[470])))
	as = Fn7488(m, b+16, b+128, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[471]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dv
	dW = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dW
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[323])))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[475])))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[476])))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	at = Fn7488(m, b+12, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[478]))) = at
	if at == 0 {
		goto a
	}
	l = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dC
	dX = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	dD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[323])))
	dF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[482])))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[483])))
	au = Fn7488(m, b+8, b+128, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[484]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dJ
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dL
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[489])))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[490])))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dP
	ax = Fn7488(m, b+4, b+128, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[492]))) = ax
	if ax == 0 {
		goto a
	}
	I = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[323])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[494])))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[495])))
	ay = Fn7488(m, b, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[496]))) = ay
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		J = 0
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	L = 0
	if aA == L {
		aD = L
		goto c
	}
	J = L
b:
	m.G0 = b + 176
	return J
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = aD
	goto b
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		J = O
		goto b
	}
	N = -1
	aC = aB + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		J = N
		goto b
	}
	aD = N
	goto c
}
func Fn7584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cq, b, cr, ai, aj, aC, cs, ct, o, N, cu, cv, cw, O, aD int32
	var i, z, cx, cy, A, cz, ak, p, cA, aE, al, P, cB, cC, cD, aF int32
	var aG, aH, am, aI, cE, an, f, g, aJ, aK, cF, ao, cG, B, aL, aM int32
	var cH, cI, cJ, ap, j, cK, cL, Q, R, aN, aO, aP, aQ, C, v, aR int32
	var aS, w, aT, aU, aV, aW, aX, S, aY, aZ, a0, a1, a2, a3, T, a4 int32
	var a5, a6, U, a7, a8, aq, a9, cM, V, q, k, cN, ba, cO, cP, cQ int32
	var cR, cS, ar, bb, bc, as, cT, bd, at, be, cU, cV, au, bf, c, bg int32
	var bh, cW, av, cX, D, bi, bj, cY, cZ, c0, bk, d, bl, l, c1, c2 int32
	var bm, bn, r, c3, c4, c5, bo, bp, c6, c7, aw, ax, bq, br, bs, bt int32
	var E, x, bu, bv, bw, c8, c9, F, bx, by, bz, bA, bB, bC, G, bD int32
	var bE, bF, W, bG, s, t, u, H, X, bH, bI, bJ, bK, bL, bM, bN int32
	var h, ay, da, bO, bP, az, bQ, I, bR, aA, bS, J, bT, K, bU, bV int32
	var bW, Y, bX, bY, bZ, b0, b1, b2, y, Z, aa, db, dc, ab, b3, b4 int32
	var b5, b6, ac, b7, b8, n, b9, ad, ca, cb, cc, cd, ce, cf, ae, cg int32
	var ch, af, ci, cj, ag, ck, cl, cm, e, ah, cn, co, cp, L int32
	var dd int64
	_, _, _ = cw, cD, dc
	aB = 0
	cq = m.G0
	b = cq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cr = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == aB {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 55059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 125320
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, P+124861, b)
	a = m.M
c:
	cp = m.G1
	Fn7487(m, cp+55028, 70, cp+1676)
	a = m.M
	L = 0
e:
	m.G0 = b + 112
	return L
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		L = e
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cn {
		L = e
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = co
	if co != 0 {
		L = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	L = e
	goto e
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = an
	if ad == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	cm = m.G1
	Fn7487(m, cm+55028, n, cm+1676)
	a = m.M
	e = 0
	goto b
f:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	if s == X {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bN = *(*int32)(unsafe.Add(a, uint32(H)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay
	if h == ay {
		goto W
	}
	da = m.G5
	if h != da {
		goto X
	}
W:
	if h == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bS = 0
	J = bS
	bT = ay
	K = bS
Y:
	Fn7586(m, H, b+96, b+92, b+88)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bW = *(*int32)(unsafe.Add(a, uint32(H)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bT
	if Y == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if db == y {
		goto I
	}
	dc = m.Env.PyException_SetTraceback(m, aa, y)
	a = m.M
I:
	ab = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = aa
	if ab == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	ac = 75
	if y == 0 {
		n = ac
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		n = ac
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		n = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = ac
	goto a
g:
	bG = 0
	s = bG
	t = bG
	u = W
	goto f
x:
	W = 0
	goto g
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
	e = i
	goto b
J:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[498])))
	ao = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[363])))
	cG = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ao, cG)
	a = m.M
	if B == aJ {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	j = B
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = m.G12
	if cK == cL {
		goto ad
	}
	C = j
	v = 0
	aR = b + 68
	aS = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = Fn7484(m, C, aR, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if v == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto K
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if w == 0 {
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)+92))
	S = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = an
	if S == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		e = w
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		e = w
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		e = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = w
	goto b
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
ah:
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
ai:
	cE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	an = p
	f = am
	g = cE
	goto J
aj:
	if o == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
B:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+87)))
	if cy&16 == z {
		goto Z
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ak = cz
ak:
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	if p == 0 {
		goto al
	}
	cA = m.G5
	if p != cA {
		goto ag
	}
al:
	aE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aE != 0 {
		ak = aE
		goto ak
	}
	al = 0
	an = al
	f = al
	g = al
	goto J
F:
	if l2 != 1 {
		goto V
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	i = O
	goto B
G:
	cs = m.G1
	ct = Fn7579(m, l3, l1+l2<<2, b+64, b+60, l2, ai, cs+55059)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ct < 0 {
		goto aj
	}
	if l2 != 0 {
		i = o
		goto B
	}
	if o != 0 {
		i = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 55059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 125320
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, N+124861, b+32)
	a = m.M
	goto c
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto G
d:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == a6 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cM = m.G3
	V = 73
	if a9 == aq {
		n = V
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	if q == k {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if ba&67108864 == 0 {
		goto ao
	}
	cO = Fn7585(m, q, k)
	a = m.M
	au = cO
L:
	if au == 0 {
		n = V
		goto a
	}
D:
	bf = m.G1
	Fn7487(m, bf+55028, 73, bf+1676)
	a = m.M
	Fn7586(m, A, b+108, b+100, b+104)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
ap:
	bh = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[498])))
	av = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[499])))
	cX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cW, av, cX)
	a = m.M
	if D == 0 {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		d = D
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bi + 1
	d = D
M:
	bl = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ar
	}
	s = d
	t = 0
	u = bl
	goto f
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto as
	}
	cH = m.G22
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aM, cI)
	a = m.M
	if cJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	ap = Fn7494(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if ap == 0 {
		goto d
	}
	j = ap
	goto ac
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
at:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto N
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	C = R
	v = Q
	aR = b + 64
	aS = 2
	goto ae
af:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if -1 < cQ {
		goto h
	}
	if -1 < ba {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cR&1073741824 == 0 {
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cS&64 == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ar == 0 {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bb < 1 {
		n = V
		goto a
	}
	bc = bb
	as = ar + 16
aw:
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if cT == k {
		goto D
	}
	bd = bc + -1
	if bd == 0 {
		n = V
		goto a
	}
	bc = bd
	as = as + 4
	goto aw
h:
	cV = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	au = cV
	goto L
av:
	at = q
ax:
	if at == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if be != k {
		at = be
		goto ax
	}
	goto D
ay:
	cU = m.G24
	au = base.B2i32(k == cU)
	goto L
aq:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	cY = m.G22
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bj, cZ)
	a = m.M
	if c0 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bk = Fn7494(m, av)
	a = m.M
	if bk == 0 {
		goto x
	}
	d = bk
	goto M
ar:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G27
	if c1 != c2 {
		goto aA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		r = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	r = c
O:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[500])))
	c5 = m.Env.PyDict_SetItem(m, l, c4, r)
	a = m.M
	if 0 <= c5 {
		goto aB
	}
	s = d
	t = l
	u = r
	goto f
aA:
	bn = m.Env.PyObject_Str(m, c)
	a = m.M
	if bn == 0 {
		s = d
		t = l
		u = bl
		goto f
	}
	r = bn
	goto O
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto P
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G12
	if c6 == c7 {
		goto aC
	}
	E = d
	x = 0
	bu = b + 64 | 4
	bv = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	bw = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	F = Fn7484(m, E, bu, bv)
	a = m.M
	if x == 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if F == 0 {
		goto x
	}
	G = 0
	Fn7520(m, F, G, G, c)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		W = G
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		W = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	W = G
	goto g
aC:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aE:
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	E = aw
	x = ax
	bu = b + 64
	bv = 4
	goto aD
X:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
aG:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != 0 {
		goto aH
	}
	aA = 0
T:
	J = aA
	bT = h
	K = az
	goto Y
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		aA = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bR + 1
	aA = I
	goto T
}
func Fn8981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, aj, b4, J, ak, T, al, U, am, b5, b6, V, an, W, ao int32
	var K, b7, b8, b9, ca, cb, ap, X, Y, aq, cc, ar, as, Z, q, r int32
	var cd, ce, cf, cg, at, c, au, s, av, ch, ci, t, aw, ax, ay, az int32
	var cj, ck, aA, p, aB, aC, aD, aE, cl, cm, aF, aa, aG, aH, cn, co int32
	var aI, cp, aJ, cq, cr, h, cs, aK, ct, aL, cu, aM, cv, cw, i, aN int32
	var aO, cx, aP, cy, aQ, cz, cA, j, cB, aR, aS, cC, aT, cD, aU, cE int32
	var cF, aV, cG, cH, cI, cJ, aW, aX, L, aY, aZ, cK, a0, cL, a1, cM int32
	var e, cN, a2, cO, a3, cP, cQ, d, cR, w, cS, cT, ab, cU, cV, cW int32
	var a4, k, cX, cY, cZ, c0, c1, ac, a5, a6, c2, x, a7, a8, c3, a9 int32
	var c4, ad, c5, y, ba, bb, c6, c7, c8, bc, l, c9, da, ae, af, bd int32
	var be, bf, bg, z, bh, u, bi, bj, bk, bl, bm, bn, db, ag, dc, A int32
	var bo, bp, dd, de, df, bq, n, dg, dh, ah, ai, br, bs, bt, bu, B int32
	var bv, v, bw, bx, by, bz, bA, bB, bC, bD, C, D, E, bE, bF, N int32
	var bG, di, bH, bI, bJ, bK, bL, bM, f, g, bN, F, G, bO, bP, bQ int32
	var bR, bS, bT, o, O, bU, bV, P, bW, bX, H, Q, dj, dk, dl, R int32
	var bY, bZ, S, b0, b1, b2, I int32
	var dm int64
	_, _ = b9, dl
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto t
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto u
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 47177
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, K+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	b2 = m.G1
	Fn8765(m, b2+47137, 782, b2+3787)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 47177
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, Q+124861, b+32)
	a = m.M
	goto c
S:
	H = q + 2
	goto b
T:
	H = q + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
U:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	av = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if t == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
W:
	az = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = 0
	p = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if p != 0 {
		goto X
	}
	f = aA
	g = 807
a:
	bN = m.G1
	Fn8765(m, bN+47137, g, bN+3787)
	a = m.M
	F = f
	G = 0
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if p == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if F == 0 {
		o = G
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		o = G
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		o = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = G
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		I = o
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		I = o
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		I = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = o
	goto e
y:
	ap = (2 - l2) & 3
	if ap == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 56 + l2<<2
	aq = ap
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cc == 0 {
		H = X
		goto b
	}
	ar = X + 1
	as = aq + -1
	if as != 0 {
		X = ar
		Y = Y + 4
		aq = as
		goto aa
	}
	Z = ar
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = Z
	r = b + 56 + Z<<2
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if cd == 0 {
		H = q
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ce != 0 {
		goto ac
	}
	H = q + 1
	goto b
P:
	ca = m.G1
	cb = Fn8903(m, l3, ak, b+64, b+56, l2, J, ca+47177)
	a = m.M
	if cb < 0 {
		goto c
	}
	goto y
t:
	if l2 != 2 {
		goto R
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b5 = m.G1
	b6 = Fn8903(m, l3, ak, b+64, b+56, l2, J, b5+47177)
	a = m.M
	if b6 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto u
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cf == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cg == 0 {
		goto T
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto ab
	}
	goto f
z:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	f = bK
	g = bM
	goto a
A:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	di = m.G5
	if 1073741823 < bG {
		f = di
		g = aK
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	bI = m.G5
	bJ = 810
	if bH != 0 {
		f = bI
		g = bJ
		goto a
	}
	bK = bI
	bL = N
	bM = bJ
	goto z
o:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		f = C
		g = E
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		f = C
		g = E
		goto a
	}
	bK = C
	bL = D
	bM = E
	goto z
h:
	N = j
	goto A
p:
	f = e
	g = 812
	goto a
q:
	f = e
	g = 814
	goto a
V:
	bD = m.G1
	Fn8765(m, bD+47137, 806, bD+3787)
	a = m.M
	o = 0
	goto g
X:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ah:
	aE = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	aa = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if aa == 0 {
		f = aF
		g = 808
		goto a
	}
	cn = m.G5
	if aa != cn {
		e = aa
		goto i
	}
	co = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[509])))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aJ == 0 {
		goto ai
	}
	cq = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, s, aI)
	a = m.M
	h = cq
aj:
	cs = m.G5
	aK = 810
	if h == 0 {
		f = cs
		g = aK
		goto a
	}
	ct = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[510])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aM == 0 {
		goto ak
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, h, aL)
	a = m.M
	i = cv
al:
	if i != 0 {
		goto am
	}
	N = h
	goto A
i:
	cN = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[511])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a3 == 0 {
		goto an
	}
	cP = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, a2)
	a = m.M
	d = cP
ao:
	if d != 0 {
		goto ap
	}
	f = e
	g = 811
	goto a
ai:
	cr = m.Env.PyObject_GetAttr(m, s, aI)
	a = m.M
	h = cr
	goto aj
ak:
	cw = m.Env.PyObject_GetAttr(m, h, aL)
	a = m.M
	i = cw
	goto al
am:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cx = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[506])))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aQ == 0 {
		goto aq
	}
	cz = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	j = cz
ar:
	cB = m.G5
	if j != 0 {
		goto as
	}
	C = cB
	D = i
	E = 810
	goto o
aq:
	cA = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	j = cA
	goto ar
as:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cC = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[512])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	if aU == 0 {
		goto at
	}
	cE = m.G1
	cF = m.Env.Py_EnterRecursiveCall(m, cE+12782)
	a = m.M
	if cF != 0 {
		goto h
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, j, aT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		L = aV
		goto E
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG != 0 {
		goto h
	}
	cH = m.G1
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+51519)
	a = m.M
	goto h
E:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cK = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < a0 {
		e = L
		goto i
	}
	cL = m.G5
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = a1
	if a1 != 0 {
		e = L
		goto i
	}
	cM = m.G5
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	e = L
	goto i
at:
	aW = 0
	aX = m.Env.PyObject_Call(m, j, aT, aW)
	a = m.M
	if aX == aW {
		goto h
	}
	L = aX
	goto E
an:
	cQ = m.Env.PyObject_GetAttr(m, s, a2)
	a = m.M
	d = cQ
	goto ao
ap:
	cR = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[513])))
	cS = m.G5
	if w != cS {
		goto au
	}
	cT = m.G5
	if d != cT {
		goto j
	}
	x = 1
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	c3 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[514])))
	if x == 0 {
		goto av
	}
	c4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[515])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, a9, ad, c5)
	a = m.M
	if y == 0 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		l = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ba + 1
	l = y
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	da = m.G12
	if c9 == da {
		goto ax
	}
	z = l
	bh = b + 64 | 4
	u = 0
	bi = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bj = Fn8758(m, z, bh, bi)
	a = m.M
	if u == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if bj == 0 {
		goto p
	}
	bC = bj
az:
	F = e
	G = bC
	goto Y
aA:
	c2 = m.Env.PyUnicode_Equal(m, d, w)
	a = m.M
	x = base.B2i32(c2 != 0)
	goto k
j:
	a4 = 811
	k = m.Env.PyObject_RichCompare(m, d, w, int32(2))
	a = m.M
	if k != 0 {
		goto aB
	}
	C = e
	D = d
	E = a4
	goto o
au:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = m.G10
	if ab == cU {
		goto j
	}
	cV = m.G26
	if ab != cV {
		goto aC
	}
	if d != w {
		goto j
	}
	x = 1
	goto k
aC:
	cW = m.G27
	if ab != cW {
		goto j
	}
	if d != w {
		goto aA
	}
	x = 1
	goto k
aB:
	cX = m.G18
	if k == cX {
		goto J
	}
	cY = m.G17
	if k == cY {
		goto J
	}
	cZ = m.G5
	if k != cZ {
		goto aD
	}
J:
	c0 = m.G18
	ac = base.B2i32(k == c0)
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if 0 <= ac {
		x = ac
		goto k
	}
	C = e
	D = d
	E = a4
	goto o
aD:
	c1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ac = c1
	goto aE
av:
	db = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[516])))
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, a9, ag, dc)
	a = m.M
	if A == 0 {
		goto aF
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		n = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	n = A
L:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dh = m.G12
	if dg == dh {
		goto aG
	}
	B = n
	bv = b + 64 | 4
	v = 0
	bw = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bx = Fn8758(m, B, bv, bw)
	a = m.M
	if v == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if bx == 0 {
		goto q
	}
	bC = bx
	goto az
aw:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aI
	}
	c6 = m.G22
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bc = Fn8768(m, ad)
	a = m.M
	if bc == 0 {
		goto p
	}
	l = bc
	goto H
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
aK:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	z = ae
	bh = b + 64
	u = af
	bi = 4
	goto ay
aF:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aL
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bp, de)
	a = m.M
	if df == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bq = Fn8768(m, ag)
	a = m.M
	if bq == 0 {
		goto q
	}
	n = bq
	goto L
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = br + 1
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bs + 1
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	B = ah
	bv = b + 64
	v = ai
	bw = 4
	goto aH
}
func Fn10464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, b, aP, cm, aq, ar, aQ, as, aR, cn, co, aS, cp, S, aT, at int32
	var cq, T, cr, cs, ct, U, aU, aV, V, aW, au, av, aX, cu, W, aY int32
	var c, X, aw, aZ, Y, cv, ax, q, cw, a0, ay, v, cx, a1, a2, a3 int32
	var cy, cz, cA, Z, a4, a5, a6, a7, az, a8, cB, w, x, y, a9, cC int32
	var cD, cE, cF, cG, cH, ba, bb, bc, bd, be, bf, d, aa, aA, z, cI int32
	var f, cJ, cK, aB, aC, bg, bh, bi, bj, A, bk, bl, ab, bm, cL, r int32
	var bn, J, bo, bp, bq, br, K, aD, bs, bt, B, C, bu, bv, bw, cM int32
	var cN, D, cO, aE, cP, bx, e, cQ, cR, cS, cT, cU, ac, by, bz, cV int32
	var cW, L, bA, cX, bB, cY, cZ, c0, c1, c2, aF, ad, g, bC, bD, E int32
	var bE, N, ae, bF, bG, bH, c3, c4, h, bI, aG, c5, bJ, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, af, s, ag, dh, di, F, bK, bL int32
	var bM, dj, dk, dl, G, aH, bN, bO, aI, aJ, bP, bQ, ah, O, ai, dm int32
	var t, bR, aj, H, bS, bT, bU, bV, bW, bX, bY, aK, aL, ak, bZ, b0 int32
	var aM, aN, aO, b1, b2, b3, i, j, k, l, al, b4, b5, P, n, o int32
	var p, am, b6, b7, an, b8, b9, ca, cb, cc, cd, ce, cf, cg, u, ao int32
	var ch, ci, ap, cj, ck, Q int32
	var dn int64
	var do, dp, dq, R, I, dr, ds float64
	_, _, _ = ct, cx, cA
	cl = m.G0
	b = cl - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	dn = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dn
	if l3 == 0 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 58934
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a1 = v + 6745
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if l2 < 1 {
		goto aa
	}
	a2 = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	if l2 < 1 {
		goto ac
	}
	a3 = v + 27635
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, v+124861, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	a6 = m.G1
	Fn10282(m, a6+58916, 284, a6+2765)
	a = m.M
	Q = 0
e:
	m.G0 = b + 96
	return Q
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cC = m.G10
	if a9 != cC {
		goto ae
	}
	do = *(*float64)(unsafe.Add(a, uint32(X)+8))
	R = do
D:
	if base.F64_ne(R, float64(-1)) != 0 {
		goto E
	}
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto E
	}
	cF = m.G9
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn10426(m, Y, cG)
	a = m.M
	if cH != 0 {
		goto af
	}
	B = 290
	C = 0
c:
	bu = B
	bv = C
	bw = 0
ag:
	Fn10428(m, Y, x, y, w)
	a = m.M
	i = bu
	j = bv
	k = 0
	l = bw
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	P = i
	n = j
	o = k
	p = l
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	cg = m.G1
	Fn10282(m, cg+58916, P, cg+2765)
	a = m.M
	u = 0
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		Q = u
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		Q = u
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		Q = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Q = u
	goto e
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aj:
	cB = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	w = cB
	x = az
	y = q
	goto C
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	aZ = b + 60
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ax = cv
ak:
	q = *(*int32)(unsafe.Add(a, uint32(ax)))
	if q == 0 {
		goto al
	}
	cw = m.G5
	if q != cw {
		goto ah
	}
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a0 != 0 {
		ax = a0
		goto ak
	}
	ay = 0
	w = ay
	x = ay
	y = ay
	goto C
z:
	switch l2 + -1 {
	case 0:
		au = 0
		goto F
	case 1:
		goto am
	default:
		goto X
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
A:
	cn = m.G1
	co = Fn10416(m, l3, l1+l2<<2, b+56, b+72, l2, aq, cn+58934)
	a = m.M
	if co < 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS != 0 {
		at = aS
		goto an
	}
	cp = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[519])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	at = S
an:
	if l2 != 0 {
		c = at
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		c = at
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 58934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 125320
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, T+124861, b+32)
	a = m.M
	goto j
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	goto A
W:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto B
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if au != 0 {
		c = au
		goto h
	}
	cu = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[519])))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aY + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	c = W
	goto h
am:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	au = V
	goto F
Y:
	a1 = v + 7219
	goto Z
aa:
	a2 = 1
	goto ab
ac:
	a3 = v + 125320
	goto ad
ae:
	cD = m.G26
	if a9 == cD {
		dp = m.Env.PyLong_AsDouble(m, X)
		a = m.M
		R = dp
		goto D
	}
	dq = Fn10465(m, X)
	a = m.M
	R = dq
	goto D
G:
	i = b1
	j = b2
	k = 0
	l = b3
	goto f
s:
	b1 = aN
	b2 = 0
	b3 = aO
	goto G
t:
	aN = aM
	aO = 0
	goto s
au:
	cM = m.G5
	cN = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[520])))
	if d == cM {
		goto H
	}
	cO = m.G5
	if D == cO {
		goto H
	}
	if D == d {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(aE) {
		goto av
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.F64_ge(I, base.F64_convert_i32_s(cP*(1-aE&3))) != 0 {
		goto b
	}
	g = 0
a:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if g == 0 {
		goto aw
	}
	E = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	bE = 294
	if E == 0 {
		aM = bE
		goto t
	}
	N = m.Env.PyNumber_TrueDivide(m, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ae = 0
	if N == ae {
		i = bE
		j = ae
		k = ae
		l = ae
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		u = N
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		u = N
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = N
	goto q
af:
	aA = m.G1
	Fn10282(m, aA+58916, 290, aA+2765)
	a = m.M
	Fn10427(m, Y, b+92, b+88, b+84)
	a = m.M
	z = 292
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[521])))
	f = Fn10268(m, cI)
	a = m.M
	if f != 0 {
		goto ax
	}
	B = z
	C = 0
	goto c
E:
	if x == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	d = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aa = 293
	if d != 0 {
		goto au
	}
	aM = aa
	goto t
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cK = m.G12
	if cJ == cK {
		goto ay
	}
	A = f
	bk = aZ
	bl = -2147483648
	ab = 0
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	bm = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	r = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[523])))
	if r == 0 {
		bu = z
		bv = A
		bw = ab
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
aA:
	J = m.Env.PyObject_Vectorcall(m, A, bk, bl, r)
	a = m.M
	Fn10248(m, ab)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	K = 0
	if J == K {
		B = z
		C = K
		goto c
	}
	aD = 0
	Fn10320(m, J, aD, aD, aD)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		B = z
		C = K
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		B = z
		C = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	B = z
	C = K
	goto c
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	A = aB
	bk = b + 56
	bl = 1
	ab = aC
	goto az
aD:
	ak = 0
	Fn10320(m, H, ak, ak, ak)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aN = ag
	aO = ak
	goto s
x:
	b1 = aK
	b2 = aL
	b3 = 0
	goto G
N:
	ad = 0
	if aF < ad {
		i = aa
		j = ad
		k = ad
		l = ad
		goto f
	}
	g = aF
	goto a
O:
	c1 = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	c2 = Fn10466(m, c1)
	a = m.M
	aF = c2
	goto N
b:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G10
	if bB != cY {
		goto aE
	}
	dr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(dr, ds) == 0 {
		goto aF
	}
	g = 1
	goto a
i:
	bA = 0
	if L < bA {
		aK = aa
		aL = bA
		goto x
	}
	if L != 0 {
		goto aG
	}
	g = 0
	goto a
H:
	cV = m.Env.PyObject_RichCompare(m, D, d, int32(1))
	a = m.M
	cW = Fn10466(m, cV)
	a = m.M
	L = cW
	goto i
av:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto aH
	}
	if base.F64_ge(I, float64(0)) != 0 {
		goto b
	}
	g = 0
	goto a
aH:
	bx = aE & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aI
	}
	if 1 < uint32(bx) {
		goto b
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		g = 0
		goto a
	}
aJ:
	e = m.Env.PyObject_RichCompare(m, D, d, int32(1))
	a = m.M
	if e == 0 {
		aM = aa
		goto t
	}
	cQ = m.G18
	if e == cQ {
		goto P
	}
	cR = m.G17
	if e == cR {
		goto P
	}
	cS = m.G5
	if e != cS {
		goto aK
	}
P:
	cT = m.G18
	ac = base.B2i32(e == cT)
aL:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		L = ac
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		L = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = ac
	goto i
aI:
	if bx == 0 {
		g = 0
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aJ
aK:
	cU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ac = cU
	goto aL
aG:
	cX = m.G5
	if d == cX {
		goto O
	}
	goto b
aF:
	g = 0
	goto a
aE:
	cZ = m.G26
	if bB != cZ {
		goto O
	}
	c0 = Fn10467(m, d, c)
	a = m.M
	aF = c0
	goto N
aw:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[521])))
	h = Fn10268(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		bI = 0
		P = 296
		n = bI
		o = bH
		p = bI
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G27
	if aG != c5 {
		goto aM
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		s = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
	s = c
Q:
	ag = 296
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[524])))
	F = m.Env.PyUnicode_Concat(m, di, s)
	a = m.M
	if F != 0 {
		goto aN
	}
	bK = 0
	i = ag
	j = bK
	k = s
	l = bK
	goto f
aM:
	c6 = m.G26
	if aG != c6 {
		goto aO
	}
	c7 = m.G26
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	af = c9
R:
	if af != 0 {
		s = af
		goto Q
	}
	aN = 296
	aO = 0
	goto s
aO:
	da = m.G10
	if aG == da {
		db = m.G10
		dc = *(*int32)(unsafe.Add(a, uint32(db)+44))
		dd = m.T0[dc].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		af = dd
		goto R
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[525])))
	dg = m.Env.PyObject_Format(m, c, df)
	a = m.M
	af = dg
	goto R
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G12
	if dj == dk {
		goto aP
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = -2147483648
	O = dl
	ai = aZ
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	dm = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[523])))
	if t == 0 {
		aK = ag
		aL = F
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bR + 1
aQ:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	H = m.Env.PyObject_Vectorcall(m, aj, ai, ah, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	Fn10248(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bW {
		goto V
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bX
	if bX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if H != 0 {
		goto aD
	}
	aK = ag
	aL = bY
	goto x
aP:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bO + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = 1
	aJ = b + 56
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		ah = aI
		O = G
		ai = aJ
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		ah = aI
		O = G
		ai = aJ
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ah = aI
	O = G
	ai = aJ
	goto y
}
func Fn11766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b7, d, b8, ai, aj, aG, ak, b9, ca, t, Q, cb, cc, cd, R int32
	var aH, c, ce, aI, cf, aJ, cg, S, ch, ci, cj, aK, aL, ck, T, aM int32
	var n, aN, cl, al, aO, cm, cn, aP, aQ, am, co, cp, an, aR, aS, u int32
	var cq, ao, aT, cr, cs, aU, ct, aV, cu, aW, cv, cw, U, H, cx, ap int32
	var aX, cy, cz, aY, b, aq, cA, aZ, cB, a0, cC, cD, f, cE, cF, cG int32
	var cH, a1, a2, a3, a4, a5, cI, a6, cJ, a7, cK, cL, C, a8, a9, cM int32
	var cN, V, cO, ba, cP, cQ, l, cR, bb, cS, bc, cT, cU, e, W, bd int32
	var be, bf, ar, cV, bg, bh, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, X, c7, Y, as, bi, k, bj, c8, c9, da, bk, at, bl, bm, g int32
	var db, au, bn, dc, dd, bo, bp, Z, bq, de, df, dg, br, dh, di, aa int32
	var h, dj, av, bs, dk, dl, bt, bu, ab, bv, dm, dn, bw, bx, by, bz int32
	var bA, do, bB, dp, bC, dq, dr, i, ds, dt, du, dv, bD, bE, bF, bG int32
	var dw, bH, dx, bI, dy, dz, ac, j, dA, aw, bJ, dB, dC, bK, bL, ad int32
	var bM, dD, dE, o, p, q, r, ae, ax, ay, az, aA, bN, bO, aB, bP int32
	var bQ, bR, bS, D, bT, bU, bV, I, J, K, L, N, bW, bX, v, w int32
	var x, y, bY, bZ, E, F, G, z, A, B, b0, b1, O, af, b2, aC int32
	var dF, aD, ag, aE, b3, s, ah, b4, b5, b6, P int32
	var dG int64
	_, _ = cd, cj
	aF = 0
	b7 = m.G0
	d = b7 - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aF
	b8 = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dG
	if l3 == aF {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto b
	}
	if ai == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 96723
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S + 125320
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, S+124861, d)
	a = m.M
b:
	b6 = m.G1
	Fn11546(m, b6+96693, 1190, b6+2541)
	a = m.M
	P = 0
e:
	m.G0 = d + 80
	return P
p:
	if T != 0 {
		goto N
	}
	aM = m.G1
	Fn11546(m, aM+96693, 1191, aM+2541)
	a = m.M
O:
	s = 0
f:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ah == 0 {
		P = s
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b4 {
		P = s
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5
	if b5 != 0 {
		P = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	P = s
	goto e
P:
	ck = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	T = ck
	goto p
Q:
	if t == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	ce = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[527])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aJ == 0 {
		goto P
	}
	cg = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	T = cg
	goto p
n:
	if l2 != 1 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = R
	c = R
	goto j
o:
	ak = 0
	b9 = m.G1
	ca = Fn11665(m, l3, l1+l2<<2, d+64, ak, d+60, l2, ai, b9+96723, ak)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ca < ak {
		goto Q
	}
	if l2 != 0 {
		c = t
		goto j
	}
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q + 96723
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Q + 125320
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, Q+124861, d+32)
	a = m.M
	goto b
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
S:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	goto o
q:
	if 1073741823 < aD {
		s = ag
		goto f
	}
	b3 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3
	if b3 != 0 {
		s = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	s = ag
	goto f
r:
	dF = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = dF
	ag = 0
	aE = aC
	goto q
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto T
	}
	aN = 0
	o = T
	p = aN
	q = aN
	r = 1191
a:
	ae = o
	ax = p
	ay = q
	az = 0
	aA = r
U:
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	aB = 0
	if ay == aB {
		v = aB
		w = ax
		x = az
		y = aA
		goto k
	}
	I = aB
	J = ax
	K = ay
	L = az
	N = aA
t:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		v = I
		w = J
		x = L
		y = N
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		v = I
		w = J
		x = L
		y = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = I
	w = J
	x = L
	y = N
k:
	if x == 0 {
		E = v
		F = w
		G = y
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		E = v
		F = w
		G = y
		goto g
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		E = v
		F = w
		G = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	E = v
	F = w
	G = y
g:
	if E == 0 {
		O = F
		af = G
		goto l
	}
	z = E
	A = F
	B = G
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		O = A
		af = B
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		O = A
		af = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	O = A
	af = B
l:
	b2 = m.G1
	Fn11546(m, b2+96693, af, b2+2541)
	a = m.M
	if O != 0 {
		aC = O
		goto r
	}
	goto O
u:
	bV = 0
	I = bV
	J = bV
	K = n
	L = bU
	N = 1191
	goto t
c:
	bT = m.G1
	Fn11546(m, bT+96693, D, bT+2541)
	a = m.M
	aC = b
	goto r
i:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if bR <= 1073741823 {
		goto V
	}
	s = b
	goto f
v:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
T:
	cl = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[527])))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		aP = al
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[527])))
	aP = cn
W:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
X:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = am
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	an = m.Env.PyObject_VectorcallMethod(m, cp, d+64, int32(-2147483647), am)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if an == 0 {
		bU = am
		goto u
	}
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u == 0 {
		o = an
		p = 0
		q = n
		r = 1191
		goto a
	}
	cq = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[529])))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		aU = ao
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[529])))
	aU = cs
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aU
	ct = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[530])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aW == 0 {
		goto Z
	}
	cv = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	U = cv
aa:
	if U == 0 {
		bU = u
		goto u
	}
	H = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto ab
	}
	ae = U
	ax = 0
	ay = n
	az = u
	aA = 1191
	goto U
Z:
	cw = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	U = cw
	goto aa
ab:
	cx = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[530])))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aX {
		aY = ap
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aX + 1
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[530])))
	aY = cz
ac:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aY
	b = m.Env.PyList_New(m, int32(3))
	a = m.M
	if b == 0 {
		I = H
		J = 0
		K = n
		L = u
		N = 1191
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	cA = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[530])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a0 == 0 {
		goto ad
	}
	cC = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	f = cC
ae:
	if f != 0 {
		goto af
	}
	D = 1193
	goto c
ad:
	cD = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	f = cD
	goto ae
af:
	cE = m.G18
	if f == cE {
		goto x
	}
	cF = m.G17
	if f == cF {
		goto x
	}
	cG = m.G5
	if f != cG {
		goto ag
	}
x:
	cH = m.G18
	a3 = base.B2i32(f == cH)
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if a3 != 0 {
		goto d
	}
	cI = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[531])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a7 == 0 {
		goto ai
	}
	cK = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	C = cK
aj:
	if C != 0 {
		goto ak
	}
	D = 1194
	goto c
ag:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ah
	}
	o = f
	p = b
	q = a1
	r = 1193
	goto a
d:
	do = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[532])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bC == 0 {
		goto al
	}
	dq = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	i = dq
am:
	if i != 0 {
		goto an
	}
	D = 1199
	goto c
ai:
	cL = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	C = cL
	goto aj
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if C == cM {
		goto ao
	}
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[531])))
	if V == 0 {
		goto ap
	}
	cP = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	l = cP
aq:
	if l != 0 {
		goto ar
	}
	D = 1195
	goto c
A:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto d
B:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto d
	}
	bA = g
	goto A
ao:
	dg = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[533])))
	if V == 0 {
		goto as
	}
	dh = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	aa = dh
at:
	if aa != 0 {
		goto au
	}
	D = 1197
	goto c
ap:
	cQ = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	l = cQ
	goto aq
ar:
	cR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[534])))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bc == 0 {
		goto av
	}
	cT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, bb)
	a = m.M
	e = cT
aw:
	W = 0
	bd = 1195
	if e == W {
		o = l
		p = b
		q = W
		r = bd
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G27
	if ar != cV {
		goto ax
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= 1073741823 {
		goto ay
	}
	k = e
m:
	bj = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = k
	da = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = Fn11728(m, d+64, 3, da+11, bk<<25>>31+int32(uint32(bk)>>2)&7)
	a = m.M
	if at == 0 {
		o = k
		p = b
		q = W
		r = bd
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g != 0 {
		goto az
	}
	z = at
	A = b
	B = 1195
	goto h
av:
	cU = m.Env.PyObject_GetAttr(m, l, bb)
	a = m.M
	e = cU
	goto aw
E:
	if 1073741823 < as {
		k = Y
		goto m
	}
	bi = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		k = Y
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = Y
	goto m
ax:
	cW = m.G26
	if ar != cW {
		goto aA
	}
	cX = m.G26
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = cZ
F:
	if X != 0 {
		goto aB
	}
	z = e
	A = b
	B = 1195
	goto h
ay:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	Y = e
	as = bh
	goto E
aA:
	c0 = m.G10
	if ar == c0 {
		c1 = m.G10
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = c3
		goto F
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[537])))
	c6 = m.Env.PyObject_Format(m, e, c5)
	a = m.M
	X = c6
	goto F
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	as = c7
	goto E
az:
	db = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[531])))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		bo = au
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[531])))
	bo = dd
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp <= Z {
		goto G
	}
	if Z <= bp>>1 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z + 1
	de = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(de+Z<<2))) = g
	goto B
G:
	df = m.Env.PyList_Append(m, b, g)
	a = m.M
	if df != -1 {
		goto B
	}
	o = g
	p = b
	q = W
	r = 1195
	goto a
as:
	di = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	aa = di
	goto at
au:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		o = aa
		p = b
		q = 0
		r = 1197
		goto a
	}
	dj = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[533])))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		bt = av
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[533])))
	bt = dl
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bu <= ab {
		goto H
	}
	if ab <= bu>>1 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dm+ab<<2))) = h
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx == 0 {
		bA = h
		goto A
	}
	goto d
H:
	dn = m.Env.PyList_Append(m, b, h)
	a = m.M
	if dn != -1 {
		goto aG
	}
	z = h
	A = b
	B = 1197
	goto h
al:
	dr = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	i = dr
	goto am
an:
	ds = m.G18
	if i == ds {
		goto I
	}
	dt = m.G17
	if i == dt {
		goto I
	}
	du = m.G5
	if i != du {
		goto aH
	}
I:
	dv = m.G18
	bE = base.B2i32(i == dv)
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if bE == 0 {
		goto i
	}
	dw = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[538])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bI == 0 {
		goto aJ
	}
	dy = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	ac = dy
aK:
	if ac != 0 {
		goto aL
	}
	D = 1200
	goto c
aH:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto aI
	}
	E = i
	F = b
	G = 1199
	goto g
aJ:
	dz = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	ac = dz
	goto aK
aL:
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		z = ac
		A = b
		B = 1200
		goto h
	}
	dA = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[538])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		bK = aw
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[538])))
	bK = dC
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL <= ad {
		goto K
	}
	if ad <= bL>>1 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dD+ad<<2))) = j
	goto v
K:
	dE = m.Env.PyList_Append(m, b, j)
	a = m.M
	if dE != -1 {
		goto v
	}
	o = j
	p = b
	q = 0
	r = 1200
	goto a
V:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	aD = bS
	ag = b
	aE = b
	goto q
}
