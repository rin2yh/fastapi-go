//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p78"
	"unsafe"
)

func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, r, co, aC, ap, aq, aD, ar, aE, as, cp, cq, aF, cr, aG int32
	var cs, aH, y, aI, ct, z, aJ, A, aK, cu, aL, cv, aM, B, aN, cw int32
	var aO, cx, aP, C, aQ, D, aR, E, aS, cy, aT, cz, aU, F, cA, at int32
	var cB, au, aV, av, aW, cC, aX, cD, cE, cF, G, aY, cG, aZ, cH, cI int32
	var cJ, a0, cK, cL, H, a1, cM, a2, cN, I, cO, J, cP, cQ, cR, K int32
	var L, N, O, P, Q, a3, cS, cT, cU, aw, cV, s, a4, a5, cW, cX int32
	var cY, a6, d, cZ, c0, ax, ay, a7, a8, a9, ba, c, e, bb, bc, c1 int32
	var i, bd, n, be, bf, bg, bh, bi, bj, bk, c2, az, c3, t, bl, bm int32
	var c4, c5, c6, bn, f, c7, c8, aA, aB, bo, bp, bq, br, j, g, bs int32
	var bt, c9, k, bu, bv, bw, bx, by, bz, bA, bB, bC, R, S, bD, bE int32
	var bF, o, p, q, l, bG, bH, T, U, V, bI, bJ, W, u, bK, bL int32
	var bM, v, w, bN, bO, h, X, bP, bQ, Y, bR, bS, Z, bT, bU, aa int32
	var bV, bW, ab, bX, bY, ac, bZ, b0, ad, b1, b2, ae, b3, b4, b5, af int32
	var da, db, dc, ag, b6, b7, ah, b8, b9, ai, ca, cb, aj, cc, cd, ak int32
	var ce, cf, al, cg, ch, am, ci, cj, an, ck, cl, cm, x int32
	var ao, dd, de, df, dg int64
	_, _ = cR, dc
	cn = m.G0
	b = cn - 144
	m.G0 = b
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	r = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	dd = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto g
	}
	if ap == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 18258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	cP = m.G13
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, J+88888, b)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if al == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if am == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if an == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cm = m.G1
	Fn250(m, cm+18240, 41, cm+1423)
	a = m.M
	x = 0
c:
	m.G0 = b + 144
	return x
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ag == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 18258
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 18628
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, af+88888, b+32)
	a = m.M
	goto g
d:
	a3 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[6])))
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[7])))
	cV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aw, cV)
	a = m.M
	if s == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		d = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
	d = s
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = m.G28
	if cZ == c0 {
		goto R
	}
	c = 0
	e = d
	bb = b + 64 | 4
	bc = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	c1 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[8])))
	if i == 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
U:
	n = m.Env.PyObject_Vectorcall(m, e, bb, bc, i)
	a = m.M
	if c == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if n == 0 {
		goto p
	}
	bk = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[9])))
	c3 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c2, az, c3)
	a = m.M
	if t == 0 {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		f = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bl + 1
	f = t
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c8 = m.G28
	if c7 == c8 {
		goto W
	}
	j = f
	g = 0
	bs = b + 64 | 4
	bt = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c9 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[10])))
	if k == 0 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bu + 1
Z:
	bv = m.Env.PyObject_Vectorcall(m, j, bs, bt, k)
	a = m.M
	if g == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bv != 0 {
		v = bv
		w = n
		goto I
	}
J:
	bC = m.G1
	Fn250(m, bC+18240, 60, bC+1423)
	a = m.M
	v = 0
	w = n
I:
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		h = v
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		h = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = v
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Y == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aa == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ab == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ad == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ae == 0 {
		x = h
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b3 {
		x = h
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	if b4 != 0 {
		x = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	x = h
	goto c
y:
	if l2 != 2 {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	cC = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aX {
		goto ac
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aX + 1
ac:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[5])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aY + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cG = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aZ {
		goto ae
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ + 1
ae:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < a0 {
		goto af
	}
	cK = m.G12
	*(*int32)(unsafe.Add(a, uint32(cK))) = a0 + 1
af:
	cL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cL
	H = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	cM = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < a2 {
		goto ah
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = a2 + 1
ah:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	cO = m.G12
	K = I
	L = G
	N = H
	O = I
	P = I
	Q = cO
	goto d
z:
	as = 0
	cp = m.G1
	cq = Fn301(m, l3, l1+l2<<2, b+64, as, b+112, l2, ap, cp+18258, as)
	a = m.M
	if cq < as {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF != 0 {
		y = aF
		goto ai
	}
	cr = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aG {
		goto aj
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG + 1
aj:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	y = aH
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI != 0 {
		A = aI
		goto ak
	}
	ct = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	A = z
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK != 0 {
		B = aK
		goto am
	}
	cu = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aL {
		goto an
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL + 1
an:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	B = aM
am:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aN != 0 {
		C = aN
		goto ao
	}
	cw = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aO {
		goto ap
	}
	cx = m.G12
	*(*int32)(unsafe.Add(a, uint32(cx))) = aO + 1
ap:
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	C = aP
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ != 0 {
		E = aQ
		goto aq
	}
	D = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aR + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	E = D
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS != 0 {
		F = aS
		goto as
	}
	cy = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aT {
		goto at
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aT + 1
at:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	F = aU
as:
	if 1 < uint32(l2) {
		K = F
		L = A
		N = E
		O = y
		P = B
		Q = C
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cA == 0 {
		b5 = l2
		goto B
	}
	at = l2 + 1
	if at == 2 {
		K = F
		L = A
		N = E
		O = y
		P = B
		Q = C
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+112+at<<2)))
	if cB == 0 {
		b5 = at
		goto B
	}
	K = F
	L = A
	N = E
	O = y
	P = B
	Q = C
	goto d
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	goto z
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	goto A
p:
	bM = m.G1
	Fn250(m, bM+18240, 52, bM+1423)
	a = m.M
	h = 0
	goto e
Q:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aw
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a5, cX)
	a = m.M
	if cY == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a6 = Fn252(m, aw)
	a = m.M
	if a6 == 0 {
		goto p
	}
	d = a6
	goto C
R:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c = ay
	e = ax
	bb = b + 64
	bc = 2
	goto S
f:
	bK = m.G1
	Fn250(m, bK+18240, W, bK+1423)
	a = m.M
	bL = 0
	if u != 0 {
		v = bL
		w = u
		goto I
	}
	h = bL
	goto e
L:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		W = T
		u = U
		goto f
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		W = T
		u = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	W = T
	u = U
	goto f
a:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if q == 0 {
		W = o
		u = p
		goto f
	}
	T = o
	U = p
	V = q
	goto L
Y:
	bF = 60
	if g == 0 {
		T = bF
		U = n
		V = j
		goto L
	}
	o = bF
	p = n
	q = j
	l = g
	goto a
T:
	R = 52
	S = 0
	if c != 0 {
		goto az
	}
	o = R
	p = 0
	q = S
	l = e
	goto a
V:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aA
	}
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bm, c5)
	a = m.M
	if c6 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bn = Fn252(m, az)
	a = m.M
	if bn == 0 {
		goto J
	}
	f = bn
	goto F
W:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo + 1
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp + 1
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	j = aA
	g = aB
	bs = b + 64
	bt = 3
	goto X
az:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		o = R
		p = 0
		q = S
		l = e
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		o = R
		p = 0
		q = S
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	p = 0
	q = S
	l = e
	goto a
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, r, co, aC, ap, aq, aD, ar, aE, as, cp, cq, aF, cr, aG int32
	var cs, aH, y, aI, ct, z, aJ, A, aK, cu, aL, cv, aM, B, aN, cw int32
	var aO, cx, aP, C, aQ, D, aR, E, aS, cy, aT, cz, aU, F, cA, at int32
	var cB, au, aV, av, aW, cC, aX, cD, cE, cF, G, aY, cG, aZ, cH, cI int32
	var cJ, a0, cK, cL, H, a1, cM, a2, cN, I, cO, J, cP, cQ, cR, K int32
	var L, N, O, P, Q, a3, cS, cT, cU, aw, cV, s, a4, a5, cW, cX int32
	var cY, a6, d, cZ, c0, ax, ay, a7, a8, a9, ba, c, e, bb, bc, c1 int32
	var i, bd, n, be, bf, bg, bh, bi, bj, bk, c2, az, c3, t, bl, bm int32
	var c4, c5, c6, bn, f, c7, c8, aA, aB, bo, bp, bq, br, j, g, bs int32
	var bt, c9, k, bu, bv, bw, bx, by, bz, bA, bB, bC, R, S, bD, bE int32
	var bF, o, p, q, l, bG, bH, T, U, V, bI, bJ, W, u, bK, bL int32
	var bM, v, w, bN, bO, h, X, bP, bQ, Y, bR, bS, Z, bT, bU, aa int32
	var bV, bW, ab, bX, bY, ac, bZ, b0, ad, b1, b2, ae, b3, b4, b5, af int32
	var da, db, dc, ag, b6, b7, ah, b8, b9, ai, ca, cb, aj, cc, cd, ak int32
	var ce, cf, al, cg, ch, am, ci, cj, an, ck, cl, cm, x int32
	var ao, dd, de, df, dg int64
	_, _ = cR, dc
	cn = m.G0
	b = cn - 144
	m.G0 = b
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	r = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	dd = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto g
	}
	if ap == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 18163
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	cP = m.G13
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, J+88888, b)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if al == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if am == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if an == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cm = m.G1
	Fn250(m, cm+18145, 63, cm+1423)
	a = m.M
	x = 0
c:
	m.G0 = b + 144
	return x
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ag == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 18163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 18628
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, af+88888, b+32)
	a = m.M
	goto g
d:
	a3 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[6])))
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[16])))
	cV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aw, cV)
	a = m.M
	if s == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		d = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
	d = s
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = m.G28
	if cZ == c0 {
		goto R
	}
	c = 0
	e = d
	bb = b + 64 | 4
	bc = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	c1 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[8])))
	if i == 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
U:
	n = m.Env.PyObject_Vectorcall(m, e, bb, bc, i)
	a = m.M
	if c == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if n == 0 {
		goto p
	}
	bk = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[9])))
	c3 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c2, az, c3)
	a = m.M
	if t == 0 {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		f = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bl + 1
	f = t
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c8 = m.G28
	if c7 == c8 {
		goto W
	}
	j = f
	g = 0
	bs = b + 64 | 4
	bt = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c9 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[10])))
	if k == 0 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bu + 1
Z:
	bv = m.Env.PyObject_Vectorcall(m, j, bs, bt, k)
	a = m.M
	if g == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bv != 0 {
		v = bv
		w = n
		goto I
	}
J:
	bC = m.G1
	Fn250(m, bC+18145, 82, bC+1423)
	a = m.M
	v = 0
	w = n
I:
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		h = v
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		h = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = v
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Y == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aa == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ab == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ad == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ae == 0 {
		x = h
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b3 {
		x = h
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	if b4 != 0 {
		x = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	x = h
	goto c
y:
	if l2 != 2 {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	cC = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aX {
		goto ac
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aX + 1
ac:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[5])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aY + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cG = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aZ {
		goto ae
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ + 1
ae:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < a0 {
		goto af
	}
	cK = m.G12
	*(*int32)(unsafe.Add(a, uint32(cK))) = a0 + 1
af:
	cL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cL
	H = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	cM = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < a2 {
		goto ah
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = a2 + 1
ah:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	cO = m.G12
	K = I
	L = G
	N = H
	O = I
	P = I
	Q = cO
	goto d
z:
	as = 0
	cp = m.G1
	cq = Fn301(m, l3, l1+l2<<2, b+64, as, b+112, l2, ap, cp+18163, as)
	a = m.M
	if cq < as {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF != 0 {
		y = aF
		goto ai
	}
	cr = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aG {
		goto aj
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG + 1
aj:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	y = aH
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI != 0 {
		A = aI
		goto ak
	}
	ct = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	A = z
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK != 0 {
		B = aK
		goto am
	}
	cu = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aL {
		goto an
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL + 1
an:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	B = aM
am:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aN != 0 {
		C = aN
		goto ao
	}
	cw = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aO {
		goto ap
	}
	cx = m.G12
	*(*int32)(unsafe.Add(a, uint32(cx))) = aO + 1
ap:
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	C = aP
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ != 0 {
		E = aQ
		goto aq
	}
	D = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aR + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	E = D
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS != 0 {
		F = aS
		goto as
	}
	cy = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aT {
		goto at
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aT + 1
at:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	F = aU
as:
	if 1 < uint32(l2) {
		K = F
		L = A
		N = E
		O = y
		P = B
		Q = C
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cA == 0 {
		b5 = l2
		goto B
	}
	at = l2 + 1
	if at == 2 {
		K = F
		L = A
		N = E
		O = y
		P = B
		Q = C
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+112+at<<2)))
	if cB == 0 {
		b5 = at
		goto B
	}
	K = F
	L = A
	N = E
	O = y
	P = B
	Q = C
	goto d
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	goto z
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	goto A
p:
	bM = m.G1
	Fn250(m, bM+18145, 74, bM+1423)
	a = m.M
	h = 0
	goto e
Q:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aw
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a5, cX)
	a = m.M
	if cY == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a6 = Fn252(m, aw)
	a = m.M
	if a6 == 0 {
		goto p
	}
	d = a6
	goto C
R:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c = ay
	e = ax
	bb = b + 64
	bc = 2
	goto S
f:
	bK = m.G1
	Fn250(m, bK+18145, W, bK+1423)
	a = m.M
	bL = 0
	if u != 0 {
		v = bL
		w = u
		goto I
	}
	h = bL
	goto e
L:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		W = T
		u = U
		goto f
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		W = T
		u = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	W = T
	u = U
	goto f
a:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if q == 0 {
		W = o
		u = p
		goto f
	}
	T = o
	U = p
	V = q
	goto L
Y:
	bF = 82
	if g == 0 {
		T = bF
		U = n
		V = j
		goto L
	}
	o = bF
	p = n
	q = j
	l = g
	goto a
T:
	R = 74
	S = 0
	if c != 0 {
		goto az
	}
	o = R
	p = 0
	q = S
	l = e
	goto a
V:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aA
	}
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bm, c5)
	a = m.M
	if c6 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bn = Fn252(m, az)
	a = m.M
	if bn == 0 {
		goto J
	}
	f = bn
	goto F
W:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo + 1
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp + 1
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	j = aA
	g = aB
	bs = b + 64
	bt = 3
	goto X
az:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		o = R
		p = 0
		q = S
		l = e
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		o = R
		p = 0
		q = S
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	p = 0
	q = S
	l = e
	goto a
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cm, b, cn, aq, ar, aR, co, cp, v, aa, cq, cr, cs, ab, aS int32
	var w, aT, f, e, ct, aU, ac, cu, cv, cw, aV, aW, as, cx, cy, cz int32
	var cA, C, at, aX, aY, cB, aZ, cC, cD, cE, cF, cG, a0, cH, a1, cI int32
	var D, a2, cJ, a3, x, a4, a5, a6, cK, au, cL, E, a7, a8, cM, cN int32
	var cO, a9, o, cP, ba, cQ, bb, cR, cS, F, bc, bd, be, av, bf, bg int32
	var ad, cT, cU, h, cV, cW, bh, bi, bj, cX, ae, aw, bk, d, cY, cZ int32
	var y, c0, G, ax, bl, ay, bm, bn, bo, bp, H, bq, az, aA, aB, c1 int32
	var c2, aC, br, bs, c3, bt, c4, c5, I, bu, af, bv, c6, c7, z, c8 int32
	var bw, J, aD, bx, aE, by, bz, bA, bB, K, bC, aF, aG, aH, c9, da int32
	var aI, bD, bE, db, bF, dc, dd, L, bG, ag, A, bH, bI, bJ, de, aJ int32
	var df, N, bK, bL, dg, dh, di, bM, p, dj, bN, dk, bO, dl, dm, O int32
	var bP, bQ, bR, aK, bS, bT, P, dn, do, c, dp, Q, dq, dr, aL, ds int32
	var dt, du, dv, ah, ai, dw, dx, dy, dz, dA, q, dB, dC, dD, dE, dF int32
	var aM, bU, bV, bW, bX, dG, R, dH, dI, aN, dJ, dK, dL, r, dM, dN int32
	var dO, dP, dQ, aO, bY, bZ, b0, dR, S, b1, b2, b3, dS, dT, t, dU int32
	var b4, dV, b5, dW, dX, T, b6, b7, b8, b9, ca, dY, aP, dZ, U, cb int32
	var cc, d0, d1, d2, cd, s, d3, ce, d4, cf, d5, d6, V, cg, ch, aj int32
	var ak, g, W, u, al, am, an, ao, i, j, k, l, n, ci, B, X int32
	var ap, cj, ck, cl, Y, Z int32
	var d7 int64
	_, _, _ = cs, cw, dA
	aQ = 0
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	cn = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	if l3 == aQ {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto d
	}
	if aq == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 55954
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 89434
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ac+88888, b+16)
	a = m.M
d:
	cl = m.G1
	Fn363(m, cl+55918, 1066, cl+1587)
	a = m.M
	Y = b
	Z = 0
g:
	m.G0 = Y + 96
	return Z
y:
	ap = *(*int32)(unsafe.Add(a, uint32(B)+92))
	if ap == 0 {
		Y = B
		Z = X
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		Y = B
		Z = X
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		Y = B
		Z = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Y = B
	Z = X
	goto g
a:
	Fn315(m, i)
	a = m.M
	Fn315(m, j)
	a = m.M
	ci = m.G1
	Fn363(m, ci+55918, n, ci+1587)
	a = m.M
	B = k
	X = l
	goto y
h:
	i = al
	j = 0
	k = am
	l = an
	n = ao
	goto a
c:
	al = 0
	am = b
	an = f
	ao = u
	goto h
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		goto U
	}
	a6 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18])))
	au = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	cL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cK, au, cL)
	a = m.M
	if E == 0 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		o = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 + 1
	o = E
A:
	cP = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[20])))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bb == 0 {
		goto W
	}
	cR = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, ba)
	a = m.M
	F = cR
X:
	if F != 0 {
		goto Y
	}
	al = o
	am = b
	an = f
	ao = 1069
	goto h
Z:
	as = 0
	cx = m.G5
	if e == cx {
		x = as
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G10
	if cy != cz {
		goto aa
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cA != 1 {
		x = as
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = C & 32
	aX = int32(uint32(C)>>2) & 7
	if aX == 1 {
		goto ab
	}
	if aX != 2 {
		goto ac
	}
	if at == 0 {
		goto ad
	}
	if C&64 != 0 {
		goto ae
	}
	aY = 28
af:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(e+aY))))
	D = cB
i:
	if D != 52 {
		x = as
		goto e
	}
	x = 1
	goto e
ag:
	if v == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
s:
	aT = 1068
	f = 0
	e = Fn362(m, w, f, f)
	a = m.M
	if e == f {
		u = aT
		goto c
	}
	ct = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[21])))
	if e != aU {
		goto Z
	}
	x = 1
	goto e
w:
	if l2 != 1 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	w = ab
	goto s
x:
	co = m.G1
	cp = Fn574(m, l3, l1+l2<<2, b+80, b+92, l2, aq, co+55954)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cp < 0 {
		goto ag
	}
	if l2 != 0 {
		w = v
		goto s
	}
	if v != 0 {
		w = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 55954
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa + 89434
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, aa+88888, b+48)
	a = m.M
	goto d
S:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	goto x
aa:
	a2 = 0
	cJ = m.Env.PyObject_RichCompare(m, e, aU, int32(2))
	a = m.M
	a3 = Fn599(m, cJ)
	a = m.M
	if a3 < a2 {
		i = e
		j = a2
		k = b
		l = f
		n = aT
		goto a
	}
	x = a3
	goto e
ac:
	if at == 0 {
		goto aj
	}
	if C&64 != 0 {
		goto ak
	}
	a0 = 28
al:
	a1 = e + a0
am:
	cI = *(*int32)(unsafe.Add(a, uint32(a1)))
	D = cI
	goto i
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	D = cG
	goto i
ab:
	if at == 0 {
		goto an
	}
	if C&64 != 0 {
		goto ao
	}
	aZ = 28
ap:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e+aZ))))
	D = cC
	goto i
ae:
	aY = 20
	goto af
an:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	D = cE
	goto i
ao:
	aZ = 20
	goto ap
aj:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a1 = cH
	goto am
ak:
	a0 = 20
	goto al
B:
	u = 1069
	goto c
C:
	u = 1071
	goto c
D:
	u = 1073
	goto c
b:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	if W == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	B = b
	X = g
	goto y
j:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	g = aj
	goto b
U:
	be = 1070
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if bf == 0 {
		ah = av
		ai = be
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg == 0 {
		ah = av
		ai = be
		goto k
	}
	ad = 1070
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[22])))
	h = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, w, cU)
	a = m.M
	if h == 0 {
		u = ad
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cW = m.G26
	if cV != cW {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh <= 1073741823 {
		goto ar
	}
	d = h
u:
	cY = m.G5
	cZ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[23])))
	if d == cY {
		goto E
	}
	c0 = m.G5
	if y == c0 {
		goto E
	}
	if y == d {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G != ax {
		goto as
	}
	H = int32(uint32(G) >> 3)
at:
	if H == 0 {
		goto l
	}
	if H == 1 {
		goto au
	}
	bq = H<<2 + 8
	az = H
	aA = y + bq
	aB = d + bq
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = c1 - c2
	if uint32(az) < 2 {
		I = aC
		goto F
	}
	br = -4
	if aC == 0 {
		az = az + -1
		aA = aA + br
		aB = aB + br
		goto av
	}
	I = aC
F:
	if I == 0 {
		goto l
	}
	if G&2 != 0 {
		goto aw
	}
	bu = I
ax:
	af = bu
v:
	bv = base.B2i32(af < 1)
ay:
	if bv != 0 {
		goto l
	}
	A = 0
f:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto G
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if A == 0 {
		goto az
	}
	bJ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[18])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	df = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, de, aJ, df)
	a = m.M
	if N == 0 {
		goto aA
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		p = N
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
	p = N
H:
	dj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[24])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bO == 0 {
		goto aB
	}
	dl = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, p, bN)
	a = m.M
	O = dl
aC:
	if O != 0 {
		goto aD
	}
	al = p
	am = b
	an = f
	ao = 1071
	goto h
V:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aE
	}
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a8, cN)
	a = m.M
	if cO == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a9 = Fn366(m, au)
	a = m.M
	if a9 == 0 {
		goto B
	}
	o = a9
	goto A
W:
	cS = m.Env.PyObject_GetAttr(m, o, ba)
	a = m.M
	F = cS
	goto X
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		g = F
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd == 0 {
		aj = F
		ak = o
		goto j
	}
	g = F
	goto b
m:
	ca = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[18])))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[19])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aP, dZ)
	a = m.M
	if U == 0 {
		goto aF
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		s = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb + 1
	s = U
I:
	d3 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[25])))
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if cf == 0 {
		goto aG
	}
	d5 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, s, ce)
	a = m.M
	V = d5
aH:
	if V != 0 {
		goto aI
	}
	i = 0
	j = s
	k = b
	l = f
	n = 1073
	goto a
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto m
J:
	if bX != 0 {
		goto n
	}
	dG = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[26])))
	dH = m.G5
	if R != dH {
		goto aJ
	}
	dI = m.G5
	if c != dI {
		goto o
	}
	S = 1
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if S != 0 {
		goto m
	}
	b3 = 1075
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[19])))
	t = Fn350(m, dT)
	a = m.M
	if t == 0 {
		u = b3
		goto c
	}
	dU = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[27])))
	dV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if b5 == 0 {
		goto aK
	}
	dW = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, t, b4)
	a = m.M
	T = dW
aL:
	if T != 0 {
		goto aM
	}
	al = t
	am = b
	an = f
	ao = b3
	goto h
q:
	q = m.Env.PyObject_RichCompare(m, c, Q, int32(2))
	a = m.M
	if q != 0 {
		goto aN
	}
	i = 0
	j = c
	k = b
	l = f
	n = P
	goto a
k:
	dw = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	dx = m.G1
	dy = m.G13
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+52105, b)
	a = m.M
	u = ai
	goto c
L:
	if 1073741823 < aw {
		d = ae
		goto u
	}
	bk = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		d = ae
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = ae
	goto u
aq:
	bj = m.Env.PyNumber_Long(m, h)
	a = m.M
	if bj != 0 {
		goto aO
	}
	i = 0
	j = h
	k = b
	l = f
	n = ad
	goto a
ar:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	ae = h
	aw = bi
	goto L
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = bj
	aw = cX
	goto L
l:
	c6 = m.G5
	c7 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[28])))
	if d == c6 {
		goto M
	}
	c8 = m.G5
	if z == c8 {
		goto M
	}
	bw = 1
	if d == z {
		A = bw
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if J != aD {
		goto aP
	}
	K = int32(uint32(J) >> 3)
aQ:
	if K == 0 {
		A = bw
		goto f
	}
	if K == 1 {
		goto aR
	}
	bC = K<<2 + 8
	aF = K
	aG = d + bC
	aH = z + bC
aS:
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	da = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = c9 - da
	if uint32(aF) < 2 {
		L = aI
		goto N
	}
	bD = -4
	if aI == 0 {
		aF = aF + -1
		aG = aG + bD
		aH = aH + bD
		goto aS
	}
	L = aI
N:
	if L != 0 {
		goto aT
	}
	A = 1
	goto f
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = c4 - c5
	goto F
E:
	bs = 0
	c3 = m.Env.PyObject_RichCompare(m, y, d, int32(1))
	a = m.M
	bt = Fn599(m, c3)
	a = m.M
	if bt < bs {
		i = d
		j = bs
		k = b
		l = f
		n = ad
		goto a
	}
	bv = bt
	goto ay
as:
	bl = 3
	ay = G & bl
	bm = ax & bl
	if !(uint32(ay) <= uint32(bm)) {
		af = -1
		goto v
	}
	if !(uint32(bm) <= uint32(ay)) {
		af = 1
		goto v
	}
	bn = 3
	bo = int32(uint32(G) >> (uint(bn) % 32))
	bp = (bo - int32(uint32(ax)>>(uint(bn)%32))) * (1 - ay)
	if bp != 0 {
		af = bp
		goto v
	}
	H = bo
	goto at
aw:
	bu = 0 - I
	goto ax
r:
	A = base.B2i32(ag < 1)
	goto f
aR:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	L = dc - dd
	goto N
M:
	bE = 0
	db = m.Env.PyObject_RichCompare(m, d, z, int32(1))
	a = m.M
	bF = Fn599(m, db)
	a = m.M
	if bF < bE {
		i = d
		j = bE
		k = b
		l = f
		n = ad
		goto a
	}
	A = bF
	goto f
aP:
	bx = 3
	aE = J & bx
	by = aD & bx
	if !(uint32(aE) <= uint32(by)) {
		ag = -1
		goto r
	}
	if !(uint32(by) <= uint32(aE)) {
		ag = 1
		goto r
	}
	bz = 3
	bA = int32(uint32(J) >> (uint(bz) % 32))
	bB = (bA - int32(uint32(aD)>>(uint(bz)%32))) * (1 - aE)
	if bB != 0 {
		ag = bB
		goto r
	}
	K = bA
	goto aQ
aT:
	if J&2 != 0 {
		goto aU
	}
	bG = L
aV:
	ag = bG
	goto r
aU:
	bG = 0 - L
	goto aV
az:
	bR = 1072
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if bS == 0 {
		ah = aK
		ai = bR
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		ah = aK
		ai = bR
		goto k
	}
	P = 1072
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[22])))
	c = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, w, do)
	a = m.M
	if c == 0 {
		u = P
		goto c
	}
	dp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[29])))
	dq = m.G5
	if Q != dq {
		goto aW
	}
	dr = m.G5
	if c != dr {
		goto q
	}
	goto n
aA:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aX
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bL, dh)
	a = m.M
	if di == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bM = Fn366(m, aJ)
	a = m.M
	if bM == 0 {
		goto C
	}
	p = bM
	goto H
aB:
	dm = m.Env.PyObject_GetAttr(m, p, bN)
	a = m.M
	O = dm
	goto aC
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		g = O
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ == 0 {
		aj = O
		ak = p
		goto j
	}
	g = O
	goto b
aW:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G27
	if aL == ds {
		goto q
	}
	dt = m.G26
	if aL != dt {
		goto aY
	}
	if c == Q {
		goto n
	}
	goto q
aY:
	du = m.G10
	if aL != du {
		goto q
	}
	if c == Q {
		goto n
	}
	dv = m.Env.PyUnicode_Equal(m, c, Q)
	a = m.M
	bX = base.B2i32(dv != 0)
	goto J
aN:
	dB = m.G11
	if q == dB {
		goto O
	}
	dC = m.G12
	if q == dC {
		goto O
	}
	dD = m.G5
	if q != dD {
		goto aZ
	}
O:
	dE = m.G11
	aM = base.B2i32(q == dE)
a0:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bW = 0
	if aM < bW {
		i = bW
		j = c
		k = b
		l = f
		n = P
		goto a
	}
	bX = aM
	goto J
aZ:
	dF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aM = dF
	goto a0
a1:
	dR = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	S = base.B2i32(dR != 0)
	goto p
o:
	r = m.Env.PyObject_RichCompare(m, c, R, int32(2))
	a = m.M
	if r != 0 {
		goto a2
	}
	i = 0
	j = c
	k = b
	l = f
	n = P
	goto a
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = m.G27
	if aN == dJ {
		goto o
	}
	dK = m.G26
	if aN != dK {
		goto a3
	}
	if c != R {
		goto o
	}
	S = 1
	goto p
a3:
	dL = m.G10
	if aN != dL {
		goto o
	}
	if c != R {
		goto a1
	}
	S = 1
	goto p
a2:
	dM = m.G11
	if r == dM {
		goto Q
	}
	dN = m.G12
	if r == dN {
		goto Q
	}
	dO = m.G5
	if r != dO {
		goto a4
	}
Q:
	dP = m.G11
	aO = base.B2i32(r == dP)
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	b0 = 0
	if b0 <= aO {
		S = aO
		goto p
	}
	i = b0
	j = c
	k = b
	l = f
	n = P
	goto a
a4:
	dQ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aO = dQ
	goto a5
aK:
	dX = m.Env.PyObject_GetAttr(m, t, b4)
	a = m.M
	T = dX
	goto aL
aM:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		g = T
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		g = T
		goto b
	}
	aj = T
	ak = t
	goto j
aF:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto a6
	}
	d0 = m.G15
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, cc, d1)
	a = m.M
	if d2 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cd = Fn366(m, aP)
	a = m.M
	if cd == 0 {
		goto D
	}
	s = cd
	goto I
aG:
	d6 = m.Env.PyObject_GetAttr(m, s, ce)
	a = m.M
	V = d6
	goto aH
aI:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		g = V
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		g = V
		goto b
	}
	aj = V
	ak = s
	goto j
}
func Fn737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, av, bY, F, aw, X, ax, Y, ay, bZ, b0, Z, az, aa, aA int32
	var G, b1, b2, b3, b4, b5, aB, ab, ac, aC, b6, aD, aE, ad, p, q int32
	var b7, b8, b9, ca, aF, aG, d, cb, ae, cc, v, aH, aI, cd, ce, cf int32
	var aJ, g, cg, aK, ch, aL, ci, cj, h, H, aM, ck, cl, af, ag, aN int32
	var aO, aP, aQ, w, r, aR, aS, ah, c, aT, aU, aV, aW, aX, x, cm int32
	var aY, cn, co, ai, aZ, cp, a0, a1, i, cq, cr, cs, ct, cu, I, a2 int32
	var a3, cv, J, a4, cw, y, aj, a5, ak, a6, a7, a8, a9, z, ba, al int32
	var am, an, cx, cy, ao, bb, cz, ap, bc, cA, bd, be, j, cB, cC, cD int32
	var cE, cF, K, bf, bg, cG, cH, cI, bh, cJ, cK, bi, cL, cM, cN, cO int32
	var cP, bj, cQ, cR, cS, cT, k, cU, cV, cW, cX, cY, L, bk, bl, aq int32
	var ar, o, bm, bn, bo, bp, bq, cZ, c0, A, br, N, e, bs, bt, O int32
	var c1, c2, l, c3, bu, c4, bv, c5, c6, n, P, bw, c7, c8, as, at int32
	var bx, by, bz, bA, B, bB, bC, au, bD, C, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, Q, R, f, bN, s, S, bO, bP, T, bQ, bR, D, U int32
	var c9, da, db, V, bS, bT, W, bU, bV, bW, E int32
	var dc int64
	var dd, de, t, u float64
	_, _ = b3, db
	bX = m.G0
	b = bX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	av = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	dc = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dc
	if l3 == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto h
	}
	if F == 0 {
		goto s
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto t
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 18628
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, G+88888, b)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	bW = m.G1
	Fn363(m, bW+44571, 1180, bW+1587)
	a = m.M
	E = 0
j:
	m.G0 = b + 80
	return E
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 18628
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, U+88888, b+32)
	a = m.M
	goto h
L:
	D = p + 2
	goto f
M:
	D = p + 3
	goto f
k:
	aG = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ae, cc)
	a = m.M
	if v == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		g = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	g = v
u:
	cg = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[33])))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aL == 0 {
		goto O
	}
	ci = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, g, aK)
	a = m.M
	h = ci
P:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto Q
	}
	if 1073741823 < H {
		goto v
	}
	aM = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G28
	if ck == cl {
		goto R
	}
	w = h
	r = 0
	aR = b + 60
	aS = -2147483648
S:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	c = Fn352(m, w, aR, aS, ah)
	a = m.M
	if r == ah {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	aX = 1182
	if c == 0 {
		f = aX
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = m.G27
	if x != cm {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G27
	if aY != cn {
		goto U
	}
	dd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	de = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(dd, de) == 0 {
		goto c
	}
	e = 1
a:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if e == 0 {
		goto V
	}
	O = 1183
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[34])))
	l = Fn350(m, c2)
	a = m.M
	if l == 0 {
		f = O
		goto b
	}
	c3 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[35])))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bv == 0 {
		goto W
	}
	c5 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	n = c5
X:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto Y
	}
	if 1073741823 < P {
		goto y
	}
	bw = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c8 = m.G28
	if c7 == c8 {
		goto Z
	}
	B = n
	bB = -2147483648
	bC = b + 60
	au = 0
aa:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	C = Fn352(m, B, bC, bB, bD)
	a = m.M
	Fn315(m, au)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if C == 0 {
		f = O
		goto b
	}
	bG = 0
	Fn404(m, C, bG, bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		f = O
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	bJ = 1183
	if bI == 0 {
		Q = C
		R = bJ
		goto l
	}
	f = bJ
b:
	bN = m.G1
	Fn363(m, bN+44571, f, bN+1587)
	a = m.M
	s = 0
A:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		E = s
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		E = s
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		E = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = s
	goto j
B:
	aB = (2 - l2) & 3
	if aB == 0 {
		ad = l2
		goto ab
	}
	ab = l2
	ac = b + 72 + l2<<2
	aC = aB
ac:
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b6 == 0 {
		D = ab
		goto f
	}
	aD = ab + 1
	aE = aC + -1
	if aE != 0 {
		ab = aD
		ac = ac + 4
		aC = aE
		goto ac
	}
	ad = aD
ab:
	if uint32(l2+1) < 3 {
		goto k
	}
	p = ad
	q = b + 72 + ad<<2
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b7 == 0 {
		D = p
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b8 != 0 {
		goto ae
	}
	D = p + 1
	goto f
I:
	b4 = m.G1
	b5 = Fn574(m, l3, aw, b+56, b+72, l2, F, b4+44600)
	a = m.M
	if b5 < 0 {
		goto h
	}
	goto B
s:
	if l2 != 2 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto k
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	bZ = m.G1
	b0 = Fn574(m, l3, aw, b+56, b+72, l2, F, bZ+44600)
	a = m.M
	if b0 < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto B
J:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto t
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b9 == 0 {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ca == 0 {
		goto M
	}
	aF = p + 4
	if aF != 2 {
		p = aF
		q = q + 16
		goto ad
	}
	goto k
N:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto C
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aI, ce)
	a = m.M
	if cf != 0 {
		goto aj
	}
	f = 1182
	goto b
C:
	aJ = Fn366(m, ae)
	a = m.M
	if aJ != 0 {
		g = aJ
		goto u
	}
	f = 1182
	goto b
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
O:
	cj = m.Env.PyObject_GetAttr(m, g, aK)
	a = m.M
	h = cj
	goto P
l:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = R
	goto b
m:
	e = base.B2i32(N < 1)
	goto a
q:
	if A != 0 {
		goto ak
	}
	e = 1
	goto a
c:
	e = 0
	goto a
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cZ - c0
	goto q
Q:
	if H <= 1073741823 {
		goto am
	}
	f = 1182
	goto b
R:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	w = af
	r = ag
	aR = b + 56
	aS = 1
	goto S
g:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		f = aX
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	bo = 1182
	if bn == 0 {
		Q = c
		R = bo
		goto l
	}
	f = bo
	goto b
d:
	if 0 <= o {
		e = o
		goto a
	}
	goto g
r:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	o = aq
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if k == 0 {
		goto g
	}
	cU = m.G11
	if k == cU {
		goto E
	}
	cV = m.G12
	if k == cV {
		goto E
	}
	cW = m.G5
	if k != cW {
		goto ap
	}
E:
	cX = m.G11
	L = base.B2i32(k == cX)
aq:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		o = L
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		o = L
		goto d
	}
	aq = L
	ar = k
	goto r
T:
	cv = m.G26
	if x != cv {
		goto ar
	}
	J = 1
	if d == c {
		e = J
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G26
	if a4 != cw {
		goto as
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != aj {
		goto at
	}
	z = int32(uint32(y) >> 3)
au:
	if z == 0 {
		e = J
		goto a
	}
	if z == 1 {
		goto al
	}
	ba = z<<2 + 8
	al = d + ba
	am = z
	an = c + ba
av:
	cx = *(*int32)(unsafe.Add(a, uint32(al)))
	cy = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = cx - cy
	if uint32(am) < 2 {
		A = ao
		goto q
	}
	bb = -4
	if ao == 0 {
		al = al + bb
		am = am + -1
		an = an + bb
		goto av
	}
	A = ao
	goto q
U:
	co = m.G26
	if aY != co {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ai) {
		goto aw
	}
	aZ = 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(t, base.F64_convert_i32_s(cp*(aZ-ai&3))) == 0 {
		goto c
	}
	e = aZ
	goto a
aw:
	if uint64(base.I64_reinterpret_f64(t)<<1) < 18437736874454810624 {
		goto ax
	}
	if base.F64_le(t, float64(0)) == 0 {
		goto c
	}
	e = 1
	goto a
ax:
	a0 = ai & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto ay
	}
	a1 = 1
	if uint32(a1) < uint32(a0) {
		goto c
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		e = a1
		goto a
	}
az:
	i = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if i == 0 {
		goto g
	}
	cq = m.G11
	if i == cq {
		goto F
	}
	cr = m.G12
	if i == cr {
		goto F
	}
	cs = m.G5
	if i != cs {
		goto aA
	}
F:
	ct = m.G11
	I = base.B2i32(i == ct)
aB:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		o = I
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 == 0 {
		aq = I
		ar = i
		goto r
	}
	o = I
	goto d
ay:
	if a0 == 0 {
		e = 1
		goto a
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto az
aA:
	cu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	I = cu
	goto aB
ar:
	cG = m.G10
	if x != cG {
		goto aC
	}
	if d != c {
		goto aD
	}
	e = 1
	goto a
as:
	cz = m.G27
	if a4 != cz {
		goto e
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ap) {
		goto aE
	}
	bc = 1
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ge(u, base.F64_convert_i32_s(cA*(bc-ap&3))) != 0 {
		e = bc
		goto a
	}
	goto c
at:
	a5 = 3
	ak = y & a5
	a6 = aj & a5
	if !(uint32(ak) <= uint32(a6)) {
		N = -1
		goto m
	}
	if !(uint32(a6) <= uint32(ak)) {
		N = 1
		goto m
	}
	a7 = 3
	a8 = int32(uint32(y) >> (uint(a7) % 32))
	a9 = (a8 - int32(uint32(aj)>>(uint(a7)%32))) * (1 - ak)
	if a9 != 0 {
		N = a9
		goto m
	}
	z = a8
	goto au
aE:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto aF
	}
	if base.F64_ge(u, float64(0)) == 0 {
		goto c
	}
	e = J
	goto a
aF:
	bd = ap & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aG
	}
	be = 1
	if uint32(be) < uint32(bd) {
		e = be
		goto a
	}
	if base.F64_lt(u, float64(1.073741824e+09)) != 0 {
		goto c
	}
aH:
	j = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if j == 0 {
		goto g
	}
	cB = m.G11
	if j == cB {
		goto G
	}
	cC = m.G12
	if j == cC {
		goto G
	}
	cD = m.G5
	if j != cD {
		goto aI
	}
G:
	cE = m.G11
	K = base.B2i32(j == cE)
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		o = K
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg == 0 {
		aq = K
		ar = j
		goto r
	}
	o = K
	goto d
aG:
	if bd == 0 {
		goto c
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) != 0 {
		e = J
		goto a
	}
	goto aH
aI:
	cF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	K = cF
	goto aJ
aC:
	cK = m.G32
	if x != cK {
		goto aK
	}
	if d != c {
		goto aL
	}
	e = 1
	goto a
aD:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G10
	if cH != cI {
		goto e
	}
	bh = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if bh != -1 {
		goto aM
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto g
	}
aM:
	e = base.B2i32(bh < 1)
	goto a
aK:
	cP = m.G41
	if x != cP {
		goto e
	}
	if d != c {
		goto aN
	}
	e = 1
	goto a
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G32
	if bi == cL {
		cM = Fn738(m, d, c)
		a = m.M
		e = cM
		goto a
	}
	cN = m.G41
	if bi != cN {
		goto e
	}
	cO = Fn739(m, d, c)
	a = m.M
	e = cO
	goto a
aN:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G41
	if bj == cQ {
		cR = Fn740(m, d, c)
		a = m.M
		e = cR
		goto a
	}
	cS = m.G32
	if bj != cS {
		goto e
	}
	cT = Fn741(m, d, c)
	a = m.M
	e = cT
	goto a
ap:
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	L = cY
	goto aq
am:
	bp = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	bq = 1182
	if bp != 0 {
		f = bq
		goto b
	}
	Q = g
	R = bq
	goto l
ak:
	if y&2 != 0 {
		goto aO
	}
	br = A
aP:
	N = br
	goto m
aO:
	br = 0 - A
	goto aP
Y:
	if 1073741823 < P {
		f = O
		goto b
	}
	bL = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	bM = 1183
	if bL != 0 {
		f = bM
		goto b
	}
	Q = l
	R = bM
	goto l
V:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		s = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bK + 1
	s = d
	goto A
W:
	c6 = m.Env.PyObject_GetAttr(m, l, bu)
	a = m.M
	n = c6
	goto X
Z:
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bx + 1
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	B = as
	bB = 1
	bC = b + 56
	au = at
	goto aa
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, b, aO, cQ, X, aP, am, aQ, an, aR, ao, cR, cS, ap, aS, aq int32
	var aT, Y, cT, cU, cV, ar, cW, cX, aU, as, at, aV, cY, aW, aX, au int32
	var F, G, cZ, c0, c1, c2, aY, aZ, c3, c4, c5, av, c6, K, a0, a1 int32
	var c7, c8, c9, a2, i, a3, da, aw, db, L, a4, a5, dc, dd, de, a6 int32
	var n, df, dg, ax, ay, a7, a8, a9, ba, bb, v, bc, o, dh, w, bd int32
	var g, be, bf, bg, bh, bi, bj, bk, bl, bm, di, dj, bn, bo, bp, bq int32
	var Z, br, dk, bs, dl, aa, az, ab, ac, bt, ad, c, N, bu, x, e int32
	var f, dm, dn, bv, do, aA, bw, aB, bx, aC, by, aD, bz, bA, dp, dq int32
	var dr, bB, bC, bD, bE, bF, bG, bH, d, bI, ds, dt, bJ, bK, ae, bL int32
	var du, bM, aE, bN, bO, O, dv, dw, dx, dy, bP, bQ, dz, dA, dB, af int32
	var bR, aF, bS, bT, aG, bU, P, Q, bV, bW, h, bX, bY, dC, aH, p int32
	var R, dD, dE, bZ, b0, b1, b2, b3, j, k, b4, b5, b6, b7, dF, b8 int32
	var dG, b9, dH, ca, dI, dJ, y, cb, cc, cd, ce, cf, ag, cg, ch, ci int32
	var cj, ck, cl, dK, cm, cn, dL, dM, dN, q, z, A, B, co, cp, cq int32
	var aI, aJ, aK, cr, r, s, C, t, u, cs, ct, cu, cv, cw, cx, S int32
	var T, cy, cz, cA, cB, aL, aM, aN, H, I, J, cC, cD, D, l, E int32
	var cE, cF, ah, cG, cH, ai, cI, cJ, U, aj, dO, dP, dQ, ak, cK, cL int32
	var al, cM, cN, cO, V, W int32
	var dR int64
	_, _, _, _, _ = cV, dy, dB, dN, dQ
	cP = m.G0
	b = cP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aO = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dR = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto e
	}
	if X == 0 {
		goto w
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto x
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 36971
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 18628
	cT = m.G13
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Y+88888, b+48)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cO = m.G1
	Fn956(m, cO+36953, 724, cO+1451)
	a = m.M
	V = 0
	W = b
g:
	m.G0 = W + 128
	return V
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 36971
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 18628
	dO = m.G13
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aj+88888, b+80)
	a = m.M
	goto e
aa:
	U = F + 2
	goto b
ab:
	U = F + 3
	goto b
h:
	aZ = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[38])))
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c5, av, c6)
	a = m.M
	if K == 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		i = K
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	i = K
y:
	a3 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[38])))
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[40])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, da, aw, db)
	a = m.M
	if L == 0 {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		n = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a4 + 1
	n = L
z:
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G28
	if df == dg {
		goto ae
	}
	bb = b + 112 | 4
	v = i
	bc = -2147483646
	o = 0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	dh = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[41])))
	if w == 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd + 1
ah:
	g = m.Env.PyObject_Vectorcall(m, v, bb, bc, w)
	a = m.M
	if o == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if g == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	di = m.G20
	if bm == di {
		goto ai
	}
	dj = m.G21
	if bm != dj {
		goto aj
	}
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn <= 1073741823 {
		goto ak
	}
	ad = 0
	c = g
	N = 0
n:
	bu = 0
	x = ad
	e = bu
	f = bu
al:
	if N != 0 {
		goto am
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G20
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dm != dn {
		goto an
	}
	if bv <= x {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(do+x<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bw < 1073741824 {
		aC = aA
		by = bw
		goto D
	}
	aD = aA
E:
	bH = x + 1
	d = aD
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = m.G21
	if bI == ds {
		goto ap
	}
	dt = m.G20
	if bI != dt {
		goto aq
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bJ != 2 {
		O = bJ
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		bM = bK
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL + 1
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bM = du
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bN <= 1073741823 {
		bT = ae
		aG = aE
		bU = bN
		goto G
	}
	P = ae
	Q = aE
H:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		j = P
		k = Q
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		b1 = P
		b2 = d
		b3 = Q
		goto I
	}
	j = P
	k = Q
j:
	if e == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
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
	if j == k {
		x = bH
		e = j
		f = k
		goto al
	}
	dF = m.G12
	b8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < b8 {
		goto as
	}
	dG = m.G12
	*(*int32)(unsafe.Add(a, uint32(dG))) = b8 + 1
as:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = m.G12
	if 1073741823 < b9 {
		H = j
		I = dH
		J = k
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	dI = m.G12
	if ca != 0 {
		H = j
		I = dI
		J = k
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dJ = m.G12
	H = j
	I = dJ
	J = k
q:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		D = I
		l = b
		E = J
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		D = I
		l = b
		E = J
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	D = I
	l = b
	E = J
r:
	if E == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if ah == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if ai == 0 {
		V = D
		W = l
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		V = D
		W = l
		goto g
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		V = D
		W = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	V = D
	W = l
	goto g
J:
	aU = (2 - l2) & 3
	if aU == 0 {
		au = l2
		goto at
	}
	as = l2
	at = b + 104 + l2<<2
	aV = aU
au:
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if cY == 0 {
		U = as
		goto b
	}
	aW = as + 1
	aX = aV + -1
	if aX != 0 {
		as = aW
		at = at + 4
		aV = aX
		goto au
	}
	au = aW
at:
	if uint32(l2+1) < 3 {
		goto h
	}
	F = au
	G = b + 104 + au<<2
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if cZ == 0 {
		U = F
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c0 != 0 {
		goto aw
	}
	U = F + 1
	goto b
X:
	ar = 0
	cW = m.G1
	cX = Fn1094(m, l3, aP, b+112, ar, b+104, l2, X, cW+36971, ar)
	a = m.M
	if cX < ar {
		goto e
	}
	goto J
w:
	if l2 != 2 {
		goto Z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	goto h
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = 0
	cR = m.G1
	cS = Fn1094(m, l3, aP, b+112, ao, b+104, l2, X, cR+36971, ao)
	a = m.M
	if cS < ao {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
Y:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	goto x
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c1 == 0 {
		goto aa
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c2 == 0 {
		goto ab
	}
	aY = F + 4
	if aY != 2 {
		F = aY
		G = G + 16
		goto av
	}
	goto h
K:
	if aL == 0 {
		D = aM
		l = b
		E = aN
		goto r
	}
	H = aL
	I = aM
	J = aN
	goto q
L:
	cB = m.G1
	Fn956(m, cB+36953, 734, cB+1451)
	a = m.M
	aL = cz
	aM = 0
	aN = cA
	goto K
m:
	cy = 0
	cz = cy
	cA = cy
	goto L
ac:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aB
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, a1, c8)
	a = m.M
	if c9 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a2 = Fn959(m, av)
	a = m.M
	if a2 == 0 {
		goto m
	}
	i = a2
	goto y
c:
	cz = S
	cA = T
	goto L
d:
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if s == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if r == 0 {
		S = t
		T = u
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		S = t
		T = u
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		S = t
		T = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	S = t
	T = u
	goto c
v:
	cr = 0
	r = cr
	s = cr
	C = aI
	t = aJ
	u = aK
	goto d
N:
	cq = 0
	aI = i
	aJ = cq
	aK = cq
	goto v
ad:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aC
	}
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a6 = Fn959(m, aw)
	a = m.M
	if a6 == 0 {
		goto N
	}
	n = a6
	goto z
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aE:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto O
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bb = b + 112
	v = ax
	bc = 3
	o = ay
	goto af
a:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if z == 0 {
		S = A
		T = B
		goto c
	}
	aI = z
	aJ = A
	aK = B
	goto v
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
	cl = 0
	dK = Fn1101(m)
	a = m.M
	if dK != 0 {
		r = p
		s = cl
		C = c
		t = e
		u = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ci
	cm = m.G1
	if p != 0 {
		goto aF
	}
	cn = 18628
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm + cn
	dL = m.G38
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, cm+37992, b+32)
	a = m.M
	r = p
	s = cl
	C = c
	t = e
	u = f
	goto d
S:
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	r = cc
	s = ce
	C = cf
	t = cb
	u = cd
	goto d
ag:
	y = 0
	if o == y {
		r = y
		s = n
		C = v
		t = y
		u = y
		goto d
	}
	cb = y
	cc = y
	cd = y
	ce = n
	cf = v
	ag = o
	goto S
U:
	if 1073741823 < az {
		ad = aa
		c = ab
		N = ac
		goto n
	}
	bt = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		ad = aa
		c = ab
		N = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = aa
	c = ab
	N = ac
	goto n
aj:
	bq = 0
	Z = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if Z != 0 {
		goto aH
	}
	br = 0
	q = g
	z = br
	A = bq
	B = br
	goto a
ak:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = 0
	aa = bp
	az = bo
	ab = g
	ac = bp
	goto U
aH:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	if bs == 0 {
		q = g
		z = Z
		A = bq
		B = 0
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = -1
	az = dl
	ab = Z
	ac = bs
	goto U
i:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto V
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		bG = bD
		goto aI
	}
	bF = m.G11
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	bG = bF
aI:
	aL = e
	aM = bG
	aN = f
	goto K
am:
	bz = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bz != 0 {
		bH = x
		d = bz
		goto ao
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto i
	}
	dp = m.G37
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = Fn981(m, bA, dq)
	a = m.M
	if dr == 0 {
		aI = c
		aJ = e
		aK = f
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(aC))) = by + 1
	aD = aC
	goto E
an:
	if bv <= x {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16+x<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bx {
		aD = aB
		goto E
	}
	aC = aB
	by = bx
	goto D
I:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b1
	k = b3
	goto j
aq:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		q = d
		z = c
		A = e
		B = f
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	p = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto aJ
	}
	ci = 0
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU + 1
	P = bT
	Q = aG
	goto H
aK:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bR + 1
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bS {
		P = af
		Q = aF
		goto H
	}
	bT = af
	aG = aF
	bU = bS
	goto G
F:
	if O < 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dv = m.G1
	dw = m.G38
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, dv+88972, b)
	a = m.M
	q = d
	z = c
	A = e
	B = f
	goto a
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bO == 2 {
		goto aK
	}
	O = bO
	goto F
aM:
	if O < 0 {
		q = d
		z = c
		A = e
		B = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bP = m.G1
	if O == 1 {
		goto aN
	}
	bQ = 18628
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP + bQ
	dz = m.G38
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bP+37992, b+16)
	a = m.M
	q = d
	z = c
	A = e
	B = f
	goto a
aN:
	bQ = 89434
	goto aO
aJ:
	R = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		ci = 1
		goto Q
	}
	dD = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dE = Fn1095(m, dD)
	a = m.M
	if !(0 <= dE) {
		cb = e
		cc = p
		cd = f
		ce = R
		cf = c
		ag = h
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		j = p
		k = R
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		j = p
		k = R
		goto j
	}
	b1 = p
	b2 = h
	b3 = R
	goto I
aF:
	cn = 89434
	goto aG
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a9, b, ba, N, O, ab, bb, bc, l, C, bd, be, bf, D, ac int32
	var P, ad, E, ae, bg, af, ag, u, bh, F, bi, bj, bk, ah, ai, bl int32
	var aj, ak, al, am, an, ao, c, ap, bm, Q, bn, v, aq, ar, bo, bp int32
	var bq, as, j, br, bs, R, S, at, au, av, aw, r, w, ax, ay, az int32
	var aA, aB, aC, aD, G, s, aE, bt, bu, aF, aG, aH, H, bv, aI, d int32
	var T, I, n, h, bw, bx, aJ, by, U, aK, V, aL, W, aM, X, aN int32
	var aO, bz, bA, bB, aP, aQ, aR, aS, e, aT, Y, aU, bC, bD, bE, Z int32
	var aV, bF, bG, bH, x, bI, bJ, bK, bL, i, y, z, aW, A, aX, aY int32
	var bM, J, K, o, p, t, aZ, a0, a1, a2, f, g, a3, k, q, a4 int32
	var a5, L, a6, a7, B int32
	var bN, a8 int64
	_, _, _ = bf, bh, bk
	aa = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ba = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == aa {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 24152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 89434
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, F+88888, b)
	a = m.M
b:
	ao = m.G1
	Fn1227(m, ao+24129, 481, ao+1069)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		B = k
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		B = k
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		B = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = k
	goto d
a:
	a3 = m.G1
	Fn1227(m, a3+24129, f, a3+1069)
	a = m.M
	k = 0
	q = g
	goto c
p:
	ap = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[43])))
	Q = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[44])))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bm, Q, bn)
	a = m.M
	if v == 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		j = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
	j = v
q:
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = m.G28
	if br == bs {
		goto D
	}
	r = 0
	w = j
	ax = b + 60
	ay = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	az = Fn1223(m, w, ax, ay)
	a = m.M
	if r == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if az != 0 {
		goto F
	}
	f = 482
	g = c
	goto a
s:
	bl = *(*int32)(unsafe.Add(a, uint32(E)+152))
	aj = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if aj != 0 {
		c = aj
		goto p
	}
	ak = 481
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = ak
		g = al
		goto a
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = ak
	g = an
	goto a
G:
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	ad = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[45])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
	if ae < 1 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bg != 16 {
		goto s
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46]))) = ag
	u = *(*int32)(unsafe.Add(a, uint32(af+762676+ag<<2)+2200))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(u))) = a8
	bh = m.Env.PyObject_Init(m, u, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto p
m:
	if l2 != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	P = D
	goto g
n:
	bb = m.G1
	bc = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, N, bb+24152)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < 0 {
		goto G
	}
	if l2 != 0 {
		P = l
		goto g
	}
	if l != 0 {
		P = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 24152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 89434
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, C+88888, b+32)
	a = m.M
	goto b
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto n
C:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto t
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ar, bp)
	a = m.M
	if bq != 0 {
		goto J
	}
	f = 482
	g = c
	goto a
t:
	as = Fn1230(m, Q)
	a = m.M
	if as != 0 {
		j = as
		goto q
	}
	f = 482
	g = c
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
D:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
K:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
L:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	r = S
	w = R
	ax = b + 56
	ay = 2
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = 487
		g = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bt = m.G20
	if aE == bt {
		goto M
	}
	bu = m.G21
	if aE != bu {
		goto N
	}
M:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if aF <= 1073741823 {
		goto O
	}
	d = s
	T = 0
	I = 0
v:
	n = T
	h = 0
P:
	if I != 0 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G20
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bw != bx {
		goto R
	}
	if aJ <= n {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(by+n<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if aK < 1073741824 {
		W = U
		aM = aK
		goto w
	}
	X = U
x:
	aW = n + 1
	A = X
S:
	if h == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	bM = m.Env.PyDict_SetItem(m, G, A, A)
	a = m.M
	if bM == 0 {
		n = aW
		h = A
		goto P
	}
	J = d
	K = A
i:
	Fn1203(m, K)
	a = m.M
	o = J
	p = 487
	t = G
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if o == 0 {
		f = p
		g = c
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		f = p
		g = c
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		f = p
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = p
	g = c
	goto a
N:
	aH = 0
	H = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if H != 0 {
		goto T
	}
	J = 0
	K = aH
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(s))) = aF + 1
	aG = 0
	d = s
	T = aG
	I = aG
	goto v
T:
	bv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bv)+112))
	if aI == 0 {
		J = H
		K = aH
		goto i
	}
	d = H
	T = -1
	I = aI
	goto v
e:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if h == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto U
	}
	f = 489
	g = c
	goto a
Q:
	aN = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aN != 0 {
		aW = n
		A = aN
		goto S
	}
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto e
	}
	bz = m.G37
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn1253(m, aO, bA)
	a = m.M
	if bB == 0 {
		J = d
		K = h
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
	X = W
	goto x
R:
	if aJ <= n {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		X = V
		goto x
	}
	W = V
	aM = aL
	goto w
U:
	aT = 0
	Y = 489
	aU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[47])))
	bD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[48])))
	bE = m.Env.PyDict_SetItem(m, e, bC, bD)
	a = m.M
	if bE < aT {
		o = aT
		p = Y
		t = e
		goto j
	}
	Z = 0
	aV = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[49])))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[48])))
	bH = m.Env.PyDict_SetItem(m, e, bF, bG)
	a = m.M
	if bH < Z {
		o = Z
		p = Y
		t = e
		goto j
	}
	x = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	i = Fn1222(m, x+616536, bI, c, bJ, bK, bL)
	a = m.M
	if i == 0 {
		o = Z
		p = Y
		t = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = e
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	if y == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= z {
		k = i
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	if z == 1073741823 {
		k = i
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		k = i
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = i
	q = c
	goto c
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b5, b, b6, V, W, ag, b7, b8, o, F, b9, ca, cb, G, ah int32
	var g, X, cc, ai, cd, aj, ce, H, cf, cg, ch, ak, al, ci, k, cj int32
	var am, an, p, ck, ao, ap, aq, c, cl, ar, as, q, at, au, av, I int32
	var cm, r, aw, cn, J, Y, ax, ay, az, aA, C, v, aB, aC, aD, D int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, K, co, Z, s, cp, aN, aa int32
	var aO, ab, aP, cq, t, d, e, cr, aQ, cs, aR, ct, cu, f, L, cv int32
	var cw, cx, cy, aS, aT, aU, aV, cz, aW, cA, aX, cB, cC, h, aY, aZ int32
	var a0, cD, cE, N, a1, ac, a2, a3, a4, a5, a6, O, a7, a8, a9, ba int32
	var bb, bc, cF, bd, cG, be, cH, bf, bg, w, bh, x, l, y, z, cI int32
	var bi, cJ, cK, cL, bj, cM, cN, cO, cP, i, bk, bl, bm, bn, cQ, cR int32
	var cS, cT, cU, ad, bo, bp, cV, P, u, bq, Q, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, R, bE, bF, bG, bH, bI, bJ, cW int32
	var cX, bK, cY, cZ, c0, c1, A, bL, bM, bN, bO, bP, c2, c3, ae, bQ int32
	var bR, c4, c5, j, S, bS, bT, n, T, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, B, U, b2, b3, b4, E int32
	var c6 int64
	_, _ = cb, ch
	af = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	b6 = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	if l3 == af {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 34566
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 89434
	cf = m.G13
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, H+88888, b)
	a = m.M
b:
	b4 = m.G1
	Fn2503(m, b4+34504, 94, b4+2152)
	a = m.M
	E = 0
e:
	m.G0 = b + 80
	return E
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	if k != 0 {
		goto W
	}
	n = 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	bY = m.G1
	Fn2503(m, bY+34504, 103, bY+2152)
	a = m.M
	B = 0
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		E = B
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		E = B
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b3
	if b3 != 0 {
		E = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = B
	goto e
X:
	ci = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	k = ci
	goto C
Y:
	if o == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	cc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[54])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aj == X {
		goto X
	}
	ce = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	k = ce
	goto C
A:
	if l2 != 1 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	g = G
	goto j
B:
	b7 = m.G1
	b8 = Fn2558(m, l3, l1+l2<<2, b+56, b+52, l2, V, b7+34566)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b8 < 0 {
		goto Y
	}
	if l2 != 0 {
		g = o
		goto j
	}
	if o != 0 {
		g = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 34566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 89434
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+88888, b+32)
	a = m.M
	goto b
U:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto B
c:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		B = bZ
		goto D
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	B = b1
	goto D
W:
	cj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[55])))
	p = m.Env.X_PyType_Lookup(m, am, an)
	a = m.M
	if p == 0 {
		goto ab
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(ck)+136))
	if ao != 0 {
		goto ac
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		c = p
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	c = p
E:
	cl = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[56])))
	q = m.Env.X_PyType_Lookup(m, ar, as)
	a = m.M
	if q == 0 {
		goto ad
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+136))
	if au != 0 {
		goto ae
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	aw = at
ag:
	cn = m.G28
	if aw == cn {
		goto ah
	}
	C = r
	v = 0
	aB = b + 60
	aC = -2147483648
ai:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	D = Fn2517(m, C, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if v == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if D == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto H
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(K)+92))
	Z = co
aj:
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if s == 0 {
		goto ak
	}
	cp = m.G5
	if s != cp {
		goto al
	}
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aN != 0 {
		Z = aN
		goto aj
	}
	aa = 0
	t = aa
	d = aa
	e = aa
g:
	cr = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[57])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aR == 0 {
		goto am
	}
	ct = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	f = ct
an:
	L = 104
	if f == 0 {
		w = L
		goto d
	}
	cv = m.G11
	if f == cv {
		goto I
	}
	cw = m.G12
	if f == cw {
		goto I
	}
	cx = m.G5
	if f != cx {
		goto ao
	}
I:
	cy = m.G11
	aT = base.B2i32(f == cy)
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if aT == 0 {
		goto aq
	}
	cz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[54])))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aX == 0 {
		goto ar
	}
	cB = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	h = cB
as:
	aY = 105
	if h == 0 {
		w = aY
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ + 1
at:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	N = m.Env.PyObject_VectorcallMethod(m, cE, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto m
	}
	ac = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		a3 = ac
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2
au:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if N == 0 {
		w = aY
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		n = j
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		n = j
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		n = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	n = j
	goto f
n:
	j = 0
	goto a
ab:
	c4 = m.G4
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetObject(m, c5, an)
	a = m.M
	goto n
ac:
	aq = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, p, k, am)
	a = m.M
	if aq == 0 {
		goto n
	}
	c = aq
	goto E
l:
	ae = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		j = ae
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		j = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = ae
	goto a
ad:
	c2 = m.G4
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetObject(m, c3, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto l
ae:
	I = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, q, k, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	if I == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	r = I
	aw = cm
	goto ag
ah:
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
av:
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto K
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	C = J
	v = Y
	aB = b + 56
	aC = 1
	goto ai
al:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP + 1
ay:
	cq = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	d = cq
	e = ab
	goto g
L:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto c
o:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if A == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto c
	}
	bP = A
	goto L
az:
	cW = m.G1
	cX = m.Env.Py_EnterRecursiveCall(m, cW+9520)
	a = m.M
	if cX != 0 {
		goto N
	}
	bK = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bK != 0 {
		A = bK
		goto o
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto N
	}
	cZ = m.G1
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+36487)
	a = m.M
N:
	A = 0
	goto o
d:
	bh = m.G1
	Fn2503(m, bh+34504, w, bh+2152)
	a = m.M
	Fn2504(m, K, b+76, b+68, b+72)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if z == 0 {
		u = l
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cI)+64))
	if bi != 0 {
		goto aA
	}
	cJ = m.Env.PyObject_Call(m, c, z, int32(0))
	a = m.M
	i = cJ
O:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto Q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if i == 0 {
		u = l
		goto p
	}
	cQ = m.G11
	if i == cQ {
		goto R
	}
	cR = m.G12
	if i == cR {
		goto R
	}
	cS = m.G5
	if i != cS {
		goto aB
	}
R:
	cT = m.G11
	ad = base.B2i32(i == cT)
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto S
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if ad < 0 {
		u = l
		goto p
	}
	if ad != 0 {
		goto aD
	}
	cV = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2556(m, cV, x, l, y)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	u = P
p:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	if Q == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if d == 0 {
		j = u
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		j = u
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		j = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = u
	goto a
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		w = L
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		w = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	w = L
	goto d
aq:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if e == O {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	cF = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[59])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if be != 0 {
		goto az
	}
	cH = m.Env.PyObject_Call(m, c, bd, int32(0))
	a = m.M
	A = cH
	goto o
am:
	cu = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	f = cu
	goto an
ao:
	aS = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aS < 0 {
		goto aE
	}
	aT = aS
	goto ap
ar:
	cC = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	h = cC
	goto as
aD:
	if x == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if l == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto w
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if y == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(K)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = t
	if R == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if d == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ == 0 {
		bP = d
		goto L
	}
	goto c
aA:
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+9520)
	a = m.M
	if cL != 0 {
		goto T
	}
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bj != 0 {
		i = bj
		goto O
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM != 0 {
		goto T
	}
	cN = m.G1
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+36487)
	a = m.M
T:
	i = 0
	goto O
aB:
	cU = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ad = cU
	goto aC
}
func Fn2906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aP, cD, Y, aQ, aw, aR, ax, aS, cE, aT, cF, ay, aU, az int32
	var aV, Z, cG, cH, cI, cJ, aW, cK, aX, aA, aB, aY, cL, aZ, a0, aC int32
	var x, y, cM, cN, cO, cP, a1, cQ, a2, h, aD, cR, a3, cS, cT, e int32
	var a4, a5, a6, G, a7, cU, a8, cV, cW, aE, cX, cY, a9, cZ, ba, c0 int32
	var c1, c2, c3, z, bb, bc, c4, c5, f, bd, be, bf, c6, c7, bg, bh int32
	var bi, bj, bk, aa, aF, c8, bl, bm, c9, aG, ab, ac, ad, bn, H, d int32
	var ae, aH, i, g, k, da, db, bo, dc, aI, bp, aJ, bq, aK, br, af int32
	var aL, bs, dd, de, df, bt, bu, bv, bw, bx, ag, ah, by, dg, dh, bz int32
	var di, dj, c, bA, bB, bC, bD, dk, dl, A, aM, bE, bF, bG, dm, dn int32
	var do, dp, dq, dr, ds, dt, bH, bI, du, B, C, dv, dw, I, J, bJ int32
	var bK, aN, aO, bL, bM, q, n, ai, aj, dx, bN, bO, bP, bQ, bR, bS int32
	var bT, j, bU, bV, bW, bX, bY, bZ, dy, dz, dA, dB, o, b0, b1, b2 int32
	var b3, dC, dD, dE, dF, l, dG, b4, b5, b6, b7, dH, b8, b9, ca, ak int32
	var al, am, an, cb, K, L, N, O, P, Q, cc, cd, R, S, T, U int32
	var V, r, s, t, u, v, ce, cf, w, ao, ap, aq, cg, ch, ci, cj int32
	var ck, D, E, F, cl, cm, cn, co, cp, cq, p, ar, cr, cs, as, ct int32
	var cu, W, at, dI, dJ, dK, au, cv, cw, av, cx, cy, cz, X int32
	var dL, dM, dN, cA, cB int64
	var dO float64
	_, _ = cI, dK
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	dL = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	if l3 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto x
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto y
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 51283
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 18628
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, Z+88888, b)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	cz = m.G1
	Fn2755(m, cz+51269, 356, cz+1948)
	a = m.M
	X = 0
e:
	m.G0 = b + 80
	return X
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cv {
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cw
	if cw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 51283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 18628
	dI = m.G13
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, at+88888, b+32)
	a = m.M
	goto c
W:
	W = x + 2
	goto a
X:
	W = x + 3
	goto a
f:
	cQ = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[62])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a3 == 0 {
		goto Y
	}
	cS = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, aD, a2)
	a = m.M
	e = cS
Z:
	if e != 0 {
		goto aa
	}
	a4 = m.G1
	Fn2755(m, a4+51269, 359, a4+1948)
	a = m.M
	p = 0
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		X = p
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ct {
		X = p
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	if cu != 0 {
		X = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = p
	goto e
z:
	aX = (2 - l2) & 3
	if aX == 0 {
		aC = l2
		goto ab
	}
	aA = l2
	aB = b + 56 + l2<<2
	aY = aX
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cL == 0 {
		W = aA
		goto a
	}
	aZ = aA + 1
	a0 = aY + -1
	if a0 != 0 {
		aA = aZ
		aB = aB + 4
		aY = a0
		goto ac
	}
	aC = aZ
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	x = aC
	y = b + 56 + aC<<2
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if cM == 0 {
		W = x
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cN != 0 {
		goto ae
	}
	W = x + 1
	goto a
T:
	cJ = m.G1
	aW = 0
	cK = Fn2840(m, l3, aQ, b+64, b+56, l2, Y, cJ+51283, aW)
	a = m.M
	if cK < aW {
		goto c
	}
	goto z
x:
	if l2 != 2 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto f
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aS + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	cE = m.G1
	aT = 0
	cF = Fn2840(m, l3, aQ, b+64, b+56, l2, Y, cE+51283, aT)
	a = m.M
	if cF < aT {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
U:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto y
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cO == 0 {
		goto W
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cP == 0 {
		goto X
	}
	a1 = x + 4
	if a1 != 2 {
		x = a1
		y = y + 16
		goto ad
	}
	goto f
Y:
	cT = m.Env.PyObject_GetAttr(m, aD, a2)
	a = m.M
	e = cT
	goto Z
aa:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	a6 = m.Env.PyObject_Size(m, h)
	a = m.M
	if a6 == -1 {
		goto h
	}
	G = m.Env.PyLong_FromSsize_t(m, a6)
	a = m.M
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a7 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	a8 = b + 68
	cV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[64])))
	cW = m.G45
	aE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if cV != aE {
		goto aj
	}
	a9 = 24
ak:
	cZ = m.G45
	ba = *(*int32)(unsafe.Add(a, uint32(cZ+a9)))
	if ba == 0 {
		goto A
	}
	c0 = m.G45
	c1 = m.T0[ba].(func(*base.Module, int32, int32, int32, int32) int32)(m, c0, a8, -2147483646, 0)
	a = m.M
	z = c1
al:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	f = Fn2741(m, c5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if f == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G20
	if bf == c6 {
		goto am
	}
	c7 = m.G21
	if bf != c7 {
		goto an
	}
am:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg <= 1073741823 {
		goto ao
	}
	H = 0
	d = f
	ae = 0
m:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	i = aH
	g = aH
	k = ae
n:
	if H != 0 {
		goto ap
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if da != db {
		goto aq
	}
	if bo <= k {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dc+k<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bp < 1073741824 {
		aK = aI
		br = bp
		goto D
	}
	af = aI
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ag = af
	ah = k + 1
ar:
	by = m.G5
	if ag == by {
		c = by
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dh = m.G26
	if dg == dh {
		c = ag
		goto o
	}
	bz = 0
	di = Fn2907(m, b+76)
	a = m.M
	if bz <= di {
		goto as
	}
	ak = bz
	al = i
	am = g
	an = 360
F:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cb == 0 {
		r = ak
		s = al
		t = am
		u = d
		v = an
		goto j
	}
	K = ak
	L = cb
	N = al
	O = am
	P = d
	Q = an
G:
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		R = K
		S = N
		T = O
		U = P
		V = Q
		goto p
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		R = K
		S = N
		T = O
		U = P
		V = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	R = K
	S = N
	T = O
	U = P
	V = Q
p:
	if U == 0 {
		w = R
		ao = S
		ap = T
		aq = V
		goto q
	}
	r = R
	s = S
	t = T
	u = U
	v = V
j:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		w = r
		ao = s
		ap = t
		aq = v
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		w = r
		ao = s
		ap = t
		aq = v
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = r
	ao = s
	ap = t
	aq = v
q:
	if w == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	ci = m.G1
	Fn2755(m, ci+51269, aq, ci+1948)
	a = m.M
	cj = ao
	ck = ap
at:
	D = 0
	E = cj
	F = ck
H:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto I
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if E == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if F == 0 {
		p = D
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cp {
		p = D
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cq
	if cq != 0 {
		p = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	p = D
	goto g
h:
	ca = m.G1
	Fn2755(m, ca+51269, 360, ca+1948)
	a = m.M
	cj = a5
	ck = 0
	goto at
A:
	c2 = m.G45
	c3 = m.Env.PyObject_VectorcallDict(m, c2, a8, int32(-2147483646), int32(0))
	a = m.M
	z = c3
	goto al
aj:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+85)))
	if cX&8 == 0 {
		goto A
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	a9 = cY
	goto ak
J:
	if 1073741823 < aG {
		H = ab
		d = ac
		ae = ad
		goto m
	}
	bn = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		H = ab
		d = ac
		ae = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	H = ab
	d = ac
	ae = ad
	goto m
an:
	bj = 360
	bk = 0
	aa = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aa != 0 {
		goto au
	}
	aF = 0
	K = aF
	L = f
	N = bk
	O = aF
	P = aF
	Q = bj
	goto G
ao:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	bi = 0
	aG = bh
	ab = bi
	ac = f
	ad = bi
	goto J
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	if bl == 0 {
		bm = 0
		K = bm
		L = f
		N = bk
		O = bm
		P = aa
		Q = bj
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = c9
	ab = bl
	ac = aa
	ad = -1
	goto J
i:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		D = bv
		E = i
		F = g
		goto H
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	D = bx
	E = i
	F = g
	goto H
ap:
	aL = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	if aL != 0 {
		ag = aL
		ah = k
		goto ar
	}
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto i
	}
	dd = m.G37
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn2777(m, bs, de)
	a = m.M
	if df != 0 {
		goto av
	}
	r = 0
	s = i
	t = g
	u = d
	v = 360
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(aK))) = br + 1
	af = aK
	goto E
aq:
	if bo <= k {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bq {
		af = aJ
		goto E
	}
	aK = aJ
	br = bq
	goto D
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
o:
	if i == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bC + 1
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = m.G26
	dl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[63])))
	if bD != dk {
		goto ax
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM&1 == 0 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		C = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bE + 1
	C = A
L:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dw = m.G28
	if dv == dw {
		goto az
	}
	q = e
	n = 0
	ai = -2147483647
	aj = b + 68
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	dx = Fn2741(m, q, aj, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	if n == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bT = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j != 0 {
		goto aA
	}
	r = bT
	s = c
	t = g
	u = d
	v = 362
	goto j
as:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = dj
	goto o
b:
	if B != 0 {
		C = B
		goto L
	}
	ak = e
	al = c
	am = g
	an = 362
	goto F
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bF != 0 {
		goto aC
	}
	bI = bH
aD:
	du = m.Env.PyLong_FromLong(m, bI+1)
	a = m.M
	B = du
	goto b
ax:
	dr = m.G27
	if bD != dr {
		goto aE
	}
	dO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ds = m.Env.PyFloat_FromDouble(m, base.F64_add(dO, float64(1)))
	a = m.M
	B = ds
	goto b
ay:
	bF = aM & 2
	bG = int32(uint32(aM) >> 3)
	if bG == 1 {
		goto aB
	}
	if bG != 2 {
		goto aF
	}
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cA = dM<<30 | dN
	if bF != 0 {
		goto aG
	}
	cB = cA
aH:
	dm = m.Env.PyLong_FromLongLong(m, cB+1)
	a = m.M
	B = dm
	goto b
aF:
	dn = m.G26
	do = *(*int32)(unsafe.Add(a, uint32(dn)+48))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	B = dq
	goto b
aG:
	cB = 0 - cA
	goto aH
aE:
	dt = m.Env.PyNumber_Add(m, c, A)
	a = m.M
	B = dt
	goto b
aC:
	bI = 0 - bH
	goto aD
az:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bK + 1
aJ:
	aN = 2
	aO = b + 64
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		q = I
		n = J
		ai = aN
		aj = aO
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		q = I
		n = J
		ai = aN
		aj = aO
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = I
	n = J
	ai = aN
	aj = aO
	goto u
aA:
	if g == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+56))
	if bY == 0 {
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bZ == 0 {
		goto O
	}
	dy = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	o = dy
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o != 0 {
		goto aK
	}
	r = bT
	s = c
	t = j
	u = d
	v = 363
	goto j
O:
	if bX == 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if dz != 0 {
		dA = Fn2902(m, h, j)
		a = m.M
		o = dA
		goto P
	}
aL:
	dB = Fn2903(m, h, j)
	a = m.M
	o = dB
	goto P
aK:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+52))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if b2 == 0 {
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto Q
	}
	dC = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	l = dC
R:
	if l != 0 {
		goto aM
	}
	b4 = 0
aN:
	ak = b4
	al = c
	am = j
	an = 363
	goto F
Q:
	if b1 == 0 {
		goto aO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if dD != 0 {
		dE = Fn2902(m, h, c)
		a = m.M
		l = dE
		goto R
	}
aO:
	dF = Fn2903(m, h, c)
	a = m.M
	l = dF
	goto R
aP:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	dH = m.Env.PyObject_SetItem(m, h, j, l)
	a = m.M
	if b7 <= dH {
		goto aQ
	}
	R = l
	S = c
	T = j
	U = d
	V = 363
	goto p
aM:
	dG = m.Env.PyObject_SetItem(m, h, c, o)
	a = m.M
	if 0 <= dG {
		goto aP
	}
	b4 = l
	goto aN
aQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		i = c
		g = j
		k = ah
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		i = c
		g = j
		k = ah
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = c
	g = j
	k = ah
	goto n
}
func Fn4616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, av, b3, I, aw, X, ax, Y, ay, b4, b5, Z, az, aa, aA int32
	var J, b6, b7, b8, b9, ca, aB, ab, ac, aC, cb, aD, aE, ad, u, v int32
	var cc, cd, ce, cf, aF, d, ae, aG, af, cg, ch, aH, K, ci, cj, aI int32
	var ck, aJ, cl, ag, cm, ah, e, aK, L, cn, co, w, cp, cq, k, cr int32
	var aL, cs, aM, ct, cu, i, aN, aO, cv, cw, ai, aj, aP, aQ, aR, aS int32
	var x, ak, aT, aU, aV, aW, aX, cx, g, cy, cz, cA, cB, aY, aZ, a0 int32
	var a1, a2, y, cC, cD, cE, cF, cG, cH, z, cI, cJ, l, cK, a3, cL int32
	var a4, cM, cN, j, a5, a6, cO, cP, al, am, a7, a8, a9, ba, an, bb int32
	var A, bc, bd, be, bf, cQ, h, cR, cS, cT, cU, bg, bh, bi, bj, bk int32
	var ao, cV, cW, cX, cY, cZ, c0, ap, bl, c1, c2, bm, c3, c4, c5, c6 int32
	var c7, aq, c8, bn, c9, da, db, dc, f, N, bo, bp, dd, de, ar, c int32
	var bq, as, br, bs, bt, bu, df, dg, bv, dh, di, dj, dk, bw, bx, dl int32
	var dm, at, B, by, au, bz, bA, bB, bC, dn, do, bD, dp, dq, dr, ds int32
	var bE, bF, n, o, O, P, Q, bG, bH, p, q, r, s, t, R, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, C, D, bQ, E, F, bR, bS, S, bT int32
	var bU, T, bV, bW, G, U, dt, du, dv, V, bX, bY, W, bZ, b0, b1 int32
	var H int32
	var dw int64
	_, _, _, _ = b8, dk, ds, dv
	b2 = m.G0
	b = b2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	av = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	dw = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	if l3 == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto t
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto u
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 39596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 18628
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, J+88888, b+32)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	b1 = m.G1
	Fn4549(m, b1+39334, 61, b1+1018)
	a = m.M
	H = 0
e:
	m.G0 = b + 128
	return H
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 39596
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 18628
	dt = m.G13
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, U+88888, b+64)
	a = m.M
	goto c
N:
	G = u + 2
	goto b
O:
	G = u + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		af = ae
		goto P
	}
	aG = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	af = aG
P:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = m.G27
	if cg != ch {
		goto Q
	}
	if 1073741823 < af {
		ag = d
		goto l
	}
	aH = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	ah = aH
	e = d
R:
	if 1073741823 < ah {
		goto v
	}
	aK = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[68])))
	if co == L {
		goto g
	}
	w = 63
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[69])))
	k = Fn4541(m, cq)
	a = m.M
	if k == 0 {
		bG = w
		goto w
	}
	cr = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[70])))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aM == 0 {
		goto S
	}
	ct = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, k, aL)
	a = m.M
	i = ct
T:
	if i != 0 {
		goto U
	}
	p = 0
	q = k
	r = e
	s = L
	t = w
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if p == 0 {
		C = r
		D = t
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		C = r
		D = t
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		C = r
		D = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = r
	D = t
i:
	bQ = m.G1
	Fn4549(m, bQ+39334, D, bQ+1018)
	a = m.M
	E = C
	F = 0
V:
	if E == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if T == 0 {
		H = F
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		H = F
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		H = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = F
	goto e
x:
	aB = (2 - l2) & 3
	if aB == 0 {
		ad = l2
		goto W
	}
	ab = l2
	ac = b + 112 + l2<<2
	aC = aB
X:
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cb == 0 {
		G = ab
		goto b
	}
	aD = ab + 1
	aE = aC + -1
	if aE != 0 {
		ab = aD
		ac = ac + 4
		aC = aE
		goto X
	}
	ad = aD
W:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = ad
	v = b + 112 + ad<<2
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if cc == 0 {
		G = u
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cd != 0 {
		goto Z
	}
	G = u + 1
	goto b
K:
	b9 = m.G1
	ca = Fn4594(m, l3, aw, b+96, b+112, l2, I, b9+39596)
	a = m.M
	if ca < 0 {
		goto c
	}
	goto x
t:
	if l2 != 2 {
		goto M
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	goto f
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	b4 = m.G1
	b5 = Fn4594(m, l3, aw, b+96, b+112, l2, I, b4+39596)
	a = m.M
	if b5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
L:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto u
Z:
	ce = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if ce == 0 {
		goto N
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cf == 0 {
		goto O
	}
	aF = u + 4
	if aF != 2 {
		u = aF
		v = v + 16
		goto Y
	}
	goto f
l:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = cm
	e = ag
	goto R
Q:
	K = Fn4610(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	if K == 0 {
		C = d
		D = 62
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cj = m.G27
	if ci == cj {
		ag = K
		goto l
	}
	aI = 0
	ck = Fn4611(m, b+124)
	a = m.M
	if !(aI <= ck) {
		aJ = 0
		p = aI
		q = aJ
		r = d
		s = aJ
		t = 62
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = cl
	goto l
w:
	bH = 0
	p = bH
	q = bH
	r = e
	s = L
	t = bG
	goto h
j:
	p = O
	q = P
	r = e
	s = 0
	t = Q
	goto h
a:
	O = n
	P = 0
	Q = o
	goto j
y:
	n = 0
	o = bF
	goto a
g:
	c7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[71])))
	c8 = m.G5
	if aq == c8 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	da = m.G10
	if bn == da {
		goto z
	}
	if c9&268435456 == 0 {
		goto z
	}
ae:
	db = m.Env.PyNumber_Remainder(m, aq, e)
	a = m.M
	f = db
af:
	N = 66
	if f == 0 {
		bG = N
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
ag:
	bp = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	ar = 0
	c = m.Env.PyObject_VectorcallMethod(m, de, b+96, int32(-2147483646), ar)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto r
	}
	as = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		bs = as
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto r
	}
	bs = br
ah:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		bE = ar
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = m.G10
	if bu == df {
		goto B
	}
	dg = m.G5
	if c == dg {
		goto B
	}
	bv = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dh
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bv+18399, b+16)
	a = m.M
	O = c
	P = ar
	Q = N
	goto j
S:
	cu = m.Env.PyObject_GetAttr(m, k, aL)
	a = m.M
	i = cu
	goto T
U:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cw = m.G28
	if cv == cw {
		goto ai
	}
	x = i
	ak = 0
	aT = b + 100
	aU = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	aV = Fn4542(m, x, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	Fn4535(m, ak)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		g = aV
		goto ak
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g = cx
ak:
	if g == 0 {
		bF = w
		goto y
	}
	cy = m.G11
	if g == cy {
		goto D
	}
	cz = m.G12
	if g == cz {
		goto D
	}
	cA = m.G5
	if g != cA {
		goto am
	}
D:
	cB = m.G11
	a0 = base.B2i32(g == cB)
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	if a0 == y {
		goto ao
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[74])))
	cE = m.G50
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	Fn4595(m, cF, cD)
	a = m.M
	n = y
	o = w
	goto a
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	x = ai
	ak = aj
	aT = b + 96
	aU = 2
	goto aj
am:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aZ < aY {
		n = aY
		o = w
		goto a
	}
	a0 = aZ
	goto an
ao:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[68])))
	if cH == 0 {
		goto g
	}
	z = 64
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[69])))
	l = Fn4541(m, cJ)
	a = m.M
	if l == 0 {
		n = y
		o = z
		goto a
	}
	cK = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[75])))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if a4 == 0 {
		goto ar
	}
	cM = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l, a3)
	a = m.M
	j = cM
as:
	if j != 0 {
		goto at
	}
	p = y
	q = 0
	r = e
	s = l
	t = z
	goto h
ar:
	cN = m.Env.PyObject_GetAttr(m, l, a3)
	a = m.M
	j = cN
	goto as
at:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G28
	if cO == cP {
		goto au
	}
	an = 0
	bb = b + 100
	A = j
	bc = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	bd = Fn4542(m, A, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	Fn4535(m, an)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		h = bd
		goto aw
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = cQ
aw:
	if h == 0 {
		bF = z
		goto y
	}
	cR = m.G11
	if h == cR {
		goto H
	}
	cS = m.G12
	if h == cS {
		goto H
	}
	cT = m.G5
	if h != cT {
		goto ay
	}
H:
	cU = m.G11
	bi = base.B2i32(h == cU)
az:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	if bi == ao {
		goto aA
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[76])))
	cX = m.G50
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	Fn4595(m, cY, cW)
	a = m.M
	n = ao
	o = z
	goto a
au:
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
aC:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	an = am
	bb = b + 96
	A = al
	bc = 2
	goto av
ay:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bh < bg {
		n = bg
		o = z
		goto a
	}
	bi = bh
	goto az
aA:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[68])))
	if c0 == 0 {
		goto g
	}
	ap = 0
	bl = 65
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[77])))
	bm = Fn4617(m, e, c2)
	a = m.M
	if bm < ap {
		n = ap
		o = bl
		goto a
	}
	if bm != 0 {
		goto g
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[78])))
	c5 = m.G50
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Fn4595(m, c6, c4)
	a = m.M
	n = ap
	o = bl
	goto a
z:
	dc = m.Env.PyUnicode_Format(m, aq, e)
	a = m.M
	f = dc
	goto af
A:
	O = 0
	P = bE
	Q = N
	goto j
B:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aD:
	bx = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	at = 0
	B = m.Env.PyObject_VectorcallMethod(m, dm, b+96, int32(-2147483646), at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto s
	}
	au = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		bA = au
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz
aE:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if B == 0 {
		bE = at
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dn = m.G10
	if bC == dn {
		goto aF
	}
	do = m.G5
	if B != do {
		bD = m.G1
		dp = *(*int32)(unsafe.Add(a, uint32(bC)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bD + 18771
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
		dq = m.G13
		dr = *(*int32)(unsafe.Add(a, uint32(dq)))
		ds = m.Env.PyErr_Format(m, dr, bD+18399, b)
		a = m.M
		O = 0
		P = at
		Q = N
		goto j
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	E = e
	F = B
	goto V
}
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, b, aQ, cI, U, aR, ap, aS, aq, aT, ar, cJ, cK, as, aU, at int32
	var aV, V, cL, cM, cN, au, cO, cP, aW, av, aw, aX, cQ, aY, aZ, ax int32
	var x, y, cR, cS, cT, cU, a0, q, a1, ay, a2, cV, cW, j, a3, a4 int32
	var a5, a6, cX, cY, G, a7, az, a8, a9, ba, bb, cZ, bc, c0, bd, c1 int32
	var c2, h, be, bf, bg, c3, c4, bh, bi, bj, bk, W, bl, c5, bm, c6 int32
	var X, Y, aA, Z, bn, aa, c, H, bo, r, e, f, c7, c8, bp, c9 int32
	var aB, bq, aC, br, aD, bs, aE, bt, bu, da, db, dc, bv, bw, ab, dd int32
	var de, I, bx, by, bz, bA, bB, d, bC, df, dg, bD, bE, ac, bF, dh int32
	var bG, aF, bH, bI, J, di, dj, dk, dl, bJ, bK, dm, dn, do, ad, bL int32
	var aG, bM, bN, aH, bO, K, L, bP, bQ, i, bR, bS, dp, aI, l, N int32
	var dq, dr, bT, bU, bV, bW, bX, n, g, bY, bZ, b0, b1, b2, b3, b4 int32
	var ds, dt, b5, b6, b7, b8, b9, ca, cb, cc, du, cd, ce, dv, dw, dx int32
	var aJ, ae, af, aK, cf, cg, z, o, A, B, ch, ci, ag, ah, ai, aj int32
	var aL, aM, aN, aO, aP, s, C, t, u, v, w, cj, ck, cl, cm, cn int32
	var co, O, P, Q, cp, cq, cr, D, E, F, cs, ct, cu, cv, cw, cx int32
	var p, k, ak, cy, cz, al, cA, cB, R, am, dy, dz, dA, an, cC, cD int32
	var ao, cE, cF, cG, S, T int32
	var dB int64
	_, _, _, _, _ = cN, dl, do, dx, dA
	cH = m.G0
	b = cH - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aQ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI
	dB = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	if l3 == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto v
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto w
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 77611
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 18628
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, V+88888, b+48)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	cG = m.G1
	Fn4649(m, cG+77398, 568, cG+1526)
	a = m.M
	S = 0
	T = b
e:
	m.G0 = T + 128
	return S
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cC {
		goto d
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cD
	if cD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am + 77611
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am + 18628
	dy = m.G13
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, am+88888, b+80)
	a = m.M
	goto c
V:
	R = x + 2
	goto b
W:
	R = x + 3
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	j = m.Env.PyObject_VectorcallMethod(m, cW, b+104, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if j == 0 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a5 + 1
Z:
	a6 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	G = m.Env.PyObject_VectorcallMethod(m, cY, b+104, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto m
	}
	az = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		a9 = az
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8
aa:
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if G != 0 {
		goto ab
	}
Y:
	bb = m.G1
	Fn4649(m, bb+77398, 569, bb+1526)
	a = m.M
	p = 0
	k = b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if ak == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)+124))
	if al == 0 {
		S = p
		T = k
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		S = p
		T = k
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		S = p
		T = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	S = p
	T = k
	goto e
y:
	aW = (2 - l2) & 3
	if aW == 0 {
		ax = l2
		goto ac
	}
	av = l2
	aw = b + 120 + l2<<2
	aX = aW
ad:
	cQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cQ == 0 {
		R = av
		goto b
	}
	aY = av + 1
	aZ = aX + -1
	if aZ != 0 {
		av = aY
		aw = aw + 4
		aX = aZ
		goto ad
	}
	ax = aY
ac:
	if uint32(l2+1) < 3 {
		goto f
	}
	x = ax
	y = b + 120 + ax<<2
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	if cR == 0 {
		R = x
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cS != 0 {
		goto af
	}
	R = x + 1
	goto b
S:
	au = 0
	cO = m.G1
	cP = Fn4767(m, l3, aR, b+104, au, b+120, l2, U, cO+77611, au)
	a = m.M
	if cP < au {
		goto c
	}
	goto y
v:
	if l2 != 2 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	goto f
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = 0
	cJ = m.G1
	cK = Fn4767(m, l3, aR, b+104, ar, b+120, l2, U, cJ+77611, ar)
	a = m.M
	if cK < ar {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
T:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	goto w
af:
	cT = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cT == 0 {
		goto V
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cU == 0 {
		goto W
	}
	a0 = x + 4
	if a0 != 2 {
		x = a0
		y = y + 16
		goto ae
	}
	goto f
ab:
	cZ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[85])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bd == 0 {
		goto ak
	}
	c1 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ay, bc)
	a = m.M
	h = c1
al:
	if h != 0 {
		goto am
	}
	be = m.G1
	Fn4649(m, be+77398, 570, be+1526)
	a = m.M
	bf = 0
	cq = bf
	cr = bf
an:
	D = 0
	E = cq
	F = cr
z:
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if E == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		p = D
		k = b
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		p = D
		k = b
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		p = D
		k = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	p = D
	k = b
	goto g
ak:
	c2 = m.Env.PyObject_GetAttr(m, ay, bc)
	a = m.M
	h = c2
	goto al
am:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c3 = m.G20
	if bg == c3 {
		goto ao
	}
	c4 = m.G21
	if bg != c4 {
		goto ap
	}
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh <= 1073741823 {
		goto aq
	}
	aa = 0
	c = h
	H = 0
p:
	bo = 0
	r = aa
	e = bo
	f = bo
ar:
	if H != 0 {
		goto as
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c7 != c8 {
		goto at
	}
	if bp <= r {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c9+r<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bq < 1073741824 {
		aD = aB
		bs = bq
		goto B
	}
	aE = aB
C:
	bB = r + 1
	d = aE
au:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = m.G21
	if bC == df {
		goto av
	}
	dg = m.G20
	if bC != dg {
		goto aw
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD != 2 {
		J = bD
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		bG = bE
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bF + 1
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = dh
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bH <= 1073741823 {
		bN = ac
		aH = aF
		bO = bH
		goto E
	}
	K = ac
	L = aF
F:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		n = K
		g = L
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ == 0 {
		bV = d
		bW = K
		bX = L
		goto G
	}
	n = K
	g = L
i:
	if e == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	b2 = Fn4775(m, n, G)
	a = m.M
	if 0 <= b2 {
		goto ay
	}
	ag = 571
	ah = c
	ai = n
	aj = g
H:
	if ah != 0 {
		goto az
	}
	O = ag
	P = ai
	Q = aj
j:
	cp = m.G1
	Fn4649(m, cp+77398, O, cp+1526)
	a = m.M
	cq = P
	cr = Q
	goto an
k:
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		goto I
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if t == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if w == 0 {
		O = s
		P = u
		Q = v
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		O = s
		P = u
		Q = v
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		O = s
		P = u
		Q = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	O = s
	P = u
	Q = v
	goto j
t:
	s = aL
	C = aM
	t = aN
	u = aO
	v = aP
	w = 0
	goto k
a:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ag = 570
	ah = z
	ai = A
	aj = B
	goto H
K:
	if 1073741823 < aA {
		aa = X
		c = Y
		H = Z
		goto p
	}
	bn = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		aa = X
		c = Y
		H = Z
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aa = X
	c = Y
	H = Z
	goto p
ap:
	bk = 0
	W = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if W != 0 {
		goto aA
	}
	bl = 0
	z = bl
	o = h
	A = bk
	B = bl
	goto a
aq:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	bj = 0
	X = bj
	Y = h
	aA = bi
	Z = bj
	goto K
aA:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c5)+112))
	if bm == 0 {
		z = W
		o = h
		A = bk
		B = 0
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	X = -1
	Y = W
	aA = c6
	Z = bm
	goto K
aB:
	aL = 570
	aM = c
	aN = aJ
	aO = e
	aP = f
	goto t
L:
	aK = 570
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		s = aK
		C = c
		t = ae
		u = e
		v = f
		w = af
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		s = aK
		C = c
		t = ae
		u = e
		v = f
		w = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = aK
	C = c
	t = ae
	u = e
	v = f
	w = af
	goto k
M:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	du = Fn4776(m)
	a = m.M
	if du != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	cd = m.G1
	if l != 0 {
		goto aD
	}
	ce = 18628
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd + ce
	dv = m.G38
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, cd+37992, b+32)
	a = m.M
aC:
	aJ = 0
	if l == aJ {
		goto aB
	}
	ae = aJ
	af = 0
	goto L
aF:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b3 + 1
aG:
	b4 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	b5 = m.Env.PyObject_VectorcallMethod(m, dt, b+104, int32(-2147483646), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if b5 != 0 {
		goto aH
	}
	ag = 572
	ah = c
	ai = n
	aj = g
	goto H
h:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dd = m.G46
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	I = Fn4644(m, de, b+108, -2147483647, ab)
	a = m.M
	if I == ab {
		goto u
	}
	bx = 0
	Fn4683(m, I, bx, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	bA = m.G1
	Fn4649(m, bA+77398, 573, bA+1526)
	a = m.M
	D = ab
	E = e
	F = f
	goto z
as:
	bt = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bt != 0 {
		bB = r
		d = bt
		goto au
	}
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto h
	}
	da = m.G37
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = Fn4684(m, bu, db)
	a = m.M
	if dc != 0 {
		goto aI
	}
	aL = 570
	aM = c
	aN = 0
	aO = e
	aP = f
	goto t
B:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bs + 1
	aE = aD
	goto C
at:
	if bp <= r {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16+r<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < br {
		aE = aC
		goto C
	}
	aD = aC
	bs = br
	goto B
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
G:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	n = bW
	g = bX
	goto i
aw:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i == 0 {
		z = c
		o = d
		A = e
		B = f
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	l = m.T0[aI].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if l != 0 {
		goto aJ
	}
	ca = 0
	goto M
E:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bO + 1
	K = bN
	L = aH
	goto F
aK:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bL {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bL + 1
aL:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bM {
		K = ad
		L = aG
		goto F
	}
	bN = ad
	aH = aG
	bO = bM
	goto E
D:
	if J < 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	di = m.G1
	dj = m.G38
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, di+88972, b)
	a = m.M
	z = c
	o = d
	A = e
	B = f
	goto a
av:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bI == 2 {
		goto aK
	}
	J = bI
	goto D
aM:
	if J < 0 {
		z = c
		o = d
		A = e
		B = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bJ = m.G1
	if J == 1 {
		goto aN
	}
	bK = 18628
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ + bK
	dm = m.G38
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, bJ+37992, b+16)
	a = m.M
	z = c
	o = d
	A = e
	B = f
	goto a
aN:
	bK = 89434
	goto aO
aJ:
	N = m.T0[aI].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if N == 0 {
		ca = 1
		goto M
	}
	dq = m.T0[aI].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dr = Fn4773(m, dq, 2)
	a = m.M
	if !(0 <= dr) {
		ae = N
		af = i
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		n = l
		g = N
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		n = l
		g = N
		goto i
	}
	bV = i
	bW = l
	bX = N
	goto G
ay:
	if b2 == 0 {
		r = bB
		e = n
		f = g
		goto ar
	}
	goto aF
aH:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	D = b5
	E = n
	F = g
	goto z
aD:
	ce = 89434
	goto aE
az:
	aL = ag
	aM = ah
	aN = 0
	aO = ai
	aP = aj
	goto t
}
func Fn5398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b8, e, g, b9, ca, al, cb, cc, cd, ce, am, Q, cf, an, cg int32
	var ch, x, ao, ap, aq, ci, cj, ar, R, ck, as, cl, cm, p, cn, at int32
	var S, co, au, cp, cq, r, av, aw, ax, ay, az, aA, aB, K, cr, cs int32
	var E, aC, aD, aE, y, aF, aG, ct, cu, F, aH, aI, aJ, aK, aL, aM int32
	var cv, L, aN, aO, aP, z, aQ, cw, cx, aR, cy, cz, cA, f, cB, G int32
	var cC, cD, T, cE, cF, cG, aS, n, cH, cI, cJ, cK, cL, U, aT, aU int32
	var aV, cM, H, aW, aX, cN, aY, V, cO, aZ, cP, cQ, b, cR, a0, W int32
	var cS, a1, cT, cU, l, s, cV, a2, cW, a3, cX, cY, X, a4, cZ, c0 int32
	var c1, c2, Y, a5, A, a6, a7, a8, a9, ba, c, bb, c3, c4, bc, c5 int32
	var bd, be, c6, c7, c8, c9, bf, bg, da, db, bh, dc, bi, dd, bj, de int32
	var df, bk, dg, dh, bl, di, bm, bn, bo, dj, bp, bq, dk, dl, br, dm int32
	var bs, bt, dn, do, bu, bv, dp, bw, dq, bx, dr, by, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, o, dC, N, O, Z, bz, k, bA, bB, dD int32
	var bC, aa, dE, bD, dF, dG, bE, ab, bF, bG, dH, bH, ac, dI, bI, dJ int32
	var dK, q, dL, bJ, ad, dM, bK, dN, dO, t, bL, bM, bN, bO, bP, bQ int32
	var bR, dP, I, ae, bS, dQ, bT, bU, bV, P, dR, dS, J, bW, bX, bY int32
	var af, ag, ah, ai, B, u, C, D, bZ, b0, h, i, j, b1, b2, v int32
	var w, b3, b4, d, dT, b5, dU, b6 int32
	var b7, aj, dV float64
	_ = dA
	ak = 0
	b8 = m.G0
	e = b8 - 32
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b9 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		b6 = ak
	}
O:
	m.G0 = e + 32
	return b6
s:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b6 = dU
	goto O
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5273(m, l0)
	a = m.M
	goto s
a:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dT == 0 {
		goto d
	}
	b5 = m.G1
	Fn5379(m)
	a = m.M
	Fn5262(m, b5+7575, d, b5+778)
	a = m.M
	goto d
g:
	if w == 0 {
		d = v
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		d = v
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = v
	goto a
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		v = i
		w = j
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		v = i
		w = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = i
	w = j
	goto g
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if B == 0 {
		v = C
		w = D
		goto g
	}
	h = B
	i = C
	j = D
	goto b
l:
	B = ag
	u = ah
	C = ai
	D = 0
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cw = m.G9
	cx = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[89])))
	if aQ == cw {
		goto P
	}
	cy = m.G22
	if aQ != cy {
		goto Q
	}
P:
	cz = Fn5377(m, z, aR)
	a = m.M
	f = cz
R:
	if f != 0 {
		goto S
	}
	d = 109
	goto a
N:
	if l2 != 0 {
		goto T
	}
	d = 108
	goto a
M:
	ca = m.G5
	if l2 == ca {
		goto U
	}
	al = 104
	if l2 == 0 {
		d = al
		goto a
	}
	cb = m.G1
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.Env.PyErr_SetString(m, cd, cb+48817)
	a = m.M
	d = al
	goto a
U:
	ce = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[87])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if an == 0 {
		goto V
	}
	cg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, Q, am)
	a = m.M
	x = cg
W:
	ao = 105
	if x == 0 {
		d = ao
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	ci = m.G5
	if x == ci {
		goto v
	}
	cj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[87])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(R)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if as == 0 {
		goto X
	}
	cl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, R, ar)
	a = m.M
	p = cl
Y:
	if p == 0 {
		d = ao
		goto a
	}
	cn = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[90])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	co = *(*int32)(unsafe.Add(a, uint32(S)+4))
	au = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if au == 0 {
		goto Z
	}
	cp = m.T0[au].(func(*base.Module, int32, int32) int32)(m, S, at)
	a = m.M
	r = cp
aa:
	av = 105
	if r != 0 {
		goto ab
	}
	ag = 0
	ah = p
	ai = av
	goto l
V:
	ch = m.Env.PyObject_GetAttr(m, Q, am)
	a = m.M
	x = ch
	goto W
v:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aF + 1
ac:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aG
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	F = m.Env.PyObject_VectorcallMethod(m, cu, e+20, int32(-2147483647), aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aJ = 108
	if F == 0 {
		d = aJ
		goto a
	}
	aK = Fn5378(m, l0, F, e+28)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	if aK == 1 {
		goto ad
	}
	if aK != 0 {
		d = aJ
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	z = cv
	goto m
X:
	cm = m.Env.PyObject_GetAttr(m, R, ar)
	a = m.M
	p = cm
	goto Y
Z:
	cq = m.Env.PyObject_GetAttr(m, S, at)
	a = m.M
	r = cq
	goto aa
ab:
	aw = 0
	ax = Fn5388(m, p, r)
	a = m.M
	if ax < aw {
		B = r
		u = p
		C = av
		D = aw
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if ax == 0 {
		goto v
	}
	K = 106
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[91])))
	E = Fn5256(m, cs)
	a = m.M
	if E == 0 {
		d = K
		goto a
	}
	aC = 0
	Fn5295(m, E, aC, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		d = K
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = K
	goto a
ad:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
T:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aP {
		z = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 1
	z = l2
	goto m
Q:
	cA = m.Env.PyObject_GetItem(m, z, aR)
	a = m.M
	f = cA
	goto R
S:
	cB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[92])))
	cC = m.G5
	if G != cC {
		goto ae
	}
	cD = m.G5
	if f != cD {
		goto h
	}
	H = 1
i:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if H != 0 {
		goto af
	}
	I = 0
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bS {
		bT = ae
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bS + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = dQ
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bT
	if I == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
ai:
	cM = m.Env.PyUnicode_Equal(m, f, G)
	a = m.M
	H = base.B2i32(cM != 0)
	goto i
h:
	aS = 109
	n = m.Env.PyObject_RichCompare(m, f, G, int32(2))
	a = m.M
	if n != 0 {
		goto aj
	}
	h = f
	i = aS
	j = 0
	goto b
ae:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G27
	if T == cE {
		goto h
	}
	cF = m.G26
	if T != cF {
		goto ak
	}
	if f != G {
		goto h
	}
	H = 1
	goto i
ak:
	cG = m.G10
	if T != cG {
		goto h
	}
	if f != G {
		goto ai
	}
	H = 1
	goto i
aj:
	cH = m.G11
	if n == cH {
		goto B
	}
	cI = m.G12
	if n == cI {
		goto B
	}
	cJ = m.G5
	if n != cJ {
		goto al
	}
B:
	cK = m.G11
	U = base.B2i32(n == cK)
am:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	aV = 0
	if aV <= U {
		H = U
		goto i
	}
	h = f
	i = aS
	j = aV
	goto b
al:
	cL = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	U = cL
	goto am
o:
	B = b
	u = l
	C = 110
	D = af
	goto e
an:
	P = 112
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[91])))
	J = Fn5256(m, dS)
	a = m.M
	if J == 0 {
		d = P
		goto a
	}
	bW = 0
	Fn5295(m, J, bW, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		d = P
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY != 0 {
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = P
	goto a
af:
	cN = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[93])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aZ == 0 {
		goto ao
	}
	cP = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, V, aY)
	a = m.M
	b = cP
ap:
	if b != 0 {
		goto aq
	}
	d = 110
	goto a
ao:
	cQ = m.Env.PyObject_GetAttr(m, V, aY)
	a = m.M
	b = cQ
	goto ap
aq:
	cR = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[94])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a1 == 0 {
		goto ar
	}
	cT = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, W, a0)
	a = m.M
	l = cT
as:
	s = 110
	if l != 0 {
		goto at
	}
	h = b
	i = s
	j = 0
	goto b
ar:
	cU = m.Env.PyObject_GetAttr(m, W, a0)
	a = m.M
	l = cU
	goto as
at:
	cV = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[95])))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cW)+64))
	if a3 == 0 {
		goto au
	}
	cX = m.G1
	cY = m.Env.Py_EnterRecursiveCall(m, cX+9520)
	a = m.M
	if cY == 0 {
		goto av
	}
	B = b
	u = l
	C = 110
	D = 0
	goto e
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	a8 = m.Env.PyObject_Size(m, A)
	a = m.M
	if a8 != -1 {
		goto aw
	}
	h = b
	i = s
	j = A
	goto b
au:
	Y = 0
	a5 = m.Env.PyObject_Call(m, l, a2, Y)
	a = m.M
	if a5 == Y {
		af = Y
		goto o
	}
	A = a5
	goto D
av:
	X = 0
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, l, a2, X)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		A = a4
		goto D
	}
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ != 0 {
		af = X
		goto o
	}
	c0 = m.G1
	c1 = m.G16
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.Env.PyErr_SetString(m, c2, c0+36487)
	a = m.M
	af = X
	goto o
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	c = m.Env.PyLong_FromSsize_t(m, a8)
	a = m.M
	if c == 0 {
		h = b
		i = s
		j = 0
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c3 = m.G27
	if bb != c3 {
		goto ax
	}
	c4 = m.G5
	if c == c4 {
		goto ay
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bc) {
		goto az
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = c5 * (1 - bc&3)
	if bd != 0 {
		goto aA
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if be <= 1073741823 {
		goto aB
	}
	k = b
f:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	dD = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[93])))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bD == 0 {
		goto aC
	}
	dF = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, aa, bC, k)
	a = m.M
	bE = dF
aD:
	ab = 0
	if ab <= bE {
		goto aE
	}
	ag = ab
	ah = k
	ai = 110
	goto l
H:
	if 1073741823 < Z {
		k = O
		goto f
	}
	bz = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	if bz != 0 {
		k = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	k = O
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = b
	Z = N
	goto H
c:
	if o == 0 {
		h = b
		i = s
		j = c
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	O = o
	Z = dC
	goto H
ax:
	dg = m.G26
	if bb != dg {
		goto aF
	}
	dh = m.G5
	if c == dh {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bl) {
		goto aG
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = di * (1 - bl&3)
	if bm != 0 {
		goto aH
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
	o = c
	goto c
ay:
	c8 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c9)+48))
	if bf == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == 0 {
		goto j
	}
	da = m.G43
	db = m.G5
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, b, db)
	a = m.M
	if da != bh {
		o = bh
		goto c
	}
	dc = m.G43
	bi = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bi {
		goto j
	}
	dd = m.G43
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = bj
	if bj != 0 {
		goto j
	}
	de = m.G43
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
j:
	df = m.G1
	bk = m.G5
	Fn5396(m, b, bk, df+88802, 1)
	a = m.M
	h = b
	i = s
	j = bk
	goto b
r:
	dV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c7 = m.Env.PyFloat_FromDouble(m, base.F64_add(aj, dV))
	a = m.M
	o = c7
	goto c
aA:
	aj = base.F64_convert_i32_s(bd)
	goto r
az:
	b7 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b7, float64(-1)) != 0 {
		aj = b7
		goto r
	}
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		aj = float64(-1)
		goto r
	}
	h = b
	i = s
	j = c
	goto b
aB:
	N = be + 1
	goto p
aF:
	dB = m.Env.PyNumber_InPlaceAdd(m, b, c)
	a = m.M
	o = dB
	goto c
q:
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(do)+48))
	if bu == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		goto k
	}
	dp = m.G43
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if dp != bw {
		o = bw
		goto c
	}
	dq = m.G43
	bx = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bx {
		goto k
	}
	dr = m.G43
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = by
	if by != 0 {
		goto k
	}
	ds = m.G43
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 15659
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = du
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 20
	dy = m.G13
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+89279, e)
	a = m.M
	h = b
	i = s
	j = c
	goto b
I:
	dm = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(dm)+48))
	if bs == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == 0 {
		goto q
	}
	dn = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	o = dn
	goto c
aG:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dl&1 == 0 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if br <= 1073741823 {
		goto aI
	}
	k = b
	goto f
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bo) {
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = dj * (1 - bo&3)
	if bp != 0 {
		goto aJ
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if bq <= 1073741823 {
		goto aK
	}
	k = b
	goto f
aJ:
	dk = m.Env.PyLong_FromSsize_t(m, bp+bm)
	a = m.M
	o = dk
	goto c
aK:
	N = bq + 1
	goto p
aI:
	N = br + 1
	goto p
aC:
	dG = m.Env.PyObject_SetAttr(m, aa, bC, k)
	a = m.M
	bE = dG
	goto aD
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	dH = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[93])))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bI == 0 {
		goto aL
	}
	dJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, ac, bH)
	a = m.M
	q = dJ
aM:
	if q != 0 {
		goto aN
	}
	d = 111
	goto a
aL:
	dK = m.Env.PyObject_GetAttr(m, ac, bH)
	a = m.M
	q = dK
	goto aM
aN:
	dL = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[90])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bK == 0 {
		goto aO
	}
	dN = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ad, bJ)
	a = m.M
	t = dN
aP:
	bL = 111
	if t == 0 {
		ag = ab
		ah = q
		ai = bL
		goto l
	}
	bM = 0
	bN = Fn5388(m, q, t)
	a = m.M
	if bN < bM {
		B = bM
		u = q
		C = bL
		D = t
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if bN != 0 {
		goto an
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	I = dP
	goto ag
aO:
	dO = m.Env.PyObject_GetAttr(m, ad, bJ)
	a = m.M
	t = dO
	goto aP
}
func Fn5703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cn, b, aD, I, aE, ad, aF, ae, aG, af, aH, co, cp, ag, aI int32
	var ah, aJ, ai, aK, J, cq, cr, cs, ct, cu, aL, aM, aj, ak, cv, al int32
	var am, w, x, cw, cx, cy, cz, aN, cA, aO, aP, c, an, cB, aQ, cC int32
	var cD, d, aR, cE, aS, cF, aT, cG, cH, e, K, aU, cI, aV, cJ, aW int32
	var ao, cK, cL, ap, aX, cM, cN, cO, cP, aY, aZ, f, a0, a1, a2, cQ int32
	var cR, a3, L, cS, cT, a4, k, a5, a6, a7, cU, aq, cV, A, a8, a9 int32
	var cW, cX, cY, ba, g, cZ, c0, ar, as, bb, bc, bd, be, j, l, bf int32
	var bg, bh, c1, n, bi, bj, bk, bl, bm, bn, bo, bp, bq, c2, c3, y int32
	var br, bs, bt, c4, at, c5, B, bu, bv, c6, c7, c8, bw, bx, by, bz int32
	var h, c9, da, au, av, bA, bB, bC, bD, o, bE, z, bF, bG, db, p int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, C, D, bT, N int32
	var O, bU, P, bV, bW, bX, bY, bZ, b0, aw, ax, ay, az, aA, Q, R int32
	var S, T, U, b1, b2, E, F, V, q, b3, b4, b5, aB, r, s, t int32
	var b6, b7, u, v, b8, b9, i, W, ca, cb, X, cc, cd, Y, ce, cf int32
	var G, Z, dc, dd, de, aa, cg, ch, ab, ci, cj, ac, ck, cl, cm, H int32
	var df, dg int64
	_, _ = cs, de
	aC = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == aC {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto t
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 46531
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	cq = m.G13
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+88888, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	cm = m.G1
	Fn5565(m, cm+46481, 249, cm+1102)
	a = m.M
	H = 0
f:
	m.G0 = b + 96
	return H
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cg {
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ch
	if ch != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 46531
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 18628
	dc = m.G13
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Z+88888, b+32)
	a = m.M
	goto d
R:
	G = x + 2
	goto a
S:
	G = x + 3
	goto a
T:
	G = l2 + ak
	goto a
g:
	cA = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[98])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aQ == 0 {
		goto U
	}
	cC = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, an, aO)
	a = m.M
	d = cC
V:
	if d != 0 {
		goto W
	}
	aR = m.G1
	Fn5565(m, aR+46481, 250, aR+1102)
	a = m.M
	i = 0
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		H = i
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ce {
		H = i
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cf
	if cf != 0 {
		H = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	H = i
	goto f
w:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		am = l2
		goto X
	}
	aj = b + 80 + l2<<2
	ak = 0
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cv == 0 {
		goto T
	}
	al = ak + 1
	if aM^al != 3 {
		aj = aj + 4
		ak = al
		goto Y
	}
	am = l2 + al
X:
	if uint32(l2) < 3 {
		goto g
	}
	w = b + 80 + am<<2
	x = am
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if cw == 0 {
		G = x
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cx != 0 {
		goto aa
	}
	G = x + 1
	goto a
O:
	ct = m.G1
	cu = Fn5674(m, l3, aE, b+64, b+80, l2, I, ct+46531)
	a = m.M
	if cu < 0 {
		goto d
	}
	goto w
t:
	if l2 != 3 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto g
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	co = m.G1
	cp = Fn5674(m, l3, aE, b+64, b+80, l2, I, co+46531)
	a = m.M
	if cp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto w
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	goto u
P:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	goto v
aa:
	cy = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cy == 0 {
		goto R
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cz == 0 {
		goto S
	}
	aN = x + 4
	if aN != 3 {
		w = w + 16
		x = aN
		goto Z
	}
	goto g
U:
	cD = m.Env.PyObject_GetAttr(m, an, aO)
	a = m.M
	d = cD
	goto V
W:
	cE = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[99])))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aT == 0 {
		goto ah
	}
	cG = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	e = cG
ai:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto aj
	}
	if 1073741823 < K {
		goto x
	}
	aU = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	cI = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[100])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	if aW == 0 {
		goto ak
	}
	ao = 250
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+9520)
	a = m.M
	if cL == 0 {
		goto al
	}
	N = ao
	O = 0
m:
	bU = 0
	P = e
	bV = bU
	bW = bU
	bX = N
	bY = O
am:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	aw = bV
	ax = bY
	ay = bW
	az = bX
	aA = 0
an:
	if aw == 0 {
		E = ax
		F = ay
		V = az
		q = aA
		goto n
	}
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		E = R
		F = S
		V = T
		q = U
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		E = R
		F = S
		V = T
		q = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = R
	F = S
	V = T
	q = U
n:
	if q == 0 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	b5 = m.G1
	Fn5565(m, b5+46481, V, b5+1102)
	a = m.M
	aB = 0
	if E == aB {
		u = F
		v = aB
		goto p
	}
	r = E
	s = F
	t = aB
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		u = s
		v = t
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		u = s
		v = t
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = s
	v = t
p:
	if u == 0 {
		i = v
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		i = v
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		i = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = v
	goto b
ah:
	cH = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	e = cH
	goto ai
c:
	bT = m.G1
	Fn5565(m, bT+46481, C, bT+1102)
	a = m.M
	r = f
	s = D
	t = a2
	goto h
z:
	C = bS
	D = 0
	goto c
A:
	C = 254
	D = k
	goto c
q:
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = m.G28
	if c9 == da {
		goto ap
	}
	o = 0
	bE = b + 68
	z = h
	bF = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bG = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	p = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[102])))
	if p == 0 {
		bQ = o
		bR = z
		goto ar
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bH + 1
as:
	bI = m.Env.PyObject_Vectorcall(m, z, bE, bF, p)
	a = m.M
	if o == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto B
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto C
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if bI != 0 {
		r = f
		s = y
		t = bI
		goto h
	}
	bP = 0
	bQ = bP
	bR = bP
ar:
	aw = bQ
	ax = f
	ay = y
	az = 256
	aA = bR
	goto an
at:
	bz = 254
	if j == 0 {
		goto au
	}
	P = j
	bV = l
	bW = k
	bX = bz
	bY = f
	goto am
aj:
	if 1073741823 < K {
		goto D
	}
	bx = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	by = m.G1
	Fn5565(m, by+46481, 250, by+1102)
	a = m.M
	i = 0
	goto b
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	a2 = 0
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[103])))
	a3 = m.Env.PySequence_Contains(m, f, cR)
	a = m.M
	if a2 <= a3 {
		goto av
	}
	bS = 252
	goto z
ak:
	aY = 0
	aZ = m.Env.PyObject_Call(m, e, aV, aY)
	a = m.M
	if aZ != 0 {
		f = aZ
		goto E
	}
	N = 250
	O = aY
	goto m
al:
	ap = 0
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, e, aV, ap)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aX != 0 {
		f = aX
		goto E
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM != 0 {
		N = ao
		O = ap
		goto m
	}
	cN = m.G1
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+36487)
	a = m.M
	N = ao
	O = ap
	goto m
av:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 != 1 {
		goto aw
	}
	if 1073741823 < L {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a4 = 0
	k = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483646), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if k != 0 {
		goto ay
	}
	C = 253
	D = a4
	goto c
aw:
	if 1073741823 < L {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if y != 0 {
		goto aA
	}
	bS = 255
	goto z
ay:
	a7 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[106])))
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[107])))
	cV = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aq, cV)
	a = m.M
	if A == 0 {
		goto aB
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		g = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a8 + 1
	g = A
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c0 = m.G28
	if cZ == c0 {
		goto aC
	}
	j = 0
	l = g
	bf = b + 68
	bg = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bh = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c1
	n = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[102])))
	if n == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aE:
	bj = m.Env.PyObject_Vectorcall(m, l, bf, bg, n)
	a = m.M
	if j == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if bj == 0 {
		goto aF
	}
	r = f
	s = k
	t = bj
	goto h
aB:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aG
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a9, cX)
	a = m.M
	if cY == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	ba = Fn5608(m, aq)
	a = m.M
	if ba == 0 {
		goto A
	}
	g = ba
	goto I
aC:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bb + 1
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bc {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc + 1
aI:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	j = as
	l = ar
	bf = b + 64
	bg = 2
	goto aD
aF:
	bq = m.G1
	Fn5565(m, bq+46481, 254, bq+1102)
	a = m.M
	r = f
	s = k
	t = 0
	goto h
aA:
	bt = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[106])))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[108])))
	c5 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c4, at, c5)
	a = m.M
	if B == 0 {
		goto aJ
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		h = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
	h = B
	goto q
aJ:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto M
	}
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bv, c7)
	a = m.M
	if c8 != 0 {
		goto aK
	}
	C = 256
	D = y
	goto c
M:
	bw = Fn5608(m, at)
	a = m.M
	if bw != 0 {
		h = bw
		goto q
	}
	C = 256
	D = y
	goto c
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
au:
	Q = l
	R = f
	S = k
	T = bz
	U = 0
	goto ao
ap:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	o = av
	bE = b + 64
	z = au
	bF = 2
	goto aq
}
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, r, bX, R, S, ae, bY, bZ, af, b0, ag, b1, ah, T, ai int32
	var b2, aj, b3, ak, U, al, b4, am, b5, an, V, ao, b6, ap, b7, aq int32
	var W, ar, b8, as, b9, at, X, ca, s, cb, cc, cd, t, au, av, Y int32
	var aw, ce, u, cf, ax, cg, ch, ci, ay, cj, ck, cl, az, cm, cn, co int32
	var aA, cp, Z, aB, cq, n, e, v, w, j, cr, aC, c, cs, aD, ct int32
	var x, cu, cv, cw, y, aE, aF, z, aG, aH, A, aI, aJ, B, aK, aL int32
	var C, aM, aN, aO, cx, aP, aQ, cy, aR, cz, aS, cA, cB, aT, aU, cC int32
	var cD, k, aV, aW, cE, aX, cF, aY, cG, cH, aZ, a0, a1, cI, a2, cJ int32
	var a3, cK, cL, a4, cM, a5, cN, a6, cO, cP, cQ, cR, a7, cS, a8, cT int32
	var a9, cU, cV, ba, cW, cX, cY, cZ, bb, bc, c0, aa, c1, c2, h, c3 int32
	var bd, c4, be, c5, c6, f, D, bf, bg, c7, c8, g, bh, ab, bi, bj int32
	var bk, c9, da, db, dc, bl, bm, bn, bo, bp, bq, br, bs, bt, ac, dd int32
	var bu, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, E, i, bv, dp int32
	var dq, dr, bw, o, F, bx, ds, dt, p, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, G, H, bH, bI, I, J, d, bJ, l, K, bK, bL, L, bM int32
	var bN, N, bO, bP, O, bQ, bR, P, bS, bT, Q, bU, bV, q int32
	var ad, du, dv, dw int64
	_, _ = cd, cw
	bW = m.G0
	b = bW - 128
	m.G0 = b
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	r = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	du = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 89434
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, x+88888, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aO = m.G1
	Fn6677(m, aO+64276, 41, aO+1615)
	a = m.M
	q = 0
c:
	m.G0 = b + 128
	return q
t:
	aQ = 0
	if aQ <= aP {
		goto I
	}
	d = 50
a:
	bJ = m.G1
	Fn6677(m, bJ+64276, d, bJ+1615)
	a = m.M
	l = aQ
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		q = l
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		q = l
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		q = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = l
	goto c
J:
	cx = m.Env.PyObject_SetAttr(m, c, aC, e)
	a = m.M
	aP = cx
	goto t
o:
	cr = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[113])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aD == 0 {
		goto J
	}
	ct = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, e)
	a = m.M
	aP = ct
	goto t
r:
	if l2 != 1 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	ce = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ce)))
	if u < 1073741824 {
		goto L
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
v:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ay {
		goto M
	}
	cj = m.G12
	*(*int32)(unsafe.Add(a, uint32(cj))) = ay + 1
M:
	ck = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ck
	cl = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < az {
		goto N
	}
	cm = m.G11
	*(*int32)(unsafe.Add(a, uint32(cm))) = az + 1
N:
	cn = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	co = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aA {
		goto O
	}
	cp = m.G12
	*(*int32)(unsafe.Add(a, uint32(cp))) = aA + 1
O:
	Z = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aB = m.G5
	cq = m.G11
	n = aB
	e = aB
	v = Z
	w = Z
	j = cq
	goto o
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
s:
	bY = m.G1
	bZ = Fn6784(m, l3, l1+l2<<2, b+64, b+96, l2, R, bY+68419)
	a = m.M
	if bZ < 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af != 0 {
		T = af
		goto P
	}
	b0 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ag {
		goto Q
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ag + 1
Q:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	T = ah
P:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai != 0 {
		U = ai
		goto R
	}
	b2 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aj {
		goto S
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aj + 1
S:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	U = ak
R:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al != 0 {
		V = al
		goto T
	}
	b4 = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < am {
		goto U
	}
	b5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b5))) = am + 1
U:
	an = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	V = an
T:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		W = ao
		goto V
	}
	b6 = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ap {
		goto W
	}
	b7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b7))) = ap + 1
W:
	aq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	W = aq
V:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar != 0 {
		X = ar
		goto X
	}
	b8 = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < as {
		goto Y
	}
	b9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b9))) = as + 1
Y:
	at = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	X = at
X:
	if l2 != 0 {
		n = U
		e = T
		v = X
		w = V
		j = W
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ca != 0 {
		n = U
		e = T
		v = X
		w = V
		j = W
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 89434
	cb = m.G13
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, s+88888, b+32)
	a = m.M
	goto d
G:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ae {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ae + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	goto s
L:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	if u == 1073741823 {
		goto v
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = u + 2
	goto v
I:
	cy = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[114])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if aS == 0 {
		goto aa
	}
	cA = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, n)
	a = m.M
	aT = cA
ab:
	if 0 <= aT {
		goto ac
	}
	d = 51
	goto a
aa:
	cB = m.Env.PyObject_SetAttr(m, c, aR, n)
	a = m.M
	aT = cB
	goto ab
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if k == 0 {
		d = 52
		goto a
	}
	cE = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[116])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if aY == 0 {
		goto ae
	}
	cG = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, k)
	a = m.M
	aZ = cG
af:
	if 0 <= aZ {
		goto ag
	}
	G = k
	H = 52
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		d = H
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		d = H
		goto a
	}
	I = G
	J = H
p:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = J
	goto a
ae:
	cH = m.Env.PyObject_SetAttr(m, c, aX, k)
	a = m.M
	aZ = cH
	goto af
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	cI = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[117])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if a3 == 0 {
		goto ai
	}
	cK = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, w)
	a = m.M
	a4 = cK
aj:
	if 0 <= a4 {
		goto ak
	}
	d = 53
	goto a
ai:
	cL = m.Env.PyObject_SetAttr(m, c, a2, w)
	a = m.M
	a4 = cL
	goto aj
ak:
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[118])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a6 == 0 {
		goto al
	}
	cO = m.G12
	cP = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, cO)
	a = m.M
	a7 = cP
am:
	if 0 <= a7 {
		goto an
	}
	d = 54
	goto a
al:
	cQ = m.G12
	cR = m.Env.PyObject_SetAttr(m, c, a5, cQ)
	a = m.M
	a7 = cR
	goto am
an:
	cS = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[119])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if a9 == 0 {
		goto ao
	}
	cU = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, v)
	a = m.M
	ba = cU
ap:
	if 0 <= ba {
		goto aq
	}
	d = 55
	goto a
ao:
	cV = m.Env.PyObject_SetAttr(m, c, a8, v)
	a = m.M
	ba = cV
	goto ap
aq:
	cW = m.G11
	if j == cW {
		goto y
	}
	cX = m.G12
	if j == cX {
		goto y
	}
	cY = m.G5
	if j != cY {
		goto ar
	}
y:
	cZ = m.G11
	bc = base.B2i32(j == cZ)
as:
	c0 = m.G5
	if e == c0 {
		goto z
	}
	if bc == 0 {
		goto z
	}
	aa = 56
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[120])))
	h = Fn6669(m, c2)
	a = m.M
	if h == 0 {
		d = aa
		goto a
	}
	c3 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[121])))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if be == 0 {
		goto at
	}
	c5 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	f = c5
au:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto av
	}
	if 1073741823 < D {
		goto A
	}
	bf = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, c8, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto q
	}
	ab = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		bj = ab
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi
ax:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		d = aa
		goto a
	}
	c9 = m.G11
	if g == c9 {
		goto B
	}
	da = m.G12
	if g == da {
		goto B
	}
	db = m.G5
	if g != db {
		goto ay
	}
B:
	dc = m.G11
	bo = base.B2i32(g == dc)
az:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if bo == 0 {
		goto aA
	}
z:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		l = br
		goto u
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	l = bt
	goto u
ar:
	bb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto as
	}
	d = 56
	goto a
aA:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G10
	if ac != dd {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + 1
aC:
	i = e
aD:
	bv = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	dr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	o = Fn6793(m, b+64, 3, dr+27, bw<<25>>31+int32(uint32(bw)>>2)&7)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 0 {
		goto aE
	}
	if 1073741823 < F {
		goto D
	}
	bx = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	ds = m.G6
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	p = Fn6683(m, dt, b+124, -2147483647)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bA = 57
	if p == 0 {
		d = bA
		goto a
	}
	bB = 0
	Fn6713(m, p, bB, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		d = bA
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	bE = 57
	if bD == 0 {
		I = p
		J = bE
		goto p
	}
	d = bE
	goto a
at:
	c6 = m.Env.PyObject_GetAttr(m, h, bd)
	a = m.M
	f = c6
	goto au
av:
	if 1073741823 < D {
		d = aa
		goto a
	}
	bm = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	bn = 56
	if bm != 0 {
		d = bn
		goto a
	}
	I = h
	J = bn
	goto p
ay:
	bl = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bl {
		bo = bl
		goto az
	}
	G = g
	H = 56
	goto ah
aB:
	de = m.G26
	if ac != de {
		goto aF
	}
	df = m.G26
	dg = *(*int32)(unsafe.Add(a, uint32(df)+44))
	dh = m.T0[dg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = dh
F:
	if E != 0 {
		i = E
		goto aD
	}
	d = 57
	goto a
aF:
	di = m.G27
	if ac == di {
		dj = m.G27
		dk = *(*int32)(unsafe.Add(a, uint32(dj)+44))
		dl = m.T0[dk].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		E = dl
		goto F
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[125])))
	do = m.Env.PyObject_Format(m, e, dn)
	a = m.M
	E = do
	goto F
aE:
	if !(F <= 1073741823) {
		d = 57
		goto a
	}
	bF = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	bG = 57
	if bF == 0 {
		I = i
		J = bG
		goto p
	}
	d = bG
	goto a
}
func Fn6797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6691(m, l0)
	a = m.M
	goto c
a:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dd == 0 {
		goto b
	}
	bU = m.G1
	Fn6802(m)
	a = m.M
	Fn6677(m, bU+79869, c, bU+1615)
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
	c5 = m.G28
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
	D = Fn6683(m, C, bs, bt)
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
	cZ = m.G28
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
	B = Fn6683(m, A, a6, a7)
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
	bd = Fn6801(m, l0, B, b+28)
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
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[127])))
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
	cN = m.G11
	cO = m.Env.PyObject_SetAttr(m, R, aL, cN)
	a = m.M
	aN = cO
	goto v
ah:
	Fn6701(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
w:
	cJ = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[118])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if aM == 0 {
		goto ag
	}
	cL = m.G11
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[128])))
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
	aG = Fn6801(m, l0, y, b+28)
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[129])))
	if cp == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cq = m.G9
	cr = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[126])))
	if ao == cq {
		goto al
	}
	cs = m.G22
	if ao != cs {
		goto am
	}
al:
	ct = Fn6799(m, O, ap)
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
	b0 = m.G13
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+48817)
	a = m.M
	c = ac
	goto a
ap:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b2 = m.G9
	b3 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[126])))
	if ad == b2 {
		goto aq
	}
	b4 = m.G22
	if ad != b4 {
		goto ar
	}
aq:
	b5 = Fn6799(m, J, ae)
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
	v = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[130])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[131])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[132])))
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
	cd = m.G11
	if g == cd {
		goto E
	}
	ce = m.G12
	if g == ce {
		goto E
	}
	cf = m.G5
	if g != cf {
		goto ax
	}
E:
	cg = m.G11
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
	ca = m.G27
	if K == ca {
		goto g
	}
	cb = m.G26
	if K != cb {
		goto az
	}
	if e != v {
		goto g
	}
	w = 1
	goto h
az:
	cc = m.G10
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
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, am, cm)
	a = m.M
	if cn != 0 {
		goto aA
	}
	c = 93
	goto a
G:
	an = Fn6680(m, N)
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
	au = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[118])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[133])))
	aq = Fn6800(m, k, cw)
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
	cx = m.G50
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	at = 0
	Fn6713(m, cy, at, at)
	a = m.M
	c = 97
	goto a
aB:
	cC = m.Env.PyObject_GetAttr(m, P, au)
	a = m.M
	f = cC
	goto aC
aD:
	cD = m.G11
	if f == cD {
		goto I
	}
	cE = m.G12
	if f == cE {
		goto I
	}
	cF = m.G5
	if f != cF {
		goto aE
	}
I:
	cG = m.G11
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[134])))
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
	aW = Fn6801(m, l0, z, b+28)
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
	c8 = m.G28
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
	F = Fn6683(m, E, bE, bF)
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
	bL = Fn6801(m, l0, F, b+28)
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
func Fn8154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, aq, cj, T, U, ar, V, as, W, ck, cl, at, cm, au, cn int32
	var av, X, co, H, cp, cq, cr, I, aw, ax, J, ay, Y, Z, az, cs int32
	var aA, ct, aB, c, j, aC, cu, aD, cv, aE, cw, s, cx, aF, aG, aH int32
	var cy, cz, cA, K, aI, aJ, aK, cB, g, cC, cD, cE, cF, aL, aM, aN int32
	var aO, aP, aQ, cG, cH, aR, cI, cJ, u, aS, aT, aU, cK, aV, cL, aW int32
	var cM, cN, h, aX, aY, aZ, cO, cP, k, a0, aa, a1, a2, a3, cQ, cR int32
	var cS, cT, a4, a5, a6, a7, a8, a9, cU, cV, ba, cW, cX, v, bb, bc int32
	var bd, be, cY, ab, cZ, w, bf, bg, c0, c1, c2, bh, l, c3, c4, ac int32
	var ad, bi, bj, bk, bl, t, x, bm, bn, bo, y, bp, bq, br, bs, bt int32
	var bu, bv, c5, c6, bw, c7, c8, z, bx, by, bz, bA, bB, ae, f, c9 int32
	var af, bC, da, A, ag, bD, ah, bE, bF, bG, bH, B, bI, ai, aj, ak int32
	var db, dc, al, bJ, dd, de, df, dg, am, dh, di, C, bK, L, D, bL int32
	var bM, an, bN, dj, bO, bP, n, ao, bQ, E, bR, bS, o, dk, bT, dl int32
	var bU, dm, dn, i, bV, bW, do, dp, N, bX, ap, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, r, p, q, b7, b8, b9, ca, O, P, d, e, cb int32
	var F, Q, cc, cd, R, ce, cf, S, cg, ch, G int32
	var dq int64
	_, _, _ = cr, cx, cA
	ci = m.G0
	b = ci - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	dq = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	if l3 == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto i
	}
	if T == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 34566
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aF = s + 4318
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 1 {
		goto Q
	}
	aG = 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	if l2 < 1 {
		goto S
	}
	aH = s + 18628
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, s+88888, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	aK = m.G1
	Fn7925(m, aK+34549, 1234, aK+2114)
	a = m.M
	G = 0
e:
	m.G0 = b + 80
	return G
t:
	if g != 0 {
		goto U
	}
	d = c
	e = 1258
a:
	cb = m.G1
	Fn7925(m, cb+34549, e, cb+2114)
	a = m.M
	F = 0
	Q = d
V:
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto u
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		G = F
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		G = F
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ch
	if ch != 0 {
		G = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = F
	goto e
W:
	cB = m.Env.PyObject_GetAttr(m, j, aD)
	a = m.M
	g = cB
	goto t
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
X:
	cu = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[137])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aE == 0 {
		goto W
	}
	cw = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, j, aD)
	a = m.M
	g = cw
	goto t
q:
	switch l2 + -1 {
	case 0:
		Y = 0
		goto v
	case 1:
		goto Y
	default:
		goto N
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
r:
	W = 0
	ck = m.G1
	cl = Fn8017(m, l3, l1+l2<<2, b+56, W, b+72, l2, T, ck+34566, W)
	a = m.M
	if cl < W {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 0 {
		X = at
		goto Z
	}
	cm = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < au {
		goto aa
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = au + 1
aa:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	X = av
Z:
	if l2 != 0 {
		c = X
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if co != 0 {
		c = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 34566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 89434
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, H+88888, b+32)
	a = m.M
	goto i
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto r
M:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto s
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if Y != 0 {
		c = Y
		goto f
	}
	cs = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aA {
		goto ae
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aA + 1
ae:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	c = aB
	goto f
Y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	Y = J
	goto v
O:
	aF = s + 5029
	goto P
Q:
	aG = 1
	goto R
S:
	aH = s + 89434
	goto T
U:
	cC = m.G11
	if g == cC {
		goto w
	}
	cD = m.G12
	if g == cD {
		goto w
	}
	cE = m.G5
	if g != cE {
		goto ag
	}
w:
	cF = m.G11
	aN = base.B2i32(g == cF)
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aN != 0 {
		goto ai
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	aR = 1259
	cI = m.G6
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	u = Fn7937(m, cJ, b+60, -2147483647)
	a = m.M
	if u == aQ {
		d = c
		e = aR
		goto a
	}
	Fn8051(m, u, 0)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		d = c
		e = aR
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	aU = 1259
	if aT == 0 {
		O = aU
		P = u
		goto g
	}
	d = c
	e = aU
	goto a
g:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = c
	e = O
	goto a
b:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if q == 0 {
		d = c
		e = p
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		d = c
		e = p
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		d = c
		e = p
		goto a
	}
	O = p
	P = q
	goto g
ag:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aL <= aM {
		aN = aM
		goto ah
	}
	r = g
	p = 1258
	q = aL
	goto b
ai:
	cK = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[139])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aW == 0 {
		goto aj
	}
	cM = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	h = cM
ak:
	aX = 1260
	if h == 0 {
		d = c
		e = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aY + 1
al:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	k = m.Env.PyObject_VectorcallMethod(m, cP, b+56, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto l
	}
	aa = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		a2 = aa
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1
am:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if k == 0 {
		d = c
		e = aX
		goto a
	}
	cQ = m.G11
	if k == cQ {
		goto z
	}
	cR = m.G12
	if k == cR {
		goto z
	}
	cS = m.G5
	if k != cS {
		goto an
	}
z:
	cT = m.G11
	a6 = base.B2i32(k == cT)
ao:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if a6 != 0 {
		goto ap
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	ba = 1261
	cW = m.G6
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	v = Fn7937(m, cX, b+60, -2147483647)
	a = m.M
	if v == a9 {
		d = c
		e = ba
		goto a
	}
	Fn8051(m, v, 0)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		d = c
		e = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	bd = 1261
	if bc == 0 {
		O = bd
		P = v
		goto g
	}
	d = c
	e = bd
	goto a
aj:
	cN = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	h = cN
	goto ak
an:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if a4 <= a5 {
		a6 = a5
		goto ao
	}
	r = k
	p = 1260
	q = a4
	goto b
ap:
	be = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[142])))
	ab = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[143])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ab, cZ)
	a = m.M
	if w == 0 {
		goto aq
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		l = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bf + 1
	l = w
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c4 = m.G28
	if c3 == c4 {
		goto ar
	}
	t = 0
	x = l
	bm = b + 60
	bn = -2147483648
as:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	y = Fn7937(m, x, bm, bn)
	a = m.M
	if t == bo {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if y != 0 {
		goto at
	}
	d = c
	e = 1262
	goto a
aq:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto D
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, bg, c1)
	a = m.M
	if c2 != 0 {
		goto au
	}
	d = c
	e = 1262
	goto a
D:
	bh = Fn7944(m, ab)
	a = m.M
	if bh != 0 {
		l = bh
		goto B
	}
	d = c
	e = 1262
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bj + 1
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	t = ad
	x = ac
	bm = b + 56
	bn = 1
	goto as
at:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if j != y {
		goto ax
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	bw = 1263
	c7 = m.G6
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	z = Fn7937(m, c8, b+60, -2147483647)
	a = m.M
	if z == bv {
		d = c
		e = bw
		goto a
	}
	Fn8051(m, z, 0)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		d = c
		e = bw
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	bz = 1263
	if by == 0 {
		O = bz
		P = z
		goto g
	}
	d = c
	e = bz
	goto a
ax:
	bA = m.G5
	if c == bA {
		o = bA
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
ay:
	ae = 1268
	f = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	if f != 0 {
		goto az
	}
	r = c
	p = ae
	q = 0
	goto b
c:
	dk = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[145])))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bU == 0 {
		goto aA
	}
	dm = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, bT)
	a = m.M
	i = dm
aB:
	bV = 1270
	if i != 0 {
		goto aC
	}
	d = o
	e = bV
	goto a
az:
	c9 = m.G5
	if f == c9 {
		goto G
	}
	af = 0
	if f == c {
		D = af
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = m.G26
	if bC != da {
		goto aD
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != ag {
		goto aE
	}
	B = int32(uint32(A) >> 3)
aF:
	if B == 0 {
		D = af
		goto h
	}
	if B == 1 {
		goto aG
	}
	bI = B<<2 + 8
	ai = f + bI
	aj = B
	ak = c + bI
aH:
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = db - dc
	if uint32(aj) < 2 {
		C = al
		goto H
	}
	bJ = -4
	if al == 0 {
		ai = ai + bJ
		aj = aj + -1
		ak = ak + bJ
		goto aH
	}
	C = al
H:
	if C == 0 {
		D = af
		goto h
	}
	if A&2 != 0 {
		goto aI
	}
	bK = C
aJ:
	L = bK
n:
	D = base.B2i32(0 < L)
h:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if D == 0 {
		goto aK
	}
	an = 0
	bN = m.Env.PyLong_FromLong(m, an)
	a = m.M
	if bN == an {
		r = c
		p = ae
		q = an
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	n = bN
	ao = dj
aL:
	if 1073741823 < ao {
		goto J
	}
	bQ = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	if E == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		o = n
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = n
	goto c
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = dh - di
	goto H
K:
	if 0 <= am {
		D = am
		goto h
	}
	r = c
	p = ae
	q = f
	goto b
G:
	df = m.Env.PyObject_RichCompare(m, f, c, int32(4))
	a = m.M
	dg = Fn8048(m, df)
	a = m.M
	am = dg
	goto K
aD:
	dd = m.G27
	if bC != dd {
		goto G
	}
	de = Fn8098(m, f, c)
	a = m.M
	am = de
	goto K
aE:
	bD = 3
	ah = A & bD
	bE = ag & bD
	if !(uint32(ah) <= uint32(bE)) {
		L = -1
		goto n
	}
	if !(uint32(bE) <= uint32(ah)) {
		L = 1
		goto n
	}
	bF = 3
	bG = int32(uint32(A) >> (uint(bF) % 32))
	bH = (bG - int32(uint32(ag)>>(uint(bF)%32))) * (1 - ah)
	if bH != 0 {
		L = bH
		goto n
	}
	B = bG
	goto aF
aI:
	bK = 0 - C
	goto aJ
aK:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bO <= 1073741823) {
		o = c
		goto c
	}
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	n = c
	ao = bP
	goto aL
aA:
	dn = m.Env.PyObject_GetAttr(m, j, bT)
	a = m.M
	i = dn
	goto aB
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bW + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	N = m.Env.PyObject_VectorcallMethod(m, dp, b+56, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto p
	}
	ap = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		bZ = ap
		goto aN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY
aN:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if N == 0 {
		d = o
		e = bV
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
		b6 = b3
		goto aO
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 + 1
	b6 = b5
aO:
	F = b6
	Q = o
	goto V
}
func Fn8170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, cg, b, R, S, T, ao, U, ap, V, aq, W, ar, X, as, Y int32
	var ch, ci, at, cj, au, ck, av, q, aw, cl, ax, cm, ay, r, cn, Z int32
	var co, aa, cp, B, az, aA, C, aB, ab, ac, ad, aC, ae, aD, af, aE int32
	var cq, aF, cr, aG, ag, cs, aH, ct, aI, s, cu, aJ, aK, cv, cw, cx int32
	var e, f, aL, aM, aN, c, cy, ah, cz, t, aO, aP, cA, cB, cC, aQ int32
	var g, cD, aR, cE, aS, cF, cG, h, D, aT, cH, cI, ai, aj, aU, aV int32
	var aW, aX, n, u, aY, aZ, E, a0, a1, a2, a3, a4, a5, cJ, a6, cK int32
	var a7, cL, cM, a8, cN, a9, cO, ba, cP, cQ, bb, cR, bc, bd, be, bf int32
	var j, cS, bg, cT, bh, cU, cV, bi, bj, bk, cW, bl, bm, k, cX, bn int32
	var cY, bo, cZ, c0, bp, bq, br, bs, c1, ak, c2, v, bt, bu, c3, c4 int32
	var c5, bv, i, c6, c7, al, am, bw, bx, by, bz, bA, w, o, bB, bC int32
	var l, bD, bE, bF, bG, c8, bH, c9, bI, da, db, bJ, bK, bL, bM, bN int32
	var bO, x, y, bP, bQ, bR, bS, d, bT, p, F, bU, bV, G, bW, bX int32
	var H, bY, bZ, I, b0, b1, J, b2, b3, an, K, dc, dd, de, L, b4 int32
	var b5, N, b6, b7, O, b8, b9, P, ca, cb, Q, cc, cd, ce, z int32
	var cf, df, dg, dh int64
	_, _, _ = cu, cx, de
	A = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	R = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	if l3 == A {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	cu = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto S
	}
	aJ = s + 4318
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 3 {
		goto U
	}
	aK = 5
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, s+88888, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b7
	if b7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	ce = m.G1
	Fn7925(m, ce+65190, 1507, ce+2114)
	a = m.M
	z = 0
d:
	m.G0 = b + 128
	return z
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 18628
	dc = m.G13
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, K+88888, b+32)
	a = m.M
	goto e
b:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[142])))
	ah = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[150])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ah, cz)
	a = m.M
	if t == 0 {
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		g = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aO + 1
	g = t
x:
	cD = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[151])))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aS == 0 {
		goto X
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	h = cF
Y:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto Z
	}
	if 1073741823 < D {
		goto y
	}
	aT = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cI = m.G28
	if cH == cI {
		goto aa
	}
	n = 0
	u = h
	aY = b + 68
	aZ = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	E = Fn7937(m, u, aY, aZ)
	a = m.M
	if n == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if E != 0 {
		goto ac
	}
	d = 1508
a:
	bT = m.G1
	Fn7925(m, bT+65190, d, bT+2114)
	a = m.M
	p = 0
A:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		z = p
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		z = p
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		z = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = p
	goto d
r:
	switch l2 + -3 {
	case 0:
		ab = 0
		ac = A
		goto B
	case 1:
		aA = A
		goto C
	case 2:
		goto ad
	default:
		goto R
	}
s:
	Y = 0
	ch = m.G1
	ci = Fn8017(m, l3, l1+l2<<2, b+64, Y, b+96, l2, S, ch+68419, Y)
	a = m.M
	if ci < Y {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at != 0 {
		q = at
		goto ae
	}
	cj = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < au {
		goto af
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = au + 1
af:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	q = av
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw != 0 {
		r = aw
		goto ag
	}
	cl = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ax {
		goto ah
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = ax + 1
ah:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	r = ay
ag:
	if 2 < uint32(l2) {
		e = q
		f = r
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cn != 0 {
		goto ai
	}
	an = l2
	goto j
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto s
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto t
v:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto u
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto v
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto w
ai:
	Z = l2 + 1
	if Z == 3 {
		e = q
		f = r
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if co == 0 {
		an = Z
		goto j
	}
	aa = l2 + 2
	if aa == 3 {
		e = q
		f = r
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+96+aa<<2)))
	if cp == 0 {
		an = aa
		goto j
	}
	e = q
	f = r
	goto b
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	if ab != 0 {
		ag = ab
		goto ar
	}
	cq = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aF {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aF + 1
as:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	ag = aG
ar:
	if ac != 0 {
		e = ag
		f = ac
		goto b
	}
	cs = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aH {
		goto at
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aH + 1
at:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	e = ag
	f = aI
	goto b
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	ab = C
	ac = aA
	goto B
ad:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	aA = B
	goto C
S:
	aJ = s + 5029
	goto T
U:
	aK = 3
	goto V
W:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto D
	}
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aP, cB)
	a = m.M
	if cC != 0 {
		goto aw
	}
	d = 1508
	goto a
D:
	aQ = Fn7944(m, ah)
	a = m.M
	if aQ != 0 {
		g = aQ
		goto x
	}
	d = 1508
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
X:
	cG = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	h = cG
	goto Y
E:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	d = bS
	goto a
p:
	cS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[154])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bh == 0 {
		goto ax
	}
	cU = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, j)
	a = m.M
	bi = cU
ay:
	if 0 <= bi {
		goto az
	}
	x = j
	y = 1511
F:
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		d = y
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		d = y
		goto a
	}
	bR = x
	bS = y
	goto E
Z:
	if D <= 1073741823 {
		goto aA
	}
	d = 1508
	goto a
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
aC:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	n = aj
	u = ai
	aY = b + 64
	aZ = 2
	goto ab
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[152])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if a7 == 0 {
		goto aD
	}
	cL = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, aN)
	a = m.M
	a8 = cL
aE:
	if 0 <= a8 {
		goto aF
	}
	d = 1509
	goto a
aD:
	cM = m.Env.PyObject_SetAttr(m, c, a6, aN)
	a = m.M
	a8 = cM
	goto aE
aF:
	cN = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[153])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if ba == 0 {
		goto aG
	}
	cP = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, a9, aM)
	a = m.M
	bb = cP
aH:
	if 0 <= bb {
		goto aI
	}
	d = 1510
	goto a
aG:
	cQ = m.Env.PyObject_SetAttr(m, c, a9, aM)
	a = m.M
	bb = cQ
	goto aH
aI:
	cR = m.G5
	if e == cR {
		goto aJ
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		j = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
	j = e
	goto p
aJ:
	bd = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bd != 0 {
		j = bd
		goto p
	}
	d = 1511
	goto a
aA:
	be = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	bf = 1508
	if be != 0 {
		d = bf
		goto a
	}
	bR = g
	bS = bf
	goto E
ax:
	cV = m.Env.PyObject_SetAttr(m, c, bg, j)
	a = m.M
	bi = cV
	goto ay
az:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cW = m.G5
	if f == cW {
		goto aK
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		k = f
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
	k = f
J:
	cX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[155])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bo == 0 {
		goto aL
	}
	cZ = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, k)
	a = m.M
	bp = cZ
aM:
	if 0 <= bp {
		goto aN
	}
	x = k
	y = 1512
	goto F
aK:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm != 0 {
		k = bm
		goto J
	}
	d = 1512
	goto a
aL:
	c0 = m.Env.PyObject_SetAttr(m, c, bn, k)
	a = m.M
	bp = c0
	goto aM
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bs = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[142])))
	ak = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[156])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if v == 0 {
		goto aO
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		i = v
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bt + 1
	i = v
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c7 = m.G28
	if c6 == c7 {
		goto aP
	}
	bA = b + 68
	w = i
	o = 0
	bB = -2147483648
aQ:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	l = Fn7937(m, w, bA, bB)
	a = m.M
	if o == bC {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if l != 0 {
		goto aR
	}
	d = 1513
	goto a
aO:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto N
	}
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bu, c4)
	a = m.M
	if c5 != 0 {
		goto aS
	}
	d = 1513
	goto a
N:
	bv = Fn7944(m, ak)
	a = m.M
	if bv != 0 {
		i = bv
		goto L
	}
	d = 1513
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aP:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aT:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aU:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bA = b + 64
	w = al
	o = am
	bB = 1
	goto aQ
aR:
	c8 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[157])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bI == 0 {
		goto aV
	}
	da = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, l)
	a = m.M
	bJ = da
aW:
	if 0 <= bJ {
		goto aX
	}
	x = l
	y = 1513
	goto F
aV:
	db = m.Env.PyObject_SetAttr(m, c, bH, l)
	a = m.M
	bJ = db
	goto aW
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		p = bM
		goto A
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	p = bO
	goto A
}
func Fn8763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cm, b, ae, I, aI, af, aJ, ag, aK, ah, aL, ai, aM, aj, aN int32
	var ak, cn, co, al, aO, am, aP, an, aQ, ao, aR, ap, aS, J, cp, cq int32
	var cr, aq, cs, ct, aT, ar, aU, as, cu, aV, aW, at, r, s, cv, cw int32
	var cx, cy, aX, aY, c, aZ, a0, a1, t, cz, cA, cB, cC, cD, a2, a3 int32
	var a4, au, a5, a6, av, aw, cE, cF, g, cG, y, cH, cI, ax, cJ, cK int32
	var cL, n, cM, cN, cO, cP, cQ, ay, a7, a8, cR, z, a9, ba, cS, cT int32
	var K, bb, bc, bd, be, az, bf, bg, aA, cU, cV, d, bh, cW, bi, cX int32
	var cY, cZ, c0, A, aB, bj, bk, c1, bl, c2, c3, c4, c5, c6, bm, c7 int32
	var bn, c8, B, bo, c9, bp, C, bq, br, da, db, bs, bt, bu, o, aC int32
	var bv, dc, dd, u, L, bw, bx, by, bz, bA, bB, e, de, df, dg, dh int32
	var bC, bD, N, O, di, dj, dk, dl, dm, aD, bE, bF, bG, dn, do, v int32
	var P, bH, bI, bJ, bK, k, dp, aE, bL, dq, dr, w, Q, bM, bN, bO int32
	var bP, l, ds, bQ, bR, dt, du, x, R, bS, bT, bU, bV, p, bW, bX int32
	var D, E, F, f, h, i, j, bY, dv, aF, aG, S, bZ, q, T, b0 int32
	var b1, U, b2, b3, V, b4, b5, W, b6, b7, X, b8, b9, G, Y, dw int32
	var dx, dy, Z, ca, cb, aa, cc, cd, ab, ce, cf, ac, cg, ch, ad, ci int32
	var cj, ck, H int32
	var cl, dz, dA, dB int64
	_, _, _ = cr, dm, dy
	aH = 0
	cm = m.G0
	b = cm - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	ae = m.G1
	dz = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	if l3 == aH {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto A
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 7750
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 18628
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, J+88888, b+16)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ac == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ad == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ck = m.G1
	Fn8555(m, ck+7737, 683, ck+2168)
	a = m.M
	H = 0
g:
	m.G0 = b + 144
	return H
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 7750
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 18628
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Y+88888, b+48)
	a = m.M
	goto e
W:
	G = s + 2
	goto b
X:
	G = s + 3
	goto b
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cz = m.G5
	if aY == cz {
		goto Z
	}
	cA = m.G11
	if c == cA {
		goto F
	}
	cB = m.G12
	if c == cB {
		goto F
	}
	cC = m.G5
	if c != cC {
		goto aa
	}
F:
	cD = m.G11
	bd = base.B2i32(c == cD)
ab:
	if bd == 0 {
		o = c
		goto G
	}
	be = 685
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if bf == 0 {
		N = az
		O = be
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg == 0 {
		N = az
		O = be
		goto i
	}
	aA = 685
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[161])))
	d = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	if d == 0 {
		aD = aA
		goto r
	}
	bh = 0
	cW = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[162])))
	if d == bi {
		C = bh
		goto j
	}
	cX = m.G5
	if d != cX {
		goto ac
	}
	C = 1
j:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if C == 0 {
		o = c
		goto G
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[162])))
	bs = m.Env.PyNumber_Add(m, db, c)
	a = m.M
	if bs == 0 {
		aD = aA
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	o = bs
G:
	aC = 0
	bv = 686
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[163])))
	u = m.Env.PyNumber_Add(m, dd, aY)
	a = m.M
	if u == aC {
		D = o
		E = aC
		F = bv
		goto c
	}
	L = Fn8716(m, u, o)
	a = m.M
	if L == 0 {
		f = o
		h = u
		i = aC
		j = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		e = L
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		e = L
		goto d
	}
	bA = o
	bB = L
ad:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	e = bB
d:
	de = m.G11
	if t == de {
		goto K
	}
	df = m.G12
	if t == df {
		goto K
	}
	dg = m.G5
	if t != dg {
		goto ae
	}
K:
	dh = m.G11
	bE = base.B2i32(t == dh)
af:
	if bE != 0 {
		goto ag
	}
	k = e
s:
	dp = m.G5
	if a1 != dp {
		goto ah
	}
	l = k
t:
	ds = m.G5
	if a0 != ds {
		goto ai
	}
	p = l
u:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if bW <= 1073741823 {
		goto aj
	}
	q = p
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if W == 0 {
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if X == 0 {
		H = q
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		H = q
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		H = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	H = q
	goto g
L:
	aT = (1 - l2) & 3
	if aT == 0 {
		at = l2
		goto ak
	}
	ar = b + 112 + l2<<2
	aU = aT
	as = l2
al:
	cu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cu == 0 {
		G = as
		goto b
	}
	aV = as + 1
	aW = aU + -1
	if aW != 0 {
		ar = ar + 4
		aU = aW
		as = aV
		goto al
	}
	at = aV
ak:
	if uint32(l2+-2) < 3 {
		goto h
	}
	r = b + 112 + at<<2
	s = at
am:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if cv == 0 {
		G = s
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cw != 0 {
		goto an
	}
	G = s + 1
	goto b
T:
	aq = 0
	cs = m.G1
	ct = Fn8685(m, l3, aI, b+80, aq, b+112, l2, I, cs+7750, aq)
	a = m.M
	if ct < aq {
		goto e
	}
	goto L
A:
	if l2 != 5 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	goto h
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = 0
	cn = m.G1
	co = Fn8685(m, l3, aI, b+80, ak, b+112, l2, I, cn+7750, ak)
	a = m.M
	if co < ak {
		goto e
	}
	if 4 < uint32(l2) {
		goto h
	}
	goto L
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	goto B
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	goto C
E:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	goto D
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	goto E
an:
	cx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cx == 0 {
		goto W
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cy == 0 {
		goto X
	}
	aX = s + 4
	if aX != 5 {
		r = r + 16
		s = aX
		goto am
	}
	goto h
M:
	if 1073741823 < aG {
		q = S
		goto v
	}
	bZ = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bZ
	if bZ != 0 {
		q = S
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	q = S
	goto v
a:
	Fn8517(m, h)
	a = m.M
	Fn8517(m, i)
	a = m.M
	bY = m.G1
	Fn8555(m, bY+7737, j, bY+2168)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = f
	aG = dv
	S = 0
	goto M
c:
	f = D
	h = 0
	i = E
	j = F
	goto a
r:
	D = c
	E = 0
	F = aD
	goto c
i:
	di = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	dj = m.G1
	dk = m.G13
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, dj+52105, b)
	a = m.M
	aD = O
	goto r
Z:
	a4 = 687
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if a5 == 0 {
		N = au
		O = a4
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 == 0 {
		N = au
		O = a4
		goto i
	}
	av = 0
	aw = 687
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[164])))
	g = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	if g != 0 {
		goto ay
	}
	f = c
	h = av
	i = 0
	j = aw
	goto a
aa:
	a2 = 0
	a3 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a2 <= a3 {
		bd = a3
		goto ab
	}
	D = c
	E = a2
	F = 685
	goto c
ay:
	cG = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[163])))
	cH = m.G5
	if y != cH {
		goto az
	}
	cI = m.G5
	if g != cI {
		goto k
	}
	z = 1
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if z != 0 {
		goto aA
	}
	e = c
	goto d
aB:
	cR = m.Env.PyUnicode_Equal(m, g, y)
	a = m.M
	z = base.B2i32(cR != 0)
	goto l
k:
	n = m.Env.PyObject_RichCompare(m, g, y, int32(2))
	a = m.M
	if n == 0 {
		f = c
		h = av
		i = g
		j = aw
		goto a
	}
	cM = m.G11
	if n == cM {
		goto O
	}
	cN = m.G12
	if n == cN {
		goto O
	}
	cO = m.G5
	if n != cO {
		goto aC
	}
O:
	cP = m.G11
	ay = base.B2i32(n == cP)
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto P
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if 0 <= ay {
		z = ay
		goto l
	}
	D = c
	E = g
	F = aw
	goto c
az:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = m.G27
	if ax == cJ {
		goto k
	}
	cK = m.G26
	if ax != cK {
		goto aE
	}
	if g != y {
		goto k
	}
	z = 1
	goto l
aE:
	cL = m.G10
	if ax != cL {
		goto k
	}
	if g != y {
		goto aB
	}
	z = 1
	goto l
aC:
	cQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ay = cQ
	goto aD
aA:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[163])))
	K = m.Env.PyNumber_Add(m, cT, c)
	a = m.M
	if K == 0 {
		f = c
		h = av
		i = 0
		j = 688
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		e = K
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		e = K
		goto d
	}
	bA = c
	bB = K
	goto ad
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = m.G10
	if cY != cZ {
		goto aF
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 != 1 {
		goto aG
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = A & 32
	bj = int32(uint32(A)>>2) & 7
	if bj == 1 {
		goto aH
	}
	if bj != 2 {
		goto aI
	}
	if aB == 0 {
		goto aJ
	}
	if A&64 != 0 {
		goto aK
	}
	bk = 28
aL:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bk))))
	B = c1
m:
	if B == 47 {
		C = bh
		goto j
	}
aG:
	C = 1
	goto j
aF:
	bo = 0
	c9 = m.Env.PyObject_RichCompare(m, d, bi, int32(3))
	a = m.M
	bp = Fn8699(m, c9)
	a = m.M
	if bp < bo {
		f = c
		h = d
		i = bo
		j = aA
		goto a
	}
	C = bp
	goto j
aI:
	if aB == 0 {
		goto aM
	}
	if A&64 != 0 {
		goto aN
	}
	bm = 28
aO:
	bn = d + bm
aP:
	c8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	B = c8
	goto m
aJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	B = c6
	goto m
aH:
	if aB == 0 {
		goto aQ
	}
	if A&64 != 0 {
		goto aR
	}
	bl = 28
aS:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bl))))
	B = c2
	goto m
aK:
	bk = 20
	goto aL
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	B = c4
	goto m
aR:
	bl = 20
	goto aS
aM:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = c7
	goto aP
aN:
	bm = 20
	goto aO
ae:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bC <= bD {
		bE = bD
		goto af
	}
	f = e
	h = 0
	i = bC
	j = 689
	goto a
ag:
	bF = 0
	bG = 690
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[165])))
	v = m.Env.PyNumber_Add(m, t, do)
	a = m.M
	if v == 0 {
		f = e
		h = bF
		i = 0
		j = bG
		goto a
	}
	P = Fn8716(m, v, e)
	a = m.M
	if P == 0 {
		f = e
		h = bF
		i = v
		j = bG
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		k = P
		goto s
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		k = P
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = P
	goto s
ah:
	aE = 0
	bL = 692
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[166])))
	w = m.Env.PyNumber_Add(m, k, dr)
	a = m.M
	if w == aE {
		D = k
		E = aE
		F = bL
		goto c
	}
	Q = Fn8716(m, w, a1)
	a = m.M
	if Q == 0 {
		f = k
		h = w
		i = aE
		j = bL
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		l = Q
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		l = Q
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = Q
	goto t
ai:
	bQ = 0
	bR = 694
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[167])))
	x = m.Env.PyNumber_Add(m, l, du)
	a = m.M
	if x == 0 {
		f = l
		h = bQ
		i = 0
		j = bR
		goto a
	}
	R = Fn8716(m, x, a0)
	a = m.M
	if R == 0 {
		f = l
		h = bQ
		i = x
		j = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		p = R
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		p = R
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = R
	goto u
aj:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	aF = p
	aG = bX
	S = p
	goto M
}
func Fn8824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, aD, cz, ao, ap, aE, aq, aF, ar, cA, cB, aG, cC, S, aH int32
	var as, cD, T, cE, cF, cG, U, aI, aJ, V, aK, at, au, aL, cH, W int32
	var aM, s, g, X, aN, cI, cJ, Y, d, aO, aP, aQ, t, cK, aR, aS int32
	var aT, cL, cM, cN, Z, aU, aV, aW, aX, cO, cP, aY, aZ, aa, a0, cQ int32
	var av, ab, a1, cR, a2, aw, a3, a4, E, cS, cT, cU, cV, a5, a6, a7 int32
	var cW, cX, cY, ac, a8, ad, a9, ax, ba, ay, bb, bc, bd, F, G, H int32
	var be, bf, h, bg, bh, bi, cZ, c0, ae, k, bj, c1, u, c2, I, c3 int32
	var c4, bk, bl, bm, bn, bo, bp, c, e, f, bq, br, c5, c6, c7, c8 int32
	var bs, bt, bu, bv, bw, c9, da, db, dc, bx, by, bz, bA, dd, de, i int32
	var bB, bC, bD, df, dg, dh, di, bE, bF, bG, bH, bI, bJ, dj, dk, j int32
	var bK, bL, dl, dm, dn, do, bM, bN, bO, bP, dp, dq, bQ, bR, az, bS int32
	var bT, aA, l, af, bU, bV, bW, ag, J, ah, ai, aj, bX, bY, n, ak int32
	var bZ, b0, aB, al, aC, b1, b2, dr, ds, dt, du, dv, K, b3, b4, b5 int32
	var b6, b7, L, N, O, b8, b9, ca, cb, cc, cd, ce, cf, P, cg, ch int32
	var ci, cj, ck, o, p, q, r, v, w, x, y, z, cl, A, B, C int32
	var Q, D, cm, cn, co, cp, cq, cr, cs, ct, am, cu, cv, an, cw, cx int32
	var R int32
	var dw int64
	_, _, _, _, _, _ = cG, cK, cN, cV, cY, dv
	cy = m.G0
	b = cy - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aD = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	dw = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	if l3 == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto g
	}
	if ao == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 5098
	cK = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	aR = t + 4318
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 1 {
		goto ac
	}
	aS = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if l2 < 1 {
		goto ae
	}
	aT = t + 18628
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, t+88888, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	aW = m.G1
	Fn8555(m, aW+5085, 1336, aW+2168)
	a = m.M
	R = 0
d:
	m.G0 = b + 128
	return R
i:
	if C == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	if D == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an == 0 {
		R = A
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		R = A
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cx
	if cx != 0 {
		R = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	R = A
	goto d
b:
	cl = m.G1
	Fn8555(m, cl+5085, x, cl+2168)
	a = m.M
	A = 0
	B = v
	C = w
	Q = y
	D = z
	goto i
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G21
	if aX == cO {
		goto ah
	}
	cP = m.G20
	if aX != cP {
		goto ai
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY != 3 {
		E = aY
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a0 {
		av = aZ
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = cQ
aj:
	ab = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		a2 = av
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cR
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if a3 <= 1073741823 {
		ay = aw
		bb = ab
		bc = aa
		bd = a3
		goto y
	}
	F = aw
	G = ab
	H = aa
z:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		c = F
		e = G
		f = H
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf == 0 {
		bm = d
		bn = F
		bo = G
		bp = H
		goto A
	}
	c = F
	e = G
	f = H
e:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	c5 = m.G11
	if e == c5 {
		goto C
	}
	c6 = m.G12
	if e == c6 {
		goto C
	}
	c7 = m.G5
	if e != c7 {
		goto al
	}
C:
	c8 = m.G11
	bt = base.B2i32(e == c8)
am:
	if bt != 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		n = c
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		n = c
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = c
n:
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto ap
	}
	v = c
	w = e
	x = 1350
	y = n
	z = Y
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	if X == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 2
D:
	aN = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	Y = 0
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+104, int32(-2147483646), Y)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if d != 0 {
		goto ag
	}
	aQ = 0
	v = aQ
	w = aQ
	x = 1341
	y = g
	z = Y
	goto b
t:
	switch l2 + -1 {
	case 0:
		at = 0
		goto F
	case 1:
		goto aq
	default:
		goto Z
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
u:
	ar = 0
	cA = m.G1
	cB = Fn8685(m, l3, l1+l2<<2, b+104, ar, b+120, l2, ao, cA+5098, ar)
	a = m.M
	if cB < ar {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aG != 0 {
		as = aG
		goto ar
	}
	cC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[170])))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	as = S
ar:
	if l2 != 0 {
		s = as
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD != 0 {
		s = as
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T + 5098
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T + 89434
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+88888, b+80)
	a = m.M
	goto g
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	goto u
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	goto v
F:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	if at != 0 {
		s = at
		goto f
	}
	cH = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[170])))
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aM {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	s = W
	goto f
aq:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aK {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	at = V
	goto F
aa:
	aR = t + 5029
	goto ab
ac:
	aS = 1
	goto ad
ae:
	aT = t + 89434
	goto af
a:
	v = o
	w = p
	x = q
	y = r
	z = 0
	goto b
G:
	o = 0
	p = cc
	q = 1341
	r = g
	goto a
H:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	o = ck
	p = ci
	q = cj
	r = cg
	goto a
I:
	if N == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	cc = 0
	if L == cc {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	cf = 1341
	P = 0
	if ce != 0 {
		v = P
		w = P
		x = cf
		y = g
		z = P
		goto b
	}
	cg = g
	ch = L
	ci = P
	cj = cf
	ck = P
	goto H
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto K
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	L = b5
	N = b4
	O = b3
	goto I
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dr = Fn8717(m)
	a = m.M
	if dr != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	ds = m.G1
	dt = m.G38
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+37992, b+64)
	a = m.M
ay:
	K = 0
	if k == K {
		L = K
		N = al
		O = K
		goto I
	}
	b3 = K
	b4 = al
	b5 = K
	goto J
r:
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		goto az
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY == 0 {
		cg = ag
		ch = J
		ci = ah
		cj = ai
		ck = aj
		goto H
	}
az:
	v = aj
	w = ah
	x = ai
	y = ag
	z = Y
	goto b
A:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	c = bn
	e = bo
	f = bp
	goto e
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	k = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aB
	}
	bj = 0
	aB = cZ + 18628
	al = bj
	aC = bj
	goto q
N:
	bg = 0
	ag = g
	J = d
	ah = bg
	ai = 1341
	aj = bg
	goto r
ai:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aA
	}
	goto N
y:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bd + 1
	F = ay
	G = bb
	H = bc
	goto z
aC:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a8 + 1
aD:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a9 + 1
aE:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741824 <= ba {
		F = ax
		G = ad
		H = ac
		goto z
	}
	ay = ax
	bb = ad
	bc = ac
	bd = ba
	goto y
x:
	if E < 4 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	cS = m.G1
	cT = m.G38
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, cS+88972, b+32)
	a = m.M
	goto N
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 3 {
		goto aC
	}
	E = a4
	goto x
aF:
	a5 = 0
	if E < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	a6 = m.G1
	if E == 1 {
		goto aH
	}
	a7 = 18628
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cW = m.G38
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, a6+37992, b+48)
	a = m.M
aG:
	ag = g
	J = d
	ah = a5
	ai = 1341
	aj = 0
	goto r
aH:
	a7 = 89434
	goto aI
aB:
	c1 = m.G1
	u = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		aB = c1 + 89434
		al = 0
		aC = 1
		goto q
	}
	c2 = m.G1
	I = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if I == 0 {
		aB = c2 + 18628
		al = u
		aC = 2
		goto q
	}
	c3 = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c4 = Fn8715(m, c3, 3)
	a = m.M
	if c4 < 0 {
		b3 = I
		b4 = u
		b5 = h
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		c = I
		e = u
		f = k
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		c = I
		e = u
		f = k
		goto e
	}
	bm = h
	bn = I
	bo = u
	bp = k
	goto A
al:
	bs = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bs {
		bt = bs
		goto am
	}
	o = c
	p = e
	q = 1342
	r = f
	goto a
an:
	c9 = m.G11
	if c == c9 {
		goto O
	}
	da = m.G12
	if c == da {
		goto O
	}
	db = m.G5
	if c != db {
		goto aJ
	}
O:
	dc = m.G11
	by = base.B2i32(c == dc)
aK:
	if by != 0 {
		goto aL
	}
	n = f
	goto n
aJ:
	bx = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bx {
		by = bx
		goto aK
	}
	o = c
	p = e
	q = 1344
	r = f
	goto a
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aM:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	i = m.Env.PyObject_VectorcallMethod(m, de, b+104, int32(-2147483647), bA)
	a = m.M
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
	bD = 1345
	if i == 0 {
		o = c
		p = e
		q = bD
		r = f
		goto a
	}
	df = m.G11
	if i == df {
		goto Q
	}
	dg = m.G12
	if i == dg {
		goto Q
	}
	dh = m.G5
	if i != dh {
		goto aN
	}
Q:
	di = m.G11
	bF = base.B2i32(i == di)
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	if bF == 0 {
		goto S
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aP:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dk, b+104, int32(-2147483647), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if j == 0 {
		o = c
		p = e
		q = bD
		r = f
		goto a
	}
	dl = m.G11
	if j == dl {
		goto U
	}
	dm = m.G12
	if j == dm {
		goto U
	}
	dn = m.G5
	if j != dn {
		goto aQ
	}
U:
	do = m.G11
	bN = base.B2i32(j == do)
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if bN == 0 {
		goto S
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = m.G26
	if dp != dq {
		goto aS
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ < 1073741824 {
		bT = bQ
		aA = c
		goto W
	}
	l = c
s:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af != 0 {
		goto aT
	}
	v = c
	w = e
	x = 1349
	y = f
	z = l
	goto b
X:
	ag = f
	J = bW
	ah = e
	ai = 1345
	aj = c
	goto r
aN:
	bE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bE < 0 {
		bW = i
		goto X
	}
	bF = bE
	goto aO
W:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bT + 1
	l = aA
	goto s
S:
	az = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bS {
		l = az
		goto s
	}
	bT = bS
	aA = az
	goto W
aQ:
	bM = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bM < 0 {
		bW = j
		goto X
	}
	bN = bM
	goto aR
aS:
	bR = m.Env.PyNumber_Long(m, c)
	a = m.M
	if bR != 0 {
		l = bR
		goto s
	}
	o = c
	p = e
	q = 1346
	r = f
	goto a
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = f
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = l
	A = af
	B = c
	C = e
	Q = f
	D = l
	goto i
ap:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = n
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b0 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = s
	A = ak
	B = c
	C = e
	Q = n
	D = 0
	goto i
}
