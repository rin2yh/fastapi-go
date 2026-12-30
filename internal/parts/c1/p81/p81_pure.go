//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p80"
	"unsafe"
)

func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, dl, c, dm, au, av, aG, dn, do, J, ad, dp, dq, dr, ae, aH int32
	var b, aw, f, ds, aI, dt, aJ, du, dv, s, dw, aK, dx, aL, dy, dz int32
	var K, af, ax, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, dA, aV, dB int32
	var aW, dC, dD, j, dE, aX, dF, aY, dG, dH, u, aZ, a0, a1, a2, dI int32
	var dJ, dK, dL, v, a3, a4, a5, a6, dM, a7, dN, a8, dO, dP, L, ay int32
	var a9, ba, bb, bc, bd, dQ, ag, dR, be, dS, dT, g, bf, dU, dV, P int32
	var az, bg, bh, bi, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bj, d5, d6 int32
	var k, d7, bk, d8, bl, d9, ea, w, bm, bn, bo, bp, eb, ec, ed, ee int32
	var d, bq, br, bs, bt, bu, ef, bv, eg, eh, ei, ej, U, aA, bw, bx int32
	var ek, by, el, em, en, eo, ep, bz, eq, bA, er, V, bB, es, bC, bD int32
	var bE, et, ah, bF, bG, bH, bI, eu, ev, x, bJ, bK, bL, ai, bM, ew int32
	var ex, ey, bN, ez, bO, eA, eB, l, eC, bP, eD, bQ, eE, eF, y, bR int32
	var bS, bT, bU, eG, eH, eI, eJ, e, bV, bW, bX, bY, bZ, eK, b0, eL int32
	var eM, eN, eO, W, aB, b1, b2, eP, b3, eQ, eR, eS, eT, eU, b4, eV int32
	var b5, eW, X, eX, b6, Y, b7, b8, eY, aj, eZ, b9, e0, e1, h, ca int32
	var cb, e2, e3, t, cc, cd, e4, e5, ce, ak, cf, e6, cg, e7, e8, e9 int32
	var aC, al, ch, ci, cj, ck, cl, cm, fa, cn, fb, fc, n, fd, co, fe int32
	var cp, ff, fg, z, cq, aD, cr, cs, ct, cu, fh, fi, fj, fk, A, cv int32
	var cw, cx, cy, fl, cz, fm, cA, fn, fo, N, cB, cC, cD, cE, cF, cG int32
	var cH, cI, fp, cJ, fq, cK, fr, fs, Q, ft, fu, B, cL, cM, cN, cO int32
	var cP, am, cQ, fv, fw, cR, cS, cT, cU, cV, cW, cX, R, F, cY, cZ int32
	var fx, c0, fy, c1, fz, fA, c2, c3, c4, an, ao, ap, aq, o, p, q int32
	var r, c5, c6, Z, aa, ab, C, D, E, c7, c8, S, T, G, H, c9 int32
	var da, i, db, fB, aE, ar, dc, dd, I, as, de, df, dg, dh, at, fC int32
	var fD, fE, di, ac int32
	var fF, fG, fH, dj, dk int64
	var fI float64
	_, _ = dr, fE
	aF = 0
	dl = m.G0
	c = dl - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	dm = m.G1
	fF = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fF
	if l3 == aF {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto e
	}
	if au == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 7856
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at + 106664
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, at+106044, c)
	a = m.M
e:
	di = m.G1
	Fn1193(m, di+7825, 495, di+2429)
	a = m.M
	ac = 0
i:
	m.G0 = c + 64
	return ac
al:
	if J == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
s:
	aw = 0
	f = m.Env.PyList_New(m, aw)
	a = m.M
	if f == aw {
		goto am
	}
b:
	ds = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aJ == 0 {
		goto an
	}
	du = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, b, aI)
	a = m.M
	s = du
ao:
	if s != 0 {
		goto ap
	}
	i = 504
a:
	db = m.G1
	Fn1193(m, db+7825, i, db+2429)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = fB
	ar = 0
aq:
	if 1073741823 < aE {
		I = ar
		goto j
	}
	dc = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		I = ar
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = ar
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if as == 0 {
		ac = I
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		ac = I
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		ac = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ac = I
	goto i
u:
	if l2 != 1 {
		goto ak
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	b = ae
	goto s
v:
	dn = m.G1
	do = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, au, dn+7856)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if do < 0 {
		goto al
	}
	if l2 != 0 {
		b = J
		goto s
	}
	if J != 0 {
		b = J
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad + 7856
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad + 106664
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ad+106044, c+32)
	a = m.M
	goto e
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	goto v
am:
	dd = m.G1
	Fn1193(m, dd+7825, 502, dd+2429)
	a = m.M
	I = aw
	goto j
f:
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c9 {
		i = H
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	if da != 0 {
		i = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	goto a
g:
	if S == 0 {
		i = T
		goto a
	}
	G = S
	H = T
	goto f
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		S = C
		T = E
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		S = C
		T = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	S = C
	T = E
	goto g
k:
	if aa == 0 {
		S = Z
		T = ab
		goto g
	}
	C = Z
	D = aa
	E = ab
	goto d
c:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		Z = o
		aa = q
		ab = r
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		Z = o
		aa = q
		ab = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Z = o
	aa = q
	ab = r
	goto k
at:
	o = 0
	p = ao
	q = ap
	r = aq
	goto c
an:
	dv = m.Env.PyObject_GetAttr(m, b, aI)
	a = m.M
	s = dv
	goto ao
ap:
	dw = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[2])))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if aL == 0 {
		goto au
	}
	dy = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	K = dy
av:
	af = 504
	ax = 0
	if K != 0 {
		goto aw
	}
	o = ax
	p = s
	q = 0
	r = af
	goto c
au:
	dz = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	K = dz
	goto av
aw:
	aM = m.Env.PyObject_Size(m, K)
	a = m.M
	if aM == -1 {
		o = ax
		p = s
		q = K
		r = af
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	O = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if O == 0 {
		o = ax
		p = s
		q = 0
		r = af
		goto c
	}
	aP = 0
	aQ = Fn1263(m, s, O)
	a = m.M
	if aQ < aP {
		o = aP
		p = s
		q = O
		r = af
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	if aQ == 0 {
		goto z
	}
	dA = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[2])))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if aW == 0 {
		goto ax
	}
	dC = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, b, aV)
	a = m.M
	j = dC
ay:
	if j != 0 {
		goto az
	}
	i = 505
	goto a
l:
	goto at
m:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto b
t:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto A
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	fx = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if c1 == 0 {
		goto aA
	}
	fz = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, b, c0, F)
	a = m.M
	c2 = fz
aB:
	if 0 <= c2 {
		goto aC
	}
	G = F
	H = 506
	goto f
h:
	if R != 0 {
		F = R
		goto t
	}
	ao = g
	ap = 0
	aq = 506
	goto l
B:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto b
	}
	an = x
	goto m
C:
	o = h
	p = t
	q = cV
	r = 510
	goto c
D:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto b
	}
	an = B
	goto m
z:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cR <= 1073741823 {
		goto aD
	}
	I = f
	goto j
ax:
	dD = m.Env.PyObject_GetAttr(m, b, aV)
	a = m.M
	j = dD
	goto ay
az:
	dE = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if aY == 0 {
		goto aE
	}
	dG = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, b, aX)
	a = m.M
	u = dG
aF:
	if u != 0 {
		goto aG
	}
	C = 0
	D = j
	E = 505
	goto d
aE:
	dH = m.Env.PyObject_GetAttr(m, b, aX)
	a = m.M
	u = dH
	goto aF
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto E
	}
	dI = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, j, u)
	a = m.M
	v = dI
F:
	if v != 0 {
		goto aH
	}
	ao = u
	ap = j
	aq = 505
	goto l
E:
	if a0 == 0 {
		goto aI
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if dJ != 0 {
		dK = Fn1275(m, j, u)
		a = m.M
		v = dK
		goto F
	}
aI:
	dL = Fn1276(m, j, u)
	a = m.M
	v = dL
	goto F
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	dM = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[3])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if a8 == 0 {
		goto aJ
	}
	dO = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	L = dO
aK:
	if L != 0 {
		goto aL
	}
	G = v
	H = 505
	goto f
aJ:
	dP = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	L = dP
	goto aK
aL:
	ay = 0
	a9 = m.Env.PySequence_Contains(m, L, v)
	a = m.M
	if !(ay <= a9) {
		o = v
		p = L
		q = ay
		r = 505
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if a9 != 1 {
		goto aM
	}
	dR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	if ag == 0 {
		goto aN
	}
	dS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, be)
	a = m.M
	g = dS
aO:
	if g != 0 {
		goto aP
	}
	i = 506
	goto a
n:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if ah == 0 {
		goto aQ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bH + 1
aR:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bI
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, ev, c+56, int32(-2147483647), bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
L:
	if x != 0 {
		goto aS
	}
	i = 508
	goto a
aT:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bh != 0 {
		goto aU
	}
	bE = bD
aV:
	et = m.Env.PyLong_FromLong(m, bE+1)
	a = m.M
	R = et
	goto h
aM:
	d4 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[2])))
	if ag == 0 {
		goto aW
	}
	d5 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, bj)
	a = m.M
	k = d5
aX:
	if k != 0 {
		goto aY
	}
	i = 507
	goto a
aN:
	dT = m.Env.PyObject_GetAttr(m, b, be)
	a = m.M
	g = dT
	goto aO
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G27
	dV = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[5])))
	if bf != dU {
		goto aZ
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az&1 == 0 {
		goto a0
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		F = P
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bg + 1
	F = P
	goto t
aZ:
	d1 = m.G25
	if bf != d1 {
		goto a1
	}
	fI = *(*float64)(unsafe.Add(a, uint32(g)+8))
	d2 = m.Env.PyFloat_FromDouble(m, base.F64_add(fI, float64(1)))
	a = m.M
	R = d2
	goto h
a0:
	bh = az & 2
	bi = int32(uint32(az) >> 3)
	if bi == 1 {
		goto aT
	}
	if bi != 2 {
		goto a2
	}
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	dj = fG<<30 | fH
	if bh != 0 {
		goto a3
	}
	dk = dj
a4:
	dW = m.Env.PyLong_FromLongLong(m, dk+1)
	a = m.M
	R = dW
	goto h
a2:
	dX = m.G27
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	R = d0
	goto h
a3:
	dk = 0 - dj
	goto a4
a1:
	d3 = m.Env.PyNumber_InPlaceAdd(m, g, P)
	a = m.M
	R = d3
	goto h
aW:
	d6 = m.Env.PyObject_GetAttr(m, b, bj)
	a = m.M
	k = d6
	goto aX
aY:
	d7 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bl == 0 {
		goto a5
	}
	d9 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, b, bk)
	a = m.M
	w = d9
a6:
	if w != 0 {
		goto a7
	}
	G = k
	H = 507
	goto f
a5:
	ea = m.Env.PyObject_GetAttr(m, b, bk)
	a = m.M
	w = ea
	goto a6
a7:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	if bo == 0 {
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto M
	}
	eb = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, k, w)
	a = m.M
	d = eb
N:
	if d != 0 {
		goto a8
	}
	o = k
	p = w
	q = ay
	r = 507
	goto c
M:
	if bn == 0 {
		goto a9
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if ec != 0 {
		ed = Fn1275(m, k, w)
		a = m.M
		d = ed
		goto N
	}
a9:
	ee = Fn1276(m, k, w)
	a = m.M
	d = ee
	goto N
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	bu = 1
	ef = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[6])))
	if d == bv {
		ah = bu
		goto n
	}
	eg = m.G5
	if d == eg {
		goto Q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = m.G33
	if eh != ei {
		goto ba
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej != 1 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = U & 32
	bw = int32(uint32(U)>>2) & 7
	if bw == 1 {
		goto bb
	}
	if bw != 2 {
		goto bc
	}
	if aA == 0 {
		goto bd
	}
	if U&64 != 0 {
		goto be
	}
	bx = 28
bf:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(d+bx))))
	V = ek
o:
	if V == 34 {
		ah = bu
		goto n
	}
Q:
	ah = 0
	goto n
ba:
	bB = 0
	es = m.Env.PyObject_RichCompare(m, d, bv, int32(2))
	a = m.M
	bC = Fn1252(m, es)
	a = m.M
	if bB <= bC {
		ah = bC
		goto n
	}
	Z = bB
	aa = d
	ab = 507
	goto k
bc:
	if aA == 0 {
		goto bg
	}
	if U&64 != 0 {
		goto bh
	}
	bz = 28
bi:
	bA = d + bz
bj:
	er = *(*int32)(unsafe.Add(a, uint32(bA)))
	V = er
	goto o
bd:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo))))
	V = ep
	goto o
bb:
	if aA == 0 {
		goto bk
	}
	if U&64 != 0 {
		goto bl
	}
	by = 28
bm:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d+by))))
	V = el
	goto o
be:
	bx = 20
	goto bf
bk:
	em = *(*int32)(unsafe.Add(a, uint32(d)+28))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	V = en
	goto o
bl:
	by = 20
	goto bm
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = eq
	goto bj
bh:
	bz = 20
	goto bi
aU:
	bE = 0 - bD
	goto aV
aQ:
	ey = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[2])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bO == 0 {
		goto bn
	}
	eA = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, b, bN)
	a = m.M
	l = eA
bo:
	if l != 0 {
		goto bp
	}
	i = 509
	goto a
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bL <= ai {
		goto R
	}
	if ai <= bL>>1 {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai + 1
	ew = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+ai<<2))) = x
	goto B
R:
	ex = m.Env.PyList_Append(m, f, x)
	a = m.M
	if ex != -1 {
		goto B
	}
	C = 0
	D = x
	E = 508
	goto d
bn:
	eB = m.Env.PyObject_GetAttr(m, b, bN)
	a = m.M
	l = eB
	goto bo
bp:
	eC = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bQ == 0 {
		goto br
	}
	eE = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, b, bP)
	a = m.M
	y = eE
bs:
	if y != 0 {
		goto bt
	}
	C = 0
	D = l
	E = 509
	goto d
br:
	eF = m.Env.PyObject_GetAttr(m, b, bP)
	a = m.M
	y = eF
	goto bs
bt:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bT == 0 {
		goto S
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto S
	}
	eG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	e = eG
T:
	if e != 0 {
		goto bu
	}
	ao = y
	ap = l
	aq = 509
	goto l
S:
	if bS == 0 {
		goto bv
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if eH != 0 {
		eI = Fn1275(m, l, y)
		a = m.M
		e = eI
		goto T
	}
bv:
	eJ = Fn1276(m, l, y)
	a = m.M
	e = eJ
	goto T
bu:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	bZ = 1
	eK = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[7])))
	if e == b0 {
		Y = bZ
		goto p
	}
	eL = m.G5
	if e != eL {
		goto bw
	}
	Y = 0
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if Y == 0 {
		goto bx
	}
	eZ = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[8])))
	if aj == 0 {
		goto by
	}
	e0 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, b9)
	a = m.M
	h = e0
bz:
	if h != 0 {
		goto bA
	}
	i = 510
	goto a
bw:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G33
	if eM != eN {
		goto bB
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eO != 1 {
		goto bC
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = W & 32
	b1 = int32(uint32(W)>>2) & 7
	if b1 == 1 {
		goto bD
	}
	if b1 != 2 {
		goto bE
	}
	if aB == 0 {
		goto bF
	}
	if W&64 != 0 {
		goto bG
	}
	b2 = 28
bH:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(e+b2))))
	X = eP
q:
	if X == 40 {
		Y = bZ
		goto p
	}
bC:
	Y = 0
	goto p
bB:
	eX = m.Env.PyObject_RichCompare(m, e, b0, int32(2))
	a = m.M
	b6 = Fn1252(m, eX)
	a = m.M
	if b6 < 0 {
		S = e
		T = 509
		goto g
	}
	Y = b6
	goto p
bE:
	if aB == 0 {
		goto bI
	}
	if W&64 != 0 {
		goto bJ
	}
	b4 = 28
bK:
	b5 = e + b4
bL:
	eW = *(*int32)(unsafe.Add(a, uint32(b5)))
	X = eW
	goto q
bF:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	X = eU
	goto q
bD:
	if aB == 0 {
		goto bM
	}
	if W&64 != 0 {
		goto bN
	}
	b3 = 28
bO:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+b3))))
	X = eQ
	goto q
bG:
	b2 = 20
	goto bH
bM:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	X = eS
	goto q
bN:
	b3 = 20
	goto bO
bI:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b5 = eV
	goto bL
bJ:
	b4 = 20
	goto bK
bx:
	fa = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[2])))
	if aj == 0 {
		goto bP
	}
	fb = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, cn)
	a = m.M
	n = fb
bQ:
	if n != 0 {
		goto bR
	}
	i = 511
	goto a
by:
	e1 = m.Env.PyObject_GetAttr(m, b, b9)
	a = m.M
	h = e1
	goto bz
bA:
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ca {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ca + 1
bS:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cb
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, e3, c+56, int32(-2147483647), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cc {
		goto X
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	if t == 0 {
		G = h
		H = 510
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e5 = m.G11
	if e4 != e5 {
		goto bT
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ce <= ak {
		goto Y
	}
	if ak <= ce>>1 {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cf + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ak + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(e6+ak<<2))) = t
r:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto b
	}
	an = t
	goto m
bT:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	aC = 0
	al = m.Env.PyObject_VectorcallMethod(m, e9, c+56, int32(-2147483646), aC)
	a = m.M
	if al == aC {
		cV = aC
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto r
Y:
	cg = 0
	e7 = m.Env.PyList_Append(m, h, t)
	a = m.M
	if cg <= e7 {
		goto r
	}
	cV = cg
	goto C
bP:
	fc = m.Env.PyObject_GetAttr(m, b, cn)
	a = m.M
	n = fc
	goto bQ
bR:
	fd = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cp == 0 {
		goto bV
	}
	ff = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, b, co)
	a = m.M
	z = ff
bW:
	cq = 511
	aD = 0
	if z == aD {
		ao = n
		ap = aD
		aq = cq
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(cr)+56))
	if ct == 0 {
		goto aa
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu == 0 {
		goto aa
	}
	fh = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, n, z)
	a = m.M
	A = fh
ab:
	if A == 0 {
		o = z
		p = n
		q = aD
		r = cq
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[11])))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cA == 0 {
		goto bX
	}
	fn = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, b, cz)
	a = m.M
	N = fn
bY:
	cB = 511
	cC = 0
	if N != 0 {
		goto bZ
	}
	C = cC
	D = A
	E = cB
	goto d
bV:
	fg = m.Env.PyObject_GetAttr(m, b, co)
	a = m.M
	z = fg
	goto bW
aa:
	if cs == 0 {
		goto b0
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if fi != 0 {
		fj = Fn1275(m, n, z)
		a = m.M
		A = fj
		goto ab
	}
b0:
	fk = Fn1276(m, n, z)
	a = m.M
	A = fk
	goto ab
bX:
	fo = m.Env.PyObject_GetAttr(m, b, cz)
	a = m.M
	N = fo
	goto bY
bZ:
	cD = m.Env.PySequence_Contains(m, N, A)
	a = m.M
	if !(0 <= cD) {
		C = N
		D = A
		E = cB
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	if cD == 1 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cI {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cI + 1
b1:
	fp = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[11])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cK == 0 {
		goto b2
	}
	fr = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, b, cJ)
	a = m.M
	Q = fr
b3:
	if Q != 0 {
		goto b4
	}
	C = cC
	D = b
	E = 514
	goto d
b2:
	fs = m.Env.PyObject_GetAttr(m, b, cJ)
	a = m.M
	Q = fs
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	B = m.Env.PyObject_VectorcallMethod(m, fu, c+56, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	if B == 0 {
		i = 514
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cP <= am {
		goto ai
	}
	if am <= cP>>1 {
		goto ai
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am + 1
	fv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fv+am<<2))) = B
	goto D
ai:
	fw = m.Env.PyList_Append(m, f, B)
	a = m.M
	if fw != -1 {
		goto D
	}
	G = B
	H = 514
	goto f
aD:
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	aE = cS
	ar = f
	goto aq
aA:
	fA = m.Env.PyObject_SetAttr(m, b, c0, F)
	a = m.M
	c2 = fA
	goto aB
aC:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto b
	}
	an = F
	goto m
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bg, dS, av, bh, aK, bi, aL, bj, dT, dU, aM, bk, aN, bl int32
	var aw, dV, dW, dX, dY, dZ, bm, aO, aP, bn, d0, bo, bp, aQ, I, J int32
	var d1, d2, d3, d4, bq, d5, br, bs, j, d6, bt, d7, d8, t, bu, d9 int32
	var aR, ea, V, bv, bw, eb, ec, ed, bx, y, by, bz, bA, bB, bC, bD int32
	var bE, ee, aS, ef, W, bF, bG, eg, eh, ei, bH, ej, bI, ek, bJ, el int32
	var em, u, bK, en, aT, eo, X, bL, bM, ep, eq, er, bN, z, bO, bP int32
	var bQ, bR, bS, bT, bU, es, aU, et, Y, bV, bW, eu, ev, ew, bX, ex int32
	var bY, ey, bZ, ez, eA, v, b0, eB, aV, eC, Z, b1, b2, eD, eE, eF int32
	var b3, A, b4, b5, b6, b7, b8, b9, ca, eG, aW, eH, aa, cb, cc, eI int32
	var eJ, eK, cd, ce, cf, cg, k, eL, ch, eM, ci, eN, eO, g, cj, ck int32
	var cl, cm, eP, eQ, d, cn, aX, co, cp, cq, cr, eR, aY, eS, ab, cs int32
	var ct, eT, eU, eV, cu, l, eW, cv, eX, cw, eY, eZ, h, cx, cy, cz int32
	var e0, e1, cA, c, cB, aZ, cC, cD, cE, ac, e2, cF, e3, e4, a0, e5 int32
	var cG, cH, n, e6, e7, e8, e9, fa, ax, cI, cJ, fb, cK, fc, ad, a1 int32
	var cL, a2, cM, cN, cO, cP, ae, cQ, a3, a4, a5, fd, fe, a6, cR, ff int32
	var a7, fg, cS, cT, o, fh, fi, fj, fk, fl, ay, cU, cV, fm, fn, fo int32
	var cW, fp, fq, cX, fr, fs, ft, fu, fv, cY, fw, fx, fy, fz, cZ, p int32
	var fA, fB, fC, fD, fE, az, c0, c1, a8, a9, w, fF, fG, af, c2, aA int32
	var B, c3, fH, ba, fI, ag, c4, c5, fJ, fK, fL, c6, q, fM, c7, fN int32
	var c8, fO, fP, ah, c9, da, fQ, fR, x, fS, db, fT, dc, fU, fV, ai int32
	var dd, de, df, dg, aj, ak, al, dh, aB, aC, aD, aE, di, dj, r, fW int32
	var dk, fX, dl, fY, fZ, am, dm, dn, do, s, f0, dp, f1, dq, f2, f3 int32
	var an, dr, ds, dt, bb, bc, bd, C, K, L, N, du, dv, be, O, P int32
	var Q, R, dw, dx, dy, dz, dA, dB, D, E, S, dC, bf, ao, ap, aq int32
	var ar, dD, dE, F, G, H, dF, dG, i, dH, f, e, aF, dI, dJ, aG int32
	var dK, dL, as, aH, f4, f5, f6, aI, dM, dN, aJ, dO, dP, dQ, at, au int32
	var f7 int64
	var f8, f9, T, U float64
	_, _ = dX, f6
	dR = m.G0
	b = dR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	f7 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f7
	if l3 == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto m
	}
	if av == 0 {
		goto B
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto C
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 43327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 29040
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aw+106044, b)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == 0 {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
s:
	dQ = m.G1
	Fn1541(m, dQ+43305, 398, dQ+1088)
	a = m.M
	at = 0
	au = b
o:
	m.G0 = au + 80
	return at
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 43327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 29040
	f4 = m.G16
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, aH+106044, b+32)
	a = m.M
	goto m
al:
	as = I + 2
	goto h
am:
	as = I + 3
	goto h
p:
	d5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[15])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bt == 0 {
		goto an
	}
	d7 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	t = d7
ao:
	if t != 0 {
		goto ap
	}
	i = 399
c:
	dH = m.G1
	Fn1541(m, dH+43305, i, dH+1088)
	a = m.M
	f = 0
	e = b
b:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if aF == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if aG == 0 {
		at = f
		au = e
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dK {
		at = f
		au = e
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dL
	if dL != 0 {
		at = f
		au = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	at = f
	au = e
	goto o
D:
	bm = (2 - l2) & 3
	if bm == 0 {
		aQ = l2
		goto aq
	}
	aO = l2
	aP = b + 72 + l2<<2
	bn = bm
ar:
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if d0 == 0 {
		as = aO
		goto h
	}
	bo = aO + 1
	bp = bn + -1
	if bp != 0 {
		aO = bo
		aP = aP + 4
		bn = bp
		goto ar
	}
	aQ = bo
aq:
	if uint32(l2+1) < 3 {
		goto p
	}
	I = aQ
	J = b + 72 + aQ<<2
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if d1 == 0 {
		as = I
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if d2 != 0 {
		goto at
	}
	as = I + 1
	goto h
ai:
	dY = m.G1
	dZ = Fn1588(m, l3, bh, b+56, b+72, l2, av, dY+43327)
	a = m.M
	if dZ < 0 {
		goto m
	}
	goto D
B:
	if l2 != 2 {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	goto p
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	dT = m.G1
	dU = Fn1588(m, l3, bh, b+56, b+72, l2, av, dT+43327)
	a = m.M
	if dU < 0 {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto D
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto C
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if d3 == 0 {
		goto al
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if d4 == 0 {
		goto am
	}
	bq = I + 4
	if bq != 2 {
		I = bq
		J = J + 16
		goto as
	}
	goto p
an:
	d8 = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	t = d8
	goto ao
ap:
	bu = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	aR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[17])))
	ea = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aR, ea)
	a = m.M
	if V == 0 {
		goto ay
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		y = V
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv + 1
	y = V
E:
	by = 0
	bz = Fn1589(m, t, y)
	a = m.M
	if by <= bz {
		goto az
	}
	C = t
	K = y
	L = by
	N = 399
q:
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	be = 0
	if K == be {
		D = be
		E = L
		S = N
		goto i
	}
	O = be
	P = K
	Q = L
	R = N
u:
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dw {
		D = O
		E = Q
		S = R
		goto i
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dx
	if dx != 0 {
		D = O
		E = Q
		S = R
		goto i
	}
	dy = O
	dz = P
	dA = Q
	dB = R
aA:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	D = dy
	E = dA
	S = dB
i:
	dC = m.G1
	Fn1541(m, dC+43305, S, dC+1088)
	a = m.M
	bf = 0
	if E == bf {
		F = bf
		G = D
		H = b
		goto v
	}
	ao = bf
	ap = D
	aq = b
	ar = E
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		F = ao
		G = ap
		H = aq
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		F = ao
		G = ap
		H = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	F = ao
	G = ap
	H = aq
v:
	if G == 0 {
		f = F
		e = H
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		f = F
		e = H
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		f = F
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = F
	e = H
	goto b
w:
	C = bb
	K = bc
	L = 0
	N = bd
	goto q
H:
	bb = t
	bc = 0
	bd = 399
	goto w
ay:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aB
	}
	eb = m.G20
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bw, ec)
	a = m.M
	if ed == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bx = Fn1543(m, aR)
	a = m.M
	if bx == 0 {
		goto H
	}
	y = bx
	goto E
az:
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if bz == 0 {
		goto aC
	}
	bE = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[16])))
	aS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[18])))
	ef = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aS, ef)
	a = m.M
	if W == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		s = W
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
	s = W
K:
	f0 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[19])))
	f1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if dq == 0 {
		goto aE
	}
	f2 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, s, dp)
	a = m.M
	an = f2
aF:
	if an != 0 {
		goto aG
	}
	dr = 0
	O = dr
	P = s
	Q = dr
	R = 400
	goto u
aC:
	ej = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[15])))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bJ == 0 {
		goto aH
	}
	el = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, j, bI)
	a = m.M
	u = el
aI:
	if u != 0 {
		goto aJ
	}
	i = 401
	goto c
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	eg = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bG, eh)
	a = m.M
	if ei != 0 {
		goto aK
	}
	i = 400
	goto c
L:
	bH = Fn1543(m, aS)
	a = m.M
	if bH != 0 {
		s = bH
		goto K
	}
	i = 400
	goto c
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aH:
	em = m.Env.PyObject_GetAttr(m, j, bI)
	a = m.M
	u = em
	goto aI
aJ:
	bK = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[20])))
	eo = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, en, aT, eo)
	a = m.M
	if X == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		z = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bL + 1
	z = X
M:
	bO = 0
	bP = Fn1589(m, u, z)
	a = m.M
	if bO <= bP {
		goto aM
	}
	C = u
	K = z
	L = bO
	N = 401
	goto q
N:
	bb = u
	bc = 0
	bd = 401
	goto w
aL:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aN
	}
	ep = m.G20
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bM, eq)
	a = m.M
	if er == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bN = Fn1543(m, aT)
	a = m.M
	if bN == 0 {
		goto N
	}
	z = bN
	goto M
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if bP == 0 {
		goto aO
	}
	bU = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[16])))
	aU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[18])))
	et = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, es, aU, et)
	a = m.M
	if Y == 0 {
		goto aP
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		r = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV + 1
	r = Y
Q:
	fW = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[21])))
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dl == 0 {
		goto aQ
	}
	fY = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, r, dk)
	a = m.M
	am = fY
aR:
	if am != 0 {
		goto aS
	}
	dm = 0
	O = dm
	P = r
	Q = dm
	R = 402
	goto u
aO:
	ex = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[15])))
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bZ == 0 {
		goto aT
	}
	ez = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, bY)
	a = m.M
	v = ez
aU:
	if v != 0 {
		goto aV
	}
	i = 403
	goto c
aP:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto R
	}
	eu = m.G20
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bW, ev)
	a = m.M
	if ew != 0 {
		goto aW
	}
	i = 402
	goto c
R:
	bX = Fn1543(m, aU)
	a = m.M
	if bX != 0 {
		r = bX
		goto Q
	}
	i = 402
	goto c
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aT:
	eA = m.Env.PyObject_GetAttr(m, j, bY)
	a = m.M
	v = eA
	goto aU
aV:
	b0 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[16])))
	aV = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[22])))
	eC = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aV, eC)
	a = m.M
	if Z == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		A = Z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1 + 1
	A = Z
S:
	b4 = 0
	b5 = Fn1589(m, v, A)
	a = m.M
	if b4 <= b5 {
		goto aY
	}
	C = v
	K = A
	L = b4
	N = 403
	goto q
T:
	bb = v
	bc = 0
	bd = 403
	goto w
aX:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aZ
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, b2, eE)
	a = m.M
	if eF == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b3 = Fn1543(m, aV)
	a = m.M
	if b3 == 0 {
		goto T
	}
	A = b3
	goto S
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if b5 == 0 {
		goto a0
	}
	ca = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[16])))
	aW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[18])))
	eH = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aW, eH)
	a = m.M
	if aa == 0 {
		goto a1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		k = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb + 1
	k = aa
W:
	eL = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[19])))
	eM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if ci == 0 {
		goto a2
	}
	eN = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, k, ch)
	a = m.M
	g = eN
a3:
	if g != 0 {
		goto a4
	}
	cj = 0
	aB = cj
	aC = k
	aD = cj
	aE = 404
a5:
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < di {
		D = aB
		E = aD
		S = aE
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dj
	if dj != 0 {
		D = aB
		E = aD
		S = aE
		goto i
	}
	dy = aB
	dz = aC
	dA = aD
	dB = aE
	goto aA
a0:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		f = ce
		e = b
		goto b
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	f = cg
	e = b
	goto b
a1:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto X
	}
	eI = m.G20
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cc, eJ)
	a = m.M
	if eK != 0 {
		goto a6
	}
	i = 404
	goto c
X:
	cd = Fn1543(m, aW)
	a = m.M
	if cd != 0 {
		k = cd
		goto W
	}
	i = 404
	goto c
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a2:
	eO = m.Env.PyObject_GetAttr(m, k, ch)
	a = m.M
	g = eO
	goto a3
a4:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, eQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto x
	}
	aX = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		cp = aX
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto x
	}
	cp = co
a8:
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if d == 0 {
		i = 404
		goto c
	}
	cr = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[16])))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	eS = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aY, eS)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		l = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
	l = ab
Z:
	eW = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[21])))
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cw == 0 {
		goto ba
	}
	eY = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, l, cv)
	a = m.M
	h = eY
bb:
	if h != 0 {
		goto bc
	}
	C = l
	K = 0
	L = d
	N = 405
	goto q
j:
	dh = m.G1
	Fn1541(m, dh+43305, al, dh+1088)
	a = m.M
	ao = 0
	ap = ak
	aq = b
	ar = d
	goto G
aa:
	ak = 0
	al = 405
	goto j
a9:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bd
	}
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, ct, eU)
	a = m.M
	if eV == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cu = Fn1543(m, aY)
	a = m.M
	if cu == 0 {
		goto aa
	}
	l = cu
	goto Z
ba:
	eZ = m.Env.PyObject_GetAttr(m, l, cv)
	a = m.M
	h = eZ
	goto bb
bc:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cz + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	cA = 0
	c = m.Env.PyObject_VectorcallMethod(m, e1, b+56, int32(-2147483646), cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto y
	}
	aZ = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		cD = aZ
		goto bf
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC
bf:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if c == 0 {
		ak = cA
		al = 405
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = m.G25
	if ac != e2 {
		goto bg
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G25
	if cF != e3 {
		goto bh
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(f8, f9) == 0 {
		goto a
	}
d:
	c3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[16])))
	ba = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[18])))
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fH, ba, fI)
	a = m.M
	if ag == 0 {
		goto bi
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		q = ag
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c4 + 1
	q = ag
ac:
	fM = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[19])))
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if c8 == 0 {
		goto bj
	}
	fO = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, q, c7)
	a = m.M
	ah = fO
bk:
	if ah != 0 {
		goto bl
	}
	O = c
	P = q
	Q = d
	R = 407
	goto u
k:
	ak = c
	al = 406
	goto j
l:
	ao = aj
	ap = c
	aq = b
	ar = d
	goto G
ad:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	aj = df
	goto l
a:
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[18])))
	x = Fn1536(m, fR)
	a = m.M
	if x != 0 {
		goto bm
	}
	ak = c
	al = 409
	goto j
e:
	if B == 0 {
		goto a
	}
	goto d
r:
	B = int32(uint32(aA) >> 31)
	goto e
z:
	if af == 0 {
		goto a
	}
	if ad&2 != 0 {
		goto bn
	}
	c2 = af
bo:
	aA = c2
	goto r
bp:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = fF - fG
	goto z
f:
	if w < 0 {
		goto k
	}
	B = w
	goto e
A:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	w = a8
	goto f
g:
	cZ = 0
	p = m.Env.PyObject_RichCompare(m, d, c, cZ)
	a = m.M
	if p == cZ {
		goto k
	}
	fA = m.G26
	if p == fA {
		goto ae
	}
	fB = m.G14
	if p == fB {
		goto ae
	}
	fC = m.G5
	if p != fC {
		goto bq
	}
ae:
	fD = m.G26
	az = base.B2i32(p == fD)
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		w = az
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		w = az
		goto f
	}
	a8 = az
	a9 = p
	goto A
bg:
	fb = m.G27
	if ac != fb {
		goto bs
	}
	if d == c {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G27
	if cK != fc {
		goto bt
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad != a1 {
		goto bu
	}
	ae = int32(uint32(ad) >> 3)
bv:
	if ae == 0 {
		goto a
	}
	if ae == 1 {
		goto bp
	}
	cQ = ae<<2 + 8
	a3 = d + cQ
	a4 = c + cQ
	a5 = ae
bw:
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = fd - fe
	if uint32(a5) < 2 {
		af = a6
		goto z
	}
	cR = -4
	if a6 == 0 {
		a3 = a3 + cR
		a4 = a4 + cR
		a5 = a5 + -1
		goto bw
	}
	af = a6
	goto z
bh:
	e4 = m.G27
	if cF != e4 {
		goto g
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto bx
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(T, base.F64_convert_i32_s(e5*(1-a0&3))) == 0 {
		goto a
	}
	goto d
bx:
	if uint64(base.I64_reinterpret_f64(T)<<1) < 18437736874454810624 {
		goto by
	}
	if base.F64_lt(T, float64(0)) == 0 {
		goto a
	}
	goto d
by:
	cG = a0 & 3
	if base.F64_ge(T, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(cG) {
		goto a
	}
	if base.F64_lt(T, float64(1.073741824e+09)) != 0 {
		goto d
	}
bA:
	cH = 0
	n = m.Env.PyObject_RichCompare(m, d, c, cH)
	a = m.M
	if n == cH {
		goto k
	}
	e6 = m.G26
	if n == e6 {
		goto af
	}
	e7 = m.G14
	if n == e7 {
		goto af
	}
	e8 = m.G5
	if n != e8 {
		goto bB
	}
af:
	e9 = m.G26
	ax = base.B2i32(n == e9)
bC:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		w = ax
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ == 0 {
		a8 = ax
		a9 = n
		goto A
	}
	w = ax
	goto f
bz:
	if cG == 0 {
		goto d
	}
	if base.F64_gt(T, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bA
bB:
	fa = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ax = fa
	goto bC
bs:
	fm = m.G33
	if ac != fm {
		goto bD
	}
	if d == c {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G33
	if fn != fo {
		goto g
	}
	cW = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if cW != -1 {
		goto bE
	}
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto k
	}
bE:
	B = int32(uint32(cW) >> 31)
	goto e
bt:
	ff = m.G25
	if cK != ff {
		goto g
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a7) {
		goto bF
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(U, base.F64_convert_i32_s(fg*(1-a7&3))) != 0 {
		goto d
	}
	goto a
bu:
	cL = 3
	a2 = ad & cL
	cM = a1 & cL
	if !(uint32(a2) <= uint32(cM)) {
		aA = -1
		goto r
	}
	if !(uint32(cM) <= uint32(a2)) {
		aA = 1
		goto r
	}
	cN = 3
	cO = int32(uint32(ad) >> (uint(cN) % 32))
	cP = (cO - int32(uint32(a1)>>(uint(cN)%32))) * (1 - a2)
	if cP != 0 {
		aA = cP
		goto r
	}
	ae = cO
	goto bv
bF:
	if uint64(base.I64_reinterpret_f64(U)<<1) < 18437736874454810624 {
		goto bG
	}
	if base.F64_gt(U, float64(0)) == 0 {
		goto a
	}
	goto d
bG:
	cS = a7 & 3
	if base.F64_ge(U, float64(0)) == 0 {
		goto bH
	}
	if 1 < uint32(cS) {
		goto d
	}
	if base.F64_lt(U, float64(1.073741824e+09)) != 0 {
		goto a
	}
bI:
	cT = 0
	o = m.Env.PyObject_RichCompare(m, d, c, cT)
	a = m.M
	if o == cT {
		goto k
	}
	fh = m.G26
	if o == fh {
		goto ag
	}
	fi = m.G14
	if o == fi {
		goto ag
	}
	fj = m.G5
	if o != fj {
		goto bJ
	}
ag:
	fk = m.G26
	ay = base.B2i32(o == fk)
bK:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		w = ay
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV == 0 {
		a8 = ay
		a9 = o
		goto A
	}
	w = ay
	goto f
bH:
	if cS == 0 {
		goto a
	}
	if base.F64_gt(U, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bI
bJ:
	fl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ay = fl
	goto bK
bD:
	fq = m.G42
	if ac != fq {
		goto bL
	}
	if d == c {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = m.G42
	if cX != fr {
		goto bM
	}
	fs = Fn1637(m, d, c)
	a = m.M
	B = fs
	goto e
bL:
	fv = m.G38
	if ac != fv {
		goto g
	}
	if d == c {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G38
	if cY != fw {
		goto bN
	}
	fx = Fn1639(m, d, c)
	a = m.M
	B = fx
	goto e
bM:
	ft = m.G38
	if cX != ft {
		goto g
	}
	fu = Fn1638(m, d, c)
	a = m.M
	B = fu
	goto e
bN:
	fy = m.G42
	if cY != fy {
		goto g
	}
	fz = Fn1640(m, d, c)
	a = m.M
	B = fz
	goto e
bq:
	fE = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	az = fE
	goto br
bn:
	c2 = 0 - af
	goto bo
ah:
	ak = c
	al = 407
	goto j
bi:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bO
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, c5, fK)
	a = m.M
	if fL == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c6 = Fn1543(m, ba)
	a = m.M
	if c6 == 0 {
		goto ah
	}
	q = c6
	goto ac
bj:
	fP = m.Env.PyObject_GetAttr(m, q, c7)
	a = m.M
	ah = fP
	goto bk
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		aj = ah
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da == 0 {
		df = ah
		dg = q
		goto ad
	}
	aj = ah
	goto l
bm:
	fS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[21])))
	fT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if dc == 0 {
		goto bP
	}
	fU = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, x, db)
	a = m.M
	ai = fU
bQ:
	if ai != 0 {
		goto bR
	}
	aB = c
	aC = x
	aD = d
	aE = 409
	goto a5
bP:
	fV = m.Env.PyObject_GetAttr(m, x, db)
	a = m.M
	ai = fV
	goto bQ
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		aj = ai
		goto l
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		aj = ai
		goto l
	}
	df = ai
	dg = x
	goto ad
aQ:
	fZ = m.Env.PyObject_GetAttr(m, r, dk)
	a = m.M
	am = fZ
	goto aR
aS:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		f = am
		e = b
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		f = am
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = am
	e = b
	goto b
aE:
	f3 = m.Env.PyObject_GetAttr(m, s, dp)
	a = m.M
	an = f3
	goto aF
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ds {
		f = an
		e = b
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	if dt != 0 {
		f = an
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = an
	e = b
	goto b
}
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, dB, b, aG, ah, aH, dC, dD, f, v, d, ai, aI, dE, dF, dG int32
	var dH, dI, aJ, aK, aj, dJ, dK, dL, dM, aL, dN, ak, dO, C, aM, aN int32
	var dP, dQ, dR, aO, T, dS, dT, dU, g, aP, dV, al, dW, D, aQ, aR int32
	var dX, dY, dZ, aS, w, d0, d1, am, an, aT, aU, aV, aW, E, aX, aY int32
	var x, aZ, h, a0, a1, a2, a3, a4, a5, d2, d3, d4, d5, a6, a7, a8 int32
	var a9, d6, ba, d7, bb, d8, d9, bc, bd, be, bf, bg, ea, ao, eb, F int32
	var bh, bi, ec, ed, ee, bj, i, bk, ef, ap, eg, G, bl, bm, eh, ei int32
	var ej, bn, y, ek, el, aq, ar, bo, bp, bq, br, H, bs, bt, z, bu int32
	var j, bv, bw, bx, by, bz, bA, em, en, eo, ep, bB, bC, bD, bE, eq int32
	var bF, er, bG, es, et, bH, bI, bJ, bK, bL, eu, as, ev, I, bM, bN int32
	var ew, ex, ey, bO, k, bP, ez, at, eA, J, bQ, bR, eB, eC, eD, bS int32
	var A, eE, eF, au, av, bT, bU, bV, bW, K, bX, bY, B, bZ, l, b0 int32
	var b1, b2, b3, b4, b5, eG, eH, eI, eJ, b6, b7, b8, b9, eK, ca, eL int32
	var cb, eM, eN, cc, cd, ce, cf, eO, eP, q, eQ, eR, L, eS, eT, aw int32
	var ax, cg, ch, ci, cj, N, ck, cl, ay, n, cm, cn, co, cp, eU, eV int32
	var eW, eX, cq, cr, cs, ct, eY, cu, eZ, cv, e0, e1, cw, cx, cy, cz int32
	var e2, e3, r, e4, e5, O, e6, e7, az, aA, cA, cB, cC, cD, P, cE int32
	var cF, aB, o, cG, cH, cI, cJ, e8, e9, fa, fb, cK, cL, cM, cN, fc int32
	var cO, fd, cP, fe, ff, cQ, cR, cS, cT, fg, fh, s, fi, fj, Q, fk int32
	var fl, aC, aD, cU, cV, cW, cX, R, cY, cZ, aE, p, c0, c1, c2, c3 int32
	var fm, fn, fo, fp, c4, c5, c6, c7, fq, c8, fr, c9, fs, ft, da, db int32
	var dc, dd, de, df, dg, U, V, dh, di, W, X, dj, dk, t, u, dl int32
	var dm, Y, Z, dn, do, aa, ab, c, dp, e, ac, dq, dr, ad, ds, dt int32
	var ae, du, dv, af, dw, dx, ag, dy, dz, dA, S int32
	var fu, fv int64
	_, _, _ = dI, dM, dU
	aF = 0
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aG = m.G1
	fu = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fv
	if l3 == aF {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto c
	}
	if ah == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	aH = 0
	dC = m.G1
	dD = Fn4926(m, l3, l1+l2<<2, b+64, b+80, aH, ah, dC+4547)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dD < aH {
		goto ag
	}
	if f != 0 {
		goto ah
	}
	ai = b + 64
q:
	aI = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 4547
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	dG = m.G16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aI+96156, b+48)
	a = m.M
ag:
	if f == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto h
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
h:
	dA = m.G1
	Fn4659(m, dA+4520, 481, dA+1823)
	a = m.M
	S = 0
e:
	m.G0 = b + 96
	return S
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto i
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ds {
		goto j
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dt
	if dt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		S = e
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		S = e
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		S = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = e
	goto e
a:
	dp = m.G1
	Fn4659(m, dp+4520, c, dp+1823)
	a = m.M
	e = 0
	goto b
k:
	aP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[27])))
	al = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[28])))
	dW = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dV, al, dW)
	a = m.M
	if D == 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		w = D
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ + 1
	w = D
r:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d1 = m.G32
	if d0 == d1 {
		goto aj
	}
	E = g
	aX = b + 68
	aY = -2147483646
	x = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	aZ = 0
	h = Fn4655(m, E, aX, aY, aZ)
	a = m.M
	if x == aZ {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if h != 0 {
		goto al
	}
	c = 484
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 4547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 29040
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, T+106044, b+16)
	a = m.M
	goto c
am:
	aL = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27])))
	ak = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ak, dO)
	a = m.M
	if C == 0 {
		goto an
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		g = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
	g = C
	goto k
o:
	if l2 != 0 {
		goto p
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 4547
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aj+96156, b)
	a = m.M
	goto c
ah:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		ai = b + 64 | 4
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d != 0 {
		goto am
	}
	ai = b + 64 | 8
	goto q
an:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto u
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, aN, dQ)
	a = m.M
	if dR != 0 {
		goto ao
	}
	c = 484
	goto a
u:
	aO = Fn4666(m, ak)
	a = m.M
	if aO != 0 {
		g = aO
		goto k
	}
	c = 484
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
f:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c = aa
	goto a
v:
	dn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dn {
		c = Y
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = do
	if do != 0 {
		c = Y
		goto a
	}
	aa = Y
	ab = Z
	goto f
ai:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ap
	}
	dX = m.G20
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, aR, dY)
	a = m.M
	if dZ == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aS = Fn4666(m, al)
	a = m.M
	if aS != 0 {
		w = aS
		goto r
	}
aq:
	Y = 484
	Z = g
	goto v
aj:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
as:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = am
	aX = b + 64
	aY = 3
	x = an
	goto ak
al:
	d2 = m.G26
	if h == d2 {
		goto x
	}
	d3 = m.G14
	if h == d3 {
		goto x
	}
	d4 = m.G5
	if h != d4 {
		goto at
	}
x:
	d5 = m.G26
	a7 = base.B2i32(h == d5)
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if a7 == 0 {
		goto av
	}
	d6 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[30])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d7)+76))
	if bb == 0 {
		goto aw
	}
	d8 = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, d, ba, f)
	a = m.M
	bc = d8
ax:
	if 0 <= bc {
		goto ay
	}
	c = 485
	goto a
d:
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dl {
		c = t
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dm
	if dm != 0 {
		c = t
		goto a
	}
	aa = t
	ab = u
	goto f
at:
	a6 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto au
	}
	t = 484
	u = h
	goto d
av:
	bg = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[27])))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[29])))
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ea, ao, eb)
	a = m.M
	if F == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		i = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh + 1
	i = F
z:
	bk = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[27])))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[31])))
	eg = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ef, ap, eg)
	a = m.M
	if G == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		y = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bl + 1
	y = G
A:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+4))
	el = m.G32
	if ek == el {
		goto aB
	}
	H = i
	bs = b + 68
	bt = -2147483646
	z = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bu = 0
	j = Fn4655(m, H, bs, bt, bu)
	a = m.M
	if z == bu {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	if j != 0 {
		goto aD
	}
	c = 487
	goto a
aw:
	d9 = m.Env.PyObject_SetAttr(m, d, ba, f)
	a = m.M
	bc = d9
	goto ax
ay:
	bd = m.G26
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		e = bd
		goto b
	}
	bf = m.G26
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	e = bf
	goto b
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto D
	}
	ec = m.G20
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bi, ed)
	a = m.M
	if ee != 0 {
		goto aE
	}
	c = 487
	goto a
D:
	bj = Fn4666(m, ao)
	a = m.M
	if bj != 0 {
		i = bj
		goto z
	}
	c = 487
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
E:
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		c = W
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk == 0 {
		aa = W
		ab = X
		goto f
	}
	c = W
	goto a
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aF
	}
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bm, ei)
	a = m.M
	if ej == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bn = Fn4666(m, ap)
	a = m.M
	if bn != 0 {
		y = bn
		goto A
	}
aG:
	W = 487
	X = i
	goto E
aB:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo + 1
aH:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bp + 1
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	H = aq
	bs = b + 64
	bt = 3
	z = ar
	goto aC
aD:
	em = m.G26
	if j == em {
		goto G
	}
	en = m.G14
	if j == en {
		goto G
	}
	eo = m.G5
	if j != eo {
		goto aJ
	}
G:
	ep = m.G26
	bC = base.B2i32(j == ep)
aK:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bC == 0 {
		goto aL
	}
	eq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[32])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(er)+76))
	if bG == 0 {
		goto aM
	}
	es = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, d, bF, f)
	a = m.M
	bH = es
aN:
	if 0 <= bH {
		goto aO
	}
	c = 488
	goto a
aJ:
	bB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aK
	}
	t = 487
	u = j
	goto d
aL:
	bL = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[27])))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[29])))
	ev = *(*int32)(unsafe.Add(a, uint32(as)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eu, as, ev)
	a = m.M
	if I == 0 {
		goto aP
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		k = I
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bM + 1
	k = I
I:
	bP = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[27])))
	at = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[33])))
	eA = *(*int32)(unsafe.Add(a, uint32(at)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, ez, at, eA)
	a = m.M
	if J == 0 {
		goto aQ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		A = J
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ + 1
	A = J
J:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eF = m.G32
	if eE == eF {
		goto aR
	}
	K = k
	bX = b + 68
	bY = -2147483646
	B = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	bZ = 0
	l = Fn4655(m, K, bX, bY, bZ)
	a = m.M
	if B == bZ {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	if l != 0 {
		goto aT
	}
	c = 490
	goto a
aM:
	et = m.Env.PyObject_SetAttr(m, d, bF, f)
	a = m.M
	bH = et
	goto aN
aO:
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		e = bI
		goto b
	}
	bK = m.G26
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	e = bK
	goto b
aP:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto M
	}
	ew = m.G20
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bN, ex)
	a = m.M
	if ey != 0 {
		goto aU
	}
	c = 490
	goto a
M:
	bO = Fn4666(m, as)
	a = m.M
	if bO != 0 {
		k = bO
		goto I
	}
	c = 490
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		c = U
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di == 0 {
		aa = U
		ab = V
		goto f
	}
	c = U
	goto a
aQ:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aV
	}
	eB = m.G20
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bR, eC)
	a = m.M
	if eD == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bS = Fn4666(m, at)
	a = m.M
	if bS != 0 {
		A = bS
		goto J
	}
aW:
	U = 490
	V = k
	goto N
aR:
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bT + 1
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	K = au
	bX = b + 64
	bY = 3
	B = av
	goto aS
aT:
	eG = m.G26
	if l == eG {
		goto P
	}
	eH = m.G14
	if l == eH {
		goto P
	}
	eI = m.G5
	if l != eI {
		goto aZ
	}
P:
	eJ = m.G26
	b7 = base.B2i32(l == eJ)
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if b7 == 0 {
		goto a1
	}
	eK = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[34])))
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if cb == 0 {
		goto a2
	}
	eM = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, d, ca, f)
	a = m.M
	cc = eM
a3:
	if 0 <= cc {
		goto a4
	}
	c = 491
	goto a
aZ:
	b6 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto a0
	}
	t = 490
	u = l
	goto d
a1:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[29])))
	q = Fn4654(m, eP)
	a = m.M
	if q != 0 {
		goto a5
	}
	c = 493
	goto a
a2:
	eN = m.Env.PyObject_SetAttr(m, d, ca, f)
	a = m.M
	cc = eN
	goto a3
a4:
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		e = cd
		goto b
	}
	cf = m.G26
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	e = cf
	goto b
a5:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[35])))
	L = Fn4654(m, eR)
	a = m.M
	if L == 0 {
		Y = 493
		Z = q
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = m.G32
	if eS == eT {
		goto a6
	}
	N = q
	ck = b + 68
	cl = -2147483646
	ay = 0
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	n = Fn4655(m, N, ck, cl, 0)
	a = m.M
	Fn4616(m, ay)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto S
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	if n != 0 {
		goto a8
	}
	c = 493
	goto a
a6:
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cg + 1
a9:
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ch {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ch + 1
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	N = aw
	ck = b + 64
	cl = 3
	ay = ax
	goto a7
a8:
	eU = m.G26
	if n == eU {
		goto U
	}
	eV = m.G14
	if n == eV {
		goto U
	}
	eW = m.G5
	if n != eW {
		goto bb
	}
U:
	eX = m.G26
	cr = base.B2i32(n == eX)
bc:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto V
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if cr == 0 {
		goto bd
	}
	eY = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[36])))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if cv == 0 {
		goto be
	}
	e0 = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, d, cu, f)
	a = m.M
	cw = e0
bf:
	if 0 <= cw {
		goto bg
	}
	c = 494
	goto a
bb:
	cq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto bc
	}
	t = 493
	u = n
	goto d
bd:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[29])))
	r = Fn4654(m, e3)
	a = m.M
	if r != 0 {
		goto bh
	}
	c = 496
	goto a
be:
	e1 = m.Env.PyObject_SetAttr(m, d, cu, f)
	a = m.M
	cw = e1
	goto bf
bg:
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		e = cx
		goto b
	}
	cz = m.G26
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	e = cz
	goto b
bh:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[37])))
	O = Fn4654(m, e5)
	a = m.M
	if O == 0 {
		W = 496
		X = r
		goto E
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e7 = m.G32
	if e6 == e7 {
		goto bi
	}
	P = r
	cE = b + 68
	cF = -2147483646
	aB = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	o = Fn4655(m, P, cE, cF, 0)
	a = m.M
	Fn4616(m, aB)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto W
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	cI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	if o != 0 {
		goto bk
	}
	c = 496
	goto a
bi:
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cA + 1
bl:
	cB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cB + 1
bm:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	P = az
	cE = b + 64
	cF = 3
	aB = aA
	goto bj
bk:
	e8 = m.G26
	if o == e8 {
		goto Z
	}
	e9 = m.G14
	if o == e9 {
		goto Z
	}
	fa = m.G5
	if o != fa {
		goto bn
	}
Z:
	fb = m.G26
	cL = base.B2i32(o == fb)
bo:
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto aa
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if cL == 0 {
		goto bp
	}
	fc = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[38])))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if cP == 0 {
		goto bq
	}
	fe = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, f)
	a = m.M
	cQ = fe
br:
	if 0 <= cQ {
		goto bs
	}
	c = 497
	goto a
bn:
	cK = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto bo
	}
	t = 496
	u = o
	goto d
bp:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[29])))
	s = Fn4654(m, fh)
	a = m.M
	if s != 0 {
		goto bt
	}
	c = 499
	goto a
bq:
	ff = m.Env.PyObject_SetAttr(m, d, cO, f)
	a = m.M
	cQ = ff
	goto br
bs:
	cR = m.G26
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < cS {
		e = cR
		goto b
	}
	cT = m.G26
	*(*int32)(unsafe.Add(a, uint32(cT))) = cS + 1
	e = cT
	goto b
bt:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[39])))
	Q = Fn4654(m, fj)
	a = m.M
	if Q == 0 {
		U = 499
		V = s
		goto N
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fl = m.G32
	if fk == fl {
		goto bu
	}
	R = s
	cY = b + 68
	cZ = -2147483646
	aE = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	p = Fn4655(m, R, cY, cZ, 0)
	a = m.M
	Fn4616(m, aE)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	if p != 0 {
		goto bw
	}
	c = 499
	goto a
bu:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cU + 1
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cV + 1
by:
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	R = aC
	cY = b + 64
	cZ = 3
	aE = aD
	goto bv
bw:
	fm = m.G26
	if p == fm {
		goto ae
	}
	fn = m.G14
	if p == fn {
		goto ae
	}
	fo = m.G5
	if p != fo {
		goto bz
	}
ae:
	fp = m.G26
	c5 = base.B2i32(p == fp)
bA:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	if c5 == 0 {
		goto bB
	}
	fq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[40])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if c9 == 0 {
		goto bC
	}
	fs = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, d, c8, f)
	a = m.M
	da = fs
bD:
	if 0 <= da {
		goto bE
	}
	c = 500
	goto a
bz:
	c4 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bA
	}
	t = 499
	u = p
	goto d
bB:
	de = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < df {
		e = de
		goto b
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = df + 1
	e = dg
	goto b
bC:
	ft = m.Env.PyObject_SetAttr(m, d, c8, f)
	a = m.M
	da = ft
	goto bD
bE:
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		e = db
		goto b
	}
	dd = m.G26
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	e = dd
	goto b
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, cg, b, ch, c, s, t, av, u, aw, ci, cj, ck, v, ax, cl int32
	var w, ay, cm, cn, az, co, cp, cq, cr, x, aA, cs, y, aB, ct, z int32
	var aC, cu, A, aD, cv, B, aE, cw, C, aF, cx, D, aG, cy, cz, aH int32
	var cA, cB, cC, cD, aI, cE, cF, cG, cH, aJ, cI, cJ, cK, cL, aK, cM int32
	var cN, cO, cP, aL, cQ, cR, cS, cT, aM, cU, cV, cW, cX, aN, cY, cZ int32
	var c0, c1, aO, c2, c3, c4, E, aP, c5, F, aQ, c6, G, aR, c7, H int32
	var aS, c8, I, aT, c9, J, aU, da, K, aV, db, L, aW, dc, N, aX int32
	var dd, O, aY, de, P, aZ, df, dg, a0, dh, di, dj, Q, a1, dk, dl int32
	var a2, dm, dn, a3, h, a4, R, do, i, dp, dq, dr, j, a5, a6, S int32
	var a7, ds, a8, T, a9, dt, U, ba, du, dv, bb, dw, dx, dy, dz, V int32
	var bc, dA, W, bd, dB, X, be, dC, Y, bf, dD, Z, bg, dE, aa, bh int32
	var dF, ab, bi, dG, dH, bj, dI, dJ, dK, dL, bk, dM, dN, dO, dP, bl int32
	var dQ, dR, dS, dT, bm, dU, dV, dW, dX, bn, dY, dZ, d0, d1, bo, d2 int32
	var d3, d4, d5, bp, d6, d7, d8, d9, bq, ea, eb, ec, ac, br, ed, ad int32
	var bs, ee, ae, bt, ef, af, bu, eg, ag, bv, eh, ah, bw, ei, ai, bx int32
	var ej, aj, by, ek, ak, bz, el, al, bA, em, am, bB, en, eo, bC, ep int32
	var eq, er, an, bD, es, et, bE, eu, ev, bF, k, bG, l, e, ew, ex int32
	var ey, g, ez, bH, bI, bJ, eA, eB, eC, ao, n, bK, bL, bM, bN, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var bO, bP, bQ, o, ap, fa, fb, fc, bR, bS, fd, fe, d, bT, bU, aq int32
	var bV, ar, ff, f, bW, fg, fh, p, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, as, b8, b9, ca, cb, at, au, q, cc, cd, ce, cf int32
	_, _, _ = dr, ez, eC
	r = 0
	cg = m.G0
	b = cg - 352
	m.G0 = b
	base.MemoryFill(m, b+208, r, int32(136))
	ch = m.G1
	base.MemoryCopy(m, b+64, ch+796544, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == r {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86521
	ez = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bH = g + 7696
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if l2 < 1 {
		goto u
	}
	bI = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	if l2 < 1 {
		goto w
	}
	bJ = g + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, g+106044, b)
	a = m.M
c:
	ao = 0
y:
	n = *(*int32)(unsafe.Add(a, uint32(b+208+ao)))
	if n == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bM = ao + 4
	if bM != 136 {
		ao = bM
		goto y
	}
	bN = m.G1
	Fn5981(m, bN+84922, 616, bN+1665)
	a = m.M
	cf = 0
z:
	m.G0 = b + 352
	return cf
e:
	au = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+au)))
	if q == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ce = au + 4
	if ce != 136 {
		au = ce
		goto A
	}
	cf = at
	goto z
a:
	cb = m.G1
	Fn5981(m, cb+84922, 666, cb+1665)
	a = m.M
	at = 0
	goto e
B:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bP = b + 68
	bQ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[42])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
	if ap != fa {
		goto D
	}
	bR = 24
E:
	bS = *(*int32)(unsafe.Add(a, uint32(o+bR)))
	if bS == 0 {
		goto j
	}
	fd = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bP, -2147483646, 0)
	a = m.M
	d = fd
F:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		ar = aq
		goto G
	}
	bV = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	ar = bV
G:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ff = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[44])))
	if f == 0 {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
I:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[45])))
	p = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483647), f)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	b5 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		at = b5
		goto e
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	at = b7
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	ew = m.G1
	ex = m.G6
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+52746)
	a = m.M
	goto a
g:
	switch l2 + -1 {
	case 0:
		a6 = r
		goto p
	case 1:
		goto J
	default:
		goto r
	}
h:
	ci = m.G1
	cj = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, s, ci+86521)
	a = m.M
	if cj < 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ck != 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
K:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cl != 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
M:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cm != 0 {
		goto O
	}
	cn = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < az {
		goto P
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = az + 1
P:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cp
O:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cq != 0 {
		goto Q
	}
	cr = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[41])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
Q:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cs != 0 {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
S:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ct != 0 {
		goto U
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
U:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cu != 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
W:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cv != 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cw != 0 {
		goto aa
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = C
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cx != 0 {
		goto ac
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cy != 0 {
		goto ae
	}
	cz = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aH {
		goto af
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aH + 1
af:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cB
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cC != 0 {
		goto ag
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ah
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ah:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cF
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cG != 0 {
		goto ai
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto aj
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
aj:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cJ
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cK != 0 {
		goto ak
	}
	cL = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aK {
		goto al
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aK + 1
al:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cN
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cO != 0 {
		goto am
	}
	cP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aL {
		goto an
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aL + 1
an:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cR
am:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cS != 0 {
		goto ao
	}
	cT = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aM {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM + 1
ap:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cV
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cW != 0 {
		goto aq
	}
	cX = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aN {
		goto ar
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aN + 1
ar:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cZ
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if c0 != 0 {
		goto as
	}
	c1 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aO {
		goto at
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aO + 1
at:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c3
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if c4 != 0 {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c5 != 0 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c6 != 0 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c7 != 0 {
		goto aA
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
aA:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c8 != 0 {
		goto aC
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c9 != 0 {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aE:
	da = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if da != 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
aG:
	db = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if db != 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
aI:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dc != 0 {
		goto aK
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
aK:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dd != 0 {
		goto aM
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
aM:
	de = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if de != 0 {
		goto aO
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = P
aO:
	df = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if df != 0 {
		goto aQ
	}
	dg = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < a0 {
		goto aR
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = a0 + 1
aR:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = di
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dj != 0 {
		goto aS
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Q
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dk != 0 {
		goto aU
	}
	dl = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a2 {
		goto aV
	}
	dm = m.G26
	*(*int32)(unsafe.Add(a, uint32(dm))) = a2 + 1
aV:
	dn = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dn
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if a3 != 0 {
		R = a3
		goto aW
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h
	R = h
aW:
	if l2 != 0 {
		l = R
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if do != 0 {
		l = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106664
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, i+106044, b+32)
	a = m.M
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	goto i
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	ds = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a8 = ds
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S
	if a8 != 0 {
		goto a1
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a9 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dt != 0 {
		goto a3
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
a3:
	du = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if du != 0 {
		goto a5
	}
	dv = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < bb {
		goto a6
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb + 1
a6:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
a5:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dy != 0 {
		goto a7
	}
	dz = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[41])))
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bc + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V
a7:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dA != 0 {
		goto a9
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = W
a9:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dB != 0 {
		goto bb
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
bb:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dC != 0 {
		goto bd
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Y
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dD != 0 {
		goto bf
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Z
bf:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dE != 0 {
		goto bh
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aa
bh:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dF != 0 {
		goto bj
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ab
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dG != 0 {
		goto bl
	}
	dH = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bj {
		goto bm
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bj + 1
bm:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dJ
bl:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dK != 0 {
		goto bn
	}
	dL = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bk {
		goto bo
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bk + 1
bo:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dN
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dO != 0 {
		goto bp
	}
	dP = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bl {
		goto bq
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bl + 1
bq:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dR
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dS != 0 {
		goto br
	}
	dT = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bm {
		goto bs
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bm + 1
bs:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dV
br:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dW != 0 {
		goto bt
	}
	dX = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bn {
		goto bu
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bn + 1
bu:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dZ
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if d0 != 0 {
		goto bv
	}
	d1 = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bo {
		goto bw
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bo + 1
bw:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if d4 != 0 {
		goto bx
	}
	d5 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bp {
		goto by
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = bp + 1
by:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d7
bx:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d8 != 0 {
		goto bz
	}
	d9 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bq {
		goto bA
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bq + 1
bA:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eb
bz:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ec != 0 {
		goto bB
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ac
bB:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ed != 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ad
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ee != 0 {
		goto bF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ae
bF:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ef != 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = af
bH:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eg != 0 {
		goto bJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bv {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bv + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if eh != 0 {
		goto bL
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ah
bL:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ei != 0 {
		goto bN
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ai
bN:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ej != 0 {
		goto bP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aj
bP:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ek != 0 {
		goto bR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ak
bR:
	el = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if el != 0 {
		goto bT
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bA + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = al
bT:
	em = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if em != 0 {
		goto bV
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = am
bV:
	en = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if en != 0 {
		goto bX
	}
	eo = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bC {
		goto bY
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bC + 1
bY:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eq
bX:
	er = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if er != 0 {
		goto bZ
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bD + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = an
bZ:
	es = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if es != 0 {
		goto b1
	}
	et = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bE {
		goto b2
	}
	eu = m.G26
	*(*int32)(unsafe.Add(a, uint32(eu))) = bE + 1
b2:
	ev = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ev
b1:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bF != 0 {
		l = bF
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = k
	l = k
	goto b
J:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a5 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	a6 = j
	goto p
s:
	bH = g + 8377
	goto t
u:
	bI = 1
	goto v
w:
	bJ = g + 106664
	goto x
j:
	fe = m.Env.PyObject_VectorcallDict(m, o, bP, int32(-2147483646), int32(0))
	a = m.M
	d = fe
	goto F
D:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+85)))
	if fb&8 == 0 {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	bR = fc
	goto E
H:
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		b9 = as
		goto b5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8
b5:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn6070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, cg, b, ch, c, s, t, av, u, aw, ci, cj, ck, v, ax, cl int32
	var w, ay, cm, cn, az, co, cp, cq, cr, x, aA, cs, y, aB, ct, z int32
	var aC, cu, A, aD, cv, B, aE, cw, C, aF, cx, D, aG, cy, cz, aH int32
	var cA, cB, cC, cD, aI, cE, cF, cG, cH, aJ, cI, cJ, cK, cL, aK, cM int32
	var cN, cO, cP, aL, cQ, cR, cS, cT, aM, cU, cV, cW, cX, aN, cY, cZ int32
	var c0, c1, aO, c2, c3, c4, E, aP, c5, F, aQ, c6, G, aR, c7, H int32
	var aS, c8, I, aT, c9, J, aU, da, K, aV, db, L, aW, dc, N, aX int32
	var dd, O, aY, de, P, aZ, df, dg, a0, dh, di, dj, Q, a1, dk, dl int32
	var a2, dm, dn, a3, h, a4, R, do, i, dp, dq, dr, j, a5, a6, S int32
	var a7, ds, a8, T, a9, dt, U, ba, du, dv, bb, dw, dx, dy, dz, V int32
	var bc, dA, W, bd, dB, X, be, dC, Y, bf, dD, Z, bg, dE, aa, bh int32
	var dF, ab, bi, dG, dH, bj, dI, dJ, dK, dL, bk, dM, dN, dO, dP, bl int32
	var dQ, dR, dS, dT, bm, dU, dV, dW, dX, bn, dY, dZ, d0, d1, bo, d2 int32
	var d3, d4, d5, bp, d6, d7, d8, d9, bq, ea, eb, ec, ac, br, ed, ad int32
	var bs, ee, ae, bt, ef, af, bu, eg, ag, bv, eh, ah, bw, ei, ai, bx int32
	var ej, aj, by, ek, ak, bz, el, al, bA, em, am, bB, en, eo, bC, ep int32
	var eq, er, an, bD, es, et, bE, eu, ev, bF, k, bG, l, e, ew, ex int32
	var ey, g, ez, bH, bI, bJ, eA, eB, eC, ao, n, bK, bL, bM, bN, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var bO, bP, bQ, o, ap, fa, fb, fc, bR, bS, fd, fe, d, bT, bU, aq int32
	var bV, ar, ff, f, bW, fg, fh, p, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, as, b8, b9, ca, cb, at, au, q, cc, cd, ce, cf int32
	_, _, _ = dr, ez, eC
	r = 0
	cg = m.G0
	b = cg - 352
	m.G0 = b
	base.MemoryFill(m, b+208, r, int32(136))
	ch = m.G1
	base.MemoryCopy(m, b+64, ch+796544, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == r {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86521
	ez = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bH = g + 7696
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if l2 < 1 {
		goto u
	}
	bI = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	if l2 < 1 {
		goto w
	}
	bJ = g + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, g+106044, b)
	a = m.M
c:
	ao = 0
y:
	n = *(*int32)(unsafe.Add(a, uint32(b+208+ao)))
	if n == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bM = ao + 4
	if bM != 136 {
		ao = bM
		goto y
	}
	bN = m.G1
	Fn5981(m, bN+85902, 704, bN+1665)
	a = m.M
	cf = 0
z:
	m.G0 = b + 352
	return cf
e:
	au = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+au)))
	if q == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ce = au + 4
	if ce != 136 {
		au = ce
		goto A
	}
	cf = at
	goto z
a:
	cb = m.G1
	Fn5981(m, cb+85902, 754, cb+1665)
	a = m.M
	at = 0
	goto e
B:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bP = b + 68
	bQ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[42])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
	if ap != fa {
		goto D
	}
	bR = 24
E:
	bS = *(*int32)(unsafe.Add(a, uint32(o+bR)))
	if bS == 0 {
		goto j
	}
	fd = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bP, -2147483646, 0)
	a = m.M
	d = fd
F:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		ar = aq
		goto G
	}
	bV = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	ar = bV
G:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ff = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[44])))
	if f == 0 {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
I:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[45])))
	p = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483647), f)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	b5 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		at = b5
		goto e
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	at = b7
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	ew = m.G1
	ex = m.G6
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+52746)
	a = m.M
	goto a
g:
	switch l2 + -1 {
	case 0:
		a6 = r
		goto p
	case 1:
		goto J
	default:
		goto r
	}
h:
	ci = m.G1
	cj = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, s, ci+86521)
	a = m.M
	if cj < 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ck != 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
K:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cl != 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
M:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cm != 0 {
		goto O
	}
	cn = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < az {
		goto P
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = az + 1
P:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cp
O:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cq != 0 {
		goto Q
	}
	cr = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[46])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
Q:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cs != 0 {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
S:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ct != 0 {
		goto U
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
U:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cu != 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
W:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cv != 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cw != 0 {
		goto aa
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = C
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cx != 0 {
		goto ac
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cy != 0 {
		goto ae
	}
	cz = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aH {
		goto af
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aH + 1
af:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cB
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cC != 0 {
		goto ag
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ah
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ah:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cF
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cG != 0 {
		goto ai
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto aj
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
aj:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cJ
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cK != 0 {
		goto ak
	}
	cL = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aK {
		goto al
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aK + 1
al:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cN
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cO != 0 {
		goto am
	}
	cP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aL {
		goto an
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aL + 1
an:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cR
am:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cS != 0 {
		goto ao
	}
	cT = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aM {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM + 1
ap:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cV
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cW != 0 {
		goto aq
	}
	cX = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aN {
		goto ar
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aN + 1
ar:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cZ
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if c0 != 0 {
		goto as
	}
	c1 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aO {
		goto at
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aO + 1
at:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c3
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if c4 != 0 {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c5 != 0 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c6 != 0 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c7 != 0 {
		goto aA
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
aA:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c8 != 0 {
		goto aC
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c9 != 0 {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aE:
	da = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if da != 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
aG:
	db = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if db != 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
aI:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dc != 0 {
		goto aK
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
aK:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dd != 0 {
		goto aM
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
aM:
	de = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if de != 0 {
		goto aO
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = P
aO:
	df = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if df != 0 {
		goto aQ
	}
	dg = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < a0 {
		goto aR
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = a0 + 1
aR:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = di
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dj != 0 {
		goto aS
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a1 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Q
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dk != 0 {
		goto aU
	}
	dl = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a2 {
		goto aV
	}
	dm = m.G26
	*(*int32)(unsafe.Add(a, uint32(dm))) = a2 + 1
aV:
	dn = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dn
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if a3 != 0 {
		R = a3
		goto aW
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h
	R = h
aW:
	if l2 != 0 {
		l = R
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if do != 0 {
		l = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106664
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, i+106044, b+32)
	a = m.M
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	goto i
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	ds = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a8 = ds
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S
	if a8 != 0 {
		goto a1
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a9 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dt != 0 {
		goto a3
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
a3:
	du = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if du != 0 {
		goto a5
	}
	dv = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < bb {
		goto a6
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb + 1
a6:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
a5:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dy != 0 {
		goto a7
	}
	dz = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[46])))
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bc + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V
a7:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dA != 0 {
		goto a9
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = W
a9:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dB != 0 {
		goto bb
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
bb:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dC != 0 {
		goto bd
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Y
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dD != 0 {
		goto bf
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Z
bf:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dE != 0 {
		goto bh
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aa
bh:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dF != 0 {
		goto bj
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ab
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dG != 0 {
		goto bl
	}
	dH = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bj {
		goto bm
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bj + 1
bm:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dJ
bl:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dK != 0 {
		goto bn
	}
	dL = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bk {
		goto bo
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bk + 1
bo:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dN
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dO != 0 {
		goto bp
	}
	dP = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bl {
		goto bq
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bl + 1
bq:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dR
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dS != 0 {
		goto br
	}
	dT = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bm {
		goto bs
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bm + 1
bs:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dV
br:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dW != 0 {
		goto bt
	}
	dX = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bn {
		goto bu
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bn + 1
bu:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dZ
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if d0 != 0 {
		goto bv
	}
	d1 = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bo {
		goto bw
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bo + 1
bw:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if d4 != 0 {
		goto bx
	}
	d5 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bp {
		goto by
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = bp + 1
by:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d7
bx:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d8 != 0 {
		goto bz
	}
	d9 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bq {
		goto bA
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bq + 1
bA:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eb
bz:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ec != 0 {
		goto bB
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ac
bB:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ed != 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ad
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ee != 0 {
		goto bF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ae
bF:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ef != 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = af
bH:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eg != 0 {
		goto bJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bv {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bv + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if eh != 0 {
		goto bL
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ah
bL:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ei != 0 {
		goto bN
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ai
bN:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ej != 0 {
		goto bP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aj
bP:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ek != 0 {
		goto bR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ak
bR:
	el = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if el != 0 {
		goto bT
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bA + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = al
bT:
	em = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if em != 0 {
		goto bV
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = am
bV:
	en = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if en != 0 {
		goto bX
	}
	eo = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bC {
		goto bY
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bC + 1
bY:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eq
bX:
	er = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if er != 0 {
		goto bZ
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bD + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = an
bZ:
	es = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if es != 0 {
		goto b1
	}
	et = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bE {
		goto b2
	}
	eu = m.G26
	*(*int32)(unsafe.Add(a, uint32(eu))) = bE + 1
b2:
	ev = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ev
b1:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bF != 0 {
		l = bF
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = k
	l = k
	goto b
J:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a5 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	a6 = j
	goto p
s:
	bH = g + 8377
	goto t
u:
	bI = 1
	goto v
w:
	bJ = g + 106664
	goto x
j:
	fe = m.Env.PyObject_VectorcallDict(m, o, bP, int32(-2147483646), int32(0))
	a = m.M
	d = fe
	goto F
D:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+85)))
	if fb&8 == 0 {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	bR = fc
	goto E
H:
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		b9 = as
		goto b5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8
b5:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dY, b, a8, dZ, Z, a9, aA, ba, aB, bb, aC, d0, d1, aD, bc, aE int32
	var bd, aa, d2, d3, d4, aF, d5, d6, be, aG, aH, bf, d7, bg, bh, aI int32
	var D, E, d8, d9, ea, eb, bi, F, c, aJ, ec, bj, ed, bk, ee, ef int32
	var G, bl, bm, eg, eh, bn, ei, bo, ej, ek, s, el, bp, bq, t, em int32
	var br, bs, en, eo, bt, d, bu, ep, bv, bw, u, aK, bx, by, aL, eq int32
	var p, aM, er, ab, aN, bz, bA, bB, bC, bD, S, bE, bF, aO, ac, ad int32
	var bG, bH, bI, bJ, bK, bL, aP, bM, bN, ae, es, aQ, v, et, bO, aR int32
	var bP, aS, bQ, eu, w, f, g, ev, bR, ew, bS, ex, ey, H, aT, bT int32
	var bU, ez, bV, eA, aU, eB, T, bW, bX, eC, eD, eE, bY, j, eF, bZ int32
	var eG, b0, eH, eI, i, b1, b2, eJ, b3, eK, b4, eL, eM, k, eN, b5 int32
	var eO, b6, eP, eQ, q, eR, b7, eS, b8, eT, eU, x, aV, eV, eW, I int32
	var U, b9, ca, aW, aX, cb, cc, af, l, ag, y, eX, r, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, J, eY, ct int32
	var eZ, cu, e0, e1, cv, cw, cx, aY, aZ, a0, a1, a2, V, cy, cz, cA int32
	var cB, ah, ai, aj, ak, al, cC, cD, z, A, B, C, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, e2, cO, e3, cP, e4, e5, e6, cQ, e7, e8 int32
	var e9, fa, K, cR, cS, cT, cU, fb, fc, a3, cV, cW, cX, a4, a5, cY int32
	var n, L, o, am, cZ, c0, c1, c2, c3, an, c4, c5, c6, c7, c8, c9 int32
	var N, O, P, Q, fd, da, fe, ff, fg, db, fh, fi, fj, fk, h, dc int32
	var dd, de, df, fl, fm, fn, fo, fp, a6, dg, dh, fq, a7, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, ao, dr, ds, dt, du, dv, dw, dx, dy, fr int32
	var dz, fs, dA, ft, fu, ap, dB, aq, dC, dD, dE, dF, ar, dG, dH, e int32
	var as, dI, dJ, R, at, dK, dL, au, dM, dN, dO, W, av, dP, dQ, aw int32
	var dR, dS, X, ax, fv, fw, fx, ay, dT, dU, az, dV, dW, dX, Y int32
	var fy int64
	_, _ = d4, fx
	dY = m.G0
	b = dY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a8 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	fy = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fy
	if l3 == 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto J
	}
	a9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto K
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 6503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 29040
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aa+106044, b)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dV {
		goto k
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dW
	if dW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dX = m.G1
	Fn6255(m, dX+6471, 1865, dX+2714)
	a = m.M
	Y = 0
h:
	m.G0 = b + 96
	return Y
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dT {
		goto g
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dU
	if dU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 6503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 29040
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ax+106044, b+32)
	a = m.M
	goto f
as:
	X = D + 2
	goto c
at:
	X = D + 3
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	ec = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[49])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bk == aJ {
		goto au
	}
	ee = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	G = ee
av:
	if G != 0 {
		goto aw
	}
	R = 1868
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dK {
		goto l
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dL
	if dL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto m
	}
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto m
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	dO = m.G1
	Fn6255(m, dO+6471, R, dO+2714)
	a = m.M
	W = 0
ax:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		Y = W
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		Y = W
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		Y = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Y = W
	goto h
L:
	be = (2 - l2) & 3
	if be == 0 {
		aI = l2
		goto ay
	}
	aG = l2
	aH = b + 56 + l2<<2
	bf = be
az:
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if d7 == 0 {
		X = aG
		goto c
	}
	bg = aG + 1
	bh = bf + -1
	if bh != 0 {
		aG = bg
		aH = aH + 4
		bf = bh
		goto az
	}
	aI = bg
ay:
	if uint32(l2+1) < 3 {
		goto i
	}
	D = aI
	E = b + 56 + aI<<2
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d8 == 0 {
		X = D
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d9 != 0 {
		goto aB
	}
	X = D + 1
	goto c
ap:
	aF = 0
	d5 = m.G1
	d6 = Fn6687(m, l3, a9, b+64, aF, b+56, l2, Z, d5+6503, aF)
	a = m.M
	if d6 < aF {
		goto f
	}
	goto L
J:
	if l2 != 2 {
		goto ar
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto i
K:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = 0
	d0 = m.G1
	d1 = Fn6687(m, l3, a9, b+64, aC, b+56, l2, Z, d0+6503, aC)
	a = m.M
	if d1 < aC {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto L
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto K
aB:
	ea = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ea == 0 {
		goto as
	}
	eb = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if eb == 0 {
		goto at
	}
	bi = D + 4
	if bi != 2 {
		D = bi
		E = E + 16
		goto aA
	}
	goto i
au:
	ef = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	G = ef
	goto av
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eg = m.G5
	if G != eg {
		goto b
	}
	eh = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[50])))
	ei = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bo == 0 {
		goto aG
	}
	ej = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, F, bn)
	a = m.M
	s = ej
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		goto aI
	}
	R = 1869
	goto d
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		R = e
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		R = e
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dJ
	if dJ != 0 {
		R = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	R = e
	goto d
j:
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = w
	if aq == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ar = 1869
	if f == 0 {
		e = ar
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		e = ar
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		e = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = ar
	goto a
b:
	fr = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[49])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if dA == 0 {
		goto aJ
	}
	ft = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	ap = ft
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	if ap != 0 {
		W = ap
		goto ax
	}
	e = 1876
	goto a
aG:
	ek = m.Env.PyObject_GetAttr(m, F, bn)
	a = m.M
	s = ek
	goto aH
aI:
	el = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[51])))
	t = m.Env.X_PyType_Lookup(m, bp, bq)
	a = m.M
	if t == 0 {
		goto aL
	}
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(em)+136))
	if br != 0 {
		goto aM
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		d = t
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bs + 1
	d = t
N:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	ep = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[52])))
	u = m.Env.X_PyType_Lookup(m, bv, bw)
	a = m.M
	if u == bu {
		goto aN
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)+136))
	if bx != 0 {
		goto aO
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		p = u
		aM = aK
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = by + 1
	p = u
	aM = aK
O:
	er = m.G32
	if aM == er {
		goto aP
	}
	bD = 0
	S = p
	bE = b + 68
	bF = -2147483648
aQ:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ac = Fn6235(m, S, bE, bF, aO)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == aO {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if ac == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aQ = es
aR:
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if v == 0 {
		goto aS
	}
	et = m.G5
	if v != et {
		goto aT
	}
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bO != 0 {
		aQ = bO
		goto aR
	}
	aR = 0
	w = aR
	f = aR
	g = aR
aU:
	ev = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[49])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bS == 0 {
		goto aV
	}
	ex = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	H = ex
aW:
	if H != 0 {
		goto aX
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	n = aT
	L = 1870
	o = aT
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am == 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto s
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	if o == c1 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	if n == c6 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	c9 = m.G1
	Fn6255(m, c9+6471, L, c9+2714)
	a = m.M
	Fn6697(m, ae, b+92, b+88, b+84)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if Q == 0 {
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fd)+64))
	if da != 0 {
		goto aY
	}
	fe = m.Env.PyObject_Call(m, d, Q, int32(0))
	a = m.M
	h = fe
S:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto T
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto U
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	if h == 0 {
		goto j
	}
	fl = m.G26
	if h == fl {
		goto V
	}
	fm = m.G14
	if h == fm {
		goto V
	}
	fn = m.G5
	if h != fn {
		goto aZ
	}
V:
	fo = m.G26
	a6 = base.B2i32(h == fo)
a0:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if a6 < 0 {
		goto j
	}
	if a6 != 0 {
		goto a1
	}
	fq = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6286(m, fq, N, O, P)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
aM:
	bt = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, t, s, bp)
	a = m.M
	if bt != 0 {
		d = bt
		goto N
	}
	e = 1869
	goto a
aL:
	en = m.G4
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetObject(m, eo, bq)
	a = m.M
	e = 1869
	goto a
X:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto b
w:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	n = a4
	L = a5
	o = cY
	goto e
Y:
	a4 = 0
	a5 = cX
	goto w
Z:
	cX = 1871
	goto Y
r:
	a3 = 1869
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		e = a3
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		e = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = a3
	goto a
aN:
	fb = m.G4
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	m.Env.PyErr_SetObject(m, fc, bw)
	a = m.M
	goto r
aO:
	aL = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, u, s, bv)
	a = m.M
	if aL == 0 {
		goto r
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	p = aL
	aM = eq
	goto O
aP:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz + 1
a2:
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA + 1
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto aa
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	bD = ab
	S = aN
	bE = b + 64
	bF = 1
	goto aQ
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bP + 1
a4:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ + 1
a5:
	eu = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	f = eu
	g = aS
	goto aU
aV:
	ey = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	H = ey
	goto aW
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto ab
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ez = m.G5
	if H != ez {
		goto ac
	}
	bV = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[53])))
	aU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[54])))
	eB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aU, eB)
	a = m.M
	if T == 0 {
		goto a6
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		j = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
	j = T
ad:
	eF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[55])))
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b0 == 0 {
		goto a7
	}
	eH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	i = eH
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	if i != 0 {
		goto a9
	}
	a4 = j
	a5 = 1871
	goto w
ac:
	if g == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if w == 0 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	e2 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[56])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(e3)+64))
	if cP != 0 {
		goto ba
	}
	e4 = m.Env.PyObject_Call(m, d, cO, int32(0))
	a = m.M
	K = e4
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if K != 0 {
		goto bb
	}
	e = 1869
	goto a
a6:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto bc
	}
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bX, eD)
	a = m.M
	if eE == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	bY = Fn6258(m, aU)
	a = m.M
	if bY == 0 {
		goto Z
	}
	j = bY
	goto ad
a7:
	eI = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	i = eI
	goto a8
a9:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto ag
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	eJ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[57])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b4 == 0 {
		goto bd
	}
	eL = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	k = eL
be:
	if k != 0 {
		goto bf
	}
	cX = 1872
	goto Y
bd:
	eM = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	k = eM
	goto be
bf:
	eN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[58])))
	eO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b6 == 0 {
		goto bg
	}
	eP = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, F, b5)
	a = m.M
	q = eP
bh:
	if q != 0 {
		goto bi
	}
	a4 = k
	a5 = 1873
	goto w
bg:
	eQ = m.Env.PyObject_GetAttr(m, F, b5)
	a = m.M
	q = eQ
	goto bh
bi:
	eR = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[59])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b8 == 0 {
		goto bj
	}
	eT = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	x = eT
bk:
	if x != 0 {
		goto bl
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	ah = aV
	ai = k
	aj = 1874
	ak = q
	al = aV
bm:
	cC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cC {
		z = ah
		A = ai
		B = aj
		C = al
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cD
	if cD != 0 {
		z = ah
		A = ai
		B = aj
		C = al
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = ah
	A = ai
	B = aj
	C = al
A:
	if z == 0 {
		n = A
		L = B
		o = C
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cE {
		n = A
		L = B
		o = C
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cF
	if cF != 0 {
		n = A
		L = B
		o = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
	L = B
	o = C
	goto e
bj:
	eU = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	x = eU
	goto bk
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ac
bl:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eW = m.G32
	if eV == eW {
		goto bo
	}
	af = b + 64 | 4
	l = 0
	ag = -2147483648
	y = i
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	eX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	if r == 0 {
		aZ = x
		a0 = k
		a1 = q
		a2 = l
		V = 0
		goto bp
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cd + 1
bq:
	ce = m.Env.PyObject_Vectorcall(m, y, af, ag, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	if l == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto aj
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto ak
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto al
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cq {
		goto am
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	if cr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ce == cs {
		cx = cp
		goto br
	}
	eY = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[49])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if cu == 0 {
		goto bs
	}
	e0 = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, c, ct, J)
	a = m.M
	cv = e0
bt:
	cw = 0
	if cw <= cv {
		goto bn
	}
	cx = cw
br:
	aY = 0
	aZ = cx
	a0 = aY
	a1 = aY
	a2 = aY
	V = J
bp:
	if V == 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	cB = 1871
	if a1 == cA {
		z = aZ
		A = a0
		B = cB
		C = a2
		goto A
	}
	ah = aZ
	ai = a0
	aj = cB
	ak = a1
	al = a2
	goto bm
bo:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9 + 1
bu:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ca + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	aW = 1
	aX = b + 64
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		af = aX
		l = U
		ag = aW
		y = I
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		af = aX
		l = U
		ag = aW
		y = I
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	af = aX
	l = U
	ag = aW
	y = I
	goto B
bs:
	e1 = m.Env.PyObject_SetAttr(m, c, ct, J)
	a = m.M
	cv = e1
	goto bt
ba:
	e5 = m.G1
	e6 = m.Env.Py_EnterRecursiveCall(m, e5+14034)
	a = m.M
	if e6 != 0 {
		goto an
	}
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cQ != 0 {
		K = cQ
		goto ae
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 != 0 {
		goto an
	}
	e8 = m.G1
	e9 = m.G24
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	m.Env.PyErr_SetString(m, fa, e8+52899)
	a = m.M
an:
	K = 0
	goto ae
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto b
	}
	dy = K
	goto X
aY:
	ff = m.G1
	fg = m.Env.Py_EnterRecursiveCall(m, ff+14034)
	a = m.M
	if fg != 0 {
		goto ao
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		h = db
		goto S
	}
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh != 0 {
		goto ao
	}
	fi = m.G1
	fj = m.G24
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, fk, fi+52899)
	a = m.M
ao:
	h = 0
	goto S
aZ:
	fp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	a6 = fp
	goto a0
a1:
	if N == 0 {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dk
	if O == dk {
		goto F
	}
	dl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	if P == dn {
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto G
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = w
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dr
	if ao == dr {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if f == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dw {
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto b
	}
	dy = f
	goto X
aJ:
	fu = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	ap = fu
	goto aK
}
func Fn7436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d3, b, E, d4, ax, ay, a7, az, a8, aA, a9, aB, ba, aC, bb, aD int32
	var bc, aE, bd, aF, be, d5, d6, bf, d7, bg, d8, bh, F, bi, d9, bj int32
	var ea, bk, G, bl, eb, bm, ec, bn, H, bo, ed, bp, ee, bq, I, br int32
	var ef, bs, eg, bt, J, eh, aG, ei, aH, ej, aI, bu, aJ, bv, aK, bw int32
	var aL, bx, aM, by, aN, bz, aO, bA, aP, bB, bC, ek, bD, el, bE, aQ int32
	var bF, em, bG, en, bH, aR, bI, eo, bJ, ep, bK, aS, bL, eq, bM, er int32
	var bN, aT, bO, es, bP, et, bQ, K, eu, bR, bS, ev, ew, ex, c, u int32
	var v, w, x, ey, ez, eA, bT, eB, eC, eD, eE, bU, bV, aa, bW, bX int32
	var y, bY, eF, aU, eG, L, bZ, b0, eH, eI, eJ, b1, d, b2, eK, aV int32
	var eL, N, b3, b4, eM, eN, eO, b5, e, b6, eP, aW, eQ, O, b7, b8 int32
	var eR, eS, eT, b9, h, P, f, ca, eU, eV, eW, cb, eX, eY, eZ, cc int32
	var e0, e1, e2, cd, e3, e4, e5, e6, e7, aX, aY, ce, cf, cg, ch, ci int32
	var Q, z, cj, i, ck, cl, cm, cn, co, cp, cq, cr, aZ, e8, e9, R int32
	var p, cs, ct, cu, cv, fa, cw, a0, fb, cx, cy, cz, cA, q, S, cB int32
	var cC, T, cD, A, cE, cF, cG, cH, cI, cJ, cK, cL, r, fc, fd, fe int32
	var cM, cN, cO, ab, a1, ff, fg, fh, cP, cQ, fi, fj, g, cR, cS, cT int32
	var fk, s, cU, fl, fm, ac, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, a2, c6, c7, c8, c9, U, V, W, X, da, db, dc, dd, de, df int32
	var j, k, l, n, o, t, B, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, a3, C, D, dr, ds, ad, a4, a5, dt, ae, Y, du, dv, af int32
	var dw, dx, ag, dy, dz, ah, dA, dB, ai, dC, dD, aj, dE, dF, ak, dG int32
	var dH, al, dI, dJ, am, dK, dL, a6, an, fn, fo, fp, ao, dM, dN, ap int32
	var dO, dP, aq, dQ, dR, ar, dS, dT, as, dU, dV, at, dW, dX, au, dY int32
	var dZ, av, d0, d1, d2, Z int32
	var aw, fq, fr, fs, ft int64
	_, _, _ = eu, ex, fp
	d3 = m.G0
	b = d3 - 144
	m.G0 = b
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	E = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
	fq = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	if l3 == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto f
	}
	if ax == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	case 8:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 29040
	eu = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto av
	}
	bR = K + 7696
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	if l2 < 3 {
		goto ax
	}
	bS = 8
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, K+106044, b)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap == 0 {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto g
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dP
	if dP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto h
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar == 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as == 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dV
	if dV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at == 0 {
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if au == 0 {
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dY {
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dZ
	if dZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if av == 0 {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d0 {
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d1
	if d1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	d2 = m.G1
	Fn7312(m, d2+83885, 553, d2+3488)
	a = m.M
	Z = 0
e:
	m.G0 = b + 144
	return Z
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao == 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dM {
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	if dN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 29040
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, an+106044, b+32)
	a = m.M
	goto f
a:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
az:
	eB = m.G26
	if c == eB {
		goto P
	}
	eC = m.G14
	if c == eC {
		goto P
	}
	eD = m.G5
	if c != eD {
		goto aA
	}
P:
	eE = m.G26
	bV = base.B2i32(c == eE)
aB:
	if bV == 0 {
		goto aC
	}
	y = c
o:
	bY = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[66])))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[67])))
	eG = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aU, eG)
	a = m.M
	if L == 0 {
		goto aD
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		d = L
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ + 1
	d = L
Q:
	b2 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[66])))
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[68])))
	eL = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aV, eL)
	a = m.M
	if N == 0 {
		goto aE
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		e = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b3 + 1
	e = N
R:
	b6 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[66])))
	aW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[69])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eP, aW, eQ)
	a = m.M
	if O == 0 {
		goto aF
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		h = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b7 + 1
	h = O
S:
	P = 628
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aG
	}
	da = h
	db = 0
	dc = e
	dd = d
	de = P
aH:
	df = 0
	j = df
	k = da
	l = db
	n = dc
	o = dd
	t = df
	B = de
b:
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
	if l == 0 {
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto p
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto r
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dn
	if dn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		goto s
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	dq = m.G1
	Fn7312(m, dq+83885, B, dq+3488)
	a = m.M
	a3 = 0
	if t == a3 {
		ad = a3
		goto t
	}
	C = a3
	D = t
u:
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		ad = C
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		ad = C
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ad = C
t:
	ae = y
	Y = ad
aI:
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto U
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == 0 {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dD
	if dD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aj == 0 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dG {
		goto A
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	if dH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if al == 0 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto B
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if am == 0 {
		Z = Y
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		Z = Y
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		Z = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Z = Y
	goto e
G:
	switch l2 + -3 {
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
		goto aJ
	default:
		goto au
	}
H:
	d5 = m.G1
	d6 = Fn7418(m, l3, l1+l2<<2, b+64, b+112, l2, ax, d5+86521)
	a = m.M
	if d6 < 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bf != 0 {
		F = bf
		goto aK
	}
	d7 = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bg {
		goto aL
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bg + 1
aL:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	F = bh
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi != 0 {
		G = bi
		goto aM
	}
	d9 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bj {
		goto aN
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bj + 1
aN:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	G = bk
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bl != 0 {
		H = bl
		goto aO
	}
	eb = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bm {
		goto aP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bm + 1
aP:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	H = bn
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bo != 0 {
		I = bo
		goto aQ
	}
	ed = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bp {
		goto aR
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bp + 1
aR:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	I = bq
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if br != 0 {
		J = br
		goto aS
	}
	ef = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bs {
		goto aT
	}
	eg = m.G26
	*(*int32)(unsafe.Add(a, uint32(eg))) = bs + 1
aT:
	bt = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	J = bt
aS:
	if 2 < uint32(l2) {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if eh != 0 {
		goto aU
	}
	a6 = l2
	goto n
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	goto H
J:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	goto I
K:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	goto J
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	goto K
M:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	goto L
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	goto M
O:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	goto N
at:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	goto O
aU:
	aG = l2 + 1
	if aG == 3 {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b+112+aG<<2)))
	if ei == 0 {
		a6 = aG
		goto n
	}
	aH = l2 + 2
	if aH == 3 {
		c = H
		u = F
		v = G
		w = I
		x = J
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b+112+aH<<2)))
	if ej == 0 {
		a6 = aH
		goto n
	}
	c = H
	u = F
	v = G
	w = I
	x = J
	goto a
V:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bz + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bA + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	bC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bC != 0 {
		aQ = bC
		goto a6
	}
	ek = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bD {
		goto a7
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bD + 1
a7:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	aQ = bE
a6:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF != 0 {
		aR = bF
		goto a8
	}
	em = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bG {
		goto a9
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bG + 1
a9:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bH
	aR = bH
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bI != 0 {
		aS = bI
		goto ba
	}
	eo = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bJ {
		goto bb
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bJ + 1
bb:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	aS = bK
ba:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bL != 0 {
		aT = bL
		goto bc
	}
	eq = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bM {
		goto bd
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = bM + 1
bd:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	aT = bN
bc:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO != 0 {
		c = aS
		u = aQ
		v = aR
		w = aT
		x = bO
		goto a
	}
	es = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < bP {
		goto be
	}
	et = m.G26
	*(*int32)(unsafe.Add(a, uint32(et))) = bP + 1
be:
	bQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	c = aS
	u = aQ
	v = aR
	w = aT
	x = bQ
	goto a
W:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = by + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	goto V
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bx + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	goto W
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bw + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	goto X
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bv + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	goto Y
aJ:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	goto Z
av:
	bR = K + 8377
	goto aw
ax:
	bS = 3
	goto ay
C:
	dt = m.G1
	Fn7312(m, dt+83885, a5, dt+3488)
	a = m.M
	ae = a4
	Y = 0
	goto aI
aA:
	bU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aB
	}
	a4 = c
	a5 = 622
	goto C
aC:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		a4 = c
		a5 = 623
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		y = aa
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		y = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = aa
	goto o
D:
	a4 = y
	a5 = 624
	goto C
aD:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto bk
	}
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, b0, eI)
	a = m.M
	if eJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	b1 = Fn7319(m, aU)
	a = m.M
	if b1 == 0 {
		goto D
	}
	d = b1
	goto Q
c:
	da = 0
	db = U
	dc = V
	dd = W
	de = X
	goto aH
aa:
	c9 = 0
	U = c9
	V = c9
	W = d
	X = 625
	goto c
aE:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bl
	}
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, b4, eN)
	a = m.M
	if eO == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	b5 = Fn7319(m, aV)
	a = m.M
	if b5 == 0 {
		goto aa
	}
	e = b5
	goto R
ab:
	U = 0
	V = c7
	W = d
	X = c8
	goto c
ac:
	c7 = e
	c8 = 626
	goto ab
aF:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto bm
	}
	eR = m.G20
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, b8, eS)
	a = m.M
	if eT == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	b9 = Fn7319(m, aW)
	a = m.M
	if b9 == 0 {
		goto ac
	}
	h = b9
	goto S
aG:
	ca = 0
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[70])))
	eW = m.Env.PyDict_SetItem(m, f, eV, ez)
	a = m.M
	if !(ca <= eW) {
		j = f
		k = h
		l = ca
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cb = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[71])))
	eZ = m.Env.PyDict_SetItem(m, f, eY, ey)
	a = m.M
	if !(cb <= eZ) {
		j = f
		k = h
		l = cb
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cc = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[72])))
	e2 = m.Env.PyDict_SetItem(m, f, e1, u)
	a = m.M
	if !(cc <= e2) {
		j = f
		k = h
		l = cc
		n = e
		o = d
		t = 0
		B = P
		goto b
	}
	cd = 0
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[73])))
	e5 = m.Env.PyDict_SetItem(m, f, e4, y)
	a = m.M
	if !(cd <= e5) {
		j = f
		k = h
		l = 0
		n = e
		o = d
		t = cd
		B = P
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G32
	if e6 == e7 {
		goto bn
	}
	ci = b + 68
	Q = e
	z = 0
	cj = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	i = Fn7310(m, Q, ci, cj)
	a = m.M
	if z == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto E
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cq {
		goto af
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cr
	if cr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	aZ = 0
	if i != 0 {
		goto bp
	}
	c7 = aZ
	c8 = 625
	goto ab
bn:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ce {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ce + 1
bq:
	cf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cf {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cf + 1
br:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	ci = b + 64
	Q = aX
	z = aY
	cj = 3
	goto bo
bp:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e9 = m.G32
	if e8 != e9 {
		goto bs
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cs {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cs + 1
bt:
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ct {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ct + 1
bu:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	fa = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[74])))
	if cw == 0 {
		goto bv
	}
	q = cw
	S = R
	cB = b + 64
	cC = 1
	T = p
bw:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cD + 1
bx:
	A = m.Env.PyObject_Vectorcall(m, S, cB, cC, q)
	a = m.M
	if T == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	if A == 0 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto by
	}
	fc = m.G1
	fd = m.G6
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetString(m, fe, fc+52746)
	a = m.M
al:
	c6 = m.G1
	Fn7312(m, c6+83885, 635, c6+3488)
	a = m.M
	C = 0
	D = A
	goto u
bv:
	cy = 624
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto am
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	U = i
	V = aZ
	W = R
	X = cy
	goto c
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fb = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[74])))
	if cx != a0 {
		q = cx
		S = d
		cB = b + 68
		cC = -2147483648
		T = a0
		goto bw
	}
	U = i
	V = 0
	W = d
	X = 624
	goto c
am:
	U = i
	V = aZ
	W = R
	X = cy
	goto c
by:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cN = b + 68
	cO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[75])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[76])))
	if a1 != ff {
		goto bA
	}
	cP = 24
bB:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab+cP)))
	if cQ == 0 {
		goto an
	}
	fi = m.T0[cQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, cN, -2147483646, 0)
	a = m.M
	g = fi
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if g == 0 {
		goto al
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cT + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	fk = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[77])))
	if s == 0 {
		goto bE
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
bF:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[78])))
	ac = m.Env.PyObject_VectorcallMethod(m, fm, b+64, int32(-2147483647), s)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto aq
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto ar
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if ac == 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto as
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	c3 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		C = c3
		D = A
		goto u
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	C = c5
	D = A
	goto u
an:
	fj = m.Env.PyObject_VectorcallDict(m, ab, cN, int32(-2147483646), int32(0))
	a = m.M
	g = fj
	goto bC
bA:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+85)))
	if fg&8 == 0 {
		goto an
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	cP = fh
	goto bB
bE:
	a2 = 0
	j = a2
	k = a2
	l = a2
	n = g
	o = g
	t = A
	B = 635
	goto b
}
func Fn7994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, dt, b, du, aj, ak, aE, dv, dw, x, ad, dx, dy, dz, ae, aF int32
	var I, dA, aG, dB, aH, dC, af, dD, dE, dF, aI, aJ, dG, c, aK, dH int32
	var dI, aL, dJ, dK, dL, h, dM, dN, dO, dP, aM, aN, aO, aP, aQ, aR int32
	var dQ, dR, aS, dS, dT, dU, z, aT, aU, dV, dW, aV, dX, al, dY, J int32
	var aW, aX, dZ, d0, d1, aY, e, aZ, d2, am, d3, K, a0, a1, d4, d5 int32
	var d6, a2, q, d7, a3, d8, a4, d9, ea, r, a5, a6, eb, ec, an, ao int32
	var a7, a8, a9, ba, L, A, bb, bc, bd, N, be, bf, bg, bh, ed, ee int32
	var ap, aq, bi, bj, bk, bl, B, bm, O, bn, l, bo, bp, bq, br, bs int32
	var bt, ef, eg, eh, ei, bu, bv, bw, bx, ej, by, ek, el, bz, em, en int32
	var eo, i, ep, eq, er, es, bA, bB, bC, bD, bE, et, eu, bF, ev, ew int32
	var ex, C, bG, bH, ey, ez, bI, eA, ar, eB, P, bJ, bK, eC, eD, eE int32
	var bL, f, bM, eF, as, eG, Q, bN, bO, eH, eI, eJ, bP, s, eK, bQ int32
	var eL, bR, eM, eN, t, bS, bT, eO, eP, at, au, bU, bV, bW, bX, R int32
	var D, bY, bZ, b0, S, b1, b2, b3, b4, eQ, eR, av, aw, b5, b6, b7 int32
	var b8, E, b9, T, ca, n, cb, cc, cd, ce, cf, cg, eS, eT, eU, eV int32
	var ch, ci, cj, ck, eW, cl, eX, eY, cm, eZ, e0, e1, j, e2, e3, e4 int32
	var e5, cn, co, cp, cq, cr, e6, e7, cs, e8, e9, fa, F, ct, cu, fb int32
	var fc, cv, fd, ax, fe, U, cw, cx, ff, fg, fh, cy, g, cz, fi, ay int32
	var fj, V, cA, cB, fk, fl, fm, cC, u, fn, fo, az, aA, cD, cE, cF int32
	var cG, W, G, cH, cI, cJ, X, cK, cL, cM, cN, fp, fq, aB, aC, cO int32
	var cP, cQ, cR, H, Y, cS, cT, o, cU, cV, cW, cX, cY, cZ, fr, fs int32
	var ft, fu, c0, v, w, c1, c2, c3, c4, c5, c6, c7, c8, fv, fw, p int32
	var c9, Z, da, db, dc, dd, de, df, aa, dg, dh, di, dj, dk, dl, ag int32
	var ah, k, dm, d, dn, ab, do, dp, y, ai, dq, dr, ds, ac int32
	var fx int64
	_, _ = dz, dF
	aD = 0
	dt = m.G0
	b = dt - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	du = m.G1
	fx = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fx
	if l3 == aD {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 77413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 106664
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, af+106044, b)
	a = m.M
d:
	ds = m.G1
	Fn7830(m, ds+77373, 187, ds+2662)
	a = m.M
	ac = 0
f:
	m.G0 = b + 64
	return ac
u:
	if c == 0 {
		goto aw
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = m.G9
	dI = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[81])))
	if aK == dH {
		goto ax
	}
	dJ = m.G10
	if aK != dJ {
		goto ay
	}
ax:
	dK = Fn7973(m, c, aL)
	a = m.M
	h = dK
az:
	if h != 0 {
		goto aA
	}
	d = 191
a:
	dn = m.G1
	Fn7830(m, dn+77373, d, dn+2662)
	a = m.M
aB:
	ab = 0
v:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		y = ab
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		y = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = ab
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == 0 {
		ac = y
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dq {
		ac = y
		goto f
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dr
	if dr != 0 {
		ac = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ac = y
	goto f
aC:
	dG = m.Env.PyObject_GetAttr(m, I, aG)
	a = m.M
	c = dG
	goto u
aD:
	if x == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
i:
	dA = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[80])))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if aH == 0 {
		goto aC
	}
	dC = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, I, aG)
	a = m.M
	c = dC
	goto u
s:
	if l2 != 1 {
		goto av
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	I = ae
	goto i
t:
	dv = m.G1
	dw = Fn7962(m, l3, l1+l2<<2, b+56, b+52, l2, aj, dv+77413)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dw < 0 {
		goto aD
	}
	if l2 != 0 {
		I = x
		goto i
	}
	if x != 0 {
		I = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 77413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 106664
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, ad+106044, b+32)
	a = m.M
	goto d
au:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	goto t
b:
	dm = m.G1
	Fn7830(m, dm+77373, k, dm+2662)
	a = m.M
	goto aB
g:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	k = ag
	goto b
w:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	di = 194
	if aa == 0 {
		k = di
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dj {
		k = di
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dk
	dl = 194
	if dk != 0 {
		k = dl
		goto b
	}
	ag = dl
	ah = aa
	goto g
j:
	aa = 0
	goto w
y:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	dc = 201
	if Z == 0 {
		k = dc
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dd {
		k = dc
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = de
	df = 201
	if de == 0 {
		ag = df
		ah = Z
		goto g
	}
	k = df
	goto b
k:
	Z = 0
	goto y
c:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		ab = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c9 + 1
	ab = p
	goto v
A:
	fw = m.G14
	p = fw
	goto c
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	fv = m.G26
	if c6 == 0 {
		p = fv
		goto c
	}
	goto A
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		k = 208
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	c5 = 208
	if c4 != 0 {
		k = c5
		goto b
	}
	ag = c5
	ah = g
	goto g
e:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		k = v
		goto b
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 == 0 {
		ag = v
		ah = w
		goto g
	}
	k = v
	goto b
D:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aO == 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G9
	dR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[82])))
	if aR == dQ {
		goto aG
	}
	dS = m.G10
	if aR != dS {
		goto aH
	}
aG:
	dT = Fn7973(m, c, aS)
	a = m.M
	z = dT
aI:
	if z != 0 {
		goto aJ
	}
	d = 193
	goto a
aw:
	aN = m.G1
	Fn7830(m, aN+77373, 188, aN+2662)
	a = m.M
	y = 0
	goto h
ay:
	dL = m.Env.PyObject_GetItem(m, c, aL)
	a = m.M
	h = dL
	goto az
aA:
	dM = m.G26
	if h == dM {
		goto G
	}
	dN = m.G14
	if h == dN {
		goto G
	}
	dO = m.G5
	if h != dO {
		goto aK
	}
G:
	dP = m.G26
	aO = base.B2i32(h == dP)
	goto D
aK:
	aM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto D
	}
	v = 191
	w = h
	goto e
F:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G9
	el = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[83])))
	if by == ek {
		goto aL
	}
	em = m.G10
	if by != em {
		goto aM
	}
aL:
	en = Fn7973(m, c, bz)
	a = m.M
	i = en
aN:
	if i != 0 {
		goto aO
	}
	d = 198
	goto a
aH:
	dU = m.Env.PyObject_GetItem(m, c, aS)
	a = m.M
	z = dU
	goto aI
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	dV = m.G5
	dW = m.G26
	if z != dV {
		p = dW
		goto c
	}
	aV = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[84])))
	al = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[85])))
	dY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dX, al, dY)
	a = m.M
	if J == 0 {
		goto aP
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		e = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aW + 1
	e = J
I:
	aZ = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[84])))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[86])))
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d2, am, d3)
	a = m.M
	if K == 0 {
		goto aQ
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		q = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	q = K
J:
	d7 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[87])))
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if a4 == 0 {
		goto aR
	}
	d9 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, q, a3)
	a = m.M
	r = d9
aS:
	if r == 0 {
		aa = q
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ec = m.G32
	if eb == ec {
		goto aT
	}
	L = r
	A = 0
	bb = b + 60
	bc = -2147483648
aU:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	N = Fn7829(m, L, bb, bc)
	a = m.M
	if A == bd {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if N == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = m.G32
	if ed == ee {
		goto aV
	}
	B = 0
	bm = b + 60
	O = e
	bn = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	l = Fn7829(m, O, bm, bn)
	a = m.M
	if B == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	if l != 0 {
		goto aX
	}
	d = 194
	goto a
aP:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto O
	}
	dZ = m.G20
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, aX, d0)
	a = m.M
	if d1 != 0 {
		goto aY
	}
	d = 194
	goto a
O:
	aY = Fn7833(m, al)
	a = m.M
	if aY != 0 {
		e = aY
		goto I
	}
	d = 194
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aQ:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aZ
	}
	d4 = m.G20
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, a1, d5)
	a = m.M
	if d6 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a2 = Fn7833(m, am)
	a = m.M
	if a2 == 0 {
		goto j
	}
	q = a2
	goto J
aR:
	ea = m.Env.PyObject_GetAttr(m, q, a3)
	a = m.M
	r = ea
	goto aS
aT:
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
a0:
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto P
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	L = an
	A = ao
	bb = b + 56
	bc = 1
	goto aU
aV:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bi {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bi + 1
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj + 1
a3:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto Q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	B = aq
	bm = b + 56
	O = ap
	bn = 2
	goto aW
aX:
	ef = m.G26
	if l == ef {
		goto R
	}
	eg = m.G14
	if l == eg {
		goto R
	}
	eh = m.G5
	if l != eh {
		goto a4
	}
R:
	ei = m.G26
	bv = base.B2i32(l == ei)
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	ej = m.G26
	if bv == 0 {
		p = ej
		goto c
	}
	goto F
a4:
	bu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto a5
	}
	v = 194
	w = l
	goto e
aM:
	eo = m.Env.PyObject_GetItem(m, c, bz)
	a = m.M
	i = eo
	goto aN
aO:
	ep = m.G26
	if i == ep {
		goto T
	}
	eq = m.G14
	if i == eq {
		goto T
	}
	er = m.G5
	if i != er {
		goto a6
	}
T:
	es = m.G26
	bB = base.B2i32(i == es)
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	if bB == 0 {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G9
	eu = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[88])))
	if bE == et {
		goto a8
	}
	ev = m.G10
	if bE != ev {
		goto a9
	}
a8:
	ew = Fn7973(m, c, bF)
	a = m.M
	C = ew
ba:
	if C != 0 {
		goto bb
	}
	d = 200
	goto a
a6:
	bA = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto a7
	}
	v = 198
	w = i
	goto e
V:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G9
	eY = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[89])))
	if cl == eX {
		goto bc
	}
	eZ = m.G10
	if cl != eZ {
		goto bd
	}
bc:
	e0 = Fn7973(m, c, cm)
	a = m.M
	j = e0
be:
	if j != 0 {
		goto bf
	}
	d = 205
	goto a
a9:
	ex = m.Env.PyObject_GetItem(m, c, bF)
	a = m.M
	C = ex
	goto ba
bb:
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto W
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	ey = m.G5
	ez = m.G26
	if C != ey {
		p = ez
		goto c
	}
	bI = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[84])))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[85])))
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eA, ar, eB)
	a = m.M
	if P == 0 {
		goto bg
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		f = P
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	f = P
X:
	bM = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[84])))
	as = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	eG = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eF, as, eG)
	a = m.M
	if Q == 0 {
		goto bh
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		s = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN + 1
	s = Q
Y:
	eK = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[90])))
	eL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bR == 0 {
		goto bi
	}
	eM = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, s, bQ)
	a = m.M
	t = eM
bj:
	if t == 0 {
		Z = s
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	eO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eP = m.G32
	if eO == eP {
		goto bk
	}
	R = t
	D = 0
	bY = b + 60
	bZ = -2147483648
bl:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	S = Fn7829(m, R, bY, bZ)
	a = m.M
	if D == b0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if S == 0 {
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eR = m.G32
	if eQ == eR {
		goto bm
	}
	E = 0
	b9 = b + 60
	T = f
	ca = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	n = Fn7829(m, T, b9, ca)
	a = m.M
	if E == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	if n != 0 {
		goto bo
	}
	d = 201
	goto a
bg:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto ad
	}
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bK, eD)
	a = m.M
	if eE != 0 {
		goto bp
	}
	d = 201
	goto a
ad:
	bL = Fn7833(m, ar)
	a = m.M
	if bL != 0 {
		f = bL
		goto X
	}
	d = 201
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bh:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto bq
	}
	eH = m.G20
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bO, eI)
	a = m.M
	if eJ == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	bP = Fn7833(m, as)
	a = m.M
	if bP == 0 {
		goto k
	}
	s = bP
	goto Y
bi:
	eN = m.Env.PyObject_GetAttr(m, s, bQ)
	a = m.M
	t = eN
	goto bj
bk:
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
br:
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bV {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bV + 1
bs:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto ae
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	R = at
	D = au
	bY = b + 56
	bZ = 1
	goto bl
bm:
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b5 + 1
bt:
	b6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b6 + 1
bu:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto af
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	E = aw
	b9 = b + 56
	T = av
	ca = 2
	goto bn
bo:
	eS = m.G26
	if n == eS {
		goto ag
	}
	eT = m.G14
	if n == eT {
		goto ag
	}
	eU = m.G5
	if n != eU {
		goto bv
	}
ag:
	eV = m.G26
	ci = base.B2i32(n == eV)
bw:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ah
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	eW = m.G26
	if ci == 0 {
		p = eW
		goto c
	}
	goto V
bv:
	ch = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= ch {
		ci = ch
		goto bw
	}
	v = 201
	w = n
	goto e
bd:
	e1 = m.Env.PyObject_GetItem(m, c, cm)
	a = m.M
	j = e1
	goto be
bf:
	e2 = m.G26
	if j == e2 {
		goto ai
	}
	e3 = m.G14
	if j == e3 {
		goto ai
	}
	e4 = m.G5
	if j != e4 {
		goto bx
	}
ai:
	e5 = m.G26
	co = base.B2i32(j == e5)
by:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto aj
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if co == 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = m.G9
	e7 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[91])))
	if cr == e6 {
		goto bz
	}
	e8 = m.G10
	if cr != e8 {
		goto bA
	}
bz:
	e9 = Fn7973(m, c, cs)
	a = m.M
	F = e9
bB:
	if F != 0 {
		goto bC
	}
	d = 207
	goto a
bx:
	cn = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cn {
		co = cn
		goto by
	}
	v = 205
	w = j
	goto e
bA:
	fa = m.Env.PyObject_GetItem(m, c, cs)
	a = m.M
	F = fa
	goto bB
bC:
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	if cu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	fb = m.G5
	fc = m.G26
	if F != fb {
		p = fc
		goto c
	}
	cv = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[84])))
	ax = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[85])))
	fe = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fd, ax, fe)
	a = m.M
	if U == 0 {
		goto bD
	}
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		g = U
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cw + 1
	g = U
al:
	cz = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[84])))
	ay = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[92])))
	fj = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fi, ay, fj)
	a = m.M
	if V == 0 {
		goto bE
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		u = V
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cA + 1
	u = V
am:
	fn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fo = m.G32
	if fn == fo {
		goto bF
	}
	W = u
	G = 0
	cH = b + 60
	cI = -2147483648
bG:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	X = Fn7829(m, W, cH, cI)
	a = m.M
	if G == cJ {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	if X == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fq = m.G32
	if fp == fq {
		goto bH
	}
	H = 0
	Y = g
	cS = b + 60
	cT = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	o = Fn7829(m, Y, cS, cT)
	a = m.M
	if H == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	cW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto ap
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	if o != 0 {
		goto bJ
	}
	d = 208
	goto a
bD:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto aq
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cx, fg)
	a = m.M
	if fh != 0 {
		goto bK
	}
	d = 208
	goto a
aq:
	cy = Fn7833(m, ax)
	a = m.M
	if cy != 0 {
		g = cy
		goto al
	}
	d = 208
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bE:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bL
	}
	fk = m.G20
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cB, fl)
	a = m.M
	if fm == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cC = Fn7833(m, ay)
	a = m.M
	if cC == 0 {
		goto l
	}
	u = cC
	goto am
bF:
	az = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cD {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cD + 1
bM:
	cE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cE {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cE + 1
bN:
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto ar
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	W = az
	G = aA
	cH = b + 56
	cI = 1
	goto bG
bH:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cO {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cO + 1
bO:
	cP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cP + 1
bP:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto as
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	H = aC
	Y = aB
	cS = b + 56
	cT = 2
	goto bI
bJ:
	fr = m.G26
	if o == fr {
		goto at
	}
	fs = m.G14
	if o == fs {
		goto at
	}
	ft = m.G5
	if o != ft {
		goto bQ
	}
at:
	fu = m.G26
	c6 = base.B2i32(o == fu)
	goto B
bQ:
	c0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= c0 {
		c6 = c0
		goto B
	}
	v = 208
	w = o
	goto e
}
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, d1, b, f, d2, d3, aZ, d4, d5, d6, a0, d7, as, d8, O, a1 int32
	var a2, d9, ea, eb, a3, a4, x, ec, a5, ed, a6, ee, ef, y, a7, a8 int32
	var eg, eh, at, au, a9, ba, bb, bc, bd, H, P, be, av, C, bf, bg int32
	var bh, bi, ei, bj, aw, ej, bk, ek, el, bl, bm, bn, bo, I, bp, bq int32
	var em, en, Q, br, bs, bt, bu, bv, bw, eo, ah, bx, by, d, bz, ep int32
	var eq, bA, bB, ai, bC, er, bD, ax, bE, bF, R, es, et, eu, ev, bG int32
	var bH, bI, ew, ex, ey, aj, bJ, ay, bK, bL, bM, az, S, T, bN, bO int32
	var g, bP, bQ, ez, aA, t, D, eA, eB, bR, bS, bT, bU, bV, U, V int32
	var bW, eC, aB, eD, W, bX, bY, eE, eF, eG, bZ, aC, b0, b1, n, E int32
	var b2, eH, eI, eJ, eK, eL, eM, aD, aE, b3, b4, b5, b6, J, b7, X int32
	var b8, b9, eN, eO, ca, ak, cb, cc, cd, ce, cf, cg, ch, ci, Y, eP int32
	var eQ, eR, eS, cj, ck, eT, cl, cm, eU, eV, cn, aF, eW, co, eX, eY int32
	var o, aG, cp, cq, eZ, e0, Z, cr, aH, cs, ct, cu, cv, cw, cx, aI int32
	var cy, cz, e1, cA, aJ, e2, cB, e3, e4, i, e5, e6, e7, cC, cD, cE int32
	var e8, aK, z, cF, aa, p, e9, cG, cH, aL, fa, aM, cI, al, cJ, cK int32
	var K, cL, cM, fb, fc, am, cN, cO, cP, cQ, cR, cS, fd, cT, cU, cV int32
	var fe, aN, ff, ab, cW, cX, fg, fh, fi, cY, A, fj, cZ, fk, c0, fl int32
	var fm, e, c1, c2, fn, c3, aO, fo, c4, fp, fq, j, c5, fr, fs, c6 int32
	var c7, c8, ft, an, aP, c9, h, k, ac, fu, fv, fw, fx, fy, da, fz int32
	var fA, db, fB, fC, fD, fE, dc, ad, dd, de, df, dg, dh, di, dj, dk int32
	var dl, ao, dm, dn, aQ, do, dp, aR, dq, fF, B, fG, fH, aS, aT, dr int32
	var ds, dt, du, ae, L, dv, dw, aU, af, dx, dy, dz, dA, dB, dC, dD int32
	var dE, aV, dF, dG, dH, dI, fI, ap, dJ, dK, dL, dM, dN, dO, fJ, dP int32
	var dQ, fK, fL, fM, aW, aX, dR, l, q, r, s, dS, dT, u, v, w int32
	var dU, dV, F, G, aq, ar, dW, dX, c, fN, dY, ag, N, fO, dZ, d0 int32
	_, _, _ = ev, ey, fM
	aY = 0
	d1 = m.G0
	b = d1 - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	default:
		dZ = b
		d0 = aY
	}
ax:
	m.G0 = dZ + 80
	return d0
e:
	fO = *(*int32)(unsafe.Add(a, uint32(N)+76))
	dZ = N
	d0 = fO
	goto ax
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8168(m, l0)
	a = m.M
	N = ag
	goto e
a:
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fN == 0 {
		ag = b
		goto f
	}
	dY = m.G1
	Fn8336(m)
	a = m.M
	Fn8157(m, dY+50253, c, dY+1010)
	a = m.M
	ag = b
	goto f
v:
	dW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dW {
		c = aq
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dX
	if dX != 0 {
		c = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	c = aq
	goto a
d:
	if G == 0 {
		c = F
		goto a
	}
	aq = F
	ar = G
	goto v
c:
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dU {
		F = v
		G = w
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dV
	if dV != 0 {
		F = v
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = v
	G = w
	goto d
b:
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if q == 0 {
		F = r
		G = s
		goto d
	}
	u = q
	v = r
	w = s
	goto c
j:
	dR = 0
	l = aW
	q = dR
	r = aX
	s = dR
	goto b
x:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dO = 228
	fJ = Fn8344(m)
	a = m.M
	if fJ != 0 {
		F = dO
		G = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dL
	dP = m.G1
	if t != 0 {
		goto ay
	}
	dQ = 29040
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP + dQ
	fK = m.G34
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, dP+55209, b+32)
	a = m.M
	F = dO
	G = t
	goto d
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	N = b
	goto e
g:
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		ag = b
		goto f
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = dI + 1
	ag = b
	goto f
z:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dq {
		B = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dq + 1
	fF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = fF
aB:
	fG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fH = m.G32
	if fG == fH {
		goto aC
	}
	ae = B
	L = 0
	dv = b + 52
	dw = -2147483648
aD:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	af = Fn8150(m, ae, dv, dw, aU)
	a = m.M
	if L == aU {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	dz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	dB = 236
	if af == 0 {
		c = dB
		goto a
	}
	dC = Fn8335(m, l0, af, b+76)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dE
	if dE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if dC == 1 {
		goto aA
	}
	if dC != 0 {
		c = dB
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dF {
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dG
	if dG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto g
C:
	if i != 0 {
		goto aE
	}
	c = 233
	goto a
aF:
	e4 = m.Env.PyObject_GetAttr(m, aJ, cA)
	a = m.M
	i = e4
	goto C
aG:
	Fn8178(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	N = b
	goto e
D:
	e1 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[93])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cB == 0 {
		goto aF
	}
	e3 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, aJ, cA)
	a = m.M
	i = e3
	goto C
m:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ep = m.G13
	if bz == ep {
		goto aH
	}
	eq = m.G11
	if bz != eq {
		goto aI
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA != 2 {
		R = bA
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		bD = bB
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = er
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bE <= 1073741823 {
		bL = bE
		bM = ai
		az = ax
		goto F
	}
	S = ai
	T = ax
G:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		U = S
		V = T
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO == 0 {
		bT = d
		bU = S
		bV = T
		goto H
	}
	U = S
	V = T
h:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	bW = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[94])))
	aB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[95])))
	eD = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aB, eD)
	a = m.M
	if W == 0 {
		goto aK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		n = W
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
	n = W
I:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto aL
	}
	aq = 229
	ar = n
	goto v
n:
	ec = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[96])))
	ed = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if a6 == 0 {
		goto aM
	}
	ee = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, x, a5)
	a = m.M
	y = ee
aN:
	if y != 0 {
		goto aO
	}
	u = x
	v = 227
	w = 0
	goto c
aw:
	if l2 != 0 {
		goto g
	}
	c = 236
	goto a
av:
	if l2 != 0 {
		goto z
	}
	c = 235
	goto a
au:
	if l2 != 0 {
		goto D
	}
	c = 232
	goto a
at:
	if l2 != 0 {
		goto aP
	}
	c = 228
	goto a
as:
	d3 = m.G5
	if l2 == d3 {
		goto aQ
	}
	aZ = 226
	if l2 == 0 {
		c = aZ
		goto a
	}
	d4 = m.G1
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+67737)
	a = m.M
	c = aZ
	goto a
aQ:
	a0 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[94])))
	as = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[97])))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d7, as, d8)
	a = m.M
	if O == 0 {
		goto aR
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		x = O
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a1 + 1
	x = O
	goto n
aR:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto J
	}
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, a2, ea)
	a = m.M
	if eb != 0 {
		goto aS
	}
	c = 227
	goto a
J:
	a3 = Fn8160(m, as)
	a = m.M
	if a3 != 0 {
		x = a3
		goto n
	}
	c = 227
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		d = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4 + 1
	d = l2
	goto m
aM:
	ef = m.Env.PyObject_GetAttr(m, x, a5)
	a = m.M
	y = ef
	goto aN
aO:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	eg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eh = m.G32
	if eg == eh {
		goto aT
	}
	bd = b + 52
	H = 0
	P = y
	be = -2147483648
aU:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	C = Fn8150(m, P, bd, be, av)
	a = m.M
	if H == av {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if C != 0 {
		goto aV
	}
	c = 227
	goto a
aT:
	at = *(*int32)(unsafe.Add(a, uint32(y)+8))
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a9 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a9 + 1
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ba {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ba + 1
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bd = b + 48
	H = au
	P = at
	be = 1
	goto aU
aV:
	ei = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[98])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bk == 0 {
		goto aY
	}
	ek = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, aw, bj, C)
	a = m.M
	bl = ek
aZ:
	bm = 0
	if bm <= bl {
		goto a0
	}
	l = C
	q = bm
	r = 227
	s = 0
	goto b
aY:
	el = m.Env.PyObject_SetAttr(m, aw, bj, C)
	a = m.M
	bl = el
	goto aZ
a0:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bp + 1
a1:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	Q = m.Env.PyObject_VectorcallMethod(m, en, b+48, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	bt = 228
	if Q == 0 {
		c = bt
		goto a
	}
	bu = Fn8335(m, l0, Q, b+76)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if bu == 1 {
		goto a2
	}
	if bu != 0 {
		c = bt
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = eo
	goto m
a2:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = b
	goto e
a3:
	aC = 228
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		u = g
		v = aC
		w = t
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		u = g
		v = aC
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = g
	v = aC
	w = t
	goto c
H:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	U = bU
	V = bV
	goto h
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ez)+112))
	t = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if t != 0 {
		goto a5
	}
	dL = 0
	goto x
R:
	aW = d
	aX = 228
	goto j
aI:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a4
	}
	goto R
F:
	*(*int32)(unsafe.Add(a, uint32(az))) = bL + 1
	S = bM
	T = az
	goto G
a6:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bJ + 1
a7:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= bK {
		S = aj
		T = ay
		goto G
	}
	bL = bK
	bM = aj
	az = ay
	goto F
E:
	if R < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	es = m.G1
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+106128, b)
	a = m.M
	goto R
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bF == 2 {
		goto a6
	}
	R = bF
	goto E
a8:
	bG = 0
	if R < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bH = m.G1
	if R == 1 {
		goto ba
	}
	bI = 29040
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	ew = m.G34
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, bH+55209, b+16)
	a = m.M
a9:
	l = d
	q = bG
	r = 228
	s = 0
	goto b
ba:
	bI = 106664
	goto bb
a5:
	D = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if D == 0 {
		dL = 1
		goto x
	}
	eA = m.T0[aA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eB = Fn8341(m, eA, 2)
	a = m.M
	if eB < 0 {
		goto a3
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		U = t
		V = D
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		U = t
		V = D
		goto h
	}
	bT = g
	bU = t
	bV = D
	goto H
aK:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto S
	}
	eE = m.G20
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bY, eF)
	a = m.M
	if eG != 0 {
		goto bc
	}
	c = 229
	goto a
S:
	bZ = Fn8160(m, aB)
	a = m.M
	if bZ != 0 {
		n = bZ
		goto I
	}
	c = 229
	goto a
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aL:
	b2 = 0
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[100])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eK = m.Env.PyDict_SetItem(m, E, eI, eJ)
	a = m.M
	if !(b2 <= eK) {
		u = E
		v = 229
		w = n
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eM = m.G32
	if eL == eM {
		goto bd
	}
	J = b2
	b7 = -2147483645
	X = n
	b8 = b + 48 | 4
be:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	b9 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	ca = 0
	ak = Fn8150(m, X, b8, b7, ca)
	a = m.M
	if J == ca {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if ak != 0 {
		goto bf
	}
	c = 229
	goto a
bd:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
bg:
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b4 + 1
bh:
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
	J = aE
	b7 = 4
	X = aD
	b8 = b + 48
	goto be
bf:
	ch = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eP = m.G26
	if Y == eP {
		goto X
	}
	eQ = m.G14
	if Y == eQ {
		goto X
	}
	eR = m.G5
	if Y != eR {
		goto bi
	}
X:
	eS = m.G26
	ck = base.B2i32(Y == eS)
bj:
	if ck == 0 {
		goto bk
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		goto bl
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = cm + 1
bl:
	Fn8127(m, eT)
	a = m.M
	ag = b
	goto f
bi:
	cj = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if 0 <= cj {
		ck = cj
		goto bj
	}
	c = 230
	goto a
bk:
	eV = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[98])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if co == 0 {
		goto bm
	}
	eX = m.T0[co].(func(*base.Module, int32, int32) int32)(m, aF, cn)
	a = m.M
	o = eX
bn:
	aG = 232
	if o == 0 {
		c = aG
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cp + 1
bo:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	Z = m.Env.PyObject_VectorcallMethod(m, e0, b+48, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto r
	}
	aH = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		ct = aH
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto r
	}
	ct = cs
bp:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if Z == 0 {
		c = aG
		goto a
	}
	cv = Fn8335(m, l0, Z, b+76)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if cv == 1 {
		goto aG
	}
	if cv != 0 {
		c = aG
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto D
bm:
	eY = m.Env.PyObject_GetAttr(m, aF, cn)
	a = m.M
	o = eY
	goto bn
aE:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e6 = m.G11
	if e5 != e6 {
		goto aa
	}
	e7 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if e7 == 0 {
		goto aa
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if cC <= 1073741823 {
		goto bq
	}
	p = i
i:
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e9 < 1 {
		goto ab
	}
	cG = 0
	cH = cG
	aL = cG
br:
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(fa+aL)))
	cI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cI {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cI + 1
bs:
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aM
	if al == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cL + 1
bt:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	am = m.Env.PyObject_VectorcallMethod(m, fc, b+48, int32(-2147483647), cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	if am != 0 {
		goto bu
	}
	cP = 0
	l = p
	q = cP
	r = 234
	s = cP
	goto b
ad:
	if 1073741823 < aK {
		goto ae
	}
	cF = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		p = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	if aa == 1073741823 {
		p = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	if aa != 0 {
		p = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = z
	goto i
aa:
	cE = m.Env.PySequence_List(m, i)
	a = m.M
	if cE != 0 {
		goto bv
	}
	aW = i
	aX = 233
	goto j
bq:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	aK = cD
	z = i
	goto ad
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = e8
	z = cE
	goto ad
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	cV = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[94])))
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[97])))
	ff = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fe, aN, ff)
	a = m.M
	if ab == 0 {
		goto bw
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cW {
		A = ab
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW + 1
	A = ab
ag:
	fj = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[105])))
	fk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if c0 == 0 {
		goto bx
	}
	fl = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, A, cZ)
	a = m.M
	e = fl
by:
	if e != 0 {
		goto bz
	}
	aW = A
	aX = 235
	goto j
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	cS = cH + 1
	fd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cS < fd {
		cH = cS
		aL = aL + 4
		goto br
	}
	goto ab
bw:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ai
	}
	fg = m.G20
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cX, fh)
	a = m.M
	if fi != 0 {
		goto bA
	}
	c = 235
	goto a
ai:
	cY = Fn8160(m, aN)
	a = m.M
	if cY != 0 {
		A = cY
		goto ag
	}
	c = 235
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bx:
	fm = m.Env.PyObject_GetAttr(m, A, cZ)
	a = m.M
	e = fm
	goto by
bz:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	fn = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[93])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if c4 == 0 {
		goto bB
	}
	fp = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, aO, c3)
	a = m.M
	j = fp
bC:
	c5 = 235
	if j != 0 {
		goto bD
	}
	u = e
	v = c5
	w = 0
	goto c
bB:
	fq = m.Env.PyObject_GetAttr(m, aO, c3)
	a = m.M
	j = fq
	goto bC
bD:
	fr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fs = m.G13
	if fr != fs {
		goto bE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c6 <= 1073741823 {
		goto bF
	}
	h = j
t:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		u = e
		v = c5
		w = h
		goto c
	}
	ac = 235
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[106])))
	fw = m.G26
	fx = m.Env.PyDict_SetItem(m, k, fv, fw)
	a = m.M
	if fx < 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fy)+64))
	if da == 0 {
		goto bG
	}
	fz = m.G1
	fA = m.Env.Py_EnterRecursiveCall(m, fz+14034)
	a = m.M
	if fA != 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, e, h, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		ad = db
		goto ak
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB != 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	fC = m.G1
	fD = m.G24
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+52899)
	a = m.M
	l = k
	q = e
	r = ac
	s = h
	goto b
al:
	if 1073741823 < aP {
		h = an
		goto t
	}
	c9 = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		h = an
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = an
	goto t
bE:
	c8 = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if c8 != 0 {
		goto bH
	}
	l = j
	q = e
	r = 235
	s = 0
	goto b
bF:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	an = j
	aP = c7
	goto al
bH:
	ft = *(*int32)(unsafe.Add(a, uint32(j)))
	an = c8
	aP = ft
	goto al
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto am
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto ao
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dj = Fn8335(m, l0, ad, b+76)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	if dj == 1 {
		goto bI
	}
	if dj == 0 {
		goto bJ
	}
	c = 235
	goto a
bG:
	dc = m.Env.PyObject_Call(m, e, h, k)
	a = m.M
	if dc == 0 {
		l = k
		q = e
		r = ac
		s = h
		goto b
	}
	ad = dc
	goto ak
bJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	do = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < do {
		goto aq
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dp
	if dp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto z
bI:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	N = b
	goto e
aC:
	aS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dr {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dr + 1
bK:
	ds = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ds {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ds + 1
bL:
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	ae = aS
	L = aT
	dv = b + 48
	dw = 1
	goto aD
ay:
	dQ = 106664
	goto az
}
func Fn9373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a3, b, A, B, C, R, D, S, E, T, F, U, G, V, a4 int32
	var a5, W, a6, X, a7, Y, g, Z, a8, aa, a9, ab, h, ba, H, bb int32
	var I, bc, l, ac, ad, n, ae, J, K, L, af, N, ag, O, ah, bd int32
	var ai, be, aj, P, bf, ak, bg, al, i, bh, am, an, bi, bj, bk, d int32
	var e, bl, ao, ap, aq, c, bm, ar, bn, bo, as, at, bp, au, bq, av int32
	var br, bs, aw, bt, ax, bu, ay, bv, bw, az, bx, aA, by, aB, bz, bA int32
	var aC, aD, aE, aF, o, aG, f, p, aH, aI, q, aJ, aK, r, aL, aM int32
	var s, aN, aO, t, aP, aQ, Q, u, bB, bC, bD, v, aR, aS, w, aT int32
	var aU, x, aV, aW, y, aX, aY, z, aZ, a0, a1, j int32
	var a2, bE, bF, bG int64
	_, _, _ = bh, bk, bD
	k = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	A = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == k {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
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
		goto s
	case 4:
		goto t
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 29040
	bh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	am = i + 7696
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 3 {
		goto B
	}
	an = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, i+106044, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a1 = m.G1
	Fn9168(m, a1+85517, 347, a1+3054)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29040
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, u+106044, b+32)
	a = m.M
	goto d
a:
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[110])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ar == 0 {
		goto D
	}
	bn = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, aq)
	a = m.M
	as = bn
E:
	at = 0
	if at <= as {
		goto F
	}
	o = 348
j:
	aG = m.G1
	Fn9168(m, aG+85517, o, aG+3054)
	a = m.M
	f = at
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		j = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		j = f
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = f
	goto c
o:
	switch l2 + -3 {
	case 0:
		J = k
		K = 0
		goto v
	case 1:
		ad = k
		goto w
	case 2:
		goto G
	default:
		goto y
	}
p:
	a4 = m.G1
	a5 = Fn9319(m, l3, l1+l2<<2, b+64, b+96, l2, B, a4+86521)
	a = m.M
	if a5 < 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		g = W
		goto H
	}
	a6 = m.G14
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < X {
		goto I
	}
	a7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a7))) = X + 1
I:
	Y = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	g = Y
H:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		h = Z
		goto J
	}
	a8 = m.G14
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aa {
		goto K
	}
	a9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
K:
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	h = ab
J:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ba != 0 {
		goto L
	}
	Q = l2
	goto i
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	H = l2 + 1
	if H == 3 {
		d = h
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if bb == 0 {
		Q = H
		goto i
	}
	I = l2 + 2
	if I == 3 {
		d = h
		e = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if bc == 0 {
		Q = I
		goto i
	}
	d = h
	e = g
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	if K != 0 {
		P = K
		goto U
	}
	bd = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ai {
		goto V
	}
	be = m.G14
	*(*int32)(unsafe.Add(a, uint32(be))) = ai + 1
V:
	aj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	P = aj
U:
	if J != 0 {
		d = J
		e = P
		goto a
	}
	bf = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto W
	}
	bg = m.G14
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
W:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = al
	e = P
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	J = ad
	K = n
	goto v
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	ad = l
	goto w
z:
	am = i + 8377
	goto A
B:
	an = 3
	goto C
D:
	bo = m.Env.PyObject_SetAttr(m, c, ao, aq)
	a = m.M
	as = bo
	goto E
F:
	bp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[111])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if av == 0 {
		goto Z
	}
	br = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, ap)
	a = m.M
	aw = br
aa:
	if 0 <= aw {
		goto ab
	}
	o = 349
	goto j
Z:
	bs = m.Env.PyObject_SetAttr(m, c, au, ap)
	a = m.M
	aw = bs
	goto aa
ab:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[112])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if ay == 0 {
		goto ac
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, e)
	a = m.M
	az = bv
ad:
	if 0 <= az {
		goto ae
	}
	o = 350
	goto j
ac:
	bw = m.Env.PyObject_SetAttr(m, c, ax, e)
	a = m.M
	az = bw
	goto ad
ae:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[113])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aB == 0 {
		goto af
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, d)
	a = m.M
	aC = bz
ag:
	if 0 <= aC {
		goto ah
	}
	o = 351
	goto j
af:
	bA = m.Env.PyObject_SetAttr(m, c, aA, d)
	a = m.M
	aC = bA
	goto ag
ah:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		f = aD
		goto u
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	f = aF
	goto u
}
func Fn10406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eh, b, aC, ei, ai, bb, aD, bc, aE, bd, aF, be, aG, bf, ej, ek int32
	var aH, bg, aI, bh, aJ, bi, aK, bj, aj, el, em, en, eo, ep, bk, bl int32
	var aL, bm, aM, eq, bn, bo, aN, B, C, er, es, et, eu, bp, bq, d int32
	var br, ak, al, e, bs, ev, ew, x, bt, bu, ex, bv, ey, bw, ez, eA int32
	var y, bx, by, bz, bA, bB, bC, bD, bE, bF, eB, eC, h, eD, bG, aO int32
	var am, eE, eF, eG, bH, D, eH, eI, P, bI, bJ, eJ, eK, aP, aQ, bK int32
	var bL, bM, bN, aR, bO, bP, Q, R, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, eL, aS, eM, S, b0, b1, eN, eO, eP, b2, l, eQ, eR, aT int32
	var aU, b3, b4, b5, b6, b7, T, E, b8, i, b9, ca, cb, cc, eS, eT int32
	var eU, eV, cd, ce, cf, cg, ch, eW, eX, j, eY, ci, an, eZ, e0, e1 int32
	var cj, F, e2, e3, U, ck, cl, cm, e4, e5, aV, aW, cn, co, cp, cq int32
	var cr, cs, aX, V, W, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, e6 int32
	var aY, e7, X, cD, cE, e8, e9, fa, cF, n, fb, fc, aZ, a0, cG, cH int32
	var cI, cJ, cK, Y, G, cL, k, cM, cN, cO, cP, fd, fe, ff, fg, cQ int32
	var cR, cS, cT, cU, a1, fh, fi, f, fj, cV, ao, fk, fl, fm, cW, g int32
	var fn, ap, fo, fp, fq, cX, o, fr, a2, aq, fs, ft, fu, cY, p, cZ int32
	var fv, c0, c1, c2, fw, fx, fy, a3, a4, a5, a6, c3, Z, c4, c5, c6 int32
	var c7, c8, c9, fz, fA, a7, a8, da, db, dc, dd, a9, de, df, aa, ab int32
	var dg, dh, di, dj, dk, dl, dm, dn, fB, do, fC, dp, fD, fE, dq, fF int32
	var dr, fG, ds, fH, fI, dt, fJ, du, fK, dv, fL, fM, dw, dx, dy, dz int32
	var ba, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, H, I, J, K int32
	var L, N, dL, dM, z, ac, ad, ae, af, dN, dO, dP, q, r, s, t int32
	var A, dQ, dR, dS, dT, u, v, w, dU, dV, dW, dX, ar, as, c, dY int32
	var O, at, dZ, d0, au, d1, d2, av, d3, d4, aw, d5, d6, ag, ax, fN int32
	var fO, fP, ay, d7, d8, az, d9, ea, aA, eb, ec, aB, ed, ee, ef, ah int32
	var eg, fQ, fR int64
	_, _ = en, fP
	eh = m.G0
	b = eh - 128
	m.G0 = b
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	aC = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ei
	fQ = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fR
	if l3 == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto w
	}
	bb = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 12900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 29040
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, aj+106044, b)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ed {
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee
	if ee != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	ef = m.G1
	Fn10273(m, ef+12880, 354, ef+2132)
	a = m.M
	ah = 0
e:
	m.G0 = b + 128
	return ah
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d7 {
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8
	if d8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 12900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 29040
	fN = m.G16
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ax+106044, b+32)
	a = m.M
	goto c
ao:
	ag = C + 2
	goto b
ap:
	ag = C + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	x = m.Env.PyObject_VectorcallMethod(m, ew, b+96, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if x != 0 {
		goto ar
	}
	c = 355
a:
	dY = m.G1
	Fn10273(m, dY+12880, c, dY+2132)
	a = m.M
	O = 0
B:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dZ {
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d0
	if d0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d1 {
		goto m
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d2
	if d2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto n
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		ah = O
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d5 {
		ah = O
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6
	if d6 != 0 {
		ah = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ah = O
	goto e
C:
	bk = 0
	bl = (bk - l2) & 3
	if bl == bk {
		aN = l2
		goto as
	}
	aL = b + 64 + l2<<2
	bm = bl
	aM = l2
at:
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eq == 0 {
		ag = aM
		goto b
	}
	bn = aM + 1
	bo = bm + -1
	if bo != 0 {
		aL = aL + 4
		bm = bo
		aM = bn
		goto at
	}
	aN = bn
as:
	if uint32(l2+-1) < 3 {
		goto f
	}
	B = b + 64 + aN<<2
	C = aN
au:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if er == 0 {
		ag = C
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if es != 0 {
		goto av
	}
	ag = C + 1
	goto b
al:
	eo = m.G1
	ep = Fn10365(m, l3, bb, b+96, b+64, l2, ai, eo+12900)
	a = m.M
	if ep < 0 {
		goto c
	}
	goto C
w:
	if l2 != 4 {
		goto an
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bh + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto f
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bf + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	ej = m.G1
	ek = Fn10365(m, l3, bb, b+96, b+64, l2, ai, ej+12900)
	a = m.M
	if ek < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto C
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	goto y
am:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto z
av:
	et = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if et == 0 {
		goto ao
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if eu == 0 {
		goto ap
	}
	bp = 4
	bq = C + bp
	if bq != bp {
		B = B + 16
		C = bq
		goto au
	}
	goto f
ar:
	ex = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[118])))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bw == 0 {
		goto aE
	}
	ez = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	y = ez
aF:
	bx = 355
	by = 0
	if y != 0 {
		goto aG
	}
	bz = 0
	dG = bz
	dH = x
	dI = bx
	dJ = by
	dK = bz
aH:
	H = 0
	I = dG
	J = dH
	K = dI
	L = dJ
	N = dK
o:
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		z = H
		ac = I
		ad = K
		ae = L
		af = N
		goto p
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		z = H
		ac = I
		ad = K
		ae = L
		af = N
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = H
	ac = I
	ad = K
	ae = L
	af = N
p:
	if z == 0 {
		goto q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto q
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	dP = 0
	if af == dP {
		u = ac
		v = ad
		w = ae
		goto g
	}
	q = dP
	r = ac
	s = ad
	t = ae
	A = af
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dQ {
		goto D
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dR
	if dR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if q == 0 {
		u = r
		v = s
		w = t
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dS {
		u = r
		v = s
		w = t
		goto g
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		u = r
		v = s
		w = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	u = r
	v = s
	w = t
g:
	if u == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dU {
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dV
	if dV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if w == 0 {
		c = v
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		c = v
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		c = v
		goto a
	}
	ar = v
	as = w
s:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	c = ar
	goto a
aE:
	eA = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	y = eA
	goto aF
aG:
	bA = m.Env.PySequence_Contains(m, y, x)
	a = m.M
	if !(0 <= bA) {
		bB = 0
		H = y
		I = bB
		J = x
		K = bx
		L = by
		N = bB
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bA != 1 {
		goto aI
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[119])))
	h = Fn10263(m, eC)
	a = m.M
	if h != 0 {
		goto aJ
	}
	c = 356
	goto a
G:
	dF = 0
	q = dF
	r = aO
	s = bG
	t = dF
	A = h
	goto h
aI:
	bZ = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[120])))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[121])))
	eM = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aS, eM)
	a = m.M
	if S == 0 {
		goto aK
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		l = S
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
	l = S
H:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eR = m.G32
	if eQ == eR {
		goto aL
	}
	b7 = b + 100
	T = l
	E = 0
	b8 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	i = Fn10265(m, T, b7, b8)
	a = m.M
	if E == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto I
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if i != 0 {
		goto aN
	}
	c = 357
	goto a
aJ:
	eD = m.G1
	bG = 356
	aO = 0
	am = m.Env.PyObject_Repr(m, d)
	a = m.M
	if am == aO {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[122])))
	eF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eG = m.G33
	if eF == eG {
		D = am
		goto aO
	}
	bH = Fn10383(m, am, eE)
	a = m.M
	if bH == 0 {
		goto G
	}
	D = bH
aO:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[123])))
	P = m.Env.PyUnicode_Concat(m, eI, D)
	a = m.M
	if P == 0 {
		q = D
		r = aO
		s = bG
		t = 0
		A = h
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eK = m.G32
	if eJ == eK {
		goto aP
	}
	aR = 0
	bO = -2147483647
	bP = b + 100
	Q = h
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	R = Fn10265(m, Q, bP, bO)
	a = m.M
	Fn10247(m, aR)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	bU = 356
	if R == 0 {
		c = bU
		goto a
	}
	bV = 0
	Fn10304(m, R, bV, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		c = bU
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	bY = 356
	if bX != 0 {
		c = bY
		goto a
	}
	ar = bY
	as = R
	goto s
aP:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bK + 1
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bL + 1
aS:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	aR = aQ
	bO = 2
	bP = b + 96
	Q = aP
	goto aQ
aK:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto N
	}
	eN = m.G20
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, b1, eO)
	a = m.M
	if eP != 0 {
		goto aT
	}
	c = 357
	goto a
N:
	b2 = Fn10266(m, aS)
	a = m.M
	if b2 != 0 {
		l = b2
		goto H
	}
	c = 357
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aL:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b3 + 1
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b4 + 1
aV:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	b7 = b + 96
	T = aT
	E = aU
	b8 = 2
	goto aM
aN:
	eS = m.G26
	if i == eS {
		goto P
	}
	eT = m.G14
	if i == eT {
		goto P
	}
	eU = m.G5
	if i != eU {
		goto aW
	}
P:
	eV = m.G26
	cf = base.B2i32(i == eV)
aX:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if cf != 0 {
		goto aY
	}
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[119])))
	j = Fn10263(m, eX)
	a = m.M
	if j != 0 {
		goto aZ
	}
	c = 358
	goto a
R:
	dE = 0
	z = dB
	ac = dE
	ad = dC
	ae = dE
	af = dD
	goto p
aW:
	cd = 0
	ce = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cd <= ce {
		cf = ce
		goto aX
	}
	dB = i
	dC = 357
	dD = cd
	goto R
S:
	dA = 0
	q = ci
	r = dA
	s = 358
	t = dA
	A = j
	goto h
aY:
	cC = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[120])))
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[124])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aY, e7)
	a = m.M
	if X == 0 {
		goto a0
	}
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cD {
		n = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cD + 1
	n = X
T:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fc = m.G32
	if fb == fc {
		goto a1
	}
	cK = b + 96 | 4
	Y = n
	G = 0
	cL = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	k = Fn10265(m, Y, cK, cL)
	a = m.M
	if G == 0 {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cO {
		goto U
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	if k != 0 {
		goto a3
	}
	c = 359
	goto a
aZ:
	eY = m.G1
	ci = 0
	an = m.Env.PyObject_Repr(m, d)
	a = m.M
	if an == ci {
		goto S
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[122])))
	e0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e1 = m.G33
	if e0 == e1 {
		F = an
		goto a4
	}
	cj = Fn10383(m, an, eZ)
	a = m.M
	if cj == 0 {
		goto S
	}
	F = cj
a4:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[125])))
	U = m.Env.PyUnicode_Concat(m, e3, F)
	a = m.M
	if U == 0 {
		ck = 0
		dG = ck
		dH = F
		dI = 358
		dJ = ck
		dK = j
		goto aH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto V
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e5 = m.G32
	if e4 == e5 {
		goto a5
	}
	cr = -2147483647
	cs = b + 100
	aX = 0
	V = j
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	W = Fn10265(m, V, cs, cr)
	a = m.M
	Fn10247(m, aX)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	cx = 358
	if W == 0 {
		c = cx
		goto a
	}
	cy = 0
	Fn10304(m, W, cy, cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		c = cx
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	cB = 358
	if cA == 0 {
		ar = cB
		as = W
		goto s
	}
	c = cB
	goto a
a5:
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cn + 1
a7:
	co = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = co + 1
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	cr = 2
	cs = b + 96
	aX = aW
	V = aV
	goto a6
a0:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto Z
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cE, e9)
	a = m.M
	if fa != 0 {
		goto a9
	}
	c = 359
	goto a
Z:
	cF = Fn10266(m, aY)
	a = m.M
	if cF != 0 {
		n = cF
		goto T
	}
	c = 359
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a1:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cG + 1
ba:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cH + 1
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	cK = b + 96
	Y = aZ
	G = a0
	cL = 4
	goto a2
a3:
	fd = m.G26
	if k == fd {
		goto ab
	}
	fe = m.G14
	if k == fe {
		goto ab
	}
	ff = m.G5
	if k != ff {
		goto bc
	}
ab:
	fg = m.G26
	cS = base.B2i32(k == fg)
bd:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	if cS == 0 {
		goto be
	}
	a1 = 360
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[119])))
	f = Fn10263(m, fi)
	a = m.M
	if f == 0 {
		c = a1
		goto a
	}
	fj = m.G1
	cV = 0
	ao = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ao == cV {
		goto ad
	}
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[122])))
	fl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fm = m.G33
	if fl == fm {
		g = ao
		goto bf
	}
	cW = Fn10383(m, ao, fk)
	a = m.M
	if cW == 0 {
		goto ad
	}
	g = cW
bf:
	fn = m.G1
	ap = m.Env.PyObject_Repr(m, al)
	a = m.M
	if ap == 0 {
		ba = g
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[122])))
	fp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fq = m.G33
	if fp == fq {
		o = ap
		goto bg
	}
	cX = Fn10383(m, ap, fo)
	a = m.M
	if cX == 0 {
		ba = g
		goto v
	}
	o = cX
bg:
	fr = m.G1
	a2 = 0
	aq = m.Env.PyObject_Repr(m, ak)
	a = m.M
	if aq == a2 {
		goto ae
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[122])))
	ft = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fu = m.G33
	if ft == fu {
		p = aq
		goto bh
	}
	cY = Fn10383(m, aq, fs)
	a = m.M
	if cY == 0 {
		goto ae
	}
	p = cY
bh:
	cZ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	fw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = 25
	a4 = 31
	a5 = 2
	a6 = 7
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Z = Fn10384(m, b+96, 6, fw+fx+fy+48, c2<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c2)>>(uint(a5)%32))&a6|(c1<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c1)>>(uint(a5)%32))&a6)|(c3<<(uint(a3)%32)>>(uint(a4)%32)+int32(uint32(c3)>>(uint(a5)%32))&a6))
	a = m.M
	if Z != 0 {
		goto bi
	}
	H = a2
	I = g
	J = o
	K = 361
	L = p
	N = f
	goto o
bc:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bd
	}
	dB = k
	dC = 359
	dD = cQ
	goto R
v:
	q = cV
	r = ba
	s = 361
	t = 0
	A = f
	goto h
ad:
	ba = 0
	goto v
ae:
	H = a2
	I = g
	J = o
	K = 361
	L = 0
	N = f
	goto o
be:
	fB = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[128])))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if dp == 0 {
		goto bj
	}
	fD = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, e, do, d)
	a = m.M
	dq = fD
bk:
	if 0 <= dq {
		goto bl
	}
	c = 364
	goto a
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto ag
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ah
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fA = m.G32
	if fz == fA {
		goto bm
	}
	a9 = 0
	de = -2147483647
	df = b + 92
	aa = f
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ab = Fn10265(m, aa, df, de)
	a = m.M
	Fn10247(m, a9)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	if ab == 0 {
		c = a1
		goto a
	}
	dk = 0
	Fn10304(m, ab, dk, dk)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		c = a1
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	dn = 360
	if dm != 0 {
		c = dn
		goto a
	}
	ar = dn
	as = ab
	goto s
bm:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = da + 1
bo:
	db = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < db {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = db + 1
bp:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	a9 = a8
	de = 2
	df = b + 88
	aa = a7
	goto bn
bj:
	fE = m.Env.PyObject_SetAttr(m, e, do, d)
	a = m.M
	dq = fE
	goto bk
bl:
	fF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[129])))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if ds == 0 {
		goto bq
	}
	fH = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, e, dr, al)
	a = m.M
	dt = fH
br:
	if 0 <= dt {
		goto bs
	}
	c = 365
	goto a
bq:
	fI = m.Env.PyObject_SetAttr(m, e, dr, al)
	a = m.M
	dt = fI
	goto br
bs:
	fJ = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[130])))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fK)+76))
	if dv == 0 {
		goto bt
	}
	fL = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, e, du, ak)
	a = m.M
	dw = fL
bu:
	if 0 <= dw {
		goto bv
	}
	c = 366
	goto a
bt:
	fM = m.Env.PyObject_SetAttr(m, e, du, ak)
	a = m.M
	dw = fM
	goto bu
bv:
	dx = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < dy {
		O = dx
		goto B
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = dy + 1
	O = dz
	goto B
}
func Fn11222(m *base.Module, l0 int32) int32 {
	a := m.M
	var da, f, db, aO, dc, dd, de, aP, aQ, R, ab, aR, aS, aT, aU, aV int32
	var aW, ac, df, dg, dh, di, ad, aX, ae, aY, dj, aZ, af, dk, a0, dl int32
	var a1, a2, a3, a4, a5, a6, a7, ag, i, E, a8, a9, ah, dm, dn, y int32
	var S, t, do, dp, ba, bb, dq, bc, bd, ai, F, dr, ds, aj, T, ak int32
	var al, U, V, am, W, an, ao, dt, du, be, bf, X, dv, Y, bg, bh int32
	var dw, bi, bj, dx, n, bk, dy, bl, dz, bm, dA, bn, dB, bo, dC, bp int32
	var dD, bq, dE, br, bs, bt, ap, dF, dG, dH, bu, dI, dJ, bv, G, bw int32
	var bx, by, bz, dK, dL, bA, dM, dN, dO, dP, aq, dQ, dR, dS, dT, ar int32
	var dU, dV, bB, dW, dX, dY, dZ, d0, d1, d2, o, d3, d4, d5, z, bC int32
	var bD, d6, d7, d8, bE, bF, d9, ea, A, bG, bH, eb, ec, ed, bI, bJ int32
	var as, ee, ef, eg, b, eh, ei, bK, bL, bM, ej, ek, bN, bO, Z, at int32
	var H, el, em, en, eo, j, ep, eq, er, bP, es, et, bQ, eu, ev, ew int32
	var ex, ey, bR, ez, eA, bS, bT, bU, bV, au, I, eB, eC, eD, eE, p int32
	var eF, eG, eH, eI, bW, eJ, eK, bX, bY, bZ, av, aw, J, eL, eM, eN int32
	var eO, B, eP, b0, eQ, eR, u, b1, b2, eS, eT, eU, b3, eV, eW, b4 int32
	var b5, b6, ax, ay, K, eX, eY, eZ, e0, C, e1, b7, e2, e3, v, b8 int32
	var b9, e4, e5, e6, ca, e7, e8, cb, cc, cd, az, aA, L, e9, fa, fb int32
	var fc, D, fd, ce, fe, ff, w, cf, cg, fg, fh, fi, ch, fj, fk, ci int32
	var cj, ck, cl, aB, N, fl, fm, fn, fo, q, fp, fq, fr, fs, cm, ft int32
	var fu, cn, co, cp, cq, aC, O, fv, fw, fx, fy, r, fz, fA, fB, fC int32
	var cr, fD, fE, cs, ct, cu, aD, aE, P, fF, fG, fH, fI, k, fJ, fK int32
	var fL, aF, fM, cv, fN, fO, fP, fQ, fR, fS, cw, fT, fU, cx, cy, cz int32
	var cA, aG, Q, fV, fW, fX, fY, s, fZ, f0, f1, f2, cB, f3, f4, cC int32
	var cD, cE, cF, cG, f5, f6, x, f7, cH, f8, f9, ga, cI, cJ, cK, cL int32
	var l, cM, aH, cN, gb, gc, gd, cO, cP, ge, gf, gg, cQ, cR, gh, gi int32
	var gj, cS, cT, c, e, d, cU, cV, cW, cX, cY, aI, aJ, cZ, c0, gk int32
	var gl, gm, aK, aL, c1, c2, c3, c4, g, h, gn, c5, gp, gq, aM, c6 int32
	var aa, gr, c7, c8, gs, gt, gu, gv, gw, gx, c9, aN int32
	_, _, _, _, _, _, _, _, _, _, _ = dj, ep, eF, eP, e1, fd, fp, fz, fJ, fZ, f7
	da = m.G0
	f = da - 256
	m.G0 = f
	db = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[131])))
	if aO == 0 {
		goto D
	}
	if aO != l0 {
		goto E
	}
	aN = 0
g:
	m.G0 = f + 256
	return aN
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP + 1
F:
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131]))) = l0
	R = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[132]))) = R
	ab = 0
	if R != 0 {
		goto G
	}
	g = ab
	h = 1
b:
	gn = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[131])))
	if c5 == 0 {
		goto H
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[132])))
	if g^1|base.B2i32(gq == 0) != 0 {
		aa = c5
		goto I
	}
	aM = m.G1
	Fn11237(m, aM+6592, h, aM+896)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[131])))
	if c6 == 0 {
		goto d
	}
	aa = c6
I:
	gr = m.G1
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[131]))) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c7 {
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c8
	if c8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
d:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[131])))
	if gx != 0 {
		goto J
	}
	c9 = -1
K:
	aN = c9
	goto g
E:
	dc = m.G1
	dd = m.G6
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetString(m, de, dc+99388)
	a = m.M
	aN = -1
	goto g
G:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 1
L:
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[133]))) = aT
	if aT == 0 {
		g = ab
		h = 1
		goto b
	}
	aU = m.G1
	aV = m.Env.PyImport_AddModuleRef(m, aU+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[134]))) = aV
	if aV == 0 {
		g = ab
		h = 1
		goto b
	}
	aW = 0
	ac = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[131])))
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[133])))
	dh = m.Env.PyObject_SetAttrString(m, df, ac+87812, dg)
	a = m.M
	if !(aW <= dh) {
		g = aW
		h = 1
		goto b
	}
	di = m.G7
	ad = *(*int32)(unsafe.Add(a, uint32(di)))
	if ad&-65536 == 51314688 {
		goto M
	}
	aX = 16
	*(*int32)(unsafe.Add(a, uint32(f+32))) = int32(uint32(ad) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = int32(uint32(ad)>>(uint(aX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 64424509443
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae + 6597
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ae + 57452
	aY = f + 48
	dj = m.Env.PyOS_snprintf(m, aY, int32(200), ae+78831, f+aX)
	a = m.M
	aZ = 1
	af = 0
	dk = m.Env.PyErr_WarnEx(m, af, aY, aZ)
	a = m.M
	if dk < af {
		g = af
		h = aZ
		goto b
	}
M:
	a0 = 0
	dl = m.G1
	a1 = m.Env.PyTuple_New(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[135]))) = a1
	if a1 == 0 {
		g = a0
		h = 1
		goto b
	}
	a2 = 0
	a3 = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, a3+106664, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[136]))) = a4
	if a4 == 0 {
		g = a2
		h = 1
		goto b
	}
	a5 = 0
	a6 = m.G1
	a7 = m.Env.PyUnicode_FromStringAndSize(m, a6+106664, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[137]))) = a7
	if a7 == 0 {
		g = a5
		h = 1
		goto b
	}
	ag = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ag, int32(2428))
	a = m.M
	if i == ag {
		g = ag
		h = 1
		goto b
	}
	E = i + 16
	a8 = 0
	a9 = a8
	ah = a8
N:
	dm = m.G1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+627600+ah))))
	y = a9
	S = dn | 65280
	t = ah + 1
O:
	if S&1 == 0 {
		goto P
	}
	do = m.G1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+627600+t))))
	*(*uint8)(unsafe.Add(a, uint32(E+y))) = uint8(dp)
	ba = 1
	U = y + ba
	V = t + ba
Q:
	if 2428 <= uint32(U) {
		goto R
	}
	if S&512 == 0 {
		a9 = U
		ah = V
		goto N
	}
	y = U
	S = int32(uint32(S) >> 1)
	t = V
	goto O
R:
	if V != 1215 {
		goto S
	}
	am = 0
	W = am
	an = am
	ao = am
T:
	dt = m.G1
	du = int32(*(*uint16)(unsafe.Add(a, uint32(dt+627328+W))))
	be = du & 1023
	bf = 0
	X = m.Env.PyUnicode_DecodeUTF8(m, E+an, be, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = X
	if X == bf {
		Y = X
		goto h
	}
	if uint32(ao) < 11 {
		Y = X
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, f+48)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Y = dv
h:
	if Y != 0 {
		goto U
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	g = 0
	h = 1
	goto b
P:
	bb = t + 2
	dq = m.G1
	bc = dq + 627600 + t
	bd = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	ai = bd & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bc+1))))
	if bd <= -1 {
		goto V
	}
	aj = bb
	T = F
	ak = ai
i:
	al = T + 3
	if al == 0 {
		goto W
	}
	base.MemoryCopy(m, E+y, E+(y-(ak+T))+-3, al)
W:
	U = al + y
	V = aj
	goto Q
V:
	if !(base.I32_extend8_s(F) < 0) {
		aj = bb
		T = F & 31
		ak = F<<2&384 + ai
		goto i
	}
	dr = m.G1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+627600+t+2))))
	aj = t + 3
	T = ds
	ak = F<<7&16256 + ai
	goto i
j:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = c3
	h = c4
	goto b
S:
	gk = m.G1
	gl = m.G6
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	m.Env.PyErr_SetString(m, gm, gk+77335)
	a = m.M
	aK = 0
	aL = 1
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		g = aK
		h = aL
		goto b
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		g = aK
		h = aL
		goto b
	}
	c3 = aK
	c4 = aL
	goto j
X:
	dx = m.G1
	n = E + bi
	bk = m.Env.PyBytes_FromStringAndSize(m, n, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[138]))) = bk
	if bk == 0 {
		goto e
	}
	dy = m.G1
	bl = m.Env.PyBytes_FromStringAndSize(m, n+7, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[139]))) = bl
	if bl == 0 {
		goto e
	}
	dz = m.G1
	bm = m.Env.PyBytes_FromStringAndSize(m, n+20, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[140]))) = bm
	if bm == 0 {
		goto e
	}
	dA = m.G1
	bn = m.Env.PyBytes_FromStringAndSize(m, n+65, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[141]))) = bn
	if bn == 0 {
		goto e
	}
	dB = m.G1
	bo = m.Env.PyBytes_FromStringAndSize(m, n+78, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[142]))) = bo
	if bo == 0 {
		goto e
	}
	dC = m.G1
	bp = m.Env.PyBytes_FromStringAndSize(m, n+99, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[143]))) = bp
	if bp == 0 {
		goto e
	}
	dD = m.G1
	bq = m.Env.PyBytes_FromStringAndSize(m, n+131, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[144]))) = bq
	if bq == 0 {
		goto e
	}
	dE = m.G1
	br = m.Env.PyBytes_FromStringAndSize(m, n+143, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[145]))) = br
	if br == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ap = 148
Y:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF+1019780+ap)))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		goto f
	}
	bu = ap + 4
	if bu != 440 {
		ap = bu
		goto Y
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI != 0 {
		goto c
	}
	dJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	bv = 1
	G = m.Env.PyTuple_Pack(m, bv, f)
	a = m.M
	if G == 0 {
		goto Z
	}
	bw = m.G1
	bx = Fn11223(m, 0, bw+884080, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[146]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		bA = bx
		goto aa
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[146])))
	bA = dL
aa:
	if bA != 0 {
		goto l
	}
Z:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto l
	}
	g = 1
	h = bv
	goto b
U:
	dw = m.G1
	*(*int32)(unsafe.Add(a, uint32(dw+1019780+W+148))) = Y
	bi = an + be
	bj = ao + 1
	if bj != 65 {
		W = W + 4
		an = bi
		ao = bj
		goto T
	}
	goto X
e:
	aI = 0
	aJ = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		g = aI
		h = aJ
		goto b
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c0
	if c0 == 0 {
		c3 = aI
		c4 = aJ
		goto j
	}
	g = aI
	h = aJ
	goto b
c:
	cY = 1
	g = cY
	h = cY
	goto b
l:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN != 0 {
		goto c
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[147])))
	if dP == 0 {
		goto ac
	}
	aq = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[131])))
	dR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[148])))
	dS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[149])))
	dT = m.Env.PyObject_SetAttr(m, dQ, dR, dS)
	a = m.M
	if dT < 0 {
		goto c
	}
ac:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto c
	}
	dU = m.G1
	dV = m.Env.PyDict_GetItemString(m, ar, dU+6597)
	a = m.M
	if dV != 0 {
		goto ad
	}
	bB = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[131])))
	dX = m.Env.PyDict_SetItemString(m, ar, bB+6597, dW)
	a = m.M
	if dX < 0 {
		goto c
	}
ad:
	dY = Fn11224(m)
	a = m.M
	if dY < 0 {
		goto c
	}
	dZ = Fn11225(m)
	a = m.M
	if dZ < 0 {
		goto c
	}
	d0 = Fn11226(m)
	a = m.M
	if d0 < 0 {
		goto c
	}
	d1 = Fn11227(m)
	a = m.M
	if d1 < 0 {
		goto c
	}
	d2 = Fn11228(m)
	a = m.M
	if d2 < 0 {
		goto c
	}
	o = 1
	d3 = Fn11229(m)
	a = m.M
	if !(0 <= d3) {
		g = o
		h = 1
		goto b
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[150])))
	z = Fn11230(m, d5)
	a = m.M
	if z == 0 {
		g = o
		h = 3
		goto b
	}
	bC = 0
	bD = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[132])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[150])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, z)
	a = m.M
	if bC <= d8 {
		goto ae
	}
	c = 3
	e = z
	d = bC
a:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		g = o
		h = c
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		g = o
		h = c
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	if cX != 0 {
		g = o
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = o
	h = c
	goto b
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[151])))
	A = Fn11230(m, ea)
	a = m.M
	if A == 0 {
		g = o
		h = 4
		goto b
	}
	bG = 0
	bH = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[132])))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[151])))
	ed = m.Env.PyDict_SetItem(m, eb, ec, A)
	a = m.M
	if !(bG <= ed) {
		c = 4
		e = A
		d = bG
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	as = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[152])))
	ef = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[153])))
	eg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[154])))
	b = Fn11231(m, ee, ef, eg)
	a = m.M
	if b == 0 {
		g = o
		h = 8
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = m.G9
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[155])))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[156])))
	if eh != ei {
		goto af
	}
	ej = m.Env.PyDict_SetItem(m, b, bM, bL)
	a = m.M
	bN = ej
ag:
	bO = 0
	if bO <= bN {
		goto ah
	}
	c = 42
	e = b
	d = bO
	goto a
af:
	ek = m.Env.PyObject_SetItem(m, b, bM, bL)
	a = m.M
	bN = ek
	goto ag
ah:
	Z = 44
	at = 0
	H = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157])))
	em = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[153])))
	en = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	eo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	j = Fn11232(m, H+883936, el, at, em, en, eo)
	a = m.M
	if j == at {
		c = Z
		e = b
		d = at
		goto a
	}
	ep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[159])))
	bP = m.Env.PyObject_CallObject(m, er, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bP
	if bP == 0 {
		c = Z
		e = b
		d = j
		goto a
	}
	es = m.G20
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = et
	bQ = m.Env.PyTuple_FromArray(m, f+48, int32(1))
	a = m.M
	if bQ == 0 {
		c = Z
		e = b
		d = j
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = bQ
	ev = m.G2
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ev + 6383
	ew = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ex = m.G9
	ey = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[160])))
	if ew != ex {
		goto ai
	}
	ez = m.Env.PyDict_SetItem(m, b, bR, j)
	a = m.M
	bS = ez
aj:
	if 0 <= bS {
		goto ak
	}
	c = Z
	e = b
	d = j
	goto a
ai:
	eA = m.Env.PyObject_SetItem(m, b, bR, j)
	a = m.M
	bS = eA
	goto aj
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	bV = 47
	au = 0
	I = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	eC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	eD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	eE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[162])))
	p = Fn11232(m, I+883952, eB, au, eC, eD, eE)
	a = m.M
	if p == au {
		c = bV
		e = b
		d = au
		goto a
	}
	eF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eH = m.G9
	eI = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[163])))
	if eG != eH {
		goto al
	}
	eJ = m.Env.PyDict_SetItem(m, b, bW, p)
	a = m.M
	bX = eJ
am:
	if 0 <= bX {
		goto an
	}
	c = bV
	e = b
	d = p
	goto a
al:
	eK = m.Env.PyObject_SetItem(m, b, bW, p)
	a = m.M
	bX = eK
	goto am
an:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	av = 50
	aw = 0
	J = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[164])))
	eM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	eN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[165])))
	B = Fn11232(m, J+883968, eL, aw, eM, eN, eO)
	a = m.M
	if B == aw {
		c = av
		e = b
		d = aw
		goto a
	}
	eP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = B
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[166])))
	u = Fn11234(m, eR, f+52, -2147483647)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if u == 0 {
		c = av
		e = b
		d = b0
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eT = m.G9
	eU = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[167])))
	if eS != eT {
		goto ao
	}
	eV = m.Env.PyDict_SetItem(m, b, b3, u)
	a = m.M
	b4 = eV
ap:
	if 0 <= b4 {
		goto aq
	}
	c = av
	e = b
	d = u
	goto a
ao:
	eW = m.Env.PyObject_SetItem(m, b, b3, u)
	a = m.M
	b4 = eW
	goto ap
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	ax = 54
	ay = 0
	K = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[168])))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[169])))
	C = Fn11232(m, K+883984, eX, ay, eY, eZ, e0)
	a = m.M
	if C == ay {
		c = ax
		e = b
		d = ay
		goto a
	}
	e1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = C
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b7
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[166])))
	v = Fn11234(m, e3, f+52, -2147483647)
	a = m.M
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
	if v == 0 {
		c = ax
		e = b
		d = b7
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e5 = m.G9
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[170])))
	if e4 != e5 {
		goto ar
	}
	e7 = m.Env.PyDict_SetItem(m, b, ca, v)
	a = m.M
	cb = e7
as:
	if 0 <= cb {
		goto at
	}
	c = ax
	e = b
	d = v
	goto a
ar:
	e8 = m.Env.PyObject_SetItem(m, b, ca, v)
	a = m.M
	cb = e8
	goto as
at:
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cc {
		goto u
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cd
	if cd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	az = 58
	aA = 0
	L = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	fa = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153])))
	fb = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[132])))
	fc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	D = Fn11232(m, L+884000, e9, aA, fa, fb, fc)
	a = m.M
	if D == aA {
		c = az
		e = b
		d = aA
		goto a
	}
	fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = D
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ce
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[166])))
	w = Fn11234(m, ff, f+52, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if w == 0 {
		c = az
		e = b
		d = ce
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fh = m.G9
	fi = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[173])))
	if fg != fh {
		goto au
	}
	fj = m.Env.PyDict_SetItem(m, b, ch, w)
	a = m.M
	ci = fj
av:
	if 0 <= ci {
		goto aw
	}
	c = az
	e = b
	d = w
	goto a
au:
	fk = m.Env.PyObject_SetItem(m, b, ch, w)
	a = m.M
	ci = fk
	goto av
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	cl = 62
	aB = 0
	N = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	fm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	fn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[132])))
	fo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[175])))
	q = Fn11232(m, N+884016, fl, aB, fm, fn, fo)
	a = m.M
	if q == aB {
		c = cl
		e = b
		d = aB
		goto a
	}
	fp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fr = m.G9
	fs = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[176])))
	if fq != fr {
		goto ax
	}
	ft = m.Env.PyDict_SetItem(m, b, cm, q)
	a = m.M
	cn = ft
ay:
	if 0 <= cn {
		goto az
	}
	c = cl
	e = b
	d = q
	goto a
ax:
	fu = m.Env.PyObject_SetItem(m, b, cm, q)
	a = m.M
	cn = fu
	goto ay
az:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cq = 69
	aC = 0
	O = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	fw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	fx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[132])))
	fy = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178])))
	r = Fn11232(m, O+884032, fv, aC, fw, fx, fy)
	a = m.M
	if r == aC {
		c = cq
		e = b
		d = aC
		goto a
	}
	fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fB = m.G9
	fC = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[179])))
	if fA != fB {
		goto aA
	}
	fD = m.Env.PyDict_SetItem(m, b, cr, r)
	a = m.M
	cs = fD
aB:
	if 0 <= cs {
		goto aC
	}
	c = cq
	e = b
	d = r
	goto a
aA:
	fE = m.Env.PyObject_SetItem(m, b, cr, r)
	a = m.M
	cs = fE
	goto aB
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aD = 72
	aE = 0
	P = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153])))
	fH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[132])))
	fI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
	k = Fn11232(m, P+884048, fF, aE, fG, fH, fI)
	a = m.M
	if k == aE {
		c = aD
		e = b
		d = aE
		goto a
	}
	fJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[159])))
	aF = m.Env.PyObject_CallObject(m, fL, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aF
	if aF == 0 {
		c = aD
		e = b
		d = k
		goto a
	}
	fM = m.G58
	cv = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cv {
		goto aD
	}
	fN = m.G58
	*(*int32)(unsafe.Add(a, uint32(fN))) = cv + 1
aD:
	fO = m.G58
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fO
	fP = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = fP + 6384
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fR = m.G9
	fS = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[182])))
	if fQ != fR {
		goto aE
	}
	fT = m.Env.PyDict_SetItem(m, b, cw, k)
	a = m.M
	cx = fT
aF:
	if 0 <= cx {
		goto aG
	}
	c = aD
	e = b
	d = k
	goto a
aE:
	fU = m.Env.PyObject_SetItem(m, b, cw, k)
	a = m.M
	cx = fU
	goto aF
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cA = 99
	aG = 0
	Q = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	s = Fn11232(m, Q+884064, fV, aG, fW, fX, fY)
	a = m.M
	if s == aG {
		c = cA
		e = b
		d = aG
		goto a
	}
	fZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = m.G9
	f2 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[185])))
	if f0 != f1 {
		goto aH
	}
	f3 = m.Env.PyDict_SetItem(m, b, cB, s)
	a = m.M
	cC = f3
aI:
	if 0 <= cC {
		goto aJ
	}
	c = cA
	e = b
	d = s
	goto a
aH:
	f4 = m.Env.PyObject_SetItem(m, b, cB, s)
	a = m.M
	cC = f4
	goto aI
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto A
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	cF = 8
	cG = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[152])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[135])))
	x = Fn11236(m, f5, f6, b)
	a = m.M
	if x == 0 {
		c = cF
		e = b
		d = 0
		goto a
	}
	f7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cH = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[132])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[152])))
	ga = m.Env.PyDict_SetItem(m, f8, f9, x)
	a = m.M
	if ga < 0 {
		c = cF
		e = b
		d = x
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		goto c
	}
	cM = 0
	aH = 1
	cN = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[186])))
	gc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[187])))
	gd = m.Env.PyDict_SetItem(m, l, gb, gc)
	a = m.M
	if gd < cM {
		c = aH
		e = l
		d = cM
		goto a
	}
	cO = 0
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[188])))
	gf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[189])))
	gg = m.Env.PyDict_SetItem(m, l, ge, gf)
	a = m.M
	if gg < cO {
		c = aH
		e = l
		d = cO
		goto a
	}
	cQ = 0
	cR = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[132])))
	gi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[190])))
	gj = m.Env.PyDict_SetItem(m, gh, gi, l)
	a = m.M
	if gj < cQ {
		c = aH
		e = l
		d = cQ
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
H:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs != 0 {
		goto d
	}
	gt = m.G1
	gu = m.G3
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+6592)
	a = m.M
	goto d
J:
	c9 = 0
	goto K
}
