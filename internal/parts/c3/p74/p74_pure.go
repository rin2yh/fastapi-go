//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p73"
	"unsafe"
)

func Fn1440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, aW, cG, W, aX, as, aY, at, aZ, cH, cI, au, a0, av, a1 int32
	var X, cJ, cK, cL, cM, cN, a2, aw, ax, a3, cO, a4, a5, ay, F, G int32
	var cP, cQ, cR, cS, a6, u, H, cT, cU, a7, cV, a8, a9, v, cW, az int32
	var w, cX, ba, aA, bb, aB, bc, cY, aC, g, h, bd, cZ, c0, x, be int32
	var bf, c1, bg, Y, bh, bi, bj, bk, bl, bm, Z, c2, aa, c3, y, z int32
	var A, n, c4, bn, c5, c6, c7, c8, c9, aD, bo, aE, bp, da, bq, aF int32
	var br, db, dc, aG, dd, aH, bs, de, B, o, df, bt, dg, dh, di, dj int32
	var dk, aI, bu, aJ, bv, dl, bw, aK, bx, dm, dn, aL, aM, do, aN, dp int32
	var K, by, bz, dq, dr, ds, dt, du, bA, i, dv, bB, dw, bC, dx, dy int32
	var j, dz, aO, bD, bE, dA, dB, L, N, bF, bG, aP, aQ, bH, bI, p int32
	var ab, ac, C, bJ, O, bK, bL, bM, bN, dC, ad, dD, bO, bP, dE, bQ int32
	var aR, dF, aS, dG, P, bR, bS, dH, dI, dJ, dK, dL, bT, k, dM, bU int32
	var dN, bV, dO, dP, l, dQ, aT, bW, bX, dR, dS, Q, R, bY, bZ, aU int32
	var aV, b0, b1, D, q, ae, af, b2, S, b3, b4, b5, b6, dT, b7, b8 int32
	var b9, ag, dU, ca, cb, dV, cc, cd, ce, dW, e, f, c, r, d, s int32
	var cf, ah, cg, ch, ci, cj, ck, cl, ai, cm, cn, aj, co, cp, ak, cq int32
	var cr, cs, ct, cu, cv, dX, dY, I, J, al, am, an, cw, cx, E, t int32
	var ao, cy, cz, T, ap, dZ, d0, d1, aq, cA, cB, ar, cC, cD, cE, U int32
	var V int32
	var d2 int64
	_, _ = cL, d1
	cF = m.G0
	b = cF - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cG
	d2 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	if l3 == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto C
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto D
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 31339
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 18628
	cJ = m.G13
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, X+88888, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	cE = m.G1
	Fn1227(m, cE+31316, 535, cE+1069)
	a = m.M
	U = 0
	V = b
f:
	m.G0 = V + 96
	return U
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB
	if cB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 31339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 18628
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ap+88888, b+32)
	a = m.M
	goto d
V:
	T = F + 2
	goto c
W:
	T = F + 3
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cT = m.G5
	if H != cT {
		goto X
	}
	cU = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < a7 {
		goto Y
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = a7 + 1
Y:
	a8 = m.G5
	al = a8
	am = b
	an = a8
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		E = al
		t = am
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cx
	if cx != 0 {
		E = al
		t = am
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	E = al
	t = am
m:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if ao == 0 {
		U = E
		V = t
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cy {
		U = E
		V = t
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cz
	if cz != 0 {
		U = E
		V = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = E
	V = t
	goto f
E:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		ay = l2
		goto aa
	}
	aw = l2
	ax = b + 72 + l2<<2
	a3 = a2
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cO == 0 {
		T = aw
		goto c
	}
	a4 = aw + 1
	a5 = a3 + -1
	if a5 != 0 {
		aw = a4
		ax = ax + 4
		a3 = a5
		goto ab
	}
	ay = a4
aa:
	if uint32(l2+1) < 3 {
		goto g
	}
	F = ay
	G = b + 72 + ay<<2
ac:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if cP == 0 {
		T = F
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if cQ != 0 {
		goto ad
	}
	T = F + 1
	goto c
S:
	cM = m.G1
	cN = Fn1354(m, l3, aX, b+56, b+72, l2, W, cM+31339)
	a = m.M
	if cN < 0 {
		goto d
	}
	goto E
C:
	if l2 != 2 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a0 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a1 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto g
D:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aZ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	cH = m.G1
	cI = Fn1354(m, l3, aX, b+56, b+72, l2, W, cH+31339)
	a = m.M
	if cI < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
T:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto D
ad:
	cR = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if cR == 0 {
		goto V
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if cS == 0 {
		goto W
	}
	a6 = F + 4
	if a6 != 2 {
		F = a6
		G = G + 16
		goto ac
	}
	goto g
X:
	a9 = b + 60
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(v)+92))
	az = cW
ai:
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	if w == 0 {
		goto aj
	}
	cX = m.G5
	if w != cX {
		goto ak
	}
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if ba != 0 {
		az = ba
		goto ai
	}
	aA = 0
	aC = aA
	g = aA
	h = aA
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	x = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	c1 = m.G1
	if x == 0 {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aC
	if Y == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if h == 0 {
		I = x
		J = H
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		I = x
		J = H
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		I = x
		J = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	I = x
	J = H
h:
	if J == 0 {
		E = I
		t = b
		goto m
	}
	al = I
	am = b
	an = J
	goto Z
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bb + 1
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bc + 1
ap:
	cY = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	aC = w
	g = aB
	h = cY
	goto al
an:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	c2 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(v)+88))
	c3 = m.G38
	if aa != 0 {
		goto aq
	}
	e = 540
	f = c2 + 1069
a:
	c = 0
	r = e
	d = Z
	s = f
b:
	cf = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aC
	if ah == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto t
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto w
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	dX = m.G1
	Fn1227(m, dX+31316, r, s)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = 0
	J = dY
	goto h
aq:
	if x != 0 {
		goto ar
	}
	y = 540
as:
	if x != 0 {
		goto at
	}
	z = c1 + 1069
au:
	A = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c3)))
	if A == n {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if bn&67108864 == 0 {
		goto av
	}
	c5 = Fn1367(m, A, n)
	a = m.M
	aG = c5
G:
	if aG != 0 {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aH = dd
aw:
	if aH == 0 {
		e = y
		f = z
		goto a
	}
	bs = aH
ax:
	de = m.G13
	B = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	o = *(*int32)(unsafe.Add(a, uint32(de)))
	if B == o {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(df)+84))
	if bt&67108864 == 0 {
		goto ay
	}
	dg = Fn1367(m, B, o)
	a = m.M
	aL = dg
H:
	if aL == 0 {
		e = y
		f = z
		goto a
	}
x:
	aM = m.G1
	Fn1227(m, aM+31316, y, z)
	a = m.M
	Fn1364(m, v, b+84, b+88, b+92)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	dp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, do, aN, dp)
	a = m.M
	if K == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		i = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = by + 1
	i = K
I:
	dv = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[5])))
	dw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bC == 0 {
		goto aA
	}
	dx = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	j = dx
aB:
	dz = m.G1
	aO = 544
	if j != 0 {
		goto aC
	}
	c = 0
	r = aO
	d = i
	s = dz + 1069
	goto b
ar:
	y = 0
	goto as
at:
	z = 0
	goto au
J:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	dW = m.G1
	e = ce
	f = dW + 1069
	goto a
aD:
	ag = 0
	Fn1264(m, S, ag, ag)
	a = m.M
	dU = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if ca <= 1073741823 {
		goto aE
	}
	c = ag
	r = aT
	d = 0
	s = dU + 1069
	goto b
K:
	b9 = 0
	c = b9
	r = b7
	d = b9
	s = b8
	goto b
i:
	aR = m.G1
	Fn1227(m, aR+31316, y, z)
	a = m.M
	Fn1364(m, v, b+92, b+88, b+84)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if P == 0 {
		goto aF
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		k = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bR + 1
	k = P
L:
	dM = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[6])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bV == 0 {
		goto aG
	}
	dO = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, k, bU)
	a = m.M
	l = dO
aH:
	dQ = m.G1
	aT = 542
	if l != 0 {
		goto aI
	}
	c = k
	r = aT
	d = Z
	s = dQ + 1069
	goto b
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto j
	}
	if -1 < bn {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if c8&1073741824 == 0 {
		goto j
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if c9&64 == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if aD == 0 {
		goto aJ
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if bo < 1 {
		bs = aa
		goto ax
	}
	aE = aD + 16
	bp = bo
aK:
	da = *(*int32)(unsafe.Add(a, uint32(aE)))
	if da == n {
		goto i
	}
	bq = bp + -1
	if bq == 0 {
		aH = aa
		goto aw
	}
	aE = aE + 4
	bp = bq
	goto aK
j:
	dc = m.Env.PyErr_GivenExceptionMatches(m, A, n)
	a = m.M
	aG = dc
	goto G
aJ:
	aF = A
aL:
	if aF == 0 {
		goto aM
	}
	br = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if br == n {
		goto i
	}
	aF = br
	goto aL
aM:
	db = m.G18
	aG = base.B2i32(n == db)
	goto G
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if -1 < di {
		goto k
	}
	if -1 < bt {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if dj&1073741824 == 0 {
		goto k
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dk&64 == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aI == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bu < 1 {
		e = y
		f = z
		goto a
	}
	aJ = aI + 16
	bv = bu
aO:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == o {
		goto x
	}
	bw = bv + -1
	if bw == 0 {
		e = y
		f = z
		goto a
	}
	aJ = aJ + 4
	bv = bw
	goto aO
k:
	dn = m.Env.PyErr_GivenExceptionMatches(m, B, o)
	a = m.M
	aL = dn
	goto H
aN:
	aK = B
aP:
	if aK == 0 {
		goto aQ
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if bx != o {
		aK = bx
		goto aP
	}
	goto x
aQ:
	dm = m.G18
	aL = base.B2i32(o == dm)
	goto H
az:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto M
	}
	dq = m.G1
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bz, ds)
	a = m.M
	if dt != 0 {
		goto aR
	}
	e = 544
	f = dq + 1069
	goto a
M:
	du = m.G1
	bA = Fn1230(m, aN)
	a = m.M
	if bA != 0 {
		i = bA
		goto I
	}
	e = 544
	f = du + 1069
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	dy = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	j = dy
	goto aB
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dB = m.G28
	if dA == dB {
		goto aS
	}
	p = 0
	ab = -2147483648
	ac = a9
	C = j
y:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	O = Fn1223(m, C, ac, ab)
	a = m.M
	if p == bJ {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	dC = m.G1
	if O != 0 {
		goto aT
	}
	b7 = aO
	b8 = dC + 1069
	goto K
aS:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bF + 1
aU:
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bG + 1
aV:
	aP = 1
	aQ = b + 56
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		p = N
		ab = aP
		ac = aQ
		C = L
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		p = N
		ab = aP
		ac = aQ
		C = L
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = N
	ab = aP
	ac = aQ
	C = L
	goto y
aT:
	ad = 0
	Fn1264(m, O, ad, ad)
	a = m.M
	dD = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(bO <= 1073741823) {
		c = ad
		r = aO
		d = 0
		s = dD + 1069
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	dE = m.G1
	bQ = 544
	if bP == 0 {
		cd = O
		ce = bQ
		goto J
	}
	c = ad
	r = bQ
	d = 0
	s = dE + 1069
	goto b
aF:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto P
	}
	dH = m.G1
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bS, dJ)
	a = m.M
	if dK != 0 {
		goto aW
	}
	e = 542
	f = dH + 1069
	goto a
P:
	dL = m.G1
	bT = Fn1230(m, aS)
	a = m.M
	if bT != 0 {
		k = bT
		goto L
	}
	e = 542
	f = dL + 1069
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	dP = m.Env.PyObject_GetAttr(m, k, bU)
	a = m.M
	l = dP
	goto aH
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dS = m.G28
	if dR == dS {
		goto aX
	}
	D = l
	q = 0
	ae = a9
	af = -2147483648
A:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	S = Fn1223(m, D, ae, af)
	a = m.M
	if q == b2 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	dT = m.G1
	if S != 0 {
		goto aD
	}
	b7 = aT
	b8 = dT + 1069
	goto K
aX:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bY + 1
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ + 1
aZ:
	aU = 1
	aV = b + 56
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		D = Q
		q = R
		ae = aV
		af = aU
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		D = Q
		q = R
		ae = aV
		af = aU
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = Q
	q = R
	ae = aV
	af = aU
	goto A
aE:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	dV = m.G1
	cc = 542
	if cb == 0 {
		cd = S
		ce = cc
		goto J
	}
	c = ag
	r = cc
	d = 0
	s = dV + 1069
	goto b
}
func Fn2411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, aQ, cX, Y, aR, aA, aS, aB, aT, cY, cZ, aC, aU, aD, aV int32
	var Z, c0, c1, c2, c3, c4, aW, aE, aF, aX, c5, aY, aZ, aG, D, E int32
	var c6, c7, c8, c9, a0, da, a1, a2, c, db, a3, dc, dd, f, de, df int32
	var dg, dh, a4, a5, a6, a7, a8, a9, di, dj, G, ba, bb, bc, bd, dk int32
	var be, dl, bf, dm, dn, do, dp, bg, bh, bi, aa, dq, dr, ds, bj, d int32
	var dt, bk, du, bl, dv, dw, p, bm, u, bn, bo, dx, bp, dy, bq, dz int32
	var dA, q, aH, br, bs, bt, bu, bv, bw, aI, dB, bx, dC, by, dD, dE int32
	var n, dF, bz, dG, bA, dH, dI, v, bB, bC, i, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, dJ, dK, bM, bN, bO, bP, dL, aJ, ab, bQ, j, dM int32
	var bR, dN, bS, dO, dP, e, bT, bU, dQ, bV, dR, bW, dS, dT, w, dU int32
	var bX, dV, bY, dW, dX, F, bZ, dY, dZ, ac, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, g, x, d0, ce, d1, cf, d2, d3 int32
	var y, r, cg, ch, ci, d4, cj, d5, ck, d6, d7, cl, cm, cn, co, cp int32
	var aK, d8, d9, ea, H, cq, cr, cs, ct, cu, cv, aL, aM, aN, cw, ad int32
	var ae, af, ag, ah, cx, cy, cz, ai, I, aj, ak, al, am, an, cA, cB int32
	var J, K, L, N, O, P, cC, cD, Q, R, S, T, U, ao, ap, aq int32
	var ar, as, cE, cF, z, A, B, C, cG, cH, h, k, l, cI, eb, aO int32
	var at, aP, au, cJ, s, t, cK, cL, V, cM, o, av, cN, cO, aw, cP int32
	var cQ, W, ax, ec, ed, ee, ay, cR, cS, az, cT, cU, cV, X int32
	var ef int64
	_, _ = c2, ee
	cW = m.G0
	b = cW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	ef = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto r
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto s
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 18628
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, Z+88888, b)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	cV = m.G1
	Fn2215(m, cV+42994, 757, cV+741)
	a = m.M
	X = 0
g:
	m.G0 = b + 96
	return X
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cR {
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS
	if cS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 18628
	ec = m.G13
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ax+88888, b+32)
	a = m.M
	goto e
Y:
	W = D + 2
	goto b
Z:
	W = D + 3
	goto b
h:
	da = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[9])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if a3 == 0 {
		goto aa
	}
	dc = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	f = dc
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	if f != 0 {
		goto ac
	}
	V = 767
i:
	cM = m.G1
	Fn2215(m, cM+42994, V, cM+741)
	a = m.M
	o = 0
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		X = o
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		X = o
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		X = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	X = o
	goto g
t:
	aW = (2 - l2) & 3
	if aW == 0 {
		aG = l2
		goto ad
	}
	aE = l2
	aF = b + 56 + l2<<2
	aX = aW
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c5 == 0 {
		W = aE
		goto b
	}
	aY = aE + 1
	aZ = aX + -1
	if aZ != 0 {
		aE = aY
		aF = aF + 4
		aX = aZ
		goto ae
	}
	aG = aY
ad:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = aG
	E = b + 56 + aG<<2
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c6 == 0 {
		W = D
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if c7 != 0 {
		goto ag
	}
	W = D + 1
	goto b
V:
	c3 = m.G1
	c4 = Fn2322(m, l3, aR, b+64, b+56, l2, Y, c3+43508)
	a = m.M
	if c4 < 0 {
		goto e
	}
	goto t
r:
	if l2 != 2 {
		goto X
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aU + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	goto h
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	cY = m.G1
	cZ = Fn2322(m, l3, aR, b+64, b+56, l2, Y, cY+43508)
	a = m.M
	if cZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
W:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto s
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if c8 == 0 {
		goto Y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if c9 == 0 {
		goto Z
	}
	a0 = D + 4
	if a0 != 2 {
		D = a0
		E = E + 16
		goto af
	}
	goto h
aa:
	dd = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	f = dd
	goto ab
ac:
	de = m.G11
	if f == de {
		goto u
	}
	df = m.G12
	if f == df {
		goto u
	}
	dg = m.G5
	if f != dg {
		goto al
	}
u:
	dh = m.G11
	a5 = base.B2i32(f == dh)
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if a5 != 0 {
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
an:
	a9 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if G != 0 {
		goto ao
	}
	V = 768
	goto i
d:
	if t == 0 {
		o = s
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cK {
		o = s
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cL
	if cL != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = s
	goto c
y:
	if 1073741823 < aO {
		s = at
		t = au
		goto d
	}
	cJ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ
	if cJ != 0 {
		s = at
		t = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	s = at
	t = au
	goto d
a:
	cI = m.G1
	Fn2215(m, cI+42994, l, cI+741)
	a = m.M
	if h != 0 {
		goto ap
	}
	s = 0
	t = k
	goto d
j:
	if B == 0 {
		h = z
		k = A
		l = C
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		h = z
		k = A
		l = C
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		h = z
		k = A
		l = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = z
	k = A
	l = C
	goto a
z:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		z = ap
		A = aq
		B = ar
		C = as
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		z = ap
		A = aq
		B = ar
		C = as
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	z = ap
	A = aq
	B = ar
	C = as
	goto j
k:
	if Q == 0 {
		z = R
		A = S
		B = T
		C = U
		goto j
	}
	ao = Q
	ap = R
	aq = S
	ar = T
	as = U
	goto z
o:
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cC {
		Q = J
		R = L
		S = N
		T = O
		U = P
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cD
	if cD != 0 {
		Q = J
		R = L
		S = N
		T = O
		U = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = J
	R = L
	S = N
	T = O
	U = P
	goto k
p:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if aj == 0 {
		Q = ai
		R = ak
		S = al
		T = am
		U = an
		goto k
	}
	J = ai
	K = aj
	L = ak
	N = al
	O = am
	P = an
	goto o
B:
	ai = e
	I = e
	aj = 0
	ak = d
	al = j
	am = cy
	an = cz
	goto p
l:
	cx = 0
	ai = cx
	I = ad
	aj = cx
	ak = ae
	al = af
	am = ag
	an = ah
	goto p
C:
	if aL == 0 {
		goto aq
	}
	aN = 0
	ad = aL
	ae = aN
	af = aN
	ag = aN
	ah = aM
	goto l
al:
	a4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a4 {
		a5 = a4
		goto am
	}
	aL = f
	aM = 767
	goto C
w:
	bh = 772
	bi = m.Env.PyObject_Size(m, a2)
	a = m.M
	if bi == -1 {
		V = bh
		goto i
	}
	aa = m.Env.PyLong_FromSsize_t(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	if aa == 0 {
		V = bh
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dr = m.G26
	if dq == dr {
		d = aa
		goto ar
	}
	ds = Fn2412(m, b+92)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ds < 0 {
		goto as
	}
	d = bj
ar:
	dt = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[12])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bl == 0 {
		goto at
	}
	dv = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	p = dv
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	bm = 0
	if p != 0 {
		goto av
	}
	h = d
	k = bm
	l = 773
	goto a
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dk = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[9])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bf == 0 {
		goto aw
	}
	dm = m.G11
	dn = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, dm)
	a = m.M
	bg = dn
ax:
	if 0 <= bg {
		goto w
	}
	V = 769
	goto i
aw:
	do = m.G11
	dp = m.Env.PyObject_SetAttr(m, c, be, do)
	a = m.M
	bg = dp
	goto ax
as:
	aL = bj
	aM = 772
	goto C
at:
	dw = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	p = dw
	goto au
av:
	u = Fn2413(m, p, d, 0)
	a = m.M
	if u == 0 {
		ad = p
		ae = d
		af = bm
		ag = 0
		ah = 773
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	dx = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[13])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bq == 0 {
		goto ay
	}
	dz = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	q = dz
az:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q != 0 {
		goto aA
	}
	aH = 0
	J = aH
	K = u
	L = d
	N = aH
	O = aH
	P = 773
	goto o
ay:
	dA = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	q = dA
	goto az
aA:
	br = 0
	bs = Fn2384(m, u, q)
	a = m.M
	if br <= bs {
		goto aB
	}
	bD = q
	bE = u
	bF = br
	bG = 773
aC:
	bH = 0
	ai = bH
	I = bD
	aj = bE
	ak = d
	al = bF
	am = bH
	an = bG
	goto p
F:
	d0 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[12])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if cf == 0 {
		goto aD
	}
	d2 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	y = d2
aE:
	if y != 0 {
		goto aF
	}
	h = g
	k = x
	l = 786
	goto a
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dK = m.G26
	if dJ != dK {
		goto aH
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if bM <= 1073741823 {
		goto aI
	}
	j = i
q:
	dM = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[14])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bS == 0 {
		goto aJ
	}
	dO = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	e = dO
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	bT = 776
	if e == 0 {
		h = d
		k = j
		l = bT
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
aL:
	dQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[12])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bW == 0 {
		goto aM
	}
	dS = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	w = dS
aN:
	if w != 0 {
		goto aO
	}
	cy = 0
	cz = 778
	goto B
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	if bs == aI {
		g = d
		x = aI
		goto F
	}
	dB = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[13])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if by == 0 {
		goto aP
	}
	dD = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	n = dD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n != 0 {
		goto aR
	}
	h = d
	k = 0
	l = 775
	goto a
aP:
	dE = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	n = dE
	goto aQ
aR:
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[12])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto aS
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	v = dH
aT:
	bB = 775
	bC = 0
	if v != 0 {
		goto aU
	}
	ad = n
	ae = d
	af = bC
	ag = 0
	ah = bB
	goto l
aS:
	dI = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	v = dI
	goto aT
aU:
	i = Fn2414(m, n, v)
	a = m.M
	if i != 0 {
		goto aG
	}
	bD = n
	bE = v
	bF = bC
	bG = bB
	goto aC
K:
	if 1073741823 < aJ {
		j = ab
		goto q
	}
	bQ = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		j = ab
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = ab
	goto q
aH:
	bO = m.Env.PyNumber_Long(m, i)
	a = m.M
	if bO != 0 {
		goto aV
	}
	bP = 0
	ao = i
	ap = d
	aq = bP
	ar = bP
	as = 775
	goto z
aI:
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	aJ = bN
	ab = i
	goto K
aV:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = dL
	ab = bO
	goto K
aJ:
	dP = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	e = dP
	goto aK
aM:
	dT = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	w = dT
	goto aN
aO:
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[13])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto aW
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	F = dW
aX:
	if F != 0 {
		goto aY
	}
	cy = w
	cz = 779
	goto B
aW:
	dX = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	F = dX
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	bZ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483642), int32(0))
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto N
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	if ac == b8 {
		h = d
		k = j
		l = bT
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cb + 1
aZ:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	g = j
	x = j
	goto F
aD:
	d3 = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	y = d3
	goto aE
aF:
	r = Fn2413(m, y, g, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if r == 0 {
		cg = 0
		J = cg
		K = y
		L = g
		N = x
		O = cg
		P = 786
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	d4 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[12])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ck == 0 {
		goto a0
	}
	d6 = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, c, cj, r)
	a = m.M
	cl = d6
a1:
	cm = 0
	if cm <= cl {
		goto a2
	}
	ad = r
	ae = g
	af = x
	ag = cm
	ah = 786
	goto l
a0:
	d7 = m.Env.PyObject_SetAttr(m, c, cj, r)
	a = m.M
	cl = d7
	goto a1
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aK = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, ea, b+64, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if H == 0 {
		h = g
		k = x
		l = 787
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(cu <= 1073741823) {
		s = g
		t = x
		goto d
	}
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	aO = cv
	at = g
	aP = g
	au = x
	goto y
aq:
	cw = m.G1
	Fn2215(m, cw+42994, aM, cw+741)
	a = m.M
	o = 0
	goto c
ap:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = eb
	at = 0
	aP = h
	au = k
	goto y
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, b, au, cY, av, aw, a5, ax, a6, ay, a7, az, a8, cZ, a9, c0 int32
	var ba, c1, J, bb, aA, bc, c2, K, bd, aB, be, c3, bf, c4, bg, aC int32
	var c5, L, c6, c7, c8, N, bh, bi, q, O, bj, bk, P, bl, bm, bn int32
	var Q, bo, aD, aE, aF, aG, bp, c9, R, bq, aH, da, S, br, aI, db int32
	var bs, dc, bt, f, d, B, r, bu, bv, bw, aJ, dd, de, e, bx, by int32
	var s, df, bz, bA, bB, dg, dh, di, T, bC, bD, U, bE, bF, V, bG int32
	var bH, bI, t, dj, aK, i, dk, bJ, aL, bK, aM, bL, dl, j, k, l int32
	var dm, dn, aN, bM, do, dp, aO, u, v, W, aP, dq, dr, ds, X, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, c, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var dt, du, dv, dw, aQ, dx, dy, dz, dA, Y, b3, b4, b5, dB, dC, dD int32
	var dE, aR, dF, dG, dH, dI, aS, b6, b7, C, Z, aa, ab, h, b8, dJ int32
	var aT, dK, D, b9, ca, dL, dM, dN, cb, g, aU, E, dO, dP, aV, aW int32
	var cc, cd, ce, cf, F, cg, w, ch, x, ci, cj, ck, cl, cm, cn, aX int32
	var y, co, cp, cq, cr, cs, ct, cu, cv, cw, ac, ad, cx, cy, ae, af int32
	var cz, cA, n, cB, cC, aY, aZ, ag, ah, ai, aj, ak, cD, a0, a1, a2 int32
	var a3, a4, al, am, an, ao, ap, cE, cF, o, z, A, p, cG, cH, cI int32
	var cJ, cK, cL, aq, cM, cN, ar, cO, cP, as, cQ, cR, at, cS, cT, G int32
	var cU, dQ, dR int64
	var dS, cV, H, dT, cW, I float64
	_, _, _ = c8, df, di
	cX = m.G0
	b = cX - 112
	m.G0 = b
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	au = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	dQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	if l3 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto j
	}
	if av == 0 {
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
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 28732
	df = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto af
	}
	bz = s + 4318
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 1 {
		goto ah
	}
	bA = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	if l2 < 1 {
		goto aj
	}
	bB = s + 18628
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	dg = m.G13
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, s+88888, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bI = m.G1
	Fn2755(m, bI+28718, 511, bI+1948)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
d:
	if o == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		G = p
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cS {
		G = p
		goto c
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cT
	if cT != 0 {
		G = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	G = p
	goto c
G:
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		o = al
		z = am
		A = an
		p = ao
		goto d
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF
	if cF != 0 {
		o = al
		z = am
		A = an
		p = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	o = al
	z = am
	A = an
	p = ao
	goto d
H:
	if a4 == 0 {
		o = a0
		z = a1
		A = a2
		p = a3
		goto d
	}
	al = a0
	am = a1
	an = a2
	ao = a3
	ap = a4
	goto G
e:
	cD = m.G1
	Fn2755(m, cD+28718, ak, cD+1948)
	a = m.M
	a0 = ag
	a1 = ah
	a2 = ai
	a3 = 0
	a4 = aj
	goto H
al:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(t)+92))
	aK = dj
am:
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	if i == 0 {
		goto an
	}
	dk = m.G5
	if i != dk {
		goto ao
	}
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bJ != 0 {
		aK = bJ
		goto am
	}
	aL = 0
	j = aL
	k = aL
	l = aL
ap:
	dm = m.G5
	if B != dm {
		goto aq
	}
	dn = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[22])))
	bM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bM {
		c = aN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bM + 1
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[22])))
	c = dp
f:
	if k == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b1 = Fn2923(m, e, c)
	a = m.M
	if 0 <= b1 {
		goto ar
	}
	aY = c
	aZ = 530
I:
	ag = aY
	ah = d
	ai = f
	aj = e
	ak = aZ
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
as:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
at:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bw + 1
au:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	e = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483647), aJ)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if e != 0 {
		goto al
	}
	ag = aJ
	ah = d
	ai = f
	aj = 0
	ak = 525
	goto e
z:
	q = 0
	switch l2 + -1 {
	case 0:
		aD = q
		aE = q
		aF = q
		goto K
	case 1:
		bm = q
		bn = q
		goto L
	case 2:
		bk = q
		goto M
	case 3:
		goto av
	default:
		goto ae
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
A:
	cZ = m.G1
	a9 = 0
	c0 = Fn2840(m, l3, l1+l2<<2, b+64, b+96, l2, av, cZ+28732, a9)
	a = m.M
	if c0 < a9 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba != 0 {
		aA = ba
		goto aw
	}
	c1 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[24])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	aA = J
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc != 0 {
		aB = bc
		goto ay
	}
	c2 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[25])))
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aB = K
ay:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be != 0 {
		aC = be
		goto aA
	}
	c3 = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bf {
		goto aB
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bf + 1
aB:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aC = bg
aA:
	if l2 != 0 {
		f = aB
		d = aA
		B = aC
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c5 != 0 {
		f = aB
		d = aA
		B = aC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 28732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 89434
	c6 = m.G13
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, L+88888, b+32)
	a = m.M
	goto j
B:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	goto B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto C
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto D
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aE != 0 {
		aH = aE
		goto aH
	}
	c9 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[24])))
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bq + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	aH = R
aH:
	if aD != 0 {
		aI = aD
		goto aJ
	}
	da = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[25])))
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = br + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	aI = S
aJ:
	if aF != 0 {
		f = aI
		d = aH
		B = aF
		goto g
	}
	db = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bs {
		goto aL
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bs + 1
aL:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	f = aI
	d = aH
	B = bt
	goto g
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	aD = bm
	aE = Q
	aF = bn
	goto K
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	bm = P
	bn = bk
	goto L
av:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	bk = O
	goto M
af:
	bz = s + 5029
	goto ag
ah:
	bA = 1
	goto ai
aj:
	bB = s + 89434
	goto ak
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bL + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	k = aM
	l = dl
	goto ap
N:
	aY = c
	aZ = 531
	goto I
O:
	ag = c
	ah = d
	ai = f
	aj = Y
	ak = 532
	goto e
P:
	h = Fn2882(m, ab, C)
	a = m.M
	if h == 0 {
		goto h
	}
	b8 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[26])))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[27])))
	dK = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aT, dK)
	a = m.M
	if D == 0 {
		goto aR
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		g = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b9 + 1
	g = D
Q:
	aU = 0
	E = Fn2881(m, Z, aa, aU)
	a = m.M
	if E == aU {
		ac = g
		ad = aU
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dP = m.G28
	if dO == dP {
		goto aS
	}
	F = g
	cg = -2147483647
	w = 0
	ch = b + 68
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = Fn2741(m, F, ch, cg)
	a = m.M
	if w == 0 {
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if x == 0 {
		goto w
	}
	aX = 0
	y = Fn2881(m, h, x, aX)
	a = m.M
	if y == aX {
		ac = aX
		ad = x
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cq {
		goto U
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cs = 0
	ct = Fn2852(m, C, y, cs)
	a = m.M
	if ct != 0 {
		goto aU
	}
	ae = y
	af = cs
aV:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		n = af
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		n = af
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = af
x:
	if n == 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	ag = aa
	ah = C
	ai = ab
	aj = Z
	ak = 534
	goto e
V:
	if Y == 0 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = m.G27
	dC = m.G1
	if b5 != dB {
		goto aW
	}
	dT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	I = dT
i:
	dI = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), I))
	a = m.M
	aS = dI
aX:
	if aS == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	C = f
	Z = Y
	aa = aS
	ab = d
	goto P
a:
	dA = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), H))
	a = m.M
	Y = dA
	goto V
aY:
	Fn2851(m, t, k, j, l)
	a = m.M
	aY = 0
	aZ = 527
	goto I
aq:
	aO = 0
	u = Fn2882(m, B, d)
	a = m.M
	if u == aO {
		aP = aO
		goto Y
	}
	v = Fn2882(m, f, d)
	a = m.M
	if v == 0 {
		aP = aO
		goto Y
	}
	W = m.Env.PyNumber_TrueDivide(m, u, v)
	a = m.M
	if W != 0 {
		goto aZ
	}
	aP = v
Y:
	Fn2728(m, u)
	a = m.M
	Fn2728(m, aP)
	a = m.M
	dq = m.G51
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = Fn2857(m, t, dr)
	a = m.M
	if ds == 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+88))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = bN
	if X == bN {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
a0:
	Fn2851(m, t, k, j, l)
	a = m.M
	a0 = 0
	a1 = d
	a2 = f
	a3 = d
	a4 = e
	goto H
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto Z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		c = W
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		c = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = W
	goto f
ar:
	if b1 == 0 {
		C = d
		Z = e
		aa = c
		ab = f
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = m.G27
	du = m.G1
	if b2 == dt {
		dS = *(*float64)(unsafe.Add(a, uint32(e)+8))
		H = dS
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[25])))
	dw = m.G26
	if b2 != dw {
		goto a1
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aQ&1 != 0 {
		H = float64(0)
		goto a
	}
	if 15 < uint32(aQ) {
		goto a2
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = base.F64_convert_i32_s(dx * (1 - aQ&2))
	goto a
a1:
	dz = m.Env.PyNumber_Subtract(m, dv, e)
	a = m.M
	Y = dz
	goto V
a2:
	cV = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(cV, float64(-1)) != 0 {
		H = cV
		goto a
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		H = float64(-1)
		goto a
	}
	goto N
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[25])))
	dE = m.G26
	if b5 != dE {
		goto a3
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR&1 != 0 {
		I = float64(0)
		goto i
	}
	if 15 < uint32(aR) {
		goto a4
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = base.F64_convert_i32_s(dF * (1 - aR&2))
	goto i
a3:
	dH = m.Env.PyNumber_Subtract(m, dD, c)
	a = m.M
	aS = dH
	goto aX
a4:
	cW = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(cW, float64(-1)) != 0 {
		I = cW
		goto i
	}
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		I = float64(-1)
		goto i
	}
	goto O
u:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if ac == 0 {
		n = ad
		goto x
	}
	ae = ac
	af = ad
	goto aV
w:
	cw = 0
	ac = cw
	ad = cw
	goto u
aR:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, ca, dM)
	a = m.M
	if dN == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn2758(m, aT)
	a = m.M
	if cb == 0 {
		goto w
	}
	g = cb
	goto Q
aS:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cc {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cc + 1
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cd {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cd + 1
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	F = aV
	cg = 2
	w = aW
	ch = b + 64
	goto aT
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	al = aa
	am = C
	an = ab
	ao = ct
	ap = Z
	goto G
}
func Fn4845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aN, cC, Z, aO, ap, aP, aq, aQ, ar, cD, cE, as, aR, at int32
	var aS, aa, cF, cG, cH, au, cI, cJ, aT, av, aw, aU, cK, aV, aW, ax int32
	var r, s, cL, cM, cN, cO, aX, cP, aY, ab, t, cQ, aZ, cR, cS, k int32
	var a0, a1, a2, a3, a4, a5, a6, cT, a7, cU, a8, cV, cW, j, a9, cX int32
	var ay, cY, J, ba, bb, cZ, c0, c1, bc, g, c2, c3, az, aA, bd, be int32
	var bf, bg, K, bh, u, bi, c4, c5, bj, v, bk, bl, bm, bn, aB, c6 int32
	var l, bo, c7, c8, c, bp, bq, br, bs, bt, bu, bv, bw, bx, c9, by int32
	var da, bz, db, dc, f, w, ac, bA, dd, aC, de, L, bB, bC, df, dg int32
	var dh, bD, h, di, dj, aD, aE, bE, bF, bG, bH, bI, N, x, bJ, dk int32
	var dl, bK, y, bL, bM, bN, bO, ad, dm, n, bP, dn, do, d, bQ, bR int32
	var bS, bT, bU, bV, O, dp, bW, dq, dr, ds, aF, dt, du, bX, dv, dw int32
	var bY, dx, ae, aG, bZ, b0, b1, b2, P, dy, b3, aH, aI, aJ, dz, dA int32
	var aK, b4, dB, aL, dC, dD, b5, dE, dF, dG, dH, dI, dJ, dK, dL, b6 int32
	var dM, dN, b7, dO, dP, dQ, dR, dS, dT, b8, dU, dV, dW, dX, dY, dZ int32
	var b9, aM, d0, d1, z, ca, e, cb, cc, cd, ce, cf, A, B, C, D int32
	var Q, R, af, S, T, cg, ch, U, ci, cj, E, F, G, H, ck, ag int32
	var ah, ai, aj, cl, cm, o, p, q, cn, co, cp, cq, I, cr, i, ak int32
	var cs, ct, al, cu, cv, V, am, d2, d3, d4, an, cw, cx, ao, cy, cz int32
	var cA, W int32
	var d5 int64
	var d6, d7, X, Y float64
	_, _ = cH, d4
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	d5 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto h
	}
	if Z == 0 {
		goto w
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto x
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 18628
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, aa+88888, b)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	cA = m.G1
	Fn4649(m, cA+76204, 335, cA+1526)
	a = m.M
	W = 0
j:
	m.G0 = b + 80
	return W
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 18628
	d2 = m.G13
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, am+88888, b+32)
	a = m.M
	goto h
S:
	V = r + 2
	goto d
T:
	V = r + 3
	goto d
k:
	cP = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aZ == 0 {
		goto U
	}
	cR = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, t, aY)
	a = m.M
	k = cR
V:
	if k != 0 {
		goto W
	}
	I = 336
e:
	cr = m.G1
	Fn4649(m, cr+76204, I, cr+1526)
	a = m.M
	i = 0
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		W = i
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cu {
		W = i
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cv
	if cv != 0 {
		W = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = i
	goto j
y:
	aT = (2 - l2) & 3
	if aT == 0 {
		ax = l2
		goto X
	}
	av = l2
	aw = b + 56 + l2<<2
	aU = aT
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cK == 0 {
		V = av
		goto d
	}
	aV = av + 1
	aW = aU + -1
	if aW != 0 {
		av = aV
		aw = aw + 4
		aU = aW
		goto Y
	}
	ax = aV
X:
	if uint32(l2+1) < 3 {
		goto k
	}
	r = ax
	s = b + 56 + ax<<2
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if cL == 0 {
		V = r
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cM != 0 {
		goto aa
	}
	V = r + 1
	goto d
P:
	au = 0
	cI = m.G1
	cJ = Fn4767(m, l3, aO, b+64, au, b+56, l2, Z, cI+76573, au)
	a = m.M
	if cJ < au {
		goto h
	}
	goto y
w:
	if l2 != 2 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto k
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = 0
	cD = m.G1
	cE = Fn4767(m, l3, aO, b+64, ar, b+56, l2, Z, cD+76573, ar)
	a = m.M
	if cE < ar {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto y
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto x
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cN == 0 {
		goto S
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cO == 0 {
		goto T
	}
	aX = r + 4
	if aX != 2 {
		r = aX
		s = s + 16
		goto Z
	}
	goto k
U:
	cS = m.Env.PyObject_GetAttr(m, t, aY)
	a = m.M
	k = cS
	goto V
W:
	a0 = m.Env.PyObject_IsInstance(m, ab, k)
	a = m.M
	if a0 != -1 {
		goto af
	}
	a1 = 0
	A = a1
	B = k
	C = a1
	D = 336
g:
	Q = A
	R = 0
	af = B
	S = C
	T = D
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	U = 0
	if R == U {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = Q
	F = U
	G = S
	H = T
l:
	if E == 0 {
		o = F
		p = G
		q = H
		goto o
	}
	ag = E
	ah = F
	ai = G
	aj = H
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		o = ah
		p = ai
		q = aj
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		o = ah
		p = ai
		q = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	o = ah
	p = ai
	q = aj
o:
	if o == 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if p == 0 {
		I = q
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		I = q
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		I = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = q
	goto e
q:
	ck = 0
	ag = j
	ah = ck
	ai = ck
	aj = 338
	goto ah
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if a0 != 0 {
		goto ai
	}
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		i = a4
		goto f
	}
	a6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	i = a6
	goto f
ai:
	cT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a8 == 0 {
		goto aj
	}
	cV = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, t, a7)
	a = m.M
	j = cV
ak:
	if j != 0 {
		goto al
	}
	I = 338
	goto e
aj:
	cW = m.Env.PyObject_GetAttr(m, t, a7)
	a = m.M
	j = cW
	goto ak
al:
	a9 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[32])))
	ay = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[33])))
	cY = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ay, cY)
	a = m.M
	if J == 0 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		g = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ba + 1
	g = J
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c3 = m.G28
	if c2 == c3 {
		goto an
	}
	K = g
	bh = b + 68
	u = 0
	bi = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	bj = 0
	v = Fn4644(m, K, bh, bi, bj)
	a = m.M
	if u == bj {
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
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	c6 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[35])))
	if l == aB {
		bw = j
		bx = v
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aq:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[36])))
	c = m.Env.PyObject_Vectorcall(m, c8, b+68, int32(-2147483647), l)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if c != 0 {
		goto ar
	}
	bv = 0
	bw = bv
	bx = bv
ap:
	E = bw
	F = bx
	G = aB
	H = 338
	goto l
am:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto as
	}
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bb, c0)
	a = m.M
	if c1 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bc = Fn4652(m, ay)
	a = m.M
	if bc == 0 {
		goto q
	}
	g = bc
	goto B
an:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
au:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	K = az
	bh = b + 64
	u = aA
	bi = 2
	goto ao
ar:
	c9 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[31])))
	da = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bz == 0 {
		goto av
	}
	db = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ab, by)
	a = m.M
	f = db
aw:
	w = 338
	ac = 0
	if f == ac {
		cf = ac
		goto H
	}
	bA = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[32])))
	aC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[33])))
	de = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aC, de)
	a = m.M
	if L == 0 {
		goto ax
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		h = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bB + 1
	h = L
I:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = m.G28
	if di == dj {
		goto ay
	}
	bI = b + 68
	N = h
	x = 0
	bJ = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	bK = 0
	y = Fn4644(m, N, bI, bJ, bK)
	a = m.M
	if x == bK {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if y != 0 {
		goto aA
	}
	A = f
	B = c
	C = 0
	D = w
	goto g
av:
	dc = m.Env.PyObject_GetAttr(m, ab, by)
	a = m.M
	f = dc
	goto aw
H:
	A = 0
	B = c
	C = cf
	D = w
	goto g
ax:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aB
	}
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bC, dg)
	a = m.M
	if dh == 0 {
		A = f
		B = c
		C = ac
		D = w
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bD = Fn4652(m, aC)
	a = m.M
	if bD == 0 {
		A = f
		B = c
		C = ac
		D = w
		goto g
	}
	h = bD
	goto I
ay:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bF + 1
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bI = b + 64
	N = aD
	x = aE
	bJ = 2
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dm = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[35])))
	if n == ad {
		Q = f
		R = y
		af = c
		S = ad
		T = w
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bP + 1
aE:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[36])))
	d = m.Env.PyObject_Vectorcall(m, do, b+68, int32(-2147483647), n)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if d == 0 {
		cf = ad
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G27
	if O != dp {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = m.G27
	if bW != dq {
		goto aG
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	d7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dr = m.G11
	if base.F64_ne(d7, d6) != 0 {
		goto b
	}
	e = dr
a:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		i = e
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		i = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto f
t:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		e = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ca + 1
	e = z
	goto a
u:
	d1 = m.G12
	z = d1
	goto t
v:
	d0 = m.G11
	if aM == 0 {
		z = d0
		goto t
	}
	goto u
c:
	b9 = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if b9 != 0 {
		e = b9
		goto a
	}
	A = 0
	B = c
	C = d
	D = w
	goto g
aH:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = dY - dZ
	goto v
aI:
	dF = m.G10
	if O != dF {
		goto aJ
	}
	dG = m.G11
	if c == d {
		e = dG
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = m.G10
	if dH != dI {
		goto c
	}
	dJ = m.G12
	dK = m.G11
	dL = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if dL != 0 {
		goto aK
	}
	b6 = dJ
aL:
	e = b6
	goto a
b:
	dE = m.G12
	e = dE
	goto a
aF:
	dv = m.G26
	if O != dv {
		goto aI
	}
	dw = m.G11
	if c == d {
		e = dw
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G26
	if bY != dx {
		goto aM
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae != aG {
		goto aN
	}
	P = int32(uint32(ae) >> 3)
aO:
	dy = m.G11
	if P == 0 {
		z = dy
		goto t
	}
	if P == 1 {
		goto aH
	}
	b3 = P<<2 + 8
	aH = c + b3
	aI = P
	aJ = d + b3
aP:
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dz - dA
	if uint32(aI) < 2 {
		aM = aK
		goto v
	}
	b4 = -4
	if aK == 0 {
		aH = aH + b4
		aI = aI + -1
		aJ = aJ + b4
		goto aP
	}
	aM = aK
	goto v
aG:
	ds = m.G26
	if bW != ds {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aF) {
		goto aQ
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	du = m.G11
	if base.F64_ne(X, base.F64_convert_i32_s(dt*(1-aF&3))) != 0 {
		goto b
	}
	e = du
	goto a
aQ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(X)<<1) {
		goto b
	}
	bX = aF & 3
	if base.F64_ge(X, float64(0)) == 0 {
		goto aR
	}
	if 1 < uint32(bX) {
		goto b
	}
	if base.F64_lt(X, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aR:
	if bX == 0 {
		goto b
	}
	if base.F64_gt(X, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aM:
	dB = m.G27
	if bY != dB {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aL) {
		goto aS
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dD = m.G11
	if base.F64_ne(Y, base.F64_convert_i32_s(dC*(1-aL&3))) != 0 {
		goto b
	}
	e = dD
	goto a
aN:
	bZ = 3
	b0 = ae & bZ
	if b0 != aG&bZ {
		goto u
	}
	b1 = 3
	b2 = int32(uint32(ae) >> (uint(b1) % 32))
	if base.B2i32(b2-int32(uint32(aG)>>(uint(b1)%32)) != 0)&base.B2i32(b0 != 1) != 0 {
		goto u
	}
	P = b2
	goto aO
aS:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(Y)<<1) {
		goto b
	}
	b5 = aL & 3
	if base.F64_ge(Y, float64(0)) == 0 {
		goto aT
	}
	if 1 < uint32(b5) {
		goto b
	}
	if base.F64_lt(Y, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aT:
	if b5 == 0 {
		goto b
	}
	if base.F64_gt(Y, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aJ:
	dM = m.G32
	if O != dM {
		goto aU
	}
	dN = m.G11
	if c == d {
		e = dN
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = m.G32
	if b7 != dO {
		goto aV
	}
	dP = Fn4846(m, c, d)
	a = m.M
	e = dP
	goto a
aK:
	b6 = dK
	goto aL
aU:
	dS = m.G41
	if O != dS {
		goto c
	}
	dT = m.G11
	if c == d {
		e = dT
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = m.G41
	if b8 != dU {
		goto aW
	}
	dV = Fn4848(m, c, d)
	a = m.M
	e = dV
	goto a
aV:
	dQ = m.G41
	if b7 != dQ {
		goto c
	}
	dR = Fn4847(m, c, d)
	a = m.M
	e = dR
	goto a
aW:
	dW = m.G32
	if b8 != dW {
		goto c
	}
	dX = Fn4849(m, c, d)
	a = m.M
	e = dX
	goto a
}
func Fn7646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, cO, b, aD, cP, ac, cQ, w, aE, cR, aF, aG, cS, cT, cU, ad int32
	var cV, x, ae, aH, cW, cX, aI, cY, af, cZ, y, aJ, aK, c0, c1, c2 int32
	var aL, e, c3, aM, c4, aN, c5, c6, h, N, aO, c7, c8, ag, ah, aP int32
	var aQ, aR, aS, r, z, aT, aU, aV, O, aW, aX, aY, aZ, a0, a1, a2 int32
	var c9, ai, da, A, a3, db, a4, a5, dc, dd, de, aj, df, B, ak, a6 int32
	var dg, dh, a7, di, al, dj, C, a8, a9, dk, dl, dm, dn, ba, do, am int32
	var bb, i, dp, dq, an, ao, bc, bd, be, bf, D, s, bg, bh, bi, q int32
	var bj, bk, bl, bm, dr, bn, ds, dt, du, bo, bp, bq, dv, ap, dw, E int32
	var br, bs, dx, dy, dz, bt, aq, ar, bu, bv, f, dA, bw, dB, bx, dC int32
	var dD, j, P, by, dE, dF, as, at, bz, bA, bB, bC, t, F, bD, bE int32
	var bF, Q, bG, bH, bI, bJ, bK, bL, au, bM, dG, g, d, bN, k, av int32
	var dH, bO, bP, aw, bQ, G, bR, ax, bS, l, n, ay, bT, dI, az, dJ int32
	var H, bU, bV, dK, dL, dM, bW, o, dN, bX, dO, bY, dP, dQ, p, bZ int32
	var b0, dR, dS, aA, aB, b1, b2, b3, b4, u, I, b5, b6, b7, R, b8 int32
	var b9, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, cj, ck, v, T, U int32
	var dT, dU, V, cl, cm, cn, co, cp, cq, J, cr, W, cs, ct, cu, cv int32
	var cw, cx, X, cy, cz, cA, Y, cB, cC, cD, Z, cE, cF, cG, aa, cH int32
	var cI, cJ, dV, aC, dW, K, cK, cL, dX, dY, dZ, cM, c, cN, ab int32
	_ = dU
	L = 0
	cO = m.G0
	b = cO - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aD = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[38])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if w == L {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE < 1073741824 {
		goto ad
	}
	cR = m.G5
	if w == cR {
		goto e
	}
d:
	cJ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[37])))
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[38])))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aC, dW)
	a = m.M
	if K == 0 {
		goto ae
	}
	cK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cK {
		ab = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cK + 1
	ab = K
f:
	m.G0 = b + 32
	return ab
a:
	cN = m.G1
	Fn7499(m, cN+17141, c, cN+2191)
	a = m.M
	ab = 0
	goto f
e:
	aI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[37])))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[39])))
	cZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cY, af, cZ)
	a = m.M
	if y == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		e = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	e = y
z:
	c3 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[40])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aN == 0 {
		goto ag
	}
	c5 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	h = c5
ah:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto A
	}
	aO = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = m.G28
	if c7 == c8 {
		goto aj
	}
	r = 0
	z = h
	aT = b + 16
	aU = -2147483648
ak:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = Fn7493(m, z, aT, aU)
	a = m.M
	if r == aV {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if O != 0 {
		goto al
	}
	c = 234
	goto a
C:
	if 1073741823 < ae {
		goto D
	}
	aH = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cW = m.G5
	if x != cW {
		goto d
	}
	goto e
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto E
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aG, cT)
	a = m.M
	if cU != 0 {
		goto am
	}
	c = 233
	goto a
ad:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	x = w
	ae = aF
	goto C
E:
	ad = Fn7512(m, ac)
	a = m.M
	if ad != 0 {
		goto an
	}
	c = 233
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ad
	ae = cV
	goto C
D:
	cX = m.G5
	if x != cX {
		goto d
	}
	goto e
af:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto F
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aK, c1)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	c = 234
	goto a
F:
	aL = Fn7512(m, af)
	a = m.M
	if aL != 0 {
		e = aL
		goto z
	}
	c = 234
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	c6 = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	h = c6
	goto ah
b:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+92))
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	if k == av {
		goto ap
	}
	dH = m.G5
	if k != dH {
		goto aq
	}
ap:
	if k == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bS = 0
	l = bS
	n = bS
	ay = av
ar:
	Fn7500(m, d, b+28, b+24, b+20)
	a = m.M
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[37])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[39])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if H == 0 {
		goto as
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		o = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
	o = H
G:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[41])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto at
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	p = dP
au:
	if p == 0 {
		J = o
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G28
	if dR == dS {
		goto av
	}
	u = 0
	I = p
	b5 = b + 16
	b6 = -2147483648
aw:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	R = Fn7493(m, I, b5, b6)
	a = m.M
	if u == b7 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if R == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+92))
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	if S == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dT == v {
		goto L
	}
	dU = m.Env.PyException_SetTraceback(m, U, v)
	a = m.M
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = U
	if V == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if v == 0 {
		c = g
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		c = g
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = g
	goto a
M:
	dG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 236
	d = dG
	goto b
p:
	dA = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[41])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bx == 0 {
		goto ax
	}
	dC = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, f, bw)
	a = m.M
	j = dC
ay:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto az
	}
	if 1073741823 < P {
		goto N
	}
	by = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dF = m.G28
	if dE == dF {
		goto aA
	}
	t = 0
	F = j
	bD = b + 16
	bE = -2147483648
aB:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Q = Fn7493(m, F, bD, bE)
	a = m.M
	if t == bF {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if Q != 0 {
		goto aC
	}
	c = 239
	goto a
aD:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ar = 237
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		g = ar
		d = aq
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		g = ar
		d = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = ar
	d = aq
	goto b
c:
	bq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[37])))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[39])))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ap, dw)
	a = m.M
	if E == 0 {
		goto aE
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	f = E
	goto p
r:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = m.G28
	if dp == dq {
		goto aF
	}
	D = i
	s = 0
	bg = b + 16
	bh = -2147483648
aG:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	q = Fn7493(m, D, bg, bh)
	a = m.M
	if s == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if q != 0 {
		goto aH
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = dr
	goto b
ai:
	am = 234
	if 1073741823 < N {
		c = am
		goto a
	}
	bb = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = am
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
aJ:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	r = ah
	z = ag
	aT = b + 12
	aU = 1
	goto ak
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	a2 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[37])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[38])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ai, da)
	a = m.M
	if A == 0 {
		goto aK
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a3 < 1073741824 {
		goto aL
	}
	db = m.G5
	if A != db {
		goto c
	}
S:
	a7 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[37])))
	al = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[42])))
	dj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, di, al, dj)
	a = m.M
	if C == 0 {
		goto aM
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		i = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
	i = C
	goto r
T:
	if 1073741823 < ak {
		goto U
	}
	a6 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dg = m.G5
	if B == dg {
		goto S
	}
	goto c
aK:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aN
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aj = Fn7512(m, ai)
	a = m.M
	if aj == 0 {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = aj
	ak = df
	goto T
aL:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	B = A
	ak = a4
	goto T
U:
	dh = m.G5
	if B != dh {
		goto c
	}
	goto S
aM:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto V
	}
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, a9, dl)
	a = m.M
	if dm != 0 {
		goto aO
	}
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = dn
	goto b
V:
	ba = Fn7512(m, al)
	a = m.M
	if ba != 0 {
		i = ba
		goto r
	}
	do = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = do
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aF:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
aQ:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto W
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	D = an
	s = ao
	bg = b + 12
	bh = 1
	goto aG
aH:
	bn = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[37])))
	dt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[38])))
	du = m.Env.PyDict_SetItem(m, ds, dt, q)
	a = m.M
	if du < 0 {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
aE:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto X
	}
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bs, dy)
	a = m.M
	if dz != 0 {
		goto aR
	}
	c = 239
	goto a
X:
	bt = Fn7512(m, ap)
	a = m.M
	if bt != 0 {
		f = bt
		goto p
	}
	c = 239
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ax:
	dD = m.Env.PyObject_GetAttr(m, f, bw)
	a = m.M
	j = dD
	goto ay
az:
	au = 239
	if 1073741823 < P {
		c = au
		goto a
	}
	bM = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = au
	goto a
aA:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bz + 1
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
aT:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto Y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	t = at
	F = as
	bD = b + 12
	bE = 1
	goto aB
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aU:
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if G != 0 {
		goto aV
	}
	ax = 0
Z:
	l = ax
	n = aw
	ay = k
	goto ar
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		ax = G
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	ax = G
	goto Z
H:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	W = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ay
	if W == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cA
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == cA {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		goto x
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cC
	if cC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == cD {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	aa = 239
	if J == cG {
		c = aa
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		c = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = aa
	goto a
j:
	J = 0
	goto H
as:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn7512(m, az)
	a = m.M
	if bW == 0 {
		goto j
	}
	o = bW
	goto G
at:
	dQ = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	p = dQ
	goto au
av:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	u = aB
	I = aA
	b5 = b + 12
	b6 = 1
	goto aw
ae:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ab
	}
	dX = m.G15
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, cL, dY)
	a = m.M
	if dZ != 0 {
		goto aZ
	}
	c = 240
	goto a
ab:
	cM = Fn7512(m, aC)
	a = m.M
	if cM != 0 {
		ab = cM
		goto f
	}
	c = 240
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
}
func Fn7661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, cO, b, aD, cP, ac, cQ, w, aE, cR, aF, aG, cS, cT, cU, ad int32
	var cV, x, ae, aH, cW, cX, aI, cY, af, cZ, y, aJ, aK, c0, c1, c2 int32
	var aL, e, c3, aM, c4, aN, c5, c6, h, N, aO, c7, c8, ag, ah, aP int32
	var aQ, aR, aS, r, z, aT, aU, aV, O, aW, aX, aY, aZ, a0, a1, a2 int32
	var c9, ai, da, A, a3, db, a4, a5, dc, dd, de, aj, df, B, ak, a6 int32
	var dg, dh, a7, di, al, dj, C, a8, a9, dk, dl, dm, dn, ba, do, am int32
	var bb, i, dp, dq, an, ao, bc, bd, be, bf, D, s, bg, bh, bi, q int32
	var bj, bk, bl, bm, dr, bn, ds, dt, du, bo, bp, bq, dv, ap, dw, E int32
	var br, bs, dx, dy, dz, bt, aq, ar, bu, bv, f, dA, bw, dB, bx, dC int32
	var dD, j, P, by, dE, dF, as, at, bz, bA, bB, bC, t, F, bD, bE int32
	var bF, Q, bG, bH, bI, bJ, bK, bL, au, bM, dG, g, d, bN, k, av int32
	var dH, bO, bP, aw, bQ, G, bR, ax, bS, l, n, ay, bT, dI, az, dJ int32
	var H, bU, bV, dK, dL, dM, bW, o, dN, bX, dO, bY, dP, dQ, p, bZ int32
	var b0, dR, dS, aA, aB, b1, b2, b3, b4, u, I, b5, b6, b7, R, b8 int32
	var b9, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, cj, ck, v, T, U int32
	var dT, dU, V, cl, cm, cn, co, cp, cq, J, cr, W, cs, ct, cu, cv int32
	var cw, cx, X, cy, cz, cA, Y, cB, cC, cD, Z, cE, cF, cG, aa, cH int32
	var cI, cJ, dV, aC, dW, K, cK, cL, dX, dY, dZ, cM, c, cN, ab int32
	_ = dU
	L = 0
	cO = m.G0
	b = cO - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aD = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[43])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if w == L {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE < 1073741824 {
		goto ad
	}
	cR = m.G5
	if w == cR {
		goto e
	}
d:
	cJ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[37])))
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[43])))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aC, dW)
	a = m.M
	if K == 0 {
		goto ae
	}
	cK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cK {
		ab = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cK + 1
	ab = K
f:
	m.G0 = b + 32
	return ab
a:
	cN = m.G1
	Fn7499(m, cN+26075, c, cN+2191)
	a = m.M
	ab = 0
	goto f
e:
	aI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[37])))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[39])))
	cZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cY, af, cZ)
	a = m.M
	if y == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		e = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	e = y
z:
	c3 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[40])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aN == 0 {
		goto ag
	}
	c5 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	h = c5
ah:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto A
	}
	aO = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = m.G28
	if c7 == c8 {
		goto aj
	}
	r = 0
	z = h
	aT = b + 16
	aU = -2147483648
ak:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = Fn7493(m, z, aT, aU)
	a = m.M
	if r == aV {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if O != 0 {
		goto al
	}
	c = 356
	goto a
C:
	if 1073741823 < ae {
		goto D
	}
	aH = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cW = m.G5
	if x != cW {
		goto d
	}
	goto e
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto E
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aG, cT)
	a = m.M
	if cU != 0 {
		goto am
	}
	c = 355
	goto a
ad:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	x = w
	ae = aF
	goto C
E:
	ad = Fn7512(m, ac)
	a = m.M
	if ad != 0 {
		goto an
	}
	c = 355
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ad
	ae = cV
	goto C
D:
	cX = m.G5
	if x != cX {
		goto d
	}
	goto e
af:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto F
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aK, c1)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	c = 356
	goto a
F:
	aL = Fn7512(m, af)
	a = m.M
	if aL != 0 {
		e = aL
		goto z
	}
	c = 356
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	c6 = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	h = c6
	goto ah
b:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+92))
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	if k == av {
		goto ap
	}
	dH = m.G5
	if k != dH {
		goto aq
	}
ap:
	if k == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bS = 0
	l = bS
	n = bS
	ay = av
ar:
	Fn7500(m, d, b+28, b+24, b+20)
	a = m.M
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[37])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[39])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if H == 0 {
		goto as
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		o = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
	o = H
G:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[41])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto at
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	p = dP
au:
	if p == 0 {
		J = o
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G28
	if dR == dS {
		goto av
	}
	u = 0
	I = p
	b5 = b + 16
	b6 = -2147483648
aw:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	R = Fn7493(m, I, b5, b6)
	a = m.M
	if u == b7 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if R == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+92))
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	if S == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dT == v {
		goto L
	}
	dU = m.Env.PyException_SetTraceback(m, U, v)
	a = m.M
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = U
	if V == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if v == 0 {
		c = g
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		c = g
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = g
	goto a
M:
	dG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 358
	d = dG
	goto b
p:
	dA = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[41])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bx == 0 {
		goto ax
	}
	dC = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, f, bw)
	a = m.M
	j = dC
ay:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto az
	}
	if 1073741823 < P {
		goto N
	}
	by = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dF = m.G28
	if dE == dF {
		goto aA
	}
	t = 0
	F = j
	bD = b + 16
	bE = -2147483648
aB:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Q = Fn7493(m, F, bD, bE)
	a = m.M
	if t == bF {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if Q != 0 {
		goto aC
	}
	c = 361
	goto a
aD:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ar = 359
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		g = ar
		d = aq
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		g = ar
		d = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = ar
	d = aq
	goto b
c:
	bq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[37])))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[39])))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ap, dw)
	a = m.M
	if E == 0 {
		goto aE
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	f = E
	goto p
r:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = m.G28
	if dp == dq {
		goto aF
	}
	D = i
	s = 0
	bg = b + 16
	bh = -2147483648
aG:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	q = Fn7493(m, D, bg, bh)
	a = m.M
	if s == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if q != 0 {
		goto aH
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = dr
	goto b
ai:
	am = 356
	if 1073741823 < N {
		c = am
		goto a
	}
	bb = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = am
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
aJ:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	r = ah
	z = ag
	aT = b + 12
	aU = 1
	goto ak
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	a2 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[37])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ai, da)
	a = m.M
	if A == 0 {
		goto aK
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a3 < 1073741824 {
		goto aL
	}
	db = m.G5
	if A != db {
		goto c
	}
S:
	a7 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[37])))
	al = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[44])))
	dj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, di, al, dj)
	a = m.M
	if C == 0 {
		goto aM
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		i = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
	i = C
	goto r
T:
	if 1073741823 < ak {
		goto U
	}
	a6 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dg = m.G5
	if B == dg {
		goto S
	}
	goto c
aK:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aN
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aj = Fn7512(m, ai)
	a = m.M
	if aj == 0 {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = aj
	ak = df
	goto T
aL:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	B = A
	ak = a4
	goto T
U:
	dh = m.G5
	if B != dh {
		goto c
	}
	goto S
aM:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto V
	}
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, a9, dl)
	a = m.M
	if dm != 0 {
		goto aO
	}
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = dn
	goto b
V:
	ba = Fn7512(m, al)
	a = m.M
	if ba != 0 {
		i = ba
		goto r
	}
	do = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = do
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aF:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
aQ:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto W
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	D = an
	s = ao
	bg = b + 12
	bh = 1
	goto aG
aH:
	bn = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[37])))
	dt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[43])))
	du = m.Env.PyDict_SetItem(m, ds, dt, q)
	a = m.M
	if du < 0 {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
aE:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto X
	}
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bs, dy)
	a = m.M
	if dz != 0 {
		goto aR
	}
	c = 361
	goto a
X:
	bt = Fn7512(m, ap)
	a = m.M
	if bt != 0 {
		f = bt
		goto p
	}
	c = 361
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ax:
	dD = m.Env.PyObject_GetAttr(m, f, bw)
	a = m.M
	j = dD
	goto ay
az:
	au = 361
	if 1073741823 < P {
		c = au
		goto a
	}
	bM = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = au
	goto a
aA:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bz + 1
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
aT:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto Y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	t = at
	F = as
	bD = b + 12
	bE = 1
	goto aB
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aU:
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if G != 0 {
		goto aV
	}
	ax = 0
Z:
	l = ax
	n = aw
	ay = k
	goto ar
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		ax = G
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	ax = G
	goto Z
H:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	W = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ay
	if W == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cA
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == cA {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		goto x
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cC
	if cC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == cD {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	aa = 361
	if J == cG {
		c = aa
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		c = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = aa
	goto a
j:
	J = 0
	goto H
as:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn7512(m, az)
	a = m.M
	if bW == 0 {
		goto j
	}
	o = bW
	goto G
at:
	dQ = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	p = dQ
	goto au
av:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	u = aB
	I = aA
	b5 = b + 12
	b6 = 1
	goto aw
ae:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ab
	}
	dX = m.G15
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, cL, dY)
	a = m.M
	if dZ != 0 {
		goto aZ
	}
	c = 362
	goto a
ab:
	cM = Fn7512(m, aC)
	a = m.M
	if cM != 0 {
		ab = cM
		goto f
	}
	c = 362
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
}
func Fn8112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cg, b, ch, aq, ar, aR, as, ci, cj, B, R, ck, cl, cm, S int32
	var aS, d, cn, aT, co, aU, cp, T, cq, cr, cs, aV, aW, ct, e, cu int32
	var aX, cv, aY, cw, cx, w, aZ, a0, cy, cz, cA, cB, a1, a2, a3, a4 int32
	var a5, cC, U, cD, V, cE, cF, g, E, at, cG, a6, a7, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, W, cS, au, X, a8, n, cT, a9 int32
	var cU, ba, cV, cW, h, J, av, cX, bb, bc, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, Y, Z, c9, aa, aw, bd, x, da, db, ax, F int32
	var dc, dd, A, be, bf, bg, ab, de, df, dg, dh, bh, ac, di, dj, dk int32
	var bi, ay, az, aA, bj, ad, bk, bl, bm, bn, bo, bp, dl, dm, i, C int32
	var aB, dn, bq, br, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, ae int32
	var dz, aC, af, bs, c, dA, bt, dB, bu, dC, dD, j, aD, dE, bv, bw int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, ag, dQ, ah, aE, bx int32
	var f, dR, dS, ai, G, aF, dT, dU, y, aG, by, bz, dV, bA, dW, bB int32
	var dX, dY, k, aH, dZ, bC, bD, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, aj, bE, eb, ak, aI, bF, o, ec, bG, ed, bH, ee, ef, l int32
	var bI, aJ, eg, bJ, bK, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var al, es, am, aK, bL, z, H, et, eu, ev, ew, ex, ey, bM, ez, eA int32
	var eB, eC, eD, bN, K, L, N, O, bO, bP, bQ, an, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, aL, b3, b4, b5, b6, b7, aM, aN int32
	var aO, ao, aP, b8, b9, P, p, q, r, s, t, u, v, ca, I, cb int32
	var cc, D, ap, cd, ce, cf, Q int32
	var eE int64
	_, _ = cm, cs
	aQ = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	ch = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	if l3 == aQ {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 89434
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, T+88888, b)
	a = m.M
b:
	cf = m.G1
	Fn7925(m, cf+73719, 707, cf+2114)
	a = m.M
	Q = 0
c:
	m.G0 = b + 112
	return Q
r:
	if e == 0 {
		goto U
	}
	cu = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[47])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aY == 0 {
		goto V
	}
	cw = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, aX)
	a = m.M
	w = cw
W:
	aZ = 709
	a0 = 0
	if w == a0 {
		aP = aZ
		goto d
	}
	cy = m.G11
	if w == cy {
		goto s
	}
	cz = m.G12
	if w == cz {
		goto s
	}
	cA = m.G5
	if w != cA {
		goto X
	}
s:
	cB = m.G11
	a3 = base.B2i32(w == cB)
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	cC = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[48])))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a3 == 0 {
		goto Z
	}
	if V == 0 {
		goto aa
	}
	cE = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	g = cE
ab:
	E = 710
	if g == 0 {
		aP = E
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cG = m.G10
	if at != cG {
		goto ac
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 <= 1073741823 {
		goto ad
	}
	n = g
e:
	cT = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[49])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if ba == 0 {
		goto ae
	}
	cV = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, e, a9)
	a = m.M
	h = cV
af:
	if h != 0 {
		goto ag
	}
	J = 0
	p = J
	q = J
	r = J
	s = n
	t = E
	u = J
	v = J
a:
	Fn7909(m, q)
	a = m.M
	Fn7909(m, s)
	a = m.M
	Fn7909(m, r)
	a = m.M
	Fn7909(m, u)
	a = m.M
	Fn7909(m, v)
	a = m.M
	Fn7909(m, p)
	a = m.M
	ca = m.G1
	Fn7925(m, ca+73719, t, ca+2114)
	a = m.M
	I = a0
f:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		D = I
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		D = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = I
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		Q = D
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cd {
		Q = D
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce
	if ce != 0 {
		Q = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Q = D
	goto c
ah:
	ct = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	e = ct
	goto r
ai:
	if B == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
h:
	cn = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[46])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aU == 0 {
		goto ah
	}
	cp = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	e = cp
	goto r
p:
	if l2 != 1 {
		goto T
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	d = S
	goto h
q:
	as = 0
	ci = m.G1
	cj = Fn8017(m, l3, l1+l2<<2, b+64, as, b+60, l2, aq, ci+74669, as)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cj < as {
		goto ai
	}
	if l2 != 0 {
		d = B
		goto h
	}
	if B != 0 {
		d = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 89434
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, R+88888, b+32)
	a = m.M
	goto b
S:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto q
u:
	P = 0
	p = P
	q = P
	r = P
	s = P
	t = b8
	u = b9
	v = P
	goto a
d:
	b8 = aP
	b9 = 0
	goto u
i:
	ao = 0
	p = ao
	q = aM
	r = ao
	s = ao
	t = aN
	u = aO
	v = ao
	goto a
v:
	aM = b6
	aN = b7
	aO = 0
	goto i
w:
	b5 = 0
	p = b5
	q = b5
	r = x
	s = n
	t = E
	u = b4
	v = ax
	goto a
U:
	b3 = m.G1
	Fn7925(m, b3+73719, 708, b3+2114)
	a = m.M
	D = 0
	goto g
V:
	cx = m.Env.PyObject_GetAttr(m, d, aX)
	a = m.M
	w = cx
	goto W
X:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if a2 < a1 {
		aM = w
		aN = aZ
		aO = a1
		goto i
	}
	a3 = a2
	goto Y
j:
	I = aL
	goto f
x:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	aL = b2
	goto j
Z:
	if V == 0 {
		goto al
	}
	dl = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	i = dl
am:
	C = 711
	if i == 0 {
		aP = C
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dn = m.G10
	if aB != dn {
		goto an
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if bq <= 1073741823 {
		goto ao
	}
	c = i
k:
	dA = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[49])))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bu == 0 {
		goto ap
	}
	dC = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, e, bt)
	a = m.M
	j = dC
aq:
	if j == 0 {
		b8 = C
		b9 = c
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dE = m.G10
	if aD != dE {
		goto ar
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv <= 1073741823 {
		goto as
	}
	f = j
l:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	G = Fn7937(m, dS, b+68, -2147483647)
	a = m.M
	if G != 0 {
		goto at
	}
	aF = 0
	p = aF
	q = ai
	r = f
	s = aF
	t = C
	u = c
	v = aF
	goto a
aa:
	cF = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	g = cF
	goto ab
y:
	if 1073741823 < au {
		n = X
		goto e
	}
	a8 = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		n = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = X
	goto e
ac:
	cH = m.G26
	if at != cH {
		goto au
	}
	cI = m.G26
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+44))
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	W = cK
z:
	if W == 0 {
		b6 = g
		b7 = E
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	au = cS
	X = W
	goto y
ad:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	au = a7
	X = g
	goto y
au:
	cL = m.G27
	if at == cL {
		cM = m.G27
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		W = cO
		goto z
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[51])))
	cR = m.Env.PyObject_Format(m, g, cQ)
	a = m.M
	W = cR
	goto z
ae:
	cW = m.Env.PyObject_GetAttr(m, e, a9)
	a = m.M
	h = cW
	goto af
ag:
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G10
	if av != cX {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if bb <= 1073741823 {
		goto aw
	}
	x = h
m:
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	F = Fn7937(m, db, b+68, -2147483647)
	a = m.M
	if F != 0 {
		goto ax
	}
	b4 = 0
	goto w
A:
	if 1073741823 < aw {
		x = aa
		goto m
	}
	bd = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		x = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = aa
	goto m
av:
	cY = m.G26
	if av != cY {
		goto ay
	}
	cZ = m.G26
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+44))
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	Y = c1
B:
	if Y != 0 {
		goto az
	}
	Z = 0
	p = Z
	q = h
	r = Z
	s = n
	t = E
	u = Z
	v = Z
	goto a
aw:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	aa = h
	aw = bc
	goto A
ay:
	c2 = m.G27
	if av == c2 {
		c3 = m.G27
		c4 = *(*int32)(unsafe.Add(a, uint32(c3)+44))
		c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		Y = c5
		goto B
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[51])))
	c8 = m.Env.PyObject_Format(m, h, c7)
	a = m.M
	Y = c8
	goto B
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = Y
	aw = c9
	goto A
ax:
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[52])))
	A = m.Env.PyObject_Format(m, F, dd)
	a = m.M
	if A == 0 {
		be = 0
		p = be
		q = F
		r = x
		s = n
		t = E
		u = be
		v = ax
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	ab = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ac = 7
	di = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ay = 25
	az = 31
	aA = 2
	bj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ad = Fn8035(m, b+64, ac, di+dj+dk+15, bi<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bi)>>(uint(aA)%32))&ac|(bh<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bh)>>(uint(aA)%32))&ac)|(bj<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bj)>>(uint(aA)%32))&ac))
	a = m.M
	if ad == 0 {
		b4 = A
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto D
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		aL = ad
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp == 0 {
		b1 = A
		b2 = ad
		goto x
	}
	I = ad
	goto f
al:
	dm = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	i = dm
	goto am
F:
	if 1073741823 < aC {
		c = af
		goto k
	}
	bs = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		c = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = af
	goto k
an:
	do = m.G26
	if aB != do {
		goto aA
	}
	dp = m.G26
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ae = dr
G:
	if ae == 0 {
		b6 = i
		b7 = C
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = dz
	af = ae
	goto F
ao:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	aC = br
	af = i
	goto F
aA:
	ds = m.G27
	if aB == ds {
		dt = m.G27
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ae = dv
		goto G
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[51])))
	dy = m.Env.PyObject_Format(m, i, dx)
	a = m.M
	ae = dy
	goto G
ap:
	dD = m.Env.PyObject_GetAttr(m, e, bt)
	a = m.M
	j = dD
	goto aq
H:
	if 1073741823 < aE {
		f = ah
		goto l
	}
	bx = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		f = ah
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = ah
	goto l
ar:
	dF = m.G26
	if aD != dF {
		goto aB
	}
	dG = m.G26
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ag = dI
I:
	if ag == 0 {
		aM = j
		aN = C
		aO = c
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = ag
	aE = dQ
	goto H
as:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	ah = j
	aE = bw
	goto H
aB:
	dJ = m.G27
	if aD == dJ {
		dK = m.G27
		dL = *(*int32)(unsafe.Add(a, uint32(dK)+44))
		dM = m.T0[dL].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ag = dM
		goto I
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[51])))
	dP = m.Env.PyObject_Format(m, j, dO)
	a = m.M
	ag = dP
	goto I
at:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[52])))
	y = m.Env.PyObject_Format(m, G, dU)
	a = m.M
	if y == 0 {
		aG = 0
		p = aG
		q = G
		r = f
		s = aG
		t = C
		u = c
		v = aG
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	dV = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[57])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bB == 0 {
		goto aC
	}
	dX = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, bA)
	a = m.M
	k = dX
aD:
	if k != 0 {
		goto aE
	}
	bI = 0
aF:
	p = 0
	q = ai
	r = f
	s = y
	t = 712
	u = c
	v = bI
	goto a
aC:
	dY = m.Env.PyObject_GetAttr(m, d, bA)
	a = m.M
	k = dY
	goto aD
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eg = m.G10
	if aJ != eg {
		goto aH
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bJ <= 1073741823 {
		goto aI
	}
	z = l
n:
	H = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	K = 25
	L = 31
	N = 2
	O = 7
	bO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	an = Fn8035(m, b+64, 11, ez+eA+eB+eC+eD+18, bN<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bN)>>(uint(N)%32))&O|(bM<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bM)>>(uint(N)%32))&O)|(bO<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bO)>>(uint(N)%32))&O)|(bP<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bP)>>(uint(N)%32))&O)|(bQ<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bQ)>>(uint(N)%32))&O))
	a = m.M
	if an == 0 {
		p = z
		q = ai
		r = f
		s = y
		t = C
		u = c
		v = o
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		aL = an
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		I = an
		goto f
	}
	b1 = z
	b2 = an
	goto x
aE:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = m.G10
	if aH != dZ {
		goto aJ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if bC <= 1073741823 {
		goto aK
	}
	o = k
o:
	ec = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[61])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bH == 0 {
		goto aL
	}
	ee = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, bG)
	a = m.M
	l = ee
aM:
	if l != 0 {
		goto aG
	}
	bI = o
	goto aF
O:
	if 1073741823 < aI {
		o = ak
		goto o
	}
	bF = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		o = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = ak
	goto o
aJ:
	d0 = m.G26
	if aH != d0 {
		goto aN
	}
	d1 = m.G26
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aj = d3
P:
	if aj != 0 {
		goto aO
	}
	bE = 0
	p = bE
	q = k
	r = f
	s = y
	t = 712
	u = c
	v = bE
	goto a
aK:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	ak = k
	aI = bD
	goto O
aN:
	d4 = m.G27
	if aH == d4 {
		d5 = m.G27
		d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
		d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aj = d7
		goto P
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[51])))
	ea = m.Env.PyObject_Format(m, k, d9)
	a = m.M
	aj = ea
	goto P
aO:
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = aj
	aI = eb
	goto O
aL:
	ef = m.Env.PyObject_GetAttr(m, d, bG)
	a = m.M
	l = ef
	goto aM
Q:
	if 1073741823 < aK {
		z = am
		goto n
	}
	bL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		z = am
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = am
	goto n
aH:
	eh = m.G26
	if aJ != eh {
		goto aP
	}
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+44))
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	al = ek
R:
	if al != 0 {
		goto aQ
	}
	p = 0
	q = l
	r = f
	s = y
	t = 712
	u = c
	v = o
	goto a
aI:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	am = l
	aK = bK
	goto Q
aP:
	el = m.G27
	if aJ == el {
		em = m.G27
		en = *(*int32)(unsafe.Add(a, uint32(em)+44))
		eo = m.T0[en].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		al = eo
		goto R
	}
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[51])))
	er = m.Env.PyObject_Format(m, l, eq)
	a = m.M
	al = er
	goto R
aQ:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	am = al
	aK = es
	goto Q
}
func Fn8721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, dn, b, do, aJ, aK, bc, aL, dp, dq, s, ar, dr, ds, dt, as int32
	var bd, R, du, be, dv, bf, dw, at, dx, dy, dz, bg, bh, dA, k, dB int32
	var dC, aM, bi, dD, dE, bj, bk, dF, dG, bl, e, bm, bn, aN, bo, dH int32
	var dI, bp, bq, au, br, dJ, aO, av, bs, dK, bt, aP, bu, bv, S, dL int32
	var dM, dN, dO, aQ, bw, bx, by, dP, dQ, dR, aw, bz, ax, bA, aR, bB int32
	var bC, bD, bE, aS, T, U, V, bF, bG, h, bH, bI, dS, dT, ay, t int32
	var bJ, dU, u, dV, W, bK, dW, dX, bL, bM, bN, bO, bP, bQ, bR, f int32
	var c, i, dY, dZ, d0, d1, bS, bT, bU, bV, bW, bX, bY, d2, d3, bZ int32
	var d, b0, b1, b2, b3, d4, d5, b4, b5, az, b6, d6, aT, aA, b7, d7 int32
	var b8, aU, b9, ca, X, d8, d9, ea, eb, cb, cc, ec, ed, ee, aB, cd int32
	var aC, ce, aV, cf, aW, cg, ch, ci, Y, Z, aa, cj, ck, j, cl, cm int32
	var ef, eg, aD, v, cn, eh, w, ei, ab, ej, ek, co, cp, cq, cr, cs int32
	var ct, n, g, o, el, em, en, eo, cu, cv, aE, cw, cx, aF, cy, ep int32
	var cz, eq, cA, er, cB, es, et, p, q, x, aG, cC, cD, aX, aY, aZ int32
	var cE, cF, eu, ev, ew, ex, ey, a0, a1, aH, cG, cH, ez, eA, eB, eC int32
	var eD, cI, l, ac, a2, a3, a4, a5, a6, a7, a8, cJ, cK, y, z, A int32
	var B, C, D, E, cL, cM, cN, cO, cP, cQ, a9, ba, cR, ad, ae, af int32
	var ag, ah, cS, cT, cU, cV, cW, cX, cY, F, G, H, I, cZ, c0, c1 int32
	var c2, c3, ai, aj, ak, al, am, an, ao, c4, c5, ap, J, K, L, N int32
	var O, P, Q, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, r, aI, dk, dl, dm, aq int32
	var eE int64
	_, _, _, _, _, _, _, _ = dt, dz, dO, dR, eb, ee, ey, eD
	bb = 0
	dn = m.G0
	b = dn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	do = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	if l3 == bb {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto a
	}
	if aJ == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 30760
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 89434
	dx = m.G13
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, at+88888, b+96)
	a = m.M
a:
	dm = m.G1
	Fn8555(m, dm+30725, 215, dm+2168)
	a = m.M
	aq = 0
e:
	m.G0 = b + 160
	return aq
y:
	if k == 0 {
		goto ab
	}
	dB = m.G5
	if k != dB {
		goto ac
	}
	dC = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[68])))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		c5 = aM
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[68])))
	c5 = dE
ad:
	ap = 0
	J = ap
	K = c5
	L = ap
	N = 0
	O = ap
	P = ap
	Q = ap
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if N == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if Q == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	if L == 0 {
		r = K
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		r = K
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		r = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	r = K
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		aq = r
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dk {
		aq = r
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dl
	if dl != 0 {
		aq = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aq = r
	goto e
ae:
	dA = m.Env.PyObject_GetAttr(m, R, be)
	a = m.M
	k = dA
	goto y
af:
	if s == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	du = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[63])))
	dv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bf == 0 {
		goto ae
	}
	dw = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, R, be)
	a = m.M
	k = dw
	goto y
w:
	if l2 != 1 {
		goto aa
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bd {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bd + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	R = as
	goto n
x:
	aL = 0
	dp = m.G1
	dq = Fn8685(m, l3, l1+l2<<2, b+152, aL, b+148, l2, aJ, dp+30760, aL)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dq < aL {
		goto af
	}
	if l2 != 0 {
		R = s
		goto n
	}
	if s != 0 {
		R = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 30760
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 89434
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ar+88888, b+128)
	a = m.M
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	goto x
c:
	c4 = m.G1
	Fn8555(m, c4+30725, am, c4+2168)
	a = m.M
	J = ai
	K = 0
	L = aj
	N = ak
	O = al
	P = an
	Q = ao
	goto z
B:
	c3 = 0
	ai = cZ
	aj = c3
	ak = c0
	al = bl
	am = c1
	an = c2
	ao = c3
	goto c
b:
	cZ = F
	c0 = I
	c1 = G
	c2 = H
	goto B
C:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	F = cU
	G = cW
	H = cX
	I = cY
	goto b
o:
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		F = ad
		G = af
		H = ag
		I = ah
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		F = ad
		G = af
		H = ag
		I = ah
		goto b
	}
	cU = ad
	cV = ae
	cW = af
	cX = ag
	cY = ah
	goto C
p:
	cR = 0
	ad = cR
	ae = e
	af = a9
	ag = cR
	ah = ba
	goto o
q:
	if D == 0 {
		goto r
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto r
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if z == 0 {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cP {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cU = y
	cV = z
	cW = B
	cX = C
	cY = E
	goto C
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	y = a6
	z = a5
	A = a8
	B = a2
	C = a7
	D = a3
	E = a4
	goto q
u:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ez = Fn8717(m)
	a = m.M
	if ez != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	eA = m.G1
	eB = m.G38
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+37992, b+80)
	a = m.M
ai:
	cI = 220
	l = 0
	if t == l {
		y = l
		z = l
		A = l
		B = cI
		C = l
		D = aH
		E = l
		goto q
	}
	ac = t
	a2 = cI
	a3 = aH
	a4 = l
	a5 = l
	a6 = l
	a7 = l
	a8 = l
	goto t
F:
	if bW == 0 {
		goto aj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
ak:
	bY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bZ = 0
	d = m.Env.PyObject_VectorcallMethod(m, d3, b+152, int32(-2147483646), bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if d != 0 {
		goto al
	}
	b2 = 0
	ai = f
	aj = b2
	ak = c
	al = b2
	am = 222
	an = i
	ao = bZ
	goto c
ab:
	bV = m.G1
	Fn8555(m, bV+30725, 217, bV+2168)
	a = m.M
	r = 0
	goto f
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bj + 1
am:
	bk = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bl = 0
	e = m.Env.PyObject_VectorcallMethod(m, dG, b+152, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if e == 0 {
		aN = 0
		cZ = aN
		c0 = aN
		c1 = 220
		c2 = aN
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dH = m.G21
	if bo == dH {
		goto an
	}
	dI = m.G20
	if bo != dI {
		goto ao
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp != 3 {
		S = bp
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < br {
		aO = bq
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = br + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = dJ
ap:
	av = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		bt = aO
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = dK
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bu <= 1073741823 {
		bC = av
		bD = bu
		bE = au
		aS = aP
		goto J
	}
	T = av
	U = au
	V = aP
K:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		f = T
		c = U
		i = V
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG == 0 {
		bO = T
		bP = e
		bQ = U
		bR = V
		goto L
	}
	f = T
	c = U
	i = V
g:
	dY = m.G11
	if f == dY {
		goto M
	}
	dZ = m.G12
	if f == dZ {
		goto M
	}
	d0 = m.G5
	if f != d0 {
		goto ar
	}
M:
	d1 = m.G11
	bW = base.B2i32(f == d1)
	goto F
L:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	f = bO
	c = bQ
	i = bR
	goto g
as:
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
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	t = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto at
	}
	bJ = 0
	a0 = dS + 18628
	a1 = bJ
	aH = bJ
	goto u
O:
	a9 = 220
	ba = 0
	goto p
ao:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto as
	}
	goto O
J:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bD + 1
	T = bC
	U = bE
	V = aS
	goto K
au:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bz {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bz + 1
av:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bA + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= bB {
		T = ax
		U = aw
		V = aR
		goto K
	}
	bC = ax
	bD = bB
	bE = aw
	aS = aR
	goto J
I:
	if S < 4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	dL = m.G1
	dM = m.G38
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, dL+88972, b+48)
	a = m.M
	goto O
an:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bv == 3 {
		goto au
	}
	S = bv
	goto I
ax:
	aQ = 0
	bw = 220
	if S < aQ {
		a9 = bw
		ba = aQ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bx = m.G1
	if S == 1 {
		goto ay
	}
	by = 18628
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dP = m.G38
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, bx+37992, b+64)
	a = m.M
	a9 = bw
	ba = aQ
	goto p
ay:
	by = 89434
	goto az
at:
	dU = m.G1
	u = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		a0 = dU + 89434
		a1 = 1
		aH = 0
		goto u
	}
	dV = m.G1
	W = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		a0 = dV + 18628
		a1 = 2
		aH = u
		goto u
	}
	bK = 0
	dW = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dX = Fn8715(m, dW, 3)
	a = m.M
	if !(bK <= dX) {
		bL = 0
		ac = t
		a2 = 220
		a3 = u
		a4 = bK
		a5 = h
		a6 = bL
		a7 = bL
		a8 = W
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		f = u
		c = t
		i = W
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		f = u
		c = t
		i = W
		goto g
	}
	bO = u
	bP = h
	bQ = t
	bR = W
	goto L
ar:
	bS = 0
	bT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bS <= bT {
		bW = bT
		goto F
	}
	bU = 0
	ai = f
	aj = bU
	ak = c
	al = bU
	am = 221
	an = i
	ao = bS
	goto c
v:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	eu = Fn8717(m)
	a = m.M
	if eu != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	ev = m.G1
	ew = m.G38
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+37992, b+32)
	a = m.M
aA:
	y = f
	z = 0
	A = v
	B = 222
	C = i
	D = aY
	E = c
	goto q
d:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto aB
	}
	ai = f
	aj = p
	ak = c
	al = q
	am = 227
	an = i
	ao = x
	goto c
Q:
	if cy == 0 {
		goto aC
	}
	p = n
	q = o
	x = g
	goto d
aj:
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		aF = cv
		goto R
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
	if aE == 1073741823 {
		aF = cw
		goto R
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aE + 2
	aF = cx
R:
	p = aF
	q = aF
	x = 0
	goto d
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G21
	if b3 == d4 {
		goto aD
	}
	d5 = m.G20
	if b3 != d5 {
		goto aE
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 != 3 {
		X = b4
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b6 {
		aT = b5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = d6
aF:
	aA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b7 {
		b8 = aT
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = d7
aG:
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b9 <= 1073741823 {
		aW = aU
		cg = b9
		ch = aA
		ci = az
		goto T
	}
	Y = aU
	Z = aA
	aa = az
U:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		n = Y
		g = Z
		o = aa
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck == 0 {
		cq = d
		cr = Y
		cs = Z
		ct = aa
		goto V
	}
	n = Y
	g = Z
	o = aa
h:
	el = m.G11
	if g == el {
		goto W
	}
	em = m.G12
	if g == em {
		goto W
	}
	en = m.G5
	if g != en {
		goto aH
	}
W:
	eo = m.G11
	cy = base.B2i32(g == eo)
	goto Q
V:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	n = cr
	g = cs
	o = ct
	goto h
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	v = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if v != 0 {
		goto aJ
	}
	cn = 0
	aX = ef + 18628
	aY = cn
	aZ = cn
	goto v
Y:
	ad = f
	ae = d
	af = 222
	ag = i
	ah = c
	goto o
aE:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aI
	}
	goto Y
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cg + 1
	Y = aW
	Z = ch
	aa = ci
	goto U
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd + 1
aL:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
aM:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741824 <= cf {
		Y = aV
		Z = aC
		aa = aB
		goto U
	}
	aW = aV
	cg = cf
	ch = aC
	ci = aB
	goto T
S:
	if X < 4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	d8 = m.G1
	d9 = m.G38
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+88972, b)
	a = m.M
	goto Y
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 3 {
		goto aK
	}
	X = ca
	goto S
aN:
	if X < 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cb = m.G1
	if X == 1 {
		goto aP
	}
	cc = 18628
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	ec = m.G38
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, cb+37992, b+16)
	a = m.M
aO:
	ad = f
	ae = d
	af = 222
	ag = i
	ah = c
	goto o
aP:
	cc = 89434
	goto aQ
aJ:
	eh = m.G1
	w = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if w == 0 {
		aX = eh + 89434
		aY = 0
		aZ = 1
		goto v
	}
	ei = m.G1
	ab = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == 0 {
		aX = ei + 18628
		aY = w
		aZ = 2
		goto v
	}
	ej = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ek = Fn8715(m, ej, 3)
	a = m.M
	if !(0 <= ek) {
		ac = ab
		a2 = 222
		a3 = w
		a4 = c
		a5 = j
		a6 = f
		a7 = i
		a8 = v
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		n = ab
		g = w
		o = v
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		n = ab
		g = w
		o = v
		goto h
	}
	cq = j
	cr = ab
	cs = w
	ct = v
	goto V
aH:
	cu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cu {
		cy = cu
		goto Q
	}
	ai = f
	aj = n
	ak = c
	al = o
	am = 223
	an = i
	ao = g
	goto c
aC:
	ep = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < cz {
		goto aR
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = cz + 1
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	er = m.G5
	if !(cA <= 1073741823) {
		p = er
		q = o
		x = g
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	es = m.G5
	if cB != 0 {
		p = es
		q = o
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	et = m.G5
	p = et
	q = o
	x = g
	goto d
aB:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cC + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = q
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = p
	J = f
	K = aG
	L = p
	N = c
	O = q
	P = i
	Q = x
	goto z
}
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, dn, b, do, aJ, aK, bc, aL, dp, dq, s, ar, dr, ds, dt, as int32
	var bd, R, du, be, dv, bf, dw, at, dx, dy, dz, bg, bh, dA, k, dB int32
	var dC, aM, bi, dD, dE, bj, bk, dF, dG, bl, e, bm, bn, aN, bo, dH int32
	var dI, bp, bq, au, br, dJ, aO, av, bs, dK, bt, aP, bu, bv, S, dL int32
	var dM, dN, dO, aQ, bw, bx, by, dP, dQ, dR, aw, bz, ax, bA, aR, bB int32
	var bC, bD, bE, aS, T, U, V, bF, bG, h, bH, bI, dS, dT, ay, t int32
	var bJ, dU, u, dV, W, bK, dW, dX, bL, bM, bN, bO, bP, bQ, bR, f int32
	var c, i, dY, dZ, d0, d1, bS, bT, bU, bV, bW, bX, bY, d2, d3, bZ int32
	var d, b0, b1, b2, b3, d4, d5, b4, b5, az, b6, d6, aT, aA, b7, d7 int32
	var b8, aU, b9, ca, X, d8, d9, ea, eb, cb, cc, ec, ed, ee, aB, cd int32
	var aC, ce, aV, cf, aW, cg, ch, ci, Y, Z, aa, cj, ck, j, cl, cm int32
	var ef, eg, aD, v, cn, eh, w, ei, ab, ej, ek, co, cp, cq, cr, cs int32
	var ct, n, g, o, el, em, en, eo, cu, cv, aE, cw, cx, aF, cy, ep int32
	var cz, eq, cA, er, cB, es, et, p, q, x, aG, cC, cD, aX, aY, aZ int32
	var cE, cF, eu, ev, ew, ex, ey, a0, a1, aH, cG, cH, ez, eA, eB, eC int32
	var eD, cI, l, ac, a2, a3, a4, a5, a6, a7, a8, cJ, cK, y, z, A int32
	var B, C, D, E, cL, cM, cN, cO, cP, cQ, a9, ba, cR, ad, ae, af int32
	var ag, ah, cS, cT, cU, cV, cW, cX, cY, F, G, H, I, cZ, c0, c1 int32
	var c2, c3, ai, aj, ak, al, am, an, ao, c4, c5, ap, J, K, L, N int32
	var O, P, Q, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, r, aI, dk, dl, dm, aq int32
	var eE int64
	_, _, _, _, _, _, _, _ = dt, dz, dO, dR, eb, ee, ey, eD
	bb = 0
	dn = m.G0
	b = dn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	do = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	if l3 == bb {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto a
	}
	if aJ == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 30760
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 89434
	dx = m.G13
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, at+88888, b+96)
	a = m.M
a:
	dm = m.G1
	Fn8555(m, dm+30678, 249, dm+2168)
	a = m.M
	aq = 0
e:
	m.G0 = b + 160
	return aq
y:
	if k == 0 {
		goto ab
	}
	dB = m.G5
	if k != dB {
		goto ac
	}
	dC = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[68])))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		c5 = aM
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[68])))
	c5 = dE
ad:
	ap = 0
	J = ap
	K = c5
	L = ap
	N = 0
	O = ap
	P = ap
	Q = ap
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if N == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if Q == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	if L == 0 {
		r = K
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		r = K
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		r = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	r = K
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		aq = r
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dk {
		aq = r
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dl
	if dl != 0 {
		aq = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aq = r
	goto e
ae:
	dA = m.Env.PyObject_GetAttr(m, R, be)
	a = m.M
	k = dA
	goto y
af:
	if s == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	du = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[63])))
	dv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bf == 0 {
		goto ae
	}
	dw = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, R, be)
	a = m.M
	k = dw
	goto y
w:
	if l2 != 1 {
		goto aa
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bd {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bd + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	R = as
	goto n
x:
	aL = 0
	dp = m.G1
	dq = Fn8685(m, l3, l1+l2<<2, b+152, aL, b+148, l2, aJ, dp+30760, aL)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dq < aL {
		goto af
	}
	if l2 != 0 {
		R = s
		goto n
	}
	if s != 0 {
		R = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 30760
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 89434
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ar+88888, b+128)
	a = m.M
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	goto x
c:
	c4 = m.G1
	Fn8555(m, c4+30678, am, c4+2168)
	a = m.M
	J = ai
	K = 0
	L = aj
	N = ak
	O = al
	P = an
	Q = ao
	goto z
B:
	c3 = 0
	ai = cZ
	aj = c3
	ak = c0
	al = bl
	am = c1
	an = c2
	ao = c3
	goto c
b:
	cZ = F
	c0 = I
	c1 = G
	c2 = H
	goto B
C:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	F = cU
	G = cW
	H = cX
	I = cY
	goto b
o:
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		F = ad
		G = af
		H = ag
		I = ah
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		F = ad
		G = af
		H = ag
		I = ah
		goto b
	}
	cU = ad
	cV = ae
	cW = af
	cX = ag
	cY = ah
	goto C
p:
	cR = 0
	ad = cR
	ae = e
	af = a9
	ag = cR
	ah = ba
	goto o
q:
	if D == 0 {
		goto r
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto r
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if z == 0 {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cP {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cU = y
	cV = z
	cW = B
	cX = C
	cY = E
	goto C
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	y = a6
	z = a5
	A = a8
	B = a2
	C = a7
	D = a3
	E = a4
	goto q
u:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ez = Fn8717(m)
	a = m.M
	if ez != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	eA = m.G1
	eB = m.G38
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+37992, b+80)
	a = m.M
ai:
	cI = 254
	l = 0
	if t == l {
		y = l
		z = l
		A = l
		B = cI
		C = l
		D = aH
		E = l
		goto q
	}
	ac = t
	a2 = cI
	a3 = aH
	a4 = l
	a5 = l
	a6 = l
	a7 = l
	a8 = l
	goto t
F:
	if bW == 0 {
		goto aj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
ak:
	bY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bZ = 0
	d = m.Env.PyObject_VectorcallMethod(m, d3, b+152, int32(-2147483646), bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if d != 0 {
		goto al
	}
	b2 = 0
	ai = f
	aj = b2
	ak = c
	al = b2
	am = 256
	an = i
	ao = bZ
	goto c
ab:
	bV = m.G1
	Fn8555(m, bV+30678, 251, bV+2168)
	a = m.M
	r = 0
	goto f
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bj + 1
am:
	bk = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bl = 0
	e = m.Env.PyObject_VectorcallMethod(m, dG, b+152, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if e == 0 {
		aN = 0
		cZ = aN
		c0 = aN
		c1 = 254
		c2 = aN
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dH = m.G21
	if bo == dH {
		goto an
	}
	dI = m.G20
	if bo != dI {
		goto ao
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp != 3 {
		S = bp
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < br {
		aO = bq
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = br + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = dJ
ap:
	av = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		bt = aO
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = dK
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bu <= 1073741823 {
		bC = av
		bD = bu
		bE = au
		aS = aP
		goto J
	}
	T = av
	U = au
	V = aP
K:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		f = T
		c = U
		i = V
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG == 0 {
		bO = T
		bP = e
		bQ = U
		bR = V
		goto L
	}
	f = T
	c = U
	i = V
g:
	dY = m.G11
	if f == dY {
		goto M
	}
	dZ = m.G12
	if f == dZ {
		goto M
	}
	d0 = m.G5
	if f != d0 {
		goto ar
	}
M:
	d1 = m.G11
	bW = base.B2i32(f == d1)
	goto F
L:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	f = bO
	c = bQ
	i = bR
	goto g
as:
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
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	t = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto at
	}
	bJ = 0
	a0 = dS + 18628
	a1 = bJ
	aH = bJ
	goto u
O:
	a9 = 254
	ba = 0
	goto p
ao:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto as
	}
	goto O
J:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bD + 1
	T = bC
	U = bE
	V = aS
	goto K
au:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bz {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bz + 1
av:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bA + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= bB {
		T = ax
		U = aw
		V = aR
		goto K
	}
	bC = ax
	bD = bB
	bE = aw
	aS = aR
	goto J
I:
	if S < 4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	dL = m.G1
	dM = m.G38
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, dL+88972, b+48)
	a = m.M
	goto O
an:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bv == 3 {
		goto au
	}
	S = bv
	goto I
ax:
	aQ = 0
	bw = 254
	if S < aQ {
		a9 = bw
		ba = aQ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bx = m.G1
	if S == 1 {
		goto ay
	}
	by = 18628
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dP = m.G38
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, bx+37992, b+64)
	a = m.M
	a9 = bw
	ba = aQ
	goto p
ay:
	by = 89434
	goto az
at:
	dU = m.G1
	u = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		a0 = dU + 89434
		a1 = 1
		aH = 0
		goto u
	}
	dV = m.G1
	W = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		a0 = dV + 18628
		a1 = 2
		aH = u
		goto u
	}
	bK = 0
	dW = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dX = Fn8715(m, dW, 3)
	a = m.M
	if !(bK <= dX) {
		bL = 0
		ac = t
		a2 = 254
		a3 = u
		a4 = bK
		a5 = h
		a6 = bL
		a7 = bL
		a8 = W
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		f = u
		c = t
		i = W
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		f = u
		c = t
		i = W
		goto g
	}
	bO = u
	bP = h
	bQ = t
	bR = W
	goto L
ar:
	bS = 0
	bT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bS <= bT {
		bW = bT
		goto F
	}
	bU = 0
	ai = f
	aj = bU
	ak = c
	al = bU
	am = 255
	an = i
	ao = bS
	goto c
v:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	eu = Fn8717(m)
	a = m.M
	if eu != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	ev = m.G1
	ew = m.G38
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+37992, b+32)
	a = m.M
aA:
	y = f
	z = 0
	A = v
	B = 256
	C = i
	D = aY
	E = c
	goto q
d:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto aB
	}
	ai = f
	aj = p
	ak = c
	al = q
	am = 261
	an = i
	ao = x
	goto c
Q:
	if cy == 0 {
		goto aC
	}
	p = n
	q = o
	x = g
	goto d
aj:
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		aF = cv
		goto R
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
	if aE == 1073741823 {
		aF = cw
		goto R
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aE + 2
	aF = cx
R:
	p = aF
	q = aF
	x = 0
	goto d
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G21
	if b3 == d4 {
		goto aD
	}
	d5 = m.G20
	if b3 != d5 {
		goto aE
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 != 3 {
		X = b4
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b6 {
		aT = b5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = d6
aF:
	aA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b7 {
		b8 = aT
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = d7
aG:
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b9 <= 1073741823 {
		aW = aU
		cg = b9
		ch = aA
		ci = az
		goto T
	}
	Y = aU
	Z = aA
	aa = az
U:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		n = Y
		g = Z
		o = aa
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck == 0 {
		cq = d
		cr = Y
		cs = Z
		ct = aa
		goto V
	}
	n = Y
	g = Z
	o = aa
h:
	el = m.G11
	if g == el {
		goto W
	}
	em = m.G12
	if g == em {
		goto W
	}
	en = m.G5
	if g != en {
		goto aH
	}
W:
	eo = m.G11
	cy = base.B2i32(g == eo)
	goto Q
V:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	n = cr
	g = cs
	o = ct
	goto h
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	v = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if v != 0 {
		goto aJ
	}
	cn = 0
	aX = ef + 18628
	aY = cn
	aZ = cn
	goto v
Y:
	ad = f
	ae = d
	af = 256
	ag = i
	ah = c
	goto o
aE:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aI
	}
	goto Y
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cg + 1
	Y = aW
	Z = ch
	aa = ci
	goto U
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd + 1
aL:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
aM:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741824 <= cf {
		Y = aV
		Z = aC
		aa = aB
		goto U
	}
	aW = aV
	cg = cf
	ch = aC
	ci = aB
	goto T
S:
	if X < 4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	d8 = m.G1
	d9 = m.G38
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+88972, b)
	a = m.M
	goto Y
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 3 {
		goto aK
	}
	X = ca
	goto S
aN:
	if X < 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cb = m.G1
	if X == 1 {
		goto aP
	}
	cc = 18628
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	ec = m.G38
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, cb+37992, b+16)
	a = m.M
aO:
	ad = f
	ae = d
	af = 256
	ag = i
	ah = c
	goto o
aP:
	cc = 89434
	goto aQ
aJ:
	eh = m.G1
	w = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if w == 0 {
		aX = eh + 89434
		aY = 0
		aZ = 1
		goto v
	}
	ei = m.G1
	ab = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == 0 {
		aX = ei + 18628
		aY = w
		aZ = 2
		goto v
	}
	ej = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ek = Fn8715(m, ej, 3)
	a = m.M
	if !(0 <= ek) {
		ac = ab
		a2 = 256
		a3 = w
		a4 = c
		a5 = j
		a6 = f
		a7 = i
		a8 = v
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		n = ab
		g = w
		o = v
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		n = ab
		g = w
		o = v
		goto h
	}
	cq = j
	cr = ab
	cs = w
	ct = v
	goto V
aH:
	cu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cu {
		cy = cu
		goto Q
	}
	ai = f
	aj = n
	ak = c
	al = o
	am = 257
	an = i
	ao = g
	goto c
aC:
	ep = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < cz {
		goto aR
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = cz + 1
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	er = m.G5
	if !(cA <= 1073741823) {
		p = er
		q = o
		x = g
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	es = m.G5
	if cB != 0 {
		p = es
		q = o
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	et = m.G5
	p = et
	q = o
	x = g
	goto d
aB:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cC + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = q
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = p
	J = f
	K = aG
	L = p
	N = c
	O = q
	P = i
	Q = x
	goto z
}
func Fn8791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dl, c, b, dm, dn, aZ, do, dp, dq, dr, ar, a0, ds, dt, a1, a2 int32
	var du, as, dv, J, a3, a4, dw, dx, dy, a5, y, K, dz, dA, a6, dB int32
	var at, dC, L, a7, a8, dD, dE, dF, a9, o, au, av, dG, N, dH, dI int32
	var aw, ax, ba, bb, bc, bd, be, O, D, bf, p, bg, bh, bi, bj, bk int32
	var bl, bm, dJ, dK, dL, dM, bn, bo, bp, ay, bq, br, bs, Z, bt, bu int32
	var aa, az, aA, aB, aC, bv, dN, bw, aD, bx, by, bz, bA, bB, aE, aF int32
	var q, dO, bC, dP, bD, dQ, dR, r, bE, bF, bG, dS, dT, aG, aH, bH int32
	var bI, bJ, bK, E, bL, P, bM, dU, f, bN, bO, bP, bQ, bR, dV, dW int32
	var bS, bT, bU, bV, ab, dX, bW, dY, aI, ac, ad, ae, bX, n, z, t int32
	var u, F, dZ, d0, bY, d1, aJ, bZ, aK, b0, aL, b1, aM, b2, b3, d2 int32
	var d3, d4, b4, b5, b6, G, b7, b8, b9, ca, aN, d5, cb, d6, cc, Q int32
	var d7, cd, ce, cf, af, cg, ch, d8, d9, ea, eb, ec, ci, g, cj, ck int32
	var ag, cl, cm, H, cn, I, ed, ee, d, co, cp, cq, ef, eg, cr, cs int32
	var ah, ct, eh, cu, aO, cv, cw, R, ei, ej, ek, el, cx, cy, cz, em int32
	var en, eo, ai, cA, aP, cB, aQ, cC, cD, S, T, cE, cF, h, cG, cH int32
	var ep, aR, s, U, eq, er, cI, cJ, cK, cL, cM, V, W, aj, cN, cO int32
	var ak, cP, cQ, cR, cS, aS, es, cT, et, eu, ev, X, ew, cU, cV, cW int32
	var al, cX, cY, ex, ey, ez, eA, eB, cZ, c0, c1, c2, c3, eC, c4, c5 int32
	var eD, eE, eF, aT, aU, aV, c6, c7, c8, v, w, x, aW, c9, da, A int32
	var B, C, db, am, an, ao, ap, aX, dc, dd, i, j, k, l, de, df int32
	var dg, dh, di, dj, e, aY, eG, dk, aq, Y int32
	_, _, _, _, _ = ec, el, eo, eB, eF
	dl = m.G0
	c = dl - 80
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dm {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	default:
		Y = 0
	}
f:
	m.G0 = c + 80
	return Y
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8566(m, l0)
	a = m.M
	Y = aq
	goto f
a:
	aY = 0
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eG == aY {
		aq = aY
		goto g
	}
	dk = m.G1
	Fn8695(m)
	a = m.M
	Fn8555(m, dk+10698, e, dk+2168)
	a = m.M
	aq = aY
	goto g
b:
	if k == 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto k
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if i == 0 {
		e = j
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		e = j
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	goto a
w:
	aX = 0
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dc {
		i = aX
		j = an
		k = ao
		l = ap
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dd
	if dd != 0 {
		i = aX
		j = an
		k = ao
		l = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	i = aX
	j = an
	k = ao
	l = ap
	goto b
x:
	i = 0
	j = 829
	k = g
	l = db
	goto b
c:
	i = 0
	j = A
	k = B
	l = C
	goto b
d:
	aW = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		A = w
		B = x
		C = aW
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = da
	if da != 0 {
		A = w
		B = x
		C = aW
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	A = w
	B = x
	C = aW
	goto c
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c6 {
		goto z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	c8 = 829
	if aU != 0 {
		am = aU
		an = c8
		ao = g
		ap = aV
		goto w
	}
	A = c8
	B = g
	C = aV
	goto c
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	eC = Fn8717(m)
	a = m.M
	if eC != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	c4 = m.G1
	if s != 0 {
		goto ah
	}
	c5 = 18628
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c4 + c5
	eD = m.G38
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, c4+37992, c+48)
	a = m.M
ag:
	aT = 0
	if s == aT {
		db = aT
		goto x
	}
	aU = 0
	aV = aT
	goto y
C:
	i = 0
	j = 830
	k = cZ
	l = c0
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	if ag == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		goto l
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cn + 1
aj:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	d = m.Env.PyObject_VectorcallMethod(m, ee, c+68, int32(-2147483647), I)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if d == 0 {
		db = I
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = m.G21
	if cq == ef {
		goto ak
	}
	eg = m.G20
	if cq != eg {
		goto al
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr != 2 {
		R = cr
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		cu = cs
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = eh
am:
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cv <= 1073741823 {
		aQ = aO
		cC = ah
		cD = cv
		goto G
	}
	S = aO
	T = ah
H:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		V = S
		W = T
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cK = S
		cL = d
		cM = T
		goto I
	}
	V = S
	W = T
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	if aj == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if ak == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cS)+56))
	if aS == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if es == 0 {
		goto J
	}
	cT = 830
	et = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ev = m.G5
	X = m.Env.PySlice_New(m, et, eu, ev)
	a = m.M
	if X == 0 {
		A = cT
		B = g
		C = I
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cU = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, cR, X)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto K
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
K:
	if cU == 0 {
		A = cT
		B = g
		C = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Y = cU
	goto f
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	if aN == 0 {
		goto M
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if d5 == 0 {
		goto M
	}
	cb = 834
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = m.G5
	Q = m.Env.PySlice_New(m, d6, cc, cc)
	a = m.M
	if Q == 0 {
		e = cb
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cd = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, b9, Q)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	if cd == 0 {
		e = cb
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = cd
	goto f
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	G = n
	goto i
O:
	b6 = 0
	i = b6
	j = b4
	k = b5
	l = b6
	goto b
ao:
	b2 = m.T0[t].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if b2 != 0 {
		ci = b2
		g = n
		cj = z
		ck = t
		goto D
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		G = n
		goto i
	}
	d2 = m.G37
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = Fn8577(m, b3, d3)
	a = m.M
	if d4 != 0 {
		goto an
	}
	b4 = 828
	b5 = n
	goto O
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d0 = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dZ != d0 {
		goto ap
	}
	if bY <= F {
		G = u
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d1+F<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bZ < 1073741824 {
		aL = aJ
		b1 = bZ
		goto Q
	}
	aM = aJ
R:
	ci = aM
	g = u
	cj = F + 1
	ck = 0
	goto D
e:
	if t != 0 {
		goto ao
	}
	u = n
	F = z
	goto P
q:
	dO = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[74])))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bD == 0 {
		goto aq
	}
	dQ = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, q, bC)
	a = m.M
	r = dQ
ar:
	if r != 0 {
		goto as
	}
	bE = 0
	am = q
	an = 828
	ao = bE
	ap = bE
	goto w
r:
	i = 0
	j = 832
	k = aE
	l = aF
	goto b
af:
	if l2 != 0 {
		goto at
	}
	e = 834
	goto a
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if l2 == az {
		aE = aa
		aF = az
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bv {
		bw = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv + 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = dN
au:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bx {
		n = aa
		z = aA
		t = aB
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = by
	if by != 0 {
		n = aa
		z = aA
		t = aB
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	n = aa
	z = aA
	t = aB
	goto e
ad:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	if l2 == K {
		cZ = y
		c0 = K
		goto C
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	at = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[76])))
	dC = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dB, at, dC)
	a = m.M
	if L == 0 {
		goto av
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		o = L
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a7 + 1
	o = L
S:
	au = 832
	av = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = Fn8709(m, dG, 1, av)
	a = m.M
	if N == av {
		i = o
		j = au
		k = y
		l = av
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dI = m.G28
	if dH == dI {
		goto aw
	}
	be = c + 72
	O = o
	D = 0
	bf = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	p = Fn8545(m, O, be, bf)
	a = m.M
	if D == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto U
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	if p == 0 {
		b4 = au
		b5 = y
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bm + 1
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p
	bn = 0
	bo = m.Env.PyObject_VectorcallMethod(m, dM, c+68, int32(-2147483645), bn)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto t
	}
	ay = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		br = ay
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto t
	}
	br = bq
az:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if bo == 0 {
		A = au
		B = y
		C = bn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dA
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Y = bo
	goto f
ac:
	dn = m.G5
	if l2 == dn {
		goto aA
	}
	aZ = 826
	if l2 == 0 {
		e = aZ
		goto a
	}
	do = m.G1
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+22475)
	a = m.M
	e = aZ
	goto a
aA:
	dr = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[71])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		a1 = ar
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[71])))
	a1 = dt
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
	as = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[73])))
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, du, as, dv)
	a = m.M
	if J == 0 {
		goto aC
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		q = J
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a3 + 1
	q = J
	goto q
aC:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto V
	}
	dw = m.G15
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, a4, dx)
	a = m.M
	if dy != 0 {
		goto aD
	}
	e = 828
	goto a
V:
	a5 = Fn8562(m, as)
	a = m.M
	if a5 != 0 {
		q = a5
		goto q
	}
	e = 828
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
av:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aE
	}
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, a8, dE)
	a = m.M
	if dF == 0 {
		aE = y
		aF = K
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a9 = Fn8562(m, at)
	a = m.M
	if a9 == 0 {
		aE = y
		aF = K
		goto r
	}
	o = a9
	goto S
aw:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
aG:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto W
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	be = c + 68
	O = aw
	D = ax
	bf = 2
	goto ax
at:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		aq = bz
		goto g
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	aq = bB
	goto g
aq:
	dR = m.Env.PyObject_GetAttr(m, q, bC)
	a = m.M
	r = dR
	goto ar
as:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto X
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = m.G28
	if dS == dT {
		goto aH
	}
	E = 0
	bL = c + 72
	P = r
	bM = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	dU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dU
	f = Fn8545(m, P, bL, bM)
	a = m.M
	if E == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto Y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	if f != 0 {
		goto aJ
	}
	e = 828
	goto a
aH:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bH + 1
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bI + 1
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto Z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	E = aH
	bL = c + 68
	P = aG
	bM = 2
	goto aI
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G20
	if bR == dV {
		goto aM
	}
	dW = m.G21
	if bR != dW {
		goto aN
	}
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS <= 1073741823 {
		goto aO
	}
	u = f
	F = 0
	goto P
aa:
	if 1073741823 < aI {
		n = ac
		z = ad
		t = ae
		goto e
	}
	bX = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		n = ac
		z = ad
		t = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = ac
	z = ad
	t = ae
	goto e
aN:
	bV = 828
	ab = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ab != 0 {
		goto aP
	}
	v = f
	w = bV
	x = 0
	goto d
aO:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	bU = 0
	aI = bT
	ac = f
	ad = bU
	ae = bU
	goto aa
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	if bW == 0 {
		v = f
		w = bV
		x = ab
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = dY
	ac = ab
	ad = -1
	ae = bW
	goto aa
Q:
	*(*int32)(unsafe.Add(a, uint32(aL))) = b1 + 1
	aM = aL
	goto R
ap:
	if bY <= F {
		G = u
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u+F<<2+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		aM = aK
		goto R
	}
	aL = aK
	b1 = b0
	goto Q
M:
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d8
	d9 = m.G1
	ea = m.G13
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+52105, c+64)
	a = m.M
	e = 834
	goto a
I:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	V = cK
	W = cM
	goto h
al:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aQ
	}
	v = d
	w = 829
	x = g
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cD + 1
	S = aQ
	T = cC
	goto H
aR:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA + 1
aS:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= cB {
		S = aP
		T = ai
		goto H
	}
	aQ = aP
	cC = ai
	cD = cB
	goto G
F:
	if R < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	ei = m.G1
	ej = m.G38
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+88972, c+16)
	a = m.M
	v = d
	w = 829
	x = g
	goto d
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw == 2 {
		goto aR
	}
	R = cw
	goto F
aT:
	cx = 829
	if R < 0 {
		v = d
		w = cx
		x = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	cy = m.G1
	if R == 1 {
		goto aU
	}
	cz = 18628
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cy + cz
	em = m.G38
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, cy+37992, c+32)
	a = m.M
	v = d
	w = cx
	x = g
	goto d
aU:
	cz = 89434
	goto aV
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	ep = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ep)+112))
	s = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if s == 0 {
		c1 = 0
		goto A
	}
	U = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U == 0 {
		c1 = 1
		goto A
	}
	eq = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	er = Fn8715(m, eq, 2)
	a = m.M
	if !(0 <= er) {
		aU = U
		aV = h
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		V = U
		W = s
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		V = U
		W = s
		goto h
	}
	cK = U
	cL = h
	cM = s
	goto I
J:
	ex = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	ey = m.G1
	ez = m.G13
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, ey+52105, c)
	a = m.M
	cZ = g
	c0 = I
	goto C
ah:
	c5 = 89434
	goto ai
}
func Fn8814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, df, b, dg, aA, aB, aZ, aC, dh, di, s, ac, dj, dk, dl, ad int32
	var a0, w, a1, dm, aD, dn, K, a2, do, ae, dp, dq, dr, a3, a4, a5 int32
	var a6, ds, dt, du, aE, dv, aF, L, a7, dw, dx, a8, dy, aG, dz, N int32
	var a9, ba, dA, dB, dC, bb, n, dD, bc, dE, bd, dF, dG, e, be, bf int32
	var bg, dH, aH, dI, O, bh, bi, dJ, dK, dL, bj, o, dM, bk, dN, bl int32
	var dO, dP, x, bm, bn, dQ, dR, aI, aJ, bo, bp, bq, br, bs, y, P int32
	var bt, dS, dT, z, bu, bv, bw, bx, by, bz, bA, bB, dU, dV, dW, bC int32
	var bD, bE, bF, dX, aK, dY, Q, bG, bH, dZ, d0, d1, bI, p, d2, bJ int32
	var d3, bK, d4, d5, q, bL, bM, d6, d7, aL, aM, bN, bO, bP, bQ, bR int32
	var A, R, bS, c, bT, bU, bV, bW, bX, bY, d8, d9, ea, eb, bZ, b0 int32
	var af, b1, b2, b3, b4, ag, b5, b6, aN, ec, ed, d, b7, b8, b9, ee int32
	var ef, ca, cb, ah, cc, eg, cd, aO, ce, cf, S, eh, ei, ej, ek, cg int32
	var ch, ci, el, em, en, ai, cj, aP, ck, cl, aQ, cm, T, U, cn, co int32
	var g, cp, cq, cr, eo, aR, r, V, ep, eq, cs, ct, cu, cv, cw, f int32
	var l, cx, cy, er, es, aS, cz, cA, aj, B, C, D, E, F, cB, cC int32
	var cD, ak, et, cE, eu, ev, cF, cG, cH, cI, cJ, ew, cK, cL, ex, ey int32
	var ez, aT, al, am, cM, cN, cO, cP, cQ, cR, cS, cT, G, H, I, J int32
	var cU, an, ao, ap, aq, cV, cW, W, X, Y, ar, as, at, cX, cY, au int32
	var cZ, c0, c1, c2, c3, Z, aa, c4, h, i, j, k, c5, aU, aV, aW int32
	var aX, av, aw, ax, ay, c6, c7, t, u, v, c8, c9, da, db, az, dc int32
	var dd, de, ab int32
	var eA int64
	_, _, _, _, _ = dl, dr, ek, en, ez
	aY = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	dg = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	if l3 == aY {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto b
	}
	if aA == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 47295
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 89434
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ae+88888, b+48)
	a = m.M
b:
	de = m.G1
	Fn8555(m, de+47282, 1244, de+2168)
	a = m.M
	ab = 0
f:
	m.G0 = b + 128
	return ab
g:
	if t == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		ab = v
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		ab = v
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		ab = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ab = v
	goto f
t:
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c6 {
		t = aw
		u = ax
		v = ay
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c7
	if c7 != 0 {
		t = aw
		u = ax
		v = ay
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	t = aw
	u = ax
	v = ay
	goto g
u:
	if aU == 0 {
		t = aV
		u = aW
		v = aX
		goto g
	}
	av = aU
	aw = aV
	ax = aW
	ay = aX
	goto t
a:
	c5 = m.G1
	Fn8555(m, c5+47282, k, c5+2168)
	a = m.M
	aU = h
	aV = i
	aW = j
	aX = 0
	goto u
d:
	c4 = 0
	h = Z
	i = c4
	j = c4
	k = aa
	goto a
v:
	Z = 0
	aa = 1247
	goto d
m:
	Z = 0
	aa = 1248
	goto d
w:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	h = cZ
	i = c1
	j = c2
	k = c3
	goto a
x:
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		Z = ar
		aa = at
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	au = 0
	if cY != 0 {
		h = ar
		i = au
		j = au
		k = at
		goto a
	}
	cZ = ar
	c0 = as
	c1 = au
	c2 = au
	c3 = at
	goto w
h:
	if Y == 0 {
		Z = W
		aa = X
		goto d
	}
	ar = W
	as = Y
	at = X
	goto x
y:
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		W = an
		X = ap
		Y = aq
		goto h
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		W = an
		X = ap
		Y = aq
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	W = an
	X = ap
	Y = aq
	goto h
z:
	cU = 0
	an = cU
	ao = e
	ap = 1248
	aq = cU
	goto y
A:
	Z = 0
	aa = 1250
	goto d
e:
	if H == 0 {
		W = G
		X = I
		Y = J
		goto h
	}
	an = G
	ao = H
	ap = I
	aq = J
	goto y
B:
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	G = cP
	H = cR
	I = cS
	J = cT
	goto e
af:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	cO = 1252
	if cN != 0 {
		G = c
		H = al
		I = cO
		J = am
		goto e
	}
	cP = c
	cQ = r
	cR = al
	cS = cO
	cT = am
	goto B
ag:
	h = c
	i = 0
	j = aT
	k = 1252
	goto a
C:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if cM <= 1073741823 {
		goto af
	}
	G = c
	H = al
	I = 1252
	J = am
	goto e
D:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ew = Fn8717(m)
	a = m.M
	if ew != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	cK = m.G1
	if r != 0 {
		goto ai
	}
	cL = 18628
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK + cL
	ex = m.G38
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, cK+37992, b+32)
	a = m.M
ah:
	aT = 0
	if r == aT {
		goto ag
	}
	al = aT
	am = 0
	goto C
ak:
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto al
	}
	h = c
	i = bX
	j = 0
	k = 1254
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = aS
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = l
	av = c
	aw = f
	ax = l
	ay = aj
	goto t
i:
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		h = B
		i = D
		j = E
		k = F
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC == 0 {
		cZ = B
		c0 = C
		c1 = D
		c2 = E
		c3 = F
		goto w
	}
	h = B
	i = D
	j = E
	k = F
	goto a
F:
	if b5 == 0 {
		goto ak
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
ao:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ed, b+112, int32(-2147483647), aN)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if d != 0 {
		goto ap
	}
	h = c
	i = aN
	j = 0
	k = 1252
	goto a
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b1 <= 1073741823 {
		goto aq
	}
	b2 = 0
	G = b2
	H = e
	I = 1248
	J = b2
	goto e
c:
	bF = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[72])))
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79])))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aK, dY)
	a = m.M
	if Q == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		p = Q
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG + 1
	p = Q
I:
	d2 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[81])))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bK == 0 {
		goto as
	}
	d4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, p, bJ)
	a = m.M
	q = d4
at:
	if q != 0 {
		goto au
	}
	ar = 0
	as = p
	at = 1250
	goto x
n:
	a8 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[72])))
	aG = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[82])))
	dz = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aG, dz)
	a = m.M
	if N == 0 {
		goto av
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		n = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a9 + 1
	n = N
J:
	dD = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[83])))
	dE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bd == 0 {
		goto aw
	}
	dF = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, n, bc)
	a = m.M
	e = dF
ax:
	if e == 0 {
		af = n
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bg = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[72])))
	aH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	dI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aH, dI)
	a = m.M
	if O == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		o = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
	o = O
L:
	dM = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[84])))
	dN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bl == 0 {
		goto az
	}
	dO = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, bk)
	a = m.M
	x = dO
aA:
	if x == 0 {
		af = o
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G28
	if dQ == dR {
		goto aB
	}
	bs = b + 116
	y = 0
	P = e
	bt = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	z = Fn8545(m, P, bs, bt)
	a = m.M
	if y == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	if z == 0 {
		goto m
	}
	bA = 0
	bB = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[72])))
	dV = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[79])))
	dW = m.Env.PyDict_SetItem(m, dU, dV, z)
	a = m.M
	if bA <= dW {
		goto aD
	}
	bC = 0
	B = bA
	C = z
	D = bC
	E = bC
	F = 1248
	goto i
P:
	if 1073741823 < aF {
		goto Q
	}
	a7 = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	dw = m.G5
	if L == dw {
		goto n
	}
	goto c
aE:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aF
	}
	ds = m.G15
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a6, dt)
	a = m.M
	if du == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aE = Fn8562(m, aD)
	a = m.M
	if aE == 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = dv
	L = aE
	goto P
aG:
	a5 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	aF = a5
	L = K
	goto P
aH:
	if s == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	a1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[72])))
	aD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[79])))
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aD, dn)
	a = m.M
	if K == 0 {
		goto aE
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a2 < 1073741824 {
		goto aG
	}
	do = m.G5
	if K == do {
		goto n
	}
	goto c
r:
	if l2 != 1 {
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	w = ad
	goto p
s:
	aC = 0
	dh = m.G1
	di = Fn8685(m, l3, l1+l2<<2, b+112, aC, b+108, l2, aA, dh+47295, aC)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di < aC {
		goto aH
	}
	if l2 != 0 {
		w = s
		goto p
	}
	if s != 0 {
		w = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac + 47295
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac + 89434
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ac+88888, b+80)
	a = m.M
	goto b
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aZ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	goto s
Q:
	dx = m.G5
	if L != dx {
		goto c
	}
	goto n
av:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aK
	}
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, ba, dB)
	a = m.M
	if dC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bb = Fn8562(m, aG)
	a = m.M
	if bb == 0 {
		goto m
	}
	n = bb
	goto J
aw:
	dG = m.Env.PyObject_GetAttr(m, n, bc)
	a = m.M
	e = dG
	goto ax
ay:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aL
	}
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bi, dK)
	a = m.M
	if dL == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bj = Fn8562(m, aH)
	a = m.M
	if bj == 0 {
		goto z
	}
	o = bj
	goto L
az:
	dP = m.Env.PyObject_GetAttr(m, o, bk)
	a = m.M
	x = dP
	goto aA
aB:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto R
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bs = b + 112
	y = aJ
	P = aI
	bt = 3
	goto aC
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aO
	}
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bH, d0)
	a = m.M
	if d1 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bI = Fn8562(m, aK)
	a = m.M
	if bI == 0 {
		goto A
	}
	p = bI
	goto I
as:
	d5 = m.Env.PyObject_GetAttr(m, p, bJ)
	a = m.M
	q = d5
	goto at
au:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d7 = m.G28
	if d6 == d7 {
		goto aP
	}
	bR = b + 116
	A = 0
	R = q
	bS = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	c = Fn8545(m, R, bR, bS)
	a = m.M
	if A == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	bX = 0
	if c != 0 {
		goto aR
	}
	bY = 0
	h = bY
	i = bX
	j = bY
	k = 1250
	goto a
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bN {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bN + 1
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO + 1
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bR = b + 112
	A = aM
	R = aL
	bS = 2
	goto aQ
aR:
	d8 = m.G11
	if c == d8 {
		goto V
	}
	d9 = m.G12
	if c == d9 {
		goto V
	}
	ea = m.G5
	if c != ea {
		goto aU
	}
V:
	eb = m.G11
	b5 = base.B2i32(c == eb)
	goto F
aU:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bZ <= b0 {
		b5 = b0
		goto F
	}
	h = c
	i = 0
	j = bZ
	k = 1251
	goto a
aq:
	b3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b3
	b4 = 1248
	ag = 0
	if b3 != 0 {
		G = ag
		H = e
		I = b4
		J = ag
		goto e
	}
	cP = ag
	cQ = af
	cR = e
	cS = b4
	cT = ag
	goto B
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G21
	if b9 == ee {
		goto aV
	}
	ef = m.G20
	if b9 != ef {
		goto aW
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca != 2 {
		S = ca
		goto W
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cc {
		cd = cb
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc + 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = eg
aX:
	aO = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ce <= 1073741823 {
		cl = ah
		aQ = aO
		cm = ce
		goto X
	}
	T = ah
	U = aO
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		f = T
		l = U
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co == 0 {
		cu = d
		cv = T
		cw = U
		goto Z
	}
	f = T
	l = U
j:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cx + 1
aY:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aS = m.Env.PyObject_VectorcallMethod(m, es, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if aS != 0 {
		goto aZ
	}
	h = c
	i = f
	j = l
	k = 1253
	goto a
Z:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	f = cv
	l = cw
	goto j
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	r = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto a1
	}
	cH = 0
	goto D
ac:
	cp = 0
	B = c
	C = d
	D = cp
	E = cp
	F = 1252
	goto i
aW:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a0
	}
	goto ac
X:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cm + 1
	T = cl
	U = aQ
	goto Y
a2:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj + 1
a3:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= ck {
		T = ai
		U = aP
		goto Y
	}
	cl = ai
	aQ = aP
	cm = ck
	goto X
W:
	if S < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eh = m.G1
	ei = m.G38
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+88972, b)
	a = m.M
	goto ac
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cf == 2 {
		goto a2
	}
	S = cf
	goto W
a4:
	cg = 0
	if S < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ch = m.G1
	if S == 1 {
		goto a6
	}
	ci = 18628
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ch + ci
	el = m.G38
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ch+37992, b+16)
	a = m.M
a5:
	B = c
	C = d
	D = cg
	E = 0
	F = 1252
	goto i
a6:
	ci = 89434
	goto a7
a1:
	V = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if V == 0 {
		cH = 1
		goto D
	}
	ep = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eq = Fn8715(m, ep, 2)
	a = m.M
	if eq < 0 {
		al = V
		am = g
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		f = r
		l = V
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		f = r
		l = V
		goto j
	}
	cu = g
	cv = r
	cw = V
	goto Z
aZ:
	aj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aj != 0 {
		goto am
	}
	B = c
	C = aS
	D = f
	E = l
	F = 1253
	goto i
al:
	et = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < cE {
		goto a8
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = cE + 1
a8:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = ev
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cF + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = w
	cG = 0
	aU = c
	aV = cG
	aW = cG
	aX = ak
	goto u
ai:
	cL = 89434
	goto aj
}
func Fn8822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, df, b, dg, az, aA, aZ, aB, dh, di, p, ac, dj, dk, dl, ad int32
	var a0, h, a1, a2, dm, aC, dn, I, a3, do, ae, dp, dq, dr, a4, a5 int32
	var a6, a7, ds, dt, du, aD, dv, aE, J, a8, dw, dx, a9, dy, aF, dz int32
	var K, ba, bb, dA, dB, dC, bc, j, dD, bd, dE, be, dF, dG, f, bf int32
	var bg, bh, dH, aG, dI, L, bi, bj, dJ, dK, dL, bk, k, dM, bl, dN int32
	var bm, dO, dP, y, bn, bo, dQ, dR, aH, aI, bp, bq, br, bs, bt, z int32
	var N, bu, dS, dT, A, bv, bw, bx, by, bz, bA, bB, bC, dU, dV, dW int32
	var bD, bE, bF, dX, aJ, dY, O, bG, bH, dZ, d0, d1, bI, l, d2, bJ int32
	var d3, bK, d4, d5, n, bL, bM, d6, d7, aK, aL, bN, bO, bP, bQ, bR int32
	var B, P, bS, c, bT, bU, bV, bW, d8, d9, ea, eb, bX, bY, af, bZ int32
	var b0, b1, b2, ag, b3, b4, aM, ec, ed, d, b5, b6, b7, ee, ef, b8 int32
	var b9, ah, ca, eg, cb, aN, cc, cd, Q, eh, ei, ej, ek, ce, cf, cg int32
	var el, em, en, ai, ch, aO, ci, cj, aP, ck, R, S, cl, cm, g, cn int32
	var co, eo, aQ, o, T, ep, eq, cp, cq, cr, cs, ct, i, e, cu, cv int32
	var er, es, et, eu, cw, cx, aj, cy, cz, cA, cB, cC, ev, cD, cE, ew int32
	var ex, ey, aR, ak, al, cF, cG, cH, cI, cJ, cK, cL, cM, C, D, E int32
	var F, q, r, s, cN, cO, cP, cQ, G, aS, am, cR, ez, cS, eA, eB int32
	var cT, an, ao, ap, aq, cU, cV, U, V, W, ar, as, at, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, t, u, v, aT, c4, X, Y, Z, aa, c5, aU int32
	var aV, aW, aX, au, av, aw, ax, c6, c7, w, H, x, c8, c9, da, db int32
	var ay, dc, dd, de, ab int32
	var eC int64
	_, _, _, _, _ = dl, dr, ek, en, ey
	aY = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	dg = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	if l3 == aY {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto b
	}
	if az == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 5051
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 89434
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ae+88888, b+48)
	a = m.M
b:
	de = m.G1
	Fn8555(m, de+5038, 1315, de+2168)
	a = m.M
	ab = 0
g:
	m.G0 = b + 128
	return ab
h:
	if x == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto u
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		ab = w
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dc {
		ab = w
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dd
	if dd != 0 {
		ab = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = w
	goto g
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		w = av
		H = aw
		x = ax
		goto h
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		w = av
		H = aw
		x = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	w = av
	H = aw
	x = ax
	goto h
w:
	if aU == 0 {
		w = aV
		H = aW
		x = aX
		goto h
	}
	au = aU
	av = aV
	aw = aW
	ax = aX
	goto v
d:
	c5 = m.G1
	Fn8555(m, c5+5038, aa, c5+2168)
	a = m.M
	aU = X
	aV = 0
	aW = Y
	aX = Z
	goto w
l:
	c4 = 0
	X = c4
	Y = h
	Z = c4
	aa = aT
	goto d
x:
	aT = 1318
	goto l
m:
	aT = 1319
	goto l
a:
	X = t
	Y = h
	Z = u
	aa = v
	goto d
y:
	t = c2
	u = 0
	v = c3
	goto a
z:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	c2 = cZ
	c3 = c1
	goto y
A:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		t = ar
		u = cW
		v = at
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	if cY != 0 {
		t = ar
		u = cW
		v = at
		goto a
	}
	cZ = ar
	c0 = as
	c1 = at
	goto z
i:
	if W == 0 {
		c2 = U
		c3 = V
		goto y
	}
	ar = U
	as = W
	at = V
	goto A
B:
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cU {
		U = an
		V = ap
		W = aq
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cV
	if cV != 0 {
		U = an
		V = ap
		W = aq
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = an
	V = ap
	W = aq
	goto i
C:
	cT = 0
	an = cT
	ao = f
	ap = 1319
	aq = cT
	goto B
n:
	aT = 1321
	goto l
D:
	am = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if am != 0 {
		goto aj
	}
	X = c
	Y = G
	Z = aS
	aa = 1326
	goto d
E:
	t = c
	u = cQ
	v = 1323
	goto a
e:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		t = q
		u = cN
		v = s
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP == 0 {
		cZ = q
		c0 = r
		c1 = s
		goto z
	}
	t = q
	u = cN
	v = s
	goto a
f:
	if D == 0 {
		U = C
		V = E
		W = F
		goto i
	}
	an = C
	ao = D
	ap = E
	aq = F
	goto B
F:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	C = cI
	D = cK
	E = cL
	F = cM
	goto f
G:
	if b3 != 0 {
		goto ak
	}
	G = h
	aS = 0
	goto D
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ <= 1073741823 {
		goto al
	}
	b0 = 0
	C = b0
	D = f
	E = 1319
	F = b0
	goto f
c:
	bF = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[72])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[88])))
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aJ, dY)
	a = m.M
	if O == 0 {
		goto am
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		l = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bG + 1
	l = O
I:
	d2 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[89])))
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bK == 0 {
		goto an
	}
	d4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, l, bJ)
	a = m.M
	n = d4
ao:
	if n != 0 {
		goto ap
	}
	ar = 0
	as = l
	at = 1321
	goto A
o:
	a9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[72])))
	aF = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[82])))
	dz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aF, dz)
	a = m.M
	if K == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		j = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
	j = K
J:
	dD = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[83])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if be == 0 {
		goto ar
	}
	dF = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	f = dF
as:
	if f == 0 {
		af = j
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bh = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[72])))
	aG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[82])))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aG, dI)
	a = m.M
	if L == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		k = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	k = L
L:
	dM = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[84])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bm == 0 {
		goto au
	}
	dO = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, k, bl)
	a = m.M
	y = dO
av:
	if y == 0 {
		af = k
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = m.G28
	if dQ == dR {
		goto aw
	}
	bt = b + 116
	z = 0
	N = f
	bu = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	A = Fn8545(m, N, bt, bu)
	a = m.M
	if z == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	if A == 0 {
		goto m
	}
	bB = 0
	bC = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[72])))
	dV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[88])))
	dW = m.Env.PyDict_SetItem(m, dU, dV, A)
	a = m.M
	if bB <= dW {
		goto ay
	}
	q = bB
	r = A
	s = 1319
	goto e
P:
	if 1073741823 < aE {
		goto Q
	}
	a8 = aE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a8
	if a8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	dw = m.G5
	if J == dw {
		goto o
	}
	goto c
az:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aA
	}
	ds = m.G15
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a7, dt)
	a = m.M
	if du == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aD = Fn8562(m, aC)
	a = m.M
	if aD == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = dv
	J = aD
	goto P
aB:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	aE = a6
	J = I
	goto P
aC:
	if p == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
aD:
	a2 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
	aC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	dn = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aC, dn)
	a = m.M
	if I == 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a3 < 1073741824 {
		goto aB
	}
	do = m.G5
	if I == do {
		goto o
	}
	goto c
s:
	if l2 != 1 {
		goto ai
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	h = ad
	goto q
t:
	aB = 0
	dh = m.G1
	di = Fn8685(m, l3, l1+l2<<2, b+112, aB, b+108, l2, az, dh+5051, aB)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di < aB {
		goto aC
	}
	if l2 != 0 {
		h = p
		goto q
	}
	if p != 0 {
		h = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac + 5051
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac + 89434
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ac+88888, b+80)
	a = m.M
	goto b
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto t
Q:
	dx = m.G5
	if J != dx {
		goto c
	}
	goto o
aq:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aG
	}
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bb, dB)
	a = m.M
	if dC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bc = Fn8562(m, aF)
	a = m.M
	if bc == 0 {
		goto m
	}
	j = bc
	goto J
ar:
	dG = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	f = dG
	goto as
at:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aH
	}
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bj, dK)
	a = m.M
	if dL == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bk = Fn8562(m, aG)
	a = m.M
	if bk == 0 {
		goto C
	}
	k = bk
	goto L
au:
	dP = m.Env.PyObject_GetAttr(m, k, bl)
	a = m.M
	y = dP
	goto av
aw:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq + 1
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bt = b + 112
	z = aI
	N = aH
	bu = 3
	goto ax
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
am:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aK
	}
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bH, d0)
	a = m.M
	if d1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bI = Fn8562(m, aJ)
	a = m.M
	if bI == 0 {
		goto n
	}
	l = bI
	goto I
an:
	d5 = m.Env.PyObject_GetAttr(m, l, bJ)
	a = m.M
	n = d5
	goto ao
ap:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d7 = m.G28
	if d6 == d7 {
		goto aL
	}
	bR = b + 116
	B = 0
	P = n
	bS = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	c = Fn8545(m, P, bR, bS)
	a = m.M
	if B == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto r
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if c == 0 {
		goto n
	}
	d8 = m.G11
	if c == d8 {
		goto U
	}
	d9 = m.G12
	if c == d9 {
		goto U
	}
	ea = m.G5
	if c != ea {
		goto aN
	}
U:
	eb = m.G11
	b3 = base.B2i32(c == eb)
	goto G
aL:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bN + 1
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO + 1
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bR = b + 112
	B = aL
	P = aK
	bS = 2
	goto aM
aN:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bX <= bY {
		b3 = bY
		goto G
	}
	t = c
	u = bX
	v = 1322
	goto a
al:
	b1 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b1
	b2 = 1319
	ag = 0
	if b1 != 0 {
		C = ag
		D = f
		E = b2
		F = ag
		goto f
	}
	cI = ag
	cJ = af
	cK = f
	cL = b2
	cM = ag
	goto F
ak:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aQ:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ed, b+112, int32(-2147483647), aM)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if d == 0 {
		cQ = aM
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G21
	if b7 == ee {
		goto aR
	}
	ef = m.G20
	if b7 != ef {
		goto aS
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 != 2 {
		Q = b8
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ca {
		cb = b9
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca + 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = eg
aT:
	aN = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cc <= 1073741823 {
		cj = ah
		aP = aN
		ck = cc
		goto Y
	}
	R = ah
	S = aN
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		i = R
		e = S
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm == 0 {
		cr = d
		cs = R
		ct = S
		goto aa
	}
	i = R
	e = S
j:
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	er = m.G11
	if e == er {
		goto ac
	}
	es = m.G12
	if e == es {
		goto ac
	}
	et = m.G5
	if e != et {
		goto aU
	}
ac:
	eu = m.G11
	cx = base.B2i32(e == eu)
aV:
	if cx == 0 {
		G = i
		aS = e
		goto D
	}
	aj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aj != 0 {
		goto aW
	}
	X = c
	Y = i
	Z = e
	aa = 1325
	goto d
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if cF <= 1073741823 {
		goto aX
	}
	C = c
	D = ak
	E = 1323
	F = al
	goto f
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	ev = Fn8717(m)
	a = m.M
	if ev != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	cD = m.G1
	if o != 0 {
		goto aZ
	}
	cE = 18628
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD + cE
	ew = m.G38
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cD+37992, b+32)
	a = m.M
aY:
	aR = 0
	if o == aR {
		cQ = aR
		goto E
	}
	ak = aR
	al = 0
	goto ad
aa:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	i = cs
	e = ct
	goto j
aS:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a1
	}
	q = c
	r = d
	s = 1323
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(aP))) = ck + 1
	R = cj
	S = aP
	goto Z
a2:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch + 1
a3:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= ci {
		R = ai
		S = aO
		goto Z
	}
	cj = ai
	aP = aO
	ck = ci
	goto Y
X:
	if Q < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eh = m.G1
	ei = m.G38
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+88972, b)
	a = m.M
	q = c
	r = d
	s = 1323
	goto e
aR:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd == 2 {
		goto a2
	}
	Q = cd
	goto X
a4:
	ce = 1323
	if Q < 0 {
		q = c
		r = d
		s = ce
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	cf = m.G1
	if Q == 1 {
		goto a5
	}
	cg = 18628
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cf + cg
	el = m.G38
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, cf+37992, b+16)
	a = m.M
	q = c
	r = d
	s = ce
	goto e
a5:
	cg = 89434
	goto a6
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto ag
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	o = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if o == 0 {
		cA = 0
		goto ae
	}
	T = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if T == 0 {
		cA = 1
		goto ae
	}
	ep = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eq = Fn8715(m, ep, 2)
	a = m.M
	if eq < 0 {
		ak = T
		al = g
		goto ad
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		i = o
		e = T
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		i = o
		e = T
		goto j
	}
	cr = g
	cs = o
	ct = T
	goto aa
aU:
	cw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto aV
	}
	X = c
	Y = i
	Z = e
	aa = 1324
	goto d
aW:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cy + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = i
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = e
	au = c
	av = aj
	aw = i
	ax = e
	goto v
aZ:
	cE = 89434
	goto a0
aX:
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	cH = 1323
	if cG != 0 {
		C = c
		D = ak
		E = cH
		F = al
		goto f
	}
	cI = c
	cJ = o
	cK = ak
	cL = cH
	cM = al
	goto F
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = G
	ez = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < cS {
		goto ba
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = cS + 1
ba:
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = eB
	aU = c
	aV = am
	aW = G
	aX = aS
	goto w
}
func Fn9078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, cS, b, aV, cT, ao, cU, H, aW, cV, cW, aX, aY, aZ, cX, cY int32
	var cZ, a0, V, c0, I, ap, a1, c1, c2, a2, c3, c4, a3, aq, c5, ar int32
	var c6, J, a4, a5, c7, c8, c9, a6, as, at, da, au, db, K, a7, a8 int32
	var dc, dd, de, a9, av, p, ba, df, aw, dg, L, bb, bc, dh, di, dj int32
	var bd, ax, be, bf, ay, N, u, dk, g, bg, bh, bi, bj, bk, dl, dm int32
	var bl, bm, bn, bo, W, v, w, bp, dn, bq, do, az, X, Y, Z, br int32
	var e, aa, O, bs, bt, d, f, dp, dq, bu, dr, aA, bv, aB, bw, bx int32
	var aC, ab, aD, by, ds, dt, du, bz, bA, dv, dw, dx, q, bB, dy, dz int32
	var z, A, dA, dB, r, bC, bD, bE, bF, ac, bG, dC, dD, bH, dE, dF int32
	var dG, dH, ad, dI, dJ, bI, bJ, bK, bL, bM, c, l, bN, bO, aE, dK int32
	var aF, x, dL, bP, aG, bQ, aH, bR, dM, B, n, o, bS, dN, dO, aI int32
	var aJ, bT, bU, aK, aL, bV, bW, ae, af, bX, P, ag, s, bY, bZ, b0 int32
	var b1, b2, b3, dP, dQ, dR, ah, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var dS, aM, dT, Q, cd, dU, ce, cf, aN, cg, ch, aO, ci, cj, ck, ai int32
	var cl, cm, cn, aj, co, cp, cq, cr, cs, ct, cu, cv, cw, dV, dW, dX int32
	var ak, dY, aP, R, cx, dZ, d0, cy, d1, aQ, d2, S, cz, cA, d3, d4 int32
	var d5, aR, t, d6, d7, cB, d8, d9, cC, cD, cE, cF, cG, cH, ea, aS int32
	var eb, T, cI, cJ, ec, ed, ee, cK, aT, C, D, E, U, cL, cM, cN int32
	var cO, aU, h, i, j, k, ef, eg, cP, al, am, F, G, cQ, cR, y int32
	_ = dH
	an = 0
	cS = m.G0
	b = cS - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	aV = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[91])))
	ao = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[92])))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ao, cU)
	a = m.M
	if H == an {
		goto Y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW < 1073741824 {
		goto Z
	}
	cV = m.G5
	cW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[91])))
	if H != cV {
		aq = aX
		goto h
	}
	at = aX
v:
	da = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[93])))
	db = *(*int32)(unsafe.Add(a, uint32(au)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, at, au, db)
	a = m.M
	if K == 0 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a7 + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	p = K
ac:
	ba = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[91])))
	aw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[94])))
	dg = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, df, aw, dg)
	a = m.M
	if L == 0 {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bb + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	bf = L
af:
	ay = 0
	N = 714
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u == ay {
		C = ay
		D = p
		E = N
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bf
	g = m.Env.PyNumber_Add(m, p, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		h = ay
		i = p
		j = N
		k = u
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = m.G20
	if bk == dl {
		goto ag
	}
	dm = m.G21
	if bk != dm {
		goto ah
	}
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl <= 1073741823 {
		goto ai
	}
	e = g
	aa = 0
	O = 0
i:
	bs = 16
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	d = bt
	f = aa
b:
	if O != 0 {
		goto aj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp != dq {
		goto ak
	}
	if bu <= f {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(dr+f<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bv < 1073741824 {
		bx = bv
		aC = aA
		goto y
	}
	ab = aA
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	c = ab
	l = f + 1
al:
	if d == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aF = dK
am:
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	if x == 0 {
		goto an
	}
	dL = m.G5
	if x != dL {
		goto ao
	}
an:
	bP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bP != 0 {
		aF = bP
		goto am
	}
	aG = 0
	B = aG
	n = aG
	o = aG
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = m.G28
	if dN != dO {
		ae = -2147483648
		af = b + bs
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bT + 1
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	aK = 1
	aL = b + 12
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		ae = aK
		af = aL
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		ae = aK
		af = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = aK
	af = aL
k:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bX
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = Fn8850(m, ag, af, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if P == bX {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	if s == b2 {
		goto g
	}
	b3 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[91])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[92])))
	dR = m.Env.PyDict_SetItem(m, dP, dQ, s)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if dR < 0 {
		goto at
	}
	if 1073741823 < ah {
		goto B
	}
	b4 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	if n == b5 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	cc = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[91])))
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[92])))
	dT = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aM, dT)
	a = m.M
	if Q == 0 {
		goto au
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cd < 1073741824 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dU = m.G5
	if Q == dU {
		d = c
		f = l
		goto b
	}
C:
	cy = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[91])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aQ, d2)
	a = m.M
	if S == 0 {
		goto aw
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cz + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	t = S
ay:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[95])))
	cB = Fn8970(m, d7, t)
	a = m.M
	if cB < 0 {
		aU = t
		goto p
	}
	if cB != 0 {
		goto az
	}
	cD = 0
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	if cD == cG {
		d = c
		f = l
		goto b
	}
	cH = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[91])))
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[92])))
	eb = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aS, eb)
	a = m.M
	if T == 0 {
		goto aB
	}
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cI {
		U = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cI + 1
	U = T
E:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if cL <= 1073741823 {
		goto aC
	}
	F = c
	G = U
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		y = G
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cR
	if cR != 0 {
		y = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = G
e:
	m.G0 = b + 32
	return y
r:
	if al == 0 {
		y = am
		goto e
	}
	F = al
	G = am
	goto q
a:
	Fn8835(m, i)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8835(m, ef)
	a = m.M
	Fn8835(m, k)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn8835(m, eg)
	a = m.M
	cP = m.G1
	Fn8860(m, cP+53093, j, cP+2241)
	a = m.M
	al = h
	am = 0
	goto r
p:
	h = c
	i = aU
	j = 719
	k = e
	goto a
F:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO
	aU = cO
	goto p
G:
	h = c
	i = 0
	j = cN
	k = e
	goto a
H:
	cN = 719
	goto G
d:
	h = C
	i = D
	j = E
	k = 0
	goto a
I:
	if 1073741823 < az {
		e = X
		aa = Y
		O = Z
		goto i
	}
	br = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		e = X
		aa = Y
		O = Z
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = X
	aa = Y
	O = Z
	goto i
aD:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	if bq != 0 {
		goto aE
	}
	h = 0
	i = bo
	j = N
	k = W
	goto a
c:
	bp = 0
	h = bp
	i = v
	j = w
	k = bp
	goto a
h:
	c5 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[92])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, aq, ar, c6)
	a = m.M
	if J == 0 {
		goto aF
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		y = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
	y = J
	goto e
J:
	if 1073741823 < ap {
		goto K
	}
	a1 = ap + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c1 = m.G5
	c2 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[91])))
	if I == c1 {
		at = a2
		goto v
	}
	aq = a2
	goto h
Y:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto L
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aZ, cY)
	a = m.M
	if cZ != 0 {
		goto aG
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	v = a0
	w = 711
	goto c
Z:
	aY = aW + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	I = H
	ap = aY
	goto J
L:
	V = Fn8866(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if V != 0 {
		goto aH
	}
	v = 0
	w = 711
	goto c
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aH:
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	I = V
	ap = c0
	goto J
K:
	c3 = m.G5
	c4 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	if I == c3 {
		at = a3
		goto v
	}
	aq = a3
	goto h
aF:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto M
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, a5, c8)
	a = m.M
	if c9 != 0 {
		goto aI
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6
	v = a6
	w = 712
	goto c
M:
	as = Fn8866(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	if as != 0 {
		y = as
		goto e
	}
	v = 0
	w = 712
	goto c
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aa:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto N
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a8, dd)
	a = m.M
	if de != 0 {
		goto aJ
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	v = a9
	w = 714
	goto c
N:
	av = Fn8866(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	if av != 0 {
		p = av
		goto ac
	}
	v = 0
	w = 714
	goto c
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
ad:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto O
	}
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bc, di)
	a = m.M
	if dj != 0 {
		goto aK
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	be = bd
aL:
	h = 0
	i = p
	j = 714
	k = be
	goto a
O:
	ax = Fn8866(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	if ax != 0 {
		bf = ax
		goto af
	}
	be = 0
	goto aL
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ah:
	bo = 0
	W = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if W != 0 {
		goto aD
	}
	v = bo
	w = N
	goto c
ai:
	bm = bl + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	bn = 0
	az = bm
	X = g
	Y = bn
	Z = bn
	goto I
aE:
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	az = do
	X = W
	Y = -1
	Z = bq
	goto I
f:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[96])))
	if dw == 0 {
		goto aM
	}
	dx = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bB + 1
aN:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[92])))
	z = Fn8848(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = 721
	if z == 0 {
		C = d
		D = q
		E = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = m.Env.PyObject_VectorcallMethod(m, dB, b+12, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	if r == ac {
		C = d
		D = ac
		E = A
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dC = m.G10
	if bG == dC {
		goto S
	}
	dD = m.G5
	if r == dD {
		goto S
	}
	bH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = m.G13
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, bH+18399, b)
	a = m.M
	h = d
	i = ac
	j = A
	k = r
	goto a
aj:
	aD = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	if aD != 0 {
		c = aD
		l = f
		goto al
	}
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto f
	}
	ds = m.G37
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = Fn8887(m, by, dt)
	a = m.M
	if du != 0 {
		goto aO
	}
	h = d
	i = 0
	j = N
	k = e
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bx + 1
	ab = aC
	goto z
ak:
	if bu <= f {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+bs+f<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bw {
		ab = aB
		goto z
	}
	bx = bw
	aC = aB
	goto y
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aM:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		al = d
		am = bK
		goto r
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	al = d
	am = bM
	goto r
S:
	ad = 0
	dI = m.G50
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	Fn8897(m, dJ, r, ad)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		C = d
		D = ad
		E = A
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		C = d
		D = ad
		E = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	C = d
	D = ad
	E = A
	goto d
ao:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
aP:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bR + 1
aQ:
	dM = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	B = x
	n = aH
	o = dM
	goto ap
T:
	if 1073741823 < aP {
		goto U
	}
	cx = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dZ = m.G5
	if R == dZ {
		d = c
		f = l
		goto b
	}
	goto C
au:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto aR
	}
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, cw, dW)
	a = m.M
	if dX == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	ak = Fn8866(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	if ak == 0 {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ak)))
	aP = dY
	R = ak
	goto T
av:
	cv = cd + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv
	aP = cv
	R = Q
	goto T
g:
	cf = m.G1
	Fn8860(m, cf+53093, 716, cf+2241)
	a = m.M
	Fn8861(m, aE, b+24, b+20, b+28)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ai == ck {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	cn = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = B
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = co
	if aj == co {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto u
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if o == 0 {
		d = c
		f = l
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		d = c
		f = l
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		d = c
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = c
	f = l
	goto b
at:
	if 1073741823 < ah {
		goto g
	}
	ce = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d0 = m.G5
	if R == d0 {
		d = c
		f = l
		goto b
	}
	goto C
aw:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto aS
	}
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, cA, d4)
	a = m.M
	if d5 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	aR = Fn8866(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	if aR == 0 {
		goto H
	}
	t = aR
	goto ay
az:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[99])))
	cC = Fn8971(m, t, d9)
	a = m.M
	if cC < 0 {
		aU = t
		goto p
	}
	cD = cC
	goto aA
aB:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto X
	}
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, cJ, ed)
	a = m.M
	if ee != 0 {
		goto aT
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK
	h = c
	i = cK
	j = 720
	k = e
	goto a
X:
	aT = Fn8866(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	if aT != 0 {
		U = aT
		goto E
	}
	cN = 720
	goto G
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aC:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		F = c
		G = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = c
	G = U
	goto q
}
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, cN, b, aI, aq, ar, aJ, as, aK, at, aL, cO, cP, C, cQ, aM int32
	var cR, aN, W, aO, cS, aP, cT, aQ, X, aR, cU, aS, cV, Y, aT, aU int32
	var Z, aV, au, av, I, aW, cW, aX, cX, aY, aZ, a0, cY, a1, cZ, a2 int32
	var aa, ab, aw, c0, a3, c1, J, c2, a4, a5, c3, c4, c5, a6, a7, ac int32
	var a8, a9, ad, ba, bb, bc, ae, af, bd, D, u, n, be, bf, bg, c6 int32
	var c7, c8, ax, c9, p, bh, bi, da, db, bj, bk, bl, bm, dc, dd, bn int32
	var de, bo, df, d, w, dg, dh, di, ay, dj, q, bp, bq, br, bs, dk int32
	var dl, bt, bu, bv, bw, dm, dn, bx, do, by, dp, c, x, dq, dr, ds int32
	var az, dt, r, bz, bA, bB, bC, du, dv, bD, bE, bF, bG, dw, dx, bH int32
	var dy, bI, dz, k, l, bJ, dA, dB, E, dC, dD, v, bK, bL, dE, dF int32
	var bM, bN, bO, bP, dG, dH, dI, dJ, aA, y, dK, dL, F, bQ, bR, z int32
	var bS, bT, bU, bV, dM, dN, G, A, bW, bX, bY, bZ, b0, dO, aB, dP int32
	var K, b1, b2, dQ, dR, dS, b3, B, s, b4, b5, b6, b7, b8, dT, aC int32
	var dU, L, b9, ca, dV, dW, dX, cb, o, dY, cc, dZ, cd, d0, d1, t int32
	var ag, ce, d2, d3, aD, aE, cf, cg, ch, ci, cj, ck, N, H, cl, cm int32
	var cn, co, cp, cq, cr, ah, ai, aj, cs, ct, O, P, Q, cu, cv, aF int32
	var aG, aH, e, f, g, h, i, j, cw, ak, R, al, am, S, T, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, an, cH, cI, ao, cJ, cK, ap int32
	var cL, cM, U int32
	var d4, d5 int64
	_, _ = c2, c5
	V = 0
	cN = m.G0
	b = cN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aI = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
	if l3 == V {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq <= -1 {
		goto b
	}
	if aq == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 81802
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	c2 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto ac
	}
	a4 = J + 4318
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 0 {
		goto ae
	}
	a5 = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c3 = m.G13
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, J+88888, b)
	a = m.M
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
f:
	bc = m.G1
	Fn8860(m, bc+81797, 909, bc+2241)
	a = m.M
	U = 0
c:
	m.G0 = b + 64
	return U
g:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = be + 1
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + 1
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
ai:
	c6 = m.G5
	if D != c6 {
		d = D
		w = 0
		goto s
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[102])))
	ax = 0
	c9 = m.G5
	p = Fn8846(m, c8, ax, ax)
	a = m.M
	if p != 0 {
		goto aj
	}
	e = c9
	f = u
	g = n
	h = 0
	i = ax
	j = 919
a:
	cw = m.G1
	Fn8860(m, cw+81797, j, cw+2241)
	a = m.M
	ak = e
	R = 0
	al = f
	am = g
	S = h
	T = i
ak:
	if T == 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cx {
		goto h
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cy
	if cy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	if S == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto t
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cG
	if cG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		U = R
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		U = R
		goto c
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	if cM != 0 {
		U = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	U = R
	goto c
d:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	D = ae
	u = af
	n = bd
	goto g
al:
	if C == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
o:
	switch l2 {
	case 0:
		goto am
	case 1:
		au = 0
		av = V
		goto w
	case 2:
		aU = V
		goto x
	case 3:
		goto an
	default:
		goto ab
	}
p:
	cO = m.G1
	cP = Fn8960(m, l3, l1+l2<<2, b+32, b+48, l2, aq, cO+81802)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cP < 0 {
		goto al
	}
	if C != 0 {
		W = C
		goto ao
	}
	cQ = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aM {
		goto ap
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aM + 1
ap:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	W = aN
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		X = aO
		goto aq
	}
	cS = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aP {
		goto ar
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = aP + 1
ar:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	X = aQ
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		D = W
		u = X
		n = aR
		goto g
	}
	cU = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aS {
		ae = W
		af = X
		goto d
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aS + 1
	ae = W
	af = X
	goto d
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	goto p
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	goto q
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	goto r
y:
	if aw != 0 {
		D = aa
		u = ab
		n = aw
		goto g
	}
	c0 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < a3 {
		ae = aa
		af = ab
		goto d
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = a3 + 1
	ae = aa
	af = ab
	goto d
z:
	cY = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < a1 {
		goto av
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a1 + 1
av:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	aa = aZ
	ab = a2
	aw = a0
	goto y
am:
	cW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aX {
		goto aw
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aX + 1
aw:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = aY
	a0 = 0
	goto z
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	if au == 0 {
		aZ = I
		a0 = av
		goto z
	}
	aa = I
	ab = au
	aw = av
	goto y
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	au = Z
	av = aU
	goto w
an:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	aU = Y
	goto x
ac:
	a4 = J + 5029
	goto ad
ae:
	a5 = 0
	goto af
s:
	dg = m.G5
	if u == dg {
		goto aA
	}
	c = u
	x = w
aB:
	dq = m.G5
	if n != dq {
		k = n
		l = x
		goto A
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[102])))
	az = 0
	dt = m.G5
	r = Fn8846(m, ds, az, az)
	a = m.M
	if r != 0 {
		goto aC
	}
	e = d
	f = c
	g = dt
	h = az
	i = x
	j = 925
	goto a
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bh + 1
aD:
	bi = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	db = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bj = 0
	bk = m.Env.PyObject_VectorcallMethod(m, db, b+32, int32(-2147483646), bj)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	dc = m.G5
	if bk == 0 {
		e = dc
		f = u
		g = n
		h = bj
		i = p
		j = 920
		goto a
	}
	dd = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < bn {
		goto C
	}
	de = m.G5
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = bo
	if bo != 0 {
		goto C
	}
	df = m.G5
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
C:
	d = bk
	w = p
	goto s
aA:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[102])))
	ay = 0
	dj = m.G5
	q = Fn8846(m, di, ay, ay)
	a = m.M
	if q == 0 {
		e = d
		f = dj
		g = n
		h = ay
		i = w
		j = 922
		goto a
	}
	if w == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = br + 1
aE:
	bs = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	bt = 0
	bu = m.Env.PyObject_VectorcallMethod(m, dl, b+32, int32(-2147483646), bt)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	dm = m.G5
	if bu == 0 {
		e = d
		f = dm
		g = n
		h = bt
		i = q
		j = 923
		goto a
	}
	dn = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bx {
		goto E
	}
	do = m.G5
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = by
	if by != 0 {
		goto E
	}
	dp = m.G5
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
E:
	c = bu
	x = q
	goto aB
A:
	bJ = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[105])))
	E = Fn9046(m, d, dB, bJ)
	a = m.M
	if E != 0 {
		goto aF
	}
	e = d
	f = c
	g = k
	h = bJ
	i = l
	j = 927
	goto a
aC:
	if x == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bB + 1
aG:
	bC = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	bD = 0
	bE = m.Env.PyObject_VectorcallMethod(m, dv, b+32, int32(-2147483646), bD)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto F
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	dw = m.G5
	if bE == 0 {
		e = d
		f = c
		g = dw
		h = bD
		i = r
		j = 926
		goto a
	}
	dx = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < bH {
		goto G
	}
	dy = m.G5
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = bI
	if bI != 0 {
		goto G
	}
	dz = m.G5
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
G:
	k = bE
	l = r
	goto A
aF:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[106])))
	v = m.Env.PyNumber_Lshift(m, E, dD)
	a = m.M
	if v != 0 {
		goto aH
	}
	O = E
	P = 0
	Q = 927
H:
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		e = d
		f = c
		g = k
		h = P
		i = l
		j = Q
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cv
	if cv != 0 {
		e = d
		f = c
		g = k
		h = P
		i = l
		j = Q
		goto a
	}
	aF = O
	aG = P
	aH = Q
I:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	e = d
	f = c
	g = k
	h = aG
	i = l
	j = aH
	goto a
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = m.G26
	if dE != dF {
		goto aI
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM&1 == 0 {
		goto aJ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		y = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
	y = c
K:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[108])))
	F = m.Env.PyNumber_Lshift(m, y, dL)
	a = m.M
	if F != 0 {
		goto aK
	}
	ah = y
	ai = v
	aj = 928
aL:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		e = d
		f = c
		g = k
		h = ai
		i = l
		j = aj
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct == 0 {
		aF = ah
		aG = ai
		aH = aj
		goto I
	}
	e = d
	f = c
	g = k
	h = ai
	i = l
	j = aj
	goto a
L:
	if aA != 0 {
		y = aA
		goto K
	}
	e = d
	f = c
	g = k
	h = v
	i = l
	j = 928
	goto a
aI:
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[107])))
	dJ = m.Env.PyNumber_And(m, c, dI)
	a = m.M
	aA = dJ
	goto L
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM&2 == 0 {
		bP = bO
		goto aM
	}
	bP = 1073741824 - bO
aM:
	dG = m.Env.PyLong_FromLong(m, bP&4095)
	a = m.M
	aA = dG
	goto L
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	z = Fn8974(m, v, F, 1)
	a = m.M
	if z == 0 {
		O = F
		P = v
		Q = 928
		goto H
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[109])))
	G = Fn9046(m, k, dN, 0)
	a = m.M
	if G == 0 {
		e = d
		f = c
		g = k
		h = z
		i = l
		j = 929
		goto a
	}
	A = Fn8974(m, z, G, 1)
	a = m.M
	if A == 0 {
		ah = G
		ai = z
		aj = 929
		goto aL
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	b0 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[91])))
	aB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[110])))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aB, dP)
	a = m.M
	if K == 0 {
		goto aN
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		B = K
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b1 + 1
	B = K
R:
	s = Fn8974(m, A, B, 1)
	a = m.M
	if s != 0 {
		goto aO
	}
	O = B
	P = A
	Q = 931
	goto H
S:
	e = d
	f = c
	g = k
	h = A
	i = l
	j = 931
	goto a
aN:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aP
	}
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, b2, dR)
	a = m.M
	if dS == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	b3 = Fn8866(m, aB)
	a = m.M
	if b3 == 0 {
		goto S
	}
	B = b3
	goto R
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	b8 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[91])))
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[111])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aC, dU)
	a = m.M
	if L == 0 {
		goto aQ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		o = L
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b9 + 1
	o = L
V:
	dY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[112])))
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if cd == 0 {
		goto aR
	}
	d0 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, o, cc)
	a = m.M
	t = d0
aS:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto aT
	}
	if 1073741823 < ag {
		goto W
	}
	ce = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d3 = m.G28
	if d2 == d3 {
		goto aU
	}
	cj = b + 36
	ck = -2147483647
	N = t
	H = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	cl = Fn8850(m, N, cj, ck)
	a = m.M
	if H == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto X
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if cl != 0 {
		ak = d
		R = cl
		al = c
		am = k
		S = s
		T = l
		goto ak
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aQ:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto Y
	}
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, ca, dW)
	a = m.M
	if dX != 0 {
		goto aW
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
Y:
	cb = Fn8866(m, aC)
	a = m.M
	if cb != 0 {
		o = cb
		goto V
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aR:
	d1 = m.Env.PyObject_GetAttr(m, o, cc)
	a = m.M
	t = d1
	goto aS
aT:
	if ag <= 1073741823 {
		goto aX
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aU:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cf {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cf + 1
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg + 1
aZ:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cj = b + 32
	ck = 2
	N = aD
	H = aE
	goto aV
aX:
	cq = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	cr = 932
	if cq != 0 {
		e = d
		f = c
		g = k
		h = s
		i = l
		j = cr
		goto a
	}
	aF = o
	aG = s
	aH = cr
	goto I
}
func Fn9727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, a5, w, a6, S, b, i, T, a7, U, V, W, X, x, Y, Z int32
	var a8, a9, n, ba, bb, aa, ab, ac, ad, bc, bd, be, bf, A, ae, o int32
	var B, af, bg, q, ag, ah, bh, bi, ai, aj, ak, y, al, am, j, an int32
	var bj, bk, ao, C, ap, bl, bm, aq, ar, bn, bo, bp, bq, br, bs, bt int32
	var bu, e, as, at, bv, bw, au, r, c, D, av, aw, ax, bx, by, bz int32
	var bA, bB, bC, bD, bE, ay, az, bF, s, t, p, u, aA, aB, bG, bH int32
	var aC, aD, aE, E, aF, aG, d, bI, bJ, bK, aH, F, aI, aJ, aK, bL int32
	var bM, bN, bO, bP, aL, G, bQ, bR, v, aM, k, bS, aN, l, aO, bT int32
	var aP, aQ, aR, aS, aT, aU, z, aV, aW, aX, aY, aZ, H, I, J, K int32
	var L, N, O, bU, bV, bW, bX, f, g, h, a0, a1, P int32
	var bY, bZ float64
	var b0, b1, a2, a3, b2, b3, a4, Q int64
	_ = bX
	R = 0
	a5 = m.G0
	w = a5 - 16
	m.G0 = w
	a6 = m.G1
	S = 737
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto x
	}
	H = R
	I = S
	J = a6 + 82723
i:
	K = 0
	L = H
	N = I
	O = J
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	bU = m.G1
	bV = m.G19
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, bU+48262, w)
	a = m.M
	f = K
	g = L
	h = N
a:
	Fn9445(m, f)
	a = m.M
	Fn9445(m, g)
	a = m.M
	a0 = 0
	Fn9445(m, a0)
	a = m.M
	a1 = m.G1
	Fn9467(m, a1+10165, h, a1+2593)
	a = m.M
	P = a0
k:
	m.G0 = w + 16
	return P
x:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	a7 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == 0 {
		K = i
		L = R
		N = S
		O = a7 + 82263
		goto j
	}
	V = Fn9728(m, U, l1, i)
	a = m.M
	if V == 0 {
		f = i
		g = 0
		h = 737
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if x == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a9 == 0 {
		H = 0
		I = 738
		J = a8 + 82269
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = m.G26
	if ba != bb {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aa&1 == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		o = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	o = n
m:
	B = 0
	af = 738
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = Fn9667(m, bg, o, B)
	a = m.M
	if q == B {
		f = B
		g = o
		h = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[116])))
	ai = Fn9729(m, q, bi)
	a = m.M
	if ai != 0 {
		goto B
	}
	f = q
	g = 0
	h = af
	goto a
o:
	if A != 0 {
		o = A
		goto m
	}
	ae = 0
	f = ae
	g = ae
	h = 738
	goto a
z:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[115])))
	bf = m.Env.PyNumber_And(m, n, be)
	a = m.M
	A = bf
	goto o
A:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa&2 == 0 {
		ad = ac
		goto C
	}
	ad = 1073741824 - ac
C:
	bc = m.Env.PyLong_FromLong(m, ad&255)
	a = m.M
	A = bc
	goto o
B:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	if y == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = m.G26
	bk = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[117])))
	if an != bj {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if C&1 == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
F:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[118])))
	r = bm
	c = j
G:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		p = r
		u = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	p = r
	u = c
q:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[116])))
	aC = Fn9729(m, p, bH)
	a = m.M
	if aC != 0 {
		goto I
	}
	f = p
	g = 0
	h = 739
	goto a
b:
	if s != 0 {
		p = s
		u = t
		goto q
	}
	f = 0
	g = t
	h = 739
	goto a
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw != 0 {
		goto K
	}
	az = ay
L:
	bF = m.Env.PyLong_FromLong(m, az+1)
	a = m.M
	s = bF
	t = c
	goto b
M:
	bC = m.G27
	if at != bC {
		goto N
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bD = m.Env.PyFloat_FromDouble(m, base.F64_add(bZ, float64(1)))
	a = m.M
	s = bD
	t = e
	goto b
c:
	if e != 0 {
		goto O
	}
	as = 0
	f = as
	g = as
	h = 739
	goto a
D:
	bs = m.G27
	if an != bs {
		goto P
	}
	bY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bt = m.Env.PyFloat_FromDouble(m, base.F64_mul(bY, float64(1.34775813e+08)))
	a = m.M
	e = bt
	goto c
E:
	if C&-8 != 8 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C&2 != 0 {
		goto R
	}
	ar = aq
S:
	bn = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ar)*134775813)
	a = m.M
	e = bn
	goto c
Q:
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, j, ao)
	a = m.M
	e = br
	goto c
R:
	ar = 0 - aq
	goto S
P:
	bu = m.Env.PyNumber_Multiply(m, j, ao)
	a = m.M
	e = bu
	goto c
O:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G26
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[118])))
	if at != bv {
		goto M
	}
	r = au
	c = e
	goto G
H:
	aw = D & 2
	ax = int32(uint32(D) >> 3)
	if ax == 1 {
		goto J
	}
	if ax != 2 {
		goto T
	}
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a2 = b0<<30 | b1
	if aw != 0 {
		goto U
	}
	a3 = a2
V:
	bx = m.Env.PyLong_FromLongLong(m, a3+1)
	a = m.M
	s = bx
	t = c
	goto b
T:
	by = m.G26
	bz = *(*int32)(unsafe.Add(a, uint32(by)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	s = bB
	t = c
	goto b
U:
	a3 = 0 - a2
	goto V
N:
	bE = m.Env.PyNumber_Add(m, e, au)
	a = m.M
	s = bE
	t = e
	goto b
K:
	az = 0 - ay
	goto L
I:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G26
	bK = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[119])))
	if bI != bJ {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F&1 == 0 {
		goto W
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		k = d
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	k = d
u:
	bS = m.G1
	aN = 740
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		goto X
	}
	H = k
	I = aN
	J = bS + 82137
	goto i
d:
	if v != 0 {
		k = v
		goto u
	}
	aM = 0
	f = aM
	g = aM
	h = 740
	goto a
Y:
	bR = m.Env.PyLong_FromLong(m, int32(uint32(G)>>24))
	a = m.M
	v = bR
	goto d
g:
	bQ = m.Env.PyNumber_Rshift(m, d, aH)
	a = m.M
	v = bQ
	goto d
W:
	aJ = F & 2
	aK = int32(uint32(F) >> 3)
	if aK == 1 {
		goto Z
	}
	if aK != 2 {
		goto aa
	}
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	a4 = b2<<30 | b3
	if aJ != 0 {
		goto ab
	}
	Q = a4
ac:
	if Q < 0 {
		goto g
	}
	bL = m.Env.PyLong_FromLongLong(m, int64(uint64(Q)>>24))
	a = m.M
	v = bL
	goto d
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ != 0 {
		goto ad
	}
	G = aL
ae:
	if 0 <= G {
		goto Y
	}
	goto g
aa:
	bM = m.G26
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+48))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	bP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	v = bP
	goto d
ab:
	Q = 0 - a4
	goto ac
ad:
	G = 0 - aL
	goto ae
X:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
af:
	bT = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		K = l
		L = k
		N = aN
		O = bT + 82263
		goto j
	}
	aQ = Fn9728(m, aP, k, l)
	a = m.M
	if aQ == 0 {
		f = l
		g = k
		h = 740
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	if z == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		P = aX
		goto k
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	P = aZ
	goto k
}
func Fn9816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, b, ag, cU, ah, ai, aL, aj, aM, ak, aN, al, aO, cV, cW, aP int32
	var cX, aQ, cY, aR, am, aS, cZ, aT, c0, aU, an, aV, c1, aW, c2, aX int32
	var ao, c3, J, c4, c5, c6, K, aY, aZ, u, L, a0, a1, N, a2, a3 int32
	var a4, O, a5, ap, aq, ar, as, a6, c7, a7, c8, a8, at, c9, a9, da int32
	var ba, au, db, bb, dc, bc, d, t, P, e, bd, be, dd, bf, av, de int32
	var df, bg, bh, bi, dg, v, dh, bj, bk, bl, di, dj, dk, Q, bm, bn int32
	var R, bo, bp, S, bq, br, bs, dl, bt, dm, bu, dn, c, do, bv, dp int32
	var T, dq, h, bw, bx, dr, ds, dt, du, dv, by, i, dw, bz, dx, bA int32
	var dy, dz, q, U, bB, dA, dB, aw, ax, bC, bD, bE, bF, B, w, bG int32
	var bH, bI, V, bJ, bK, bL, bM, dC, dD, bN, dE, bO, bP, bQ, dF, dG int32
	var dH, bR, j, dI, bS, dJ, bT, dK, dL, r, W, bU, dM, dN, ay, az int32
	var bV, bW, bX, bY, C, x, bZ, b0, X, b1, b2, b3, b4, b5, b6, b7 int32
	var g, b8, dO, dP, b9, ca, cb, Y, dQ, cc, cd, ce, aA, dR, cf, cg int32
	var ch, ci, aB, f, Z, s, k, dS, dT, cj, dU, aC, ck, aD, cl, aE int32
	var cm, aF, cn, co, dV, dW, dX, cp, cq, cr, cs, ct, aa, y, cu, cv int32
	var cw, dY, dZ, ab, cx, cy, cz, cA, D, E, F, cB, cC, aG, aH, aI int32
	var aJ, aK, l, n, o, p, cD, z, A, G, H, cE, cF, cG, cH, cI int32
	var cJ, ac, cK, cL, ad, cM, cN, ae, cO, cP, af, cQ, cR, I int32
	var cS, d0, d1 int64
	_, _, _ = c6, dh, dk
	cT = m.G0
	b = cT - 112
	m.G0 = b
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cS
	ag = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	d0 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto h
	}
	if ah == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 36382
	dh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	bj = v + 4318
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if l2 < 1 {
		goto ac
	}
	bk = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if l2 < 1 {
		goto ae
	}
	bl = v + 18628
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, v+88888, b)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bs = m.G1
	Fn9467(m, bs+36366, 1885, bs+2593)
	a = m.M
	I = 0
d:
	m.G0 = b + 112
	return I
l:
	if A == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		I = z
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cQ {
		I = z
		goto d
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cR
	if cR != 0 {
		I = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	I = z
	goto d
a:
	cD = m.G1
	Fn9467(m, cD+36366, l, cD+2593)
	a = m.M
	z = 0
	A = n
	G = o
	H = p
	goto l
F:
	do = m.G5
	bv = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123])))
	T = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[124])))
	dq = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, dp, T, dq)
	a = m.M
	if d != do {
		goto ag
	}
	if h == 0 {
		goto ah
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		i = h
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bw + 1
	i = h
G:
	dw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[125])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bA == 0 {
		goto ai
	}
	dy = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	q = dy
aj:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == 0 {
		goto ak
	}
	if 1073741823 < U {
		goto H
	}
	bB = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dB = m.G28
	if dA == dB {
		goto al
	}
	B = q
	w = 0
	bG = b + 68
	bH = -2147483648
am:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	V = Fn9476(m, B, bG, bH)
	a = m.M
	if w == bI {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	dC = m.G5
	if V != 0 {
		goto an
	}
	l = 1896
	n = 0
	o = c
	p = dC
	goto a
ao:
	dl = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < bt {
		goto J
	}
	dm = m.G5
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = bu
	if bu != 0 {
		goto J
	}
	dn = m.G5
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
J:
	c = bg
	goto F
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
ap:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
aq:
	dd = m.G5
	if t != dd {
		c = t
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bf + 1
ar:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bg = m.Env.PyObject_VectorcallMethod(m, df, b+64, int32(-2147483647), av)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	dg = m.G5
	if bg != 0 {
		goto ao
	}
	l = 1893
	n = av
	o = dg
	p = d
	goto a
y:
	u = 0
	switch l2 + -1 {
	case 0:
		ap = u
		aq = u
		ar = u
		goto L
	case 1:
		a3 = u
		a4 = u
		goto M
	case 2:
		a1 = u
		goto N
	case 3:
		goto as
	default:
		goto Z
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
z:
	cV = m.G1
	cW = Fn9620(m, l3, l1+l2<<2, b+64, b+96, l2, ah, cV+36382)
	a = m.M
	if cW < 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aP != 0 {
		am = aP
		goto at
	}
	cX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aQ {
		goto au
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aQ + 1
au:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	am = aR
at:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS != 0 {
		an = aS
		goto av
	}
	cZ = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aT {
		goto aw
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aT + 1
aw:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	an = aU
av:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aV != 0 {
		ao = aV
		goto ax
	}
	c1 = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aW {
		goto ay
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aW + 1
ay:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	ao = aX
ax:
	if l2 != 0 {
		d = am
		t = an
		P = ao
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c3 != 0 {
		d = am
		t = an
		P = ao
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 36382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 89434
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, J+88888, b+32)
	a = m.M
	goto h
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	goto z
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	goto A
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	goto B
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto C
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if ap != 0 {
		at = ap
		goto aE
	}
	c7 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < a7 {
		goto aF
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = a7 + 1
aF:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	at = a8
aE:
	if aq != 0 {
		au = aq
		goto aG
	}
	c9 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < a9 {
		goto aH
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = a9 + 1
aH:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	au = ba
aG:
	if ar != 0 {
		d = at
		t = au
		P = ar
		goto e
	}
	db = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bb {
		goto aI
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bb + 1
aI:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	d = at
	t = au
	P = bc
	goto e
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	ap = O
	aq = a3
	ar = a4
	goto L
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	a3 = N
	a4 = a1
	goto M
as:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	a1 = L
	goto N
aa:
	bj = v + 5029
	goto ab
ac:
	bk = 1
	goto ad
ae:
	bl = v + 89434
	goto af
r:
	l = 1896
	n = 0
	o = c
	p = aK
	goto a
f:
	l = 1898
	n = 0
	o = c
	p = d
	goto a
s:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	l = aG
	n = aH
	o = c
	p = aJ
	goto a
t:
	cB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cB {
		l = D
		n = E
		o = c
		p = g
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cC
	if cC != 0 {
		l = D
		n = E
		o = c
		p = g
		goto a
	}
	aG = D
	aH = E
	aI = F
	aJ = g
	goto s
u:
	s = aB
	k = 0
v:
	if Z != 0 {
		goto aM
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dT = m.G20
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dS != dT {
		goto aN
	}
	if cj <= s {
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(dU+s<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ck < 1073741824 {
		aE = aC
		cm = ck
		goto O
	}
	aF = aC
P:
	aa = s + 1
	y = aF
aO:
	if k == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto w
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ab = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483644), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto Q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if ab != 0 {
		goto aQ
	}
	D = 1901
	E = y
	F = f
	goto t
ak:
	dR = m.G5
	if 1073741823 < U {
		aK = dR
		goto r
	}
	cf = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	cg = 1896
	ch = 0
	ci = m.G5
	if cf != 0 {
		l = cg
		n = ch
		o = c
		p = ci
		goto a
	}
	aG = cg
	aH = ch
	aI = i
	aJ = ci
	goto s
aR:
	if 1073741823 < W {
		goto f
	}
	cd = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	ce = 1898
	aA = 0
	if cd == aA {
		aG = ce
		aH = aA
		aI = j
		aJ = d
		goto s
	}
	l = ce
	n = aA
	o = c
	p = d
	goto a
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = m.G20
	if b8 == dO {
		goto aS
	}
	dP = m.G21
	if b8 != dP {
		goto aT
	}
aS:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		aB = b9
		f = c
		Z = b9
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	cb = 0
	aB = cb
	f = c
	Z = cb
	goto u
R:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = b7
	goto b
ag:
	if h == 0 {
		goto aU
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		j = h
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bP + 1
	j = h
S:
	dI = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[128])))
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bT == 0 {
		goto aV
	}
	dK = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, j, bS)
	a = m.M
	r = dK
aW:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		goto aR
	}
	if 1073741823 < W {
		goto T
	}
	bU = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	dM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dN = m.G28
	if dM == dN {
		goto aX
	}
	C = r
	x = 0
	bZ = b + 68
	b0 = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	X = Fn9476(m, C, bZ, b0)
	a = m.M
	if x == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if X == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		g = X
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		g = X
		goto b
	}
	b7 = X
	goto R
ah:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aZ
	}
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.G5
	du = m.Env.PyErr_GivenExceptionMatches(m, bx, ds)
	a = m.M
	if du == 0 {
		aK = dt
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	dv = m.G5
	by = Fn9486(m, T)
	a = m.M
	if by == 0 {
		aK = dv
		goto r
	}
	i = by
	goto G
ai:
	dz = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	q = dz
	goto aj
al:
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bC + 1
a0:
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bD + 1
a1:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto V
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aw
	w = ax
	bG = b + 64
	bH = 1
	goto am
an:
	dD = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bN {
		g = V
		goto b
	}
	dE = m.G5
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = bO
	if bO == 0 {
		b7 = V
		goto R
	}
	g = V
	goto b
aU:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a2
	}
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bQ, dG)
	a = m.M
	if dH == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bR = Fn9486(m, T)
	a = m.M
	if bR == 0 {
		goto f
	}
	j = bR
	goto S
aV:
	dL = m.Env.PyObject_GetAttr(m, j, bS)
	a = m.M
	r = dL
	goto aW
aX:
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + 1
a3:
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW + 1
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	C = ay
	x = az
	bZ = b + 64
	b0 = 2
	goto aY
aT:
	Y = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if Y == 0 {
		l = 1900
		n = 0
		o = c
		p = g
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dQ)+112))
	if cc != 0 {
		aB = -1
		f = Y
		Z = cc
		goto u
	}
	D = 1900
	E = 0
	F = Y
	goto t
g:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < cs {
		z = cr
		A = k
		G = c
		H = g
		goto l
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs + 1
	z = ct
	A = k
	G = c
	H = g
	goto l
aM:
	cn = m.T0[Z].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cn != 0 {
		aa = s
		y = cn
		goto aO
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto g
	}
	dV = m.G37
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = Fn9507(m, co, dW)
	a = m.M
	if dX != 0 {
		goto a5
	}
	D = 1900
	E = k
	F = f
	goto t
O:
	*(*int32)(unsafe.Add(a, uint32(aE))) = cm + 1
	aF = aE
	goto P
aN:
	if cj <= s {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+16+s<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cl {
		aF = aD
		goto P
	}
	aE = aD
	cm = cl
	goto O
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aQ:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		s = aa
		k = y
		goto v
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		s = aa
		k = y
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	s = aa
	k = y
	goto v
}
