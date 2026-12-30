//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p90"
	"unsafe"
)

func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cw, b, ah, ai, aj, aB, ak, cx, cy, aC, cz, aD, cA, aE, al int32
	var aF, cB, aG, cC, aH, am, aI, cD, aJ, cE, aK, an, aL, cF, aM, cG int32
	var aN, ao, cH, O, cI, cJ, cK, P, aO, aP, ap, aQ, cL, B, cM, aR int32
	var cN, aS, cO, cP, cQ, aT, cR, aU, aq, ar, e, as, at, f, aV, au int32
	var cS, p, Q, cT, cU, cV, R, aW, aX, S, aY, aZ, T, a0, a1, U int32
	var a2, a3, a4, a5, cW, cX, j, a6, a7, a8, a9, ba, bb, cY, cZ, c0 int32
	var bc, c1, bd, be, bf, bg, h, D, g, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, V, bh, bi, bj, bk, av, da, W, bl, bm, bn, i, db, C, bo int32
	var bp, bq, br, bs, dc, bt, bu, bv, dd, X, de, Y, df, dg, c, E int32
	var bw, bx, dh, di, d, by, bz, dj, dk, bA, dl, bB, dm, bC, bD, bE int32
	var dn, bF, bG, do, dp, bH, dq, bI, bJ, dr, bK, bL, ds, bM, dt, bN int32
	var du, bO, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, F, aw, dF, dG int32
	var dH, q, Z, bP, bQ, bR, bS, bT, G, bU, bV, ax, ay, aa, bW, r int32
	var bX, bY, bZ, b0, k, b1, dI, s, b2, dJ, dK, b3, b4, b5, b6, b7 int32
	var l, n, b8, b9, ca, cb, t, u, v, w, x, cc, cd, y, ab, H int32
	var I, ce, cf, cg, az, J, K, L, ch, ci, z, A, cj, ck, o, ac int32
	var cl, cm, ad, cn, co, ae, cp, cq, af, cr, cs, ag, ct, cu, N int32
	var cv, dL, dM, dN int64
	_, _, _ = cK, cV, dD
	aA = 0
	cw = m.G0
	b = cw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	ah = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	if l3 == aA {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto n
	}
	if ai == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 721
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 102944
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Q+102398, b+16)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if U == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	a4 = m.G1
	Fn359(m, a4+694, 650, a4+2146)
	a = m.M
	N = 0
h:
	m.G0 = b + 144
	return N
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		goto u
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto v
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		N = o
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		N = o
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		N = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = o
	goto h
i:
	if A == 0 {
		o = z
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		o = z
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	if ck != 0 {
		o = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = z
	goto c
w:
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		z = J
		A = L
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if ci != 0 {
		z = J
		A = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = J
	A = L
	goto i
j:
	if y == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cg = m.G1
	Fn359(m, cg+694, ab, cg+2146)
	a = m.M
	az = 0
	if H == az {
		z = az
		A = I
		goto i
	}
	J = az
	K = H
	L = I
	goto w
W:
	cY = m.G5
	cZ = m.G24
	c0 = m.G23
	bc = base.B2i32(e == c0) | (base.B2i32(e == cZ) | base.B2i32(e == cY))
	if bc != 1 {
		goto X
	}
	c1 = m.G23
	bf = base.B2i32(e == c1)
Y:
	if bf == 0 {
		goto Z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg + 1
	g = e
d:
	c2 = m.G5
	if g != c2 {
		goto aa
	}
	c3 = m.G1
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetString(m, c5, c3+55479)
	a = m.M
	c6 = m.G5
	bh = c6
ab:
	bi = 0
	t = bh
	u = j
	v = 671
	w = bi
	x = bi
k:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		y = t
		ab = v
		H = w
		I = x
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		y = t
		ab = v
		H = w
		I = x
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = t
	ab = v
	H = w
	I = x
	goto j
D:
	bb = 0
	y = ba
	ab = 670
	H = bb
	I = bb
	goto j
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
ad:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[3])))
	j = m.Env.PyObject_VectorcallMethod(m, cX, b+112, int32(-2147483647), p)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if j != 0 {
		goto W
	}
	ba = 0
	goto D
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
ae:
	au = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cS = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[4])))
	if p != 0 {
		goto ac
	}
	ba = f
	goto D
B:
	if l2 != 1 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cL = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(cL)))
	if B < 1073741824 {
		goto ag
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
ah:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
G:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cP
	cQ = m.G24
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aT {
		goto ai
	}
	cR = m.G24
	*(*int32)(unsafe.Add(a, uint32(cR))) = aT + 1
ai:
	aU = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aq = m.G5
	ar = aq
	e = aq
	as = aq
	at = aU
	goto y
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
C:
	ak = 0
	cx = m.G1
	cy = Fn490(m, l3, l1+l2<<2, b+112, ak, b+80, l2, ai, cx+721, ak)
	a = m.M
	if cy < ak {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aC != 0 {
		al = aC
		goto aj
	}
	cz = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aD {
		goto ak
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aD + 1
ak:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	al = aE
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF != 0 {
		am = aF
		goto al
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto am
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
am:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	am = aH
al:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI != 0 {
		an = aI
		goto an
	}
	cD = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aJ {
		goto ao
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ + 1
ao:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	an = aK
an:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL != 0 {
		ao = aL
		goto ap
	}
	cF = m.G24
	aM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aM {
		goto aq
	}
	cG = m.G24
	*(*int32)(unsafe.Add(a, uint32(cG))) = aM + 1
aq:
	aN = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	ao = aN
ap:
	if l2 != 0 {
		ar = al
		e = an
		as = am
		at = ao
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cH != 0 {
		ar = al
		e = an
		as = am
		at = ao
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 721
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 102944
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, O+102398, b+48)
	a = m.M
	goto n
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	goto C
as:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = B + 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	if 1073741821 < B {
		goto G
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = B + 3
	goto G
ag:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if B != 1073741823 {
		goto as
	}
	goto ah
H:
	cb = 0
	t = cb
	u = j
	v = b9
	w = ca
	x = cb
	goto k
X:
	bd = 0
	be = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bd <= be {
		bf = be
		goto Y
	}
	b9 = 671
	ca = bd
	goto H
Z:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b9 = 671
		ca = 0
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	if D == 1073741823 {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = h
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	db = m.G9
	C = m.Env.PyObject_VectorcallDict(m, db, b+116, int32(-2147483647), i)
	a = m.M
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
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if C != 0 {
		goto at
	}
	bs = m.G1
	Fn359(m, bs+694, 669, bs+2146)
	a = m.M
	o = 0
	goto c
K:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = bn
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	da = m.G9
	W = Fn345(m, da, b+116, -2147483647, av)
	a = m.M
	if W != 0 {
		goto av
	}
	t = g
	u = j
	v = 669
	w = av
	x = 0
	goto k
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		i = V
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk == 0 {
		bn = V
		goto K
	}
	i = V
	goto b
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = m.G9
	if c7 != c8 {
		goto au
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c9 == 1 {
		i = g
		goto b
	}
	V = m.Env.PyDict_Copy(m, g)
	a = m.M
	if V != 0 {
		goto aw
	}
	bh = g
	goto ab
av:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		i = W
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		i = W
		goto b
	}
	bn = W
	goto K
at:
	if bc == 0 {
		goto ax
	}
	dc = m.G23
	bv = base.B2i32(e == dc)
ay:
	dd = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[5])))
	de = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bv == 0 {
		goto az
	}
	if Y == 0 {
		goto aA
	}
	df = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	c = df
aB:
	E = 676
	if c != 0 {
		goto aC
	}
	l = 0
	n = E
a:
	b8 = m.G1
	Fn359(m, b8+694, n, b8+2146)
	a = m.M
	J = 0
	K = C
	L = l
	goto w
ax:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bt <= bu {
		bv = bu
		goto ay
	}
	l = bt
	n = 675
	goto a
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[6])))
	if s == 0 {
		goto aE
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b2 + 1
aF:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[7])))
	b3 = m.Env.PyObject_VectorcallMethod(m, dK, b+112, int32(-2147483645), s)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto M
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if b3 != 0 {
		J = b3
		K = C
		L = k
		goto w
	}
	l = k
	n = 680
	goto a
N:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	k = b0
	goto e
f:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		k = r
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		k = r
		goto e
	}
	bZ = d
	b0 = r
	goto N
O:
	if 1073741823 < ay {
		r = aa
		goto f
	}
	bW = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		r = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = aa
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = ax
	aa = c
	goto O
z:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	G = 0
	if d == G {
		l = G
		n = E
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		l = G
		n = E
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		l = G
		n = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = G
	n = E
	goto a
az:
	if Y == 0 {
		goto aG
	}
	dG = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	q = dG
aH:
	if q != 0 {
		goto aI
	}
	l = 0
	n = 678
	goto a
aA:
	dg = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	c = dg
	goto aB
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
aJ:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if d == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = m.G25
	if dj != dk {
		goto aK
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G25
	if bA != dl {
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bB) {
		goto aL
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = dm * (1 - bB&3)
	if bC != 0 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		aw = d
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
	aw = d
S:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = dF
	aa = aw
	goto O
l:
	if F == 0 {
		goto z
	}
	aw = F
	goto S
aK:
	dE = m.Env.PyNumber_Or(m, c, d)
	a = m.M
	F = dE
	goto l
A:
	bK = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if bK == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+60))
	if bL == 0 {
		goto m
	}
	ds = m.G42
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if ds != bM {
		F = bM
		goto l
	}
	dt = m.G42
	bN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bN {
		goto m
	}
	du = m.G42
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bO
	if bO != 0 {
		goto m
	}
	dv = m.G42
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 124
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, dA+102789, b)
	a = m.M
	goto z
T:
	dq = m.G25
	bI = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	if bI == 0 {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+60))
	if bJ == 0 {
		goto A
	}
	dr = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	F = dr
	goto l
aL:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dp&1 == 0 {
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH <= 1073741823 {
		goto aN
	}
	r = c
	goto f
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bE) {
		goto T
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = dn * (1 - bE&3)
	if bF != 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG <= 1073741823 {
		goto aP
	}
	r = c
	goto f
aO:
	do = m.Env.PyLong_FromSsize_t(m, bF|bC)
	a = m.M
	F = do
	goto l
aP:
	ax = bG + 1
	goto P
aN:
	ax = bH + 1
	goto P
aG:
	dH = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	q = dH
	goto aH
aI:
	Z = m.Env.PySet_New(m, q)
	a = m.M
	if Z == 0 {
		bP = 0
		t = bP
		u = q
		v = 678
		w = C
		x = bP
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		k = Z
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		k = Z
		goto e
	}
	bZ = q
	b0 = Z
	goto N
aE:
	t = 0
	u = f
	v = 680
	w = C
	x = k
	goto k
}
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aK, cT, an, ao, aL, ap, aM, cU, cV, aN, cW, aO, cX, aP int32
	var aq, cY, V, cZ, c0, c1, W, aQ, aR, X, aS, ar, as, aT, c2, aU int32
	var c3, aV, c, Y, aW, c4, c5, c6, c7, A, c8, aX, aY, aZ, c9, da int32
	var db, Z, a0, a1, a2, a3, a4, a5, a6, a7, B, I, dc, aa, at, a8 int32
	var n, e, a9, dd, de, J, ab, ba, bb, bc, bd, d, be, bf, bg, df int32
	var au, dg, K, bh, bi, dh, di, dj, bj, i, bk, dk, av, dl, L, bl int32
	var bm, dm, dn, do, bn, k, bo, dp, aw, dq, N, bp, bq, dr, ds, dt int32
	var br, p, bs, bt, bu, bv, du, dv, dw, dx, q, ax, bw, bx, by, bz int32
	var bA, dy, bB, dz, bC, dA, dB, l, bD, ay, dC, dD, O, bE, az, bF int32
	var bG, bH, bI, dE, dF, aA, aB, bJ, bK, bL, bM, C, bN, bO, P, j int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, dG, aC, dH, Q, bY, bZ, dI int32
	var dJ, dK, b0, o, dL, dM, ac, R, b1, b2, b3, b4, dN, b5, aD, dO int32
	var b6, t, S, T, b7, b8, b9, u, ca, cb, cc, cd, ce, cf, cg, D int32
	var ad, ch, ci, cj, ck, cl, cm, cn, co, aE, cp, cq, cr, cs, ct, E int32
	var r, F, v, G, H, cu, cv, cw, cx, ae, af, ag, ah, cy, cz, w int32
	var x, y, cA, cB, cC, cD, cE, f, g, h, cF, dP, aF, aG, aH, aI int32
	var aJ, cG, ai, aj, ak, cH, cI, cJ, cK, cL, s, z, cM, cN, al, cO int32
	var cP, am, cQ, cR, U int32
	var dQ int64
	_, _, _ = c1, c8, db
	cS = m.G0
	b = cS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aK = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	dQ = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 42853
	c8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	aX = A + 4913
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 1 {
		goto af
	}
	aY = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	if l2 < 1 {
		goto ah
	}
	aZ = A + 21592
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, A+102398, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	a2 = m.G1
	Fn956(m, a2+42834, 349, a2+2608)
	a = m.M
	U = 0
d:
	m.G0 = b + 80
	return U
b:
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		U = s
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		U = s
		goto d
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		U = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	U = s
	goto d
u:
	cL = m.G1
	Fn956(m, cL+42834, cJ, cL+2608)
	a = m.M
	s = 0
	z = cK
	goto b
v:
	cJ = 360
	cK = c
	goto u
w:
	if a4 == 0 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= 1073741823 {
		goto ak
	}
	n = c
j:
	e = m.Env.PySet_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto al
	}
	cJ = 361
	cK = n
	goto u
am:
	a3 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a3 < 0 {
		goto v
	}
	a4 = a3
	goto w
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
an:
	c4 = m.G23
	if c == c4 {
		goto x
	}
	c5 = m.G24
	if c == c5 {
		goto x
	}
	c6 = m.G5
	if c != c6 {
		goto am
	}
x:
	c7 = m.G23
	a4 = base.B2i32(c == c7)
	goto w
q:
	switch l2 + -1 {
	case 0:
		ar = 0
		goto y
	case 1:
		goto ao
	default:
		goto ac
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
r:
	cU = m.G1
	cV = Fn1096(m, l3, l1+l2<<2, b+64, b+56, l2, an, cU+42853)
	a = m.M
	if cV < 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN != 0 {
		aq = aN
		goto ap
	}
	cW = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aO {
		goto aq
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aO + 1
aq:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aq = aP
ap:
	if l2 != 0 {
		c = aq
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cY != 0 {
		c = aq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 42853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 102944
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, V+102398, b+32)
	a = m.M
	goto g
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	goto r
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto s
y:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	if ar != 0 {
		c = ar
		goto e
	}
	c2 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aU {
		goto au
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aU + 1
au:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	c = aV
	goto e
ao:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	ar = X
	goto y
ad:
	aX = A + 5666
	goto ae
af:
	aY = 1
	goto ag
ah:
	aZ = A + 102944
	goto ai
z:
	if 1073741823 < at {
		n = aa
		goto j
	}
	a8 = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		n = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aa
	goto j
aj:
	a7 = 0
	B = m.Env.PySet_New(m, a7)
	a = m.M
	if B == a7 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
	if I == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = B
	at = dc
	goto z
ak:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	aa = c
	at = a6
	goto z
al:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	J = 0
	ab = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), J)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if ab != 0 {
		goto ax
	}
	f = n
	g = J
	h = 362
a:
	cF = m.G1
	Fn956(m, cF+42834, h, cF+2608)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = 0
	aG = e
	aH = f
	aI = dP
	aJ = g
ay:
	if 1073741823 < aI {
		goto B
	}
	cG = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cG
	if cG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if aJ == 0 {
		s = aF
		z = aH
		goto b
	}
	ai = aF
	aj = aH
	ak = aJ
az:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		s = ai
		z = aj
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		s = ai
		z = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	s = ai
	z = aj
	goto b
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	d = Fn1118(m, n, e)
	a = m.M
	if d == 0 {
		f = n
		g = J
		h = 363
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bg = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[12])))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, df, au, dg)
	a = m.M
	if K == 0 {
		goto aA
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		i = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	i = K
E:
	bk = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[12])))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[14])))
	dl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dk, av, dl)
	a = m.M
	if L == 0 {
		goto aB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		k = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	k = L
F:
	bo = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[12])))
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[15])))
	dq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dp, aw, dq)
	a = m.M
	if N == 0 {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		p = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bp + 1
	p = N
G:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bu == 0 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto H
	}
	du = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, k, p)
	a = m.M
	q = du
I:
	ax = 364
	if q != 0 {
		goto aD
	}
	bw = 0
	E = p
	r = k
	F = bw
	v = i
	G = ax
	H = bw
f:
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if r == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if E == 0 {
		w = F
		x = G
		y = H
		goto m
	}
	ae = E
	af = F
	ag = G
	ah = H
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		w = af
		x = ag
		y = ah
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		w = af
		x = ag
		y = ah
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	w = af
	x = ag
	y = ah
m:
	if y == 0 {
		f = d
		g = w
		h = x
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		f = d
		g = w
		h = x
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		f = d
		g = w
		h = x
		goto a
	}
	cC = w
	cD = x
	cE = y
aF:
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	f = d
	g = cC
	h = cD
	goto a
aA:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto K
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bi, di)
	a = m.M
	if dj != 0 {
		goto aG
	}
	f = d
	g = J
	h = 364
	goto a
K:
	bj = Fn959(m, au)
	a = m.M
	if bj != 0 {
		i = bj
		goto E
	}
	f = d
	g = J
	h = 364
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
L:
	ct = 0
	E = ct
	r = ct
	F = cq
	v = i
	G = cr
	H = cs
	goto f
M:
	cp = 0
	cq = cp
	cr = 364
	cs = cp
	goto L
aB:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aH
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bm, dn)
	a = m.M
	if do == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bn = Fn959(m, av)
	a = m.M
	if bn == 0 {
		goto M
	}
	k = bn
	goto F
N:
	aE = 0
	E = aE
	r = k
	F = aE
	v = i
	G = 364
	H = aE
	goto f
aC:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aI
	}
	dr = m.G17
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bq, ds)
	a = m.M
	if dt == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	br = Fn959(m, aw)
	a = m.M
	if br == 0 {
		goto N
	}
	p = br
	goto G
H:
	if bt == 0 {
		goto aJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if dv != 0 {
		dw = Fn960(m, k, p)
		a = m.M
		q = dw
		goto I
	}
aJ:
	dx = Fn961(m, k, p)
	a = m.M
	q = dx
	goto I
aD:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	dy = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[16])))
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bC == 0 {
		goto aK
	}
	dA = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, Y, bB)
	a = m.M
	l = dA
aL:
	if l != 0 {
		goto aM
	}
	cq = 0
	cr = ax
	cs = q
	goto L
aK:
	dB = m.Env.PyObject_GetAttr(m, Y, bB)
	a = m.M
	l = dB
	goto aL
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
aN:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	O = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483647), ay)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto n
	}
	az = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		bG = az
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto n
	}
	bG = bF
aO:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if O == 0 {
		bI = 0
		E = ay
		r = bI
		F = bI
		v = i
		G = ax
		H = q
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dF = m.G28
	if dE == dF {
		goto aP
	}
	C = 0
	bN = b + 68
	bO = -2147483646
	P = i
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	j = Fn966(m, P, bN, bO)
	a = m.M
	if C == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if j != 0 {
		goto aR
	}
	f = d
	g = 0
	h = 364
	goto a
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
aS:
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + 1
aT:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	C = aB
	bN = b + 64
	bO = 3
	P = aA
	goto aQ
aR:
	bX = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[12])))
	aC = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[18])))
	dH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aC, dH)
	a = m.M
	if Q == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		o = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	o = Q
U:
	dL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dM = m.G28
	if dL != dM {
		goto aV
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
aW:
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b2 + 1
aX:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	dN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[19])))
	if b5 == 0 {
		goto aY
	}
	t = b5
	S = R
	T = ac
	b7 = 2
	b8 = b + 64
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b9 + 1
a0:
	u = m.Env.PyObject_Vectorcall(m, T, b8, b7, t)
	a = m.M
	if S == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	cg = 365
	if u == 0 {
		f = d
		g = j
		h = cg
		goto a
	}
	D = m.Env.PyNumber_InPlaceOr(m, e, u)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if D == 0 {
		goto a1
	}
	if 1073741823 < ad {
		goto Y
	}
	ch = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		ai = D
		aj = d
		ak = j
		goto az
	}
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	aF = D
	aG = D
	aH = d
	aI = cl
	aJ = j
	goto ay
aU:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aa
	}
	dI = m.G17
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bZ, dJ)
	a = m.M
	if dK != 0 {
		goto a2
	}
	f = d
	g = j
	h = 365
	goto a
aa:
	b0 = Fn959(m, aC)
	a = m.M
	if b0 != 0 {
		o = b0
		goto U
	}
	f = d
	g = j
	h = 365
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a3:
	ae = o
	af = j
	ag = 365
	ah = 0
	goto aE
aY:
	co = 0
	E = ac
	r = co
	F = j
	v = R
	G = 365
	H = co
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	dO = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[19])))
	if b6 == aD {
		goto a3
	}
	t = b6
	S = aD
	T = o
	b7 = -2147483647
	b8 = b + 68
	goto aZ
a1:
	if 1073741823 < ad {
		f = d
		g = j
		h = cg
		goto a
	}
	cm = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	cn = 365
	if cm == 0 {
		cC = j
		cD = cn
		cE = u
		goto aF
	}
	f = d
	g = j
	h = cn
	goto a
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, a0, c7, W, a1, au, a2, av, a3, c8, c9, aw, a4, ax, a5 int32
	var X, da, db, dc, dd, de, a6, ay, az, a7, df, a8, a9, aA, x, y int32
	var dg, dh, di, dj, ba, bb, z, H, dk, aB, dl, I, bc, bd, dm, dn int32
	var do, be, i, bf, dp, dq, bg, bh, bi, bj, bk, Y, bl, dr, bm, ds int32
	var aC, Z, aa, ab, bn, ac, c, J, bo, f, k, g, dt, du, bp, dv int32
	var aD, bq, aE, br, aF, bs, aG, bt, bu, dw, dx, dy, aH, bv, bw, K int32
	var d, bx, dz, dA, by, bz, ad, bA, dB, bB, aI, bC, bD, L, dC, dD int32
	var dE, dF, bE, bF, bG, dG, dH, dI, ae, bH, aJ, bI, bJ, aK, bK, N int32
	var O, bL, bM, j, bN, bO, dJ, aL, p, P, dK, dL, bP, bQ, bR, bS int32
	var bT, e, h, bU, bV, bW, bX, bY, dM, aM, dN, Q, bZ, b0, dO, dP int32
	var dQ, b1, n, dR, dS, aN, aO, b2, b3, b4, b5, R, b6, A, b7, l int32
	var b8, b9, ca, cb, aP, af, dT, dU, dV, dW, cc, cd, ce, cf, cg, dX int32
	var aQ, dY, S, ch, ci, cj, dZ, d0, d1, aR, d2, aS, T, ck, cl, d3 int32
	var d4, ag, cm, cn, co, cp, cq, cr, cs, ct, B, C, cu, cv, cw, cx int32
	var cy, cz, d5, cA, cB, d6, d7, d8, q, o, r, s, t, cC, cD, aT int32
	var aU, aV, aW, cE, cF, cG, cH, ah, ai, aj, ak, al, cI, am, u, v int32
	var an, D, ao, w, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aX, aY, aZ int32
	var cS, E, F, G, cT, cU, cV, cW, ap, cX, cY, aq, cZ, c0, U, ar int32
	var d9, ea, eb, as, c1, c2, at, c3, c4, c5, V int32
	var ec int64
	_, _, _, _, _ = dc, dF, dI, d8, eb
	c6 = m.G0
	b = c6 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	ec = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ec
	if l3 == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto y
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto z
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 69909
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 21592
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, X+102398, b+48)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	c5 = m.G1
	Fn956(m, c5+69890, 804, c5+2608)
	a = m.M
	V = 0
f:
	m.G0 = b + 128
	return V
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c1 {
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c2
	if c2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 69909
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 21592
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ar+102398, b+80)
	a = m.M
	goto d
af:
	U = x + 2
	goto b
ag:
	U = x + 3
	goto b
g:
	bb = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dk = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[12])))
	aB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[22])))
	dl = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aB, dl)
	a = m.M
	if I == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		i = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
	i = I
A:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dp = m.G12
	if bf == dp {
		goto ai
	}
	dq = m.G29
	if bf != dq {
		goto aj
	}
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg <= 1073741823 {
		goto ak
	}
	ac = 0
	c = i
	J = 0
l:
	bo = 0
	f = bo
	k = ac
	g = bo
h:
	if J != 0 {
		goto al
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dt != du {
		goto am
	}
	if bp <= k {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dv+k<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bq < 1073741824 {
		aF = aD
		bs = bq
		goto B
	}
	aG = aD
C:
	K = k + 1
	d = aG
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = m.G29
	if bx == dz {
		goto ao
	}
	dA = m.G12
	if bx != dA {
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 2 {
		L = by
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bA {
		bB = bz
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bA + 1
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = dB
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bC <= 1073741823 {
		bJ = ad
		aK = aI
		bK = bC
		goto E
	}
	N = ad
	O = aI
F:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		e = N
		h = O
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM == 0 {
		bR = d
		bS = N
		bT = O
		goto G
	}
	e = N
	h = O
j:
	if f == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bY = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[12])))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[23])))
	dN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aM, dN)
	a = m.M
	if Q == 0 {
		goto ar
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		n = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ + 1
	n = Q
H:
	dR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dS = m.G28
	if dR == dS {
		goto as
	}
	R = n
	b6 = -2147483646
	A = 0
	b7 = b + 116
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	l = Fn966(m, R, b7, b6)
	a = m.M
	if A == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	aP = 813
	af = 0
	if l == af {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	dT = m.G23
	if l == dT {
		goto J
	}
	dU = m.G24
	if l == dU {
		goto J
	}
	dV = m.G5
	if l != dV {
		goto au
	}
J:
	dW = m.G23
	cd = base.B2i32(l == dW)
av:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if cd != 0 {
		goto q
	}
	if H != e {
		f = e
		k = K
		g = h
		goto h
	}
	cg = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[12])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[24])))
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aQ, dY)
	a = m.M
	if S == 0 {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if ch < 1073741824 {
		goto ax
	}
	if H != S {
		f = e
		k = K
		g = h
		goto h
	}
q:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	ag = m.Env.PyObject_VectorcallMethod(m, d4, b+112, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if ag != 0 {
		goto az
	}
	aT = e
	aU = c
	aV = h
	aW = 814
aA:
	if aU == 0 {
		aX = aT
		aY = aV
		aZ = aW
		goto M
	}
	cE = aT
	cF = aU
	cG = aV
	cH = aW
aB:
	ah = cE
	ai = cF
	aj = cG
	ak = cH
	al = 0
p:
	cI = 0
	am = ah
	u = cI
	v = cI
	an = aj
	D = ai
	ao = ak
	w = al
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cJ {
		goto N
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cK
	if cK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if u == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto t
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	aX = am
	aY = an
	aZ = ao
M:
	cS = m.G1
	Fn956(m, cS+69890, aZ, cS+2608)
	a = m.M
	E = 0
	F = aX
	G = aY
O:
	if F == 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto v
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cV {
		goto w
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cW
	if cW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		goto x
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		V = E
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cZ {
		V = E
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c0
	if c0 != 0 {
		V = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = E
	goto f
P:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aA = l2
		goto aC
	}
	ay = l2
	az = b + 104 + l2<<2
	a7 = a6
aD:
	df = *(*int32)(unsafe.Add(a, uint32(az)))
	if df == 0 {
		U = ay
		goto b
	}
	a8 = ay + 1
	a9 = a7 + -1
	if a9 != 0 {
		ay = a8
		az = az + 4
		a7 = a9
		goto aD
	}
	aA = a8
aC:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = aA
	y = b + 104 + aA<<2
aE:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if dg == 0 {
		U = x
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dh != 0 {
		goto aF
	}
	U = x + 1
	goto b
ac:
	dd = m.G1
	de = Fn1096(m, l3, a1, b+112, b+104, l2, W, dd+69909)
	a = m.M
	if de < 0 {
		goto d
	}
	goto P
y:
	if l2 != 2 {
		goto ae
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto g
z:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	c8 = m.G1
	c9 = Fn1096(m, l3, a1, b+112, b+104, l2, W, c8+69909)
	a = m.M
	if c9 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto P
ad:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	goto z
aF:
	di = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if di == 0 {
		goto af
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dj == 0 {
		goto ag
	}
	ba = x + 4
	if ba != 2 {
		x = ba
		y = y + 16
		goto aE
	}
	goto g
Q:
	cR = 0
	aX = cR
	aY = cR
	aZ = 811
	goto M
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aK
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bd, dn)
	a = m.M
	if do == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	be = Fn959(m, aB)
	a = m.M
	if be == 0 {
		goto Q
	}
	i = be
	goto A
a:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	aT = q
	aU = s
	aV = r
	aW = t
	goto aA
S:
	if 1073741823 < aC {
		ac = Z
		c = aa
		J = ab
		goto l
	}
	bn = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		ac = Z
		c = aa
		J = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ac = Z
	c = aa
	J = ab
	goto l
aj:
	bj = 811
	bk = 0
	Y = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if Y != 0 {
		goto aL
	}
	bl = 0
	q = bk
	o = i
	r = bl
	s = bl
	t = bj
	goto a
ak:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	bi = 0
	aC = bh
	Z = bi
	aa = i
	ab = bi
	goto S
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	if bm == 0 {
		q = bk
		o = i
		r = 0
		s = Y
		t = bj
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = ds
	Z = -1
	aa = Y
	ab = bm
	goto S
T:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto U
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	d5 = Fn1105(m)
	a = m.M
	if d5 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cA = m.G1
	if p != 0 {
		goto aN
	}
	cB = 21592
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA + cB
	d6 = m.G35
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cA+44210, b+32)
	a = m.M
aM:
	am = f
	u = p
	v = 0
	an = g
	D = c
	ao = 811
	w = 0
	goto r
V:
	cE = e
	cF = c
	cG = h
	cH = 813
	goto aB
c:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		E = cu
		F = B
		G = C
		goto O
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	E = cw
	F = B
	G = C
	goto O
W:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = cs
	C = ct
	goto c
i:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv <= 1073741823 {
		goto aP
	}
	B = f
	C = g
	goto c
al:
	bt = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bt != 0 {
		K = k
		d = bt
		goto an
	}
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto i
	}
	dw = m.G30
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn981(m, bu, dx)
	a = m.M
	if dy != 0 {
		goto aQ
	}
	aH = 0
	am = f
	u = aH
	v = aH
	an = g
	D = c
	ao = 811
	w = aH
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
	aG = aF
	goto C
am:
	if bp <= k {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < br {
		aG = aE
		goto C
	}
	aF = aE
	bs = br
	goto B
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aP:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		B = f
		C = g
		goto c
	}
	cs = f
	ct = g
	goto W
G:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = bS
	h = bT
	goto j
ap:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aR
	}
	q = f
	o = d
	r = g
	s = c
	t = 811
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bK + 1
	N = bJ
	O = aK
	goto F
aS:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH + 1
aT:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bI {
		N = ae
		O = aJ
		goto F
	}
	bJ = ae
	aK = aJ
	bK = bI
	goto E
D:
	if L < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dC = m.G1
	dD = m.G35
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+102482, b)
	a = m.M
	q = f
	o = d
	r = g
	s = c
	t = 811
	goto a
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 2 {
		goto aS
	}
	L = bD
	goto D
aU:
	bE = 811
	if L < 0 {
		q = f
		o = d
		r = g
		s = c
		t = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	bF = m.G1
	if L == 1 {
		goto aV
	}
	bG = 21592
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF + bG
	dG = m.G35
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, bF+44210, b+16)
	a = m.M
	q = f
	o = d
	r = g
	s = c
	t = bE
	goto a
aV:
	bG = 102944
	goto aW
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	p = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if p == 0 {
		cx = 0
		goto T
	}
	P = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		cx = 1
		goto T
	}
	dK = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dL = Fn1103(m, dK, 2)
	a = m.M
	if !(0 <= dL) {
		am = f
		u = p
		v = P
		an = g
		D = c
		ao = 811
		w = j
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		e = p
		h = P
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		e = p
		h = P
		goto j
	}
	bR = j
	bS = p
	bT = P
	goto G
ar:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	dO = m.G17
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b0, dP)
	a = m.M
	if dQ == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn959(m, aM)
	a = m.M
	if b1 == 0 {
		goto V
	}
	n = b1
	goto H
as:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	R = aN
	b6 = 3
	A = aO
	b7 = b + 112
	goto at
au:
	cc = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto av
	}
	q = e
	o = l
	r = h
	s = c
	t = 813
	goto a
Z:
	if 1073741823 < aS {
		goto aa
	}
	ck = aS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	if H != T {
		f = e
		k = K
		g = h
		goto h
	}
	goto q
aw:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a0
	}
	dZ = m.G17
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, cj, d0)
	a = m.M
	if d1 == 0 {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	aR = Fn959(m, aQ)
	a = m.M
	if aR == 0 {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = d2
	T = aR
	goto Z
ax:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = ci
	aS = ci
	T = S
	goto Z
aa:
	if H != T {
		f = e
		k = K
		g = h
		goto h
	}
	goto q
az:
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		B = e
		C = h
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		B = e
		C = h
		goto c
	}
	cs = e
	ct = h
	goto W
aN:
	cB = 102944
	goto aO
}
func Fn3328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, ar, cu, J, as, Z, at, aa, au, cv, cw, ab, av, ac, aw int32
	var K, cx, cy, cz, cA, cB, ax, ad, ae, ay, cC, az, aA, af, z, A int32
	var cD, cE, cF, cG, aB, cH, aC, ag, c, cI, aD, cJ, cK, i, aE, cL int32
	var cM, d, aF, ah, aG, aH, aI, aJ, aK, aL, h, cN, cO, aM, cP, cQ int32
	var cR, L, ai, aN, aO, aP, aQ, aR, C, aS, aT, aj, ak, al, cS, cT int32
	var am, aU, cU, cV, an, aV, cW, cX, ao, q, aW, aX, cY, N, cZ, aY int32
	var c0, c1, g, aZ, a0, a1, a2, D, a3, c2, c3, O, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, c4, be, c5, c6, r, s, bf, bg, c7, bh int32
	var c8, bi, c9, da, bj, bk, bl, bm, db, bn, dc, bo, dd, de, j, bp int32
	var bq, br, df, dg, bs, k, bt, ap, bu, bv, bw, dh, bx, di, by, dj int32
	var dk, l, bz, dl, dm, dn, do, bA, bB, bC, bD, bE, dp, dq, bF, dr int32
	var bG, ds, dt, t, bH, bI, bJ, bK, du, bL, dv, bM, dw, dx, n, bN int32
	var bO, bP, dy, dz, P, bQ, aq, bR, bS, bT, bU, bV, bW, bX, dA, dB int32
	var Q, bY, bZ, b0, b1, b2, b3, b4, b5, u, v, w, B, b6, b7, b8 int32
	var b9, R, S, ca, cb, cc, cd, ce, cf, e, f, cg, dC, T, E, F int32
	var ch, x, y, ci, cj, o, p, U, ck, cl, V, cm, cn, G, W, dD int32
	var dE, dF, X, co, cp, Y, cq, cr, cs, H, I int32
	var dG int64
	_, _ = cz, dF
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	dG = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
		goto r
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto s
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 67900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21592
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+102398, b)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	cs = m.G1
	Fn3161(m, cs+67772, 605, cs+811)
	a = m.M
	H = b
	I = 0
h:
	m.G0 = H + 80
	return I
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cp
	if cp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 67900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21592
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, W+102398, b+32)
	a = m.M
	goto f
R:
	G = z + 2
	goto d
S:
	G = z + 3
	goto d
i:
	cH = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[28])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aD == 0 {
		goto T
	}
	cJ = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = cJ
U:
	if i == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cM, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto l
	}
	ah = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		aH = ah
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG
W:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if d == 0 {
		goto t
	}
	aJ = 618
	aK = m.Env.PyObject_Size(m, ag)
	a = m.M
	if aK != -1 {
		goto X
	}
	e = 0
	f = aJ
a:
	cg = m.G1
	Fn3161(m, cg+67772, f, cg+811)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	T = dC
	E = e
	F = 0
u:
	if 1073741823 < T {
		x = E
		y = F
		goto m
	}
	ch = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		x = E
		y = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = E
	y = F
m:
	if x == 0 {
		o = b
		p = y
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		o = b
		p = y
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		o = b
		p = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = b
	p = y
e:
	U = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if U == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if V == 0 {
		H = o
		I = p
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		H = o
		I = p
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		H = o
		I = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = o
	I = p
	goto h
v:
	ax = (2 - l2) & 3
	if ax == 0 {
		af = l2
		goto Y
	}
	ad = l2
	ae = b + 56 + l2<<2
	ay = ax
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cC == 0 {
		G = ad
		goto d
	}
	az = ad + 1
	aA = ay + -1
	if aA != 0 {
		ad = az
		ae = ae + 4
		ay = aA
		goto Z
	}
	af = az
Y:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = af
	A = b + 56 + af<<2
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if cD == 0 {
		G = z
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cE != 0 {
		goto ab
	}
	G = z + 1
	goto d
O:
	cA = m.G1
	cB = Fn3268(m, l3, as, b+64, b+56, l2, J, cA+67900)
	a = m.M
	if cB < 0 {
		goto f
	}
	goto v
r:
	if l2 != 2 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto i
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cv = m.G1
	cw = Fn3268(m, l3, as, b+64, b+56, l2, J, cv+67900)
	a = m.M
	if cw < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto s
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cF == 0 {
		goto R
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cG == 0 {
		goto S
	}
	aB = z + 4
	if aB != 2 {
		z = aB
		A = A + 16
		goto aa
	}
	goto i
T:
	cK = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = cK
	goto U
w:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	e = ce
	f = cf
	goto a
x:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if ca <= 1073741823 {
		goto ag
	}
	e = 0
	f = S
	goto a
b:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if q == 0 {
		goto ah
	}
	cZ = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[30])))
	if N == 0 {
		goto ai
	}
	c0 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	g = c0
aj:
	if g != 0 {
		goto ak
	}
	e = 0
	f = 619
	goto a
o:
	q = base.B2i32(ao != 0)
	goto b
al:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = cW - cX
	goto o
t:
	aV = m.G1
	Fn3161(m, aV+67772, 615, aV+811)
	a = m.M
	o = b
	p = 0
	goto e
X:
	aL = 0
	h = m.Env.PyLong_FromSsize_t(m, aK)
	a = m.M
	if h == aL {
		e = aL
		f = aJ
		goto a
	}
	cN = m.G5
	if h != cN {
		goto am
	}
	cO = m.G5
	if d != cO {
		goto z
	}
	q = 0
	goto b
A:
	if 0 <= an {
		q = an
		goto b
	}
	R = h
	S = 618
	goto x
z:
	cU = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	cV = Fn3284(m, cU)
	a = m.M
	an = cV
	goto A
am:
	if d == h {
		q = 0
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G22
	if aM == cP {
		cQ = Fn3329(m, d, h)
		a = m.M
		an = cQ
		goto A
	}
	cR = m.G25
	if aM != cR {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if L != ai {
		goto an
	}
	C = int32(uint32(L) >> 3)
ao:
	aS = 0
	if C == aS {
		q = aS
		goto b
	}
	if C == 1 {
		goto al
	}
	aT = C<<2 + 8
	aj = C
	ak = d + aT
	al = h + aT
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(ak)))
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	am = cS - cT
	if uint32(aj) < 2 {
		ao = am
		goto o
	}
	aU = -4
	if am == 0 {
		aj = aj + -1
		ak = ak + aU
		al = al + aU
		goto ap
	}
	ao = am
	goto o
an:
	aN = 3
	aO = L & aN
	if aO != ai&aN {
		q = 1
		goto b
	}
	aP = 1
	aQ = 3
	aR = int32(uint32(L) >> (uint(aQ) % 32))
	if base.B2i32(aR-int32(uint32(ai)>>(uint(aQ)%32)) != 0)&base.B2i32(aO != aP) != 0 {
		q = aP
		goto b
	}
	C = aR
	goto ao
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if u == 0 {
		e = v
		f = w
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		e = v
		f = w
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 == 0 {
		cd = u
		ce = v
		cf = w
		goto w
	}
	e = v
	f = w
	goto a
ah:
	c4 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[31])))
	if N == 0 {
		goto aq
	}
	c5 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	r = c5
ar:
	if r != 0 {
		goto as
	}
	e = 0
	f = 623
	goto a
ai:
	c1 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	g = c1
	goto aj
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
at:
	a0 = 619
	a1 = 0
	a2 = m.Env.PyObject_Size(m, ag)
	a = m.M
	if a2 == -1 {
		u = g
		v = a1
		w = a0
		B = g
		goto j
	}
	D = m.Env.PyLong_FromSsize_t(m, a2)
	a = m.M
	if D == 0 {
		u = g
		v = a1
		w = a0
		B = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	a3 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	O = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483644), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if O == 0 {
		e = 0
		f = 619
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bc <= 1073741823) {
		o = b
		p = d
		goto e
	}
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	T = bd
	E = 0
	F = d
	goto u
aq:
	c6 = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	r = c6
	goto ar
as:
	s = Fn3282(m, r, d, 1)
	a = m.M
	if s == 0 {
		R = r
		S = 623
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	c7 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[31])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bi == 0 {
		goto au
	}
	c9 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, s)
	a = m.M
	bj = c9
av:
	bk = 0
	if bk <= bj {
		goto aw
	}
	u = 0
	v = bk
	w = 623
	B = s
	goto j
au:
	da = m.Env.PyObject_SetAttr(m, c, bh, s)
	a = m.M
	bj = da
	goto av
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	db = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[34])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bo == 0 {
		goto ax
	}
	dd = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	j = dd
ay:
	bp = 626
	if j != 0 {
		goto az
	}
	e = 0
	f = bp
	goto a
ax:
	de = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	j = de
	goto ay
az:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aA:
	br = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = 0
	k = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483646), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto p
	}
	ap = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		bv = ap
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu
aB:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		e = bs
		f = bp
		goto a
	}
	dh = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[37])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if by == 0 {
		goto aC
	}
	dj = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	l = dj
aD:
	bz = 627
	if l != 0 {
		goto aE
	}
	e = k
	f = bz
	goto a
aC:
	dk = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	l = dk
	goto aD
aE:
	dl = m.G23
	if l == dl {
		goto I
	}
	dm = m.G24
	if l == dm {
		goto I
	}
	dn = m.G5
	if l != dn {
		goto aF
	}
I:
	do = m.G23
	bC = base.B2i32(l == do)
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bC == 0 {
		goto c
	}
	dp = m.G5
	if k == dp {
		goto c
	}
	dq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[31])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bG == 0 {
		goto aH
	}
	ds = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	t = ds
aI:
	if t != 0 {
		goto aJ
	}
	e = k
	f = bz
	goto a
K:
	u = b4
	v = k
	w = 627
	B = b5
	goto j
aF:
	bA = 0
	bB = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bB < bA {
		b4 = bA
		b5 = l
		goto K
	}
	bC = bB
	goto aG
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2 <= 1073741823 {
		goto aK
	}
	x = k
	y = d
	goto m
aH:
	dt = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	t = dt
	goto aI
aJ:
	bH = 0
	bI = Fn3330(m, t, k)
	a = m.M
	if bI < bH {
		b4 = bH
		b5 = t
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if bI == 0 {
		goto c
	}
	du = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[30])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bM == 0 {
		goto aL
	}
	dw = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	n = dw
aM:
	bN = 628
	if n != 0 {
		goto aN
	}
	e = k
	f = bN
	goto a
aL:
	dx = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	n = dx
	goto aM
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
aO:
	bP = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	P = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto q
	}
	aq = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		bS = aq
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR
aP:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if P == 0 {
		e = k
		f = bN
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aQ:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if Q == 0 {
		e = k
		f = 629
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
aK:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	T = b3
	E = k
	F = d
	goto u
ag:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	cc = 0
	if cb != 0 {
		e = cc
		f = S
		goto a
	}
	cd = R
	ce = cc
	cf = S
	goto w
}
func Fn3656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, cH, b, aL, aM, aq, ar, aN, as, aO, at, aP, cI, cJ, aQ, N int32
	var aR, au, aS, cK, O, aT, av, cL, P, cM, cN, cO, Q, aU, aV, R int32
	var aW, aX, S, aY, aw, ax, ay, aZ, T, a0, az, cP, U, a1, c, n int32
	var cQ, d, cR, cS, cT, o, cU, a2, a3, a4, cV, cW, cX, V, a5, a6 int32
	var W, a7, a8, a9, ba, bb, bc, bd, be, cY, cZ, c0, c1, c2, X, c3 int32
	var c4, i, c5, c6, bf, Y, bg, bh, aA, bi, bj, aB, bk, aC, c7, c8 int32
	var g, bl, c9, aD, da, z, bm, bn, db, dc, dd, bo, f, aE, bp, bq int32
	var de, df, A, dg, dh, aF, aG, br, bs, bt, bu, bv, B, p, bw, q int32
	var bx, by, bz, bA, bB, bC, r, bD, bE, bF, bG, C, bH, bI, di, dj int32
	var Z, bJ, bK, bL, bM, bN, bO, dk, dl, bP, aa, bQ, dm, aH, dn, D int32
	var bR, bS, do, dp, dq, bT, h, dr, ds, aI, aJ, bU, bV, bW, bX, s int32
	var E, bY, bZ, t, b0, b1, b2, b3, F, b4, b5, b6, dt, du, ab, b7 int32
	var b8, b9, ca, cb, cc, G, cd, dv, dw, ac, ce, cf, cg, ch, ci, cj int32
	var aK, ck, cl, cm, cn, co, cp, cq, cr, ad, ae, af, dx, dy, dz, dA int32
	var dB, u, v, j, w, x, cs, ct, ag, ah, ai, aj, cu, cv, H, I int32
	var J, ak, al, am, cw, cx, k, l, cy, cz, e, cA, y, an, cB, cC int32
	var ao, cD, cE, ap, cF, cG, K int32
	var dC, dD int64
	_, _, _, _, _ = cO, cU, cX, c2, dB
	L = 0
	cH = m.G0
	b = cH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aL = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == L {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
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
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50120
	cU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	a2 = o + 4913
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 1 {
		goto ae
	}
	a3 = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if l2 < 1 {
		goto ag
	}
	a4 = o + 21592
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, o+102398, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	a9 = m.G1
	Fn3575(m, a9+50045, 57, a9+2254)
	a = m.M
	K = 0
e:
	m.G0 = b + 128
	return K
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		K = y
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cF {
		K = y
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cG
	if cG != 0 {
		K = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	K = y
	goto e
a:
	cA = m.G1
	Fn3575(m, cA+50045, e, cA+2254)
	a = m.M
	y = 0
	goto m
y:
	if bb == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if bd == 0 {
		goto ai
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be != 0 {
		goto aj
	}
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = m.G1
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+60018, b+32)
	a = m.M
	e = 60
	goto a
ak:
	ba = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto y
	}
	e = 60
	goto a
f:
	cQ = m.G23
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cQ == d {
		goto A
	}
	cR = m.G24
	if d == cR {
		goto A
	}
	cS = m.G5
	if d != cS {
		goto ak
	}
A:
	cT = m.G23
	bb = base.B2i32(d == cT)
	goto y
u:
	switch l2 + -1 {
	case 0:
		aw = 0
		ax = L
		goto B
	case 1:
		aX = L
		goto C
	case 2:
		goto al
	default:
		goto ab
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
v:
	cI = m.G1
	cJ = Fn3631(m, l3, l1+l2<<2, b+96, b+112, l2, aq, cI+50120)
	a = m.M
	if cJ < 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ != 0 {
		au = aQ
		goto am
	}
	N = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	au = N
am:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS != 0 {
		av = aS
		goto ao
	}
	cK = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[43])))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	av = O
ao:
	if l2 != 0 {
		c = au
		n = av
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cL != 0 {
		c = au
		n = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P + 102944
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, P+102398, b+64)
	a = m.M
	goto j
w:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	goto v
x:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto w
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto x
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	if aw != 0 {
		az = aw
		goto au
	}
	T = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	az = T
au:
	if ax != 0 {
		c = az
		n = ax
		goto f
	}
	cP = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[43])))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a1 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	c = az
	n = U
	goto f
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	aw = S
	ax = aX
	goto B
al:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	aX = R
	goto C
ac:
	a2 = o + 5666
	goto ad
ae:
	a3 = 1
	goto af
ag:
	a4 = o + 102944
	goto ah
g:
	if k == 0 {
		e = l
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		e = l
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto a
D:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		k = al
		l = am
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		k = al
		l = am
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	k = al
	l = am
	goto g
h:
	if H == 0 {
		k = I
		l = J
		goto g
	}
	ak = H
	al = I
	am = J
	goto D
E:
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		H = ag
		I = ah
		J = ai
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		H = ag
		I = ah
		J = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	H = ag
	I = ah
	J = ai
	goto h
c:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if x == 0 {
		H = u
		I = v
		J = w
		goto h
	}
	ag = u
	ah = v
	ai = w
	aj = x
	goto E
i:
	dx = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx
	dy = m.G1
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, dy+60018, b+48)
	a = m.M
	u = 0
	v = ad
	j = c
	w = 61
	x = ae
	goto c
G:
	cr = 0
	u = cr
	v = cr
	j = c
	w = aC
	x = cq
	goto c
p:
	cq = g
	goto G
H:
	u = 0
	v = co
	j = c
	w = aC
	x = cp
	goto c
q:
	ak = c
	al = 0
	am = 63
	goto D
az:
	if 1073741823 < Y {
		e = X
		goto a
	}
	cn = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = X
	goto a
b:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		y = ck
		goto m
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	y = cm
	goto m
r:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto b
z:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[44])))
	bP = Fn3633(m, d, dl)
	a = m.M
	if 0 <= bP {
		goto aA
	}
	e = 62
	goto a
aj:
	X = 60
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[46])))
	i = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	if i == 0 {
		e = X
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[47])))
	bf = m.Env.PySequence_Contains(m, c6, i)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf < 0 {
		goto az
	}
	if 1073741823 < Y {
		goto I
	}
	bg = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if bf != 1 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aB:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if bi == 0 {
		bj = 0
		ad = bj
		ae = bj
		af = aA
		goto i
	}
	aB = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bk == aB {
		ad = aB
		ae = aB
		af = aA
		goto i
	}
	aC = 61
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[48])))
	g = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, c8)
	a = m.M
	if g == 0 {
		cq = 0
		goto G
	}
	bl = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[49])))
	aD = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[50])))
	da = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aD, da)
	a = m.M
	if z == 0 {
		goto aC
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		f = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	f = z
J:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if bp == 0 {
		ad = f
		ae = g
		af = aE
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		ad = f
		ae = g
		af = aE
		goto i
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[46])))
	A = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, df)
	a = m.M
	if A == 0 {
		co = f
		cp = g
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dh = m.G28
	if dg == dh {
		goto aD
	}
	bv = b + 100
	B = f
	p = 0
	bw = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	q = Fn3581(m, B, bv, bw)
	a = m.M
	if p == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if q == 0 {
		goto p
	}
	r = Fn3657(m, g, q)
	a = m.M
	if r != 0 {
		goto aF
	}
	u = q
	v = 0
	j = c
	w = aC
	x = g
	goto c
aC:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aG
	}
	db = m.G17
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bn, dc)
	a = m.M
	if dd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bo = Fn3589(m, aD)
	a = m.M
	if bo == 0 {
		goto p
	}
	f = bo
	goto J
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < br {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = br + 1
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bv = b + 96
	B = aF
	p = aG
	bw = 2
	goto aE
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	C = Fn3657(m, r, n)
	a = m.M
	if C == 0 {
		co = r
		cp = 0
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, dj, b+96, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto Q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if Z == 0 {
		e = 61
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO == 0 {
		aK = Z
		goto r
	}
	goto b
aA:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP == 0 {
		goto aJ
	}
	if 1073741823 < aa {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
aK:
	bQ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[49])))
	aH = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[50])))
	dn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aH, dn)
	a = m.M
	if D == 0 {
		goto aL
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		h = D
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bR + 1
	h = D
S:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = m.G28
	if dr == ds {
		goto aM
	}
	s = 0
	E = h
	bY = b + 100
	bZ = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	t = Fn3581(m, E, bY, bZ)
	a = m.M
	if s == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if t == 0 {
		goto q
	}
	F = Fn3657(m, t, n)
	a = m.M
	if F != 0 {
		goto aO
	}
	b4 = 0
	u = c
	v = b4
	j = t
	w = 63
	x = b4
	goto c
aJ:
	if 1073741823 < aa {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
aP:
	G = Fn3657(m, d, n)
	a = m.M
	if G != 0 {
		goto aQ
	}
	cd = 0
	ag = cd
	ah = cd
	ai = 65
	aj = c
	goto E
aL:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aR
	}
	do = m.G17
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bS, dp)
	a = m.M
	if dq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bT = Fn3589(m, aH)
	a = m.M
	if bT == 0 {
		goto q
	}
	h = bT
	goto S
aM:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	s = aJ
	E = aI
	bY = b + 96
	bZ = 2
	goto aN
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, du, b+96, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if ab == 0 {
		e = 63
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cb {
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc
	if cc == 0 {
		aK = ab
		goto r
	}
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, dw, b+96, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	if ac == 0 {
		e = 65
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto b
	}
	aK = ac
	goto r
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cQ, b, cR, ao, ap, aE, cS, cT, w, X, cU, cV, cW, Y, aF int32
	var c, cX, aG, cY, aH, cZ, Z, c0, c1, c2, aI, aJ, c3, j, aK, aL int32
	var aM, c4, c5, aa, aN, aq, aO, aP, aQ, aR, aS, c6, aT, c7, aU, c8 int32
	var c9, k, aV, aW, aX, da, db, d, aY, ar, aZ, a0, a1, a2, dc, dd int32
	var a3, a4, ab, a5, de, as, ac, a6, df, a7, at, a8, a9, K, dg, dh int32
	var di, dj, ba, bb, bc, dk, dl, dm, ad, bd, ae, be, au, bf, bg, bh int32
	var bi, av, L, N, O, bj, bk, g, bl, bm, dn, do, af, x, bn, dp int32
	var D, dq, P, dr, ds, bo, bp, bq, br, bs, bt, l, p, i, dt, bu int32
	var du, bv, dv, dw, bw, bx, by, bz, dx, bA, dy, bB, dz, dA, bC, bD int32
	var bE, bF, dB, bG, dC, bH, dD, dE, bI, bJ, bK, bL, dF, bM, dG, bN int32
	var dH, dI, n, dJ, dK, dL, dM, bO, bP, bQ, bR, dN, bS, dO, bT, dP int32
	var dQ, u, dR, bU, bV, ag, dS, dT, dU, bW, h, bX, bY, dV, bZ, dW int32
	var b0, dX, dY, e, Q, E, b1, b2, dZ, b3, b4, b5, ah, d0, d1, b6 int32
	var d2, d3, d4, d5, y, d6, d7, v, b7, b8, b9, ca, cb, d8, d9, cc int32
	var ea, eb, aw, cd, ce, cf, cg, R, ch, ci, cj, ck, ec, ed, ai, cl int32
	var cm, cn, co, cp, cq, cr, ee, cs, ef, eg, ct, cu, cv, cw, aj, ax int32
	var ay, cx, cy, eh, ei, ej, ek, el, cz, S, q, r, o, s, t, cA int32
	var cB, az, aA, aB, aC, F, G, H, I, cC, cD, T, U, V, ak, al int32
	var am, cE, cF, z, A, cG, cH, B, C, cI, cJ, cK, cL, f, cM, J int32
	var an, cN, cO, cP, W int32
	var em int64
	_, _, _, _, _ = cW, c2, dj, dm, el
	aD = 0
	cQ = m.G0
	b = cQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	cR = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	if l3 == aD {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 61820
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z + 102944
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, Z+102398, b+48)
	a = m.M
c:
	cP = m.G1
	Fn4278(m, cP+61808, 90, cP+752)
	a = m.M
	W = 0
e:
	m.G0 = b + 128
	return W
s:
	aK = 92
	if j == 0 {
		f = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
R:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	aa = m.Env.PyObject_VectorcallMethod(m, c5, b+112, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto h
	}
	aq = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		aP = aq
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
S:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if aa == 0 {
		f = aK
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	c6 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[54])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aU == 0 {
		goto T
	}
	c8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	k = c8
U:
	aV = 93
	if k == 0 {
		f = aV
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
V:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	d = m.Env.PyObject_VectorcallMethod(m, db, b+112, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto i
	}
	ar = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		a0 = ar
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ
W:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if d == 0 {
		f = aV
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = m.G29
	if a2 == dc {
		goto X
	}
	dd = m.G12
	if a2 != dd {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 != 3 {
		K = a3
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		as = a4
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = de
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a6 {
		a7 = as
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 + 1
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = df
aa:
	at = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 <= 1073741823 {
		bg = ac
		bh = a8
		bi = ab
		av = at
		goto v
	}
	L = ac
	N = ab
	O = at
w:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		l = L
		p = N
		i = O
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk == 0 {
		bq = L
		br = d
		bs = N
		bt = O
		goto x
	}
	l = L
	p = N
	i = O
f:
	dt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[56])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bv == 0 {
		goto ab
	}
	dv = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, p)
	a = m.M
	bw = dv
ac:
	bx = 0
	if bx <= bw {
		goto ad
	}
	q = l
	r = 93
	o = p
	s = i
	t = bx
b:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	az = q
	aA = t
	aB = r
	aC = s
ae:
	if az == 0 {
		T = aA
		U = aB
		V = aC
		goto j
	}
	F = az
	G = aA
	H = aB
	I = aC
k:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		T = G
		U = H
		V = I
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		T = G
		U = H
		V = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	T = G
	U = H
	V = I
j:
	if V == 0 {
		z = T
		A = U
		goto l
	}
	ak = T
	al = U
	am = V
af:
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		z = ak
		A = al
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		z = ak
		A = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	z = ak
	A = al
l:
	if z == 0 {
		f = A
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cG {
		f = A
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cH
	if cH == 0 {
		cK = z
		cL = A
		goto z
	}
	f = A
a:
	cM = m.G1
	Fn4278(m, cM+61808, f, cM+752)
	a = m.M
	J = 0
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an == 0 {
		W = J
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		W = J
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cO
	if cO != 0 {
		W = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = J
	goto e
ag:
	c3 = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	j = c3
	goto s
ah:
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
m:
	cX = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[52])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aH == 0 {
		goto ag
	}
	cZ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	j = cZ
	goto s
q:
	if l2 != 1 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	c = Y
	goto m
r:
	cS = m.G1
	cT = Fn4357(m, l3, l1+l2<<2, b+112, b+100, l2, ao, cS+61820)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cT < 0 {
		goto ah
	}
	if l2 != 0 {
		c = w
		goto m
	}
	if w != 0 {
		c = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 61820
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 102944
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, X+102398, b+80)
	a = m.M
	goto c
P:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	goto r
T:
	c9 = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	k = c9
	goto U
z:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	f = cL
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cI {
		f = C
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cJ
	if cJ != 0 {
		f = C
		goto a
	}
	cK = B
	cL = C
	goto z
n:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	eh = Fn4372(m)
	a = m.M
	if eh != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ei = m.G1
	ej = m.G35
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+44210, b+32)
	a = m.M
ak:
	cz = 93
	S = 0
	if x == S {
		az = aj
		aA = S
		aB = cz
		aC = S
		goto ae
	}
	q = aj
	r = cz
	o = x
	s = S
	t = S
	goto b
x:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	l = bq
	p = bs
	i = bt
	goto f
Y:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto al
	}
	B = d
	C = 93
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
	L = bg
	N = bi
	O = av
	goto w
am:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
an:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ao:
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= bf {
		L = ae
		N = ad
		O = au
		goto w
	}
	bg = ae
	bh = bf
	bi = ad
	av = au
	goto v
u:
	if K < 4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dg = m.G1
	dh = m.G35
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+102482, b)
	a = m.M
	B = d
	C = 93
	goto d
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9 == 3 {
		goto am
	}
	K = a9
	goto u
ap:
	ba = 93
	if K < 0 {
		B = d
		C = ba
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	bb = m.G1
	if K == 1 {
		goto aq
	}
	bc = 21592
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	dk = m.G35
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bb+44210, b+16)
	a = m.M
	B = d
	C = ba
	goto d
aq:
	bc = 102944
	goto ar
al:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(do)+112))
	x = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if x == 0 {
		bn = 0
		aj = bn
		ax = dn + 21592
		ay = bn
		goto n
	}
	dp = m.G1
	D = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if D == 0 {
		aj = 0
		ax = dp + 102944
		ay = 1
		goto n
	}
	dq = m.G1
	P = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if P == 0 {
		aj = D
		ax = dq + 21592
		ay = 2
		goto n
	}
	dr = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ds = Fn4369(m, dr, 3)
	a = m.M
	if !(0 <= ds) {
		q = D
		r = 93
		o = x
		s = P
		t = g
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		l = D
		p = x
		i = P
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		l = D
		p = x
		i = P
		goto f
	}
	bq = D
	br = g
	bs = x
	bt = P
	goto x
ab:
	dw = m.Env.PyObject_SetAttr(m, c, bu, p)
	a = m.M
	bw = dw
	goto ac
ad:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	dx = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[52])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dy)+76))
	if bB == 0 {
		goto as
	}
	dz = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, l)
	a = m.M
	bC = dz
at:
	bD = 0
	if bD <= bC {
		goto au
	}
	F = l
	G = bD
	H = 93
	I = i
	goto k
as:
	dA = m.Env.PyObject_SetAttr(m, c, bA, l)
	a = m.M
	bC = dA
	goto at
au:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	dB = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[57])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if bH == 0 {
		goto av
	}
	dD = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, i)
	a = m.M
	bI = dD
aw:
	bJ = 0
	if bJ <= bI {
		goto ax
	}
	ak = bJ
	al = 93
	am = i
	goto af
av:
	dE = m.Env.PyObject_SetAttr(m, c, bG, i)
	a = m.M
	bI = dE
	goto aw
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	dF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bN == 0 {
		goto ay
	}
	dH = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	n = dH
az:
	if n != 0 {
		goto aA
	}
	f = 94
	goto a
ay:
	dI = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	n = dI
	goto az
aA:
	dJ = m.G23
	if n == dJ {
		goto G
	}
	dK = m.G24
	if n == dK {
		goto G
	}
	dL = m.G5
	if n != dL {
		goto aB
	}
G:
	dM = m.G23
	bP = base.B2i32(n == dM)
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if bP == 0 {
		goto g
	}
	dN = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[52])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bT == 0 {
		goto aD
	}
	dP = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	u = dP
aE:
	if u != 0 {
		goto aF
	}
	f = 96
	goto a
aB:
	bO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bO {
		bP = bO
		goto aC
	}
	B = n
	C = 94
	goto d
g:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[59])))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[60])))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ee)+76))
	if cs == 0 {
		goto aG
	}
	ef = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, cr, cq)
	a = m.M
	ct = ef
aH:
	if 0 <= ct {
		goto aI
	}
	f = 97
	goto a
aD:
	dQ = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	u = dQ
	goto aE
aF:
	dR = m.G1
	bU = 0
	bV = 96
	ag = m.Env.PyObject_Str(m, u)
	a = m.M
	if ag == 0 {
		F = u
		G = bU
		H = bV
		I = 0
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[61])))
	dT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dU = m.G11
	if dT == dU {
		h = ag
		goto I
	}
	bW = Fn4367(m, ag, dS)
	a = m.M
	if bW != 0 {
		h = bW
		goto I
	}
	F = u
	G = bU
	H = bV
	I = 0
	goto k
I:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dV = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[57])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b0 == 0 {
		goto aJ
	}
	dX = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	e = dX
aK:
	Q = 96
	E = 0
	if e != 0 {
		goto aL
	}
	b1 = 0
	q = b1
	r = Q
	o = h
	s = E
	t = b1
	goto b
aJ:
	dY = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	e = dY
	goto aK
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if dZ&1 == 0 {
		goto aM
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		y = e
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 + 1
	y = e
o:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[62])))
	v = m.Env.PyObject_Format(m, y, d7)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto K
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if v != 0 {
		goto aN
	}
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
aM:
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if b4 == 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+64))
	if b5 == 0 {
		goto p
	}
	ah = m.T0[b5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ah == 0 {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d1 = m.G25
	if d0 == d1 {
		y = ah
		goto o
	}
	b6 = Fn4370(m, ah)
	a = m.M
	if b6 != 0 {
		y = b6
		goto o
	}
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
p:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 != 0 {
		q = e
		r = Q
		o = h
		s = E
		t = 0
		goto b
	}
	d3 = m.G1
	d4 = m.G15
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetString(m, d5, d3+65754)
	a = m.M
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	cb = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	cc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	ea = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = 25
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = 31
	cf = 2
	cg = 7
	R = Fn4371(m, b+112, 4, ea+eb+aw, cd<<(uint(aw)%32)>>(uint(ce)%32)+int32(uint32(cd)>>(uint(cf)%32))&cg|(cc<<(uint(aw)%32)>>(uint(ce)%32)+int32(uint32(cc)>>(uint(cf)%32))&cg))
	a = m.M
	if R == 0 {
		q = 0
		r = 95
		o = h
		s = E
		t = v
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto M
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto N
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ai = Fn4270(m, ed, b+108, -2147483647)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	if ai == 0 {
		f = 95
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto g
aG:
	eg = m.Env.PyObject_SetAttr(m, c, cr, cq)
	a = m.M
	ct = eg
	goto aH
aI:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		J = cu
		goto A
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	J = cw
	goto A
}
func Fn5142(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn6263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, ap, cR, T, aP, aq, aQ, ar, aR, as, aS, at, aT, cS, cT int32
	var au, aU, av, aV, aw, aW, ax, aX, U, cU, cV, cW, cX, cY, aY, aZ int32
	var ay, a0, az, cZ, a1, a2, aA, y, z, c0, c1, c2, c3, a3, a4, c4 int32
	var a5, a6, a7, a8, c, c5, a9, c6, c7, j, aB, ba, A, bb, r, bc int32
	var bd, be, bf, c8, bg, c9, bh, da, db, bi, aC, bj, bk, dc, bl, dd int32
	var bm, de, df, k, dg, bn, dh, bo, di, dj, s, bp, bq, br, bs, bt int32
	var bu, dk, dl, e, dm, bv, dn, bw, do, dp, t, G, B, dq, dr, f int32
	var bx, by, ds, dt, bz, bA, bB, du, aD, V, bC, d, aE, dv, bD, bE int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, W, dH, aF, X, bF int32
	var h, bG, dI, dJ, dK, bH, H, bI, bJ, dL, dM, aG, aH, bK, bL, bM int32
	var bN, I, bO, aI, bP, J, bQ, bR, bS, bT, bU, aJ, bV, bW, bX, dN int32
	var bY, dO, bZ, dP, dQ, l, b0, aK, dR, b1, aL, dS, K, dT, C, b2 int32
	var b3, u, b4, b5, b6, b7, dU, b8, dV, b9, dW, dX, ca, cb, cc, cd int32
	var dY, ce, dZ, d0, d1, d2, d3, d4, d5, aM, aN, cf, cg, ch, ci, cj int32
	var i, n, o, p, q, ck, cl, Y, L, Z, aa, ab, cm, cn, N, O int32
	var P, Q, co, cp, D, E, F, ac, ad, ae, cq, cr, v, w, cs, ct int32
	var cu, cv, g, cw, aO, cx, af, ag, cy, cz, x, ah, cA, cB, ai, cC int32
	var cD, aj, cE, cF, R, ak, d6, d7, d8, al, cG, cH, am, cI, cJ, an int32
	var cK, cL, ao, cM, cN, cO, S int32
	var cP, d9, ea int64
	_, _, _ = cW, d5, d8
	cQ = m.G0
	b = cQ - 144
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	ap = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	d9 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ea
	if l3 == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto d
	}
	if T == 0 {
		goto s
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 57414
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U + 21592
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, U+102398, b+16)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	cO = m.G1
	Fn6151(m, cO+57320, 97, cO+1275)
	a = m.M
	S = 0
f:
	m.G0 = b + 144
	return S
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 57414
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21592
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+102398, b+48)
	a = m.M
	goto d
X:
	R = z + 2
	goto c
Y:
	R = z + 3
	goto c
g:
	c4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[69])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a9 == 0 {
		goto Z
	}
	c6 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = c6
aa:
	aB = 98
	if j == 0 {
		g = aB
		goto a
	}
	ba = 0
	A = Fn6264(m, a6, a7)
	a = m.M
	if A != 0 {
		goto ab
	}
	bb = 0
	i = j
	n = bb
	o = ba
	p = bb
	q = aB
b:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if n == 0 {
		D = o
		E = p
		F = q
		goto h
	}
	Y = 0
	L = n
	Z = o
	aa = p
	ab = q
x:
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if Y == 0 {
		D = Z
		E = aa
		F = ab
		goto h
	}
	N = Y
	O = Z
	P = aa
	Q = ab
z:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		D = O
		E = P
		F = Q
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		D = O
		E = P
		F = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = O
	E = P
	F = Q
h:
	if D == 0 {
		v = E
		w = F
		goto l
	}
	ac = D
	ad = E
	ae = F
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		v = ad
		w = ae
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		v = ad
		w = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	v = ad
	w = ae
l:
	if v == 0 {
		g = w
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		g = w
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		g = w
		goto a
	}
	cu = v
	cv = w
ad:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	g = cv
a:
	cw = m.G1
	Fn6151(m, cw+57320, g, cw+1275)
	a = m.M
	aO = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx == aO {
		x = aO
		goto m
	}
	af = cx
	ag = aO
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		x = ag
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		x = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	x = ag
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		S = x
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		S = x
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		S = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	S = x
	goto f
A:
	aY = 0
	aZ = (aY - l2) & 3
	if aZ == aY {
		aA = l2
		goto af
	}
	ay = b + 112 + l2<<2
	a0 = aZ
	az = l2
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cZ == 0 {
		R = az
		goto c
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		ay = ay + 4
		a0 = a2
		az = a1
		goto ag
	}
	aA = a1
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	y = b + 112 + aA<<2
	z = aA
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c0 == 0 {
		R = z
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if c1 != 0 {
		goto ai
	}
	R = z + 1
	goto c
U:
	cX = m.G1
	cY = Fn6255(m, l3, aP, b+80, b+112, l2, T, cX+57414)
	a = m.M
	if cY < 0 {
		goto d
	}
	goto A
s:
	if l2 != 4 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	goto g
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	cS = m.G1
	cT = Fn6255(m, l3, aP, b+80, b+112, l2, T, cS+57414)
	a = m.M
	if cT < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto A
u:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto u
V:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto v
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if c2 == 0 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if c3 == 0 {
		goto Y
	}
	a3 = 4
	a4 = z + a3
	if a4 != a3 {
		y = y + 16
		z = a4
		goto ah
	}
	goto g
Z:
	c7 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = c7
	goto aa
ab:
	r = Fn6265(m, j, A)
	a = m.M
	if r == 0 {
		i = j
		n = A
		o = ba
		p = 0
		q = aB
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	c8 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[69])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bh == 0 {
		goto ar
	}
	da = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, r)
	a = m.M
	bi = da
as:
	aC = 0
	if aC <= bi {
		goto at
	}
	N = r
	O = 0
	P = aC
	Q = 98
	goto z
ar:
	db = m.Env.PyObject_SetAttr(m, c, bg, r)
	a = m.M
	bi = db
	goto as
at:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	dc = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bm == 0 {
		goto au
	}
	de = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	k = de
av:
	if k != 0 {
		goto aw
	}
	g = 99
	goto a
au:
	df = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	k = df
	goto av
aw:
	dg = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[70])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bo == 0 {
		goto ax
	}
	di = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	s = di
ay:
	if s != 0 {
		goto az
	}
	N = k
	O = 0
	P = aC
	Q = 99
	goto z
ax:
	dj = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	s = dj
	goto ay
az:
	bp = 0
	bq = Fn6266(m, k, s)
	a = m.M
	if !(bp <= bq) {
		Y = k
		L = s
		Z = bp
		aa = 0
		ab = 99
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if bq == 0 {
		goto aA
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[71])))
	e = Fn6147(m, dl)
	a = m.M
	if e != 0 {
		goto aB
	}
	g = 100
	goto a
G:
	cj = 0
	i = cg
	n = ch
	o = cj
	p = cj
	q = ci
	goto b
aA:
	dN = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[72])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bZ == 0 {
		goto aC
	}
	dP = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	l = dP
aD:
	if l != 0 {
		goto aE
	}
	g = 101
	goto a
aB:
	dm = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[70])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bw == 0 {
		goto aF
	}
	do = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	t = do
aG:
	G = 100
	B = 0
	if t == B {
		cg = e
		ch = B
		ci = G
		goto G
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[73])))
	f = Fn6267(m, t, dr)
	a = m.M
	if f != 0 {
		goto aH
	}
	i = e
	n = B
	o = t
	p = 0
	q = G
	goto b
aF:
	dp = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	t = dp
	goto aG
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = m.G25
	if ds != dt {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz <= 1073741823 {
		goto aJ
	}
	d = f
p:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G11
	if aE != dv {
		goto aK
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aL
	}
	h = d
q:
	bG = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = Fn6268(m, b+80, dK+34, bH<<25>>31+int32(uint32(bH)>>2)&7)
	a = m.M
	if H != 0 {
		goto aM
	}
	i = e
	n = B
	o = 0
	p = h
	q = G
	goto b
I:
	if 1073741823 < aD {
		d = V
		goto p
	}
	bC = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		d = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = V
	goto p
aI:
	bB = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bB != 0 {
		goto aN
	}
	i = e
	n = B
	o = 0
	p = f
	q = G
	goto b
aJ:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	aD = bA
	V = f
	goto I
aN:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = du
	V = bB
	goto I
J:
	if 1073741823 < aF {
		h = X
		goto q
	}
	bF = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		h = X
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = X
	goto q
aK:
	dw = m.G25
	if aE != dw {
		goto aO
	}
	dx = m.G25
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = dz
K:
	if W != 0 {
		goto aP
	}
	i = e
	n = B
	o = d
	p = 0
	q = G
	goto b
aL:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	aF = bE
	X = d
	goto J
aO:
	dA = m.G22
	if aE == dA {
		dB = m.G22
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		W = dD
		goto K
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[76])))
	dG = m.Env.PyObject_Format(m, d, dF)
	a = m.M
	W = dG
	goto K
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = dH
	X = W
	goto J
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto L
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = m.G28
	if dL == dM {
		goto aQ
	}
	I = e
	bO = b + 140
	aI = 0
	bP = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	J = Fn6158(m, I, bO, bP)
	a = m.M
	Fn6137(m, aI)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bU = 100
	if J == 0 {
		g = bU
		goto a
	}
	aJ = 0
	Fn6192(m, J, aJ, aJ, aJ)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		g = bU
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	bX = 100
	if bW != 0 {
		g = bX
		goto a
	}
	cu = J
	cv = bX
	goto ad
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bK + 1
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL + 1
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	I = aG
	bO = b + 136
	aI = aH
	bP = 2
	goto aR
aC:
	dQ = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	l = dQ
	goto aD
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if aK == 0 {
		goto P
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if dR == 0 {
		goto P
	}
	b1 = 101
	aL = 0
	dS = m.G5
	K = m.Env.PySlice_New(m, a7, a6, dS)
	a = m.M
	if K == aL {
		aM = aL
		aN = b1
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	C = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, a8, K)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	if C == 0 {
		aM = aL
		aN = b1
		goto r
	}
	u = Fn6265(m, l, C)
	a = m.M
	if u != 0 {
		goto aU
	}
	cg = C
	ch = l
	ci = 101
	goto G
r:
	cf = 0
	Y = cf
	L = l
	Z = aM
	aa = cf
	ab = aN
	goto x
P:
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	d2 = m.G1
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, d2+60018, b)
	a = m.M
	aM = 0
	aN = 101
	goto r
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	dU = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[72])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if b9 == 0 {
		goto aV
	}
	dW = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, u)
	a = m.M
	ca = dW
aW:
	cb = 0
	if cb <= ca {
		goto aX
	}
	ac = u
	ad = cb
	ae = 101
	goto ac
aV:
	dX = m.Env.PyObject_SetAttr(m, c, b8, u)
	a = m.M
	ca = dX
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	dY = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ce {
		goto aY
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ce + 1
aY:
	d0 = m.G5
	af = c
	ag = d0
	goto ae
}
func Fn6274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, ap, cR, T, aP, aq, aQ, ar, aR, as, aS, at, aT, cS, cT int32
	var au, aU, av, aV, aw, aW, ax, aX, U, cU, cV, cW, cX, cY, aY, aZ int32
	var ay, a0, az, cZ, a1, a2, aA, y, z, c0, c1, c2, c3, a3, a4, c4 int32
	var a5, a6, a7, a8, c, c5, a9, c6, c7, j, aB, ba, A, bb, r, bc int32
	var bd, be, bf, c8, bg, c9, bh, da, db, bi, aC, bj, bk, dc, bl, dd int32
	var bm, de, df, k, dg, bn, dh, bo, di, dj, s, bp, bq, br, bs, bt int32
	var bu, dk, dl, e, dm, bv, dn, bw, do, dp, t, G, B, dq, dr, f int32
	var bx, by, ds, dt, bz, bA, bB, du, aD, V, bC, d, aE, dv, bD, bE int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, W, dH, aF, X, bF int32
	var h, bG, dI, dJ, dK, bH, H, bI, bJ, dL, dM, aG, aH, bK, bL, bM int32
	var bN, I, bO, aI, bP, J, bQ, bR, bS, bT, bU, aJ, bV, bW, bX, dN int32
	var bY, dO, bZ, dP, dQ, l, b0, aK, dR, b1, aL, dS, K, dT, C, b2 int32
	var b3, u, b4, b5, b6, b7, dU, b8, dV, b9, dW, dX, ca, cb, cc, cd int32
	var dY, ce, dZ, d0, d1, d2, d3, d4, d5, aM, aN, cf, cg, ch, ci, cj int32
	var i, n, o, p, q, ck, cl, Y, L, Z, aa, ab, cm, cn, N, O int32
	var P, Q, co, cp, D, E, F, ac, ad, ae, cq, cr, v, w, cs, ct int32
	var cu, cv, g, cw, aO, cx, af, ag, cy, cz, x, ah, cA, cB, ai, cC int32
	var cD, aj, cE, cF, R, ak, d6, d7, d8, al, cG, cH, am, cI, cJ, an int32
	var cK, cL, ao, cM, cN, cO, S int32
	var cP, d9, ea int64
	_, _, _ = cW, d5, d8
	cQ = m.G0
	b = cQ - 144
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	ap = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	d9 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ea
	if l3 == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto d
	}
	if T == 0 {
		goto s
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 68002
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U + 21592
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, U+102398, b+16)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	cO = m.G1
	Fn6151(m, cO+67908, 103, cO+1275)
	a = m.M
	S = 0
f:
	m.G0 = b + 144
	return S
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 68002
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21592
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+102398, b+48)
	a = m.M
	goto d
X:
	R = z + 2
	goto c
Y:
	R = z + 3
	goto c
g:
	c4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[69])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a9 == 0 {
		goto Z
	}
	c6 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = c6
aa:
	aB = 104
	if j == 0 {
		g = aB
		goto a
	}
	ba = 0
	A = Fn6264(m, a6, a7)
	a = m.M
	if A != 0 {
		goto ab
	}
	bb = 0
	i = j
	n = bb
	o = ba
	p = bb
	q = aB
b:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if n == 0 {
		D = o
		E = p
		F = q
		goto h
	}
	Y = 0
	L = n
	Z = o
	aa = p
	ab = q
x:
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if Y == 0 {
		D = Z
		E = aa
		F = ab
		goto h
	}
	N = Y
	O = Z
	P = aa
	Q = ab
z:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		D = O
		E = P
		F = Q
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		D = O
		E = P
		F = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = O
	E = P
	F = Q
h:
	if D == 0 {
		v = E
		w = F
		goto l
	}
	ac = D
	ad = E
	ae = F
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		v = ad
		w = ae
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		v = ad
		w = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	v = ad
	w = ae
l:
	if v == 0 {
		g = w
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		g = w
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		g = w
		goto a
	}
	cu = v
	cv = w
ad:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	g = cv
a:
	cw = m.G1
	Fn6151(m, cw+67908, g, cw+1275)
	a = m.M
	aO = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx == aO {
		x = aO
		goto m
	}
	af = cx
	ag = aO
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		x = ag
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		x = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	x = ag
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		S = x
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		S = x
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		S = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	S = x
	goto f
A:
	aY = 0
	aZ = (aY - l2) & 3
	if aZ == aY {
		aA = l2
		goto af
	}
	ay = b + 112 + l2<<2
	a0 = aZ
	az = l2
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cZ == 0 {
		R = az
		goto c
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		ay = ay + 4
		a0 = a2
		az = a1
		goto ag
	}
	aA = a1
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	y = b + 112 + aA<<2
	z = aA
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c0 == 0 {
		R = z
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if c1 != 0 {
		goto ai
	}
	R = z + 1
	goto c
U:
	cX = m.G1
	cY = Fn6255(m, l3, aP, b+80, b+112, l2, T, cX+68002)
	a = m.M
	if cY < 0 {
		goto d
	}
	goto A
s:
	if l2 != 4 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	goto g
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	cS = m.G1
	cT = Fn6255(m, l3, aP, b+80, b+112, l2, T, cS+68002)
	a = m.M
	if cT < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto A
u:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto u
V:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto v
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if c2 == 0 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if c3 == 0 {
		goto Y
	}
	a3 = 4
	a4 = z + a3
	if a4 != a3 {
		y = y + 16
		z = a4
		goto ah
	}
	goto g
Z:
	c7 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = c7
	goto aa
ab:
	r = Fn6265(m, j, A)
	a = m.M
	if r == 0 {
		i = j
		n = A
		o = ba
		p = 0
		q = aB
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	c8 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[69])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bh == 0 {
		goto ar
	}
	da = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, r)
	a = m.M
	bi = da
as:
	aC = 0
	if aC <= bi {
		goto at
	}
	N = r
	O = 0
	P = aC
	Q = 104
	goto z
ar:
	db = m.Env.PyObject_SetAttr(m, c, bg, r)
	a = m.M
	bi = db
	goto as
at:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	dc = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bm == 0 {
		goto au
	}
	de = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	k = de
av:
	if k != 0 {
		goto aw
	}
	g = 105
	goto a
au:
	df = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	k = df
	goto av
aw:
	dg = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[70])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bo == 0 {
		goto ax
	}
	di = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	s = di
ay:
	if s != 0 {
		goto az
	}
	N = k
	O = 0
	P = aC
	Q = 105
	goto z
ax:
	dj = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	s = dj
	goto ay
az:
	bp = 0
	bq = Fn6266(m, k, s)
	a = m.M
	if !(bp <= bq) {
		Y = k
		L = s
		Z = bp
		aa = 0
		ab = 105
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if bq == 0 {
		goto aA
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[71])))
	e = Fn6147(m, dl)
	a = m.M
	if e != 0 {
		goto aB
	}
	g = 106
	goto a
G:
	cj = 0
	i = cg
	n = ch
	o = cj
	p = cj
	q = ci
	goto b
aA:
	dN = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[77])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bZ == 0 {
		goto aC
	}
	dP = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	l = dP
aD:
	if l != 0 {
		goto aE
	}
	g = 107
	goto a
aB:
	dm = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[70])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bw == 0 {
		goto aF
	}
	do = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	t = do
aG:
	G = 106
	B = 0
	if t == B {
		cg = e
		ch = B
		ci = G
		goto G
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[73])))
	f = Fn6267(m, t, dr)
	a = m.M
	if f != 0 {
		goto aH
	}
	i = e
	n = B
	o = t
	p = 0
	q = G
	goto b
aF:
	dp = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	t = dp
	goto aG
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = m.G25
	if ds != dt {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz <= 1073741823 {
		goto aJ
	}
	d = f
p:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G11
	if aE != dv {
		goto aK
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aL
	}
	h = d
q:
	bG = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = Fn6268(m, b+80, dK+34, bH<<25>>31+int32(uint32(bH)>>2)&7)
	a = m.M
	if H != 0 {
		goto aM
	}
	i = e
	n = B
	o = 0
	p = h
	q = G
	goto b
I:
	if 1073741823 < aD {
		d = V
		goto p
	}
	bC = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		d = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = V
	goto p
aI:
	bB = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bB != 0 {
		goto aN
	}
	i = e
	n = B
	o = 0
	p = f
	q = G
	goto b
aJ:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	aD = bA
	V = f
	goto I
aN:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = du
	V = bB
	goto I
J:
	if 1073741823 < aF {
		h = X
		goto q
	}
	bF = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		h = X
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = X
	goto q
aK:
	dw = m.G25
	if aE != dw {
		goto aO
	}
	dx = m.G25
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = dz
K:
	if W != 0 {
		goto aP
	}
	i = e
	n = B
	o = d
	p = 0
	q = G
	goto b
aL:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	aF = bE
	X = d
	goto J
aO:
	dA = m.G22
	if aE == dA {
		dB = m.G22
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		W = dD
		goto K
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[76])))
	dG = m.Env.PyObject_Format(m, d, dF)
	a = m.M
	W = dG
	goto K
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = dH
	X = W
	goto J
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto L
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = m.G28
	if dL == dM {
		goto aQ
	}
	I = e
	bO = b + 140
	aI = 0
	bP = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	J = Fn6158(m, I, bO, bP)
	a = m.M
	Fn6137(m, aI)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bU = 106
	if J == 0 {
		g = bU
		goto a
	}
	aJ = 0
	Fn6192(m, J, aJ, aJ, aJ)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		g = bU
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	bX = 106
	if bW != 0 {
		g = bX
		goto a
	}
	cu = J
	cv = bX
	goto ad
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bK + 1
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL + 1
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	I = aG
	bO = b + 136
	aI = aH
	bP = 2
	goto aR
aC:
	dQ = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	l = dQ
	goto aD
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if aK == 0 {
		goto P
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if dR == 0 {
		goto P
	}
	b1 = 107
	aL = 0
	dS = m.G5
	K = m.Env.PySlice_New(m, a7, a6, dS)
	a = m.M
	if K == aL {
		aM = aL
		aN = b1
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	C = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, a8, K)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	if C == 0 {
		aM = aL
		aN = b1
		goto r
	}
	u = Fn6265(m, l, C)
	a = m.M
	if u != 0 {
		goto aU
	}
	cg = C
	ch = l
	ci = 107
	goto G
r:
	cf = 0
	Y = cf
	L = l
	Z = aM
	aa = cf
	ab = aN
	goto x
P:
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	d2 = m.G1
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, d2+60018, b)
	a = m.M
	aM = 0
	aN = 107
	goto r
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	dU = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[77])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if b9 == 0 {
		goto aV
	}
	dW = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, u)
	a = m.M
	ca = dW
aW:
	cb = 0
	if cb <= ca {
		goto aX
	}
	ac = u
	ad = cb
	ae = 107
	goto ac
aV:
	dX = m.Env.PyObject_SetAttr(m, c, b8, u)
	a = m.M
	ca = dX
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	dY = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ce {
		goto aY
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ce + 1
aY:
	d0 = m.G5
	af = c
	ag = d0
	goto ae
}
func Fn9106(m *base.Module, l0 int32) int32 {
	a := m.M
	var cE, d, cF, aM, cG, cH, cI, aN, aO, J, Y, aP, aQ, aR, aS, aT int32
	var aU, Z, cJ, cK, cL, cM, aa, aV, ab, aW, cN, aX, ac, cO, aY, cP int32
	var aZ, a0, a1, a2, ad, a3, a4, ae, K, af, ag, a5, cQ, a6, a7, L int32
	var cR, N, cS, a8, ah, cT, cU, cV, a9, cW, cX, ai, cY, cZ, c0, c1 int32
	var aj, c2, c3, ba, c4, c5, k, ak, al, am, an, ao, ap, aq, ar, q int32
	var l, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, c6, c7, c8, bl, bm int32
	var bn, c9, as, da, y, at, db, bo, bp, bq, dc, dd, r, br, de, bs int32
	var z, df, dg, dh, bt, bu, bv, bw, bx, di, dj, s, by, dk, bz, A int32
	var dl, dm, dn, bA, bB, bC, bD, B, bE, bF, do, dp, dq, bG, bH, bI int32
	var bJ, h, n, i, bK, bL, O, bM, bN, bO, e, b, dr, ds, dt, du int32
	var dv, E, F, dw, P, bP, dx, Q, au, G, av, aw, ax, dy, dz, dA int32
	var dB, dC, bQ, bR, ay, bS, dD, R, bT, j, az, t, bU, g, bV, bW int32
	var aA, bX, bY, bZ, b0, b1, b2, dE, dF, b3, b4, b5, C, c, D, S int32
	var b6, b7, b8, b9, ca, cb, dG, u, T, cc, cd, dH, o, ce, dI, U int32
	var aB, H, aC, aD, aE, dJ, cf, cg, I, aF, dK, aG, ch, ci, cj, v int32
	var dL, dM, ck, aH, aI, dN, p, V, aJ, W, cl, cm, aK, w, cn, co int32
	var cp, cq, cr, dO, dP, cs, dQ, ct, cu, f, dR, dS, cv, x, dT, cw int32
	var cx, cy, cz, cA, dU, X, dV, cB, cC, dW, dX, cD, aL int32
	var dY, dZ, d0, d1, d2 int64
	_, _, _ = cN, dF, dT
	cE = m.G0
	d = cE - 240
	m.G0 = d
	cF = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[78])))
	if aM == 0 {
		goto D
	}
	if aM != l0 {
		goto E
	}
	aL = 0
m:
	m.G0 = d + 240
	return aL
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
F:
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[78]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[79]))) = J
	Y = 0
	if J != 0 {
		goto G
	}
	e = Y
	b = 1
a:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[78])))
	if ds == 0 {
		goto H
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[79])))
	if e^1|base.B2i32(du == 0) != 0 {
		goto c
	}
	dv = m.G1
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[80])))
	if F == 0 {
		goto g
	}
	dw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[81])))
	if P < 1 {
		goto n
	}
	bP = P + -1
	dx = *(*int32)(unsafe.Add(a, uint32(F+bP<<3)+4))
	if dx < b {
		goto g
	}
	if P == 1 {
		goto n
	}
	Q = 0
	au = bP
I:
	G = int32(uint32(au-Q)>>1) + Q
	av = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+4))
	if b < av {
		aw = Q
		ax = G
		goto J
	}
	if b <= av {
		ay = G
		goto K
	}
	aw = G + 1
	ax = au
J:
	if aw < ax {
		Q = aw
		au = ax
		goto I
	}
	bQ = G
	bR = av
L:
	ay = bQ + base.B2i32(bR < b)
K:
	if P <= ay {
		goto g
	}
	bS = F + ay<<3
	dD = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if dD != b {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		f = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bT + 1
	f = R
b:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[79])))
	cv = 0
	x = m.Env.PyFrame_New(m, E, f, dS, cv)
	a = m.M
	if x == cv {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = b
	dT = m.Env.PyTraceBack_Here(m, x)
	a = m.M
M:
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if x == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto c
	}
	cA = x
N:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
c:
	dU = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[78])))
	if X == 0 {
		goto d
	}
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[78]))) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[78])))
	if dX != 0 {
		goto O
	}
	cD = -1
P:
	aL = cD
	goto m
E:
	cG = m.G1
	cH = m.G6
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+97218)
	a = m.M
	aL = -1
	goto m
G:
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aP + 1
Q:
	aQ = m.G1
	aR = m.Env.PyImport_AddModuleRef(m, aQ+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82]))) = aR
	if aR == 0 {
		e = Y
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[83]))) = aT
	if aT == 0 {
		e = Y
		b = 1
		goto a
	}
	aU = 0
	Z = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[82])))
	cL = m.Env.PyObject_SetAttrString(m, cJ, Z+82552, cK)
	a = m.M
	if !(aU <= cL) {
		e = aU
		b = 1
		goto a
	}
	cM = m.G7
	aa = *(*int32)(unsafe.Add(a, uint32(cM)))
	if aa&-65536 == 51314688 {
		goto R
	}
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(d+aV))) = int32(uint32(aa) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+20))) = int32(uint32(aa)>>(uint(aV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d))) = 64424509443
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab + 9926
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab + 45249
	aW = d + 32
	cN = m.Env.PyOS_snprintf(m, aW, int32(200), ab+66868, d)
	a = m.M
	aX = 1
	ac = 0
	cO = m.Env.PyErr_WarnEx(m, ac, aW, aX)
	a = m.M
	if cO < ac {
		e = ac
		b = aX
		goto a
	}
R:
	aY = 0
	cP = m.G1
	aZ = m.Env.PyTuple_New(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[84]))) = aZ
	if aZ == 0 {
		e = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+102944, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[85]))) = a2
	if a2 == 0 {
		e = a0
		b = 1
		goto a
	}
	ad = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+102944, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[86]))) = a4
	if a4 == ad {
		e = ad
		b = 1
		goto a
	}
	ae = 0
	K = ae
	af = ae
	ag = ae
S:
	a5 = m.G1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a5+494784+K))))
	a6 = cQ & 31
	a7 = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, a5+494880+af, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	if L == a7 {
		N = L
		goto p
	}
	if uint32(ag) < 2 {
		N = L
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, d+32)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = cR
p:
	if N == 0 {
		goto q
	}
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(cS+939908+K+24))) = N
	a8 = ag + 1
	if a8 != 22 {
		K = K + 4
		af = af + a6
		ag = a8
		goto S
	}
	ah = 24
T:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT+939908+ah)))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		goto q
	}
	a9 = ah + 4
	if a9 != 112 {
		ah = a9
		goto T
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[87])))
	if cX == 0 {
		goto U
	}
	ai = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[78])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[88])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
	c1 = m.Env.PyObject_SetAttr(m, cY, cZ, c0)
	a = m.M
	if c1 < 0 {
		goto f
	}
U:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto f
	}
	c2 = m.G1
	c3 = m.Env.PyDict_GetItemString(m, aj, c2+9926)
	a = m.M
	if c3 != 0 {
		goto V
	}
	ba = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[78])))
	c5 = m.Env.PyDict_SetItemString(m, aj, ba+9926, c4)
	a = m.M
	if c5 < 0 {
		goto f
	}
V:
	k = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	q = m.Env.PyList_New(m, int32(8))
	a = m.M
	if q == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
W:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bc {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bc + 1
X:
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bd {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + 1
Y:
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < be {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = be + 1
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bf {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bf + 1
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bi {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi + 1
ad:
	bj = 0
	bk = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[79])))
	c7 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[98])))
	c8 = m.Env.PyDict_SetItem(m, c6, c7, q)
	a = m.M
	if c8 < bj {
		bI = q
		bJ = bj
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bn = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c9
	as = 1
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[100])))
	y = Fn9107(m, da, d+32)
	a = m.M
	if y != 0 {
		goto ae
	}
	e = as
	b = 13
	goto a
q:
	e = 0
	b = 1
	goto a
f:
	bO = 1
	e = bO
	b = bO
	goto a
e:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	O = 1
	if i == 0 {
		e = O
		b = h
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		e = O
		b = h
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		e = O
		b = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = O
	b = h
	goto a
r:
	h = 1
	n = bI
	i = bJ
	goto e
ae:
	at = 0
	db = Fn9108(m, y)
	a = m.M
	if !(at <= db) {
		h = 13
		n = y
		i = at
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	bq = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[100])))
	r = Fn9107(m, dd, d+32)
	a = m.M
	if r == 0 {
		e = as
		b = 14
		goto a
	}
	br = 14
	de = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[101])))
	z = Fn9109(m, r, bs)
	a = m.M
	if z == 0 {
		h = br
		n = r
		i = at
		goto e
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[79])))
	dh = m.Env.PyDict_SetItem(m, dg, bs, z)
	a = m.M
	if !(0 <= dh) {
		h = br
		n = r
		i = z
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	bx = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[100])))
	s = Fn9107(m, dj, d+32)
	a = m.M
	if s == 0 {
		e = as
		b = 15
		goto a
	}
	by = 15
	dk = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[102])))
	A = Fn9109(m, s, bz)
	a = m.M
	if A == 0 {
		h = by
		n = s
		i = 0
		goto e
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[79])))
	dn = m.Env.PyDict_SetItem(m, dm, bz, A)
	a = m.M
	if dn < 0 {
		h = by
		n = s
		i = A
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		goto f
	}
	bE = 0
	bF = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79])))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[103])))
	dq = m.Env.PyDict_SetItem(m, do, dp, B)
	a = m.M
	if dq < bE {
		bI = B
		bJ = bE
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(E)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = az
	if j == az {
		goto af
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
ag:
	g = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if g == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bV + 1
z:
	bW = m.G1
	aA = m.Env.PyCode_NewEmpty(m, bW+907, bW+9921, b)
	a = m.M
	if aA != 0 {
		goto ah
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto A
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto B
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if g == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 == 0 {
		cA = g
		goto N
	}
	goto c
n:
	dC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bQ = 0
	bR = dC
	goto L
H:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		goto d
	}
	dz = m.G1
	dA = m.G3
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+9921)
	a = m.M
	goto d
h:
	S = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = j
	if S == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	dG = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[80])))
	if u != 0 {
		goto ai
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[80]))) = T
	*(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[81]))) = 274877906945
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
	f = c
	goto b
af:
	b3 = 0
	b4 = m.G1
	b5 = m.Env.PyCode_NewEmpty(m, b4+907, b4+9921, b)
	a = m.M
	if b5 == b3 {
		goto c
	}
	C = b3
	c = b5
	D = az
	goto h
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dE == g {
		C = g
		c = aA
		D = t
		goto h
	}
	dF = m.Env.PyException_SetTraceback(m, j, g)
	a = m.M
	C = g
	c = aA
	D = t
	goto h
ai:
	dH = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[81])))
	if o < 1 {
		goto C
	}
	ce = o + -1
	dI = *(*int32)(unsafe.Add(a, uint32(u+ce<<3)+4))
	if dI < b {
		v = o
		goto l
	}
	if o == 1 {
		goto C
	}
	U = 0
	aB = ce
aj:
	H = int32(uint32(aB-U)>>1) + U
	aC = *(*int32)(unsafe.Add(a, uint32(u+H<<3)+4))
	if b < aC {
		aD = U
		aE = H
		goto ak
	}
	if b <= aC {
		I = H
		goto al
	}
	aD = H + 1
	aE = aB
ak:
	if aD < aE {
		U = aD
		aB = aE
		goto aj
	}
	cf = H
	cg = aC
am:
	I = cf + base.B2i32(cg < b)
al:
	if o <= I {
		v = I
		goto l
	}
	aF = u + I<<3
	dK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if dK != b {
		v = I
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
an:
	ci = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ci {
		f = c
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cj
	if cj != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	f = c
	goto b
l:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[104])))
	if o != dM {
		p = o
		V = u
		goto ao
	}
	ck = o + 64
	aH = m.Env.PyMem_Realloc(m, u, ck<<3)
	a = m.M
	if aH == 0 {
		f = c
		goto b
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[104]))) = ck
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[80]))) = aH
	dN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[81])))
	p = dN
	V = aH
ao:
	if p <= v {
		cs = p
		goto ap
	}
	aJ = (p - v) & 3
	if aJ == 0 {
		aK = p
		goto aq
	}
	W = p<<3 + V + -8
	cl = aJ
ar:
	dY = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dY
	cm = cl + -1
	if cm != 0 {
		W = W + -8
		cl = cm
		goto ar
	}
	aK = p - aJ
aq:
	if 4294967292 < uint32(v-p) {
		goto as
	}
	w = aK<<3 + V + -32
	cn = aK
at:
	co = w + 24
	dZ = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(w+32))) = dZ
	cp = w + 16
	d0 = *(*int64)(unsafe.Add(a, uint32(cp)))
	cq = w + 8
	d1 = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = d1
	*(*int64)(unsafe.Add(a, uint32(co))) = d0
	d2 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(cq))) = d2
	cr = cn + -4
	if v < cr {
		w = w + -32
		cn = cr
		goto at
	}
as:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[81])))
	cs = dP
ap:
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[81]))) = cs + 1
	ct = V + v<<3
	*(*int32)(unsafe.Add(a, uint32(ct))) = c
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = b
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
	f = c
	goto b
C:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cf = 0
	cg = dJ
	goto am
O:
	cD = 0
	goto P
}
func Fn9206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, av, bX, D, aw, Y, ax, Z, ay, bY, bZ, aa, az, ab, aA int32
	var E, b0, b1, b2, b3, b4, aB, ac, ad, aC, b5, aD, aE, ae, q, r int32
	var b6, b7, b8, b9, aF, F, s, e, t, ca, af, l, cb, aG, ag, aH int32
	var ah, aI, cc, G, n, o, cd, aJ, ce, aK, cf, cg, f, aL, ch, ci int32
	var cj, ck, cl, cm, ai, aj, cn, ak, h, co, aM, cp, aN, cq, cr, aO int32
	var cs, ct, cu, cv, al, x, aP, aQ, aR, aS, aT, H, aU, aV, aW, aX int32
	var aY, aZ, u, am, cw, cx, cy, cz, a0, c, a1, y, cA, a2, cB, a3 int32
	var cC, cD, i, a4, a5, cE, cF, j, cG, a6, cH, a7, cI, cJ, d, a8 int32
	var a9, cK, cL, cM, cN, cO, cP, cQ, z, ba, bb, bc, an, cR, ao, bd int32
	var be, k, ap, cS, cT, aq, bf, bg, bh, bi, ar, bj, bk, bl, bm, as int32
	var bn, bo, cU, cV, cW, bp, bq, p, at, cX, cY, cZ, c0, c1, br, au int32
	var c2, bs, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, I, v, de int32
	var df, A, bt, bu, J, dg, bv, bw, w, dh, di, dj, K, L, dk, dl int32
	var dm, bx, by, dn, do, dp, dq, dr, ds, bz, N, bA, bB, O, bC, bD int32
	var P, bE, bF, Q, bG, bH, R, bI, bJ, S, bK, bL, bM, g, T, bN int32
	var bO, U, bP, bQ, B, V, dt, du, dv, W, bR, bS, X, bT, bU, bV int32
	var C int32
	var dw int64
	_, _ = b2, dv
	bW = m.G0
	b = bW - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	av = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	dw = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	if l3 == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto u
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto v
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 14883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21592
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, E+102398, b)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	bV = m.G1
	Fn9135(m, bV+14873, 243, bV+2760)
	a = m.M
	C = 0
h:
	m.G0 = b + 128
	return C
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 14883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 21592
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, V+102398, b+32)
	a = m.M
	goto f
R:
	B = q + 2
	goto b
S:
	B = q + 3
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(t)+92))
	af = ca
T:
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	if l == 0 {
		goto U
	}
	cb = m.G5
	if l != cb {
		goto V
	}
U:
	aG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aG != 0 {
		af = aG
		goto T
	}
	ag = 0
	G = ag
	n = ag
	o = ag
W:
	cd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[107])))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aK == 0 {
		goto X
	}
	cf = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, s, aJ)
	a = m.M
	f = cf
Y:
	aL = 0
	if f == aL {
		u = aL
		goto c
	}
	ch = m.G5
	if F != ch {
		goto Z
	}
	ci = m.G1
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetString(m, ck, ci+55479)
	a = m.M
	u = 0
c:
	Fn9112(m, f)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	Fn9112(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9112(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	cx = m.G31
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = Fn9198(m, t, cy)
	a = m.M
	if cz != 0 {
		goto aa
	}
	bz = 245
ab:
	Fn9201(m, t, n, G, o)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bM = m.G1
	Fn9135(m, bM+14873, bz, bM+2760)
	a = m.M
	g = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		C = g
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		C = g
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		C = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = g
	goto h
w:
	aB = (2 - l2) & 3
	if aB == 0 {
		ae = l2
		goto ac
	}
	ac = l2
	ad = b + 72 + l2<<2
	aC = aB
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b5 == 0 {
		B = ac
		goto b
	}
	aD = ac + 1
	aE = aC + -1
	if aE != 0 {
		ac = aD
		ad = ad + 4
		aC = aE
		goto ad
	}
	ae = aD
ac:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = ae
	r = b + 72 + ae<<2
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b6 == 0 {
		B = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b7 != 0 {
		goto af
	}
	B = q + 1
	goto b
O:
	b3 = m.G1
	b4 = Fn9191(m, l3, aw, b+56, b+72, l2, D, b3+14883)
	a = m.M
	if b4 < 0 {
		goto f
	}
	goto w
u:
	if l2 != 2 {
		goto Q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto i
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bY = m.G1
	bZ = Fn9191(m, l3, aw, b+56, b+72, l2, D, bY+14883)
	a = m.M
	if bZ < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
P:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto v
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b8 == 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b9 == 0 {
		goto S
	}
	aF = q + 4
	if aF != 2 {
		q = aF
		r = r + 16
		goto ae
	}
	goto i
V:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
al:
	cc = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	G = l
	n = ah
	o = cc
	goto W
X:
	cg = m.Env.PyObject_GetAttr(m, s, aJ)
	a = m.M
	f = cg
	goto Y
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cm = m.G9
	if cl != cm {
		goto am
	}
	ai = m.Env.PyDict_Copy(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if ai != 0 {
		h = ai
		goto x
	}
	u = 0
	goto c
x:
	co = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[108])))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+64))
	if aN == 0 {
		goto an
	}
	cq = m.G1
	cr = m.Env.Py_EnterRecursiveCall(m, cq+10679)
	a = m.M
	if cr != 0 {
		goto y
	}
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, f, aM, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aO != 0 {
		x = aO
		goto z
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs != 0 {
		goto y
	}
	ct = m.G1
	cu = m.G16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.Env.PyErr_SetString(m, cv, ct+42561)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	u = h
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	cn = m.G9
	ak = Fn9127(m, cn, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	if ak == aj {
		u = aj
		goto c
	}
	h = ak
	goto x
z:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+92))
	H = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = G
	if H == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if o == 0 {
		g = x
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		g = x
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		g = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = x
	goto d
an:
	al = m.Env.PyObject_Call(m, f, aM, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if al != 0 {
		x = al
		goto z
	}
	u = h
	goto c
aa:
	a0 = m.G1
	Fn9135(m, a0+14873, 245, a0+2760)
	a = m.M
	Fn9207(m, t, b+116, b+120, b+124)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
ao:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9197(m, y, b+112, b+108, b+104)
	a = m.M
	cA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[107])))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a3 == 0 {
		goto ap
	}
	cC = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, a2)
	a = m.M
	i = cC
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	a4 = 0
	if i == a4 {
		p = a4
		goto a
	}
	a5 = 0
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[109])))
	j = Fn9123(m, cF)
	a = m.M
	if j == a5 {
		p = a5
		goto a
	}
	cG = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[110])))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if a7 == 0 {
		goto ar
	}
	cI = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, j, a6)
	a = m.M
	d = cI
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto at
	}
	p = j
a:
	Fn9112(m, i)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	cX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9112(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9112(m, p)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9112(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	cZ = m.G31
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = Fn9198(m, y, c0)
	a = m.M
	if c1 != 0 {
		goto au
	}
	w = 248
e:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9201(m, y, dh, di, dj)
	a = m.M
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9112(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9112(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9112(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	Fn9209(m, K, b+88, b+84, b+80)
	a = m.M
	Fn9207(m, K, b+104, b+108, b+112)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto C
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	do = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9201(m, K, dn, do, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9200(m, K, dq, dr, ds)
	a = m.M
	bz = w
	goto ab
ap:
	cD = m.Env.PyObject_GetAttr(m, s, a2)
	a = m.M
	i = cD
	goto aq
ar:
	cJ = m.Env.PyObject_GetAttr(m, j, a6)
	a = m.M
	d = cJ
	goto as
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cK = m.G5
	if d == cK {
		cL = m.G1
		cM = m.G15
		cN = *(*int32)(unsafe.Add(a, uint32(cM)))
		m.Env.PyErr_SetString(m, cN, cL+55479)
		a = m.M
		p = 0
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G9
	if cO != cP {
		goto av
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ != 1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	k = d
j:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[108])))
	aq = Fn9187(m, i, cT, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	if aq == ap {
		p = ap
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9201(m, y, cU, cV, cW)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	Fn9201(m, t, n, G, o)
	a = m.M
	g = aq
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	cR = m.G9
	ao = Fn9127(m, cR, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if ao == an {
		p = an
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	k = ao
	goto j
aw:
	z = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	ba = 0
	if z == ba {
		p = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bb <= 1073741823) {
		k = z
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		k = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = z
	goto j
au:
	br = m.G1
	Fn9135(m, br+14873, 248, br+2760)
	a = m.M
	Fn9207(m, y, b+92, b+96, b+100)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G11
	if au != c2 {
		goto ax
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		v = c
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	v = c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	de = m.G4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	A = Fn9127(m, df, b+60, -2147483647)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	J = 250
	if A == 0 {
		w = J
		goto e
	}
	dg = m.G5
	Fn9208(m, A, dg)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		w = J
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		w = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	w = J
	goto e
ax:
	c3 = m.G25
	if au != c3 {
		goto ay
	}
	c4 = m.G25
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+44))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = c6
N:
	if I != 0 {
		v = I
		goto L
	}
	w = 250
	goto e
ay:
	c7 = m.G22
	if au == c7 {
		c8 = m.G22
		c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
		da = m.T0[c9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		I = da
		goto N
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[111])))
	dd = m.Env.PyObject_Format(m, c, dc)
	a = m.M
	I = dd
	goto N
}
func Fn9691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, cF, b, aL, an, ao, aM, ap, aN, aq, aO, ar, cG, cH, aP, cI int32
	var aQ, cJ, aR, S, cK, as, cL, T, aS, at, au, aT, av, aU, cM, aV int32
	var cN, aW, I, cO, aX, aY, cP, cQ, cR, f, q, j, aZ, c, a0, cS int32
	var U, cT, cU, cV, a1, g, a2, a3, a4, cW, cX, a5, a6, a7, a8, a9 int32
	var V, cY, ba, cZ, aw, W, X, Y, bb, e, Z, J, r, l, c0, c1 int32
	var bc, c2, ax, bd, ay, be, az, bf, aA, bg, bh, c3, c4, c5, bi, bj int32
	var d, aB, bk, bl, bm, bn, c6, c7, n, bo, bp, c8, c9, da, db, bq int32
	var br, bs, bt, K, bu, bv, bw, dc, dd, de, F, bx, by, df, dg, dh int32
	var di, dj, bz, h, bA, bB, bC, dk, dl, bD, bE, bF, aa, dm, bG, dn int32
	var aC, bH, bI, bJ, bK, k, bL, aD, o, s, do, dp, bM, dq, aE, bN int32
	var aF, bO, bP, aG, aH, bQ, bR, dr, ds, dt, bS, bT, i, aI, bU, bV int32
	var bW, du, dv, L, N, bX, bY, aJ, aK, bZ, b0, ab, t, ac, z, p int32
	var b1, b2, b3, b4, b5, dw, dx, dy, dz, b6, b7, b8, b9, O, ca, cb int32
	var cc, dA, dB, dC, G, cd, ce, dD, dE, cf, cg, H, dF, dG, ch, ad int32
	var ae, A, B, u, C, ci, cj, v, w, x, ck, cl, D, E, cm, P int32
	var Q, cn, co, cp, cq, y, af, cr, cs, ag, ct, cu, ah, cv, cw, cx int32
	var ai, dH, dI, dJ, aj, cy, cz, ak, cA, cB, al, cC, cD, cE, R int32
	var dK, dL int64
	_, _, _ = cO, cR, dJ
	am = 0
	cF = m.G0
	b = cF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	if l3 == am {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto l
	}
	if an == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 7586
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21592
	cO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	aX = I + 4913
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto ag
	}
	aY = 3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, I+102398, b)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cE = m.G1
	Fn9551(m, cE+7577, 447, cE+1909)
	a = m.M
	R = 0
g:
	m.G0 = b + 96
	return R
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 7586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 21592
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ai+102398, b+32)
	a = m.M
	goto l
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = 0
	c = m.Env.PyList_New(m, aZ)
	a = m.M
	if c != 0 {
		goto ai
	}
	a0 = m.G1
	Fn9551(m, a0+7577, 455, a0+1909)
	a = m.M
	y = aZ
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		R = y
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		R = y
		goto g
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		R = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = y
	goto g
v:
	switch l2 + -2 {
	case 0:
		at = am
		goto A
	case 1:
		goto aj
	default:
		goto ad
	}
w:
	ar = 0
	cG = m.G1
	cH = Fn9625(m, l3, l1+l2<<2, b+64, ar, b+80, l2, an, cG+7586, ar)
	a = m.M
	if cH < ar {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		S = aP
		goto ak
	}
	cI = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aQ {
		goto al
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aQ + 1
al:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	S = aR
ak:
	if 1 < uint32(l2) {
		f = S
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cK == 0 {
		cx = l2
		goto z
	}
	as = l2 + 1
	if as == 2 {
		f = S
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+80+as<<2)))
	if cL == 0 {
		cx = as
		goto z
	}
	f = S
	goto d
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	goto w
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	goto x
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto y
A:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	if at != 0 {
		f = at
		goto d
	}
	cM = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aV {
		goto ar
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aV + 1
ar:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	f = aW
	goto d
aj:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	at = T
	goto A
ae:
	aX = I + 5666
	goto af
ag:
	aY = 2
	goto ah
ai:
	cS = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if f != cS {
		goto at
	}
	if 1073741823 < U {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
au:
	cT = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	a1 = 0
	g = m.Env.PyObject_VectorcallMethod(m, cV, b+64, int32(-2147483646), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if g != 0 {
		goto av
	}
	D = a1
	E = 460
a:
	cm = m.G1
	Fn9551(m, cm+7577, E, cm+1909)
	a = m.M
	P = 0
	Q = D
aw:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if Q == 0 {
		y = P
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		y = P
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	if cq != 0 {
		y = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = P
	goto h
b:
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		D = w
		E = x
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		D = w
		E = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	D = w
	E = x
	goto a
c:
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if A == 0 {
		D = B
		E = C
		goto a
	}
	v = A
	w = B
	x = C
	goto b
i:
	A = 0
	B = ad
	u = k
	C = ae
	goto c
e:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[115])))
	ch = m.Env.PyUnicode_Join(m, dG, c)
	a = m.M
	if ch != 0 {
		P = ch
		Q = H
		goto aw
	}
	D = H
	E = 469
	goto a
E:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	H = cg
	goto e
at:
	if 1073741823 < U {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
ax:
	dh = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bz = 0
	h = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if h != 0 {
		goto ay
	}
	D = bz
	E = 465
	goto a
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G12
	if a4 == cW {
		goto az
	}
	cX = m.G29
	if a4 != cX {
		goto aA
	}
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5 <= 1073741823 {
		goto aB
	}
	e = g
	Z = 0
	J = 0
q:
	r = Z
	l = 0
G:
	if J != 0 {
		goto aC
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G12
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c0 != c1 {
		goto aD
	}
	if bc <= r {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c2+r<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bd < 1073741824 {
		az = ax
		bf = bd
		goto H
	}
	aA = ax
I:
	d = aA
	aB = r + 1
aE:
	if l == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
aF:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483647), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if n != 0 {
		goto aG
	}
	v = e
	w = d
	x = 461
	goto b
K:
	if 1073741823 < aw {
		e = W
		Z = X
		J = Y
		goto q
	}
	bb = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		e = W
		Z = X
		J = Y
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = W
	Z = X
	J = Y
	goto q
aA:
	a8 = 460
	a9 = 0
	V = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if V != 0 {
		goto aH
	}
	A = 0
	B = a9
	u = g
	C = a8
	goto c
aB:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	a7 = 0
	aw = a6
	W = g
	X = a7
	Y = a7
	goto K
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	if ba == 0 {
		A = V
		B = a9
		u = g
		C = a8
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = cZ
	W = V
	X = -1
	Y = ba
	goto K
aI:
	v = e
	w = d
	x = 463
	goto b
j:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		H = l
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj == 0 {
		cf = e
		cg = l
		goto E
	}
	H = l
	goto e
aC:
	bg = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bg != 0 {
		d = bg
		aB = r
		goto aE
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto j
	}
	c3 = m.G30
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = Fn9571(m, bh, c4)
	a = m.M
	if c5 != 0 {
		goto aJ
	}
	v = e
	w = l
	x = 460
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(az))) = bf + 1
	aA = az
	goto I
aD:
	if bc <= r {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+16+r<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		aA = ay
		goto I
	}
	az = ay
	bf = be
	goto H
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aG:
	c8 = m.G23
	if n == c8 {
		goto L
	}
	c9 = m.G24
	if n == c9 {
		goto L
	}
	da = m.G5
	if n != da {
		goto aK
	}
L:
	db = m.G23
	br = base.B2i32(n == db)
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br == 0 {
		goto aM
	}
	F = K
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx <= F {
		goto O
	}
	if F <= bx>>1 {
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(df+F<<2))) = d
	r = aB
	l = d
	goto G
aK:
	bq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aL
	}
	A = e
	B = d
	u = n
	C = 461
	goto c
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bu <= K {
		goto P
	}
	if K <= bu>>1 {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bv + 1
aO:
	bw = K + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+K<<2))) = q
	F = bw
	goto N
P:
	dd = m.Env.PyList_Append(m, c, q)
	a = m.M
	if dd == -1 {
		v = e
		w = d
		x = 462
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = de
	goto N
O:
	dg = m.Env.PyList_Append(m, c, d)
	a = m.M
	if dg != -1 {
		r = aB
		l = d
		goto G
	}
	goto aI
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G12
	if bC == dk {
		goto aP
	}
	dl = m.G29
	if bC != dl {
		goto aQ
	}
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bD <= 1073741823 {
		goto aR
	}
	k = h
	bL = 0
	aD = 0
aS:
	o = 0
	s = bL
Q:
	if aD != 0 {
		goto aT
	}
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dp = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if do != dp {
		goto aU
	}
	if bM <= s {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(dq+s<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bN < 1073741824 {
		bP = bN
		aG = aE
		goto R
	}
	aH = aE
S:
	i = aH
	aI = s + 1
aV:
	if o == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
aW:
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G28
	if du == dv {
		goto aX
	}
	ab = -2147483647
	t = 0
	ac = b + 68
	z = f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	p = Fn9547(m, z, ac, ab)
	a = m.M
	if t == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	b5 = 466
	if p != 0 {
		goto aY
	}
	ad = i
	ae = b5
	goto i
U:
	if 1073741823 < aC {
		goto V
	}
	bK = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	k = bH
	bL = bI
	aD = bJ
	goto aS
aQ:
	aa = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aa != 0 {
		goto aZ
	}
	v = h
	w = 0
	x = 465
	goto b
aR:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	bF = 0
	aC = bE
	bH = h
	bI = bF
	bJ = bF
	goto U
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	if bG == 0 {
		A = h
		B = 0
		u = aa
		C = 465
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = dn
	bH = aa
	bI = -1
	bJ = bG
	goto U
W:
	ad = i
	ae = 468
	goto i
k:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		H = o
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		H = o
		goto e
	}
	cf = k
	cg = o
	goto E
aT:
	bQ = m.T0[aD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if bQ != 0 {
		i = bQ
		aI = s
		goto aV
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto k
	}
	dr = m.G30
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = Fn9571(m, bR, ds)
	a = m.M
	if dt != 0 {
		goto a0
	}
	ad = o
	ae = 465
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bP + 1
	aH = aG
	goto S
aU:
	if bM <= s {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k+16+s<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bO {
		aH = aF
		goto S
	}
	bP = bO
	aG = aF
	goto R
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aX:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bX + 1
a1:
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bY + 1
a2:
	aJ = 2
	aK = b + 64
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		ab = aJ
		t = N
		ac = aK
		z = L
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		ab = aJ
		t = N
		ac = aK
		z = L
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ab = aJ
	t = N
	ac = aK
	z = L
	goto t
aY:
	dw = m.G23
	if p == dw {
		goto X
	}
	dx = m.G24
	if p == dx {
		goto X
	}
	dy = m.G5
	if p != dy {
		goto a3
	}
X:
	dz = m.G23
	b7 = base.B2i32(p == dz)
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b7 != 0 {
		goto a5
	}
	G = O
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cd <= G {
		goto aa
	}
	if G <= cd>>1 {
		goto aa
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ce + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dD+G<<2))) = i
	o = i
	s = aI
	goto Q
a3:
	b6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto a4
	}
	A = p
	B = i
	u = k
	C = b5
	goto c
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ca <= O {
		goto ab
	}
	if O <= ca>>1 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cb + 1
a7:
	cc = O + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cc
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dA+O<<2))) = q
	G = cc
	goto Z
ab:
	dB = m.Env.PyList_Append(m, c, q)
	a = m.M
	if dB == -1 {
		ad = i
		ae = 467
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = dC
	goto Z
aa:
	dE = m.Env.PyList_Append(m, c, i)
	a = m.M
	if dE != -1 {
		o = i
		s = aI
		goto Q
	}
	goto W
	goto W
}
func Fn10485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, cE, b, aG, ah, ai, aH, aj, aI, ak, aJ, al, cF, cG, aK, cH int32
	var I, aL, am, aM, cI, J, aN, an, cJ, K, cK, cL, cM, L, aO, aP int32
	var N, aQ, aR, O, aS, ao, ap, aq, aT, cN, P, aU, ar, cO, Q, aV int32
	var y, z, aW, R, k, aX, cP, aY, aZ, B, cQ, A, cR, a0, a1, a2 int32
	var cS, cT, cU, S, a3, a4, T, a5, a6, a7, cV, a8, a9, ba, bb, bc int32
	var d, bd, be, cW, bf, cX, bg, cY, cZ, h, bh, U, bi, c0, bj, bk int32
	var t, c1, c2, bl, bm, bn, bo, o, bp, bq, c3, C, c4, c5, c6, c7 int32
	var c8, i, br, bs, c9, da, bt, D, bu, as, bv, bw, bx, by, db, V int32
	var at, bz, e, dc, bA, dd, de, au, bB, df, dg, dh, di, av, bC, j int32
	var bD, bE, bF, bG, u, dj, aw, v, dk, bH, ax, bI, ay, bJ, dl, w int32
	var c, f, dm, bK, dn, bL, do, dp, l, dq, bM, dr, bN, ds, dt, bO int32
	var W, bP, bQ, bR, bS, bT, bU, bV, bW, E, du, x, p, dv, bX, dw int32
	var dx, dy, dz, dA, az, bY, bZ, aA, dB, b0, aB, b1, dC, dD, aC, dE int32
	var X, b2, Y, b3, b4, b5, Z, b6, b7, b8, b9, ca, cb, cc, aa, cd int32
	var ce, cf, cg, ch, ci, cj, dF, ck, cl, ab, aD, cm, ac, q, r, cn int32
	var co, cp, cq, cr, cs, ct, aE, aF, cu, s, n, g, cv, cw, ad, cx int32
	var cy, ae, cz, cA, af, cB, cC, F, G int32
	var dG, dH, cD, ag int64
	_, _, _, _, _ = cM, cQ, cR, cU, c1
	H = 0
	cE = m.G0
	b = cE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aG = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	if l3 == H {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto k
	}
	if ah == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 61614
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a0 = A + 4913
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto aa
	}
	a1 = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto ac
	}
	a2 = A + 21592
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, A+102398, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	a7 = m.G1
	Fn10340(m, a7+61571, 148, a7+2409)
	a = m.M
	F = 0
	G = b
d:
	m.G0 = G + 96
	return F
a:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if ad == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if ae == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if af == 0 {
		F = n
		G = g
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		F = n
		G = g
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		F = n
		G = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = n
	G = g
	goto d
p:
	cu = m.G1
	Fn10340(m, cu+61571, aF, cu+2409)
	a = m.M
	s = aE
	n = 0
	g = b
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
af:
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[119])))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bg == 0 {
		goto ag
	}
	cY = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	h = cY
ah:
	if h != 0 {
		goto ai
	}
	aE = d
	aF = 149
	goto p
I:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a8 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a8 != 0 {
		d = a8
		goto H
	}
	a9 = 148
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		aE = ba
		aF = a9
		goto p
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	aE = bc
	aF = a9
	goto p
e:
	aW = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[120])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[121])))
	if aX < 1 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cP != 16 {
		goto I
	}
	aY = m.G1
	aZ = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[121]))) = aZ
	B = *(*int32)(unsafe.Add(a, uint32(aY+952324+aZ<<2)+2976))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(B))) = cD
	cQ = m.Env.PyObject_Init(m, B, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	d = B
	goto H
C:
	switch l2 + -1 {
	case 0:
		ao = 0
		ap = H
		goto J
	case 1:
		aR = H
		goto K
	case 2:
		goto aj
	default:
		goto X
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
D:
	al = 0
	cF = m.G1
	cG = Fn10470(m, l3, l1+l2<<2, b+64, al, b+80, l2, ah, cF+61614, al)
	a = m.M
	if cG < al {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK != 0 {
		am = aK
		goto ak
	}
	cH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[122])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	am = I
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM != 0 {
		an = aM
		goto am
	}
	cI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[123])))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	an = J
am:
	if l2 != 0 {
		y = am
		z = an
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ != 0 {
		y = am
		z = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 61614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 102944
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, K+102398, b+32)
	a = m.M
	goto k
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	goto D
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto E
W:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto F
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		ar = ao
		goto as
	}
	cN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[122])))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	ar = P
as:
	if ap != 0 {
		y = ar
		z = ap
		goto e
	}
	cO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[123])))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	y = ar
	z = Q
	goto e
K:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	ao = O
	ap = aR
	goto J
aj:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	aR = N
	goto K
Y:
	a0 = A + 5666
	goto Z
aa:
	a1 = 1
	goto ab
ac:
	a2 = A + 102944
	goto ad
ag:
	cZ = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	h = cZ
	goto ah
ai:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[124])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[125])))
	if bi < 1 {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c0 != 32 {
		goto L
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[125]))) = bk
	t = *(*int32)(unsafe.Add(a, uint32(bj+952324+bk<<2)+3012))
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(t))) = ag
	c1 = m.Env.PyObject_Init(m, t, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	o = t
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
az:
	c3 = m.G2
	C = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	i = Fn10479(m, c4, c3+5750, c5, o, c6, c7, c8)
	a = m.M
	if i == 0 {
		D = o
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G29
	if c9 != da {
		goto aA
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if bt <= 1073741823 {
		goto aB
	}
	e = i
r:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bA == 0 {
		goto aC
	}
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+10679)
	a = m.M
	if de == 0 {
		goto aD
	}
	q = e
	r = 0
f:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if r == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	ct = m.G1
	Fn10340(m, ct+61571, 149, ct+2409)
	a = m.M
	s = d
	n = 0
	g = b
	goto a
g:
	q = 0
	r = ac
	goto f
O:
	if 1073741823 < at {
		e = V
		goto r
	}
	bz = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = V
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = V
	goto r
aA:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by == 0 {
		ac = i
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	V = by
	at = db
	goto O
aB:
	bx = bt + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	V = i
	at = bx
	goto O
q:
	bu = m.G1
	Fn10340(m, bu+25563, 149, bu+2409)
	a = m.M
	as = 0
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		ac = as
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		ac = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ac = as
	goto g
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bl = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bl != 0 {
		o = bl
		goto ax
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		D = bm
		goto q
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	D = bo
	goto q
P:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aw = dj
aE:
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	if v == 0 {
		goto aF
	}
	dk = m.G5
	if v != dk {
		goto aG
	}
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bH != 0 {
		aw = bH
		goto aE
	}
	ax = 0
	w = ax
	c = ax
	f = ax
aH:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[131])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto aI
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, k, bK)
	a = m.M
	l = do
aJ:
	if l == 0 {
		goto h
	}
	dq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[131])))
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bN == 0 {
		goto aK
	}
	ds = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, j, bM, l)
	a = m.M
	bO = ds
aL:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO < 0 {
		goto aM
	}
	if 1073741823 < W {
		goto S
	}
	bP = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if c == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if f == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto b
	}
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck <= 1073741823 {
		goto aO
	}
	s = d
	n = j
	g = b
	goto a
aC:
	av = 0
	bC = m.Env.PyObject_Call(m, h, e, av)
	a = m.M
	if bC == av {
		q = e
		r = av
		goto f
	}
	j = bC
	goto P
aD:
	au = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, h, e, au)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		j = bB
		goto P
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		q = e
		r = au
		goto f
	}
	dg = m.G1
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+42561)
	a = m.M
	q = e
	r = au
	goto f
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	c = ay
	f = dl
	goto aH
aI:
	dp = m.Env.PyObject_GetAttr(m, k, bK)
	a = m.M
	l = dp
	goto aJ
T:
	if 1073741823 < aD {
		s = d
		n = ab
		g = b
		goto a
	}
	cm = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		s = d
		n = ab
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = d
	n = ab
	g = b
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(u)+88))
	du = m.G4
	if E == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int32)(unsafe.Add(a, uint32(du)))
	if x != p {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	Y = E
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = w
	if Z == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if f == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb == 0 {
		goto aN
	}
	goto b
aK:
	dt = m.Env.PyObject_SetAttr(m, j, bM, l)
	a = m.M
	bO = dt
	goto aL
aM:
	if 1073741823 < W {
		goto h
	}
	bW = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
i:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = w
	if aa == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = m.G1
	Fn10340(m, cj+61571, 153, cj+2409)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = 0
	aD = dF
	goto T
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dv)+84))
	if bX&67108864 == 0 {
		goto aT
	}
	dw = Fn10487(m, x, p)
	a = m.M
	aC = dw
U:
	if aC == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(u)+88))
	X = dE
V:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b2
	if X == b2 {
		goto w
	}
	Y = X
	goto aS
aT:
	dx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if -1 < dy {
		goto j
	}
	if -1 < bX {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dz&1073741824 == 0 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dA&64 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bY < 1 {
		goto i
	}
	bZ = bY
	aA = az + 16
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dB == p {
		X = E
		goto V
	}
	b0 = bZ + -1
	if b0 == 0 {
		goto i
	}
	bZ = b0
	aA = aA + 4
	goto aV
j:
	dD = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aC = dD
	goto U
aU:
	aB = x
aW:
	if aB == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b1 != p {
		aB = b1
		goto aW
	}
	X = E
	goto V
aX:
	dC = m.G20
	aC = base.B2i32(p == dC)
	goto U
aO:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	ab = j
	aD = cl
	goto T
}
func Fn10491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, cE, b, aG, ah, ai, aH, aj, aI, ak, aJ, al, cF, cG, aK, cH int32
	var I, aL, am, aM, cI, J, aN, an, cJ, K, cK, cL, cM, L, aO, aP int32
	var N, aQ, aR, O, aS, ao, ap, aq, aT, cN, P, aU, ar, cO, Q, aV int32
	var y, z, aW, R, k, aX, cP, aY, aZ, B, cQ, A, cR, a0, a1, a2 int32
	var cS, cT, cU, S, a3, a4, T, a5, a6, a7, cV, a8, a9, ba, bb, bc int32
	var d, bd, be, cW, bf, cX, bg, cY, cZ, h, bh, U, bi, c0, bj, bk int32
	var t, c1, c2, bl, bm, bn, bo, o, bp, bq, c3, C, c4, c5, c6, c7 int32
	var c8, i, br, bs, c9, da, bt, D, bu, as, bv, bw, bx, by, db, V int32
	var at, bz, e, dc, bA, dd, de, au, bB, df, dg, dh, di, av, bC, j int32
	var bD, bE, bF, bG, u, dj, aw, v, dk, bH, ax, bI, ay, bJ, dl, w int32
	var c, f, dm, bK, dn, bL, do, dp, l, dq, bM, dr, bN, ds, dt, bO int32
	var W, bP, bQ, bR, bS, bT, bU, bV, bW, E, du, x, p, dv, bX, dw int32
	var dx, dy, dz, dA, az, bY, bZ, aA, dB, b0, aB, b1, dC, dD, aC, dE int32
	var X, b2, Y, b3, b4, b5, Z, b6, b7, b8, b9, ca, cb, cc, aa, cd int32
	var ce, cf, cg, ch, ci, cj, dF, ck, cl, ab, aD, cm, ac, q, r, cn int32
	var co, cp, cq, cr, cs, ct, aE, aF, cu, s, n, g, cv, cw, ad, cx int32
	var cy, ae, cz, cA, af, cB, cC, F, G int32
	var dG, dH, cD, ag int64
	_, _, _, _, _ = cM, cQ, cR, cU, c1
	H = 0
	cE = m.G0
	b = cE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aG = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	if l3 == H {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto k
	}
	if ah == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 61747
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a0 = A + 4913
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto aa
	}
	a1 = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto ac
	}
	a2 = A + 21592
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, A+102398, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	a7 = m.G1
	Fn10340(m, a7+61702, 163, a7+2409)
	a = m.M
	F = 0
	G = b
d:
	m.G0 = G + 96
	return F
a:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if ad == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if ae == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if af == 0 {
		F = n
		G = g
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		F = n
		G = g
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		F = n
		G = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = n
	G = g
	goto d
p:
	cu = m.G1
	Fn10340(m, cu+61702, aF, cu+2409)
	a = m.M
	s = aE
	n = 0
	g = b
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
af:
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[132])))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bg == 0 {
		goto ag
	}
	cY = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	h = cY
ah:
	if h != 0 {
		goto ai
	}
	aE = d
	aF = 164
	goto p
I:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a8 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a8 != 0 {
		d = a8
		goto H
	}
	a9 = 163
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		aE = ba
		aF = a9
		goto p
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	aE = bc
	aF = a9
	goto p
e:
	aW = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[133])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[134])))
	if aX < 1 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cP != 16 {
		goto I
	}
	aY = m.G1
	aZ = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[134]))) = aZ
	B = *(*int32)(unsafe.Add(a, uint32(aY+952324+aZ<<2)+3048))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(B))) = cD
	cQ = m.Env.PyObject_Init(m, B, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	d = B
	goto H
C:
	switch l2 + -1 {
	case 0:
		ao = 0
		ap = H
		goto J
	case 1:
		aR = H
		goto K
	case 2:
		goto aj
	default:
		goto X
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
D:
	al = 0
	cF = m.G1
	cG = Fn10470(m, l3, l1+l2<<2, b+64, al, b+80, l2, ah, cF+61747, al)
	a = m.M
	if cG < al {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK != 0 {
		am = aK
		goto ak
	}
	cH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[122])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	am = I
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM != 0 {
		an = aM
		goto am
	}
	cI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[123])))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	an = J
am:
	if l2 != 0 {
		y = am
		z = an
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ != 0 {
		y = am
		z = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 61747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 102944
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, K+102398, b+32)
	a = m.M
	goto k
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	goto D
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto E
W:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto F
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		ar = ao
		goto as
	}
	cN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[122])))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	ar = P
as:
	if ap != 0 {
		y = ar
		z = ap
		goto e
	}
	cO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[123])))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	y = ar
	z = Q
	goto e
K:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	ao = O
	ap = aR
	goto J
aj:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	aR = N
	goto K
Y:
	a0 = A + 5666
	goto Z
aa:
	a1 = 1
	goto ab
ac:
	a2 = A + 102944
	goto ad
ag:
	cZ = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	h = cZ
	goto ah
ai:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[135])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[136])))
	if bi < 1 {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c0 != 32 {
		goto L
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136]))) = bk
	t = *(*int32)(unsafe.Add(a, uint32(bj+952324+bk<<2)+3084))
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(t))) = ag
	c1 = m.Env.PyObject_Init(m, t, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	o = t
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
az:
	c3 = m.G2
	C = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	i = Fn10479(m, c4, c3+5751, c5, o, c6, c7, c8)
	a = m.M
	if i == 0 {
		D = o
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G29
	if c9 != da {
		goto aA
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if bt <= 1073741823 {
		goto aB
	}
	e = i
r:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bA == 0 {
		goto aC
	}
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+10679)
	a = m.M
	if de == 0 {
		goto aD
	}
	q = e
	r = 0
f:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if r == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	ct = m.G1
	Fn10340(m, ct+61702, 164, ct+2409)
	a = m.M
	s = d
	n = 0
	g = b
	goto a
g:
	q = 0
	r = ac
	goto f
O:
	if 1073741823 < at {
		e = V
		goto r
	}
	bz = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = V
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = V
	goto r
aA:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by == 0 {
		ac = i
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	V = by
	at = db
	goto O
aB:
	bx = bt + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	V = i
	at = bx
	goto O
q:
	bu = m.G1
	Fn10340(m, bu+25607, 164, bu+2409)
	a = m.M
	as = 0
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		ac = as
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		ac = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ac = as
	goto g
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bl = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bl != 0 {
		o = bl
		goto ax
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		D = bm
		goto q
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	D = bo
	goto q
P:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aw = dj
aE:
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	if v == 0 {
		goto aF
	}
	dk = m.G5
	if v != dk {
		goto aG
	}
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bH != 0 {
		aw = bH
		goto aE
	}
	ax = 0
	w = ax
	c = ax
	f = ax
aH:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[131])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto aI
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, k, bK)
	a = m.M
	l = do
aJ:
	if l == 0 {
		goto h
	}
	dq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[131])))
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bN == 0 {
		goto aK
	}
	ds = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, j, bM, l)
	a = m.M
	bO = ds
aL:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO < 0 {
		goto aM
	}
	if 1073741823 < W {
		goto S
	}
	bP = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if c == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if f == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto b
	}
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck <= 1073741823 {
		goto aO
	}
	s = d
	n = j
	g = b
	goto a
aC:
	av = 0
	bC = m.Env.PyObject_Call(m, h, e, av)
	a = m.M
	if bC == av {
		q = e
		r = av
		goto f
	}
	j = bC
	goto P
aD:
	au = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, h, e, au)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		j = bB
		goto P
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		q = e
		r = au
		goto f
	}
	dg = m.G1
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+42561)
	a = m.M
	q = e
	r = au
	goto f
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	c = ay
	f = dl
	goto aH
aI:
	dp = m.Env.PyObject_GetAttr(m, k, bK)
	a = m.M
	l = dp
	goto aJ
T:
	if 1073741823 < aD {
		s = d
		n = ab
		g = b
		goto a
	}
	cm = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		s = d
		n = ab
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = d
	n = ab
	g = b
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(u)+88))
	du = m.G4
	if E == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int32)(unsafe.Add(a, uint32(du)))
	if x != p {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	Y = E
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = w
	if Z == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if f == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb == 0 {
		goto aN
	}
	goto b
aK:
	dt = m.Env.PyObject_SetAttr(m, j, bM, l)
	a = m.M
	bO = dt
	goto aL
aM:
	if 1073741823 < W {
		goto h
	}
	bW = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
i:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = w
	if aa == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = m.G1
	Fn10340(m, cj+61702, 168, cj+2409)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = 0
	aD = dF
	goto T
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dv)+84))
	if bX&67108864 == 0 {
		goto aT
	}
	dw = Fn10487(m, x, p)
	a = m.M
	aC = dw
U:
	if aC == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(u)+88))
	X = dE
V:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b2
	if X == b2 {
		goto w
	}
	Y = X
	goto aS
aT:
	dx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if -1 < dy {
		goto j
	}
	if -1 < bX {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dz&1073741824 == 0 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dA&64 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bY < 1 {
		goto i
	}
	bZ = bY
	aA = az + 16
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dB == p {
		X = E
		goto V
	}
	b0 = bZ + -1
	if b0 == 0 {
		goto i
	}
	bZ = b0
	aA = aA + 4
	goto aV
j:
	dD = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aC = dD
	goto U
aU:
	aB = x
aW:
	if aB == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b1 != p {
		aB = b1
		goto aW
	}
	X = E
	goto V
aX:
	dC = m.G20
	aC = base.B2i32(p == dC)
	goto U
aO:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	ab = j
	aD = cl
	goto T
}
func Fn11135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, at, b7, K, au, W, av, X, aw, Y, b8, b9, Z, ax, aa int32
	var ay, L, ca, cb, cc, ab, cd, ce, az, ac, ad, aA, cf, aB, aC, ae int32
	var s, t, cg, ch, ci, cj, aD, aE, l, o, ck, af, cl, w, aF, aG int32
	var cm, cn, co, aH, p, aI, aJ, aK, cp, aL, cq, aM, cr, cs, i, aN int32
	var ct, cu, cv, cw, aO, cx, N, aP, aQ, aR, aS, cy, aT, cz, aU, cA int32
	var cB, j, cC, cD, cE, cF, aV, aW, aX, aY, aZ, cG, ag, cH, x, a0 int32
	var a1, cI, cJ, cK, a2, k, cL, a3, cM, a4, cN, cO, n, O, a5, cP int32
	var cQ, ah, ai, a6, a7, a8, a9, ba, u, y, bb, bc, f, bd, be, bf int32
	var bg, P, cR, cS, cT, cU, bh, bi, bj, bk, bl, q, bm, cV, bn, cW int32
	var bo, cX, cY, e, cZ, bp, c0, bq, c1, c2, d, z, c3, br, c4, c5 int32
	var c6, aj, c7, c8, c9, bs, bt, bu, da, bv, db, Q, ak, dc, bw, bx int32
	var dd, by, bz, A, bA, al, am, an, de, df, ao, bB, dg, ap, dh, di int32
	var dj, bC, bD, bE, dk, dl, dm, dn, do, dp, bF, dq, bG, dr, ds, dt int32
	var du, dv, bH, dw, dx, dy, dz, dA, dB, bI, dC, aq, dD, dE, r, bJ int32
	var c, bK, bL, bM, bN, B, C, v, bO, bP, bQ, bR, bS, dF, dG, D int32
	var bT, E, F, bU, bV, ar, as, g, bW, h, R, bX, bY, S, bZ, b0 int32
	var G, T, dH, dI, dJ, U, b1, b2, V, b3, b4, b5, H int32
	var dK int64
	var dL, dM, I, J float64
	_, _ = cc, dJ
	b6 = m.G0
	b = b6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	dK = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	if l3 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto g
	}
	if K == 0 {
		goto p
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto q
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 92891
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21592
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, L+102398, b)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	b5 = m.G1
	Fn10991(m, b5+92872, 82, b5+2375)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 92891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 21592
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, T+102398, b+32)
	a = m.M
	goto g
R:
	G = s + 2
	goto f
S:
	G = s + 3
	goto f
j:
	aE = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ck = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[141])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[142])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ck, af, cl)
	a = m.M
	if w == 0 {
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
r:
	aI = m.Env.PyObject_IsInstance(m, l, p)
	a = m.M
	if aI != -1 {
		goto U
	}
	E = p
	F = 83
s:
	bU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bU {
		g = F
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bV
	if bV != 0 {
		g = F
		goto b
	}
	ar = E
	as = F
t:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = as
b:
	bW = m.G1
	Fn10991(m, bW+92872, g, bW+2375)
	a = m.M
	h = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		H = h
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		H = h
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		H = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = h
	goto i
u:
	az = (2 - l2) & 3
	if az == 0 {
		ae = l2
		goto V
	}
	ac = l2
	ad = b + 56 + l2<<2
	aA = az
W:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cf == 0 {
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
	s = ae
	t = b + 56 + ae<<2
X:
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if cg == 0 {
		G = s
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ch != 0 {
		goto Y
	}
	G = s + 1
	goto f
O:
	ab = 0
	cd = m.G1
	ce = Fn11118(m, l3, au, b+64, ab, b+56, l2, K, cd+92891, ab)
	a = m.M
	if ce < ab {
		goto g
	}
	goto u
p:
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
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = 0
	b8 = m.G1
	b9 = Fn11118(m, l3, au, b+64, Y, b+56, l2, K, b8+92891, Y)
	a = m.M
	if b9 < Y {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto u
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto q
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ci == 0 {
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cj == 0 {
		goto S
	}
	aD = s + 4
	if aD != 2 {
		s = aD
		t = t + 16
		goto X
	}
	goto j
T:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto v
	}
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aG, cn)
	a = m.M
	if co != 0 {
		goto ad
	}
	g = 83
	goto b
v:
	aH = Fn10994(m, af)
	a = m.M
	if aH != 0 {
		p = aH
		goto r
	}
	g = 83
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if aI == 0 {
		goto ae
	}
	cp = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[143])))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aM == 0 {
		goto af
	}
	cr = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, o, aL)
	a = m.M
	i = cr
ag:
	aN = 84
	if i == 0 {
		g = aN
		goto b
	}
	ct = m.G23
	if i == ct {
		goto x
	}
	cu = m.G24
	if i == cu {
		goto x
	}
	cv = m.G5
	if i != cv {
		goto ah
	}
x:
	cw = m.G23
	aQ = base.B2i32(i == cw)
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aQ == 0 {
		goto z
	}
	cy = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[143])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aU == 0 {
		goto aj
	}
	cA = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	j = cA
ak:
	if j == 0 {
		g = aN
		goto b
	}
	cC = m.G23
	if j == cC {
		goto A
	}
	cD = m.G24
	if j == cD {
		goto A
	}
	cE = m.G5
	if j != cE {
		goto al
	}
A:
	cF = m.G23
	aW = base.B2i32(j == cF)
am:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if aW == 0 {
		goto z
	}
	aZ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[141])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[144])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if x == 0 {
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0 + 1
	k = x
C:
	cL = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[145])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a4 == 0 {
		goto ao
	}
	cN = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	n = cN
ap:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto aq
	}
	if 1073741823 < O {
		goto D
	}
	a5 = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cQ = m.G28
	if cP == cQ {
		goto ar
	}
	ba = b + 68
	u = 0
	y = n
	bb = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bc = 0
	f = Fn10989(m, y, ba, bb, bc)
	a = m.M
	if u == bc {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	P = 86
	if f == 0 {
		g = P
		goto b
	}
	cR = m.G23
	if f == cR {
		goto F
	}
	cS = m.G24
	if f == cS {
		goto F
	}
	cT = m.G5
	if f != cT {
		goto at
	}
F:
	cU = m.G23
	bl = base.B2i32(f == cU)
au:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl != 0 {
		goto av
	}
	if 1073741823 < q {
		goto G
	}
	bm = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cV = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[146])))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bo == 0 {
		goto aw
	}
	cX = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, o, bn)
	a = m.M
	e = cX
ax:
	if e == 0 {
		g = P
		goto b
	}
	cZ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[146])))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bq == 0 {
		goto ay
	}
	c1 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	d = c1
az:
	if d != 0 {
		goto aA
	}
	C = e
	v = 0
H:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if v == 0 {
		g = P
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		g = P
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	bS = 86
	if bR == 0 {
		ar = v
		as = bS
		goto t
	}
	g = bS
	goto b
ae:
	cx = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[147])))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		h = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
	h = N
	goto c
af:
	cs = m.Env.PyObject_GetAttr(m, o, aL)
	a = m.M
	i = cs
	goto ag
ah:
	aO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aO {
		aQ = aO
		goto ai
	}
	E = i
	F = 84
	goto s
z:
	dF = m.G23
	dG = m.G24
	if o == l {
		goto aB
	}
	D = dF
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		h = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
	h = D
	goto c
aj:
	cB = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	j = cB
	goto ak
al:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto am
	}
	E = j
	F = 84
	goto s
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto J
	}
	cI = m.G17
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a1, cJ)
	a = m.M
	if cK != 0 {
		goto aD
	}
	g = 86
	goto b
J:
	a2 = Fn10994(m, ag)
	a = m.M
	if a2 != 0 {
		k = a2
		goto C
	}
	g = 86
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ao:
	cO = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	n = cO
	goto ap
aq:
	if O <= 1073741823 {
		goto aE
	}
	g = 86
	goto b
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
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ba = b + 64
	u = ai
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
	goto H
aE:
	bj = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	bk = 86
	if bj != 0 {
		g = bk
		goto b
	}
	ar = k
	as = bk
	goto t
ay:
	c2 = m.Env.PyObject_GetAttr(m, l, bp)
	a = m.M
	d = c2
	goto az
av:
	if 1073741823 < q {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = f
	goto c
aw:
	cY = m.Env.PyObject_GetAttr(m, o, bn)
	a = m.M
	e = cY
	goto ax
aA:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = m.G22
	if z != c3 {
		goto aH
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G22
	if br != c4 {
		goto aI
	}
	dL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	c5 = m.G23
	if base.F64_eq(dM, dL) != 0 {
		goto e
	}
	c = c5
a:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = c
	goto c
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
	c = r
	goto a
N:
	dE = m.G24
	r = dE
	goto k
o:
	dD = m.G23
	if aq != 0 {
		r = dD
		goto k
	}
	goto N
e:
	dC = m.G24
	c = dC
	goto a
d:
	bI = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if bI == 0 {
		C = e
		v = d
		goto H
	}
	c = bI
	goto a
aH:
	da = m.G25
	if z != da {
		goto aJ
	}
	if e == d {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G25
	if bv != db {
		goto aK
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != ak {
		goto aL
	}
	A = int32(uint32(Q) >> 3)
aM:
	if A == 0 {
		goto N
	}
	if A == 1 {
		goto aN
	}
	bA = A<<2 + 8
	al = e + bA
	am = A
	an = d + bA
aO:
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = de - df
	if uint32(am) < 2 {
		aq = ao
		goto o
	}
	bB = -4
	if ao == 0 {
		al = al + bB
		am = am + -1
		an = an + bB
		goto aO
	}
	aq = ao
	goto o
aI:
	c6 = m.G25
	if br != c6 {
		goto d
	}
	I = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aj) {
		goto aP
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c8 = m.G23
	if base.F64_eq(I, base.F64_convert_i32_s(c7*(1-aj&3))) != 0 {
		goto e
	}
	c = c8
	goto a
aP:
	c9 = m.G23
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		c = c9
		goto a
	}
	bs = aj & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aQ
	}
	bt = m.G23
	if 1 < uint32(bs) {
		c = bt
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto d
	}
	c = bt
	goto a
aQ:
	bu = m.G23
	if bs == 0 {
		c = bu
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	c = bu
	goto a
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = dA - dB
	goto o
aJ:
	dk = m.G11
	if z != dk {
		goto aR
	}
	if e == d {
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G11
	if dl != dm {
		goto d
	}
	dn = m.G23
	do = m.G24
	dp = m.Env.PyUnicode_Equal(m, e, d)
	a = m.M
	if dp != 0 {
		goto aS
	}
	bF = dn
aT:
	c = bF
	goto a
aK:
	dg = m.G22
	if bv != dg {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ap) {
		goto aU
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	di = m.G23
	if base.F64_ne(J, base.F64_convert_i32_s(dh*(1-ap&3))) != 0 {
		c = di
		goto a
	}
	goto e
aL:
	dc = m.G23
	bw = 3
	bx = Q & bw
	if bx != ak&bw {
		r = dc
		goto k
	}
	dd = m.G23
	by = 3
	bz = int32(uint32(Q) >> (uint(by) % 32))
	if base.B2i32(bz-int32(uint32(ak)>>(uint(by)%32)) != 0)&base.B2i32(bx != 1) != 0 {
		r = dd
		goto k
	}
	A = bz
	goto aM
aU:
	dj = m.G23
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(J)<<1) {
		c = dj
		goto a
	}
	bC = ap & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto aV
	}
	bD = m.G23
	if 1 < uint32(bC) {
		c = bD
		goto a
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		c = bD
		goto a
	}
	goto d
aV:
	bE = m.G23
	if bC == 0 {
		c = bE
		goto a
	}
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	c = bE
	goto a
aR:
	dq = m.G10
	if z != dq {
		goto aW
	}
	if e == d {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = m.G10
	if bG != dr {
		goto aX
	}
	ds = Fn11136(m, e, d)
	a = m.M
	c = ds
	goto a
aS:
	bF = do
	goto aT
aW:
	dv = m.G26
	if z != dv {
		goto d
	}
	if e == d {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dw = m.G26
	if bH != dw {
		goto aY
	}
	dx = Fn11138(m, e, d)
	a = m.M
	c = dx
	goto a
aX:
	dt = m.G26
	if bG != dt {
		goto d
	}
	du = Fn11137(m, e, d)
	a = m.M
	c = du
	goto a
aY:
	dy = m.G10
	if bH != dy {
		goto d
	}
	dz = Fn11139(m, e, d)
	a = m.M
	c = dz
	goto a
aB:
	D = dG
	goto aC
}
func Fn11593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, cr, b, ap, aa, ab, aq, ac, ar, ad, as, cs, ct, at, cu, au int32
	var cv, av, F, cw, ae, cx, G, aw, af, ag, ax, ah, ay, cy, az, cz int32
	var aA, A, cA, aB, aC, cB, cC, cD, B, cE, n, aD, aE, cF, cG, h int32
	var aF, aG, ai, cH, aH, aI, o, cI, aJ, aK, aL, d, cJ, aM, aN, p int32
	var aO, aP, aQ, H, cK, aR, q, cL, I, aj, aS, aT, aU, aV, C, v int32
	var aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, D, cM, ak, r, cN int32
	var a6, al, a7, am, a8, cO, J, e, f, a9, ba, cP, cQ, K, bb, bc int32
	var bd, be, L, bf, bg, bh, bi, bj, bk, bl, cR, bm, cS, bn, cT, bo int32
	var i, w, x, y, cU, bp, cV, cW, cX, bq, cY, cZ, c0, c1, g, br int32
	var bs, bt, bu, c2, c3, c4, c5, c6, an, bv, bw, c7, N, s, bx, O int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, P int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c8, c9, bX, da, db, dc int32
	var dd, z, bY, bZ, b0, b1, de, df, b2, b3, dg, dh, t, j, Q, b4 int32
	var b5, R, b6, b7, b8, b9, ca, ao, k, l, cb, cc, u, S, cd, ce int32
	var T, cf, cg, U, ch, ci, cj, V, di, dj, dk, W, ck, cl, X, cm int32
	var cn, Y, co, cp, cq, E int32
	var dl, dm int64
	_, _, _ = cA, cD, dk
	Z = 0
	cr = m.G0
	b = cr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dm
	if l3 == Z {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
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
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 66863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21592
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aB = A + 4913
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 2 {
		goto ac
	}
	aC = 3
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, A+102398, b)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	cq = m.G1
	Fn11252(m, cq+66736, 1712, cq+2891)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 66863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 21592
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, V+102398, b+32)
	a = m.M
	goto g
b:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	aE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	h = m.Env.PyObject_VectorcallMethod(m, cG, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto I
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	if h == ai {
		goto a
	}
	cH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[152])))
	o = m.Env.X_PyType_Lookup(m, aH, aI)
	a = m.M
	if o == 0 {
		goto af
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)+136))
	if aJ != 0 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		d = o
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
	d = o
J:
	cJ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[153])))
	p = m.Env.X_PyType_Lookup(m, aM, aN)
	a = m.M
	if p == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	if aP != 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	aR = aO
	q = p
ak:
	cL = m.G28
	if aR == cL {
		goto al
	}
	C = q
	v = 0
	aW = b + 84
	aX = -2147483648
am:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	c = Fn11261(m, C, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if v == aY {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	if c == a3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ak = cM
an:
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	if r == 0 {
		goto ao
	}
	cN = m.G5
	if r != cN {
		goto ap
	}
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if a6 != 0 {
		ak = a6
		goto an
	}
	al = 0
	J = al
	e = al
	f = al
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
ar:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cQ, b+80, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if K == bd {
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)+92))
	L = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = J
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	if L == bf {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[155])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)+64))
	if bn != 0 {
		goto at
	}
	cT = m.Env.PyObject_Call(m, d, bm, int32(0))
	a = m.M
	z = cT
N:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if z != 0 {
		goto au
	}
	t = c
	j = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ca = m.G1
	Fn11252(m, ca+66736, 1715, ca+2891)
	a = m.M
	ao = 0
	if t == ao {
		u = ao
		goto r
	}
	k = t
	l = ao
d:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		u = l
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		u = l
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	u = l
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		E = u
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		E = u
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		E = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = u
	goto f
D:
	switch l2 + -2 {
	case 0:
		af = Z
		goto P
	case 1:
		goto av
	default:
		goto Z
	}
E:
	cs = m.G1
	ct = Fn11405(m, l3, l1+l2<<2, b+80, b+64, l2, aa, cs+66863)
	a = m.M
	if ct < 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		F = at
		goto aw
	}
	cu = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < au {
		goto ax
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = au + 1
ax:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	F = av
aw:
	if 1 < uint32(l2) {
		B = F
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cw == 0 {
		cj = l2
		goto H
	}
	ae = l2 + 1
	if ae == 2 {
		B = F
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+64+ae<<2)))
	if cx == 0 {
		cj = ae
		goto H
	}
	B = F
	goto b
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < as {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = as + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto E
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ar {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ar + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto F
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto G
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ax {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ax + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	if af != 0 {
		B = af
		goto b
	}
	cy = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < az {
		goto aD
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = az + 1
aD:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	B = aA
	goto b
av:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aw + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	af = G
	goto P
aa:
	aB = A + 5666
	goto ab
ac:
	aC = 2
	goto ad
a:
	t = 0
	j = ai
	goto c
af:
	dg = m.G4
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetObject(m, dh, aI)
	a = m.M
	goto a
ag:
	aL = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, o, h, aH)
	a = m.M
	if aL == 0 {
		goto a
	}
	d = aL
	goto J
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ah:
	de = m.G4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetObject(m, df, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto k
ai:
	H = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, p, h, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if H == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = cK
	q = H
	goto ak
al:
	I = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
aF:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto Q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	C = I
	v = aj
	aW = b + 80
	aX = 1
	goto am
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a7 + 1
aH:
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a8 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
aI:
	cO = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	e = am
	f = cO
	goto aq
at:
	c8 = m.G1
	c9 = m.Env.Py_EnterRecursiveCall(m, c8+10679)
	a = m.M
	if c9 != 0 {
		goto R
	}
	bX = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bX != 0 {
		z = bX
		goto N
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da != 0 {
		goto R
	}
	db = m.G1
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+42561)
	a = m.M
R:
	z = 0
	goto N
as:
	bo = m.G1
	Fn11252(m, bo+66736, 1716, bo+2891)
	a = m.M
	Fn11253(m, D, b+100, b+108, b+104)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if y == 0 {
		s = i
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if bp != 0 {
		goto aJ
	}
	cV = m.Env.PyObject_Call(m, d, y, int32(0))
	a = m.M
	g = cV
S:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto T
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if g == 0 {
		s = i
		goto u
	}
	c2 = m.G23
	if g == c2 {
		goto V
	}
	c3 = m.G24
	if g == c3 {
		goto V
	}
	c4 = m.G5
	if g != c4 {
		goto aK
	}
V:
	c5 = m.G23
	an = base.B2i32(g == c5)
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto W
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	if an < 0 {
		s = i
		goto u
	}
	if an != 0 {
		goto aM
	}
	c7 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11293(m, c7, i, w, x)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	s = N
u:
	bx = *(*int32)(unsafe.Add(a, uint32(D)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = J
	if O == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		t = c
		j = s
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		t = c
		j = s
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		t = c
		j = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = c
	j = s
	goto c
aM:
	if i == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	if w == bG {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	if x == bJ {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	if P == bN {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		k = c
		l = bU
		goto d
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	k = c
	l = bW
	goto d
aJ:
	cW = m.G1
	cX = m.Env.Py_EnterRecursiveCall(m, cW+10679)
	a = m.M
	if cX != 0 {
		goto X
	}
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bq != 0 {
		g = bq
		goto S
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto X
	}
	cZ = m.G1
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+42561)
	a = m.M
X:
	g = 0
	goto S
aK:
	c6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = c6
	goto aL
au:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		k = c
		l = K
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		k = c
		l = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = c
	l = K
	goto d
}
func Fn11987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, aB, cE, N, aC, ak, aD, al, aE, cF, cG, am, aF, an, aG int32
	var O, cH, cI, cJ, cK, cL, aH, ao, ap, aI, cM, aJ, aK, aq, u, v int32
	var cN, cO, cP, cQ, aL, aM, cR, ar, cS, as, cT, C, aN, aO, cU, cV int32
	var cW, aP, h, cX, aQ, cY, aR, cZ, c0, l, aS, aT, c1, aU, c2, aV int32
	var c3, c4, o, aW, e, aX, aY, aZ, a0, at, c5, a1, a2, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, P, a3, dh, Q, au, a4, g, a5 int32
	var di, dj, dk, a6, p, a7, a8, a9, dl, av, dm, D, ba, bb, dn, do int32
	var dp, bc, i, dq, bd, dr, be, ds, dt, j, bf, bg, du, dv, aw, ax int32
	var bh, bi, bj, bk, bl, w, E, bm, d, bn, bo, bp, bq, br, R, bs int32
	var dw, bt, bu, F, dx, dy, bv, bw, bx, by, k, bz, G, S, T, U int32
	var V, dz, c, dA, bA, W, bB, bC, bD, bE, bF, bG, dB, dC, bH, dD int32
	var dE, dF, H, bI, bJ, bK, bL, bM, dG, dH, bN, f, bO, bP, dI, dJ int32
	var dK, dL, bQ, bR, bS, bT, bU, dM, dN, bV, dO, dP, I, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, q, r, b8, b9, X, Y, Z int32
	var aa, ca, cb, cc, ab, ay, cd, ce, cf, ac, ad, ae, cg, ch, az, ci int32
	var cj, ck, cl, cm, x, y, J, cn, aA, z, A, B, co, cp, s, t int32
	var cq, cr, n, af, cs, ct, ag, cu, cv, K, ah, dQ, dR, dS, ai, cw int32
	var cx, aj, cy, cz, cA, L int32
	var dT, cB, cC int64
	_, _, _, _ = cJ, dx, dH, dS
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aB = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	dT = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dT
	if l3 == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto r
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto s
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 67433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 21592
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, O+102398, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	cA = m.G1
	Fn11890(m, cA+67403, 77, cA+2525)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 67433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 21592
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, ah+102398, b+32)
	a = m.M
	goto c
aa:
	K = u + 2
	goto b
ab:
	K = u + 3
	goto b
f:
	aM = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[158])))
	as = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[159])))
	cT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cS, as, cT)
	a = m.M
	if C == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		h = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	h = C
t:
	cX = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[160])))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aR == 0 {
		goto ad
	}
	cZ = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, h, aQ)
	a = m.M
	l = cZ
ae:
	if l == 0 {
		cc = h
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	c1 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[161])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aV == 0 {
		goto af
	}
	c3 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ar, aU)
	a = m.M
	o = c3
ag:
	if o == 0 {
		cf = l
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	e = Fn11915(m, l, b+84, -2147483647)
	a = m.M
	if e == aW {
		ab = o
		ay = l
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G11
	if at != c5 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 <= 1073741823 {
		goto ai
	}
	g = e
j:
	a5 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = Fn11983(m, b+80, dk+3, a6<<25>>31+int32(uint32(a6)>>2)&7)
	a = m.M
	if p == 0 {
		cc = g
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a9 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[158])))
	av = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[159])))
	dm = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dl, av, dm)
	a = m.M
	if D == 0 {
		goto aj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		i = D
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ba + 1
	i = D
B:
	dq = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[164])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if be == 0 {
		goto ak
	}
	ds = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	j = ds
al:
	if j != 0 {
		goto am
	}
	ac = p
	ad = i
	ae = 87
an:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		x = 0
		y = ac
		J = ae
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	az = 0
	if ch == az {
		cj = az
		ck = ac
		cl = ad
		cm = ae
		goto C
	}
	x = az
	y = ac
	J = ae
g:
	cn = m.G1
	Fn11890(m, cn+67403, J, cn+2525)
	a = m.M
	aA = 0
	if y == aA {
		s = x
		t = aA
		goto k
	}
	z = x
	A = y
	B = aA
l:
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < co {
		s = z
		t = B
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	if cp != 0 {
		s = z
		t = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = z
	t = B
k:
	if s == 0 {
		n = t
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		n = t
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	if cr != 0 {
		n = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = t
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		L = n
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		L = n
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv
	if cv != 0 {
		L = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	L = n
	goto e
D:
	aH = (2 - l2) & 3
	if aH == 0 {
		aq = l2
		goto ao
	}
	ao = l2
	ap = b + 56 + l2<<2
	aI = aH
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cM == 0 {
		K = ao
		goto b
	}
	aJ = ao + 1
	aK = aI + -1
	if aK != 0 {
		ao = aJ
		ap = ap + 4
		aI = aK
		goto ap
	}
	aq = aJ
ao:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aq
	v = b + 56 + aq<<2
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if cN == 0 {
		K = u
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cO != 0 {
		goto ar
	}
	K = u + 1
	goto b
X:
	cK = m.G1
	cL = Fn11975(m, l3, aC, b+80, b+56, l2, N, cK+67433)
	a = m.M
	if cL < 0 {
		goto c
	}
	goto D
r:
	if l2 != 2 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto f
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	cF = m.G1
	cG = Fn11975(m, l3, aC, b+80, b+56, l2, N, cF+67433)
	a = m.M
	if cG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto s
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cP == 0 {
		goto aa
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cQ == 0 {
		goto ab
	}
	aL = u + 4
	if aL != 2 {
		u = aL
		v = v + 16
		goto aq
	}
	goto f
C:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	x = cj
	y = ck
	J = cm
	goto g
n:
	ci = m.G1
	Fn11890(m, ci+67403, 86, ci+2525)
	a = m.M
	n = 0
	goto h
ac:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto aw
	}
	cU = m.G17
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, aO, cV)
	a = m.M
	if cW == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aP = Fn11893(m, as)
	a = m.M
	if aP == 0 {
		goto n
	}
	h = aP
	goto t
ad:
	c0 = m.Env.PyObject_GetAttr(m, h, aQ)
	a = m.M
	l = c0
	goto ae
w:
	ac = 0
	ad = cf
	ae = 86
	goto an
x:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if ay == 0 {
		goto n
	}
	cf = ay
	goto w
u:
	ab = cc
	ay = 0
	goto x
af:
	c4 = m.Env.PyObject_GetAttr(m, ar, aU)
	a = m.M
	o = c4
	goto ag
F:
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		x = X
		y = Y
		J = aa
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		x = X
		y = Y
		J = aa
		goto g
	}
	cj = X
	ck = Y
	cl = Z
	cm = aa
	goto C
G:
	if 1073741823 < au {
		g = Q
		goto j
	}
	a4 = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		g = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = Q
	goto j
ah:
	c6 = m.G25
	if at != c6 {
		goto ax
	}
	c7 = m.G25
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	P = c9
H:
	if P != 0 {
		goto ay
	}
	a3 = 0
	X = a3
	Y = a3
	Z = e
	aa = 86
	goto F
ai:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	Q = e
	au = a2
	goto G
ax:
	da = m.G22
	if at == da {
		db = m.G22
		dc = *(*int32)(unsafe.Add(a, uint32(db)+44))
		dd = m.T0[dc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		P = dd
		goto H
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[165])))
	dg = m.Env.PyObject_Format(m, e, df)
	a = m.M
	P = dg
	goto H
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = P
	au = dh
	goto G
I:
	z = b9
	A = p
	B = 0
	goto l
a:
	b8 = m.G1
	Fn11890(m, b8+67403, r, b8+2525)
	a = m.M
	b9 = q
	goto I
o:
	q = 0
	r = 87
	goto a
aj:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto az
	}
	dn = m.G17
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bb, do)
	a = m.M
	if dp == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bc = Fn11893(m, av)
	a = m.M
	if bc == 0 {
		goto o
	}
	i = bc
	goto B
ak:
	dt = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	j = dt
	goto al
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G28
	if du == dv {
		goto aA
	}
	bl = b + 72
	w = 0
	E = j
	bm = -2147483646
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	d = Fn11915(m, E, bl, bm)
	a = m.M
	if w == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if d == 0 {
		goto o
	}
	br = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[166])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[167])))
	if bs < 1 {
		goto L
	}
	dw = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dw != 16 {
		goto L
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[167]))) = bu
	F = *(*int32)(unsafe.Add(a, uint32(bt+968372+bu<<2)+608))
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(F))) = cB
	dx = m.Env.PyObject_Init(m, F, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	k = F
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aD:
	G = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[168])))
	T = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[169])))
	U = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[170])))
	V = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[171])))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[172])))
	c = m.Env.X_PyObject_GC_New(m, dz)
	a = m.M
	if c == 0 {
		H = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	dA = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dA + 6622
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bA + 1
aE:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = W
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(W)
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	if T == W {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	if U == 0 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bC + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	if S == 0 {
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S
	if V == 0 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dC)
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	if dB == bH {
		goto aF
	}
	dD = m.G1
	dE = m.G35
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.Env.PyErr_SetString(m, dF, dD+45484)
	a = m.M
aG:
	X = d
	Y = p
	Z = c
	aa = 88
	goto F
aA:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh + 1
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bl = b + 68
	w = ax
	E = aw
	bm = 3
	goto aB
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	b7 = m.G1
	Fn11890(m, b7+67403, 88, b7+2525)
	a = m.M
	b9 = d
	goto I
aK:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		z = d
		A = p
		B = b2
		goto l
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	z = d
	A = p
	B = b4
	goto l
T:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	q = d
	r = b0
	goto a
aF:
	dG = m.G5
	dH = Fn11906(m, c, dG, b+68)
	a = m.M
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bN)
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f == bN {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	dI = m.G23
	if f == dI {
		goto V
	}
	dJ = m.G24
	if f == dJ {
		goto V
	}
	dK = m.G5
	if f != dK {
		goto aL
	}
V:
	dL = m.G23
	bR = base.B2i32(f == dL)
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if bR == 0 {
		goto aK
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	bV = 89
	dO = m.G35
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	I = Fn11915(m, dP, b+72, -2147483647)
	a = m.M
	if I == bU {
		q = d
		r = bV
		goto a
	}
	bW = 0
	Fn11924(m, I, bW, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		q = d
		r = bV
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	bZ = 89
	if bY != 0 {
		q = d
		r = bZ
		goto a
	}
	b0 = bZ
	b1 = I
	goto T
q:
	bI = 88
	bJ = m.G1
	Fn11890(m, bJ+25724, bI, bJ+2525)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		q = d
		r = bI
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	bM = 88
	if bL == 0 {
		b0 = bM
		b1 = H
		goto T
	}
	q = d
	r = bM
	goto a
L:
	dy = *(*int32)(unsafe.Add(a, uint32(R)+152))
	bv = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if bv != 0 {
		k = bv
		goto aC
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		H = bw
		goto q
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	H = by
	goto q
aL:
	bQ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bQ < 0 {
		goto aJ
	}
	bR = bQ
	goto aM
}
