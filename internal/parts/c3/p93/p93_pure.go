//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p92"
	"unsafe"
)

func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, aC, cy, Q, aD, ai, aE, aj, aF, cz, cA, ak, aG, al, aH int32
	var R, cB, cC, cD, cE, cF, aI, am, an, aJ, cG, aK, aL, ao, w, x int32
	var cH, cI, cJ, cK, aM, aN, S, T, aO, cL, aP, aQ, D, cM, ap, cN int32
	var aR, aS, aT, aU, aV, c, aW, cO, E, cP, aX, aY, aZ, a0, U, a1 int32
	var cQ, a2, a3, F, cR, cS, a4, a5, a6, a7, t, a8, cT, G, cU, cV int32
	var cW, cX, cY, k, a9, ba, cZ, c0, aq, c1, c2, c3, H, V, bb, ar int32
	var bc, bd, c4, c5, as, i, be, bf, c6, c7, c8, c9, bg, bh, bi, bj int32
	var da, y, bk, bl, bm, bn, u, bo, bp, bq, br, db, dc, I, bs, at int32
	var dd, bt, de, v, bu, df, dg, j, bv, bw, bx, W, by, dh, bz, bA int32
	var z, di, dj, bB, bC, bD, bE, o, bF, bG, dk, J, dl, dm, dn, do int32
	var dp, h, bH, bI, bJ, bK, dq, dr, bL, ds, dt, du, K, X, bM, bN int32
	var bO, p, q, au, bP, bQ, dv, dw, bR, Y, bS, bT, g, dx, dy, dz int32
	var dA, bU, bV, dB, dC, r, dD, bW, dE, bX, dF, dG, l, bY, bZ, dH int32
	var dI, av, aw, b0, b1, b2, b3, L, b4, ax, b5, b6, N, b7, b8, Z int32
	var b9, ca, cb, ay, cc, dJ, az, aA, cd, ce, cf, aa, ab, ac, cg, ch int32
	var d, e, f, ci, A, B, C, cj, ck, n, s, cl, cm, ad, cn, co int32
	var ae, cp, cq, O, af, dK, dL, dM, ag, cr, cs, ah, ct, cu, cv, P int32
	var dN, cw, aB int64
	_, _, _, _, _, _, _ = cD, cM, cR, c5, di, dw, dM
	cx = m.G0
	b = cx - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	dN = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	if l3 == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto f
	}
	if Q == 0 {
		goto o
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto p
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 28208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 21920
	cB = m.G12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, R+104287, b)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cv = m.G1
	Fn1222(m, cv+28174, 614, cv+1806)
	a = m.M
	P = 0
h:
	m.G0 = b + 80
	return P
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ag == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 28208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21920
	dK = m.G12
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, af+104287, b+32)
	a = m.M
	goto f
M:
	O = w + 2
	goto c
N:
	O = w + 3
	goto c
i:
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	if aO < 1 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if cL != 12 {
		goto q
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3]))) = aQ
	D = *(*int32)(unsafe.Add(a, uint32(aP+881604+aQ<<2)+3632))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	cM = m.Env.PyObject_Init(m, D, S)
	a = m.M
	m.Env.PyObject_GC_Track(m, D)
	a = m.M
	c = D
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		E = T
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = cO
P:
	cP = m.G5
	if E != cP {
		goto Q
	}
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		n = aX
		s = c
		goto d
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	n = aZ
	s = c
d:
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		P = n
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		P = n
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		P = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = n
	goto h
s:
	aI = (2 - l2) & 3
	if aI == 0 {
		ao = l2
		goto R
	}
	am = l2
	an = b + 56 + l2<<2
	aJ = aI
S:
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if cG == 0 {
		O = am
		goto c
	}
	aK = am + 1
	aL = aJ + -1
	if aL != 0 {
		am = aK
		an = an + 4
		aJ = aL
		goto S
	}
	ao = aK
R:
	if uint32(l2+1) < 3 {
		goto i
	}
	w = ao
	x = b + 56 + ao<<2
T:
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if cH == 0 {
		O = w
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cI != 0 {
		goto U
	}
	O = w + 1
	goto c
J:
	cE = m.G1
	cF = Fn1434(m, l3, aD, b+64, b+56, l2, Q, cE+28208)
	a = m.M
	if cF < 0 {
		goto f
	}
	goto s
o:
	if l2 != 2 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto i
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	cz = m.G1
	cA = Fn1434(m, l3, aD, b+64, b+56, l2, Q, cz+28208)
	a = m.M
	if cA < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
K:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto p
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cJ == 0 {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cK == 0 {
		goto N
	}
	aM = w + 4
	if aM != 2 {
		w = aM
		x = x + 16
		goto T
	}
	goto i
l:
	if C == 0 {
		n = A
		s = B
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		n = A
		s = B
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		n = A
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = A
	s = B
	goto d
a:
	ci = m.G1
	Fn1222(m, ci+28174, f, ci+1806)
	a = m.M
	A = 0
	B = d
	C = e
	goto l
q:
	ap = 0
	cN = *(*int32)(unsafe.Add(a, uint32(S)+152))
	aR = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, S, ap)
	a = m.M
	if aR != 0 {
		c = aR
		goto O
	}
	aS = 614
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		d = aT
		e = ap
		f = aS
		goto a
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	d = aV
	e = ap
	f = aS
	goto a
Q:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	if a1 < 1 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if cQ != 16 {
		goto t
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[5]))) = a3
	F = *(*int32)(unsafe.Add(a, uint32(a2+881604+a3<<2)+3668))
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(F))) = cw
	cR = m.Env.PyObject_Init(m, F, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	t = F
Z:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aa:
	cT = m.G2
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	k = Fn1445(m, cU, cT+598, cV, t, cW, cX, cY)
	a = m.M
	if k == 0 {
		H = t
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(c0)
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	if cZ == aq {
		goto ab
	}
	c1 = m.G1
	c2 = m.G22
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+46668)
	a = m.M
	cf = aq
ac:
	aa = cf
	ab = k
	ac = 619
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		d = c
		e = aa
		f = ac
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ch
	if ch != 0 {
		d = c
		e = aa
		f = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = c
	e = aa
	f = ac
	goto a
ab:
	c4 = m.G5
	c5 = Fn1246(m, k, c4, b+64)
	a = m.M
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(as)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == as {
		cf = as
		goto ac
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	c6 = m.G9
	if i == c6 {
		goto w
	}
	c7 = m.G10
	if i == c7 {
		goto w
	}
	c8 = m.G5
	if i != c8 {
		goto ae
	}
w:
	c9 = m.G9
	bh = base.B2i32(i == c9)
af:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if bh == 0 {
		goto ag
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = m.Env.PySet_New(m, da)
	a = m.M
	if y != 0 {
		goto ah
	}
	d = c
	e = 0
	f = 621
	goto a
m:
	V = 619
	bb = m.G1
	Fn1222(m, bb+25043, V, bb+1806)
	a = m.M
	ar = 0
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		d = c
		e = ar
		f = V
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		d = c
		e = ar
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = c
	e = ar
	f = V
	goto a
t:
	cS = *(*int32)(unsafe.Add(a, uint32(U)+152))
	a4 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if a4 != 0 {
		t = a4
		goto Z
	}
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		H = a5
		goto m
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	H = a7
	goto m
y:
	az = 623
	aA = 0
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		d = c
		e = aA
		f = az
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		d = c
		e = aA
		f = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = c
	e = aA
	f = az
	goto a
e:
	dx = m.G9
	if g == dx {
		goto z
	}
	dy = m.G10
	if g == dy {
		goto z
	}
	dz = m.G5
	if g != dz {
		goto ai
	}
z:
	dA = m.G9
	bV = base.B2i32(g == dA)
aj:
	if bV == 0 {
		goto ak
	}
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[11])))
	r = Fn1209(m, dC)
	a = m.M
	if r != 0 {
		goto al
	}
	d = c
	e = g
	f = 626
	goto a
am:
	dv = m.G5
	dw = Fn1246(m, h, dv, b+64)
	a = m.M
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(bR)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == bR {
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		g = Y
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		g = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = Y
	goto e
b:
	au = 0
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		d = c
		e = au
		f = q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		d = c
		e = au
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = c
	e = au
	f = q
	goto a
ae:
	bg = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto af
	}
	p = i
	q = 619
	goto b
ag:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	bt = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = de
	v = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[13])))
	if v == at {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bu + 1
ao:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[14])))
	j = m.Env.PyObject_Vectorcall(m, dg, b+68, int32(-2147483647), v)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if j != 0 {
		goto ap
	}
an:
	d = c
	e = at
	f = 623
	goto a
ah:
	bk = 621
	bl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bl == -1 {
		p = y
		q = bk
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bo + 1
aq:
	bp = m.Env.PyObject_Size(m, u)
	a = m.M
	if bp == -1 {
		p = u
		q = bk
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	db = m.G9
	dc = m.G10
	if bl == bp {
		goto ar
	}
	I = db
as:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		g = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bs + 1
	g = I
	goto e
ar:
	I = dc
	goto as
ap:
	bx = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[15])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	if by < 1 {
		goto D
	}
	dh = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if dh != 24 {
		goto D
	}
	bz = m.G1
	bA = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[16]))) = bA
	z = *(*int32)(unsafe.Add(a, uint32(bz+881604+bA<<2)+3704))
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(z))) = aB
	di = m.Env.PyObject_Init(m, z, W)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	o = z
at:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
av:
	dk = m.G2
	J = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	dm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	dn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	do = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
	dp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	h = Fn1445(m, dl, dk+599, dm, o, dn, do, dp)
	a = m.M
	if h == 0 {
		K = o
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(dr)
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	if dq == bL {
		goto am
	}
	ds = m.G1
	dt = m.G22
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+46668)
	a = m.M
	goto y
n:
	X = 623
	bM = m.G1
	Fn1222(m, bM+25043, X, bM+1806)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		p = j
		q = X
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		p = j
		q = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = j
	q = X
	goto b
D:
	dj = *(*int32)(unsafe.Add(a, uint32(W)+152))
	bB = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, W, 0)
	a = m.M
	if bB != 0 {
		o = bB
		goto at
	}
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		K = bC
		goto n
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	K = bE
	goto n
ai:
	bU = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aj
	}
	d = c
	e = g
	f = 625
	goto a
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cc {
		A = ay
		B = c
		C = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = dJ
	B = c
	C = g
	goto l
al:
	dD = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[18])))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bX == 0 {
		goto aw
	}
	dF = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, r, bW)
	a = m.M
	l = dF
ax:
	if l != 0 {
		goto ay
	}
	aa = g
	ab = r
	ac = 626
	goto ad
aw:
	dG = m.Env.PyObject_GetAttr(m, r, bW)
	a = m.M
	l = dG
	goto ax
ay:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	dH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dI = m.G21
	if dH == dI {
		goto az
	}
	L = l
	b4 = b + 68
	ax = 0
	b5 = -2147483648
aA:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	N = Fn1211(m, L, b4, b5, b6)
	a = m.M
	Fn1174(m, ax)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	Z = 626
	if N == 0 {
		d = c
		e = g
		f = Z
		goto a
	}
	b9 = 0
	Fn1263(m, N, b9, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		d = c
		e = g
		f = Z
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		d = c
		e = g
		f = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = c
	e = g
	f = Z
	goto a
az:
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b0 + 1
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b1 + 1
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	L = av
	b4 = b + 64
	ax = aw
	b5 = 1
	goto aA
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, ci, b, ax, I, ay, aa, az, ab, aA, ac, aB, cj, ck, ad, aC int32
	var ae, aD, af, aE, J, cl, cm, cn, co, cp, aF, aG, ag, ah, cq, ai int32
	var aj, o, p, cr, cs, ct, cu, aH, cv, aI, ak, s, al, cw, aJ, cx int32
	var cy, n, cz, cA, cB, cC, aK, cD, cE, aL, am, aM, aN, cF, cG, aO int32
	var cH, aP, cI, cJ, t, cK, cL, aQ, cM, aR, cN, u, cO, aS, cP, an int32
	var cQ, v, aT, aU, cR, cS, cT, cU, cV, aV, e, cW, aW, cX, aX, cY int32
	var cZ, h, K, aY, c0, c1, ao, ap, aZ, a0, a1, a2, a3, w, q, a4 int32
	var f, a5, a6, a7, a8, c2, L, c3, c4, c5, c6, a9, ba, bb, bc, bd int32
	var c7, aq, c8, x, be, bf, c9, da, db, dc, dd, bg, i, de, bh, df int32
	var bi, dg, dh, j, di, bj, bk, dj, dk, ar, as, bl, bm, bn, bo, bp int32
	var r, y, bq, g, br, bs, bt, bu, dl, dm, dn, do, dp, bv, bw, bx int32
	var by, dq, dr, ds, N, k, dt, bz, du, bA, dv, dw, l, O, bB, dx int32
	var dy, at, au, bC, bD, bE, bF, bG, av, z, bH, A, bI, bJ, dz, bK int32
	var bL, dA, bM, bN, bO, bP, P, bQ, dB, bR, bS, bT, dC, bU, bV, bW int32
	var dD, bX, bY, bZ, Q, R, S, b0, b1, B, C, D, c, d, b2, E int32
	var F, b3, b4, T, b5, b6, U, b7, b8, V, b9, ca, G, W, dE, dF int32
	var dG, X, cb, cc, Y, cd, ce, Z, cf, cg, ch, H int32
	var dH, dI int64
	_, _ = cn, dG
	aw = 0
	ci = m.G0
	b = ci - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == aw {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto p
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 29371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21920
	cl = m.G12
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, J+104287, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	ch = m.G1
	Fn2089(m, ch+29348, 169, ch+1200)
	a = m.M
	H = 0
f:
	m.G0 = b + 96
	return H
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 29371
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21920
	dE = m.G12
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, W+104287, b+32)
	a = m.M
	goto d
S:
	G = p + 2
	goto b
T:
	G = p + 3
	goto b
U:
	G = l2 + ah
	goto b
g:
	cv = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[21])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aJ == 0 {
		goto V
	}
	cx = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, al, aI)
	a = m.M
	n = cx
W:
	if n != 0 {
		goto X
	}
	c = 0
	d = 170
a:
	b2 = m.G1
	Fn2089(m, b2+29348, d, b2+1200)
	a = m.M
	E = c
	F = 0
Y:
	if E == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		H = F
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		H = F
		goto f
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		H = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = F
	goto f
s:
	aF = 3
	aG = l2 & aF
	if aG == aF {
		aj = l2
		goto Z
	}
	ag = b + 80 + l2<<2
	ah = 0
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cq == 0 {
		goto U
	}
	ai = ah + 1
	if aG^ai != 3 {
		ag = ag + 4
		ah = ai
		goto aa
	}
	aj = l2 + ai
Z:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + aj<<2
	p = aj
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if cr == 0 {
		G = p
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cs != 0 {
		goto ac
	}
	G = p + 1
	goto b
P:
	co = m.G1
	cp = Fn2217(m, l3, ay, b+64, b+80, l2, I, co+29371)
	a = m.M
	if cp < 0 {
		goto d
	}
	goto s
p:
	if l2 != 3 {
		goto R
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cj = m.G1
	ck = Fn2217(m, l3, ay, b+64, b+80, l2, I, cj+29371)
	a = m.M
	if ck < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto s
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto q
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto r
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ct == 0 {
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cu == 0 {
		goto T
	}
	aH = p + 4
	if aH != 3 {
		o = o + 16
		p = aH
		goto ab
	}
	goto g
V:
	cy = m.Env.PyObject_GetAttr(m, al, aI)
	a = m.M
	n = cy
	goto W
X:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[22])))
	cB = m.Env.PyObject_GetOptionalAttr(m, n, cA, b+64)
	a = m.M
	if cB != 0 {
		goto aj
	}
	cC = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aK {
		goto ak
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aK + 1
ak:
	cE = m.G5
	am = cE
al:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	cF = m.G5
	if am != cF {
		u = am
		goto h
	}
	cG = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[22])))
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aP == 0 {
		goto am
	}
	cI = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, ak, aO)
	a = m.M
	t = cI
an:
	cK = m.G5
	if t != 0 {
		goto ao
	}
	c = cK
	d = 172
	goto a
c:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	d = D
	goto a
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		c = R
		d = S
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		c = R
		d = S
		goto a
	}
	B = Q
	C = R
	D = S
	goto c
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL != 0 {
		am = aL
		goto al
	}
	Q = n
	R = 0
	S = 170
	goto u
h:
	cO = m.G10
	if u != cO {
		goto v
	}
	aS = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	an = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[24])))
	cQ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cP, an, cQ)
	a = m.M
	if v == 0 {
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		e = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aT + 1
	e = v
w:
	cW = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[25])))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if aX == 0 {
		goto aq
	}
	cY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, e, aW)
	a = m.M
	h = cY
ar:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto as
	}
	if 1073741823 < K {
		goto x
	}
	aY = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c1 = m.G21
	if c0 == c1 {
		goto at
	}
	a3 = b + 68
	w = h
	q = 0
	a4 = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = Fn2085(m, w, a3, a4)
	a = m.M
	if q == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	c2 = m.G10
	L = 174
	if f == 0 {
		c = c2
		d = L
		goto a
	}
	c3 = m.G9
	if f == c3 {
		goto z
	}
	c4 = m.G10
	if f == c4 {
		goto z
	}
	c5 = m.G5
	if f != c5 {
		goto av
	}
z:
	c6 = m.G9
	ba = base.B2i32(f == c6)
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if ba != 0 {
		goto B
	}
	bd = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[24])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c7, aq, c8)
	a = m.M
	if x == 0 {
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		i = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = be + 1
	i = x
C:
	de = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[26])))
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bi == 0 {
		goto ay
	}
	dg = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	j = dg
az:
	di = m.G10
	if j != 0 {
		goto aA
	}
	Q = i
	R = di
	S = 174
	goto u
am:
	cJ = m.Env.PyObject_GetAttr(m, ak, aO)
	a = m.M
	t = cJ
	goto an
ao:
	cL = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aQ {
		u = t
		goto h
	}
	cM = m.G5
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = aR
	if aR != 0 {
		u = t
		goto h
	}
	cN = m.G5
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	u = t
	goto h
D:
	E = u
	F = s
	goto Y
aB:
	dD = m.G10
	if 1073741823 < O {
		c = dD
		d = N
		goto a
	}
	bX = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	bY = m.G10
	bZ = 175
	if bX != 0 {
		c = bY
		d = bZ
		goto a
	}
	B = k
	C = bY
	D = bZ
	goto c
as:
	dC = m.G10
	if K <= 1073741823 {
		goto aC
	}
	c = dC
	d = 174
	goto a
E:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	dB = m.G10
	if 1073741823 < bQ {
		c = dB
		d = L
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	bS = m.G10
	bT = 174
	if bR == 0 {
		B = P
		C = bS
		D = bT
		goto c
	}
	c = bS
	d = bT
	goto a
v:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bP + 1
	goto D
ap:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto F
	}
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G10
	cU = m.Env.PyErr_GivenExceptionMatches(m, aU, cS)
	a = m.M
	if cU != 0 {
		goto aD
	}
	c = cT
	d = 174
	goto a
F:
	cV = m.G10
	aV = Fn2092(m, an)
	a = m.M
	if aV != 0 {
		e = aV
		goto w
	}
	c = cV
	d = 174
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aq:
	cZ = m.Env.PyObject_GetAttr(m, e, aW)
	a = m.M
	h = cZ
	goto ar
at:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aZ + 1
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
aF:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	a3 = b + 64
	w = ao
	q = ap
	a4 = 2
	goto au
av:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a9 < 0 {
		P = f
		goto E
	}
	ba = a9
	goto aw
B:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[27])))
	ds = m.G10
	N = 175
	k = Fn2082(m, dr)
	a = m.M
	if k == 0 {
		c = ds
		d = N
		goto a
	}
	dt = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[28])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bA == 0 {
		goto aG
	}
	dv = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, k, bz)
	a = m.M
	l = dv
aH:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto aB
	}
	if 1073741823 < O {
		goto H
	}
	bB = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dy = m.G21
	if dx == dy {
		goto aI
	}
	bG = b + 68
	av = 0
	z = l
	bH = -2147483648
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	A = Fn2085(m, z, bG, bH)
	a = m.M
	Fn2065(m, av)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	dz = m.G10
	if A == 0 {
		c = dz
		d = N
		goto a
	}
	bK = 0
	Fn2126(m, A, bK, bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	dA = m.G10
	if 1073741823 < bL {
		c = dA
		d = N
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	bN = m.G10
	bO = 175
	if bM == 0 {
		B = A
		C = bN
		D = bO
		goto c
	}
	c = bN
	d = bO
	goto a
ax:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aK
	}
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.G10
	dc = m.Env.PyErr_GivenExceptionMatches(m, bf, da)
	a = m.M
	if dc == 0 {
		c = db
		d = L
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	dd = m.G10
	bg = Fn2092(m, aq)
	a = m.M
	if bg == 0 {
		c = dd
		d = L
		goto a
	}
	i = bg
	goto C
ay:
	dh = m.Env.PyObject_GetAttr(m, i, bh)
	a = m.M
	j = dh
	goto az
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = m.G21
	if dj == dk {
		goto aL
	}
	bp = b + 68
	r = 0
	y = j
	bq = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	g = Fn2085(m, y, bp, bq)
	a = m.M
	if r == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	dl = m.G10
	if g != 0 {
		goto aN
	}
	c = dl
	d = 174
	goto a
aL:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bl {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bl + 1
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bp = b + 64
	r = as
	y = ar
	bq = 2
	goto aM
aN:
	dm = m.G9
	if g == dm {
		goto M
	}
	dn = m.G10
	if g == dn {
		goto M
	}
	do = m.G5
	if g != do {
		goto aQ
	}
M:
	dp = m.G9
	bw = base.B2i32(g == dp)
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if bw == 0 {
		goto v
	}
	goto B
aQ:
	bv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bv < 0 {
		P = g
		goto E
	}
	bw = bv
	goto aR
aG:
	dw = m.Env.PyObject_GetAttr(m, k, bz)
	a = m.M
	l = dw
	goto aH
aI:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bD + 1
aT:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bG = b + 64
	av = au
	z = at
	bH = 1
	goto aJ
aC:
	bU = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	bV = m.G10
	bW = 174
	if bU == 0 {
		B = e
		C = bV
		D = bW
		goto c
	}
	c = bV
	d = bW
	goto a
}
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, cC, b, ab, ac, ad, aF, ae, aG, af, aH, ag, aI, ah, aJ, cD int32
	var cE, aK, cF, aL, cG, aM, C, aN, cH, aO, cI, aP, D, aQ, cJ, aR int32
	var cK, aS, E, cL, ai, cM, aj, F, aT, aU, G, aV, aW, aX, H, aY int32
	var ak, al, am, an, aZ, ao, a0, cN, a1, cO, a2, ap, cP, a3, cQ, a4 int32
	var aq, cR, a5, cS, a6, t, cT, a7, a8, cU, cV, cW, o, p, i, cX int32
	var a9, cY, ar, cZ, ba, c0, c1, d, bb, c2, c3, u, c4, c5, j, bc int32
	var bd, be, bf, bg, bh, c6, bi, bj, as, bk, bl, c7, at, c8, v, bm int32
	var bn, c9, da, db, bo, e, dc, dd, au, av, bp, bq, br, bs, w, bt int32
	var q, bu, de, df, bv, c, bw, bx, by, bz, bA, bB, dg, dh, bC, bD int32
	var bE, bF, bG, di, dj, x, y, bH, bI, aw, ax, bJ, bK, I, f, k int32
	var J, bL, K, bM, bN, bO, bP, bQ, bR, bS, dk, dl, z, A, bT, bU int32
	var ay, az, bV, bW, L, l, N, g, aA, O, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, aB, b8, b9, ca, cb, cc, aC, cd, r, n, dm int32
	var P, aD, aE, ce, h, Q, cf, cg, R, ch, ci, S, cj, ck, T, cl int32
	var cm, U, cn, co, cp, V, dn, do, dp, W, cq, cr, X, cs, ct, Y int32
	var cu, cv, Z, cw, cx, aa, cy, cz, cA, B int32
	var cB, dq, dr, ds int64
	_, _, _ = cT, cW, dp
	s = 0
	cC = m.G0
	b = cC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	ab = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	if l3 == s {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto h
	}
	if ac == 0 {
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
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 45485
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	cT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	a7 = t + 5130
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if l2 < 2 {
		goto W
	}
	a8 = 5
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	cU = m.G12
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, t+104287, b)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	cA = m.G1
	Fn3081(m, cA+45447, 681, cA+843)
	a = m.M
	B = 0
f:
	m.G0 = b + 128
	return B
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 45485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 21920
	dn = m.G12
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, V+104287, b+32)
	a = m.M
	goto h
c:
	cX = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[32])))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if ba == 0 {
		goto Y
	}
	c0 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ar, a9)
	a = m.M
	d = c0
Z:
	if d == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
aa:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[33])))
	u = m.Env.PyNumber_Add(m, c3, cY)
	a = m.M
	if u == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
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
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if j == 0 {
		goto a
	}
	c6 = m.G5
	if j != c6 {
		goto ac
	}
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		h = bi
		goto g
	}
	as = m.G5
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	P = as
	aD = as
	aE = bk
ad:
	if 1073741823 < aE {
		h = P
		goto g
	}
	ce = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce
	if ce != 0 {
		h = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	h = P
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cl {
		goto p
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cm
	if cm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		B = h
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cn {
		B = h
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = co
	if co != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	B = h
	goto f
x:
	aj = 0
	switch l2 + -2 {
	case 0:
		ak = s
		al = aj
		am = aj
		goto H
	case 1:
		aW = aj
		aX = s
		goto I
	case 2:
		aU = s
		goto J
	case 3:
		goto ae
	default:
		goto T
	}
y:
	cD = m.G1
	cE = Fn3189(m, l3, l1+l2<<2, b+64, b+96, l2, ac, cD+45485)
	a = m.M
	if cE < 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK != 0 {
		C = aK
		goto af
	}
	cF = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aL {
		goto ag
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aL + 1
ag:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	C = aM
af:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		D = aN
		goto ah
	}
	cH = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aO {
		goto ai
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aO + 1
ai:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	D = aP
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		E = aQ
		goto aj
	}
	cJ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aR {
		goto ak
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aR + 1
ak:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	E = aS
aj:
	if 1 < uint32(l2) {
		o = E
		p = C
		i = D
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cL == 0 {
		cp = l2
		goto D
	}
	ai = l2 + 1
	if ai == 2 {
		o = E
		p = C
		i = D
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+ai<<2)))
	if cM == 0 {
		cp = ai
		goto D
	}
	o = E
	p = C
	i = D
	goto c
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	goto z
B:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	goto A
C:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	goto B
S:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	goto C
H:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if al != 0 {
		ap = al
		goto as
	}
	cN = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < a1 {
		goto at
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = a1 + 1
at:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	ap = a2
as:
	if am != 0 {
		aq = am
		goto au
	}
	cP = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a3 {
		goto av
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a3 + 1
av:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	aq = a4
au:
	if ak != 0 {
		o = ak
		p = ap
		i = aq
		goto c
	}
	cR = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a5 {
		goto aw
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5 + 1
aw:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	o = a6
	p = ap
	i = aq
	goto c
I:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	ak = aX
	al = H
	am = aW
	goto H
J:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	aW = G
	aX = aU
	goto I
ae:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	aU = F
	goto J
U:
	a7 = t + 5883
	goto V
W:
	a8 = 2
	goto X
Y:
	c1 = m.Env.PyObject_GetAttr(m, ar, a9)
	a = m.M
	d = c1
	goto Z
b:
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	P = r
	aD = n
	aE = dm
	goto ad
q:
	cd = m.G1
	Fn3081(m, cd+45447, aC, cd+843)
	a = m.M
	r = 0
	n = c
	goto b
r:
	cc = m.G1
	Fn3081(m, cc+45447, 697, cc+843)
	a = m.M
	r = 0
	n = j
	goto b
a:
	cb = m.G1
	Fn3081(m, cb+45447, 694, cb+843)
	a = m.M
	h = 0
	goto g
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto a
	}
	aB = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		b9 = aB
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8
aA:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ac:
	bl = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36])))
	c8 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c7, at, c8)
	a = m.M
	if v == 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		e = v
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bm + 1
	e = v
K:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G21
	if dc == dd {
		goto aC
	}
	w = e
	bt = b + 68
	q = 0
	bu = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	bv = 0
	c = Fn3071(m, w, bt, bu, bv)
	a = m.M
	if q == bv {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if c == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dg = m.G5
	if p == dg {
		goto aE
	}
	dh = m.G5
	if i == dh {
		goto N
	}
	bC = Fn3264(m, i, o)
	a = m.M
	if 0 <= bC {
		goto aF
	}
	aC = 701
	goto q
aB:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aG
	}
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bn, da)
	a = m.M
	if db == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bo = Fn3084(m, at)
	a = m.M
	if bo == 0 {
		goto r
	}
	e = bo
	goto K
aC:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
aI:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	w = au
	bt = b + 64
	q = av
	bu = 3
	goto aD
d:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		r = b4
		n = c
		goto b
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 + 1
	r = b6
	n = c
	goto b
P:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto d
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = m.G21
	if dk == dl {
		goto aK
	}
	L = b + 68
	l = c
	N = -2147483648
	g = 0
t:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	O = Fn3071(m, l, L, N, aA)
	a = m.M
	if g == aA {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto u
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if O != 0 {
		goto aL
	}
	aC = 705
	goto q
N:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aM:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G21
	if di == dj {
		goto aN
	}
	I = b + 64 | 4
	f = 0
	k = c
	J = -2147483645
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bL = 0
	K = Fn3071(m, k, I, J, bL)
	a = m.M
	if f == bL {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if K != 0 {
		goto aO
	}
	aC = 703
	goto q
aF:
	if bC == 0 {
		goto N
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		r = bD
		n = c
		goto b
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	r = bF
	n = c
	goto b
aN:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bH + 1
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bI + 1
aQ:
	aw = 4
	ax = b + 64
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		I = ax
		f = y
		k = x
		J = aw
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		I = ax
		f = y
		k = x
		J = aw
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = ax
	f = y
	k = x
	J = aw
	goto v
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR == 0 {
		b3 = K
		goto P
	}
	goto d
aK:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bT + 1
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bU + 1
aS:
	ay = 1
	az = b + 64
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		L = az
		l = z
		N = ay
		g = A
		goto t
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		L = az
		l = z
		N = ay
		g = A
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = az
	l = z
	N = ay
	g = A
	goto t
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto d
	}
	b3 = O
	goto P
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, aP, cE, av, aw, aQ, ax, aR, cF, cG, aS, cH, aT, cI, aU int32
	var ay, cJ, W, cK, cL, cM, X, aV, aW, Y, aX, az, aA, aY, cN, aZ int32
	var cO, a0, w, a1, aB, cP, aC, cQ, B, a2, cR, x, cS, a3, a4, a5 int32
	var cT, cU, cV, Z, a6, a7, a8, a9, ba, cW, cX, cY, aD, cZ, aE, C int32
	var bb, c0, c1, bc, c2, aF, c3, D, bd, be, c4, c5, c6, bf, e, c7 int32
	var c8, aa, n, bg, bh, bi, bj, c9, bk, aG, da, bl, bm, o, bn, E int32
	var F, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ab, aH, by, db, ac int32
	var dc, i, dd, de, c, G, bz, bA, bB, df, dg, H, I, bC, bD, aI int32
	var aJ, bE, bF, p, j, ad, ae, y, bG, bH, bI, bJ, bK, dh, di, J int32
	var K, bL, bM, aK, aL, bN, bO, k, q, af, ag, bP, d, bQ, bR, bS int32
	var bT, bU, dj, aM, dk, L, bV, bW, dl, dm, dn, bX, bY, bZ, f, b0 int32
	var g, do, dp, aN, aO, b1, b2, b3, b4, l, r, b5, b6, dq, s, b7 int32
	var ah, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, dr, ds, ci, cj, ck int32
	var cl, N, ai, aj, ak, al, am, cm, cn, an, ao, ap, aq, ar, co, cp int32
	var as, O, P, Q, cq, cr, z, A, cs, R, S, T, U, ct, cu, t int32
	var u, v, cv, cw, cx, cy, h, at, cz, cA, au, cB, cC, V int32
	var dt int64
	_, _, _ = cM, cS, cV
	cD = m.G0
	b = cD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aP = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	dt = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto i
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
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 46799
	cS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a3 = x + 5130
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 1 {
		goto aa
	}
	a4 = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	if l2 < 1 {
		goto ac
	}
	a5 = x + 21920
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	cT = m.G12
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, x+104287, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	a8 = m.G1
	Fn3496(m, a8+46792, 153, a8+2259)
	a = m.M
	V = 0
e:
	m.G0 = b + 80
	return V
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto k
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 0 {
		V = h
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		V = h
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		V = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	V = h
	goto e
f:
	if v == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if u == 0 {
		h = t
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		h = t
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		h = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto b
m:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		t = R
		u = T
		v = U
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		t = R
		u = T
		v = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	t = R
	u = T
	v = U
	goto f
c:
	cs = m.G1
	Fn3496(m, cs+46792, z, cs+2259)
	a = m.M
	R = 0
	S = c
	T = A
	U = y
	goto m
ae:
	z = 160
	A = d
	goto c
g:
	cq = m.G1
	Fn3496(m, cq+46792, as, cq+2259)
	a = m.M
	cr = 0
	if O != 0 {
		R = cr
		S = O
		T = P
		U = Q
		goto m
	}
	t = cr
	u = P
	v = Q
	goto f
C:
	co = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < co {
		as = an
		O = ao
		P = aq
		Q = ar
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cp
	if cp != 0 {
		as = an
		O = ao
		P = aq
		Q = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	as = an
	O = ao
	P = aq
	Q = ar
	goto g
n:
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto D
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	if ak == 0 {
		as = ai
		O = aj
		P = al
		Q = am
		goto g
	}
	an = ai
	ao = aj
	ap = ak
	aq = al
	ar = am
	goto C
o:
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = m.G21
	if do == dp {
		goto af
	}
	l = 0
	r = g
	b5 = b + 64 | 4
	b6 = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	dq = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[44])))
	if s == 0 {
		goto ah
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b7 + 1
ai:
	ah = m.Env.PyObject_Vectorcall(m, r, b5, b6, s)
	a = m.M
	if l == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto E
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if ah != 0 {
		goto aj
	}
	z = 159
	A = d
	goto c
a:
	b0 = m.G1
	Fn3496(m, b0+46792, f, b0+2259)
	a = m.M
	h = 0
	goto b
q:
	by = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db
	ac = 156
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	i = Fn3493(m, dc, b+64, 1)
	a = m.M
	if i == 0 {
		f = ac
		goto a
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[42])))
	c = Fn3494(m, i, de)
	a = m.M
	if c == 0 {
		goto ak
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
al:
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = m.G21
	if df == dg {
		goto am
	}
	p = c
	j = 0
	ad = b + 68
	ae = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	y = Fn3502(m, p, ad, ae)
	a = m.M
	if j == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if y != 0 {
		goto an
	}
	z = 157
	A = 0
	goto c
u:
	bc = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40])))
	aF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aF, c3)
	a = m.M
	if D == 0 {
		goto ao
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd + 1
	e = D
I:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = m.G21
	if c7 != c8 {
		goto ap
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
ar:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c9 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[44])))
	if bk == 0 {
		goto as
	}
	bm = b + 64
	o = bk
	bn = 2
	E = aa
	F = n
at:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 1
au:
	bp = m.Env.PyObject_Vectorcall(m, E, bm, bn, o)
	a = m.M
	if F == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if bp != 0 {
		h = bp
		goto b
	}
	f = 155
	goto a
M:
	if 1073741823 < aE {
		goto N
	}
	bb = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c0 = m.G5
	if C == c0 {
		goto q
	}
	goto u
av:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto O
	}
	cW = m.G16
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, ba, cX)
	a = m.M
	if cY != 0 {
		goto aw
	}
	f = 154
	goto a
ax:
	a9 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	aE = a9
	C = B
	goto M
h:
	a1 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[40])))
	aC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cP, aC, cQ)
	a = m.M
	if B == 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a2 < 1073741824 {
		goto ax
	}
	cR = m.G5
	if B != cR {
		goto u
	}
	goto q
z:
	switch l2 + -1 {
	case 0:
		az = 0
		goto P
	case 1:
		goto ay
	default:
		goto X
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
A:
	cF = m.G1
	cG = Fn3552(m, l3, l1+l2<<2, b+64, b+56, l2, av, cF+46799)
	a = m.M
	if cG < 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS != 0 {
		ay = aS
		goto az
	}
	cH = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aT {
		goto aA
	}
	cI = m.G10
	*(*int32)(unsafe.Add(a, uint32(cI))) = aT + 1
aA:
	aU = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	ay = aU
az:
	if l2 != 0 {
		w = ay
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cJ != 0 {
		w = ay
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 46799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 104833
	cK = m.G12
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, W+104287, b+32)
	a = m.M
	goto i
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aR + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	goto A
W:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto B
P:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aY + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	if az != 0 {
		w = az
		goto h
	}
	cN = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aZ {
		goto aE
	}
	cO = m.G10
	*(*int32)(unsafe.Add(a, uint32(cO))) = aZ + 1
aE:
	a0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	w = a0
	goto h
ay:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	az = Y
	goto P
Y:
	a3 = x + 5883
	goto Z
aa:
	a4 = 1
	goto ab
ac:
	a5 = x + 104833
	goto ad
O:
	aD = Fn3510(m, aC)
	a = m.M
	if aD != 0 {
		goto aG
	}
	f = 154
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cZ
	C = aD
	goto M
N:
	c1 = m.G5
	if C == c1 {
		goto q
	}
	goto u
ao:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto Q
	}
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, be, c5)
	a = m.M
	if c6 != 0 {
		goto aH
	}
	f = 155
	goto a
Q:
	bf = Fn3510(m, aF)
	a = m.M
	if bf != 0 {
		e = bf
		goto I
	}
	f = 155
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
w:
	aH = 0
	N = aa
	ai = 155
	aj = 0
	ak = aH
	al = aH
	am = aH
	goto n
aI:
	ab = 0
	N = e
	ai = 155
	aj = ab
	ak = ab
	al = ab
	am = ab
	goto n
as:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto w
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	da = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[44])))
	if bl == aG {
		goto aI
	}
	bm = b + 68
	o = bl
	bn = -2147483647
	E = e
	F = aG
	goto at
ak:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		f = ac
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		f = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = ac
	goto a
am:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
aK:
	aI = 2
	aJ = b + 64
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		p = H
		j = I
		ad = aJ
		ae = aI
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		p = H
		j = I
		ad = aJ
		ae = aI
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = H
	j = I
	ad = aJ
	ae = aI
	goto s
an:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aL:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = m.G21
	if dh == di {
		goto aM
	}
	k = 0
	q = c
	af = b + 68
	ag = -2147483648
x:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	d = Fn3502(m, q, af, ag)
	a = m.M
	if k == bP {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if d != 0 {
		goto aN
	}
	z = 158
	A = 0
	goto c
aM:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bM + 1
aP:
	aK = 1
	aL = b + 64
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		k = K
		q = J
		af = aL
		ag = aK
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		k = K
		q = J
		af = aL
		ag = aK
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = K
	q = J
	af = aL
	ag = aK
	goto x
aN:
	bU = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[40])))
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[45])))
	dk = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aM, dk)
	a = m.M
	if L == 0 {
		goto aQ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		g = L
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bV + 1
	g = L
	goto o
aQ:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto S
	}
	dl = m.G16
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bW, dm)
	a = m.M
	if dn != 0 {
		goto aR
	}
	z = 159
	A = d
	goto c
S:
	bX = Fn3510(m, aM)
	a = m.M
	if bX != 0 {
		g = bX
		goto o
	}
	z = 159
	A = d
	goto c
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
af:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b1 + 1
aS:
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b2 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b2 + 1
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	l = aO
	r = aN
	b5 = b + 64
	b6 = 3
	goto ag
ah:
	cl = 159
	if l == 0 {
		an = cl
		ao = c
		ap = r
		aq = d
		ar = y
		goto C
	}
	N = l
	ai = cl
	aj = c
	ak = r
	al = d
	am = y
	goto n
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
aU:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ci = m.Env.PyObject_VectorcallMethod(m, ds, b+64, int32(-2147483647), ch)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if ci == 0 {
		goto ae
	}
	R = ci
	S = c
	T = d
	U = y
	goto m
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, co, b, aw, K, ax, aa, ay, ab, az, ac, aA, cp, aB, cq, ad int32
	var aC, ae, aD, af, aE, L, cr, cs, ct, cu, aF, cv, aG, aH, ag, ah int32
	var cw, ai, aj, s, t, cx, cy, cz, cA, aI, o, p, aJ, aK, j, aL int32
	var cB, ak, cC, B, aM, aN, cD, cE, cF, aO, k, cG, cH, al, am, aP int32
	var aQ, aR, aS, C, aT, u, aU, c, aV, aW, aX, aY, aZ, a0, a1, cI int32
	var an, cJ, D, a2, a3, cK, cL, cM, a4, l, cN, cO, ao, ap, a5, a6 int32
	var a7, a8, a9, E, v, ba, d, bb, bc, bd, be, bf, bg, bh, aq, cP int32
	var bi, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, N, bj, h, bk int32
	var c1, c2, w, ar, bl, bm, bn, c3, c4, c5, c6, c7, c8, c9, da, bo int32
	var bp, db, x, y, bq, br, dc, dd, q, bs, bt, bu, bv, bw, bx, O int32
	var P, by, bz, bA, bB, bC, bD, bE, bF, i, as, de, bG, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, Q, bH, n, at, dq, dr, ds, bI int32
	var dt, du, bJ, bK, bL, bM, bN, F, G, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, dv, dw, H, bY, bZ, b0, au, b1, b2, b3, R, S, e int32
	var f, g, b4, z, r, A, b5, b6, b7, b8, T, b9, ca, U, cb, cc int32
	var V, cd, ce, I, W, dx, dy, dz, X, cf, cg, Y, ch, ci, Z, cj int32
	var ck, cl, J int32
	var dA, dB, dC, dD, cm, cn int64
	var dE float64
	_, _ = ct, dz
	av = 0
	co = m.G0
	b = co - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	dA = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	if l3 == av {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto s
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 7263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21920
	cr = m.G12
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, L+104287, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	cl = m.G1
	Fn3622(m, cl+7249, 335, cl+2194)
	a = m.M
	J = 0
f:
	m.G0 = b + 112
	return J
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 7263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21920
	dx = m.G12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+104287, b+32)
	a = m.M
	goto d
V:
	I = t + 2
	goto b
W:
	I = t + 3
	goto b
X:
	I = l2 + ah
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
Z:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[49])))
	ak = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[50])))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ak, cC)
	a = m.M
	if B == 0 {
		goto aa
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		k = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
	k = B
v:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cH = m.G21
	if cG == cH {
		goto ab
	}
	C = k
	aT = b + 84
	u = 0
	aU = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	c = Fn3608(m, C, aT, aU)
	a = m.M
	if u == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if c == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	a1 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[49])))
	an = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[50])))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cI, an, cJ)
	a = m.M
	if D == 0 {
		goto ad
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		l = D
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	l = D
y:
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cO = m.G21
	if cN == cO {
		goto ae
	}
	a9 = b + 84
	E = l
	v = 0
	ba = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	d = Fn3608(m, E, a9, ba)
	a = m.M
	if v == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if d == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bh = Fn3763(m, d, c)
	a = m.M
	if 0 <= bh {
		goto ag
	}
	e = d
	f = c
	g = 340
a:
	b4 = m.G1
	Fn3622(m, b4+7249, g, b4+2194)
	a = m.M
	z = e
	r = 0
	A = f
p:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		J = r
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		J = r
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		J = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	J = r
	goto f
D:
	aG = 3
	aH = l2 & aG
	if aH == aG {
		aj = l2
		goto ah
	}
	ag = b + 56 + l2<<2
	ah = 0
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cw == 0 {
		goto X
	}
	ai = ah + 1
	if aH^ai != 3 {
		ag = ag + 4
		ah = ai
		goto ai
	}
	aj = l2 + ai
ah:
	if uint32(l2) < 3 {
		goto g
	}
	s = b + 56 + aj<<2
	t = aj
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if cx == 0 {
		I = t
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cy != 0 {
		goto ak
	}
	I = t + 1
	goto b
S:
	cu = m.G1
	aF = 0
	cv = Fn3708(m, l3, ax, b+80, b+56, l2, K, cu+7263, aF)
	a = m.M
	if cv < aF {
		goto d
	}
	goto D
s:
	if l2 != 3 {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	goto g
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	cp = m.G1
	aB = 0
	cq = Fn3708(m, l3, ax, b+80, b+56, l2, K, cp+7263, aB)
	a = m.M
	if cq < aB {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto D
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto t
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto u
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cz == 0 {
		goto V
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cA == 0 {
		goto W
	}
	aI = t + 4
	if aI != 3 {
		s = s + 16
		t = aI
		goto aj
	}
	goto g
m:
	e = o
	f = p
	g = 338
	goto a
aa:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ar
	}
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aN, cE)
	a = m.M
	if cF == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aO = Fn3625(m, ak)
	a = m.M
	if aO == 0 {
		goto m
	}
	k = aO
	goto v
ab:
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ + 1
at:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	C = al
	aT = b + 80
	u = am
	aU = 2
	goto ac
o:
	e = o
	f = c
	g = 339
	goto a
ad:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto au
	}
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, a3, cL)
	a = m.M
	if cM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a4 = Fn3625(m, an)
	a = m.M
	if a4 == 0 {
		goto o
	}
	l = a4
	goto y
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a5 + 1
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	a9 = b + 80
	E = ao
	v = ap
	ba = 2
	goto af
ag:
	if bh == 0 {
		goto ax
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G27
	if aq != cP {
		goto ay
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		i = c
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
	i = c
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	de = m.G27
	if as != de {
		goto az
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		n = d
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bG + 1
	n = d
H:
	at = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	dt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	du = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bK = 25
	bL = 31
	bM = 2
	bN = 7
	F = Fn3732(m, b+80, 5, dt+du+26, bJ<<(uint(bK)%32)>>(uint(bL)%32)+int32(uint32(bJ)>>(uint(bM)%32))&bN|(bI<<(uint(bK)%32)>>(uint(bL)%32)+int32(uint32(bI)>>(uint(bM)%32))&bN))
	a = m.M
	if F != 0 {
		goto aA
	}
	G = n
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bQ = 341
	if G == 0 {
		e = d
		f = c
		g = bQ
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		e = d
		f = c
		g = bQ
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	bT = 341
	if bS == 0 {
		R = bT
		S = G
		goto h
	}
	e = d
	f = c
	g = bT
	goto a
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = d
	f = c
	g = R
	goto a
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bj + 1
aC:
	h = Fn3750(m, d, c)
	a = m.M
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c1 = m.G28
	c2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[54])))
	if bk != c1 {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ar&1 == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		y = w
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
	y = w
J:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	q = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bw = 342
	if q == 0 {
		e = d
		f = c
		g = bw
		goto a
	}
	bx = 0
	O = Fn3720(m, c, q, bx)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if O == bx {
		goto aF
	}
	if 1073741823 < P {
		z = d
		r = O
		A = c
		goto p
	}
	by = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		z = d
		r = O
		A = c
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = d
	r = O
	A = c
	goto p
ay:
	cQ = m.G28
	if aq != cQ {
		goto aG
	}
	cR = m.G28
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = cT
N:
	if N != 0 {
		i = N
		goto G
	}
	e = d
	f = c
	g = 341
	goto a
aG:
	cU = m.G29
	if aq == cU {
		cV = m.G29
		cW = *(*int32)(unsafe.Add(a, uint32(cV)+44))
		cX = m.T0[cW].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		N = cX
		goto N
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[56])))
	c0 = m.Env.PyObject_Format(m, c, cZ)
	a = m.M
	N = c0
	goto N
i:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if bD <= 1073741823 {
		goto aH
	}
	e = d
	f = c
	g = 342
	goto a
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto i
c:
	if x == 0 {
		goto aI
	}
	y = x
	goto J
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bm != 0 {
		goto aK
	}
	bp = bo
aL:
	db = m.Env.PyLong_FromLong(m, bp+1)
	a = m.M
	x = db
	goto c
aD:
	c8 = m.G29
	if bk != c8 {
		goto aM
	}
	dE = *(*float64)(unsafe.Add(a, uint32(h)+8))
	c9 = m.Env.PyFloat_FromDouble(m, base.F64_add(dE, float64(1)))
	a = m.M
	x = c9
	goto c
aE:
	bm = ar & 2
	bn = int32(uint32(ar) >> 3)
	if bn == 1 {
		goto aJ
	}
	if bn != 2 {
		goto aN
	}
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	cm = dC<<30 | dD
	if bm != 0 {
		goto aO
	}
	cn = cm
aP:
	c3 = m.Env.PyLong_FromLongLong(m, cn+1)
	a = m.M
	x = c3
	goto c
aN:
	c4 = m.G28
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+48))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, h, w)
	a = m.M
	x = c7
	goto c
aO:
	cn = 0 - cm
	goto aP
aM:
	da = m.Env.PyNumber_Add(m, h, w)
	a = m.M
	x = da
	goto c
aK:
	bp = 0 - bo
	goto aL
aF:
	if 1073741823 < P {
		e = d
		f = c
		g = bw
		goto a
	}
	bz = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	bA = 342
	if bz == 0 {
		R = bA
		S = q
		goto h
	}
	e = d
	f = c
	g = bA
	goto a
aH:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	bF = 342
	if bE != 0 {
		e = d
		f = c
		g = bF
		goto a
	}
	R = bF
	S = j
	goto h
aA:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	dv = m.G22
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	H = Fn3608(m, dw, b+76, -2147483647)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	b0 = 341
	if H == 0 {
		e = d
		f = c
		g = b0
		goto a
	}
	au = 0
	Fn3655(m, H, au, au, au)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b1 {
		e = d
		f = c
		g = b0
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b2
	b3 = 341
	if b2 != 0 {
		e = d
		f = c
		g = b3
		goto a
	}
	R = b3
	S = H
	goto h
az:
	df = m.G28
	if as != df {
		goto aQ
	}
	dg = m.G28
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
	di = m.T0[dh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = di
R:
	bH = 0
	if Q == bH {
		G = bH
		goto aB
	}
	n = Q
	goto H
aQ:
	dj = m.G29
	if as == dj {
		dk = m.G29
		dl = *(*int32)(unsafe.Add(a, uint32(dk)+44))
		dm = m.T0[dl].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = dm
		goto R
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[56])))
	dp = m.Env.PyObject_Format(m, d, do)
	a = m.M
	Q = dp
	goto R
}
func Fn4893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, U, cb, G, al, V, am, W, an, X, ao, Y, ap, cc, cd int32
	var Z, aq, aa, ar, ab, as, ac, at, H, ce, cf, cg, ch, ci, au, av int32
	var ad, aw, ae, cj, ax, ay, af, k, l, ck, cl, cm, cn, az, aA, aB int32
	var I, s, ag, co, cp, cq, aC, aD, i, cr, cs, aE, aF, aG, aH, ct int32
	var cu, aI, cv, cw, t, aJ, aK, aL, cx, aM, cy, aN, cz, cA, e, aO int32
	var aP, cB, ah, cC, u, aQ, aR, cD, cE, cF, aS, d, cG, cH, aT, cI int32
	var aU, cJ, aV, aW, aX, aY, cK, aZ, a0, cL, cM, a1, cN, a2, a3, cO int32
	var a4, a5, cP, a6, cQ, a7, cR, a8, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, v, ai, c2, a9, c3, w, J, ba, f, bb, bc, c4, c5, c6 int32
	var c7, c8, bd, aj, ak, be, bf, bg, c9, da, bh, db, dc, x, bi, bj int32
	var bk, dd, de, df, dg, n, bl, dh, di, g, bm, bn, bo, dj, dk, dl int32
	var dm, y, bp, bq, br, bs, bt, bu, dn, do, bv, dp, o, bw, dq, dr int32
	var h, bx, by, bz, ds, dt, bA, du, dv, dw, dx, dy, dz, z, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, dA, dB, dC, dD, bL, bM, j, A int32
	var B, bN, bO, C, D, bP, bQ, p, q, c, bR, r, K, bS, bT, L int32
	var bU, bV, N, bW, bX, O, bY, bZ, E, P, dE, dF, dG, Q, b0, b1 int32
	var R, b2, b3, S, b4, b5, T, b6, b7, b8, F int32
	var b9, dH, dI int64
	_, _, _, _, _ = cg, c0, dx, dD, dG
	ca = m.G0
	b = ca - 160
	m.G0 = b
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	U = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	dH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	if l3 == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto u
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 16789
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 21920
	ce = m.G12
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+104287, b+48)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if R == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if S == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if T == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	b8 = m.G1
	Fn4766(m, b8+16775, 470, b8+922)
	a = m.M
	F = 0
f:
	m.G0 = b + 160
	return F
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Q == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 16789
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 21920
	dE = m.G12
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, P+104287, b+80)
	a = m.M
	goto d
S:
	E = l + 2
	goto b
T:
	E = l + 3
	goto b
g:
	aB = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[60])))
	s = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	co = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61])))
	cq = m.Env.PyObject_GetOptionalAttr(m, co, cp, b+112)
	a = m.M
	if cq != 0 {
		goto U
	}
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aC {
		i = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aC + 1
	i = I
y:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[60])))
	aE = m.Env.PySequence_Contains(m, i, cs)
	a = m.M
	if 0 <= aE {
		goto V
	}
	j = i
	A = 0
	B = 471
h:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	C = A
	D = B
W:
	if C == 0 {
		c = D
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		c = D
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		c = D
		goto a
	}
	p = C
	q = D
c:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
a:
	bR = m.G1
	Fn4766(m, bR+16775, c, bR+922)
	a = m.M
	r = 0
A:
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if K == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if L == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if N == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if O == 0 {
		F = r
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		F = r
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		F = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = r
	goto f
B:
	au = 0
	av = (au - l2) & 3
	if av == au {
		af = l2
		goto X
	}
	ad = b + 144 + l2<<2
	aw = av
	ae = l2
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cj == 0 {
		E = ae
		goto b
	}
	ax = ae + 1
	ay = aw + -1
	if ay != 0 {
		ad = ad + 4
		aw = ay
		ae = ax
		goto Y
	}
	af = ax
X:
	if uint32(l2+-1) < 3 {
		goto g
	}
	k = b + 144 + af<<2
	l = af
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if ck == 0 {
		E = l
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if cl != 0 {
		goto aa
	}
	E = l + 1
	goto b
P:
	ch = m.G1
	ci = Fn4845(m, l3, al, b+112, b+144, l2, G, ch+16789)
	a = m.M
	if ci < 0 {
		goto d
	}
	goto B
u:
	if l2 != 4 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	goto g
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	cc = m.G1
	cd = Fn4845(m, l3, al, b+112, b+144, l2, G, cc+16789)
	a = m.M
	if cd < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto B
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	goto v
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	goto w
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	goto x
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if cm == 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if cn == 0 {
		goto T
	}
	az = 4
	aA = l + az
	if aA != az {
		k = k + 16
		l = aA
		goto Z
	}
	goto g
U:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD != 0 {
		i = aD
		goto y
	}
	c = 471
	goto a
V:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if aE != 0 {
		goto aj
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	aI = 472
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	t = Fn4772(m, cw, b+116, -2147483647)
	a = m.M
	if t == aH {
		c = aI
		goto a
	}
	Fn4865(m, t, 0)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		c = aI
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	aL = 472
	if aK == 0 {
		p = t
		q = aL
		goto c
	}
	c = aL
	goto a
aj:
	cx = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[63])))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aN == 0 {
		goto ak
	}
	cz = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, ag, aM)
	a = m.M
	e = cz
al:
	aO = 473
	if e == 0 {
		c = aO
		goto a
	}
	aP = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[64])))
	ah = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[65])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ah, cC)
	a = m.M
	if u == 0 {
		goto am
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		d = u
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
	d = u
D:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G28
	if cG != cH {
		goto an
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G28
	if aT != cI {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aU) {
		goto ao
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = cJ * (1 - aU&3)
	if aV != 0 {
		goto ap
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW <= 1073741823 {
		goto aq
	}
	f = e
r:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	c4 = m.G9
	if f == c4 {
		goto F
	}
	c5 = m.G10
	if f == c5 {
		goto F
	}
	c6 = m.G5
	if f != c6 {
		goto ar
	}
F:
	c7 = m.G9
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = c8
	be = base.B2i32(f == c7)
as:
	if 1073741823 < ak {
		goto G
	}
	bf = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if be != 0 {
		goto at
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	bh = 474
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	x = Fn4772(m, dc, b+116, -2147483647)
	a = m.M
	if x == bg {
		c = bh
		goto a
	}
	Fn4865(m, x, 0)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		c = bh
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	bk = 474
	if bj == 0 {
		p = x
		q = bk
		goto c
	}
	c = bk
	goto a
ak:
	cA = m.Env.PyObject_GetAttr(m, ag, aM)
	a = m.M
	e = cA
	goto al
H:
	j = e
	A = 0
	B = 473
	goto h
am:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto au
	}
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aR, cE)
	a = m.M
	if cF == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aS = Fn4790(m, ah)
	a = m.M
	if aS == 0 {
		goto H
	}
	d = aS
	goto D
s:
	if 1073741823 < J {
		f = w
		goto r
	}
	ba = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		f = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = w
	goto r
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = d
	J = c3
	goto s
t:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = ai
	J = c2
	goto s
i:
	if v != 0 {
		ai = v
		goto t
	}
	j = e
	A = d
	B = 473
	goto h
an:
	c1 = m.Env.PyNumber_And(m, e, d)
	a = m.M
	v = c1
	goto i
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if a4 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	if a5 == 0 {
		goto j
	}
	cP = m.G37
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	if cP != a6 {
		v = a6
		goto i
	}
	cQ = m.G37
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < a7 {
		goto j
	}
	cR = m.G37
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = a8
	if a8 != 0 {
		goto j
	}
	cS = m.G37
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 38
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	cY = m.G12
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, cX+104678, b)
	a = m.M
	j = e
	A = d
	B = 473
	goto h
J:
	cN = m.G28
	a2 = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	if a2 == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	if a3 == 0 {
		goto q
	}
	cO = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	v = cO
	goto i
ao:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cM&1 == 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 < 1073741824 {
		a9 = a1
		goto I
	}
	ai = d
	goto t
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aY) {
		goto J
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = cK * (1 - aY&3)
	if aZ != 0 {
		goto av
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a0 {
		ai = d
		goto t
	}
	a9 = a0
	goto I
aq:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	w = e
	J = aX
	goto s
av:
	cL = m.Env.PyLong_FromSsize_t(m, aZ&aV)
	a = m.M
	v = cL
	goto i
aw:
	if 1073741823 < aj {
		c = aO
		goto a
	}
	bL = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	bM = 473
	if bL != 0 {
		c = bM
		goto a
	}
	p = f
	q = bM
	goto c
ar:
	bd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd < 0 {
		goto aw
	}
	ak = aj
	be = bd
	goto as
at:
	dd = m.G5
	if s == dd {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de)+87)))
	if df&1 != 0 {
		goto ax
	}
	dg = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[67])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bl + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	g = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483646), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	if g != 0 {
		goto az
	}
	c = 478
	goto a
aA:
	bK = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dA
	dB = m.G12
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bK+21685, b+16)
	a = m.M
	j = g
	A = 0
	B = 478
	goto h
K:
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		r = bH
		goto A
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	r = bJ
	goto A
ax:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[69])))
	bv = Fn4878(m, s, do)
	a = m.M
	if 0 <= bv {
		goto aB
	}
	c = 479
	goto a
az:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dj = m.G27
	if bo == dj {
		goto aC
	}
	dk = m.G5
	if g != dk {
		goto aA
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	dl = m.G12
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	y = Fn4772(m, dm, b+116, -2147483647)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	br = 477
	if y == 0 {
		c = br
		goto a
	}
	Fn4865(m, y, 0)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		c = br
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	bu = 477
	if bt == 0 {
		p = y
		q = bu
		goto c
	}
	c = bu
	goto a
aB:
	if bv == 0 {
		goto K
	}
	dp = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[67])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bw + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	h = m.Env.PyObject_VectorcallMethod(m, dr, b+112, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	if h == 0 {
		c = 481
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = m.G27
	if bz == ds {
		goto aE
	}
	dt = m.G5
	if h != dt {
		bA = m.G1
		du = *(*int32)(unsafe.Add(a, uint32(bz)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA + 22063
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
		dv = m.G12
		dw = *(*int32)(unsafe.Add(a, uint32(dv)))
		dx = m.Env.PyErr_Format(m, dw, bA+21685, b+32)
		a = m.M
		C = h
		D = 481
		goto W
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	dy = m.G22
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	z = Fn4772(m, dz, b+116, -2147483647)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	bD = 480
	if z == 0 {
		c = bD
		goto a
	}
	Fn4865(m, z, 0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		c = bD
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	bG = 480
	if bF == 0 {
		p = z
		q = bG
		goto c
	}
	c = bG
	goto a
}
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, x, cf, T, U, ah, V, ai, W, aj, cg, ch, ak, ci, y int32
	var al, r, am, cj, z, an, s, ao, ck, A, ap, t, cl, X, cm, Y int32
	var cn, Z, aq, aa, ar, ab, as, co, B, at, cp, C, au, cq, D, av int32
	var E, cr, cs, ct, n, o, p, cu, aw, ax, c, cv, ay, cw, cx, u int32
	var az, aA, cy, cz, cA, cB, cC, aB, cD, aC, cE, aD, cF, cG, aE, cH int32
	var aF, cI, aG, cJ, cK, aH, cL, aI, cM, aJ, cN, cO, aK, cP, aL, cQ int32
	var aM, cR, cS, aN, f, cT, aO, cU, aP, cV, cW, aQ, aR, aS, aT, aU int32
	var aV, cX, aW, cY, cZ, aX, aY, aZ, a0, c0, a1, c1, c2, a2, a3, a4 int32
	var a5, c3, a6, c4, c5, a7, a8, a9, ba, c6, bb, c7, c8, bc, bd, c9 int32
	var da, e, db, dc, ac, ad, be, bf, bg, bh, bi, v, ae, bj, g, bk int32
	var bl, dd, bm, de, bn, df, dg, bo, bp, bq, h, dh, br, di, bs, dj int32
	var dk, bt, bu, bv, i, dl, bw, dm, bx, dn, do, by, bz, bA, j, dp int32
	var bB, dq, bC, dr, ds, bD, bE, bF, dt, bG, du, bH, dv, dw, bI, bJ int32
	var bK, bL, k, l, bM, bN, d, bO, q, F, bP, bQ, G, bR, bS, H int32
	var bT, bU, I, bV, bW, J, bX, bY, K, bZ, b0, af, L, dx, dy, dz int32
	var N, b1, b2, O, b3, b4, P, b5, b6, Q, b7, b8, R, b9, ca, S int32
	var cb, cc, cd, w int32
	var ag, dA, dB, dC int64
	_, _ = ct, dz
	ce = m.G0
	b = ce - 128
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	x = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	dA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	if l3 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto f
	}
	if T == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21920
	cr = m.G12
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+104287, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto h
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	cd = m.G1
	Fn6260(m, cd+76004, 139, cd+1307)
	a = m.M
	w = 0
d:
	m.G0 = b + 128
	return w
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21920
	dx = m.G12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, L+104287, b+32)
	a = m.M
	goto f
b:
	cu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[76])))
	if cv == 0 {
		goto v
	}
	ay = 148
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[89])))
	u = Fn6256(m, cx)
	a = m.M
	if u == 0 {
		d = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cy = m.G5
	if u != cy {
		goto v
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[90])))
	cB = m.G40
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aB = 0
	Fn6301(m, cC, cA, aB, aB)
	a = m.M
	d = ay
a:
	bO = m.G1
	Fn6260(m, bO+76004, d, bO+1307)
	a = m.M
	q = 0
x:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		w = q
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		w = q
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = q
	goto d
r:
	if l2 != 3 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	co = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[74])))
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	cp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[74])))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	cq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[75])))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	n = B
	o = C
	p = D
	goto b
s:
	cg = m.G1
	ch = Fn6365(m, l3, l1+l2<<2, b+64, b+96, l2, T, cg+80351)
	a = m.M
	if ch < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		r = ak
		goto N
	}
	ci = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[74])))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	r = y
N:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		s = am
		goto P
	}
	cj = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[74])))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	s = z
P:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao != 0 {
		t = ao
		goto R
	}
	ck = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[75])))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	t = A
R:
	if 2 < uint32(l2) {
		n = r
		o = s
		p = t
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cl != 0 {
		goto T
	}
	af = l2
	goto l
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	goto t
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	goto u
T:
	X = l2 + 1
	if X == 3 {
		n = r
		o = s
		p = t
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+96+X<<2)))
	if cm == 0 {
		af = X
		goto l
	}
	Y = l2 + 2
	if Y == 3 {
		n = r
		o = s
		p = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if cn == 0 {
		af = Y
		goto l
	}
	n = r
	o = s
	p = t
	goto b
v:
	cD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[77])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if aD == 0 {
		goto X
	}
	cF = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, ax)
	a = m.M
	aE = cF
Y:
	if 0 <= aE {
		goto Z
	}
	d = 149
	goto a
X:
	cG = m.Env.PyObject_SetAttr(m, c, aC, ax)
	a = m.M
	aE = cG
	goto Y
Z:
	cH = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[78])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aG == 0 {
		goto aa
	}
	cJ = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, aw)
	a = m.M
	aH = cJ
ab:
	if 0 <= aH {
		goto ac
	}
	d = 150
	goto a
aa:
	cK = m.Env.PyObject_SetAttr(m, c, aF, aw)
	a = m.M
	aH = cK
	goto ab
ac:
	cL = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[79])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if aJ == 0 {
		goto ad
	}
	cN = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, n)
	a = m.M
	aK = cN
ae:
	if 0 <= aK {
		goto af
	}
	d = 151
	goto a
ad:
	cO = m.Env.PyObject_SetAttr(m, c, aI, n)
	a = m.M
	aK = cO
	goto ae
af:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[80])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if aM == 0 {
		goto ag
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, o)
	a = m.M
	aN = cR
ah:
	if 0 <= aN {
		goto ai
	}
	d = 152
	goto a
ag:
	cS = m.Env.PyObject_SetAttr(m, c, aL, o)
	a = m.M
	aN = cS
	goto ah
ai:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		d = 153
		goto a
	}
	cT = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[81])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if aP == 0 {
		goto aj
	}
	cV = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, f)
	a = m.M
	aQ = cV
ak:
	if 0 <= aQ {
		goto al
	}
	k = f
	l = 153
e:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		d = l
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = l
	goto a
aj:
	cW = m.Env.PyObject_SetAttr(m, c, aO, f)
	a = m.M
	aQ = cW
	goto ak
al:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[82])))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[83])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if aW == 0 {
		goto am
	}
	cY = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, aU)
	a = m.M
	aX = cY
an:
	if 0 <= aX {
		goto ao
	}
	d = 154
	goto a
am:
	cZ = m.Env.PyObject_SetAttr(m, c, aV, aU)
	a = m.M
	aX = cZ
	goto an
ao:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[82])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if a1 == 0 {
		goto ap
	}
	c1 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, aZ)
	a = m.M
	a2 = c1
aq:
	if 0 <= a2 {
		goto ar
	}
	d = 155
	goto a
ap:
	c2 = m.Env.PyObject_SetAttr(m, c, a0, aZ)
	a = m.M
	a2 = c2
	goto aq
ar:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[85])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[86])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if a6 == 0 {
		goto as
	}
	c4 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = c4
at:
	if 0 <= a7 {
		goto au
	}
	d = 156
	goto a
as:
	c5 = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = c5
	goto at
au:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[85])))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c6)+76))
	if bb == 0 {
		goto av
	}
	c7 = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, a9)
	a = m.M
	bc = c7
aw:
	if 0 <= bc {
		goto ax
	}
	d = 157
	goto a
av:
	c8 = m.Env.PyObject_SetAttr(m, c, ba, a9)
	a = m.M
	bc = c8
	goto aw
ax:
	bd = 158
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[88])))
	e = Fn6256(m, da)
	a = m.M
	if e == 0 {
		d = bd
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G21
	if db == dc {
		goto ay
	}
	bi = b + 68
	v = e
	ae = 0
	bj = -2147483648
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	g = Fn6267(m, v, bi, bj)
	a = m.M
	Fn6246(m, ae)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if g == 0 {
		d = bd
		goto a
	}
	dd = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[91])))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bn == 0 {
		goto aA
	}
	df = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, g)
	a = m.M
	bo = df
aB:
	if 0 <= bo {
		goto aC
	}
	k = g
	l = 158
	goto e
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
aD:
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf + 1
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bi = b + 64
	v = ac
	ae = ad
	bj = 1
	goto az
aA:
	dg = m.Env.PyObject_SetAttr(m, c, bm, g)
	a = m.M
	bo = dg
	goto aB
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h == 0 {
		d = 159
		goto a
	}
	dh = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[92])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(di)+76))
	if bs == 0 {
		goto aF
	}
	dj = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, h)
	a = m.M
	bt = dj
aG:
	if 0 <= bt {
		goto aH
	}
	k = h
	l = 159
	goto e
aF:
	dk = m.Env.PyObject_SetAttr(m, c, br, h)
	a = m.M
	bt = dk
	goto aG
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i == 0 {
		d = 160
		goto a
	}
	dl = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[93])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+76))
	if bx == 0 {
		goto aI
	}
	dn = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, i)
	a = m.M
	by = dn
aJ:
	if 0 <= by {
		goto aK
	}
	k = i
	l = 160
	goto e
aI:
	do = m.Env.PyObject_SetAttr(m, c, bw, i)
	a = m.M
	by = do
	goto aJ
aK:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		d = 161
		goto a
	}
	dp = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[94])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dq)+76))
	if bC == 0 {
		goto aL
	}
	dr = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, j)
	a = m.M
	bD = dr
aM:
	if 0 <= bD {
		goto aN
	}
	k = j
	l = 161
	goto e
aL:
	ds = m.Env.PyObject_SetAttr(m, c, bB, j)
	a = m.M
	bD = ds
	goto aM
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	dt = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[95])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bH == 0 {
		goto aO
	}
	dv = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, p)
	a = m.M
	bI = dv
aP:
	if 0 <= bI {
		goto aQ
	}
	d = 162
	goto a
aO:
	dw = m.Env.PyObject_SetAttr(m, c, bG, p)
	a = m.M
	bI = dw
	goto aP
aQ:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		q = bJ
		goto x
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	q = bL
	goto x
}
func Fn6397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cq, b, cr, ad, ae, aE, cs, ct, w, N, cu, cv, cw, O, aF int32
	var c, cx, aG, cy, aH, cz, P, cA, cB, cC, aI, aJ, cD, q, cE, aK int32
	var cF, aL, cG, cH, B, aM, aN, aO, aP, cI, cJ, Q, cK, aQ, cL, cM int32
	var d, cN, aR, cO, aS, cP, cQ, r, cR, aT, cS, aU, cT, cU, x, aV int32
	var aW, aX, aY, cV, af, cW, G, aZ, a0, cX, cY, cZ, a1, i, c0, a2 int32
	var c1, a3, c2, c3, s, c4, a4, c5, a5, c6, c7, C, a6, a7, c8, c9 int32
	var ag, ah, a8, a9, ba, bb, D, H, bc, bd, ai, be, bf, bg, bh, bi int32
	var bj, g, da, db, bk, R, bl, dc, bm, dd, de, df, aj, S, bn, bo int32
	var bp, bq, br, bs, dg, bt, dh, di, f, dj, bu, dk, bv, dl, dm, j int32
	var dn, do, bw, T, bx, dp, by, dq, dr, ds, ak, U, bz, bA, bB, bC int32
	var bD, bE, dt, bF, du, bG, dv, dw, e, dx, bH, dy, bI, dz, dA, t int32
	var bJ, al, dB, bK, dC, bL, dD, dE, E, bM, bN, dF, bO, dG, bP, dH int32
	var dI, u, am, dJ, bQ, dK, bR, dL, dM, V, bS, bT, h, dN, dO, bU int32
	var W, bV, dP, bW, dQ, dR, dS, an, X, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, ao, ap, aq, cb, ar, as, at, au, av int32
	var aw, ax, ay, az, Y, aA, aB, cc, cd, aC, k, l, n, o, p, ce int32
	var cf, I, J, y, K, cg, ch, Z, aa, ab, ci, cj, z, A, ck, cl int32
	var v, cm, F, ac, cn, co, cp, L int32
	var dT int64
	_, _ = cw, cC
	aD = 0
	cq = m.G0
	b = cq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	cr = m.G1
	dT = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dT
	if l3 == aD {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 65415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 104833
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, P+104287, b)
	a = m.M
c:
	cp = m.G1
	Fn6260(m, cp+65318, 176, cp+1307)
	a = m.M
	L = 0
e:
	m.G0 = b + 64
	return L
q:
	if q != 0 {
		goto U
	}
	v = 177
a:
	cm = m.G1
	Fn6260(m, cm+65318, v, cm+1307)
	a = m.M
	F = 0
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		L = F
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		L = F
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		L = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	L = F
	goto e
V:
	cD = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	q = cD
	goto q
W:
	if w == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
i:
	cx = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[91])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aH == 0 {
		goto V
	}
	cz = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	q = cz
	goto q
o:
	if l2 != 1 {
		goto T
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	c = O
	goto i
p:
	cs = m.G1
	ct = Fn6365(m, l3, l1+l2<<2, b+56, b+52, l2, ad, cs+65415)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ct < 0 {
		goto W
	}
	if l2 != 0 {
		c = w
		goto i
	}
	if w != 0 {
		c = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 65415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 104833
	cu = m.G12
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, N+104287, b+32)
	a = m.M
	goto c
S:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto p
U:
	cE = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[97])))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aL == 0 {
		goto Z
	}
	cG = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, q, aK)
	a = m.M
	B = cG
aa:
	if B != 0 {
		goto ab
	}
	ar = 0
	as = q
	at = 177
s:
	au = ar
	av = as
	aw = 0
	ax = at
t:
	ay = au
	az = 0
	Y = av
	aA = aw
	aB = ax
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto u
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	aC = 0
	if ay == aC {
		I = aC
		J = az
		y = aA
		K = aB
		goto j
	}
	k = aC
	l = ay
	n = az
	o = aA
	p = aB
b:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		I = k
		J = n
		y = o
		K = p
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		I = k
		J = n
		y = o
		K = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	I = k
	J = n
	y = o
	K = p
j:
	if y == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if J == 0 {
		z = I
		A = K
		goto l
	}
	Z = I
	aa = J
	ab = K
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ci {
		z = Z
		A = ab
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cj
	if cj != 0 {
		z = Z
		A = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	z = Z
	A = ab
l:
	if z == 0 {
		v = A
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		v = A
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		v = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = A
	goto a
Z:
	cH = m.Env.PyObject_GetAttr(m, q, aK)
	a = m.M
	B = cH
	goto aa
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if B != cI {
		goto ae
	}
	cK = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[81])))
	if Q == 0 {
		goto af
	}
	cL = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	d = cL
ag:
	if d != 0 {
		goto ah
	}
	v = 178
	goto a
m:
	cb = 0
	k = cb
	l = ao
	n = cb
	o = ap
	p = aq
	goto b
x:
	ao = d
	ap = x
	aq = 181
	goto m
y:
	k = 0
	l = d
	n = ca
	o = x
	p = 181
	goto b
z:
	k = 0
	l = d
	n = g
	o = b9
	p = 178
	goto b
A:
	k = 0
	l = j
	n = f
	o = b8
	p = 185
	goto b
B:
	k = 0
	l = e
	n = h
	o = b7
	p = 189
	goto b
d:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		F = b4
		goto r
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 + 1
	F = b6
	goto r
C:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto d
ae:
	dg = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[93])))
	if Q == 0 {
		goto ai
	}
	dh = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	f = dh
aj:
	if f != 0 {
		goto ak
	}
	v = 185
	goto a
af:
	cM = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	d = cM
	goto ag
ah:
	cN = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[91])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aS == 0 {
		goto al
	}
	cP = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	r = cP
am:
	if r != 0 {
		goto an
	}
	ao = d
	ap = 0
	aq = 180
	goto m
al:
	cQ = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	r = cQ
	goto am
an:
	cR = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[99])))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aU == 0 {
		goto ao
	}
	cT = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, r, aT)
	a = m.M
	x = cT
ap:
	aV = 180
	if x == 0 {
		ar = d
		as = r
		at = aV
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	aY = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[100])))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[101])))
	cW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cV, af, cW)
	a = m.M
	if G == 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		i = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ + 1
	i = G
E:
	c0 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[91])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if a3 == 0 {
		goto ar
	}
	c2 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	s = c2
as:
	if s == 0 {
		ca = i
		goto y
	}
	c4 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[102])))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a5 == 0 {
		goto at
	}
	c6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, s, a4)
	a = m.M
	C = c6
au:
	if C != 0 {
		goto av
	}
	k = s
	l = d
	n = i
	o = x
	p = 181
	goto b
ao:
	cU = m.Env.PyObject_GetAttr(m, r, aT)
	a = m.M
	x = cU
	goto ap
aq:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto aw
	}
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, a0, cY)
	a = m.M
	if cZ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a1 = Fn6271(m, af)
	a = m.M
	if a1 == 0 {
		goto x
	}
	i = a1
	goto E
ar:
	c3 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	s = c3
	goto as
at:
	c7 = m.Env.PyObject_GetAttr(m, s, a4)
	a = m.M
	C = c7
	goto au
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = m.G21
	if c8 == c9 {
		goto ax
	}
	D = 0
	H = i
	bc = b + 60
	bd = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	ai = Fn6267(m, H, bc, bd)
	a = m.M
	if D == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if ai != 0 {
		goto az
	}
	ca = 0
	goto y
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + 1
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a9 + 1
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	D = ah
	H = ag
	bc = b + 56
	bd = 2
	goto ay
az:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		au = d
		av = ai
		aw = x
		ax = aV
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G32
	if da != db {
		goto aC
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk <= R {
		goto J
	}
	if R <= bk>>1 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bl + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R + 1
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+R<<2))) = g
f:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs == 0 {
		b3 = g
		goto C
	}
	goto d
aC:
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aj = 0
	S = m.Env.PyObject_VectorcallMethod(m, df, b+56, int32(-2147483646), aj)
	a = m.M
	if S == aj {
		b9 = aj
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
J:
	bm = 0
	dd = m.Env.PyList_Append(m, d, g)
	a = m.M
	if bm <= dd {
		goto f
	}
	b9 = bm
	goto z
ai:
	di = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	f = di
	goto aj
ak:
	dj = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[91])))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bv == 0 {
		goto aE
	}
	dl = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	j = dl
aF:
	if j != 0 {
		goto aG
	}
	Z = 0
	aa = f
	ab = 185
	goto ad
aE:
	dm = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	j = dm
	goto aF
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G32
	if dn != do {
		goto aH
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bw <= T {
		goto L
	}
	if T <= bw>>1 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bx + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T + 1
	dp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dp+T<<2))) = j
g:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dt = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[81])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bG == 0 {
		goto aJ
	}
	dv = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	e = dv
aK:
	if e != 0 {
		goto aL
	}
	v = 189
	goto a
aH:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ak = 0
	U = m.Env.PyObject_VectorcallMethod(m, ds, b+56, int32(-2147483646), ak)
	a = m.M
	if U == ak {
		b8 = ak
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto g
L:
	by = 0
	dq = m.Env.PyList_Append(m, f, j)
	a = m.M
	if by <= dq {
		goto g
	}
	b8 = by
	goto A
aJ:
	dw = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	e = dw
	goto aK
aL:
	dx = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[91])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bI == 0 {
		goto aM
	}
	dz = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	t = dz
aN:
	bJ = 189
	al = 0
	if t == al {
		ao = e
		ap = al
		aq = bJ
		goto m
	}
	dB = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[99])))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bL == 0 {
		goto aO
	}
	dD = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, t, bK)
	a = m.M
	E = dD
aP:
	if E != 0 {
		goto aQ
	}
	k = 0
	l = e
	n = t
	o = al
	p = bJ
	goto b
aM:
	dA = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	t = dA
	goto aN
aO:
	dE = m.Env.PyObject_GetAttr(m, t, bK)
	a = m.M
	E = dE
	goto aP
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	dF = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[91])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bP == 0 {
		goto aR
	}
	dH = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, c, bO)
	a = m.M
	u = dH
aS:
	am = 189
	if u == 0 {
		ar = e
		as = E
		at = am
		goto s
	}
	dJ = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[97])))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bR == 0 {
		goto aT
	}
	dL = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, u, bQ)
	a = m.M
	V = dL
aU:
	if V != 0 {
		goto aV
	}
	ay = e
	az = u
	Y = E
	aA = 0
	aB = am
	goto ac
aR:
	dI = m.Env.PyObject_GetAttr(m, c, bO)
	a = m.M
	u = dI
	goto aS
aT:
	dM = m.Env.PyObject_GetAttr(m, u, bQ)
	a = m.M
	V = dM
	goto aU
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h == 0 {
		au = e
		av = E
		aw = V
		ax = am
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dO = m.G32
	if dN != dO {
		goto aW
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bU <= W {
		goto Q
	}
	if W <= bU>>1 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W + 1
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dP+W<<2))) = h
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto d
	}
	b3 = h
	goto C
aW:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	an = 0
	X = m.Env.PyObject_VectorcallMethod(m, dS, b+56, int32(-2147483646), an)
	a = m.M
	if X == an {
		b7 = an
		goto B
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto h
Q:
	bW = 0
	dQ = m.Env.PyList_Append(m, e, h)
	a = m.M
	if bW <= dQ {
		goto h
	}
	b7 = bW
	goto B
}
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, b, aQ, cU, R, aR, aj, aS, ak, aT, cV, cW, al, aU, am, aV int32
	var S, cX, cY, cZ, c0, c1, aW, an, ao, aX, c2, aY, aZ, ap, A, B int32
	var c3, c4, c5, c6, a0, s, c7, c8, c9, T, a1, j, a2, a3, U, aq int32
	var da, db, dc, a4, a5, dd, de, d, a6, a7, a8, h, a9, ba, df, bb int32
	var dg, dh, di, bc, dj, dk, bd, dl, be, bf, bg, ar, t, bh, dm, dn int32
	var as, at, bi, bj, do, V, W, X, au, av, e, bk, bl, bm, f, g int32
	var dp, dq, dr, ds, dt, aw, ax, bn, du, ay, az, bo, bp, dv, bq, dw int32
	var aA, dx, dy, aB, dz, dA, aC, br, bs, dB, bt, bu, C, D, Y, aD int32
	var bv, bw, aE, c, dC, dD, bx, G, by, H, bz, bA, bB, bC, k, bD int32
	var bE, bF, dE, aF, u, I, bG, dF, bH, bI, dG, dH, dI, dJ, dK, aG int32
	var aH, aI, bJ, bK, bL, bM, bN, i, l, bO, bP, bQ, bR, dL, bS, dM int32
	var bT, dN, dO, v, bU, bV, bW, bX, dP, bY, bZ, b0, w, Z, x, aa int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, dQ, y int32
	var cf, dR, dS, ab, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aJ int32
	var aK, aL, aM, aN, aO, cr, cs, ct, cu, cv, ac, ad, cw, J, K, L int32
	var N, z, O, cx, aP, cy, cz, cA, n, o, p, q, r, cB, cC, cD int32
	var cE, cF, cG, cH, cI, E, cJ, F, ae, cK, cL, af, cM, cN, P, ag int32
	var dT, dU, dV, ah, cO, cP, ai, cQ, cR, cS, Q int32
	var dW int64
	_, _, _, _ = cZ, di, dI, dV
	cT = m.G0
	b = cT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	dW = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dW
	if l3 == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto y
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto z
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 21920
	cX = m.G12
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, S+104287, b+32)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	cS = m.G1
	Fn8828(m, cS+78452, 33, cS+1834)
	a = m.M
	Q = 0
f:
	m.G0 = b + 128
	return Q
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 21920
	dT = m.G12
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ag+104287, b+64)
	a = m.M
	goto d
Y:
	P = A + 2
	goto a
Z:
	P = A + 3
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto aa
	}
	c7 = m.G1
	c8 = m.G6
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+43478)
	a = m.M
	E = 34
b:
	cJ = m.G1
	Fn8828(m, cJ+78452, E, cJ+1834)
	a = m.M
	F = 0
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		Q = F
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cM {
		Q = F
		goto f
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cN
	if cN != 0 {
		Q = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	Q = F
	goto f
B:
	aW = (2 - l2) & 3
	if aW == 0 {
		ap = l2
		goto ab
	}
	an = l2
	ao = b + 96 + l2<<2
	aX = aW
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c2 == 0 {
		P = an
		goto a
	}
	aY = an + 1
	aZ = aX + -1
	if aZ != 0 {
		an = aY
		ao = ao + 4
		aX = aZ
		goto ac
	}
	ap = aY
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = ap
	B = b + 96 + ap<<2
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if c3 == 0 {
		P = A
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if c4 != 0 {
		goto ae
	}
	P = A + 1
	goto a
V:
	c0 = m.G1
	c1 = Fn8936(m, l3, aR, b+104, b+96, l2, R, c0+80351)
	a = m.M
	if c1 < 0 {
		goto d
	}
	goto B
y:
	if l2 != 2 {
		goto X
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	goto g
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	cV = m.G1
	cW = Fn8936(m, l3, aR, b+104, b+96, l2, R, cV+80351)
	a = m.M
	if cW < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto z
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if c5 == 0 {
		goto Y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if c6 == 0 {
		goto Z
	}
	a0 = A + 4
	if a0 != 2 {
		A = a0
		B = B + 16
		goto ad
	}
	goto g
aa:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
aj:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a2 = b + 108
	a3 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[105])))
	aq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[106])))
	if aq != da {
		goto ak
	}
	a4 = 24
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(U+a4)))
	if a5 == 0 {
		goto C
	}
	dd = m.T0[a5].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, a2, -2147483646, 0)
	a = m.M
	d = dd
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if d != 0 {
		goto an
	}
	E = 34
	goto b
C:
	de = m.Env.PyObject_VectorcallDict(m, U, a2, int32(-2147483646), int32(0))
	a = m.M
	d = de
	goto am
ak:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if db&8 == 0 {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	a4 = dc
	goto al
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
ao:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ap
	}
	a9 = 0
	ac = a9
	ad = a9
l:
	cw = 0
	J = cw
	K = ac
	L = cw
	N = 36
	z = d
	O = ad
aq:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		n = J
		o = K
		p = L
		q = N
		r = O
		goto h
	}
	aP = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		cz = aP
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		n = J
		o = K
		p = L
		q = N
		r = O
		goto h
	}
	cz = cy
ar:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		n = J
		o = K
		p = L
		q = N
		r = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = J
	o = K
	p = L
	q = N
	r = O
h:
	if o == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if p == 0 {
		E = q
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cH {
		E = q
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	if cI != 0 {
		E = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	E = q
	goto b
ap:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	df = m.G5
	if j == df {
		bb = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bb + 16426
		dg = m.G4
		dh = *(*int32)(unsafe.Add(a, uint32(dg)))
		di = m.Env.PyErr_Format(m, dh, bb+104538, b)
		a = m.M
		ac = ba
		ad = h
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dj = m.G11
	dk = m.G1
	if bc == dj {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[107])))
	dl = m.G33
	if bc != dl {
		goto at
	}
as:
	be = m.Env.PyDict_Size(m, j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		X = j
		au = be
		av = 1
		goto E
	}
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf + bg
	X = j
	au = be
	av = bg
E:
	if X != 0 {
		e = X
		bk = au
		bl = av
		goto F
	}
	ac = 0
	ad = h
	goto l
F:
	bm = 0
	f = bm
	g = bm
G:
	if bl == 0 {
		goto au
	}
	dp = m.Env.PyDict_Size(m, e)
	a = m.M
	if bk == dp {
		goto av
	}
	dq = m.G1
	dr = m.G6
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.Env.PyErr_SetString(m, ds, dq+39568)
	a = m.M
	bt = 0
	bu = -1
aw:
	C = bt
	D = 0
	Y = bu
p:
	switch Y + 1 {
	case 0:
		w = f
		Z = D
		x = g
		aa = C
		goto q
	case 1:
		b6 = C
		b7 = D
		goto H
	default:
		i = C
		l = D
	}
c:
	if g == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dL = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[108])))
	dM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bT == 0 {
		goto ax
	}
	dN = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, T, bS)
	a = m.M
	v = dN
ay:
	if v == 0 {
		goto az
	}
	bU = 0
	bV = m.Env.PySequence_Contains(m, v, i)
	a = m.M
	if bV < bU {
		bZ = v
		b0 = bU
		goto aA
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if bV != 1 {
		f = l
		g = i
		goto G
	}
	dP = m.Env.PyDict_SetItem(m, h, i, l)
	a = m.M
	if dP == 0 {
		f = l
		g = i
		goto G
	}
az:
	bY = 0
	bZ = bY
	b0 = bY
aA:
	w = l
	Z = bZ
	x = i
	aa = b0
q:
	if x == 0 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	aJ = aa
	aK = e
	aL = Z
	aM = 36
	aN = d
	aO = h
aB:
	if aN == 0 {
		n = aJ
		o = aK
		p = aL
		q = aM
		r = aO
		goto h
	}
	J = aJ
	K = aK
	L = aL
	N = aM
	z = aN
	O = aO
	goto aq
J:
	e = t
	bk = 0
	bl = 0
	goto F
at:
	if bd == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	ar = 0
	t = m.Env.PyObject_VectorcallMethod(m, bd, b+104, int32(-2147483647), ar)
	a = m.M
	if t == ar {
		ac = ar
		ad = h
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dm = m.G31
	if bh == dm {
		goto J
	}
	dn = m.G32
	if bh == dn {
		goto J
	}
	as = m.Env.PyObject_GetIter(m, t)
	a = m.M
	at = 0
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		V = as
		W = at
		goto v
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		V = as
		W = at
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	V = as
	W = at
v:
	X = V
	au = W
	av = 0
	goto E
aC:
	do = m.Env.PyObject_GetIter(m, j)
	a = m.M
	V = do
	W = 0
	goto v
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto K
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	ct = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		F = ct
		goto A
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	F = cv
	goto A
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto L
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if g == 0 {
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	ce = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	y = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[110])))
	if y == 0 {
		cp = d
		cq = h
		goto aE
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cf + 1
aF:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[111])))
	ab = m.Env.PyObject_VectorcallMethod(m, dS, b+104, int32(-2147483647), y)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto M
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto O
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto P
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if ab != 0 {
		goto aD
	}
	co = 0
	cp = co
	cq = co
aE:
	aJ = b6
	aK = 0
	aL = b7
	aM = 34
	aN = cp
	aO = cq
	goto aB
Q:
	b5 = 0
	b6 = b5
	b7 = b5
	goto H
i:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+87)))
	if dD&4 == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx != 2 {
		goto aH
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = by + 1
aI:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bz + 1
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		i = G
		l = H
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB == 0 {
		bL = G
		bM = c
		bN = H
		goto R
	}
	i = G
	l = H
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bw + 1
	c = aE
	goto i
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA + 1
	aD = *(*int32)(unsafe.Add(a, uint32(e+16+aA<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bv {
		c = aD
		goto i
	}
	bw = bv
	aE = aD
	goto S
au:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dw = m.G31
	if bq != dw {
		goto aL
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA < dx {
		goto aK
	}
	goto Q
av:
	dt = m.Env.PyDict_Next(m, e, b+120, b+104, b+124)
	a = m.M
	if dt == 0 {
		aw = 0
		C = aw
		D = aw
		Y = aw
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bn {
		ay = ax
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn + 1
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ay = du
aM:
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		C = ay
		D = az
		Y = 1
		goto p
	}
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + bp
	dv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	C = ay
	D = dv
	Y = bp
	goto p
aL:
	dy = m.G32
	if bq != dy {
		goto aN
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dz <= aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB + 1
	dA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(dA+aB<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if br < 1073741824 {
		bw = br
		aE = aC
		goto S
	}
	c = aC
	goto i
aN:
	bs = m.Env.PyIter_Next(m, e)
	a = m.M
	if bs != 0 {
		c = bs
		goto i
	}
	dB = Fn8937(m)
	a = m.M
	bt = 0
	bu = dB
	goto aw
R:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	i = bL
	l = bN
	goto c
aG:
	k = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if k != 0 {
		goto aO
	}
	bD = 0
	aG = bD
	aH = c
	aI = bD
T:
	Fn8808(m, k)
	a = m.M
	Fn8808(m, aG)
	a = m.M
	Fn8808(m, aI)
	a = m.M
	Fn8808(m, aH)
	a = m.M
	w = f
	Z = 0
	x = g
	aa = 0
	goto q
aH:
	bC = 0
	if bx < bC {
		goto aP
	}
	Fn8938(m, c)
	a = m.M
aP:
	w = f
	Z = 0
	x = g
	aa = bC
	goto q
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		i = u
		l = I
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		i = u
		l = I
		goto c
	}
	bL = u
	bM = k
	bN = I
	goto R
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	u = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if u != 0 {
		goto aR
	}
	bG = 0
aS:
	dF = Fn8937(m)
	a = m.M
	if dF != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = m.G1
	if u != 0 {
		goto aU
	}
	bI = 21920
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, bH+45284, b+16)
	a = m.M
aT:
	aG = u
	aH = 0
	aI = 0
	goto T
aW:
	dJ = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dK = Fn8939(m, dJ)
	a = m.M
	if dK == 0 {
		goto aQ
	}
	aG = u
	aH = 0
	aI = I
	goto T
aR:
	I = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if I != 0 {
		goto aW
	}
	bG = 1
	goto aS
aU:
	bI = 104833
	goto aV
ax:
	dO = m.Env.PyObject_GetAttr(m, T, bS)
	a = m.M
	v = dO
	goto ay
}
func Fn9485(m *base.Module) int32 {
	a := m.M
	var aG, b, N, c, u, aH, aI, aJ, aK, aL, O, P, D, aM, aN, aO int32
	var aP, Q, n, aQ, aR, R, aS, aT, aU, aV, aW, S, v, aX, aY, aZ int32
	var a0, a1, T, w, a2, a3, a4, a5, a6, U, q, a7, a8, a9, ba, bb int32
	var bc, bd, V, h, be, bf, bg, bh, bi, bj, bk, bl, bm, W, i, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, X, Y, E, bw, bx, by, bz, Z int32
	var s, bA, bB, bC, bD, bE, bF, aa, ab, F, bG, bH, bI, bJ, ac, t int32
	var bK, bL, bM, bN, bO, bP, ad, j, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, ae, x, bZ, b0, b1, b2, b3, af, o, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, ag, y, cc, cd, ce, cf, cg, ah, z, ch, ci, cj, ck, cl int32
	var ai, k, cm, cn, co, cp, cq, cr, cs, ct, cu, aj, e, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ak, A, cL int32
	var cM, cN, cO, cP, al, am, G, cQ, cR, cS, cT, an, ao, H, cU, cV int32
	var cW, cX, ap, r, cY, cZ, c0, c1, c2, c3, c4, aq, p, c5, c6, c7 int32
	var c8, c9, da, db, dc, ar, f, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, as, l, dp, dq, dr, ds, dt, du, dv, dw, dx, at, B int32
	var dy, dz, dA, dB, dC, au, d, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, av, aw, I, dV, dW, dX, dY int32
	var ax, ay, J, dZ, d0, d1, d2, az, g, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, aA, aB, aC, K, aD, L, aE, aF, C int32
	var ee int64
	aG = m.G0
	b = aG - 192
	m.G0 = b
	N = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		C = N
		goto b
	}
	u = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	O = Fn9504(m, b+124, b+128, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117]))) = O
	if O == 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	D = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	Q = Fn9504(m, b+120, b+128, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121]))) = Q
	if Q == P {
		goto a
	}
	n = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	S = Fn9504(m, b+116, b+128, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	T = Fn9504(m, b+112, b+128, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133]))) = T
	if T == 0 {
		goto a
	}
	w = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[114])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	U = Fn9504(m, b+108, b+128, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138]))) = U
	if U == 0 {
		goto a
	}
	q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	V = Fn9504(m, b+104, b+128, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145]))) = V
	if V == 0 {
		goto a
	}
	h = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	W = Fn9504(m, b+100, b+128, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154]))) = W
	if W == 0 {
		goto a
	}
	i = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	X = Fn9504(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = X
	if X == 0 {
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	E = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	by = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	bz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
	Z = Fn9504(m, b+92, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165]))) = Z
	if Z == Y {
		goto a
	}
	s = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	aa = Fn9504(m, b+88, b+128, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169]))) = aa
	if aa == 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	F = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[114])))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[171])))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[172])))
	ac = Fn9504(m, b+84, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173]))) = ac
	if ac == ab {
		goto a
	}
	t = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	ad = Fn9504(m, b+80, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179]))) = ad
	if ad == 0 {
		goto a
	}
	j = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	ae = Fn9504(m, b+76, b+128, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187]))) = ae
	if ae == 0 {
		goto a
	}
	x = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	af = Fn9504(m, b+72, b+128, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	ag = Fn9504(m, b+68, b+128, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196]))) = ag
	if ag == 0 {
		goto a
	}
	y = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[199])))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	ah = Fn9504(m, b+64, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201]))) = ah
	if ah == 0 {
		goto a
	}
	z = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	ai = Fn9504(m, b+60, b+128, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205]))) = ai
	if ai == 0 {
		goto a
	}
	k = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	aj = Fn9504(m, b+56, b+128, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	ak = Fn9504(m, b+52, b+128, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	al = Fn9504(m, b+48, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233]))) = al
	if al == 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	G = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[235])))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	an = Fn9504(m, b+44, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[237]))) = an
	if an == am {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	H = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	cW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[239])))
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[240])))
	ap = Fn9504(m, b+40, b+128, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[241]))) = ap
	if ap == ao {
		goto a
	}
	r = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[245])))
	aq = Fn9504(m, b+36, b+128, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[246]))) = aq
	if aq == 0 {
		goto a
	}
	p = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	ar = Fn9504(m, b+32, b+128, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250]))) = ar
	if ar == 0 {
		goto a
	}
	f = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de
	df = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = do
	as = Fn9504(m, b+28, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261]))) = as
	if as == 0 {
		goto a
	}
	l = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	at = Fn9504(m, b+24, b+128, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268])))
	dC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[269])))
	au = Fn9504(m, b+20, b+128, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	av = Fn9504(m, b+16, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284]))) = av
	if av == 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	I = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[286])))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	ax = Fn9504(m, b+12, b+128, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[287]))) = ax
	if ax == aw {
		goto a
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	J = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[114])))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[289])))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[290])))
	az = Fn9504(m, b+8, b+128, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[291]))) = az
	if az == ay {
		goto a
	}
	g = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d6
	ee = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ed
	aA = Fn9504(m, b+4, b+128, ec, eb, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299]))) = aA
	if aA == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		C = 0
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	K = 0
	if aC == K {
		aF = K
		goto c
	}
	C = K
b:
	m.G0 = b + 192
	return C
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = aF
	goto b
a:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		C = N
		goto b
	}
	L = -1
	aE = aD + L
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		C = L
		goto b
	}
	aF = L
	goto c
}
func Fn9883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, x, cB, Y, Z, aA, aa, aB, ab, aC, ac, aD, ad, aE, ae int32
	var aF, cC, cD, aG, cE, aH, cF, aI, y, aJ, cG, aK, cH, aL, z, aM int32
	var cI, aN, cJ, aO, A, aP, cK, aQ, cL, aR, B, cM, af, cN, d, C int32
	var aS, aT, D, aU, aV, aW, E, aX, aY, aZ, a0, F, a1, ag, ah, ai int32
	var aj, ak, a2, al, a3, cO, a4, cP, a5, am, cQ, a6, cR, a7, an, cS int32
	var a8, cT, a9, ao, cU, ba, cV, bb, r, cW, bc, bd, cX, cY, cZ, j int32
	var h, k, s, be, G, ap, aq, bf, c0, bg, bh, l, c1, c2, bi, bj int32
	var bk, bl, bm, c, bn, bo, bp, bq, br, c3, bs, c4, ar, bt, c5, c6 int32
	var c7, bu, H, bv, bw, t, c8, c9, da, db, p, as, at, bx, dc, au int32
	var by, bz, dd, av, de, u, bA, bB, df, dg, dh, bC, e, di, bD, dj int32
	var bE, dk, dl, g, I, bF, dm, dn, aw, ax, bG, bH, bI, bJ, f, i int32
	var bK, bL, do, dp, dq, n, bM, J, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, v, b6, b7, q, o int32
	var b8, b9, K, ca, cb, L, cc, cd, N, ce, cf, O, cg, ch, P, ci int32
	var cj, Q, ck, cl, cm, R, dr, ds, dt, S, cn, co, T, cp, cq, U int32
	var cr, cs, V, ct, cu, W, cv, cw, X, cx, cy, cz, w int32
	var ay, du, dv, dw, az int64
	_, _, _, _ = cW, cZ, c1, dt
	cA = m.G0
	b = cA - 128
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	du = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 62443
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	cW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	bc = r + 5130
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 2 {
		goto W
	}
	bd = 6
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	cX = m.G12
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, r+104287, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cr {
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cs
	if cs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	cz = m.G1
	Fn9652(m, cz+62415, 969, cz+2501)
	a = m.M
	w = 0
c:
	m.G0 = b + 128
	return w
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 62443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21920
	dr = m.G12
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, R+104287, b+32)
	a = m.M
	goto e
a:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[304])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[305])))
	if bf < 1 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if c0 != 28 {
		goto C
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[305]))) = bh
	l = *(*int32)(unsafe.Add(a, uint32(bg+956852+bh<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l))) = az
	c1 = m.Env.PyObject_Init(m, l, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bo {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bo + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		bs = h
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = br + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = c3
ad:
	c4 = m.G5
	if bs != c4 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	c5 = m.G5
	if 1073741823 < bt {
		bu = ar
		H = c5
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bt + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = c6
	H = c7
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	t = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[306])))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[307])))
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[308])))
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[309])))
	p = Fn9647(m, t+831596, 0, c8, c, c9, da, db)
	a = m.M
	if p != 0 {
		goto af
	}
	as = c
	at = 975
D:
	bx = m.G1
	Fn9652(m, bx+62415, at, bx+2501)
	a = m.M
	q = as
	o = 0
l:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto E
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		w = o
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		w = o
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		w = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	w = o
	goto c
u:
	d = 0
	switch l2 + -2 {
	case 0:
		ag = d
		ah = d
		ai = d
		aj = d
		goto F
	case 1:
		aY = d
		aZ = d
		a0 = d
		goto G
	case 2:
		aV = d
		aW = d
		goto H
	case 3:
		aT = d
		goto I
	case 4:
		goto ag
	default:
		goto T
	}
v:
	cC = m.G1
	cD = Fn9778(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cC+62443)
	a = m.M
	if cD < 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG != 0 {
		y = aG
		goto ah
	}
	cE = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aH {
		goto ai
	}
	cF = m.G10
	*(*int32)(unsafe.Add(a, uint32(cF))) = aH + 1
ai:
	aI = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	y = aI
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != 0 {
		z = aJ
		goto aj
	}
	cG = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aK {
		goto ak
	}
	cH = m.G10
	*(*int32)(unsafe.Add(a, uint32(cH))) = aK + 1
ak:
	aL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	z = aL
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM != 0 {
		A = aM
		goto al
	}
	cI = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aN {
		goto am
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aN + 1
am:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	A = aO
al:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aP != 0 {
		B = aP
		goto an
	}
	cK = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aQ {
		goto ao
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	B = aR
an:
	if 1 < uint32(l2) {
		j = y
		h = B
		k = z
		s = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cM == 0 {
		cm = l2
		goto B
	}
	af = l2 + 1
	if af == 2 {
		j = y
		h = B
		k = z
		s = A
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if cN == 0 {
		cm = af
		goto B
	}
	j = y
	h = B
	k = z
	s = A
	goto a
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto v
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	goto z
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	goto A
F:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a2 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if ag != 0 {
		am = ag
		goto ax
	}
	cO = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < a4 {
		goto ay
	}
	cP = m.G10
	*(*int32)(unsafe.Add(a, uint32(cP))) = a4 + 1
ay:
	a5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	am = a5
ax:
	if ai != 0 {
		an = ai
		goto az
	}
	cQ = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < a6 {
		goto aA
	}
	cR = m.G10
	*(*int32)(unsafe.Add(a, uint32(cR))) = a6 + 1
aA:
	a7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	an = a7
az:
	if aj != 0 {
		ao = aj
		goto aB
	}
	cS = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < a8 {
		goto aC
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = a8 + 1
aC:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	ao = a9
aB:
	if ah != 0 {
		j = am
		h = ah
		k = an
		s = ao
		goto a
	}
	cU = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ba {
		goto aD
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = ba + 1
aD:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	j = am
	h = bb
	k = an
	s = ao
	goto a
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	ag = F
	ah = aY
	ai = a0
	aj = aZ
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	aY = aV
	aZ = aW
	a0 = E
	goto G
I:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	aV = aT
	aW = D
	goto H
ag:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	aT = C
	goto I
U:
	bc = r + 5883
	goto V
W:
	bd = 2
	goto X
af:
	dc = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = au
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = by + 1
aI:
	bz = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[308])))
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[311])))
	de = *(*int32)(unsafe.Add(a, uint32(av)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dd, av, de)
	a = m.M
	if u == 0 {
		goto aJ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		e = u
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bA + 1
	e = u
J:
	di = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[312])))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bE == 0 {
		goto aK
	}
	dk = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, e, bD)
	a = m.M
	g = dk
aL:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto aM
	}
	if 1073741823 < I {
		goto K
	}
	bF = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dn = m.G21
	if dm == dn {
		goto aN
	}
	f = 0
	i = g
	bK = -2147483647
	bL = b + 64 | 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	do = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	dq = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[313])))
	if n == 0 {
		goto aP
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
aQ:
	J = m.Env.PyObject_Vectorcall(m, i, bL, bK, n)
	a = m.M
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
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if J == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		v = bV
		goto O
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	v = bX
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		q = c
		o = v
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		q = c
		o = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = c
	o = v
	goto l
C:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	bi = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if bi != 0 {
		c = bi
		goto Y
	}
	bj = 969
	bk = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		as = bk
		at = bj
		goto D
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl + 1
	as = bm
	at = bj
	goto D
s:
	v = 0
	goto O
P:
	b5 = m.G1
	Fn9652(m, b5+62415, 1035, b5+2501)
	a = m.M
	goto s
aJ:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto aR
	}
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bB, dg)
	a = m.M
	if dh == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bC = Fn9665(m, av)
	a = m.M
	if bC == 0 {
		goto P
	}
	e = bC
	goto J
aK:
	dl = m.Env.PyObject_GetAttr(m, e, bD)
	a = m.M
	g = dl
	goto aL
aM:
	if 1073741823 < I {
		goto Q
	}
	b3 = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	b4 = m.G1
	Fn9652(m, b4+62415, 1035, b4+2501)
	a = m.M
	goto s
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG + 1
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bH + 1
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	f = ax
	i = aw
	bK = 2
	bL = b + 64
	goto aO
d:
	b2 = m.G1
	Fn9652(m, b2+62415, 1035, b2+2501)
	a = m.M
	goto s
aP:
	if f == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
}
func Fn10570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bv, d, c, bw, bx, by, bz, bA, g, ai, bB, bC, bD, x, bE, bF int32
	var aj, ak, y, bG, al, z, A, T, am, an, bH, h, U, f, bI, ao int32
	var bJ, V, ap, W, aq, X, ar, Y, as, o, Z, at, au, bK, bL, bM int32
	var av, aw, ax, p, ay, az, aA, aB, aC, aD, b, q, aE, aF, bN, bO int32
	var aG, aH, B, aI, bP, aJ, aa, aK, aL, r, bQ, bR, bS, bT, ab, aM int32
	var aN, bU, bV, bW, C, aO, ac, aP, aQ, aR, ad, s, t, aS, aT, e int32
	var aU, aV, bX, ae, i, u, aW, bY, bZ, aX, aY, aZ, a0, a1, v, w int32
	var D, a2, a3, E, a4, a5, af, a6, b0, a7, F, a8, a9, ba, bb, bc int32
	var b1, bd, be, b2, b3, b4, bf, bg, bh, bi, G, bj, H, I, J, K int32
	var L, N, O, P, Q, R, bk, bl, j, k, l, n, bm, bn, bo, bp int32
	var bq, br, bs, bt, ag, b5, bu, S, ah int32
	_, _, _, _ = bD, bT, bW, b4
	bv = m.G0
	d = bv - 64
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bw {
	case 0:
		goto E
	case 1:
		goto F
	default:
		ah = 0
	}
o:
	m.G0 = d + 64
	return ah
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10461(m, l0)
	a = m.M
	ah = S
	goto o
a:
	ag = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b5 == ag {
		S = ag
		goto b
	}
	bu = m.G1
	Fn10567(m)
	a = m.M
	Fn10448(m, bu+26603, 229, bu+1987)
	a = m.M
	S = ag
	goto b
c:
	if j == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
p:
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		j = N
		k = P
		l = Q
		n = R
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		j = N
		k = P
		l = Q
		n = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = N
	k = P
	l = Q
	n = R
	goto c
j:
	if I == 0 {
		j = H
		k = J
		l = K
		n = L
		goto c
	}
	N = H
	O = I
	P = J
	Q = K
	R = L
	goto p
d:
	bj = 0
	H = b
	I = q
	J = bj
	K = bj
	L = G
	goto j
q:
	H = 0
	I = bf
	J = bg
	K = bh
	L = bi
	goto j
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G31
	if aF == bN {
		goto G
	}
	bO = m.G32
	if aF != bO {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG != 2 {
		r = aG
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		aJ = aH
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aI + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = bP
I:
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aK <= 1073741823 {
		aQ = aK
		aR = B
		ad = aa
		goto t
	}
	s = B
	t = aa
u:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		v = s
		w = t
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT == 0 {
		aZ = b
		a0 = s
		a1 = t
		goto v
	}
	v = s
	w = t
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if D == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if E == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		a7 = af
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = b0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = a7
	goto o
f:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		S = aA
		goto b
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	S = aC
	goto b
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	p = o
	goto f
x:
	ax = 0
	bf = av
	bg = ax
	bh = ax
	bi = aw
	goto q
y:
	at = m.T0[Z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if at != 0 {
		aD = as
		b = at
		q = o
		aE = Z
		goto r
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		p = o
		goto f
	}
	bK = m.G23
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn10474(m, au, bL)
	a = m.M
	if bM != 0 {
		goto K
	}
	av = o
	aw = 0
	goto x
n:
	bI = m.G32
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U != bI {
		goto L
	}
	if ao <= h {
		p = f
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bJ+h<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if ap < 1073741824 {
		X = V
		ar = ap
		goto z
	}
	Y = V
A:
	aD = h + 1
	b = Y
	q = f
	aE = 0
	goto r
F:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	if l2 == T {
		av = A
		aw = T
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an != 0 {
		as = am
		o = A
		Z = an
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = am
	U = bH
	f = A
	goto n
E:
	bx = m.G5
	if l2 == bx {
		goto M
	}
	if l2 == 0 {
		goto a
	}
	by = m.G1
	bz = m.G12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+27013)
	a = m.M
	goto a
M:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = ai + 97487
		bB = m.G38
		bC = *(*int32)(unsafe.Add(a, uint32(bB)))
		bD = m.Env.PyErr_Format(m, bC, ai+7505, d)
		a = m.M
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = m.G32
	if x == bE {
		goto N
	}
	bF = m.G31
	if x != bF {
		goto O
	}
N:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		h = aj
		U = x
		f = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + 1
	h = aj
	U = x
	f = g
	goto n
O:
	y = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if y == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	if al != 0 {
		as = -1
		o = y
		Z = al
		goto y
	}
	z = 0
	N = z
	O = y
	P = z
	Q = z
	R = z
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
	Y = X
	goto A
L:
	if ao <= h {
		p = f
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		Y = W
		goto A
	}
	X = W
	ar = aq
	goto z
B:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	b1 = Fn10573(m)
	a = m.M
	if b1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ba
	bd = m.G1
	if i != 0 {
		goto Q
	}
	be = 21920
R:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bd + be
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, bd+45284, d+48)
	a = m.M
P:
	bf = q
	bg = i
	bh = 0
	bi = 0
	goto q
v:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	v = a0
	w = a1
	goto e
H:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e != 0 {
		goto S
	}
	G = 0
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
	s = aR
	t = ad
	goto u
T:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
U:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aP {
		s = C
		t = ac
		goto u
	}
	aQ = aP
	aR = C
	ad = ac
	goto t
s:
	if r < 3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	bQ = m.G1
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, bQ+104371, d+16)
	a = m.M
	G = 0
	goto d
G:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL == 2 {
		goto T
	}
	r = aL
	goto s
V:
	ab = 0
	if r < ab {
		G = ab
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	aM = m.G1
	if r != 0 {
		goto W
	}
	aN = 21920
X:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aM + aN
	bU = m.G22
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, aM+45284, d+32)
	a = m.M
	G = ab
	goto d
W:
	aN = 104833
	goto X
S:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
D:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	i = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i == 0 {
		ba = 0
		goto B
	}
	u = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		ba = 1
		goto B
	}
	aW = 0
	bY = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bZ = Fn10572(m, bY)
	a = m.M
	if bZ < aW {
		H = aW
		I = q
		J = i
		K = u
		L = e
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		v = i
		w = u
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		v = i
		w = u
		goto e
	}
	aZ = e
	a0 = i
	a1 = u
	goto v
Q:
	be = 104833
	goto R
}
func Fn10910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, cv, c, cw, af, ag, ao, ah, cx, cy, F, V, cz, cA, cB, W int32
	var ap, i, cC, cD, cE, cF, X, cG, cH, cI, aq, ar, as, at, au, av int32
	var aw, cJ, cK, w, ax, ay, cL, cM, cN, cO, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, cP, cQ, aI, e, cR, aJ, cS, aK, cT, cU, o, aL, cV int32
	var aM, cW, aN, cX, cY, aO, ai, aP, aQ, cZ, aR, aS, p, aT, aU, c0 int32
	var aV, c1, aW, c2, c3, q, c4, aX, c5, aY, c6, c7, aZ, a0, c8, a1 int32
	var r, a2, a3, a4, a5, c9, a6, da, a7, db, dc, s, dd, a8, de, a9 int32
	var df, dg, ba, bb, bc, dh, bd, be, t, bf, bg, bh, bi, di, bj, dj int32
	var bk, dk, dl, u, dm, bl, dn, bm, do, dp, bn, bo, dq, bp, d, bq int32
	var br, bs, bt, bu, bv, dr, ds, b, bw, bx, by, L, bz, bA, bB, bC int32
	var bD, bE, N, bF, bG, bH, O, bI, bJ, bK, P, bL, bM, bN, Q, bO int32
	var bP, bQ, bR, bS, bT, R, dt, du, G, dv, dw, H, Y, bU, dx, dy int32
	var S, Z, bV, dz, dA, T, bW, bX, aj, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, dB, dC, dD, y, z, A, b8, ak, al, b9, ca, aa, ab int32
	var ac, ad, f, g, h, cb, cc, cd, ce, dE, dF, dG, cf, cg, ch, j int32
	var v, k, l, n, ci, cj, ck, am, B, C, D, E, cl, cm, I, J int32
	var K, cn, co, cp, cq, cr, cs, x, ae, ct, cu, U int32
	var dH int64
	_, _ = cB, cI
	an = 0
	cv = m.G0
	c = cv - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = an
	cw = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dH
	if l3 == an {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto d
	}
	if af == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 68603
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X + 104833
	cG = m.G12
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, X+104287, c)
	a = m.M
d:
	at = m.G1
	Fn10711(m, at+68590, 509, at+2414)
	a = m.M
	U = 0
h:
	m.G0 = c + 80
	return U
c:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ae == 0 {
		U = x
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		U = x
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		U = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	U = x
	goto h
o:
	cs = m.G1
	Fn10711(m, cs+68590, cr, cs+2414)
	a = m.M
	x = 0
	goto c
i:
	if J == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if K == 0 {
		x = I
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		x = I
		goto c
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		x = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = I
	goto c
e:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		I = B
		J = C
		K = D
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		I = B
		J = C
		K = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	I = B
	J = C
	K = D
	goto i
b:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto p
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ck = m.G1
	Fn10711(m, ck+68590, v, ck+2414)
	a = m.M
	am = 0
	if n == am {
		I = am
		J = k
		K = l
		goto i
	}
	B = am
	C = k
	D = l
	E = n
	goto e
Y:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[316])))
	aI = 0
	e = Fn10690(m, cQ, aI, aI)
	a = m.M
	if e != 0 {
		goto Z
	}
	cr = 514
	goto o
q:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		x = aF
		goto c
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	x = aH
	goto c
r:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if aC == 0 {
		goto Y
	}
	goto q
aa:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if az <= aA {
		aC = aA
		goto r
	}
	aB = 0
	j = w
	v = 510
	k = az
	l = aB
	n = aB
	goto b
t:
	cr = 510
	goto o
u:
	if au == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
ab:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aw
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	w = m.Env.PyObject_VectorcallMethod(m, cK, c+64, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if w == 0 {
		goto t
	}
	cL = m.G9
	if w == cL {
		goto w
	}
	cM = m.G10
	if w == cM {
		goto w
	}
	cN = m.G5
	if w != cN {
		goto aa
	}
w:
	cO = m.G9
	aC = base.B2i32(w == cO)
	goto r
ac:
	as = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= as {
		au = as
		goto u
	}
	goto t
ad:
	if F == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
l:
	cC = m.G9
	if i == cC {
		goto x
	}
	cD = m.G10
	if i == cD {
		goto x
	}
	cE = m.G5
	if i != cE {
		goto ac
	}
x:
	cF = m.G9
	au = base.B2i32(i == cF)
	goto u
m:
	if l2 != 1 {
		goto X
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	i = W
	goto l
n:
	ah = 0
	cx = m.G1
	cy = Fn10842(m, l3, l1+l2<<2, c+64, ah, c+60, l2, af, cx+68603, ah)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cy < ah {
		goto ad
	}
	if l2 != 0 {
		i = F
		goto l
	}
	if F != 0 {
		i = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V + 68603
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V + 104833
	cz = m.G12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, V+104287, c+32)
	a = m.M
	goto d
W:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	goto n
Z:
	cR = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[317])))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aK == 0 {
		goto ag
	}
	cT = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, i, aJ)
	a = m.M
	o = cT
ah:
	if o != 0 {
		goto ai
	}
	aL = 0
	f = aL
	g = aL
	h = 515
a:
	cb = m.G1
	Fn10711(m, cb+68590, h, cb+2414)
	a = m.M
	B = 0
	C = f
	D = g
	E = e
	goto e
ag:
	cU = m.Env.PyObject_GetAttr(m, i, aJ)
	a = m.M
	o = cU
	goto ah
y:
	j = cf
	v = cg
	k = ch
	l = 0
	n = e
	goto b
z:
	dE = m.G1
	dF = m.G19
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+43629)
	a = m.M
	cf = cc
	cg = cd
	ch = ce
	goto y
ai:
	cV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[318])))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cW)+64))
	if aN == 0 {
		goto aj
	}
	cX = m.G1
	cY = m.Env.Py_EnterRecursiveCall(m, cX+11065)
	a = m.M
	if cY == 0 {
		goto ak
	}
	aO = 0
	j = o
	v = 515
	k = aO
	l = aO
	n = e
	goto b
A:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	c0 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[317])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if aW == 0 {
		goto al
	}
	c2 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, p, aV)
	a = m.M
	q = c2
am:
	if q != 0 {
		goto an
	}
	ak = p
	al = 516
C:
	f = ak
	g = 0
	h = al
	goto a
aj:
	aR = 0
	aS = m.Env.PyObject_Call(m, o, aM, aR)
	a = m.M
	if aS != 0 {
		p = aS
		goto A
	}
	j = o
	v = 515
	k = aR
	l = 0
	n = e
	goto b
ak:
	ai = 0
	aP = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, o, aM, ai)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aP != 0 {
		p = aP
		goto A
	}
	aQ = 515
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ != 0 {
		cf = o
		cg = aQ
		ch = ai
		goto y
	}
	cc = o
	cd = aQ
	ce = ai
	goto z
al:
	c3 = m.Env.PyObject_GetAttr(m, p, aV)
	a = m.M
	q = c3
	goto am
j:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = ab
	g = ac
	h = ad
	goto a
ao:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	ca = 0
	if b9 != 0 {
		f = z
		g = ca
		h = A
		goto a
	}
	aa = y
	ab = z
	ac = ca
	ad = A
	goto j
an:
	c4 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[319])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c5)+64))
	if aY == 0 {
		goto ap
	}
	c6 = m.G1
	c7 = m.Env.Py_EnterRecursiveCall(m, c6+11065)
	a = m.M
	if c7 == 0 {
		goto aq
	}
	y = q
	z = p
	A = 516
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b8 <= 1073741823 {
		goto ao
	}
	ak = z
	al = A
	goto C
D:
	dB = m.G1
	dC = m.G19
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+43629)
	a = m.M
	y = b5
	z = b6
	A = b7
	goto f
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	c9 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[317])))
	da = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if a7 == 0 {
		goto ar
	}
	db = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, r, a6)
	a = m.M
	s = db
as:
	if s != 0 {
		goto at
	}
	f = r
	g = 0
	h = 517
	goto a
ap:
	a1 = m.Env.PyObject_Call(m, q, aX, int32(0))
	a = m.M
	if a1 != 0 {
		r = a1
		goto E
	}
	y = q
	z = p
	A = 516
	goto f
aq:
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, q, aX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aZ != 0 {
		r = aZ
		goto E
	}
	a0 = 516
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 != 0 {
		y = q
		z = p
		A = a0
		goto f
	}
	b5 = q
	b6 = p
	b7 = a0
	goto D
ar:
	dc = m.Env.PyObject_GetAttr(m, r, a6)
	a = m.M
	s = dc
	goto as
at:
	dd = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[320])))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(de)+64))
	if a9 == 0 {
		goto au
	}
	df = m.G1
	dg = m.Env.Py_EnterRecursiveCall(m, df+11065)
	a = m.M
	if dg == 0 {
		goto av
	}
	j = s
	v = 517
	k = r
	l = 0
	n = e
	goto b
H:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	di = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[317])))
	dj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bk == 0 {
		goto aw
	}
	dk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, t, bj)
	a = m.M
	u = dk
ax:
	if u != 0 {
		goto ay
	}
	ak = t
	al = 518
	goto C
au:
	bd = 0
	be = m.Env.PyObject_Call(m, s, a8, bd)
	a = m.M
	if be != 0 {
		t = be
		goto H
	}
	j = s
	v = 517
	k = r
	l = bd
	n = e
	goto b
av:
	ba = 0
	bb = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, s, a8, ba)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bb != 0 {
		t = bb
		goto H
	}
	bc = 517
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		cc = s
		cd = bc
		ce = r
		goto z
	}
	j = s
	v = bc
	k = r
	l = ba
	n = e
	goto b
aw:
	dl = m.Env.PyObject_GetAttr(m, t, bj)
	a = m.M
	u = dl
	goto ax
ay:
	dm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[321])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dn)+64))
	if bm == 0 {
		goto az
	}
	do = m.G1
	dp = m.Env.Py_EnterRecursiveCall(m, do+11065)
	a = m.M
	if dp == 0 {
		goto aA
	}
	y = u
	z = t
	A = 518
	goto f
K:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	bv = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	b = m.Env.PyObject_VectorcallMethod(m, ds, c+64, int32(-2147483645), int32(0))
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if b != 0 {
		goto aC
	}
	f = d
	g = 0
	h = 519
	goto a
az:
	bp = m.Env.PyObject_Call(m, u, bl, int32(0))
	a = m.M
	if bp != 0 {
		d = bp
		goto K
	}
	y = u
	z = t
	A = 518
	goto f
aA:
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, u, bl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bn != 0 {
		d = bn
		goto K
	}
	bo = 518
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		b5 = u
		b6 = t
		b7 = bo
		goto D
	}
	y = u
	z = t
	A = bo
	goto f
aC:
	by = Fn10888(m, d, b)
	a = m.M
	if !(0 <= by) {
		f = d
		g = b
		h = 520
		goto a
	}
	if by != 0 {
		goto aD
	}
	L = m.Env.PyUnicode_FromOrdinal(m, int32(47))
	a = m.M
	if L == 0 {
		f = d
		g = b
		h = 523
		goto a
	}
	bC = m.Env.PySequence_Contains(m, b, L)
	a = m.M
	if 0 <= bC {
		goto aE
	}
	j = L
	v = 523
	k = d
	l = b
	n = e
	goto b
aD:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		B = bz
		C = d
		D = b
		E = e
		goto e
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	B = bB
	C = d
	D = b
	E = e
	goto e
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if bC == 1 {
		goto g
	}
	N = m.Env.PyUnicode_FromOrdinal(m, int32(63))
	a = m.M
	if N != 0 {
		goto aF
	}
	f = d
	g = b
	h = 523
	goto a
g:
	R = 524
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[324])))
	G = m.Env.PyNumber_Add(m, du, i)
	a = m.M
	if G == 0 {
		f = d
		g = b
		h = R
		goto a
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[325])))
	H = m.Env.PyNumber_Add(m, G, dw)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto aG
	}
	if 1073741823 < Y {
		goto P
	}
	bU = Y + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[326])))
	S = m.Env.PyNumber_Add(m, H, dy)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if S == 0 {
		goto aH
	}
	if 1073741823 < Z {
		goto Q
	}
	bV = Z + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	dz = m.G22
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	T = Fn10701(m, dA, c+68, -2147483647)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	if T == 0 {
		f = d
		g = b
		h = R
		goto a
	}
	aj = 0
	Fn10744(m, T, aj, aj, aj)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		f = d
		g = b
		h = R
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	b0 = 524
	if bZ == 0 {
		aa = T
		ab = d
		ac = b
		ad = b0
		goto j
	}
	f = d
	g = b
	h = b0
	goto a
aF:
	bF = m.Env.PySequence_Contains(m, b, N)
	a = m.M
	if !(0 <= bF) {
		j = N
		v = 523
		k = d
		l = b
		n = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	if bF == 1 {
		goto g
	}
	O = m.Env.PyUnicode_FromOrdinal(m, int32(35))
	a = m.M
	if O == 0 {
		f = d
		g = b
		h = 523
		goto a
	}
	bI = m.Env.PySequence_Contains(m, b, O)
	a = m.M
	if !(0 <= bI) {
		j = O
		v = 523
		k = d
		l = b
		n = e
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto T
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	if bI == 1 {
		goto g
	}
	P = m.Env.PyUnicode_FromOrdinal(m, int32(64))
	a = m.M
	if P == 0 {
		f = d
		g = b
		h = 523
		goto a
	}
	bL = m.Env.PySequence_Contains(m, b, P)
	a = m.M
	if !(0 <= bL) {
		j = P
		v = 523
		k = d
		l = b
		n = e
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if bL == 1 {
		goto g
	}
	Q = m.Env.PyUnicode_FromOrdinal(m, int32(58))
	a = m.M
	if Q == 0 {
		f = d
		g = b
		h = 523
		goto a
	}
	bO = m.Env.PySequence_Contains(m, b, Q)
	a = m.M
	if !(0 <= bO) {
		j = Q
		v = 523
		k = d
		l = b
		n = e
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	if bO == 1 {
		goto g
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741824 <= bS {
		B = bR
		C = d
		D = b
		E = e
		goto e
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	B = bT
	C = d
	D = b
	E = e
	goto e
aH:
	if 1073741823 < Z {
		f = d
		g = b
		h = R
		goto a
	}
	b3 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	b4 = 524
	if b3 != 0 {
		f = d
		g = b
		h = b4
		goto a
	}
	aa = H
	ab = d
	ac = b
	ad = b4
	goto j
aG:
	if 1073741823 < Y {
		f = d
		g = b
		h = R
		goto a
	}
	b1 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b1
	b2 = 524
	if b1 == 0 {
		aa = G
		ab = d
		ac = b
		ad = b2
		goto j
	}
	f = d
	g = b
	h = b2
	goto a
}
func Fn11241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, b, ay, cx, U, az, ae, aA, af, aB, cy, cz, ag, aC, ah, aD int32
	var V, cA, cB, cC, cD, cE, aE, ai, aj, aF, cF, aG, aH, ak, C, D int32
	var cG, cH, cI, cJ, aI, i, aJ, al, cK, cL, aK, cM, aL, cN, cO, am int32
	var cP, cQ, aM, cR, aN, cS, cT, cU, cV, H, aO, aP, E, cW, cX, aQ int32
	var g, aR, cY, aS, cZ, aT, c0, c1, o, aU, F, aV, aW, aX, c2, c3 int32
	var p, aY, c4, c5, c, aZ, a0, a1, a2, a3, a4, a5, c6, a6, c7, a7 int32
	var I, c8, c9, l, a8, a9, da, an, ba, bb, bc, db, dc, dd, de, df int32
	var dg, dh, di, dj, J, bd, be, dk, dl, bf, h, bg, dm, bh, dn, bi int32
	var bj, bk, do, ao, dp, K, bl, bm, dq, dr, ds, bn, bo, bp, bq, br int32
	var bs, n, q, W, bt, bu, bv, bw, dt, ap, du, L, bx, by, dv, dw int32
	var dx, bz, r, s, bA, bB, bC, bD, bE, bF, dy, aq, dz, N, bG, bH int32
	var dA, dB, dC, bI, ar, as, at, au, av, X, bJ, bK, bL, bM, j, dD int32
	var bN, dE, bO, dF, dG, k, bP, bQ, dH, dI, aw, ax, bR, bS, bT, bU int32
	var bV, O, G, bW, bX, bY, bZ, b0, b1, t, u, v, w, x, b2, b3 int32
	var y, z, A, B, b4, b5, b6, b7, b8, b9, d, e, f, ca, cb, P int32
	var Q, cc, cd, ce, cf, cg, ch, ci, cj, ck, R, Y, cl, cm, Z, cn int32
	var co, aa, cp, cq, S, ab, dJ, dK, dL, ac, cr, cs, ad, ct, cu, cv int32
	var T int32
	var dM int64
	_, _, _ = cC, df, dL
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ay = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	dM = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	if l3 == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto q
	}
	az = l1 + l2<<2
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
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V + 96511
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V + 21920
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, V+104287, b+16)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	cv = m.G1
	Fn11017(m, cv+96506, 782, cv+2551)
	a = m.M
	T = 0
e:
	m.G0 = b + 96
	return T
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs
	if cs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 96511
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 21920
	dJ = m.G12
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ab+104287, b+48)
	a = m.M
	goto c
T:
	S = C + 2
	goto b
U:
	S = C + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+87)))
	if cL&16 != 0 {
		goto W
	}
	E = i
i:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[329])))
	aQ = 0
	g = Fn11003(m, cX, aQ, aQ)
	a = m.M
	if g != 0 {
		goto X
	}
	ci = 786
	cj = E
Y:
	ck = m.G1
	Fn11017(m, ck+96506, ci, ck+2551)
	a = m.M
	R = 0
	Y = cj
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	if co != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		T = R
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		T = R
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		T = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	T = R
	goto e
t:
	aE = (2 - l2) & 3
	if aE == 0 {
		ak = l2
		goto aa
	}
	ai = l2
	aj = b + 72 + l2<<2
	aF = aE
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cF == 0 {
		S = ai
		goto b
	}
	aG = ai + 1
	aH = aF + -1
	if aH != 0 {
		ai = aG
		aj = aj + 4
		aF = aH
		goto ab
	}
	ak = aG
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	C = ak
	D = b + 72 + ak<<2
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if cG == 0 {
		S = C
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cH != 0 {
		goto ad
	}
	S = C + 1
	goto b
Q:
	cD = m.G1
	cE = Fn11118(m, l3, az, b+80, b+72, l2, U, cD+96511)
	a = m.M
	if cE < 0 {
		goto c
	}
	goto t
q:
	if l2 != 2 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto f
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	cy = m.G1
	cz = Fn11118(m, l3, az, b+80, b+72, l2, U, cy+96511)
	a = m.M
	if cz < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto r
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if cI == 0 {
		goto T
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if cJ == 0 {
		goto U
	}
	aI = C + 4
	if aI != 2 {
		C = aI
		D = D + 16
		goto ac
	}
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cM
	aL = b + 84
	cN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[331])))
	cO = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if cN != am {
		goto ai
	}
	aM = 24
aj:
	cR = m.G35
	aN = *(*int32)(unsafe.Add(a, uint32(cR+aM)))
	if aN == 0 {
		goto u
	}
	cS = m.G35
	cT = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, cS, aL, -2147483646, 0)
	a = m.M
	H = cT
ak:
	if H != 0 {
		goto al
	}
	ci = 785
	cj = i
	goto Y
u:
	cU = m.G35
	cV = m.Env.PyObject_VectorcallDict(m, cU, aL, int32(-2147483646), int32(0))
	a = m.M
	H = cV
	goto ak
ai:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(am)+85)))
	if cP&8 == 0 {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+28))
	aM = cQ
	goto aj
al:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		E = H
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		E = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	E = H
	goto i
X:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
am:
	cY = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[332])))
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if aT == 0 {
		goto an
	}
	c0 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, al, aS)
	a = m.M
	o = c0
ao:
	if o != 0 {
		goto ap
	}
	aU = 0
	bo = aU
	bp = aU
aq:
	bq = 0
	br = bo
	bs = bp
ar:
	ar = bq
	as = br
	at = 0
	au = bs
	av = 787
	X = g
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if ar == 0 {
		y = as
		z = at
		A = au
		B = av
		goto k
	}
	t = ar
	u = as
	v = at
	w = au
	x = av
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		y = u
		z = v
		A = w
		B = x
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		y = u
		z = v
		A = w
		B = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	y = u
	z = v
	A = w
	B = x
k:
	if y == 0 {
		d = z
		e = A
		f = B
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		d = z
		e = A
		f = B
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		d = z
		e = A
		f = B
		goto a
	}
	b6 = y
	b7 = z
	b8 = A
	b9 = B
at:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	d = b7
	e = b8
	f = b9
a:
	ca = m.G1
	Fn11017(m, ca+96506, f, ca+2551)
	a = m.M
	cb = 0
	P = d
	Q = e
au:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if P == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	if Q == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = cb
	Y = E
	goto Z
an:
	c1 = m.Env.PyObject_GetAttr(m, al, aS)
	a = m.M
	o = c1
	goto ao
x:
	d = c
	e = q
	f = 790
	goto a
n:
	dD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[333])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bO == 0 {
		goto av
	}
	dF = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, j, bN)
	a = m.M
	k = dF
aw:
	if k != 0 {
		goto ax
	}
	t = j
	u = 0
	v = c
	w = s
	x = 791
	goto g
ay:
	bL = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	bM = 789
	if bL != 0 {
		d = c
		e = h
		f = bM
		goto a
	}
	b6 = n
	b7 = c
	b8 = h
	b9 = bM
	goto at
o:
	q = Fn11135(m, h, n, 1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if q == 0 {
		goto az
	}
	if 1073741823 < W {
		goto y
	}
	bt = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bw = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[334])))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[335])))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ap, du)
	a = m.M
	if L == 0 {
		goto aA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		r = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx + 1
	r = L
A:
	s = Fn11132(m, q, r, 1)
	a = m.M
	if s != 0 {
		goto aB
	}
	bA = 0
	ar = bA
	as = bA
	at = c
	au = q
	av = 790
	X = r
	goto as
ap:
	F = Fn11125(m, o, E)
	a = m.M
	if F == 0 {
		aV = 0
		bq = o
		br = aV
		bs = aV
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	c2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[336])))
	if p == 0 {
		goto aC
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
aD:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[337])))
	c = m.Env.PyObject_VectorcallMethod(m, c5, b+80, int32(-2147483646), p)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if c != 0 {
		goto aE
	}
	a5 = 0
	d = a5
	e = a5
	f = 787
	goto a
aC:
	bo = F
	bp = 0
	goto aq
aE:
	c6 = m.G28
	a6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a6 {
		goto aF
	}
	c7 = m.G28
	*(*int32)(unsafe.Add(a, uint32(c7))) = a6 + 1
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
aG:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	l = m.Env.PyObject_VectorcallMethod(m, c9, b+80, int32(-2147483647), I)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	da = m.G28
	an = 788
	if l == 0 {
		t = da
		u = 0
		v = c
		w = I
		x = an
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto aH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto aI
	}
aH:
	db = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	dc = m.G1
	dd = m.G12
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+61493, b)
	a = m.M
	dg = m.G28
	t = dg
	u = l
	v = c
	w = I
	x = an
	goto g
aI:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[339])))
	dj = m.G28
	J = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, di)
	a = m.M
	if J == 0 {
		t = dj
		u = l
		v = c
		w = I
		x = an
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[340])))
	bf = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	h = m.Env.PyObject_VectorcallMethod(m, dl, b+80, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		goto H
	}
	dm = m.G28
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = bh
	if bh != 0 {
		goto H
	}
	dn = m.G28
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
H:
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
	if h == 0 {
		d = c
		e = 0
		f = 788
		goto a
	}
	bk = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[334])))
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[341])))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, do, ao, dp)
	a = m.M
	if K == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		n = K
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bl + 1
	n = K
	goto o
aJ:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto J
	}
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bm, dr)
	a = m.M
	if ds != 0 {
		goto aK
	}
	d = c
	e = h
	f = 789
	goto a
J:
	bn = Fn11023(m, ao)
	a = m.M
	if bn != 0 {
		n = bn
		goto o
	}
	d = c
	e = h
	f = 789
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
az:
	if W <= 1073741823 {
		goto ay
	}
	d = c
	e = h
	f = 789
	goto a
aA:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aL
	}
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, by, dw)
	a = m.M
	if dx == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bz = Fn11023(m, ap)
	a = m.M
	if bz == 0 {
		goto x
	}
	r = bz
	goto A
aB:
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
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bF = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[334])))
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[342])))
	dz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aq, dz)
	a = m.M
	if N == 0 {
		goto aM
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		j = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bG + 1
	j = N
	goto n
aM:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto M
	}
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bH, dB)
	a = m.M
	if dC != 0 {
		goto aN
	}
	d = c
	e = s
	f = 791
	goto a
M:
	bI = Fn11023(m, aq)
	a = m.M
	if bI != 0 {
		j = bI
		goto n
	}
	d = c
	e = s
	f = 791
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
av:
	dG = m.Env.PyObject_GetAttr(m, j, bN)
	a = m.M
	k = dG
	goto aw
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G21
	if dH == dI {
		goto aO
	}
	bV = b + 84
	O = k
	G = 0
	bW = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bX = Fn11007(m, O, bV, bW)
	a = m.M
	if G == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if bX != 0 {
		cb = bX
		P = c
		Q = s
		goto au
	}
	d = c
	e = s
	f = 791
	goto a
aO:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aR:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bV = b + 80
	O = aw
	G = ax
	bW = 2
	goto aP
}
func Fn11504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, at, b3, K, au, W, av, X, aw, Y, b4, b5, Z, ax, aa int32
	var ay, L, b6, b7, b8, ab, b9, ca, az, ac, ad, aA, cb, aB, aC, ae int32
	var r, s, cc, cd, ce, cf, aD, aE, l, o, cg, af, ch, w, aF, aG int32
	var ci, cj, ck, aH, p, aI, aJ, aK, cl, aL, cm, aM, cn, co, i, aN int32
	var cp, cq, cr, cs, aO, ct, N, aP, aQ, aR, aS, cu, aT, cv, aU, cw int32
	var cx, j, cy, cz, cA, cB, aV, aW, aX, aY, aZ, cC, ag, cD, x, a0 int32
	var a1, cE, cF, cG, a2, k, cH, a3, cI, a4, cJ, cK, n, O, a5, cL int32
	var cM, ah, ai, a6, a7, a8, a9, ba, t, y, bb, bc, f, bd, be, bf int32
	var bg, P, cN, cO, cP, cQ, bh, bi, bj, bk, bl, q, bm, cR, bn, cS int32
	var bo, cT, cU, d, cV, bp, cW, bq, cX, cY, c, z, cZ, br, c0, c1 int32
	var c2, aj, c3, c4, bs, c5, c6, bt, c7, Q, ak, bu, bv, bw, bx, A int32
	var c8, by, al, am, an, c9, da, ao, bz, db, ap, dc, dd, bA, de, df int32
	var dg, dh, di, dj, dk, dl, bB, dm, dn, bC, do, dp, dq, dr, ds, dt int32
	var bD, du, dv, dw, dx, dy, dz, bE, aq, dA, dB, u, bF, e, bG, bH int32
	var bI, bJ, B, C, v, bK, bL, bM, bN, bO, dC, dD, D, bP, E, F int32
	var bQ, bR, ar, as, g, bS, h, R, bT, bU, S, bV, bW, G, T, dE int32
	var dF, dG, U, bX, bY, V, bZ, b0, b1, H int32
	var dH int64
	var dI, dJ, I, J float64
	_, _ = b8, dG
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	dH = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto g
	}
	if K == 0 {
		goto q
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21920
	b6 = m.G12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, L+104287, b)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	b1 = m.G1
	Fn11364(m, b1+89879, 75, b1+2380)
	a = m.M
	H = 0
i:
	m.G0 = b + 80
	return H
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 21920
	dE = m.G12
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, T+104287, b+32)
	a = m.M
	goto g
R:
	G = r + 2
	goto f
S:
	G = r + 3
	goto f
j:
	aE = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[345])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[346])))
	ch = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cg, af, ch)
	a = m.M
	if w == 0 {
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
s:
	aI = m.Env.PyObject_IsInstance(m, l, p)
	a = m.M
	if aI != -1 {
		goto U
	}
	E = p
	F = 76
t:
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		g = F
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		g = F
		goto a
	}
	ar = E
	as = F
u:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = as
a:
	bS = m.G1
	Fn11364(m, bS+89879, g, bS+2380)
	a = m.M
	h = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		H = h
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		H = h
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		H = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = h
	goto i
v:
	az = (2 - l2) & 3
	if az == 0 {
		ae = l2
		goto V
	}
	ac = l2
	ad = b + 56 + l2<<2
	aA = az
W:
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cb == 0 {
		G = ac
		goto f
	}
	aB = ac + 1
	aC = aA + -1
	if aC != 0 {
		ac = aB
		ad = ad + 4
		aA = aC
		goto W
	}
	ae = aB
V:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = ae
	s = b + 56 + ae<<2
X:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if cc == 0 {
		G = r
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cd != 0 {
		goto Y
	}
	G = r + 1
	goto f
O:
	ab = 0
	b9 = m.G1
	ca = Fn11492(m, l3, au, b+64, ab, b+56, l2, K, b9+90028, ab)
	a = m.M
	if ca < ab {
		goto g
	}
	goto v
q:
	if l2 != 2 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto j
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = 0
	b4 = m.G1
	b5 = Fn11492(m, l3, au, b+64, Y, b+56, l2, K, b4+90028, Y)
	a = m.M
	if b5 < Y {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto v
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto r
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ce == 0 {
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cf == 0 {
		goto S
	}
	aD = r + 4
	if aD != 2 {
		r = aD
		s = s + 16
		goto X
	}
	goto j
T:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto w
	}
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aG, cj)
	a = m.M
	if ck != 0 {
		goto ad
	}
	g = 76
	goto a
w:
	aH = Fn11367(m, af)
	a = m.M
	if aH != 0 {
		p = aH
		goto s
	}
	g = 76
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aI == 0 {
		goto ae
	}
	cl = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[347])))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aM == 0 {
		goto af
	}
	cn = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, o, aL)
	a = m.M
	i = cn
ag:
	aN = 77
	if i == 0 {
		g = aN
		goto a
	}
	cp = m.G9
	if i == cp {
		goto y
	}
	cq = m.G10
	if i == cq {
		goto y
	}
	cr = m.G5
	if i != cr {
		goto ah
	}
y:
	cs = m.G9
	aQ = base.B2i32(i == cs)
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if aQ == 0 {
		goto A
	}
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[347])))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aU == 0 {
		goto aj
	}
	cw = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	j = cw
ak:
	if j == 0 {
		g = aN
		goto a
	}
	cy = m.G9
	if j == cy {
		goto B
	}
	cz = m.G10
	if j == cz {
		goto B
	}
	cA = m.G5
	if j != cA {
		goto al
	}
B:
	cB = m.G9
	aW = base.B2i32(j == cB)
am:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aW == 0 {
		goto A
	}
	aZ = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[345])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[348])))
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ag, cD)
	a = m.M
	if x == 0 {
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0 + 1
	k = x
D:
	cH = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[349])))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a4 == 0 {
		goto ao
	}
	cJ = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	n = cJ
ap:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto aq
	}
	if 1073741823 < O {
		goto E
	}
	a5 = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cM = m.G21
	if cL == cM {
		goto ar
	}
	ba = b + 68
	t = 0
	y = n
	bb = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bc = 0
	f = Fn11362(m, y, ba, bb, bc)
	a = m.M
	if t == bc {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	P = 79
	if f == 0 {
		g = P
		goto a
	}
	cN = m.G9
	if f == cN {
		goto G
	}
	cO = m.G10
	if f == cO {
		goto G
	}
	cP = m.G5
	if f != cP {
		goto at
	}
G:
	cQ = m.G9
	bl = base.B2i32(f == cQ)
au:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl == 0 {
		goto av
	}
	if 1073741823 < q {
		goto H
	}
	bm = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	cR = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[350])))
	cS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bo == 0 {
		goto aw
	}
	cT = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, o, bn)
	a = m.M
	d = cT
ax:
	if d == 0 {
		g = P
		goto a
	}
	cV = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[350])))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bq == 0 {
		goto ay
	}
	cX = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	c = cX
az:
	if c != 0 {
		goto aA
	}
	C = d
	v = 0
I:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if v == 0 {
		g = P
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		g = P
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	bO = 79
	if bN == 0 {
		ar = v
		as = bO
		goto u
	}
	g = bO
	goto a
ae:
	ct = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[351])))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		h = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
	h = N
	goto d
af:
	co = m.Env.PyObject_GetAttr(m, o, aL)
	a = m.M
	i = co
	goto ag
ah:
	aO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aO {
		aQ = aO
		goto ai
	}
	E = i
	F = 77
	goto t
A:
	dC = m.G10
	dD = m.G9
	if o == l {
		goto aB
	}
	D = dC
aC:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		h = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bP + 1
	h = D
	goto d
aj:
	cx = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	j = cx
	goto ak
al:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto am
	}
	E = j
	F = 77
	goto t
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto K
	}
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a1, cF)
	a = m.M
	if cG != 0 {
		goto aD
	}
	g = 79
	goto a
K:
	a2 = Fn11367(m, ag)
	a = m.M
	if a2 != 0 {
		k = a2
		goto D
	}
	g = 79
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ao:
	cK = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	n = cK
	goto ap
aq:
	if O <= 1073741823 {
		goto aE
	}
	g = 79
	goto a
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	ba = b + 64
	t = ai
	y = ah
	bb = 3
	goto as
at:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bh <= bi {
		bl = bi
		goto au
	}
	C = f
	v = bh
	goto I
aE:
	bj = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	bk = 79
	if bj != 0 {
		g = bk
		goto a
	}
	ar = k
	as = bk
	goto u
ay:
	cY = m.Env.PyObject_GetAttr(m, l, bp)
	a = m.M
	c = cY
	goto az
av:
	if 1073741823 < q {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = f
	goto d
aw:
	cU = m.Env.PyObject_GetAttr(m, o, bn)
	a = m.M
	d = cU
	goto ax
aA:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = m.G29
	if z != cZ {
		goto aH
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = m.G29
	if br != c0 {
		goto aI
	}
	dI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c1 = m.G9
	if base.F64_ne(dJ, dI) != 0 {
		goto c
	}
	e = c1
b:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		h = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = e
	goto d
n:
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bF + 1
	e = u
	goto b
o:
	dB = m.G10
	u = dB
	goto n
p:
	dA = m.G9
	if aq == 0 {
		u = dA
		goto n
	}
	goto o
e:
	bE = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if bE == 0 {
		C = d
		v = c
		goto I
	}
	e = bE
	goto b
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = dy - dz
	goto p
aK:
	df = m.G27
	if z != df {
		goto aL
	}
	dg = m.G9
	if d == c {
		e = dg
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = m.G27
	if dh != di {
		goto e
	}
	dj = m.G10
	dk = m.G9
	dl = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if dl != 0 {
		goto aM
	}
	bB = dj
aN:
	e = bB
	goto b
c:
	de = m.G10
	e = de
	goto b
aH:
	c5 = m.G28
	if z != c5 {
		goto aK
	}
	c6 = m.G9
	if d == c {
		e = c6
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = m.G28
	if bt != c7 {
		goto aO
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != ak {
		goto aP
	}
	A = int32(uint32(Q) >> 3)
aQ:
	c8 = m.G9
	if A == 0 {
		u = c8
		goto n
	}
	if A == 1 {
		goto aJ
	}
	by = A<<2 + 8
	al = d + by
	am = A
	an = c + by
aR:
	c9 = *(*int32)(unsafe.Add(a, uint32(al)))
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = c9 - da
	if uint32(am) < 2 {
		aq = ao
		goto p
	}
	bz = -4
	if ao == 0 {
		al = al + bz
		am = am + -1
		an = an + bz
		goto aR
	}
	aq = ao
	goto p
aI:
	c2 = m.G28
	if br != c2 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aj) {
		goto aS
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c4 = m.G9
	if base.F64_ne(I, base.F64_convert_i32_s(c3*(1-aj&3))) != 0 {
		goto c
	}
	e = c4
	goto b
aS:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto c
	}
	bs = aj & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aT
	}
	if 1 < uint32(bs) {
		goto c
	}
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto e
	}
	goto c
aT:
	if bs == 0 {
		goto c
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
aO:
	db = m.G29
	if bt != db {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ap) {
		goto aU
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dd = m.G9
	if base.F64_ne(J, base.F64_convert_i32_s(dc*(1-ap&3))) != 0 {
		goto c
	}
	e = dd
	goto b
aP:
	bu = 3
	bv = Q & bu
	if bv != ak&bu {
		goto o
	}
	bw = 3
	bx = int32(uint32(Q) >> (uint(bw) % 32))
	if base.B2i32(bx-int32(uint32(ak)>>(uint(bw)%32)) != 0)&base.B2i32(bv != 1) != 0 {
		goto o
	}
	A = bx
	goto aQ
aU:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(J)<<1) {
		goto c
	}
	bA = ap & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto aV
	}
	if 1 < uint32(bA) {
		goto c
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto e
aV:
	if bA == 0 {
		goto c
	}
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
aL:
	dm = m.G35
	if z != dm {
		goto aW
	}
	dn = m.G9
	if d == c {
		e = dn
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = m.G35
	if bC != do {
		goto aX
	}
	dp = Fn11505(m, d, c)
	a = m.M
	e = dp
	goto b
aM:
	bB = dk
	goto aN
aW:
	ds = m.G36
	if z != ds {
		goto e
	}
	dt = m.G9
	if d == c {
		e = dt
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G36
	if bD != du {
		goto aY
	}
	dv = Fn11507(m, d, c)
	a = m.M
	e = dv
	goto b
aX:
	dq = m.G36
	if bC != dq {
		goto e
	}
	dr = Fn11506(m, d, c)
	a = m.M
	e = dr
	goto b
aY:
	dw = m.G35
	if bD != dw {
		goto e
	}
	dx = Fn11508(m, d, c)
	a = m.M
	e = dx
	goto b
aB:
	D = dD
	goto aC
}
func Fn11977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cn, b, as, P, at, aa, au, ab, av, ac, aw, co, cp, ad, ax int32
	var ae, ay, af, az, Q, cq, cr, cs, ct, cu, aA, aB, ag, ah, cv, ai int32
	var aj, y, z, cw, cx, cy, cz, aC, A, c, aD, k, cA, aE, cB, aF int32
	var cC, cD, d, aG, cE, cF, cG, cH, aH, aI, aJ, cI, ak, aK, cJ, cK int32
	var p, cL, al, cM, aL, aM, am, cN, an, cO, aN, aO, cP, cQ, B, cR int32
	var cS, ao, aP, aQ, aR, cT, cU, aS, F, aT, cV, aU, cW, aV, aW, aX int32
	var aY, cX, aZ, cY, a0, cZ, c0, a1, l, o, a2, c1, c2, e, a3, a4 int32
	var a5, a6, a7, c3, c4, n, a8, a9, ba, R, bb, c5, bc, bd, q, c6 int32
	var c7, be, bf, bg, bh, r, bi, c8, G, c9, da, db, dc, dd, f, bj int32
	var bk, bl, bm, bn, bo, bp, bq, S, br, de, bs, bt, s, df, H, bu int32
	var bv, bw, bx, by, dg, bz, bA, bB, bC, t, bD, dh, I, di, dj, dk int32
	var dl, dm, J, bE, bF, dn, do, u, bG, bH, bI, bJ, K, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, v, w, x, bW, bX, bY, bZ int32
	var b0, b1, b2, g, h, i, j, b3, C, L, D, E, b4, b5, b6, b7 int32
	var b8, b9, T, ca, cb, U, cc, cd, V, ce, cf, N, W, dp, dq, dr int32
	var X, cg, ch, Y, ci, cj, Z, ck, cl, cm, O int32
	var ds, dt, ap, aq int64
	_, _, _, _ = cs, c6, df, dr
	ar = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	as = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == ar {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto d
	}
	if P == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 58480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21920
	cq = m.G12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, Q+104287, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	cm = m.G1
	Fn11626(m, cm+58464, 1903, cm+2932)
	a = m.M
	O = 0
f:
	m.G0 = b + 96
	return O
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 58480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21920
	dp = m.G12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+104287, b+32)
	a = m.M
	goto d
U:
	N = z + 2
	goto b
V:
	N = z + 3
	goto b
W:
	N = l2 + ah
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
X:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[354])))
	cB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aF == 0 {
		goto Y
	}
	cC = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, A, aE)
	a = m.M
	d = cC
Z:
	if d != 0 {
		goto aa
	}
	aG = 0
	g = aG
	h = c
	i = aG
	j = 1906
a:
	b3 = m.G1
	Fn11626(m, b3+58464, j, b3+2932)
	a = m.M
	C = g
	L = h
	D = i
	E = 0
s:
	if C == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		O = E
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ce {
		O = E
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cf
	if cf != 0 {
		O = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	O = E
	goto f
u:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		aj = l2
		goto ab
	}
	ag = b + 80 + l2<<2
	ah = 0
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cv == 0 {
		goto W
	}
	ai = ah + 1
	if aB^ai != 3 {
		ag = ag + 4
		ah = ai
		goto ac
	}
	aj = l2 + ai
ab:
	if uint32(l2) < 3 {
		goto g
	}
	y = b + 80 + aj<<2
	z = aj
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if cw == 0 {
		N = z
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cx != 0 {
		goto ae
	}
	N = z + 1
	goto b
R:
	ct = m.G1
	cu = Fn11780(m, l3, at, b+64, b+80, l2, P, ct+58480)
	a = m.M
	if cu < 0 {
		goto d
	}
	goto u
p:
	if l2 != 3 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	co = m.G1
	cp = Fn11780(m, l3, at, b+64, b+80, l2, P, co+58480)
	a = m.M
	if cp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto q
S:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto r
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cy == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cz == 0 {
		goto V
	}
	aC = z + 4
	if aC != 3 {
		y = y + 16
		z = aC
		goto ad
	}
	goto g
Y:
	cD = m.Env.PyObject_GetAttr(m, A, aE)
	a = m.M
	d = cD
	goto Z
aa:
	cE = m.G9
	if d == cE {
		goto v
	}
	cF = m.G10
	if d == cF {
		goto v
	}
	cG = m.G5
	if d != cG {
		goto al
	}
v:
	cH = m.G9
	aJ = base.B2i32(d == cH)
am:
	if aJ != 0 {
		l = d
		o = 0
		goto w
	}
	cI = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[355])))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		p = ak
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[355])))
	p = cK
an:
	cL = m.G27
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < al {
		aM = al
		goto ao
	}
	cM = m.G27
	aL = al + 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = aL
	aM = aL
ao:
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if am == -1 {
		ao = aM
		goto ap
	}
	cN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[356])))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cO)+52))
	if aN == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aO == 0 {
		goto x
	}
	cP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, an, am)
	a = m.M
	B = cP
aq:
	if B != 0 {
		goto ar
	}
	cR = m.G27
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ao = cS
ap:
	if 1073741823 < ao {
		goto y
	}
	aP = m.G27
	aQ = ao + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = 1909
	if aQ == 0 {
		bY = d
		bZ = c
		b0 = p
		b1 = aP
		b2 = aR
		goto z
	}
	g = d
	h = c
	i = p
	j = aR
	goto a
al:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH <= aI {
		aJ = aI
		goto am
	}
	g = d
	h = c
	i = aH
	j = 1907
	goto a
z:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	g = bY
	h = bZ
	i = b0
	j = b2
	goto a
c:
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		g = l
		h = v
		i = o
		j = x
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		g = l
		h = v
		i = o
		j = x
		goto a
	}
	bY = l
	bZ = v
	b0 = o
	b1 = w
	b2 = x
	goto z
A:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	v = bT
	w = bU
	x = bV
	goto c
as:
	bQ = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	bR = 1915
	if bQ != 0 {
		v = f
		w = k
		x = bR
		goto c
	}
	bS = K
	bT = f
	bU = k
	bV = bR
	goto A
at:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP <= 1073741823 {
		goto au
	}
	C = l
	L = u
	D = o
	E = u
	goto s
n:
	bK = 1915
	bL = m.G1
	Fn11626(m, bL+25792, bK, bL+2932)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if bM <= 1073741823 {
		goto as
	}
	v = f
	w = k
	x = bK
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
av:
	dh = m.G2
	I = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[357])))
	dj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[358])))
	dk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[359])))
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[360])))
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[361])))
	J = Fn11793(m, di, dh+6541, dj, t, dk, dl, dm)
	a = m.M
	if J == 0 {
		K = t
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	u = m.Env.PyObject_VectorcallMethod(m, do, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if u != 0 {
		goto at
	}
	g = l
	h = f
	i = o
	j = 1915
	goto a
G:
	dg = *(*int32)(unsafe.Add(a, uint32(S)+152))
	bz = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, S, 0)
	a = m.M
	if bz != 0 {
		t = bz
		goto C
	}
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		K = bA
		goto n
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	K = bC
	goto n
o:
	bu = 1913
	bv = m.G1
	Fn11626(m, bv+25792, bu, bv+2932)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		v = e
		w = n
		x = bu
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	by = 1913
	if bx == 0 {
		bS = H
		bT = e
		bU = n
		bV = by
		goto A
	}
	v = e
	w = n
	x = by
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aw:
	c8 = m.G2
	G = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[357])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[363])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[359])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[360])))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[361])))
	f = Fn11793(m, c9, c8+6540, da, r, db, dc, dd)
	a = m.M
	if f == 0 {
		H = r
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
ax:
	bq = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[364])))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[365])))
	if br < 1 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if de != 28 {
		goto G
	}
	bs = m.G1
	bt = br + -1
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[365]))) = bt
	s = *(*int32)(unsafe.Add(a, uint32(bs+975684+bt<<2)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(s))) = aq
	df = m.Env.PyObject_Init(m, s, S)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	t = s
	goto C
ay:
	g = F
	h = c
	i = p
	j = 1910
	goto a
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, c2, b+64, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if e != 0 {
		goto aA
	}
	g = l
	h = c
	i = o
	j = 1911
	goto a
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto M
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cX = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[354])))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if a0 == 0 {
		goto aC
	}
	cZ = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, A, aZ, F)
	a = m.M
	a1 = cZ
aD:
	if a1 < 0 {
		goto ay
	}
	l = F
	o = p
	goto w
y:
	g = d
	h = c
	i = p
	j = 1909
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[368])))
	aS = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	F = m.Env.PyObject_VectorcallMethod(m, cU, b+64, int32(-2147483645), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		goto N
	}
	cV = m.G27
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = aU
	if aU != 0 {
		goto N
	}
	cW = m.G27
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto O
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	if F != 0 {
		goto aB
	}
	goto y
x:
	cQ = Fn11978(m, an, am)
	a = m.M
	B = cQ
	goto aq
aC:
	c0 = m.Env.PyObject_SetAttr(m, A, aZ, F)
	a = m.M
	a1 = c0
	goto aD
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto P
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto Q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if n == 0 {
		g = l
		h = e
		i = o
		j = 1913
		goto a
	}
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[370])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[371])))
	if bb < 1 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if c5 == 28 {
		bc = m.G1
		bd = bb + -1
		*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[371]))) = bd
		q = *(*int32)(unsafe.Add(a, uint32(bc+975684+bd<<2)+uint32(_consts[372])))
		*(*int32)(unsafe.Add(a, uint32(q)+24)) = 0
		ap = 0
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = ap
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = ap
		*(*int64)(unsafe.Add(a, uint32(q))) = ap
		c6 = m.Env.PyObject_Init(m, q, R)
		a = m.M
		m.Env.PyObject_GC_Track(m, q)
		a = m.M
		r = q
		goto H
	}
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+152))
	be = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if be != 0 {
		r = be
		goto H
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		H = bf
		goto o
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	H = bh
	goto o
au:
	*(*int32)(unsafe.Add(a, uint32(u))) = bP + 1
	C = l
	L = u
	D = o
	E = u
	goto s
}
func Fn12580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, b, ax, ch, P, ay, ac, az, ad, aA, ci, cj, ae, aB, af, aC int32
	var Q, ck, cl, cm, cn, co, aD, ag, ah, aE, cp, aF, aG, ai, x, y int32
	var cq, cr, cs, ct, aH, c, aI, aj, aJ, cu, cv, g, aK, aL, cw, s int32
	var cx, cy, ak, cz, cA, cB, aM, al, cC, cD, cE, aN, aO, cF, k, cG int32
	var cH, cI, cJ, cK, am, aP, aQ, aR, aS, aT, z, aU, aV, aW, cL, cM int32
	var R, cN, cO, D, aX, aY, aZ, a0, a1, cP, cQ, f, a2, a3, a4, cR int32
	var cS, a5, cT, an, a6, cU, cV, cW, cX, a7, a8, d, a9, ba, cY, cZ int32
	var ao, S, bb, bc, bd, be, l, bf, bg, c0, ap, c1, E, bh, bi, c2 int32
	var c3, c4, bj, i, c5, bk, c6, bl, c7, c8, j, T, bm, bn, bo, c9 int32
	var da, F, bp, bq, db, dc, aq, ar, br, bs, bt, bu, bv, A, G, bw int32
	var dd, de, B, bx, by, bz, bA, bB, bC, e, U, as, at, au, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, df, dg, bM, bN, av, bO, h, dh, bP int32
	var aw, di, dj, bQ, dk, dl, dm, dn, bR, V, bS, bT, H, I, t, bU int32
	var bV, bW, W, bX, bY, J, K, L, bZ, n, o, p, q, b0, b1, u int32
	var v, w, b2, b3, b4, b5, C, b6, r, X, b7, b8, Y, b9, ca, N int32
	var Z, do, dp, dq, aa, cb, cc, ab, cd, ce, cf, O int32
	var dr int64
	_, _ = cm, dq
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ax = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	dr = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto w
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto x
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 60238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21920
	ck = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+104287, b)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	cf = m.G1
	Fn12457(m, cf+60183, 150, cf+1960)
	a = m.M
	O = 0
i:
	m.G0 = b + 80
	return O
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto h
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 60238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 21920
	do = m.G12
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, Z+104287, b+32)
	a = m.M
	goto g
W:
	N = x + 2
	goto b
X:
	N = x + 3
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if g != 0 {
		goto Z
	}
	C = 153
c:
	b6 = m.G1
	Fn12457(m, b6+60183, C, b6+1960)
	a = m.M
	r = 0
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		O = r
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		O = r
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		O = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	O = r
	goto i
z:
	aD = (2 - l2) & 3
	if aD == 0 {
		ai = l2
		goto aa
	}
	ag = l2
	ah = b + 56 + l2<<2
	aE = aD
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cp == 0 {
		N = ag
		goto b
	}
	aF = ag + 1
	aG = aE + -1
	if aG != 0 {
		ag = aF
		ah = ah + 4
		aE = aG
		goto ab
	}
	ai = aF
aa:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ai
	y = b + 56 + ai<<2
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if cq == 0 {
		N = x
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cr != 0 {
		goto ad
	}
	N = x + 1
	goto b
T:
	cn = m.G1
	co = Fn12548(m, l3, ay, b+64, b+56, l2, P, cn+60238)
	a = m.M
	if co < 0 {
		goto g
	}
	goto z
w:
	if l2 != 2 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto j
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ci = m.G1
	cj = Fn12548(m, l3, ay, b+64, b+56, l2, P, ci+60238)
	a = m.M
	if cj < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto z
U:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto x
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cs == 0 {
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if ct == 0 {
		goto X
	}
	aH = x + 4
	if aH != 2 {
		x = aH
		y = y + 16
		goto ac
	}
	goto j
Z:
	cw = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[377])))
	cx = m.G5
	if s != cx {
		goto ai
	}
	cy = m.G5
	if g != cy {
		goto l
	}
r:
	z = 0
d:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if z == 0 {
		goto aj
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	R = 154
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	D = Fn12464(m, cO, b+68, -2147483647)
	a = m.M
	if D == aW {
		C = R
		goto c
	}
	aX = 0
	Fn12491(m, D, aX, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		C = R
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		C = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	C = R
	goto c
m:
	if v == 0 {
		goto s
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto s
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if w == 0 {
		r = u
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		r = u
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		r = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = u
	goto k
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		u = n
		v = p
		w = q
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		u = n
		v = p
		w = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = n
	v = p
	w = q
	goto m
e:
	bZ = m.G1
	Fn12457(m, bZ+60183, J, bZ+1960)
	a = m.M
	n = a4
	o = f
	p = K
	q = L
	goto a
B:
	bY = 0
	J = bX
	K = bY
	L = bY
	goto e
n:
	J = W
	K = d
	L = l
	goto e
t:
	W = 166
	goto n
f:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto C
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	bW = m.G1
	Fn12457(m, bW+60183, H, bW+1960)
	a = m.M
	n = 0
	o = f
	p = d
	q = I
	goto a
u:
	dh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dh)+64))
	if bP == 0 {
		goto ak
	}
	aw = 168
	di = m.G1
	dj = m.Env.Py_EnterRecursiveCall(m, di+11065)
	a = m.M
	if dj != 0 {
		H = aw
		I = e
		t = h
		goto f
	}
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, aj, h, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ != 0 {
		V = bQ
		goto D
	}
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk != 0 {
		H = aw
		I = e
		t = h
		goto f
	}
	dl = m.G1
	dm = m.G19
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetString(m, dn, dl+43629)
	a = m.M
	H = aw
	I = e
	t = h
	goto f
al:
	av = 166
	if 1073741823 < T {
		W = av
		goto n
	}
	bO = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		W = av
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = av
	goto n
am:
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = m.G31
	if df != dg {
		goto an
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		h = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
	h = e
	goto u
G:
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	bG = m.G1
	Fn12457(m, bG+60183, bD, bG+1960)
	a = m.M
	bH = 0
	if as != 0 {
		n = bH
		o = as
		p = at
		q = au
		goto a
	}
	u = bH
	v = at
	w = au
	goto m
l:
	k = m.Env.PyObject_RichCompare(m, g, s, int32(3))
	a = m.M
	if k != 0 {
		goto ao
	}
	aS = 0
ap:
	aT = 0
	U = g
	as = aS
	at = aT
	au = aT
	bD = 153
	goto G
ai:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cz = m.G29
	if ak == cz {
		goto l
	}
	cA = m.G28
	if ak != cA {
		goto aq
	}
	if g == s {
		goto r
	}
	goto l
aq:
	cB = m.G35
	if ak != cB {
		goto l
	}
	if g == s {
		z = 0
		goto d
	}
	aM = 1
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if al != cC {
		z = aM
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if cD != cE {
		z = aM
		goto d
	}
	aN = 1
	if al == aN {
		goto r
	}
	aO = 16
	cF = m.Env.Memcmp(m, g+aO, s+aO, al)
	a = m.M
	if cF != 0 {
		z = aN
		goto d
	}
	goto r
ao:
	cG = m.G9
	if k == cG {
		goto I
	}
	cH = m.G10
	if k == cH {
		goto I
	}
	cI = m.G5
	if k != cI {
		goto ar
	}
I:
	cJ = m.G9
	am = base.B2i32(k == cJ)
as:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aR = 0
	if aR <= am {
		z = am
		goto d
	}
	aS = aR
	goto ap
ar:
	cK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	am = cK
	goto as
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
at:
	a1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, cQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if f == 0 {
		C = 156
		goto c
	}
	a4 = 0
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[380])))
	a5 = Fn12574(m, f, cS)
	a = m.M
	if !(a4 <= a5) {
		bX = 157
		goto B
	}
	if a5 == 0 {
		goto au
	}
	cT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[379])))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		d = an
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[379])))
	d = cV
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
av:
	ba = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ao = 0
	S = m.Env.PyObject_VectorcallMethod(m, cZ, b+64, int32(-2147483646), ao)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if S != 0 {
		goto aw
	}
	J = 161
	K = d
	L = ao
	goto e
au:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cX = m.G28
	if cW != cX {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		d = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
	d = f
	goto o
ax:
	a8 = m.Env.PyNumber_Long(m, f)
	a = m.M
	if a8 != 0 {
		d = a8
		goto o
	}
	bX = 160
	goto B
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		J = 163
		K = d
		L = ao
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	bg = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[382])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[383])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ap, c1)
	a = m.M
	if E == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		i = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 1
	i = E
N:
	c5 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[384])))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bl == 0 {
		goto aA
	}
	c7 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, i, bk)
	a = m.M
	j = c7
aB:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto al
	}
	if 1073741823 < T {
		goto O
	}
	bm = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aC:
	bo = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if F != 0 {
		goto aD
	}
	H = 166
	I = l
	t = j
	goto f
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aE
	}
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bi, c3)
	a = m.M
	if c4 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bj = Fn12482(m, ap)
	a = m.M
	if bj == 0 {
		goto t
	}
	i = bj
	goto N
aA:
	c8 = m.Env.PyObject_GetAttr(m, i, bk)
	a = m.M
	j = c8
	goto aB
aD:
	db = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dc = m.G21
	if db == dc {
		goto aF
	}
	bv = b + 68
	A = 0
	G = j
	bw = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	B = Fn12464(m, G, bv, bw)
	a = m.M
	if A == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if B == 0 {
		goto t
	}
	e = m.Env.PyNumber_Add(m, l, B)
	a = m.M
	if e != 0 {
		goto am
	}
	U = B
	as = f
	at = d
	au = l
	bD = 166
	goto G
aF:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs + 1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bv = b + 64
	A = ar
	G = aq
	bw = 3
	goto aG
an:
	bN = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if bN != 0 {
		h = bN
		goto u
	}
	J = 168
	K = d
	L = e
	goto e
D:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		n = V
		o = f
		p = d
		q = e
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		n = V
		o = f
		p = d
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = V
	o = f
	p = d
	q = e
	goto a
ak:
	bR = m.Env.PyObject_Call(m, aj, h, int32(0))
	a = m.M
	if bR != 0 {
		V = bR
		goto D
	}
	H = 168
	I = e
	t = h
	goto f
}
