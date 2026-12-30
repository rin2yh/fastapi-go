//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p53"
	"unsafe"
)

func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bk, f, bl, T, p, U, g, bm, G, V, bn, bo, v, r, W, bp int32
	var bq, br, H, X, bs, bt, Y, Z, aa, ab, y, ac, bu, ad, d, I int32
	var ae, b, q, bv, bw, af, bx, J, ag, K, ah, ai, L, N, aj, ak int32
	var by, bz, bA, al, am, an, ao, ap, z, A, aq, ar, as, B, at, au int32
	var av, bB, bC, s, O, aw, ax, ay, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var az, aA, bL, t, n, aB, aC, bM, bN, aD, bO, bP, bQ, aE, C, D int32
	var bR, bS, bT, c, bU, o, bV, bW, aF, bX, aG, bY, aH, aI, aJ, bZ int32
	var aK, aL, b0, b1, aM, b2, aN, aO, b3, aP, aQ, b4, aR, b5, aS, b6 int32
	var aT, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, w, aU, ch, P, E int32
	var Q, aV, e, ci, cj, ck, cl, aW, aX, aY, aZ, a0, F, cm, R, a1 int32
	var cn, co, a2, a3, a4, a5, h, i, j, k, l, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, u, S, cp, bg, x, bh int32
	var cq, cr, bi, bj int64
	var cs float64
	_, _, _ = br, bQ, cf
	bk = m.G0
	f = bk - 48
	m.G0 = f
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bl != 0 {
		bh = 0
		goto C
	}
	T = 636
	if l2 == 0 {
		u = T
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 0
	g = m.Env.PyList_New(m, U)
	a = m.M
	if g == U {
		u = T
		goto b
	}
	bm = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[0])))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		v = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	v = bo
D:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if r != 0 {
		goto E
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 97778
	bp = m.G43
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, W+10539, f)
	a = m.M
	H = 0
	h = 636
	i = H
	j = H
	k = v
	l = H
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if k == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if l == 0 {
		u = h
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		u = h
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		u = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = h
b:
	S = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cp == S {
		x = S
		goto d
	}
	bg = m.G1
	Fn474(m)
	a = m.M
	Fn277(m, bg+37049, u, bg+2009)
	a = m.M
	x = S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	bh = x
C:
	m.G0 = f + 48
	return bh
E:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = m.G11
	if X == bs {
		goto F
	}
	bt = m.G13
	if X != bt {
		goto G
	}
F:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		Z = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	Z = 0
H:
	d = r
	I = Z
	ae = 0
I:
	b = v
	q = ae
l:
	if I != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G11
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != bw {
		goto K
	}
	if af <= q {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(bx+q<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag < 1073741824 {
		ai = ag
		L = J
		goto q
	}
	N = J
r:
	ap = N
	z = q + 1
L:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ap
	if A == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
M:
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	if B == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = m.G27
	bC = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	if av != bB {
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O&1 == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		n = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	n = s
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bN != 0 {
		goto P
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD + 57613
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aD+67114, f+16)
	a = m.M
	aE = 0
	h = 637
	i = aE
	j = d
	k = n
	l = aE
	goto a
u:
	h = a3
	i = a4
	j = a5
	k = a2
	l = 0
	goto a
G:
	aa = 636
	ab = 0
	y = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if y == 0 {
		ac = 0
		h = aa
		i = ab
		j = ac
		k = v
		l = ac
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if ad == 0 {
		a2 = v
		a3 = aa
		a4 = ab
		a5 = y
		goto u
	}
	d = y
	I = ad
	ae = -1
	goto I
v:
	a2 = b
	a3 = 636
	a4 = 0
	a5 = d
	goto u
w:
	h = 636
	i = 0
	j = d
	k = n
	l = C
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		x = g
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	x = g
	goto d
J:
	aj = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aj != 0 {
		ap = aj
		z = q
		goto L
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto e
	}
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn276(m, ak, bz)
	a = m.M
	if bA == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
	N = L
	goto r
K:
	if af <= q {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		N = K
		goto r
	}
	ai = ah
	L = K
	goto q
c:
	if t == 0 {
		goto v
	}
	n = t
	goto s
Q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax != 0 {
		goto R
	}
	aA = az
S:
	bL = m.Env.PyLong_FromLong(m, aA+1)
	a = m.M
	t = bL
	goto c
N:
	bI = m.G25
	if av != bI {
		goto T
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bJ = m.Env.PyFloat_FromDouble(m, base.F64_add(cs, float64(1)))
	a = m.M
	t = bJ
	goto c
O:
	ax = O & 2
	ay = int32(uint32(O) >> 3)
	if ay == 1 {
		goto Q
	}
	if ay != 2 {
		goto U
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bi = cq<<30 | cr
	if ax != 0 {
		goto V
	}
	bj = bi
W:
	bD = m.Env.PyLong_FromLongLong(m, bj+1)
	a = m.M
	t = bD
	goto c
U:
	bE = m.G27
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	t = bH
	goto c
V:
	bj = 0 - bi
	goto W
T:
	bK = m.Env.PyNumber_Add(m, b, s)
	a = m.M
	t = bK
	goto c
R:
	aA = 0 - az
	goto S
P:
	C = 0
	D = 637
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = m.Env.PyNumber_Lshift(m, bS, bT)
	a = m.M
	if c == 0 {
		h = D
		i = 0
		j = d
		k = n
		l = C
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	o = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bW = m.G27
	if bV != bW {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G27
	if aF != bX {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(aG) {
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = bY * (1 - aG&3)
	if aH != 0 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI + 1
aa:
	aU = o
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aU
	Q = ch
ac:
	if 1073741823 < Q {
		e = E
		goto f
	}
	aV = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		e = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = E
f:
	ci = m.G26
	if e == ci {
		goto y
	}
	cj = m.G14
	if e == cj {
		goto y
	}
	ck = m.G5
	if e != ck {
		goto ad
	}
y:
	cl = m.G26
	aY = base.B2i32(e == cl)
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aY == 0 {
		b = n
		q = z
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cm <= R {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R + 1
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cn+R<<2))) = F
	b = n
	q = z
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	E = c
	Q = P
	goto ac
g:
	if w == 0 {
		h = D
		i = c
		j = d
		k = n
		l = C
		goto a
	}
	aU = w
	goto ab
X:
	cg = m.Env.PyNumber_And(m, o, c)
	a = m.M
	w = cg
	goto g
o:
	aP = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	if aP == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	if aQ == 0 {
		goto h
	}
	b4 = m.G39
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	if b4 != aR {
		w = aR
		goto g
	}
	b5 = m.G39
	aS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aS {
		goto h
	}
	b6 = m.G39
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT
	if aT != 0 {
		goto h
	}
	b7 = m.G39
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 38
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = b9
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 44
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+106368, f+32)
	a = m.M
	h = D
	i = c
	j = d
	k = n
	l = C
	goto a
B:
	b2 = m.G27
	aN = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if aO == 0 {
		goto o
	}
	b3 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	w = b3
	goto g
Y:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b1&1 == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto ah
	}
	e = c
	goto f
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aJ) {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = bZ * (1 - aJ&3)
	if aK != 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL <= 1073741823 {
		goto aj
	}
	e = c
	goto f
ai:
	b0 = m.Env.PyLong_FromSsize_t(m, aK&aH)
	a = m.M
	w = b0
	goto g
aj:
	P = aL + 1
	goto A
ah:
	P = aM + 1
	goto A
ad:
	aW = 0
	aX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aW <= aX {
		aY = aX
		goto ae
	}
	h = D
	i = aW
	j = d
	k = n
	l = e
	goto a
af:
	co = m.Env.PyList_Append(m, g, F)
	a = m.M
	if co == 0 {
		b = n
		q = z
		goto l
	}
	goto w
	goto w
}
func Fn1111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, iR, b, iS, b0, b1, c6, b2, iT, iU, S, a8, iV, iW, iX, a9 int32
	var c7, k, ba, c8, c9, da, iY, b3, iZ, az, db, bb, i0, i1, i2, dc int32
	var dd, de, i3, i4, i5, df, b4, dg, E, i6, i7, bc, bd, dh, di, dj int32
	var dk, dl, aj, aA, dm, dn, c, do, dp, dq, dr, ds, b5, be, b6, F int32
	var i8, b7, T, i9, dt, b8, du, b9, dv, ja, U, l, o, dw, dx, jb int32
	var ca, jc, aB, dy, dz, jd, je, jf, dA, cb, dB, G, jg, jh, bf, bg int32
	var dC, dD, dE, dF, ak, aC, dG, dH, h, dI, dJ, bh, dK, dL, dM, ji int32
	var jj, dN, dO, bi, dP, jk, dQ, bj, dR, dS, aD, jl, jm, jn, jo, cc int32
	var dT, dU, jp, jq, jr, aE, dV, aF, dW, aG, aH, dX, p, dY, dZ, cd int32
	var js, ce, H, aI, d0, d1, d2, jt, d3, d4, ju, jv, jw, jx, jy, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, I, J, aJ, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, n, bk, eo, ep, eq, er, bl, es, et, bm, eu int32
	var ev, K, cf, ew, al, ex, am, ey, w, d, ez, jz, cg, jA, aK, eA int32
	var eB, jB, jC, jD, eC, ch, V, jE, eD, jF, eE, jG, jH, e, eF, eG int32
	var jI, jJ, jK, jL, eH, jM, eI, ci, eJ, cj, ck, eK, eL, cl, eM, jN int32
	var aL, eN, cm, cn, eO, jO, eP, co, an, jP, jQ, jR, bn, cp, eQ, cq int32
	var eR, jS, eS, cr, eT, jT, eU, aM, cs, jU, bo, eV, eW, eX, jV, jW int32
	var bp, eY, eZ, e0, e1, e2, e3, bq, e4, W, jX, ct, X, jY, e5, cu int32
	var e6, cv, e7, jZ, ao, x, y, e8, e9, j0, cw, j1, aN, fa, fb, j2 int32
	var j3, j4, cx, cy, cz, L, j5, j6, br, bs, fc, fd, fe, ff, ap, aO int32
	var fg, fh, i, fi, fj, bt, fk, fl, fm, j7, j8, fn, fo, bu, fp, j9 int32
	var fq, bv, fr, fs, aP, ka, kb, kc, kd, cA, ft, fu, ke, kf, kg, cB int32
	var aQ, fv, aR, fw, cC, cD, fx, fy, fz, q, fA, fB, cE, kh, cF, N int32
	var aS, fC, fD, fE, fF, ki, fG, fH, kj, kk, kl, km, kn, fI, fJ, Y int32
	var Z, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bw, fT, fU, fV, bx, fW int32
	var fX, fY, by, fZ, f0, f1, bz, f2, f3, f4, f5, f6, f7, f8, r, s int32
	var bA, f9, ga, gb, gc, gd, ge, bB, gf, gg, O, cG, gh, aq, gi, ar int32
	var gj, z, f, gk, ko, cH, kp, aT, gl, gm, kq, kr, ks, gn, A, kt int32
	var gp, ku, gq, kv, kw, g, gr, gs, gt, kx, ky, kz, kA, gu, kB, gv int32
	var cI, gw, cJ, cK, gx, gy, cL, gz, kC, aU, gA, cM, cN, gB, kD, gC int32
	var cO, as, kE, kF, kG, bC, cP, gD, cQ, gE, kH, gF, cR, gG, kI, gH int32
	var aV, cS, kJ, bD, gI, gJ, kK, kL, bE, gK, gL, gM, gN, gO, gP, aa int32
	var bF, kM, cT, kN, aW, gQ, gR, kO, kP, kQ, gS, B, kR, gT, kS, gU int32
	var kT, kU, t, gV, gW, kV, at, gX, kW, kX, cU, P, gY, gZ, g0, g1 int32
	var kY, kZ, g2, k0, k1, k2, k3, k4, k5, cV, cW, g3, g4, g5, g6, aX int32
	var au, g7, g8, aY, g9, ha, hb, hc, hd, he, aZ, hf, hg, hh, av, cX int32
	var cY, hi, hj, hk, ab, ac, ad, ae, hl, bG, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, a0, a1, a2, a3, hw, bH, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, j, u, k6, hG, k7, hH, k8, k9, C, hI, bI, hJ, la int32
	var hK, hL, a4, lb, lc, hM, hN, hO, hP, af, hQ, ld, a5, le, lf, lg int32
	var lh, li, D, hR, hS, hT, hU, lj, lk, cZ, ll, lm, ln, a6, hV, hW int32
	var hX, hY, hZ, lo, lp, c0, v, h0, h1, h2, lq, lr, ls, lt, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, lu, ic, lv, lw, id, ie, lx, ly, ig int32
	var bJ, ih, lz, ii, lA, lB, lC, c1, bK, ij, ik, bL, il, im, lD, c2 int32
	var in, Q, R, io, bM, bN, bO, aw, c3, ax, ay, bP, ip, iq, bQ, ir int32
	var is, bR, it, iu, bS, iv, iw, bT, ix, iy, bU, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, c4, bV, bW, bX, bY, iI, iJ, ag, ah, ai, iK, iL int32
	var iM, iN, bZ, iO, iP, a7 int32
	var lE, iQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iX, i2, jo, jr, jw, jW, kd, kg, kl, kL, k3, lb, lp
	c5 = 0
	iR = m.G0
	b = iR - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	iS = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(iS)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lE
	if l3 == c5 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto d
	}
	if b0 == 0 {
		goto ax
	}
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb + 106588
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, bb+105968, b+112)
	a = m.M
d:
	dg = m.G1
	Fn778(m, dg+4673, 1842, dg+2244)
	a = m.M
	a7 = 0
m:
	m.G0 = b + 208
	return a7
n:
	if ah == 0 {
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto s
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bZ == 0 {
		a7 = ag
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iO {
		a7 = ag
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iP
	if iP != 0 {
		a7 = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	a7 = ag
	goto m
az:
	iI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iI {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iJ
	if iJ != 0 {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ag = bW
	ah = bX
	ai = bY
	goto n
t:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bP == 0 {
		goto u
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ip {
		goto u
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iq
	if iq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bQ == 0 {
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ir {
		goto v
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = is
	if is != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bR == 0 {
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto w
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iu
	if iu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bS == 0 {
		goto x
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iv {
		goto x
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iw
	if iw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bT == 0 {
		goto y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ix {
		goto y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iy
	if iy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
y:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bU == 0 {
		goto z
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto z
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iB {
		goto A
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iC
	if iC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iD {
		goto B
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE
	if iE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if aw == 0 {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iF {
		goto C
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iG
	if iG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	iH = m.G1
	Fn778(m, iH+4673, c3, iH+2244)
	a = m.M
	c4 = 0
	if bM == c4 {
		ag = c4
		ah = bN
		ai = bO
		goto n
	}
	bV = bM
	bW = c4
	bX = bN
	bY = bO
	goto az
bu:
	b6 = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b7 = i8
bv:
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	if T == 0 {
		goto bw
	}
	i9 = m.G5
	if T != i9 {
		goto bx
	}
bw:
	dt = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dt != 0 {
		b7 = dt
		goto bv
	}
	b8 = 0
	U = b8
	l = b8
	o = b8
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[3])))
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[4])))
	jc = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jb, ca, jc)
	a = m.M
	if aB == dw {
		goto bz
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	G = aB
bB:
	jg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jh = m.G32
	if jg == jh {
		goto bC
	}
	ak = 0
	aC = G
	dG = b6
	dH = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	h = Fn770(m, aC, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	if ak == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto D
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto aA
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	if h == 0 {
		n = bh
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ji = m.G13
	if dM == ji {
		goto bE
	}
	jj = m.G11
	if dM != jj {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dN != 2 {
		aD = dN
		goto aB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dP {
		dQ = dO
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dP + 1
	jk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dQ = jk
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	aG = bi
	aH = bj
aC:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if dX <= 1073741823 {
		goto bI
	}
	I = aG
	J = aH
	aJ = b + 196
o:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eh
	if l == eh {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if U == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto F
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	if o == 0 {
		j = I
		u = J
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		j = I
		u = J
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		j = I
		u = J
		goto e
	}
	hE = I
	hF = J
bJ:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = hE
	u = hF
e:
	k6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[5])))
	k7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if hH == 0 {
		goto bK
	}
	k8 = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, j, hG)
	a = m.M
	C = k8
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	if C != 0 {
		goto bM
	}
	Q = 0
	R = 1858
c:
	io = 0
	bM = c
	bN = j
	bO = u
	aw = Q
	c3 = R
	ax = io
	ay = io
	goto t
G:
	be = 0
	bM = be
	bN = be
	bO = k
	aw = b5
	c3 = 1848
	ax = be
	ay = be
	goto t
aE:
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i7 = m.G32
	if i6 == i7 {
		goto bN
	}
	dl = b + 204
	aj = 0
	aA = E
	dm = -2147483648
bO:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	c = Fn770(m, aA, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	if aj == dn {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dr {
		goto aF
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ds
	if ds != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if c != 0 {
		goto bu
	}
	b5 = dq
	goto G
bP:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aG
	}
	i3 = m.G20
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, de, i4)
	a = m.M
	if i5 != 0 {
		goto bQ
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	b5 = df
	goto G
bR:
	if S == 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
I:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c8 + 1
bS:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[6])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b3, iZ)
	a = m.M
	if az == c9 {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	E = az
	goto aE
ax:
	if l2 != 1 {
		goto bt
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	k = a9
	goto I
ay:
	b2 = 0
	iT = m.G1
	iU = Fn924(m, l3, l1+l2<<2, b+200, b2, b+172, l2, b0, iT+4700, b2)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iU < b2 {
		goto bR
	}
	if l2 != 0 {
		k = S
		goto I
	}
	if S != 0 {
		k = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8 + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8 + 106588
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, a8+105968, b+144)
	a = m.M
	goto d
bs:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto ay
aG:
	b4 = Fn781(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	if b4 != 0 {
		E = b4
		goto aE
	}
	b5 = 0
	goto G
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bN:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh + 1
bW:
	di = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = di + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	dl = b + 200
	aj = bc
	aA = bd
	dm = 1
	goto bO
bx:
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = du + 1
bY:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dv + 1
bZ:
	ja = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = b9
	o = ja
	goto by
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		goto J
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bl == 0 {
		goto L
	}
	es = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < es {
		goto L
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = et
	if et != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(F)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	if K != 0 {
		goto b0
	}
	ew = 0
	w = ew
	d = ew
N:
	ez = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[3])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[7])))
	jA = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cg, jA)
	a = m.M
	if aK == 0 {
		goto b1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eA + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	V = aK
b3:
	jE = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[8])))
	jF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eE == 0 {
		goto b4
	}
	jG = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, V, eD)
	a = m.M
	e = jG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	if e == 0 {
		goto aI
	}
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if d == e {
		bo = 1
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+84))
	if -1 < jJ {
		goto P
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jK&64 == 0 {
		goto P
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jL)+84))
	if -1 < eH {
		goto aK
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jM&64 == 0 {
		goto aK
	}
	eI = 1
	if d == e {
		aL = eI
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ci == 0 {
		goto b6
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if 1 <= eJ {
		goto b7
	}
	eN = 0
b8:
	bo = eN
O:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aL
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eX
	if K == eX {
		goto aM
	}
	jV = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if jV == w {
		goto aM
	}
	jW = m.Env.PyException_SetTraceback(m, K, w)
	a = m.M
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = K
	if bp == 0 {
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eY {
		goto Q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if w == 0 {
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto S
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	if bo != 0 {
		goto b9
	}
	ht = bq
	hu = 1850
ca:
	hv = 0
	a0 = ht
	a1 = hu
	a2 = hv
	a3 = hv
p:
	hw = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = U
	if bH == 0 {
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hx {
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hy
	if hy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hz {
		goto U
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hA
	if hA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	hB = 0
	if o == hB {
		goto V
	}
	hC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hC {
		goto V
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hD
	if hD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bM = c
	bN = hB
	bO = k
	aw = a0
	c3 = a1
	ax = a2
	ay = a3
	goto t
bz:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto aN
	}
	jd = m.G20
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dz, je)
	a = m.M
	if jf != 0 {
		goto cb
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	n = dA
	goto a
aN:
	cb = Fn781(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	dB = 0
	if cb == dB {
		n = dB
		goto a
	}
	G = cb
	goto bB
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bC:
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
cc:
	dD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dD + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bg
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	ak = bf
	aC = bg
	dG = b + 200
	dH = 2
	goto bD
aP:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	I = ea
	J = eb
	aJ = ed
	goto o
bI:
	d8 = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 196
	if d8 != 0 {
		I = aG
		J = aH
		aJ = d9
		goto o
	}
	ea = aG
	eb = aH
	ec = h
	ed = d9
	goto aP
bF:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		n = bh
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aQ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	js = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(js)+112))
	H = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if H == cd {
		d0 = cd
		goto ce
	}
	aI = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	if aI != 0 {
		goto cf
	}
	d0 = 1
ce:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aR
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jt = Fn1032(m)
	a = m.M
	if jt != 0 {
		n = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
	d3 = m.G1
	if H != 0 {
		goto cg
	}
	d4 = 29034
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3 + d4
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, d3+55203, b+96)
	a = m.M
	n = H
	goto a
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV + 1
cj:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		aG = aE
		aH = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW + 1
	aG = aE
	aH = aF
	goto aC
aB:
	if aD < 3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	jl = m.G1
	jm = m.G34
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, jl+106052, b+64)
	a = m.M
	n = bh
	goto a
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dS == 2 {
		goto ci
	}
	aD = dS
	goto aB
ck:
	cc = 0
	if aD < cc {
		n = cc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	dT = m.G1
	if aD == 1 {
		goto cl
	}
	dU = 29034
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT + dU
	jp = m.G34
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, dT+55203, b+80)
	a = m.M
	n = cc
	goto a
cl:
	dU = 106588
	goto cm
cf:
	jx = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	jy = Fn1035(m, jx, 2)
	a = m.M
	if jy < 0 {
		n = H
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d5 <= 1073741823 {
		goto cn
	}
	I = H
	J = aI
	aJ = b + 184
	goto o
cg:
	d4 = 106588
	goto ch
cn:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	d7 = b + 184
	if d6 == 0 {
		ea = H
		eb = aI
		ec = p
		ed = d7
		goto aP
	}
	I = H
	J = aI
	aJ = d7
	goto o
b0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = al
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
co:
	am = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	if am == 0 {
		w = 0
		d = al
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ey {
		w = am
		d = al
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ey + 1
	w = am
	d = al
	goto N
aS:
	ht = hs
	hu = 1851
	goto ca
aI:
	hs = 0
	goto aS
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aT
	}
	jB = m.G20
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eB, jC)
	a = m.M
	if jD != 0 {
		goto cp
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	hs = eC
	goto aS
aT:
	ch = Fn781(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	if ch == 0 {
		goto aI
	}
	V = ch
	goto b3
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
b4:
	jH = m.Env.PyObject_GetAttr(m, V, eD)
	a = m.M
	e = jH
	goto b5
P:
	jU = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bo = jU
	goto O
aK:
	if eH&67108864 == 0 {
		goto P
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cm {
		goto cq
	}
	cs = 0
aU:
	bo = cs
	goto O
g:
	eN = aL
	goto b8
b6:
	cl = d
cr:
	if cl == 0 {
		goto cs
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if eM != e {
		cl = eM
		goto cr
	}
	aL = eI
	goto g
b7:
	cj = ci + 16
	ck = eJ + -1
ct:
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	eL = base.B2i32(eK == e)
	if eK == e {
		aL = eL
		goto g
	}
	if ck != 0 {
		cj = cj + 4
		ck = ck + -1
		goto ct
	}
	aL = eL
	goto g
cs:
	jN = m.G23
	aL = base.B2i32(e == jN)
	goto g
cq:
	cn = e + 16
	eO = cm
cu:
	jO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d == jO {
		goto cv
	}
	eP = eO + -1
	if eP != 0 {
		cn = cn + 4
		eO = eP
		goto cu
	}
	co = 0
cw:
	an = *(*int32)(unsafe.Add(a, uint32(e+16+co<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto h
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if jR&64 == 0 {
		goto h
	}
	bn = 1
	if d == an {
		aM = bn
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cp == 0 {
		goto cx
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if eQ < 1 {
		goto h
	}
	cq = cp + 16
	eR = eQ
cy:
	jS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if jS == an {
		aM = bn
		goto i
	}
	eS = eR + -1
	if eS == 0 {
		goto h
	}
	cq = cq + 4
	eR = eS
	goto cy
cv:
	cs = 1
	goto aU
i:
	cs = aM
	goto aU
cz:
	aM = 0
	goto i
h:
	eU = co + 1
	if eU != cm {
		co = eU
		goto cw
	}
	goto cz
cx:
	cr = d
cA:
	if cr == 0 {
		goto cB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eT != an {
		cr = eT
		goto cA
	}
	aM = bn
	goto i
cB:
	jT = m.G23
	if an == jT {
		aM = bn
		goto i
	}
	goto h
b9:
	e4 = m.G1
	Fn778(m, e4+4673, 1850, e4+2244)
	a = m.M
	Fn938(m, F, b+192, b+188, b+196)
	a = m.M
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ct = jX
cC:
	X = *(*int32)(unsafe.Add(a, uint32(ct)))
	if X == 0 {
		goto cD
	}
	jY = m.G5
	if X != jY {
		goto cE
	}
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if e5 != 0 {
		ct = e5
		goto cC
	}
	cu = 0
	ao = cu
	x = cu
	y = cu
cF:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e8
	e9 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[3])))
	cw = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[9])))
	j1 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j0, cw, j1)
	a = m.M
	if aN == e8 {
		goto cG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	L = aN
cI:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G32
	if j5 == j6 {
		goto cJ
	}
	ap = 0
	aO = L
	fg = -2147483647
	fh = b6
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	i = Fn770(m, aO, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	if ap == 0 {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fi {
		goto W
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fj
	if fj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bt
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto aV
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	if i == 0 {
		cB = bt
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j7 = m.G13
	if fm == j7 {
		goto cL
	}
	j8 = m.G11
	if fm != j8 {
		goto cM
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fn != 2 {
		aP = fn
		goto aW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		fq = fo
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = j9
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fr + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	cC = bu
	cD = bv
aX:
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Y = cC
	Z = cD
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fK {
		goto aZ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fL
	if fL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fM
	if x == fM {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if ao == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	if y == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bw == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fV
	bx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bx == fV {
		goto ad
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fY
	by = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if by == fY {
		goto ae
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ae:
	f1 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = U
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	if bz == f2 {
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto af
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
af:
	if l == 0 {
		goto ag
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if o == 0 {
		j = Y
		u = Z
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f7 {
		j = Y
		u = Z
		goto e
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 == 0 {
		hE = Y
		hF = Z
		goto bJ
	}
	j = Y
	u = Z
	goto e
cE:
	e6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e6 + 1
cP:
	cv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e7 + 1
cQ:
	jZ = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	ao = X
	x = cv
	y = jZ
	goto cF
b:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bA == 0 {
		goto ah
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto ah
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	if r == 0 {
		goto ai
	}
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if s == 0 {
		goto aj
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bB == 0 {
		goto ak
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gf {
		goto ak
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gg
	if gg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ak:
	O = *(*int32)(unsafe.Add(a, uint32(W)+88))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	if O != 0 {
		goto cR
	}
	gh = 0
	z = gh
	f = gh
al:
	gk = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[3])))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[7])))
	kp = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cH, kp)
	a = m.M
	if aT == 0 {
		goto cS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		A = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl + 1
	A = aT
a0:
	kt = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[8])))
	ku = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if gq == 0 {
		goto cT
	}
	kv = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = kv
cU:
	if g != 0 {
		goto cV
	}
	gr = 0
	ab = gr
	ac = 1854
	ad = gr
	ae = A
am:
	hl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ao
	if bG == 0 {
		goto an
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hm {
		goto an
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hn
	if hn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
an:
	if x == 0 {
		goto ao
	}
	ho = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ho {
		goto ao
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	if y == 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = ab
	a1 = ac
	a2 = ad
	a3 = ae
	goto p
cG:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a1
	}
	j2 = m.G20
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, fb, j3)
	a = m.M
	if j4 != 0 {
		goto cW
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	r = cx
	s = cx
	goto b
a1:
	cy = Fn781(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = 0
	if cy == cz {
		r = cz
		s = cz
		goto b
	}
	L = cy
	goto cI
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cJ:
	br = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fc {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fc + 1
cX:
	fd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fd + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bs
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto a2
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	ap = br
	aO = bs
	fg = 2
	fh = b + 200
	goto cK
cM:
	fz = 0
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == fz {
		r = bt
		s = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	kh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kh)+112))
	N = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N == cE {
		fC = cE
		goto cZ
	}
	aS = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aS
	if aS != 0 {
		goto c0
	}
	fC = 1
cZ:
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto a4
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	fF = 0
	ki = Fn1032(m)
	a = m.M
	if ki != 0 {
		r = N
		s = fF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	fG = m.G1
	if N != 0 {
		goto c1
	}
	fH = 29034
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	kj = m.G34
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_Format(m, kk, fG+55203, b+48)
	a = m.M
	r = N
	s = fF
	goto b
c3:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv + 1
c4:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		cC = aQ
		cD = aR
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fw + 1
	cC = aQ
	cD = aR
	goto aX
X:
	r = cB
	s = 0
	goto b
aW:
	if aP < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ka = m.G1
	kb = m.G34
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, ka+106052, b+16)
	a = m.M
	r = bt
	s = 0
	goto b
cL:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fs == 2 {
		goto c3
	}
	aP = fs
	goto aW
c5:
	cA = 0
	if aP < cA {
		cB = cA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	ft = m.G1
	if aP == 1 {
		goto c6
	}
	fu = 29034
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft + fu
	ke = m.G34
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, ft+55203, b+32)
	a = m.M
	cB = cA
	goto X
c6:
	fu = 106588
	goto c7
c0:
	km = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	kn = Fn1035(m, km, 2)
	a = m.M
	if 0 <= kn {
		goto c8
	}
	r = N
	s = q
	goto b
c1:
	fH = 106588
	goto c2
c8:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		Y = N
		Z = aS
		goto Y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fJ
	if fJ != 0 {
		Y = N
		Z = aS
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = N
	Z = aS
	goto Y
cR:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
c9:
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	if ar == 0 {
		z = 0
		f = aq
		goto al
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		z = ar
		f = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	z = ar
	f = aq
	goto al
a5:
	ab = hi
	ac = hj
	ad = hk
	ae = 0
	goto am
ap:
	hi = cX
	hj = cY
	hk = 0
	goto a5
a6:
	cX = 0
	cY = 1854
	goto ap
cS:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	kq = m.G20
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, gm, kr)
	a = m.M
	if ks == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn781(m, cH)
	a = m.M
	if gn == 0 {
		goto a6
	}
	A = gn
	goto a0
cT:
	kw = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = kw
	goto cU
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto a7
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gt
	if gt != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	if f == g {
		bD = 1
		goto aq
	}
	kx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < ky {
		goto ar
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if kz&64 == 0 {
		goto ar
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < gu {
		goto a8
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kB&64 == 0 {
		goto a8
	}
	gv = 1
	if f == g {
		aU = gv
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cI == 0 {
		goto db
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if 1 <= gw {
		goto dc
	}
	gA = 0
dd:
	bD = gA
aq:
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a9:
	if O == 0 {
		goto ba
	}
	kK = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if kK == z {
		goto ba
	}
	kL = m.Env.PyException_SetTraceback(m, O, z)
	a = m.M
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = O
	if bE == 0 {
		goto as
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto as
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gL
	if gL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	if f == 0 {
		goto at
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gM {
		goto at
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gN
	if gN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if z == 0 {
		goto au
	}
	gO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	if bD != 0 {
		goto de
	}
	cX = aa
	cY = 1853
	goto ap
ar:
	kJ = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	bD = kJ
	goto aq
a8:
	if gu&67108864 == 0 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= cM {
		goto df
	}
	cS = 0
bb:
	bD = cS
	goto aq
j:
	gA = aU
	goto dd
db:
	cL = f
dg:
	if cL == 0 {
		goto dh
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gz != g {
		cL = gz
		goto dg
	}
	aU = gv
	goto j
dc:
	cJ = cI + 16
	cK = gw + -1
di:
	gx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gy = base.B2i32(gx == g)
	if gx == g {
		aU = gy
		goto j
	}
	if cK != 0 {
		cJ = cJ + 4
		cK = cK + -1
		goto di
	}
	aU = gy
	goto j
dh:
	kC = m.G23
	aU = base.B2i32(g == kC)
	goto j
df:
	cN = g + 16
	gB = cM
dj:
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if f == kD {
		goto dk
	}
	gC = gB + -1
	if gC != 0 {
		cN = cN + 4
		gB = gC
		goto dj
	}
	cO = 0
dl:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+cO<<2)))
	kE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+84))
	if -1 < kF {
		goto k
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if kG&64 == 0 {
		goto k
	}
	bC = 1
	if f == as {
		aV = bC
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cP == 0 {
		goto dm
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if gD < 1 {
		goto k
	}
	cQ = cP + 16
	gE = gD
dn:
	kH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kH == as {
		aV = bC
		goto l
	}
	gF = gE + -1
	if gF == 0 {
		goto k
	}
	cQ = cQ + 4
	gE = gF
	goto dn
dk:
	cS = 1
	goto bb
l:
	cS = aV
	goto bb
do:
	aV = 0
	goto l
k:
	gH = cO + 1
	if gH != cM {
		cO = gH
		goto dl
	}
	goto do
dm:
	cR = f
dp:
	if cR == 0 {
		goto dq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if gG != as {
		cR = gG
		goto dp
	}
	aV = bC
	goto l
dq:
	kI = m.G23
	if as == kI {
		aV = bC
		goto l
	}
	goto k
de:
	bF = m.G1
	Fn778(m, bF+4673, 1853, bF+2244)
	a = m.M
	Fn938(m, W, b+176, b+184, b+180)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[3])))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[7])))
	kN = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cT, kN)
	a = m.M
	if aW == 0 {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gQ {
		B = aW
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gQ + 1
	B = aW
bc:
	kR = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[8])))
	kS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if gU == 0 {
		goto ds
	}
	kT = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, B, gT)
	a = m.M
	t = kT
dt:
	if t != 0 {
		goto du
	}
	hi = aa
	hj = 1855
	hk = B
	goto a5
f:
	cX = av
	cY = 1855
	goto ap
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dv
	}
	kO = m.G20
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, gR, kP)
	a = m.M
	if kQ == 0 {
		av = aa
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	gS = Fn781(m, cT)
	a = m.M
	if gS == 0 {
		av = aa
		goto f
	}
	B = gS
	goto bc
ds:
	kU = m.Env.PyObject_GetAttr(m, B, gT)
	a = m.M
	t = kU
	goto dt
du:
	gV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gV {
		goto bd
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gW
	if gW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bd:
	kV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[10])))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = at
	cU = 0
	P = m.Env.PyObject_VectorcallMethod(m, kX, b+200, int32(-2147483646), cU)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto be
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
be:
	g0 = 1856
	if P == 0 {
		ab = t
		ac = g0
		ad = 0
		ae = cU
		goto am
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kY = m.G33
	if g1 == kY {
		goto dx
	}
	kZ = m.G5
	if P != kZ {
		g2 = m.G1
		k0 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 29308
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k0
		k1 = m.G16
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
		k3 = m.Env.PyErr_Format(m, k2, g2+28805, b)
		a = m.M
		ab = t
		ac = g0
		ad = P
		ae = cU
		goto am
	}
dx:
	k4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k5 = m.G32
	if k4 == k5 {
		goto dy
	}
	aX = t
	au = 0
	g7 = -2147483647
	g8 = b6
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	aY = Fn770(m, aX, g8, g7)
	a = m.M
	if au == 0 {
		goto av
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto bf
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	hd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bg:
	aZ = 0
	if aY == aZ {
		av = aZ
		goto f
	}
	hf = 0
	Fn813(m, aY, hf, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hg {
		av = aZ
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hh
	if hh != 0 {
		av = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	av = aZ
	goto f
dy:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g3 + 1
dA:
	g4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < g4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = g4 + 1
dB:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	aX = cV
	au = cW
	g7 = 2
	g8 = b + 200
	goto dz
bK:
	k9 = m.Env.PyObject_GetAttr(m, j, hG)
	a = m.M
	C = k9
	goto bL
bM:
	hI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[12])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[13])))
	if hJ < 1 {
		goto bi
	}
	la = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if la != 16 {
		goto bi
	}
	hK = m.G1
	hL = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[13]))) = hL
	a4 = *(*int32)(unsafe.Add(a, uint32(hK+907252+hL<<2)+uint32(_consts[14])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(a4))) = iQ
	lb = m.Env.PyObject_Init(m, a4, bI)
	a = m.M
	m.Env.PyObject_GC_Track(m, a4)
	a = m.M
	af = a4
dC:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	hQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ + 1
dD:
	ld = m.G2
	a5 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	lf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	lg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17])))
	lh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[18])))
	li = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	D = Fn936(m, le, ld+319, lf, af, lg, lh, li)
	a = m.M
	if D == 0 {
		a6 = af
		goto aw
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bj
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	hT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hT {
		goto bk
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hU
	if hU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bk:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(lk)
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cZ
	if lj != cZ {
		ll = m.G1
		lm = m.G34
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		m.Env.PyErr_SetString(m, ln, ll+57644)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
		Q = cZ
		R = 1857
		goto c
	}
	lo = m.G5
	lp = Fn794(m, D, lo, b+200)
	a = m.M
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(c0)
	v = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	h0 = 1857
	if v == c0 {
		Q = c0
		R = h0
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h1 {
		goto bl
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h2
	if h2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lq = m.G26
	if v == lq {
		goto bm
	}
	lr = m.G14
	if v == lr {
		goto bm
	}
	ls = m.G5
	if v != ls {
		goto dE
	}
bm:
	lt = m.G26
	h5 = base.B2i32(v == lt)
dF:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bn
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bn:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h8
	if h5 == h8 {
		goto bo
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[20])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[21])))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(lu)+76))
	if ic == 0 {
		goto dG
	}
	lv = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, c, ib, ia)
	a = m.M
	id = lv
dH:
	ie = 0
	if ie <= id {
		goto bo
	}
	Q = ie
	R = 1859
	goto c
aw:
	hV = 1857
	hW = m.G1
	Fn778(m, hW+33523, hV, hW+2244)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		goto bp
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hY
	if hY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hZ
	Q = hZ
	R = hV
	goto c
bi:
	lc = *(*int32)(unsafe.Add(a, uint32(bI)+152))
	hM = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, bI, 0)
	a = m.M
	if hM != 0 {
		af = hM
		goto dC
	}
	hN = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < hO {
		a6 = hN
		goto aw
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = hO + 1
	a6 = hP
	goto aw
dE:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if h4 < h3 {
		Q = h3
		R = h0
		goto c
	}
	h5 = h4
	goto dF
bo:
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ly = m.G11
	if lx != ly {
		goto dI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig <= bJ {
		goto bq
	}
	if bJ <= ig>>1 {
		goto bq
	}
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ih {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ih + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ + 1
	lz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lz+bJ<<2))) = j
q:
	bL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	if bL != 0 {
		goto dK
	}
	Q = 0
	R = 1861
	goto c
dG:
	lw = m.Env.PyObject_SetAttr(m, c, ib, ia)
	a = m.M
	id = lw
	goto dH
br:
	Q = in
	R = 1860
	goto c
dI:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	c1 = 0
	bK = m.Env.PyObject_VectorcallMethod(m, lC, b+200, int32(-2147483646), c1)
	a = m.M
	if bK == c1 {
		in = c1
		goto br
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ij {
		goto q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ik
	if ik != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto q
bq:
	ii = 0
	lA = m.Env.PyList_Append(m, c, j)
	a = m.M
	if ii <= lA {
		goto q
	}
	in = ii
	goto br
dK:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = c
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		c2 = bL
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = im + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = lD
dM:
	*(*int32)(unsafe.Add(a, uint32(c2)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bV = c
	bW = c2
	bX = j
	bY = u
	goto az
}
func Fn1177(m *base.Module, l0 int32) int32 {
	a := m.M
	var gm, c, gn, bN, gp, gq, gr, bO, bP, aV, bf, bQ, bR, bS, bT, bU int32
	var bV, bg, gs, gt, gu, gv, bh, bW, bi, bX, gw, bY, bj, gx, bZ, gy int32
	var b0, b1, b2, b3, b4, b5, b6, bk, A, aq, b7, b8, bl, gz, gA, aj int32
	var aW, Y, gB, gC, b9, ca, gD, cb, cc, bm, ar, gE, gF, bn, aX, bo int32
	var bp, aY, aZ, bq, br, a0, bs, gG, gH, cd, ce, a1, gI, a2, cf, cg int32
	var gJ, ch, ci, bt, a3, cj, gK, ck, cl, bu, bv, cm, cn, co, cp, cq int32
	var bw, gL, gM, gN, cr, cs, a4, bx, by, gO, gP, gQ, ct, cu, cv, gR int32
	var gS, cw, as, cx, cy, cz, cA, gT, gU, cB, gV, gW, gX, gY, bz, gZ int32
	var g0, g1, g2, bA, g3, g4, cC, g5, g6, C, g7, bB, cD, g8, g9, u int32
	var ha, bC, hb, hc, ak, cE, cF, hd, he, hf, cG, cH, hg, hh, al, cI int32
	var cJ, hi, hj, hk, cK, cL, bD, hl, hm, hn, ho, bE, hp, hq, hr, hs int32
	var bF, ht, hu, hv, hw, o, hx, hy, hz, hA, cM, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, am, cN, cO int32
	var hT, hU, hV, cP, cQ, Z, hW, hX, hY, hZ, h0, h1, h2, an, cR, cS int32
	var h3, h4, h5, cT, cU, g, cV, z, cW, h6, h7, h8, cX, cY, h9, ia int32
	var ib, cZ, c0, ic, id, ie, c1, c2, ig, ih, ii, c3, c4, ij, ik, il int32
	var c5, c6, im, in, io, c7, c8, ip, iq, ir, c9, da, is, it, iu, db int32
	var dc, iv, iw, ix, dd, de, iy, iz, iA, df, dg, iB, iC, iD, dh, di int32
	var iE, iF, iG, dj, dk, iH, iI, iJ, dl, dm, iK, iL, iM, dn, do, iN int32
	var iO, iP, dp, dq, at, iQ, iR, iS, iT, aa, iU, dr, ds, iV, iW, iX int32
	var dt, du, au, iY, iZ, i0, i1, ab, i2, dv, dw, i3, i4, i5, dx, dy int32
	var av, i6, i7, i8, i9, ac, ja, dz, dA, jb, jc, jd, dB, dC, aw, je int32
	var jf, jg, jh, ad, ji, dD, dE, jj, jk, jl, dF, dG, ax, jm, jn, jo int32
	var jp, ae, jq, dH, dI, jr, js, jt, dJ, dK, dL, a5, ju, dM, jv, jw int32
	var b, dN, ay, jx, jy, jz, jA, F, jB, jC, jD, jE, dO, jF, jG, dP int32
	var dQ, dR, dS, dT, az, jH, jI, jJ, jK, G, jL, jM, jN, jO, dU, jP int32
	var jQ, dV, dW, dX, dY, dZ, aA, jR, jS, jT, jU, H, jV, jW, jX, jY int32
	var d0, jZ, j0, d1, d2, d3, d4, d5, aB, j1, j2, j3, j4, I, j5, j6 int32
	var j7, j8, d6, j9, ka, d7, d8, d9, ea, eb, aC, kb, kc, kd, ke, J int32
	var kf, kg, kh, ki, ec, kj, kk, ed, ee, ef, eg, eh, aD, kl, km, kn int32
	var ko, K, kp, kq, kr, ks, ei, kt, ku, ej, ek, el, em, en, aE, kv int32
	var kw, kx, ky, L, kz, kA, kB, kC, eo, kD, kE, ep, eq, er, es, et int32
	var aF, kF, kG, kH, kI, D, kJ, kK, bG, eu, kL, kM, kN, ev, kO, kP int32
	var ew, ex, ey, ez, eA, aG, kQ, kR, kS, kT, N, kU, kV, kW, kX, eB int32
	var kY, kZ, eC, eD, eE, eF, eG, aH, k0, k1, k2, k3, O, k4, k5, k6 int32
	var k7, eH, k8, k9, eI, eJ, eK, eL, eM, aI, la, lb, lc, ld, P, le int32
	var lf, lg, lh, eN, li, lj, eO, eP, eQ, eR, eS, aJ, lk, ll, lm, ln int32
	var E, lo, lp, bH, eT, lq, lr, ls, eU, lt, lu, eV, eW, eX, eY, eZ int32
	var aK, lv, lw, lx, ly, Q, lz, lA, lB, lC, e0, lD, lE, e1, e2, e3 int32
	var e4, e5, lF, lG, e6, lH, af, lI, e7, e8, lJ, lK, lL, e9, fa, fb int32
	var fc, lM, lN, ao, fd, fe, v, ff, fg, fh, fi, h, fj, fk, n, a6 int32
	var bI, fl, lO, lP, d, lQ, lR, fm, fn, aL, lS, lT, lU, lV, R, lW int32
	var lX, lY, lZ, fo, l1, l2, fp, fq, fr, aM, l3, l4, l5, l6, S, l7 int32
	var l8, l9, ma, fs, mb, mc, ft, fu, fv, aN, md, me, mf, mg, T, mh int32
	var mi, mj, mk, fw, ml, mm, fx, fy, fz, aO, mn, mo, mp, mq, U, mr int32
	var ms, mt, mu, fA, mv, mw, fB, fC, fD, aP, mx, my, mz, mA, V, mB int32
	var mC, mD, mE, fE, mF, mG, fF, fG, fH, aQ, mH, mI, mJ, mK, W, mL int32
	var mM, mN, mO, fI, mP, mQ, fJ, fK, fL, aR, mR, mS, mT, mU, X, mV int32
	var mW, mX, mY, fM, mZ, m0, fN, fO, fP, m1, m2, ag, m3, fQ, m4, m5 int32
	var m6, fR, fS, fT, fU, fV, fW, fX, fY, ap, fZ, f0, m7, m8, m9, f1 int32
	var f2, B, f3, w, x, y, i, j, k, l, q, p, r, s, t, f4 int32
	var f5, a7, a8, a9, ba, f6, f7, aS, aT, aU, bb, bc, bd, f8, f9, ah int32
	var ai, ga, gb, gc, na, nb, nc, bJ, bK, gd, ge, gf, gg, e, f, nd int32
	var gh, ne, nf, bL, gi, be, ng, gj, gk, nh, ni, nj, nk, nl, nm, gl int32
	var bM int32
	var nn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, iU, i2, ja, ji, jq, jB, jL, jV, j5, kf, kp, kz, kJ, kU, k4
	_, _, _, _, _, _, _, _, _, _, _, _ = le, lo, lz, lI, lW, l7, mh, mr, mB, mL, mV, m3
	gm = m.G0
	c = gm - 256
	m.G0 = c
	gn = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[23])))
	if bN == 0 {
		goto ae
	}
	if bN != l0 {
		goto af
	}
	bM = 0
k:
	m.G0 = c + 256
	return bM
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
ag:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[23]))) = l0
	aV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[24]))) = aV
	bf = 0
	if aV != 0 {
		goto ah
	}
	e = bf
	f = 1
a:
	nd = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[23])))
	if gh == 0 {
		goto ai
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[24])))
	if e^1|base.B2i32(nf == 0) != 0 {
		be = gh
		goto aj
	}
	bL = m.G1
	Fn1190(m, bL+44372, f, bL+2429)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[23])))
	if gi == 0 {
		goto f
	}
	be = gi
aj:
	ng = m.G1
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[23]))) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gj {
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gk
	if gk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
f:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[23])))
	if nm != 0 {
		goto ak
	}
	gl = -1
al:
	bM = gl
	goto k
af:
	gp = m.G1
	gq = m.G6
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.Env.PyErr_SetString(m, gr, gp+103172)
	a = m.M
	bM = -1
	goto k
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bQ + 1
am:
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[25]))) = bS
	if bS == 0 {
		e = bf
		f = 1
		goto a
	}
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[26]))) = bU
	if bU == 0 {
		e = bf
		f = 1
		goto a
	}
	bV = 0
	bg = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[23])))
	gt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[25])))
	gu = m.Env.PyObject_SetAttrString(m, gs, bg+87779, gt)
	a = m.M
	if !(bV <= gu) {
		e = bV
		f = 1
		goto a
	}
	gv = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(gv)))
	if bh&-65536 == 51314688 {
		goto an
	}
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bh)>>(uint(bW)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 44377
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi + 57446
	bX = c + 48
	gw = m.Env.PyOS_snprintf(m, bX, int32(200), bi+78798, c+bW)
	a = m.M
	bY = 1
	bj = 0
	gx = m.Env.PyErr_WarnEx(m, bj, bX, bY)
	a = m.M
	if gx < bj {
		e = bj
		f = bY
		goto a
	}
an:
	bZ = 0
	gy = m.G1
	b0 = m.Env.PyTuple_New(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[27]))) = b0
	if b0 == 0 {
		e = bZ
		f = 1
		goto a
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+106588, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[28]))) = b3
	if b3 == 0 {
		e = b1
		f = 1
		goto a
	}
	b4 = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+106588, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29]))) = b6
	if b6 == 0 {
		e = b4
		f = 1
		goto a
	}
	bk = 0
	A = m.Env.PyBytes_FromStringAndSize(m, bk, int32(5305))
	a = m.M
	if A == bk {
		e = bk
		f = 1
		goto a
	}
	aq = A + 16
	b7 = 0
	b8 = b7
	bl = b7
ao:
	gz = m.G1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+165936+bl))))
	aj = b8
	aW = gA | 65280
	Y = bl + 1
ap:
	if aW&1 == 0 {
		goto aq
	}
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+165936+Y))))
	*(*uint8)(unsafe.Add(a, uint32(aq+aj))) = uint8(gC)
	b9 = 1
	aY = aj + b9
	aZ = Y + b9
ar:
	if 5305 <= uint32(aY) {
		goto as
	}
	if aW&512 == 0 {
		b8 = aY
		bl = aZ
		goto ao
	}
	aj = aY
	aW = int32(uint32(aW) >> 1)
	Y = aZ
	goto ap
as:
	if aZ != 3418 {
		goto at
	}
	bq = 0
	br = bq
	a0 = bq
	bs = bq
au:
	gG = m.G1
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG+164944+a0))))
	cd = gH & 511
	ce = 0
	a1 = m.Env.PyUnicode_DecodeUTF8(m, aq+br, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	if a1 == ce {
		a2 = a1
		goto l
	}
	if uint32(bs) < 35 {
		a2 = a1
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a2 = gI
l:
	if a2 != 0 {
		goto av
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	e = 0
	f = 1
	goto a
aq:
	ca = Y + 2
	gD = m.G1
	cb = gD + 165936 + Y
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	bm = cc & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cb+1))))
	if cc <= -1 {
		goto aw
	}
	bn = ca
	aX = ar
	bo = bm
m:
	bp = aX + 3
	if bp == 0 {
		goto ax
	}
	base.MemoryCopy(m, aq+aj, aq+(aj-(bo+aX))+-3, bp)
ax:
	aY = bp + aj
	aZ = bn
	goto ar
aw:
	if !(base.I32_extend8_s(ar) < 0) {
		bn = ca
		aX = ar & 31
		bo = ar<<2&384 + bm
		goto m
	}
	gE = m.G1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+165936+Y+2))))
	bn = Y + 3
	aX = gF
	bo = ar<<7&16256 + bm
	goto m
n:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = gf
	f = gg
	goto a
at:
	na = m.G1
	nb = m.G6
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	m.Env.PyErr_SetString(m, nc, na+77302)
	a = m.M
	bJ = 0
	bK = 1
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gd {
		e = bJ
		f = bK
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ge
	if ge != 0 {
		e = bJ
		f = bK
		goto a
	}
	gf = bJ
	gg = bK
	goto n
ay:
	bt = ch
	a3 = -96
az:
	cj = m.G1
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(cj+165840+a3+96))))
	ck = gK & 1023
	cl = m.Env.PyBytes_FromStringAndSize(m, aq+bt, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj+912500+a3+1264))) = cl
	if cl != 0 {
		goto aA
	}
	bu = 0
	bv = 1
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		e = bu
		f = bv
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn == 0 {
		gf = bu
		gg = bv
		goto n
	}
	e = bu
	f = bv
	goto a
av:
	gJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(gJ+912500+a0+272))) = a2
	ch = br + cd
	ci = bs + 1
	if ci != 224 {
		br = ch
		a0 = a0 + 4
		bs = ci
		goto au
	}
	goto ay
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bw = 272
aC:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL+912500+bw)))
	gN = m.Env.PyObject_Hash(m, gM)
	a = m.M
	if gN == -1 {
		goto h
	}
	cr = bw + 4
	if cr != 1264 {
		bw = cr
		goto aC
	}
	cs = m.G1
	a4 = 0
	bx = cs + 913764
	by = cs + 169354
aD:
	if 10 < uint32(a4) {
		goto aE
	}
	gO = m.G1
	gP = int32(*(*int8)(unsafe.Add(a, uint32(gO+169355+a4))))
	ct = gP
aF:
	cu = m.Env.PyLong_FromLong(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx))) = cu
	if cu == 0 {
		goto h
	}
	cv = a4 + 1
	if cv != 20 {
		a4 = cv
		bx = bx + 4
		by = by + 2
		goto aD
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		goto g
	}
	gS = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = gS
	cw = 1
	as = m.Env.PyTuple_Pack(m, cw, c)
	a = m.M
	if as == 0 {
		goto aG
	}
	cx = m.G1
	cy = Fn1178(m, 0, cx+719072, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[30]))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cz {
		cB = cy
		goto aH
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cA
	if cA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[30])))
	cB = gU
aH:
	if cB != 0 {
		goto p
	}
aG:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto p
	}
	e = 1
	f = cw
	goto a
aA:
	co = a3 + 4
	if co != 0 {
		bt = bt + ck
		a3 = co
		goto az
	}
	goto aB
aE:
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(by))))
	ct = gQ
	goto aF
g:
	gc = 1
	e = gc
	f = gc
	goto a
p:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto g
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[31])))
	if gY == 0 {
		goto aJ
	}
	bz = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[23])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[32])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[33])))
	g2 = m.Env.PyObject_SetAttr(m, gZ, g0, g1)
	a = m.M
	if g2 < 0 {
		goto g
	}
aJ:
	bA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bA == 0 {
		goto g
	}
	g3 = m.G1
	g4 = m.Env.PyDict_GetItemString(m, bA, g3+44377)
	a = m.M
	if g4 != 0 {
		goto aK
	}
	cC = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[23])))
	g6 = m.Env.PyDict_SetItemString(m, bA, cC+44377, g5)
	a = m.M
	if g6 < 0 {
		goto g
	}
aK:
	C = m.G1
	g7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34]))) = g7
	bB = m.G9
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[35]))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[36]))) = bB
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37]))) = bB
	cD = C + 913488
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39]))) = C + 913644
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[40]))) = cD
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41]))) = C + 913376
	g8 = Fn1179(m)
	a = m.M
	if g8 < 0 {
		goto g
	}
	g9 = Fn1180(m)
	a = m.M
	if g9 < 0 {
		goto g
	}
	u = 1
	ha = Fn1181(m)
	a = m.M
	if !(0 <= ha) {
		e = u
		f = 1
		goto a
	}
	bC = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	nn = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = nn
	hc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hc
	ak = Fn1182(m, c+48, 4)
	a = m.M
	if ak == 0 {
		e = u
		f = 9
		goto a
	}
	cE = 0
	cF = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
	he = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[45])))
	hf = m.Env.PyDict_SetItem(m, hd, he, ak)
	a = m.M
	if cE <= hf {
		goto aL
	}
	i = 9
	j = ak
	k = cE
	l = 0
b:
	q = i
	p = j
	r = k
	s = l
	t = 0
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto q
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f5
	if f5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if r == 0 {
		aS = q
		aT = s
		aU = t
		goto i
	}
	a7 = q
	a8 = r
	a9 = s
	ba = t
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f6 {
		aS = a7
		aT = a9
		aU = ba
		goto i
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7
	if f7 != 0 {
		aS = a7
		aT = a9
		aU = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aS = a7
	aT = a9
	aU = ba
i:
	if aT == 0 {
		ah = aS
		ai = aU
		goto j
	}
	bb = aS
	bc = aT
	bd = aU
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f8 {
		ah = bb
		ai = bd
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f9
	if f9 != 0 {
		ah = bb
		ai = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	ah = bb
	ai = bd
j:
	if ai == 0 {
		e = u
		f = ah
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ga {
		e = u
		f = ah
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gb
	if gb != 0 {
		e = u
		f = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = u
	f = ah
	goto a
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH
	if cH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[46])))
	al = Fn1183(m, hh)
	a = m.M
	if al == 0 {
		e = u
		f = 16
		goto a
	}
	cI = 0
	cJ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[24])))
	hj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[46])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, al)
	a = m.M
	if !(cI <= hk) {
		i = 16
		j = al
		k = cI
		l = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	bD = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[24])))
	hm = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[47])))
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[48])))
	ho = m.Env.PyDict_SetItem(m, hl, hm, hn)
	a = m.M
	if !(0 <= ho) {
		e = u
		f = 18
		goto a
	}
	bE = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[24])))
	hq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[49])))
	hr = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[50])))
	hs = m.Env.PyDict_SetItem(m, hp, hq, hr)
	a = m.M
	if !(0 <= hs) {
		e = u
		f = 19
		goto a
	}
	bF = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[24])))
	hu = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[51])))
	hv = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[52])))
	hw = m.Env.PyDict_SetItem(m, ht, hu, hv)
	a = m.M
	if !(0 <= hw) {
		e = u
		f = 20
		goto a
	}
	o = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hA
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hE
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cM
	hF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hS
	am = Fn1182(m, c+48, 24)
	a = m.M
	if am == 0 {
		e = u
		f = 23
		goto a
	}
	cN = 0
	cO = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[24])))
	hU = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[76])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, am)
	a = m.M
	if !(cN <= hV) {
		i = 23
		j = am
		k = cN
		l = 0
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	Z = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h2
	an = Fn1182(m, c+48, 7)
	a = m.M
	if an == 0 {
		e = u
		f = 28
		goto a
	}
	cR = 0
	cS = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[24])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[84])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, an)
	a = m.M
	if !(cR <= h5) {
		i = 28
		j = an
		k = cR
		l = 0
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	g = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	if g == 0 {
		e = u
		f = 36
		goto a
	}
	cV = 0
	z = 36
	cW = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[85])))
	h7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[86])))
	h8 = m.Env.PyDict_SetItem(m, g, h6, h7)
	a = m.M
	if h8 < cV {
		w = z
		x = g
		y = cV
		goto d
	}
	cX = 0
	cY = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[87])))
	ia = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[86])))
	ib = m.Env.PyDict_SetItem(m, g, h9, ia)
	a = m.M
	if ib < cX {
		w = z
		x = g
		y = cX
		goto d
	}
	cZ = 0
	c0 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[88])))
	id = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[86])))
	ie = m.Env.PyDict_SetItem(m, g, ic, id)
	a = m.M
	if ie < cZ {
		w = z
		x = g
		y = cZ
		goto d
	}
	c1 = 0
	c2 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[89])))
	ih = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[86])))
	ii = m.Env.PyDict_SetItem(m, g, ig, ih)
	a = m.M
	if ii < c1 {
		w = z
		x = g
		y = c1
		goto d
	}
	c3 = 0
	c4 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[90])))
	ik = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	il = m.Env.PyDict_SetItem(m, g, ij, ik)
	a = m.M
	if il < c3 {
		w = z
		x = g
		y = c3
		goto d
	}
	c5 = 0
	c6 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[92])))
	in = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[93])))
	io = m.Env.PyDict_SetItem(m, g, im, in)
	a = m.M
	if io < c5 {
		w = z
		x = g
		y = c5
		goto d
	}
	c7 = 0
	c8 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[94])))
	iq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[95])))
	ir = m.Env.PyDict_SetItem(m, g, ip, iq)
	a = m.M
	if ir < c7 {
		w = z
		x = g
		y = c7
		goto d
	}
	c9 = 0
	da = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[96])))
	it = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[91])))
	iu = m.Env.PyDict_SetItem(m, g, is, it)
	a = m.M
	if iu < c9 {
		w = z
		x = g
		y = c9
		goto d
	}
	db = 0
	dc = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[97])))
	iw = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[98])))
	ix = m.Env.PyDict_SetItem(m, g, iv, iw)
	a = m.M
	if ix < db {
		w = z
		x = g
		y = db
		goto d
	}
	dd = 0
	de = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[99])))
	iz = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[95])))
	iA = m.Env.PyDict_SetItem(m, g, iy, iz)
	a = m.M
	if iA < dd {
		w = z
		x = g
		y = dd
		goto d
	}
	df = 0
	dg = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[100])))
	iC = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[101])))
	iD = m.Env.PyDict_SetItem(m, g, iB, iC)
	a = m.M
	if iD < df {
		w = z
		x = g
		y = df
		goto d
	}
	dh = 0
	di = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[102])))
	iF = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[98])))
	iG = m.Env.PyDict_SetItem(m, g, iE, iF)
	a = m.M
	if iG < dh {
		w = z
		x = g
		y = dh
		goto d
	}
	dj = 0
	dk = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[103])))
	iI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[104])))
	iJ = m.Env.PyDict_SetItem(m, g, iH, iI)
	a = m.M
	if iJ < dj {
		w = z
		x = g
		y = dj
		goto d
	}
	dl = 0
	dm = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[105])))
	iL = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[101])))
	iM = m.Env.PyDict_SetItem(m, g, iK, iL)
	a = m.M
	if iM < dl {
		w = z
		x = g
		y = dl
		goto d
	}
	dn = 0
	do = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[24])))
	iO = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[106])))
	iP = m.Env.PyDict_SetItem(m, iN, iO, g)
	a = m.M
	if iP < dn {
		w = z
		x = g
		y = dn
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	at = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[107])))
	iR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[108])))
	iS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[24])))
	iT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[109])))
	aa = Fn1184(m, at+718672, iQ, iR, iS, iT)
	a = m.M
	if aa != 0 {
		goto aO
	}
	e = u
	f = 45
	goto a
d:
	i = w
	j = x
	k = y
	l = 0
	goto b
aO:
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	dr = 0
	ds = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[24])))
	iW = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[107])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aa)
	a = m.M
	if !(dr <= iX) {
		i = 45
		j = aa
		k = dr
		l = 0
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		goto w
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	if du != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	au = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[110])))
	iZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[108])))
	i0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[24])))
	i1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[111])))
	ab = Fn1184(m, au+718688, iY, iZ, i0, i1)
	a = m.M
	if ab == 0 {
		e = u
		f = 57
		goto a
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	dv = 0
	dw = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[24])))
	i4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[110])))
	i5 = m.Env.PyDict_SetItem(m, i3, i4, ab)
	a = m.M
	if !(dv <= i5) {
		i = 57
		j = ab
		k = dv
		l = 0
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dx {
		goto x
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dy
	if dy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	av = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	i7 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[108])))
	i8 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[24])))
	i9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[112])))
	ac = Fn1184(m, av+718704, i6, i7, i8, i9)
	a = m.M
	if ac == 0 {
		e = u
		f = 183
		goto a
	}
	ja = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	dz = 0
	dA = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[24])))
	jc = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[43])))
	jd = m.Env.PyDict_SetItem(m, jb, jc, ac)
	a = m.M
	if !(dz <= jd) {
		i = 183
		j = ac
		k = dz
		l = 0
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	aw = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[42])))
	jf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[108])))
	jg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[24])))
	jh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[113])))
	ad = Fn1184(m, aw+718720, je, jf, jg, jh)
	a = m.M
	if ad == 0 {
		e = u
		f = 192
		goto a
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	dD = 0
	dE = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[24])))
	jk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[42])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, ad)
	a = m.M
	if !(dD <= jl) {
		i = 192
		j = ad
		k = dD
		l = 0
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	ax = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[44])))
	jn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[108])))
	jo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[24])))
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[114])))
	ae = Fn1184(m, ax+718736, jm, jn, jo, jp)
	a = m.M
	if ae == 0 {
		e = u
		f = 205
		goto a
	}
	jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	dH = 0
	dI = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[24])))
	js = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[44])))
	jt = m.Env.PyDict_SetItem(m, jr, js, ae)
	a = m.M
	if !(dH <= jt) {
		i = 205
		j = ae
		k = dH
		l = 0
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto A
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	dL = 0
	a5 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[27])))
	dM = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[115])))
	jv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[108])))
	jw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[116])))
	b = Fn1185(m, dL, ju, dM, dM, jv, jw)
	a = m.M
	if b == 0 {
		e = u
		f = 215
		goto a
	}
	dN = 225
	ay = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	jy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	jz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	jA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[118])))
	F = Fn1184(m, ay+718752, jx, jy, jz, jA)
	a = m.M
	if F == 0 {
		w = dN
		x = b
		y = dL
		goto d
	}
	jB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G9
	jE = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[119])))
	if jC != jD {
		goto aP
	}
	jF = m.Env.PyDict_SetItem(m, b, dO, F)
	a = m.M
	dP = jF
aQ:
	dQ = 0
	if dQ <= dP {
		goto aR
	}
	i = dN
	j = b
	k = F
	l = dQ
	goto b
aP:
	jG = m.Env.PyObject_SetItem(m, b, dO, F)
	a = m.M
	dP = jG
	goto aQ
aR:
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	dT = 246
	az = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	jI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
	jJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	jK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	G = Fn1184(m, az+718768, jH, jI, jJ, jK)
	a = m.M
	if G == 0 {
		B = dT
		goto e
	}
	jL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jN = m.G9
	jO = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[122])))
	if jM != jN {
		goto aS
	}
	jP = m.Env.PyDict_SetItem(m, b, dU, G)
	a = m.M
	dV = jP
aT:
	dW = 0
	if dV < dW {
		i = dT
		j = b
		k = G
		l = dW
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto C
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	dZ = 260
	aA = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[123])))
	jS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
	jT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	jU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[124])))
	H = Fn1184(m, aA+718784, jR, jS, jT, jU)
	a = m.M
	if H == 0 {
		B = dZ
		goto e
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = m.G9
	jY = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[125])))
	if jW != jX {
		goto aU
	}
	jZ = m.Env.PyDict_SetItem(m, b, d0, H)
	a = m.M
	d1 = jZ
aV:
	d2 = 0
	if d1 < d2 {
		i = dZ
		j = b
		k = H
		l = d2
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	d5 = 274
	aB = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[126])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[108])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[24])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[127])))
	I = Fn1184(m, aB+718800, j1, j2, j3, j4)
	a = m.M
	if I == 0 {
		B = d5
		goto e
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j7 = m.G9
	j8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[128])))
	if j6 != j7 {
		goto aW
	}
	j9 = m.Env.PyDict_SetItem(m, b, d6, I)
	a = m.M
	d7 = j9
aX:
	d8 = 0
	if d7 < d8 {
		i = d5
		j = b
		k = I
		l = d8
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	eb = 333
	aC = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[129])))
	kc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[108])))
	kd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[24])))
	ke = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[130])))
	J = Fn1184(m, aC+718816, kb, kc, kd, ke)
	a = m.M
	if J == 0 {
		B = eb
		goto e
	}
	kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kh = m.G9
	ki = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[131])))
	if kg != kh {
		goto aY
	}
	kj = m.Env.PyDict_SetItem(m, b, ec, J)
	a = m.M
	ed = kj
aZ:
	ee = 0
	if ed < ee {
		i = eb
		j = b
		k = J
		l = ee
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto F
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	eh = 365
	aD = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[132])))
	km = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	kn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[24])))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[133])))
	K = Fn1184(m, aD+718832, kl, km, kn, ko)
	a = m.M
	if K == 0 {
		B = eh
		goto e
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G9
	ks = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[134])))
	if kq != kr {
		goto a0
	}
	kt = m.Env.PyDict_SetItem(m, b, ei, K)
	a = m.M
	ej = kt
a1:
	ek = 0
	if ej < ek {
		i = eh
		j = b
		k = K
		l = ek
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < el {
		goto G
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = em
	if em != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	en = 403
	aE = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[135])))
	kw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[108])))
	kx = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[24])))
	ky = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[136])))
	L = Fn1184(m, aE+718848, kv, kw, kx, ky)
	a = m.M
	if L == 0 {
		B = en
		goto e
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kB = m.G9
	kC = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[137])))
	if kA != kB {
		goto a2
	}
	kD = m.Env.PyDict_SetItem(m, b, eo, L)
	a = m.M
	ep = kD
a3:
	eq = 0
	if ep < eq {
		i = en
		j = b
		k = L
		l = eq
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	et = 426
	aF = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[138])))
	kG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[108])))
	kH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[24])))
	kI = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[139])))
	D = Fn1184(m, aF+718864, kF, kG, kH, kI)
	a = m.M
	if D == 0 {
		B = et
		goto e
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	kK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bG
	eu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eu + 1
a4:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G9
	kN = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[141])))
	if kL != kM {
		goto a5
	}
	kO = m.Env.PyDict_SetItem(m, b, ev, D)
	a = m.M
	ew = kO
a6:
	ex = 0
	if ew < ex {
		i = et
		j = b
		k = D
		l = ex
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	eA = 463
	aG = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[142])))
	kR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[108])))
	kS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[24])))
	kT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[143])))
	N = Fn1184(m, aG+718880, kQ, kR, kS, kT)
	a = m.M
	if N == 0 {
		B = eA
		goto e
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kW = m.G9
	kX = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[144])))
	if kV != kW {
		goto a7
	}
	kY = m.Env.PyDict_SetItem(m, b, eB, N)
	a = m.M
	eC = kY
a8:
	eD = 0
	if eC < eD {
		i = eA
		j = b
		k = N
		l = eD
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto J
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eF
	if eF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	eG = 467
	aH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[145])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[24])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[146])))
	O = Fn1184(m, aH+718896, k0, k1, k2, k3)
	a = m.M
	if O == 0 {
		B = eG
		goto e
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k6 = m.G9
	k7 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[147])))
	if k5 != k6 {
		goto a9
	}
	k8 = m.Env.PyDict_SetItem(m, b, eH, O)
	a = m.M
	eI = k8
ba:
	eJ = 0
	if eI < eJ {
		i = eG
		j = b
		k = O
		l = eJ
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eK {
		goto K
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eL
	if eL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	eM = 471
	aI = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[148])))
	lb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[108])))
	lc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[24])))
	ld = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[149])))
	P = Fn1184(m, aI+718912, la, lb, lc, ld)
	a = m.M
	if P == 0 {
		B = eM
		goto e
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lg = m.G9
	lh = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[150])))
	if lf != lg {
		goto bb
	}
	li = m.Env.PyDict_SetItem(m, b, eN, P)
	a = m.M
	eO = li
bc:
	eP = 0
	if eO < eP {
		i = eM
		j = b
		k = P
		l = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eQ {
		goto L
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eR
	if eR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	eS = 475
	aJ = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[151])))
	ll = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[108])))
	lm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[24])))
	ln = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[152])))
	E = Fn1184(m, aJ+718928, lk, ll, lm, ln)
	a = m.M
	if E == 0 {
		B = eS
		goto e
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lp = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bH
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT + 1
bd:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lr = m.G9
	ls = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[154])))
	if lq != lr {
		goto be
	}
	lt = m.Env.PyDict_SetItem(m, b, eU, E)
	a = m.M
	eV = lt
bf:
	eW = 0
	if eV < eW {
		i = eS
		j = b
		k = E
		l = eW
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	eZ = 495
	aK = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[155])))
	lw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[108])))
	lx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	ly = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[156])))
	Q = Fn1184(m, aK+718944, lv, lw, lx, ly)
	a = m.M
	if Q == 0 {
		B = eZ
		goto e
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = m.G9
	lC = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[157])))
	if lA != lB {
		goto bg
	}
	lD = m.Env.PyDict_SetItem(m, b, e0, Q)
	a = m.M
	e1 = lD
bh:
	e2 = 0
	if e1 < e2 {
		i = eZ
		j = b
		k = Q
		l = e2
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto N
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	e5 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[27])))
	lG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[115])))
	e6 = 215
	lH = m.G8
	af = Fn1186(m, lH, lG, lF, b)
	a = m.M
	if af == 0 {
		B = e6
		goto e
	}
	lI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	e7 = 0
	e8 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[24])))
	lK = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[115])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, af)
	a = m.M
	if lL < e7 {
		i = e6
		j = b
		k = af
		l = e7
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e9 {
		goto O
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fa
	if fa != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
P:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[115])))
	ao = Fn1187(m, lN)
	a = m.M
	if ao != 0 {
		goto bi
	}
	e = u
	f = 518
	goto a
e:
	f3 = 0
	i = B
	j = b
	k = f3
	l = f3
	goto b
aS:
	jQ = m.Env.PyObject_SetItem(m, b, dU, G)
	a = m.M
	dV = jQ
	goto aT
aU:
	j0 = m.Env.PyObject_SetItem(m, b, d0, H)
	a = m.M
	d1 = j0
	goto aV
aW:
	ka = m.Env.PyObject_SetItem(m, b, d6, I)
	a = m.M
	d7 = ka
	goto aX
aY:
	kk = m.Env.PyObject_SetItem(m, b, ec, J)
	a = m.M
	ed = kk
	goto aZ
a0:
	ku = m.Env.PyObject_SetItem(m, b, ei, K)
	a = m.M
	ej = ku
	goto a1
a2:
	kE = m.Env.PyObject_SetItem(m, b, eo, L)
	a = m.M
	ep = kE
	goto a3
a5:
	kP = m.Env.PyObject_SetItem(m, b, ev, D)
	a = m.M
	ew = kP
	goto a6
a7:
	kZ = m.Env.PyObject_SetItem(m, b, eB, N)
	a = m.M
	eC = kZ
	goto a8
a9:
	k9 = m.Env.PyObject_SetItem(m, b, eH, O)
	a = m.M
	eI = k9
	goto ba
bb:
	lj = m.Env.PyObject_SetItem(m, b, eN, P)
	a = m.M
	eO = lj
	goto bc
be:
	lu = m.Env.PyObject_SetItem(m, b, eU, E)
	a = m.M
	eV = lu
	goto bf
bg:
	lE = m.Env.PyObject_SetItem(m, b, e0, Q)
	a = m.M
	e1 = lE
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ao
	fd = 518
	fe = 0
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		ff = 0
		q = fd
		p = ao
		r = ff
		s = ff
		t = fe
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fg {
		goto Q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fh
	if fh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fi + 1
bj:
	h = Fn1188(m, v)
	a = m.M
	if h == 0 {
		q = fd
		p = v
		r = v
		s = 0
		t = fe
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	n = Fn1189(m, h)
	a = m.M
	if n == 0 {
		a7 = 518
		a8 = v
		a9 = h
		ba = 0
		goto aM
	}
	a6 = 518
	bI = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[158])))
	lO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[108])))
	lP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[159])))
	d = Fn1185(m, n, h, fl, fl, lO, lP)
	a = m.M
	if d == 0 {
		i = a6
		j = n
		k = v
		l = h
		goto b
	}
	if h == v {
		goto bk
	}
	lQ = m.G1
	lR = m.Env.PyDict_SetItemString(m, d, lQ+88111, v)
	a = m.M
	if lR < 0 {
		q = a6
		p = n
		r = v
		s = h
		t = d
		goto c
	}
bk:
	fm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	aL = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[160])))
	lT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[108])))
	lU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[24])))
	lV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[161])))
	R = Fn1184(m, aL+718960, lS, lT, lU, lV)
	a = m.M
	if R == 0 {
		q = 520
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lY = m.G9
	lZ = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[119])))
	if lX != lY {
		goto bl
	}
	l1 = m.Env.PyDict_SetItem(m, d, fo, R)
	a = m.M
	fp = l1
bm:
	if 0 <= fp {
		goto bn
	}
	q = 520
	p = n
	r = R
	s = h
	t = d
	goto c
bl:
	l2 = m.Env.PyObject_SetItem(m, d, fo, R)
	a = m.M
	fp = l2
	goto bm
bn:
	fq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fq {
		goto T
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	aM = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[162])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[108])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[24])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[163])))
	S = Fn1184(m, aM+718976, l3, l4, l5, l6)
	a = m.M
	if S == 0 {
		q = 527
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l9 = m.G9
	ma = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[164])))
	if l8 != l9 {
		goto bo
	}
	mb = m.Env.PyDict_SetItem(m, d, fs, S)
	a = m.M
	ft = mb
bp:
	if 0 <= ft {
		goto bq
	}
	q = 527
	p = n
	r = S
	s = h
	t = d
	goto c
bo:
	mc = m.Env.PyObject_SetItem(m, d, fs, S)
	a = m.M
	ft = mc
	goto bp
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fu {
		goto U
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fv
	if fv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	aN = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[165])))
	me = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[108])))
	mf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[24])))
	mg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[166])))
	T = Fn1184(m, aN+718992, md, me, mf, mg)
	a = m.M
	if T == 0 {
		q = 530
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mj = m.G9
	mk = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[167])))
	if mi != mj {
		goto br
	}
	ml = m.Env.PyDict_SetItem(m, d, fw, T)
	a = m.M
	fx = ml
bs:
	if 0 <= fx {
		goto bt
	}
	q = 530
	p = n
	r = T
	s = h
	t = d
	goto c
br:
	mm = m.Env.PyObject_SetItem(m, d, fw, T)
	a = m.M
	fx = mm
	goto bs
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	aO = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[168])))
	mo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[108])))
	mp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[24])))
	mq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[169])))
	U = Fn1184(m, aO+719008, mn, mo, mp, mq)
	a = m.M
	if U == 0 {
		q = 539
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mt = m.G9
	mu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[170])))
	if ms != mt {
		goto bu
	}
	mv = m.Env.PyDict_SetItem(m, d, fA, U)
	a = m.M
	fB = mv
bv:
	if 0 <= fB {
		goto bw
	}
	q = 539
	p = n
	r = U
	s = h
	t = d
	goto c
bu:
	mw = m.Env.PyObject_SetItem(m, d, fA, U)
	a = m.M
	fB = mw
	goto bv
bw:
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	aP = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[171])))
	my = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[108])))
	mz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[24])))
	mA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[172])))
	V = Fn1184(m, aP+719024, mx, my, mz, mA)
	a = m.M
	if V == 0 {
		q = 546
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mD = m.G9
	mE = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[173])))
	if mC != mD {
		goto bx
	}
	mF = m.Env.PyDict_SetItem(m, d, fE, V)
	a = m.M
	fF = mF
by:
	if 0 <= fF {
		goto bz
	}
	q = 546
	p = n
	r = V
	s = h
	t = d
	goto c
bx:
	mG = m.Env.PyObject_SetItem(m, d, fE, V)
	a = m.M
	fF = mG
	goto by
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	aQ = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[174])))
	mI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[108])))
	mJ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24])))
	mK = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[175])))
	W = Fn1184(m, aQ+719040, mH, mI, mJ, mK)
	a = m.M
	if W == 0 {
		q = 554
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mN = m.G9
	mO = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[176])))
	if mM != mN {
		goto bA
	}
	mP = m.Env.PyDict_SetItem(m, d, fI, W)
	a = m.M
	fJ = mP
bB:
	if 0 <= fJ {
		goto bC
	}
	q = 554
	p = n
	r = W
	s = h
	t = d
	goto c
bA:
	mQ = m.Env.PyObject_SetItem(m, d, fI, W)
	a = m.M
	fJ = mQ
	goto bB
bC:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fK {
		goto Y
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fL
	if fL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	aR = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[177])))
	mS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[108])))
	mT = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
	mU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[178])))
	X = Fn1184(m, aR+719056, mR, mS, mT, mU)
	a = m.M
	if X == 0 {
		q = 561
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mX = m.G9
	mY = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[179])))
	if mW != mX {
		goto bD
	}
	mZ = m.Env.PyDict_SetItem(m, d, fM, X)
	a = m.M
	fN = mZ
bE:
	if 0 <= fN {
		goto bF
	}
	q = 561
	p = n
	r = X
	s = h
	t = d
	goto c
bD:
	m0 = m.Env.PyObject_SetItem(m, d, fM, X)
	a = m.M
	fN = m0
	goto bE
bF:
	fO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fO {
		goto Z
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fP
	if fP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[158])))
	ag = Fn1186(m, n, m2, h, d)
	a = m.M
	if ag == 0 {
		q = a6
		p = n
		r = 0
		s = h
		t = d
		goto c
	}
	m3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	fQ = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[24])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[158])))
	m6 = m.Env.PyDict_SetItem(m, m4, m5, ag)
	a = m.M
	if m6 < 0 {
		q = a6
		p = n
		r = ag
		s = h
		t = d
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto ab
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	if fU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fV {
		goto ac
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fW
	if fW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fX {
		goto ad
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fY
	if fY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		goto g
	}
	fZ = 0
	f0 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[24])))
	m8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[180])))
	m9 = m.Env.PyDict_SetItem(m, m7, m8, ap)
	a = m.M
	if !(fZ <= m9) {
		bb = 1
		bc = ap
		bd = fZ
		goto aN
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto f
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
ai:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh != 0 {
		goto f
	}
	ni = m.G1
	nj = m.G3
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	m.Env.PyErr_SetString(m, nk, ni+44372)
	a = m.M
	goto f
ak:
	gl = 0
	goto al
}
func Fn4602(m *base.Module) int32 {
	a := m.M
	var bY, b, az, c, Z, bZ, b0, b1, b2, aA, aa, b3, b4, b5, b6, aB int32
	var ab, b7, b8, b9, ca, aC, o, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, aD, aE, as, co, cp, cq, aF, aG, at, cr, cs, ct int32
	var aH, d, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, aI, ac, c5, c6, c7, c8, aJ, u, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, aK, P, dj, dk, dl, dm, dn int32
	var aL, ad, do, dp, dq, dr, aM, ae, ds, dt, du, dv, aN, af, dw, dx int32
	var dy, dz, aO, ag, dA, dB, dC, dD, aP, r, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, aQ, Q, dP, dQ, dR, dS, dT, aR, v, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, aS, ah, d4, d5, d6, d7, aT, s int32
	var d8, d9, ea, eb, aU, ec, ed, ee, ef, eg, eh, aV, g, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, aW, es, aX, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, aY, ai, eC, eD, eE, eF, aZ, aj, eG, eH, eI, eJ, a0 int32
	var ak, eK, eL, eM, eN, a1, al, eO, eP, eQ, eR, a2, am, eS, eT, eU int32
	var eV, a3, an, eW, eX, eY, eZ, a4, ao, e0, e1, e2, e3, a5, R, e4 int32
	var e5, e6, e7, e8, a6, G, e9, fa, fb, fc, fd, fe, a7, S, ff, fg int32
	var fh, fi, fj, a8, x, fk, fl, fm, fn, fo, fp, fq, fr, fs, a9, E int32
	var ft, fu, fv, fw, fx, fy, fz, ba, H, fA, fB, bb, fC, fD, fE, bc int32
	var T, fF, fG, fH, fI, fJ, bd, F, fK, fL, fM, fN, fO, fP, fQ, be int32
	var p, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bf, I int32
	var f4, f5, f6, f7, f8, f9, bg, y, ga, gb, gc, gd, ge, gf, gg, gh int32
	var bh, U, gi, gj, gk, gl, gm, bi, A, gn, gp, gq, gr, gs, gt, gu int32
	var gv, bj, J, gw, gx, gy, gz, gA, gB, bk, K, gC, gD, gE, gF, gG int32
	var gH, bl, w, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bm, h, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, bn, L, hd, he, hf, hg, hh, hi, bo, j, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, bp int32
	var hA, hB, hC, bq, N, hD, hE, hF, hG, hH, br, B, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, bs, V, hQ, bt, hR, hS, hT, bu, ap, hU, hV, hW int32
	var hX, bv, C, hY, hZ, h0, h1, h2, h3, h4, h5, bw, e, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, au, is, it, iu, bx, l, iv, iw, ix, iy, iz, iA, iB, iC int32
	var iD, iE, iF, iG, iH, iI, by, iJ, iK, iL, bz, O, iM, iN, iO, iP int32
	var iQ, iR, bA, t, iS, iT, iU, iV, iW, iX, iY, bB, iZ, i0, i1, bC int32
	var q, i2, i3, i4, i5, bD, av, i6, i7, i8, i9, ja, jb, bE, W, jc int32
	var jd, je, jf, jg, bF, X, jh, ji, jj, jk, jl, bG, D, jm, jn, jo int32
	var jp, bH, jq, jr, js, bI, z, jt, ju, jv, jw, jx, jy, jz, jA, jB int32
	var bJ, k, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, aw, jO int32
	var jP, jQ, jR, jS, jT, bK, i, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, bL, j4, j5, j6, bM, j7, j8, j9, ka, kb, kc, kd, bN, f, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, aq, kw, kx, ky, kz, kA, bO, Y, kB, kC, kD, kE, kF, bP, n int32
	var kG, kH, bQ, kI, kJ, kK, kL, kM, bR, kN, kO, kP, kQ, kR, bS, bT int32
	var bU, ax, bV, ay, bW, bX, ar int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ int64
	bY = m.G0
	b = bY - 672
	m.G0 = b
	az = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ar = az
		goto b
	}
	Z = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bZ
	kS = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kS
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[183])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[184])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[185])))
	aA = Fn4641(m, b+520, b+528, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[186]))) = aA
	if aA == 0 {
		goto a
	}
	aa = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b3
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kT
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[183])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[189])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[190])))
	aB = Fn4641(m, b+512, b+528, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[191]))) = aB
	if aB == 0 {
		goto a
	}
	ab = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b7
	kU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kU
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[183])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[184])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[185])))
	aC = Fn4641(m, b+504, b+528, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[194]))) = aC
	if aC == 0 {
		goto a
	}
	o = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ck
	kV = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kV
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207])))
	aD = Fn4641(m, b+496, b+528, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208]))) = aD
	if aD == 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aE
	as = m.G1
	kW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kW
	co = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[183])))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[189])))
	cq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[210])))
	aF = Fn4641(m, b+488, b+528, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[211]))) = aF
	if aF == aE {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aG
	at = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kX
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[183])))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[189])))
	ct = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[213])))
	aH = Fn4641(m, b+480, b+528, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[214]))) = aH
	if aH == aG {
		goto a
	}
	d = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cH
	kY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kY
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	kZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kZ
	aI = Fn4641(m, b+472, b+528, c4, c3, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251]))) = aI
	if aI == 0 {
		goto a
	}
	ac = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c5
	k0 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k0
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[183])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[184])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[254])))
	aJ = Fn4641(m, b+464, b+528, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[255]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = de
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	k1 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k1
	aK = Fn4641(m, b+456, b+528, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265]))) = aK
	if aK == 0 {
		goto a
	}
	P = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dk
	k2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k2
	dl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[183])))
	dm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[269])))
	aL = Fn4641(m, b+448, b+528, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[270]))) = aL
	if aL == 0 {
		goto a
	}
	ad = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = do
	k3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k3
	dp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[183])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[273])))
	aM = Fn4641(m, b+440, b+528, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[274]))) = aM
	if aM == 0 {
		goto a
	}
	ae = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ds
	k4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k4
	dt = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[183])))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[184])))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[276])))
	aN = Fn4641(m, b+432, b+528, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[277]))) = aN
	if aN == 0 {
		goto a
	}
	af = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dw
	k5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k5
	dx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[184])))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[273])))
	aO = Fn4641(m, b+424, b+528, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[279]))) = aO
	if aO == 0 {
		goto a
	}
	ag = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dA
	k6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k6
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[183])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[184])))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[282])))
	aP = Fn4641(m, b+416, b+528, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[283]))) = aP
	if aP == 0 {
		goto a
	}
	r = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[289])))
	k7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k7
	aQ = Fn4641(m, b+408, b+528, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[291]))) = aQ
	if aQ == 0 {
		goto a
	}
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dQ
	k8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k8
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[295])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[296])))
	aR = Fn4641(m, b+400, b+528, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[297]))) = aR
	if aR == 0 {
		goto a
	}
	v = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[183])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[300])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[301])))
	k9 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k9
	aS = Fn4641(m, b+392, b+528, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[303]))) = aS
	if aS == 0 {
		goto a
	}
	ah = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d4
	la = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = la
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[183])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[184])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[306])))
	aT = Fn4641(m, b+384, b+528, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[307]))) = aT
	if aT == 0 {
		goto a
	}
	s = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eb
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aU
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[310])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[311])))
	lb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lb
	aV = Fn4641(m, b+376, b+528, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[313]))) = aV
	if aV == 0 {
		goto a
	}
	g = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = er
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aW
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = es
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aX
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aW
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lc
	aY = Fn4641(m, b+368, b+528, eB, eA, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326]))) = aY
	if aY == 0 {
		goto a
	}
	ai = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eC
	ld = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ld
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[183])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[184])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[328])))
	aZ = Fn4641(m, b+360, b+528, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[329]))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eG
	le = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = le
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[183])))
	eI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[184])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[331])))
	a0 = Fn4641(m, b+352, b+528, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[332]))) = a0
	if a0 == 0 {
		goto a
	}
	ak = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eK
	lf = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lf
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[183])))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[184])))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[334])))
	a1 = Fn4641(m, b+344, b+528, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[335]))) = a1
	if a1 == 0 {
		goto a
	}
	al = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eO
	lg = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lg
	eP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[183])))
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[184])))
	eR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[337])))
	a2 = Fn4641(m, b+336, b+528, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[338]))) = a2
	if a2 == 0 {
		goto a
	}
	am = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eS
	lh = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lh
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[183])))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[184])))
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[340])))
	a3 = Fn4641(m, b+328, b+528, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[341]))) = a3
	if a3 == 0 {
		goto a
	}
	an = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eW
	li = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = li
	eX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[183])))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[184])))
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[343])))
	a4 = Fn4641(m, b+320, b+528, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[344]))) = a4
	if a4 == 0 {
		goto a
	}
	ao = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e0
	lj = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lj
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[183])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[184])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[346])))
	a5 = Fn4641(m, b+312, b+528, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[347]))) = a5
	if a5 == 0 {
		goto a
	}
	R = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e5
	lk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lk
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[183])))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[351])))
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[352])))
	a6 = Fn4641(m, b+304, b+528, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[353]))) = a6
	if a6 == 0 {
		goto a
	}
	G = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fb
	ll = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ll
	fc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[357])))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[358])))
	a7 = Fn4641(m, b+296, b+528, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[359]))) = a7
	if a7 == 0 {
		goto a
	}
	S = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fg
	lm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lm
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[183])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[362])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[363])))
	a8 = Fn4641(m, b+288, b+528, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[364]))) = a8
	if a8 == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fp
	ln = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ln
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[370])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[371])))
	a9 = Fn4641(m, b+280, b+528, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[372]))) = a9
	if a9 == 0 {
		goto a
	}
	E = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fw
	lo = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lo
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[183])))
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[377])))
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[378])))
	ba = Fn4641(m, b+272, b+528, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[379]))) = ba
	if ba == 0 {
		goto a
	}
	H = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fB
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bb
	lp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lp
	fC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[183])))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[382])))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[383])))
	bc = Fn4641(m, b+264, b+528, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[384]))) = bc
	if bc == 0 {
		goto a
	}
	T = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fG
	lq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lq
	fH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[183])))
	fI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[386])))
	fJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[387])))
	bd = Fn4641(m, b+256, b+528, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[388]))) = bd
	if bd == 0 {
		goto a
	}
	F = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fN
	lr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lr
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[183])))
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[392])))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[393])))
	be = Fn4641(m, b+248, b+528, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[394]))) = be
	if be == 0 {
		goto a
	}
	p = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f0
	ls = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ls
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[403])))
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[404])))
	bf = Fn4641(m, b+240, b+528, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[405]))) = bf
	if bf == 0 {
		goto a
	}
	I = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f6
	lt = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lt
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[409])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[410])))
	bg = Fn4641(m, b+232, b+528, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[411]))) = bg
	if bg == 0 {
		goto a
	}
	y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gd
	lu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lu
	ge = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ge
	lv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lv
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[417])))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[418])))
	bh = Fn4641(m, b+224, b+528, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[419]))) = bh
	if bh == 0 {
		goto a
	}
	U = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gj
	lw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lw
	gk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[183])))
	gl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[421])))
	gm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[422])))
	bi = Fn4641(m, b+216, b+528, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[423]))) = bi
	if bi == 0 {
		goto a
	}
	A = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gs
	lx = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lx
	gt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	gu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[425])))
	gv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[426])))
	bj = Fn4641(m, b+208, b+528, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[427]))) = bj
	if bj == 0 {
		goto a
	}
	J = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gy
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ly
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[183])))
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[431])))
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[432])))
	bk = Fn4641(m, b+200, b+528, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[433]))) = bk
	if bk == 0 {
		goto a
	}
	K = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gE
	lz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lz
	gF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	gG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[436])))
	gH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[437])))
	bl = Fn4641(m, b+192, b+528, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[438]))) = bl
	if bl == 0 {
		goto a
	}
	w = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[183])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[441])))
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[442])))
	lA = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lA
	bm = Fn4641(m, b+184, b+528, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[444]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = g5
	lB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lB
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[456])))
	hb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[457])))
	hc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	lC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lC
	bn = Fn4641(m, b+176, b+528, hc, hb, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[459]))) = bn
	if bn == 0 {
		goto a
	}
	L = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hf
	lD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lD
	hg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[183])))
	hh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[461])))
	hi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[462])))
	bo = Fn4641(m, b+168, b+528, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[463]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hz
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bp
	hA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[472])))
	hB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[473])))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	lE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lE
	bq = Fn4641(m, b+160, b+528, hC, hB, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[475]))) = bq
	if bq == 0 {
		goto a
	}
	N = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hE
	lF = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	hF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[183])))
	hG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[477])))
	hH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[478])))
	br = Fn4641(m, b+152, b+528, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[479]))) = br
	if br == 0 {
		goto a
	}
	B = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hM
	lH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	hN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[183])))
	hO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[482])))
	hP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[483])))
	bs = Fn4641(m, b+144, b+528, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[484]))) = bs
	if bs == 0 {
		goto a
	}
	V = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hQ
	bt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bt
	lI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lI
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[183])))
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[486])))
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[487])))
	bu = Fn4641(m, b+136, b+528, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[488]))) = bu
	if bu == 0 {
		goto a
	}
	ap = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hU
	lJ = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lJ
	hV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[183])))
	hW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[490])))
	hX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[491])))
	bv = Fn4641(m, b+128, b+528, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[492]))) = bv
	if bv == 0 {
		goto a
	}
	C = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h2
	lK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lK
	h3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[494])))
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[495])))
	bw = Fn4641(m, b+120, b+528, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[496]))) = bw
	if bw == 0 {
		goto a
	}
	e = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = il
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ir
	lL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = lL
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = au
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[506])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[507])))
	lM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	bx = Fn4641(m, b+112, b+528, is, it, iu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[509]))) = bx
	if bx == 0 {
		goto a
	}
	l = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = iI
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = by
	lN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lN
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	iK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[511])))
	iL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[512])))
	bz = Fn4641(m, b+104, b+528, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[513]))) = bz
	if bz == 0 {
		goto a
	}
	O = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iO
	lO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lO
	iP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[183])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[515])))
	iR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[516])))
	bA = Fn4641(m, b+96, b+528, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[517]))) = bA
	if bA == 0 {
		goto a
	}
	t = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iY
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bB
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[183])))
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[521])))
	i1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[522])))
	lP = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lP
	bC = Fn4641(m, b+88, b+528, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[524]))) = bC
	if bC == 0 {
		goto a
	}
	q = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i5
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bD
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = av
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	i7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = i8
	lQ = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lQ
	i9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[183])))
	ja = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[528])))
	jb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[529])))
	bE = Fn4641(m, b+80, b+528, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[530]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jd
	lR = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lR
	je = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[183])))
	jf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[532])))
	jg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[533])))
	bF = Fn4641(m, b+72, b+528, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[534]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ji
	lS = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lS
	jj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[183])))
	jk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[536])))
	jl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[537])))
	bG = Fn4641(m, b+64, b+528, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[538]))) = bG
	if bG == 0 {
		goto a
	}
	D = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jp
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bH
	lT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lT
	jq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[183])))
	jr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[541])))
	js = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[542])))
	bI = Fn4641(m, b+56, b+528, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[543]))) = bI
	if bI == 0 {
		goto a
	}
	z = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jy
	lU = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lU
	jz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[183])))
	jA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[545])))
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[546])))
	bJ = Fn4641(m, b+48, b+528, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[547]))) = bJ
	if bJ == 0 {
		goto a
	}
	k = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jN
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	jO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aw
	jQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aw
	jR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	jS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[556])))
	jT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[557])))
	lV = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lV
	bK = Fn4641(m, b+40, b+528, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[559]))) = bK
	if bK == 0 {
		goto a
	}
	i = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = j3
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bL
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = j6
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bM
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bL
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[565])))
	kc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[566])))
	kd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	lW = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lW
	bN = Fn4641(m, b+32, b+528, kd, kc, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[568]))) = bN
	if bN == 0 {
		goto a
	}
	f = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = kv
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = aq
	kw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[579])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[580])))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	lX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lX
	bO = Fn4641(m, b+24, b+528, kA, kz, ky, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[582]))) = bO
	if bO == 0 {
		goto a
	}
	Y = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kC
	lY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lY
	kD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[183])))
	kE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[585])))
	kF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[586])))
	bP = Fn4641(m, b+16, b+528, kD, kE, kF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[587]))) = bP
	if bP == 0 {
		goto a
	}
	n = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kH
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bQ
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kM
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bQ
	kN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kO
	lZ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lZ
	kP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[590])))
	kR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[591])))
	bS = Fn4641(m, b+8, b+528, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[592]))) = bS
	if bS == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		ar = 0
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	ax = 0
	if bU == ax {
		bX = ax
		goto c
	}
	ar = ax
b:
	m.G0 = b + 672
	return ar
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bX
	goto b
a:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		ar = az
		goto b
	}
	ay = -1
	bW = bV + ay
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		ar = ay
		goto b
	}
	bX = ay
	goto c
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k4, b, fa, k5, dR, dS, fb, k6, k7, fc, k8, fd, k9, fe, dT, la int32
	var cH, lb, lc, ld, cI, ff, fg, dU, fh, le, fi, lf, fj, I, fk, h int32
	var lg, dV, lh, bp, fl, cJ, li, lj, lk, cK, fm, fn, fo, fp, ll, lm int32
	var ln, fq, J, lo, lp, dW, dX, fr, fs, ft, fu, fv, aG, bq, fw, fx int32
	var c, fy, fz, fA, fB, dY, fC, fD, lq, lr, ls, fE, lt, fF, fG, fH int32
	var lu, fI, lv, fJ, lw, lx, aa, fK, fL, fM, fN, ly, fO, lz, fP, lA int32
	var lB, p, lC, fQ, lD, fR, dZ, lE, lF, d0, fS, lG, lH, lI, lJ, fT int32
	var fU, cL, fV, fW, fX, fY, d, lK, fZ, lL, f0, lM, lN, K, lO, f1 int32
	var lP, f2, lQ, lR, f, T, f3, f4, lS, f5, lT, f6, lU, lV, L, f7 int32
	var lW, d1, lX, br, f8, f9, lY, lZ, l4, ga, N, l5, gb, l6, gc, l7 int32
	var l8, ab, gd, cM, ge, gf, gg, d2, gh, gi, gj, gk, gl, l9, d3, ma int32
	var bs, gm, gn, mb, mc, md, gp, ac, gq, gr, gs, bt, gt, gu, d4, me int32
	var d5, bu, gv, gw, l, mf, gx, mg, d6, mh, bv, gy, gz, mi, mj, mk int32
	var gA, ad, gB, gC, gD, ml, gE, mm, gF, mn, mo, t, gG, cN, gH, mp int32
	var gI, gJ, bw, mq, mr, gK, gL, gM, gN, ae, gO, ms, bx, mt, mu, mv int32
	var mw, mx, w, gP, gQ, gR, gS, my, mz, d7, by, cO, gT, d8, gU, gV int32
	var d9, mA, mB, x, gW, gX, gY, mC, mD, mE, mF, gZ, g0, g1, g2, g3 int32
	var g4, g5, O, g6, mG, ea, mH, bz, g7, g8, mI, mJ, mK, g9, u, mL int32
	var ha, hb, hc, hd, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, U, bA int32
	var he, mW, hf, mX, hg, mY, mZ, aH, m0, m1, eb, ec, hh, hi, hj, hk int32
	var hl, bB, hm, aI, hn, q, ho, hp, hq, hr, hs, ht, hu, hv, hw, m2 int32
	var m3, hx, hy, hz, hA, cP, m4, hB, m5, ed, cQ, cR, cS, hC, bC, n int32
	var cT, af, ag, m6, m7, hD, m8, ee, hE, ef, hF, eg, hG, eh, hH, hI int32
	var m9, na, nb, hJ, hK, hL, hM, y, hN, hO, hP, P, hQ, hR, nc, ei int32
	var nd, ej, hS, hT, cU, ek, el, em, en, eo, g, ne, hU, nf, hV, ng int32
	var nh, j, hW, ni, nj, nk, nl, hX, hY, cV, hZ, ah, h0, V, bD, h1 int32
	var h2, bE, h3, ep, cW, e, h4, nm, nn, eq, bF, h5, h6, h7, h8, h9 int32
	var no, ia, np, ib, nq, ic, nr, ns, ai, cX, id, nt, nu, bG, ie, ig int32
	var ih, ii, nv, nw, z, ij, ik, il, im, nx, ny, nz, nA, in, io, ip int32
	var iq, ir, is, it, er, iu, iv, iw, nB, ix, nC, iy, nD, nE, r, nF int32
	var iz, iA, nG, iB, nH, iC, nI, nJ, aj, iD, nK, nL, iE, iF, iG, iH int32
	var iI, i, iJ, iK, nM, nN, bH, iL, iM, iN, iO, nO, nP, cY, nQ, cZ int32
	var nR, nS, c0, bI, iP, es, nT, nU, nV, Q, R, o, et, iQ, iR, nW int32
	var iS, c1, eu, W, iT, X, nX, k, iU, iV, nY, nZ, iW, iX, c2, iY int32
	var n0, iZ, ev, i0, i1, bJ, n1, n2, n3, n4, ew, i2, i3, n5, n6, n7 int32
	var c3, i4, ex, i5, i6, i7, ey, bK, bL, i8, i9, s, ja, jb, n8, ez int32
	var ak, bM, jc, n9, oa, jd, je, jf, jg, jh, v, al, ji, jj, jk, jl int32
	var ob, eA, jm, oc, od, c4, jn, oe, of, eB, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, og, jx, oh, jy, oi, oj, c5, Y, jz, ok, jA, jB, bN int32
	var jC, jD, jE, jF, jG, jH, ol, jI, jJ, om, on, oo, jK, c6, jL, aJ int32
	var aK, bO, aL, aM, aN, bP, jM, eC, eD, eE, eF, jN, jO, jP, jQ, jR int32
	var eG, eH, eI, eJ, eK, bQ, bR, bS, bT, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, c7, c8, c9, aO, j2, j3, j4, j5, Z, am, an, ao, ap int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, ku, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, kv, kw, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, kx, ky, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, kz, kA, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, kB, kC, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, aq, ce, kD, kE, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, kF, kG, ar, as, at, au, av, aw, ax, ay int32
	var az, kH, kI, A, B, C, D, E, F, G, H, dK, kJ, kK, eW, dL int32
	var dM, dN, dO, eX, eY, eZ, e0, e1, kL, cp, cq, cr, cs, ct, cu, cv int32
	var cw, kM, e2, e3, e4, e5, e6, e7, e8, e9, cx, cy, cz, cA, cB, cC int32
	var cD, cE, kN, kO, aA, aB, S, aC, aD, aE, aF, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, dP, kZ, k0, dQ, k1, k2, cF, cG int32
	var op, k3 int64
	_, _, _, _, _, _, _ = ld, lk, mq, mB, n4, n7, oo
	k4 = m.G0
	b = k4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	fa = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k5
	op = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[594])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	if l3 == 0 {
		goto Z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dR < 0 {
		goto w
	}
	if dR == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ + 25291
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ + 106588
	li = m.G16
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, cJ+105968, b+48)
	a = m.M
k:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cK == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
x:
	fo = m.G1
	Fn4640(m, fo+25264, 1577, fo+1823)
	a = m.M
	cF = 0
	cG = b
l:
	m.G0 = cG + 128
	return cF
m:
	if aD == 0 {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kP {
		goto y
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kQ
	if kQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aB == 0 {
		goto z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kR {
		goto z
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kS
	if kS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if aE == 0 {
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kV {
		goto B
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kW
	if kW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	if aC == 0 {
		goto C
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kX {
		goto C
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kY
	if kY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if dP == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+108))
	if dQ == 0 {
		cF = aA
		cG = S
		goto l
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k1 {
		cF = aA
		cG = S
		goto l
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k2
	if k2 != 0 {
		cF = aA
		cG = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	cF = aA
	cG = S
	goto l
E:
	kN = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kN {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kO
	if kO != 0 {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	aA = cy
	aB = cz
	S = cA
	aC = cB
	aD = cC
	aE = cD
	aF = cE
	goto m
ab:
	if e2 == 0 {
		aA = e3
		aB = e4
		S = e5
		aC = e6
		aD = e7
		aE = e8
		aF = e9
		goto m
	}
	cx = e2
	cy = e3
	cz = e4
	cA = e5
	cB = e6
	cC = e7
	cD = e8
	cE = e9
	goto E
c:
	kM = m.G1
	Fn4640(m, kM+25264, cv, kM+1823)
	a = m.M
	e2 = cp
	e3 = 0
	e4 = cq
	e5 = cr
	e6 = cs
	e7 = ct
	e8 = cu
	e9 = cw
	goto ab
F:
	kL = 0
	cp = eX
	cq = eY
	cr = b
	cs = kL
	ct = eZ
	cu = e0
	cv = e1
	cw = kL
	goto c
n:
	eX = dL
	eY = dM
	eZ = dN
	e0 = 0
	e1 = dO
	goto F
ac:
	eW = 0
	dL = eW
	dM = eW
	dN = eW
	dO = 1581
	goto n
G:
	lo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lp = m.G32
	if lo == lp {
		goto bv
	}
	fv = b + 116
	aG = 0
	bq = J
	fw = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	fx = 0
	c = Fn4636(m, bq, fv, fw, fx)
	a = m.M
	if aG == fx {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fA {
		goto ad
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fB
	if fB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	dY = 0
	if c != 0 {
		goto bx
	}
	fC = 0
	dL = fC
	dM = dY
	dN = fC
	dO = 1581
	goto n
by:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto bz
	}
	ll = m.G20
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fp, lm)
	a = m.M
	if ln == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	fq = Fn4647(m, dV)
	a = m.M
	if fq == 0 {
		goto ac
	}
	J = fq
	goto G
I:
	fk = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[595])))
	dV = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[585])))
	lh = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lg, dV, lh)
	a = m.M
	if bp == 0 {
		goto by
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		J = bp
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fl + 1
	J = bp
	goto G
Z:
	if l2 != 1 {
		goto bu
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	fh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fh {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fh + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	le = m.G14
	fi = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fi {
		goto bB
	}
	lf = m.G14
	*(*int32)(unsafe.Add(a, uint32(lf))) = fi + 1
bB:
	fj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fj
	I = fj
	goto I
w:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cI == 0 {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fg
	if fg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto k
aa:
	k6 = m.G1
	k7 = Fn4906(m, l3, l1+l2<<2, b+112, b+104, l2, dR, k6+25291)
	a = m.M
	if k7 < 0 {
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fc != 0 {
		dT = fc
		goto bC
	}
	k8 = m.G14
	fd = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fd {
		goto bD
	}
	k9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k9))) = fd + 1
bD:
	fe = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fe
	dT = fe
bC:
	if l2 != 0 {
		I = dT
		goto I
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if la != 0 {
		I = dT
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH + 25291
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH + 106588
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, cH+105968, b+80)
	a = m.M
	goto w
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fb + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	goto aa
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fr + 1
bF:
	fs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fs {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fs + 1
bG:
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	fv = b + 112
	aG = dX
	bq = dW
	fw = 2
	goto bw
bx:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
bH:
	lq = m.G5
	lr = m.G14
	ls = m.G26
	fE = base.B2i32(I == ls) | (base.B2i32(I == lr) | base.B2i32(I == lq))
	if fE != 1 {
		goto bI
	}
	lt = m.G26
	fH = base.B2i32(I == lt)
bJ:
	if fH == 0 {
		d = c
		goto d
	}
	lu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[267])))
	lv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fJ == 0 {
		goto bK
	}
	lw = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, h, fI)
	a = m.M
	aa = lw
bL:
	if aa != 0 {
		goto bM
	}
	kJ = dY
	kK = 1583
bN:
	dL = c
	dM = kJ
	dN = c
	dO = kK
	goto n
bI:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fF <= fG {
		fH = fG
		goto bJ
	}
	eX = c
	eY = 0
	eZ = c
	e0 = fF
	e1 = 1583
	goto F
o:
	eX = c
	eY = f
	eZ = d
	e0 = 0
	e1 = dK
	goto F
a:
	cp = A
	cq = F
	cr = B
	cs = H
	ct = C
	cu = D
	cv = E
	cw = G
	goto c
p:
	if az == 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kH {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kI
	if kI != 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = ar
	B = as
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	goto a
J:
	kF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kF {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kG
	if kG != 0 {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
	aw = cl
	ax = cm
	ay = cn
	az = co
	goto p
q:
	if aq == 0 {
		goto K
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kD {
		goto K
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kE
	if kE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	if ca == 0 {
		ar = b5
		as = b6
		at = b7
		au = b8
		av = b9
		aw = cb
		ax = cc
		ay = cd
		az = ce
		goto p
	}
	cf = b5
	cg = b6
	ch = b7
	ci = b8
	cj = b9
	ck = ca
	cl = cb
	cm = cc
	cn = cd
	co = ce
	goto J
af:
	kB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kB {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = kC
	if kC != 0 {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	b5 = dy
	b6 = dz
	b7 = dA
	b8 = dB
	b9 = dC
	ca = dD
	cb = dE
	cc = dF
	cd = dG
	aq = dI
	ce = dJ
	goto q
e:
	if bm == 0 {
		b5 = bd
		b6 = be
		b7 = bf
		b8 = bg
		b9 = bh
		ca = bi
		cb = bj
		cc = bk
		cd = bl
		aq = bn
		ce = bo
		goto q
	}
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = bh
	dD = bi
	dE = bj
	dF = bk
	dG = bl
	dH = bm
	dI = bn
	dJ = bo
	goto af
ag:
	kz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kz {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kA
	if kA != 0 {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	bd = c
	be = b
	bf = do
	bg = dp
	bh = dq
	bi = dr
	bj = ds
	bk = dt
	bl = du
	bm = dv
	bn = dw
	bo = dx
	goto e
r:
	if bU == 0 {
		bd = c
		be = b
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b4
		goto e
	}
	dn = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
	ds = bZ
	dt = b0
	du = b1
	dv = b2
	dw = b3
	dx = b4
	goto ag
s:
	kx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kx {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ky
	if ky != 0 {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	bU = a2
	bV = a3
	bW = a4
	bX = a5
	bY = a6
	bZ = a7
	b0 = a8
	b1 = a9
	b2 = ba
	b3 = bb
	b4 = bc
	goto r
f:
	if aP == 0 {
		bU = aQ
		bV = aR
		bW = aS
		bX = aT
		bY = aU
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = aY
		b3 = aZ
		b4 = a0
		goto r
	}
	a1 = aP
	a2 = aQ
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aU
	a7 = aV
	a8 = aW
	a9 = aX
	ba = aY
	bb = aZ
	bc = a0
	goto s
ah:
	kv = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kv {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kw
	if kw != 0 {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	aP = db
	aQ = dc
	aR = dd
	aS = de
	aT = df
	aU = dg
	aV = dh
	aW = di
	aX = dj
	aY = dk
	aZ = dl
	a0 = dm
	goto f
L:
	eV = 0
	da = eL
	db = eM
	dc = eN
	dd = eO
	de = eP
	df = eQ
	dg = eV
	dh = eR
	di = eS
	dj = eT
	dk = eU
	dl = eV
	dm = eV
	goto ah
ai:
	eL = km
	eM = kn
	eN = ko
	eO = kp
	eP = kq
	eQ = kr
	eR = ks
	eS = kt
	eT = ku
	eU = 0
	goto L
aj:
	km = ke
	kn = kf
	ko = 0
	kp = kg
	kq = kh
	kr = ki
	ks = kj
	kt = kk
	ku = kl
	goto ai
ak:
	kd = 0
	ke = j7
	kf = kd
	kg = j8
	kh = j9
	ki = ka
	kj = kb
	kk = kc
	kl = kd
	goto aj
b:
	j6 = 0
	j7 = am
	j8 = an
	j9 = j6
	ka = ao
	kb = ap
	kc = j6
	goto ak
d:
	lK = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[465])))
	lL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if f0 == 0 {
		goto bO
	}
	lM = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, h, fZ)
	a = m.M
	K = lM
bP:
	if K != 0 {
		goto bQ
	}
	dL = c
	dM = dY
	dN = d
	dO = 1585
	goto n
bK:
	lx = m.Env.PyObject_GetAttr(m, h, fI)
	a = m.M
	aa = lx
	goto bL
bM:
	fK = 0
	fL = Fn4921(m, c, aa)
	a = m.M
	if !(fK <= fL) {
		am = aa
		an = c
		ao = 1583
		ap = fK
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fM {
		goto al
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fN
	if fN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if fL == 0 {
		d = c
		goto d
	}
	ly = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[596])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fP == 0 {
		goto bR
	}
	lA = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	p = lA
bS:
	if p != 0 {
		goto bT
	}
	kJ = 0
	kK = 1584
	goto bN
bR:
	lB = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	p = lB
	goto bS
bT:
	lC = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[597])))
	lD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lD)+64))
	if fR == 0 {
		goto bU
	}
	dZ = 1584
	lE = m.G1
	lF = m.Env.Py_EnterRecursiveCall(m, lE+14034)
	a = m.M
	if lF == 0 {
		goto bV
	}
	am = p
	an = c
	ao = dZ
	ap = 0
	goto b
am:
	fV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fV {
		goto an
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fW
	if fW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		d = cL
		goto d
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	if fY != 0 {
		d = cL
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = cL
	goto d
bU:
	fT = 0
	fU = m.Env.PyObject_Call(m, p, fQ, fT)
	a = m.M
	if fU != 0 {
		cL = fU
		goto am
	}
	am = p
	an = c
	ao = 1584
	ap = fT
	goto b
bV:
	d0 = 0
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, p, fQ, d0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fS != 0 {
		cL = fS
		goto am
	}
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG != 0 {
		am = p
		an = c
		ao = dZ
		ap = d0
		goto b
	}
	lH = m.G1
	lI = m.G24
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+52893)
	a = m.M
	am = p
	an = c
	ao = dZ
	ap = d0
	goto b
bO:
	lN = m.Env.PyObject_GetAttr(m, h, fZ)
	a = m.M
	K = lN
	goto bP
bQ:
	lO = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[471])))
	lP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if f2 == 0 {
		goto bW
	}
	lQ = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, K, f1)
	a = m.M
	f = lQ
bX:
	if f != 0 {
		goto bY
	}
	T = 0
	dn = K
	do = d
	dp = T
	dq = 1585
	dr = T
	ds = T
	dt = T
	du = T
	dv = T
	dw = T
	dx = T
	goto ag
bW:
	lR = m.Env.PyObject_GetAttr(m, K, f1)
	a = m.M
	f = lR
	goto bX
bY:
	f3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	lS = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[465])))
	lT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if f6 == 0 {
		goto bZ
	}
	lU = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, h, f5)
	a = m.M
	L = lU
b0:
	if L != 0 {
		goto b1
	}
	dK = 1586
	goto o
bZ:
	lV = m.Env.PyObject_GetAttr(m, h, f5)
	a = m.M
	L = lV
	goto b0
b1:
	f7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[595])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[598])))
	lX = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lW, d1, lX)
	a = m.M
	if br == 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		N = br
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f8 + 1
	N = br
ap:
	l5 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[599])))
	l6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gc == 0 {
		goto b3
	}
	l7 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, N, gb)
	a = m.M
	ab = l7
b4:
	gd = 1586
	if ab != 0 {
		goto b5
	}
	cM = 0
	km = L
	kn = cM
	ko = N
	kp = d
	kq = cM
	kr = gd
	ks = f
	kt = cM
	ku = cM
	goto ai
aq:
	am = L
	an = d
	ao = 1586
	ap = f
	goto b
b2:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto b6
	}
	lY = m.G20
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, f9, lZ)
	a = m.M
	if l4 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ga = Fn4647(m, d1)
	a = m.M
	if ga == 0 {
		goto aq
	}
	N = ga
	goto ap
b3:
	l8 = m.Env.PyObject_GetAttr(m, N, gb)
	a = m.M
	ab = l8
	goto b4
b5:
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	gg = m.Env.PyObject_IsInstance(m, L, ab)
	a = m.M
	if gg == -1 {
		d2 = 0
		ke = L
		kf = ab
		kg = d
		kh = d2
		ki = gd
		kj = f
		kk = d2
		kl = d2
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gh {
		goto as
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gi
	if gi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gj {
		goto at
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gk
	if gk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	if gg != 0 {
		goto au
	}
	gl = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[595])))
	d3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[600])))
	ma = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, l9, d3, ma)
	a = m.M
	if bs == 0 {
		goto b7
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gm {
		ac = bs
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gm + 1
	ac = bs
av:
	gq = m.Env.PyObject_IsInstance(m, f, ac)
	a = m.M
	if gq != -1 {
		goto b8
	}
	j4 = ac
	j5 = 1586
b9:
	Z = 0
	a1 = j4
	a2 = Z
	a3 = d
	a4 = Z
	a5 = j5
	a6 = Z
	a7 = f
	a8 = Z
	a9 = Z
	ba = Z
	bb = Z
	bc = Z
	goto s
aw:
	dK = 1587
	goto o
ca:
	bu = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bu != 0 {
		goto cb
	}
	dK = 1590
	goto o
au:
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt != 0 {
		goto cc
	}
	dK = 1589
	goto o
b7:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cd
	}
	mb = m.G20
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, gn, mc)
	a = m.M
	if md == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	gp = Fn4647(m, d3)
	a = m.M
	if gp == 0 {
		goto aw
	}
	ac = gp
	goto av
b8:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	if gq == 0 {
		goto ca
	}
	goto au
cc:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = c
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gu + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = d
	d4 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d4 == 0 {
		j4 = bt
		j5 = 1589
		goto b9
	}
	me = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	*(*int32)(unsafe.Add(a, uint32(me))) = bt
	d5 = 0
	cx = c
	cy = d4
	cz = f
	cA = b
	cB = d5
	cC = d
	cD = d5
	cE = d5
	goto E
cb:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gv + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gw + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = d
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l == 0 {
		am = bu
		an = d
		ao = 1590
		ap = f
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mf))) = bu
	gx = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[595])))
	d6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[601])))
	mh = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mg, d6, mh)
	a = m.M
	if bv == 0 {
		goto ci
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gy {
		ad = bv
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gy + 1
	ad = bv
ay:
	gB = m.Env.PyObject_IsInstance(m, f, ad)
	a = m.M
	if gB != -1 {
		goto cj
	}
	c7 = ad
	c8 = 1591
	c9 = 0
M:
	aO = 0
	a1 = c7
	a2 = aO
	a3 = d
	a4 = l
	a5 = c8
	a6 = aO
	a7 = f
	a8 = aO
	a9 = aO
	ba = aO
	bb = aO
	bc = c9
	goto s
az:
	j3 = 0
	cp = c
	cq = f
	cr = b
	cs = j3
	ct = d
	cu = l
	cv = j2
	cw = j3
	goto c
aA:
	j2 = 1591
	goto az
ci:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto ck
	}
	mi = m.G20
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, gz, mj)
	a = m.M
	if mk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gA = Fn4647(m, d6)
	a = m.M
	if gA == 0 {
		goto aA
	}
	ad = gA
	goto ay
cj:
	gC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gC {
		goto aB
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gD
	if gD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	if gB == 0 {
		g = l
		goto aC
	}
	ml = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[518])))
	mm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gF == 0 {
		goto cl
	}
	mn = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, f, gE)
	a = m.M
	t = mn
cm:
	if t != 0 {
		goto cn
	}
	j2 = 1592
	goto az
aD:
	cx = c
	cy = l
	cz = f
	cA = b
	cB = 0
	cC = d
	cD = l
	cE = 0
	goto E
aE:
	j1 = 0
	aP = jT
	aQ = jU
	aR = d
	aS = jV
	aT = jW
	aU = j1
	aV = f
	aW = jX
	aX = jY
	aY = jZ
	aZ = j0
	a0 = j1
	goto f
g:
	Fn4597(m, bQ)
	a = m.M
	jS = 0
	jT = O
	jU = jS
	jV = l
	jW = bR
	jX = g5
	jY = jS
	jZ = bS
	j0 = bT
	goto aE
N:
	eK = 0
	bQ = eK
	bR = eJ
	bS = eK
	bT = eK
	goto g
aF:
	eJ = 1596
	goto N
aG:
	cp = c
	cq = f
	cr = b
	cs = hW
	ct = d
	cu = g
	cv = 1598
	cw = 0
	goto c
O:
	cp = c
	cq = f
	cr = b
	cs = eH
	ct = d
	cu = g
	cv = eI
	cw = e
	goto c
aH:
	eG = 0
	a1 = jN
	a2 = eG
	a3 = d
	a4 = g
	a5 = jO
	a6 = jP
	a7 = f
	a8 = e
	a9 = jQ
	ba = eG
	bb = eG
	bc = jR
	goto s
P:
	jN = eC
	jO = eD
	jP = 0
	jQ = eE
	jR = eF
	goto aH
h:
	Fn4597(m, bO)
	a = m.M
	Fn4597(m, bP)
	a = m.M
	jM = 1607
	if aJ == 0 {
		aP = o
		aQ = aK
		aR = d
		aS = g
		aT = jM
		aU = Q
		aV = f
		aW = e
		aX = i
		aY = aL
		aZ = aM
		a0 = aN
		goto f
	}
	da = aJ
	db = o
	dc = aK
	dd = d
	de = g
	df = jM
	dg = Q
	dh = f
	di = e
	dj = i
	dk = aL
	dl = aM
	dm = aN
	goto ah
t:
	jL = 0
	aJ = k
	aK = jL
	bO = W
	aL = g
	aM = jL
	aN = c6
	bP = X
	goto h
aI:
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto aJ
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	ol = Fn4911(m)
	a = m.M
	if ol != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	jI = m.G1
	if ak != 0 {
		goto cp
	}
	jJ = 29034
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jI + jJ
	om = m.G34
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, jI+55203, b+32)
	a = m.M
co:
	jK = 0
	aJ = jK
	aK = jK
	bO = W
	aL = g
	aM = ak
	aN = 0
	bP = X
	goto h
aK:
	e2 = c
	e3 = jD
	e4 = f
	e5 = b
	e6 = jE
	e7 = d
	e8 = g
	e9 = e
	goto ab
i:
	jC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jC + 1
cr:
	jD = g
	jE = bN
	goto aK
aL:
	nB = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[267])))
	nC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if iy == 0 {
		goto cs
	}
	nD = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, h, ix)
	a = m.M
	r = nD
ct:
	if r != 0 {
		goto cu
	}
	eH = eq
	eI = 1602
	goto O
aM:
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iv {
		goto aN
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iw
	if iw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	if iu != 0 {
		goto aL
	}
	bN = 0
	goto i
aO:
	er = 0
	jT = ip
	jU = er
	jV = iq
	jW = ir
	jX = is
	jY = it
	jZ = er
	j0 = er
	goto aE
aC:
	ne = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[572])))
	nf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hV == 0 {
		goto cv
	}
	ng = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, h, hU)
	a = m.M
	j = ng
cw:
	hW = 0
	if j == hW {
		goto aG
	}
	ni = m.G26
	if j == ni {
		goto aP
	}
	nj = m.G14
	if j == nj {
		goto aP
	}
	nk = m.G5
	if j != nk {
		goto cx
	}
aP:
	nl = m.G26
	hZ = base.B2i32(j == nl)
cy:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if hZ != 0 {
		goto cz
	}
	if 1073741823 < ah {
		goto aQ
	}
	h0 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto aG
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if bD <= 1073741823 {
		goto cA
	}
	e = V
j:
	h4 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	eq = 0
	bF = m.Env.PyObject_VectorcallMethod(m, nn, b+112, int32(-2147483646), eq)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	h7 = 1599
	if bF == 0 {
		eH = eq
		eI = h7
		goto O
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h8 {
		goto aS
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h9
	if h9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aS:
	no = m.G14
	if bF == no {
		goto aL
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ia + 1
cB:
	np = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[603])))
	nq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ic == 0 {
		goto cC
	}
	nr = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, e, ib)
	a = m.M
	ai = nr
cD:
	if ai != 0 {
		goto cE
	}
	cX = 0
	dy = c
	dz = b
	dA = d
	dB = g
	dC = 1600
	dD = cX
	dE = f
	dF = e
	dG = cX
	dH = e
	dI = cX
	dJ = cX
	goto af
cl:
	mo = m.Env.PyObject_GetAttr(m, f, gE)
	a = m.M
	t = mo
	goto cm
cn:
	gG = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[604])))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[605])))
	if gH < 1 {
		goto aT
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if mp != 16 {
		goto aT
	}
	gI = m.G1
	gJ = gH + -1
	*(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[605]))) = gJ
	bw = *(*int32)(unsafe.Add(a, uint32(gI+940788+gJ<<2)+uint32(_consts[606])))
	k3 = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = k3
	*(*int64)(unsafe.Add(a, uint32(bw))) = k3
	mq = m.Env.PyObject_Init(m, bw, cN)
	a = m.M
	m.Env.PyObject_GC_Track(m, bw)
	a = m.M
	ae = bw
cF:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	gO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gO + 1
cG:
	ms = m.G2
	bx = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[607])))
	mu = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[347])))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[184])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[608])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[609])))
	w = Fn4923(m, mt, ms+2555, mu, ae, mv, mw, mx)
	a = m.M
	if w == 0 {
		by = ae
		goto Q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gP {
		goto aU
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gQ
	if gQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(w)+60)))
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(mz)
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d7
	if my == d7 {
		goto cH
	}
	Fn4657(m, w)
	a = m.M
	gW = d7
cI:
	j7 = w
	j8 = d
	j9 = l
	ka = 1592
	kb = f
	kc = gW
	goto ak
cJ:
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gX {
		goto aW
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gY
	if gY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	mC = m.G26
	if x == mC {
		goto aX
	}
	mD = m.G14
	if x == mD {
		goto aX
	}
	mE = m.G5
	if x != mE {
		goto cK
	}
aX:
	mF = m.G26
	g1 = base.B2i32(x == mF)
cL:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g2 {
		goto aY
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g3
	if g3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aY:
	if g1 == 0 {
		goto cM
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g4 + 1
	goto aD
cH:
	d9 = 0
	mA = m.G5
	mB = Fn4660(m, w, mA, b+112, d9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(d9)
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x != 0 {
		goto cJ
	}
	gW = d9
	goto cI
Q:
	cO = 1592
	gT = m.G1
	Fn4640(m, gT+34693, cO, gT+1823)
	a = m.M
	d8 = 0
	gU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gU {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gV
	if gV != 0 {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	c7 = t
	c8 = cO
	c9 = d8
	goto M
aT:
	mr = *(*int32)(unsafe.Add(a, uint32(cN)+152))
	gK = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, cN, 0)
	a = m.M
	if gK != 0 {
		ae = gK
		goto cF
	}
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		by = gL
		goto Q
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	by = gN
	goto Q
cK:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto cL
	}
	ip = x
	iq = l
	ir = 1592
	is = gZ
	it = 0
	goto aO
cM:
	g5 = 0
	O = m.Env.PyList_New(m, g5)
	a = m.M
	if O == 0 {
		eJ = 1595
		goto N
	}
	g6 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[595])))
	ea = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[610])))
	mH = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mG, ea, mH)
	a = m.M
	if bz == 0 {
		goto cN
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g7 {
		u = bz
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g7 + 1
	u = bz
aZ:
	mL = m.G11
	ha = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+52))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+56))
	if hc == 0 {
		goto a0
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	if hd == 0 {
		goto a0
	}
	mM = m.G33
	mN = m.G11
	mO = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, mN, mM)
	a = m.M
	U = mO
a1:
	bA = 1596
	if U != 0 {
		goto cO
	}
	he = 0
	bQ = he
	bR = bA
	bS = u
	bT = he
	goto g
cN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto cP
	}
	mI = m.G20
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, g8, mJ)
	a = m.M
	if mK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	g9 = Fn4647(m, ea)
	a = m.M
	if g9 == 0 {
		goto aF
	}
	u = g9
	goto aZ
a0:
	if hb == 0 {
		goto cQ
	}
	mP = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	if mP != 0 {
		mQ = m.G33
		mR = m.G11
		mS = Fn4953(m, mR, mQ)
		a = m.M
		U = mS
		goto a1
	}
cQ:
	mT = m.G33
	mU = m.G11
	mV = Fn4954(m, mU, mT)
	a = m.M
	U = mV
	goto a1
cO:
	mW = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[518])))
	mX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hg == 0 {
		goto cR
	}
	mY = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, f, hf)
	a = m.M
	aH = mY
cS:
	if aH != 0 {
		goto cT
	}
	bQ = 0
	bR = bA
	bS = u
	bT = U
	goto g
cR:
	mZ = m.Env.PyObject_GetAttr(m, f, hf)
	a = m.M
	aH = mZ
	goto cS
cT:
	m0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m1 = m.G32
	if m0 == m1 {
		goto cU
	}
	hl = b + 116
	bB = u
	hm = -2147483646
	aI = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	hn = 0
	q = Fn4636(m, bB, hl, hm, hn)
	a = m.M
	if aI == hn {
		goto R
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ho {
		goto R
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hp
	if hp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	hq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a2:
	hs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hs {
		goto a3
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ht
	if ht != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	hu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a4:
	if q == 0 {
		eJ = bA
		goto N
	}
	hw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m2 = m.G11
	if hw == m2 {
		goto cW
	}
	m3 = m.G13
	if hw != m3 {
		goto cX
	}
cW:
	hx = *(*int32)(unsafe.Add(a, uint32(q)))
	if hx <= 1073741823 {
		goto cY
	}
	bC = 0
	n = q
	cT = 0
S:
	af = 0
	ag = cT
cZ:
	if bC != 0 {
		goto c0
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m7 = m.G11
	hD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if m6 != m7 {
		goto c1
	}
	if hD <= ag {
		goto u
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(m8+ag<<2)))
	hE = *(*int32)(unsafe.Add(a, uint32(ee)))
	if hE < 1073741824 {
		eg = ee
		hG = hE
		goto a5
	}
	eh = ee
a6:
	y = eh
	hN = ag + 1
c2:
	if af == 0 {
		goto T
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto T
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hP
	if hP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
T:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto c3
	}
	bQ = y
	bR = bA
	bS = n
	bT = 0
	goto g
cU:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hh + 1
c4:
	hi = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hi {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hi + 1
c5:
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	hl = b + 112
	bB = eb
	hm = 3
	aI = ec
	goto cV
U:
	Fn4597(m, el)
	a = m.M
	eo = 0
	eL = ek
	eM = O
	eN = eo
	eO = d
	eP = l
	eQ = em
	eR = f
	eS = eo
	eT = eo
	eU = en
	goto L
a8:
	if 1073741823 < ed {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	hC = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hC
	if hC != 0 {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bC = cQ
	n = cR
	cT = cS
	goto S
cX:
	hA = 0
	cP = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if cP != 0 {
		goto c6
	}
	ek = q
	el = hA
	em = 1596
	en = 0
	goto U
cY:
	hy = hx + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hy
	hz = 0
	ed = hy
	cQ = hz
	cR = q
	cS = hz
	goto a8
c6:
	m4 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m4)+112))
	if hB == 0 {
		ek = q
		el = hA
		em = 1596
		en = cP
		goto U
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(q)))
	ed = m5
	cQ = hB
	cR = cP
	cS = -1
	goto a8
c7:
	ek = P
	el = y
	em = 1595
	en = n
	goto U
u:
	hJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hJ {
		goto a9
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hK
	if hK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a9:
	Fn4597(m, af)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		goto ba
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ba:
	g = O
	goto aC
c0:
	hH = m.T0[bC].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if hH != 0 {
		y = hH
		hN = ag
		goto c2
	}
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto u
	}
	m9 = m.G15
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = Fn4675(m, hI, na)
	a = m.M
	if nb != 0 {
		goto c8
	}
	bQ = af
	bR = bA
	bS = n
	bT = 0
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(eg))) = hG + 1
	eh = eg
	goto a6
c1:
	if hD <= ag {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n+16+ag<<2)))
	hF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hF {
		eh = ef
		goto a6
	}
	eg = ef
	hG = hF
	goto a5
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
c3:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hQ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hQ + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = y
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hR + 1
da:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = y
	nc = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if nc <= ei {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ei + 1
	nd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(nd+ei<<2))) = P
	cU = 0
V:
	if cU == 0 {
		af = y
		ag = hN
		goto cZ
	}
	goto c7
db:
	ej = m.Env.PyList_Append(m, O, P)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hS {
		cU = ej
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hT
	if hT != 0 {
		cU = ej
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	cU = ej
	goto V
cv:
	nh = m.Env.PyObject_GetAttr(m, h, hU)
	a = m.M
	j = nh
	goto cw
cx:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto cy
	}
	cV = 0
	bd = c
	be = b
	bf = d
	bg = g
	bh = 1598
	bi = cV
	bj = f
	bk = hX
	bl = cV
	bm = j
	bn = cV
	bo = cV
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(cW))) = ep
	e = cW
	goto j
bb:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if h3 <= 1073741823 {
		goto dc
	}
	e = bE
	goto j
cA:
	h2 = bD + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = h2
	if bD != 1073741823 {
		goto dd
	}
	e = V
	goto j
cz:
	if !(ah <= 1073741823) {
		e = j
		goto j
	}
	h1 = ah + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if ah == 1073741823 {
		e = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah == 0 {
		bE = j
		goto bb
	}
	ep = h1
	cW = j
	goto W
dd:
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		ep = h2
		cW = V
		goto W
	}
	bE = V
	goto bb
dc:
	ep = h3 + 1
	cW = bE
	goto W
cC:
	ns = m.Env.PyObject_GetAttr(m, e, ib)
	a = m.M
	ai = ns
	goto cD
cE:
	id = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[611])))
	bG = Fn4678(m, ai, nu, id)
	a = m.M
	if bG == 0 {
		ie = 0
		eL = ai
		eM = ie
		eN = ie
		eO = d
		eP = g
		eQ = 1600
		eR = f
		eS = e
		eT = id
		eU = e
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ig {
		goto bc
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ih
	if ih != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	ii = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	z = m.Env.PyObject_VectorcallMethod(m, nw, b+112, int32(-2147483645), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ij {
		goto bd
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ik
	if ik != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	il = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < il {
		goto be
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = im
	if im != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
be:
	if z == 0 {
		eH = 0
		eI = h7
		goto O
	}
	nx = m.G26
	if z == nx {
		goto bf
	}
	ny = m.G14
	if z == ny {
		goto bf
	}
	nz = m.G5
	if z != nz {
		goto de
	}
bf:
	nA = m.G26
	iu = base.B2i32(z == nA)
	goto aM
de:
	in = 0
	io = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if in <= io {
		iu = io
		goto aM
	}
	ip = z
	iq = g
	ir = 1599
	is = e
	it = in
	goto aO
cs:
	nE = m.Env.PyObject_GetAttr(m, h, ix)
	a = m.M
	r = nE
	goto ct
cu:
	if fE == 0 {
		goto df
	}
	nF = m.G26
	iA = base.B2i32(I == nF)
dg:
	if iA == 0 {
		i = r
		goto bg
	}
	nG = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[596])))
	nH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if iC == 0 {
		goto dh
	}
	nI = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, r, iB)
	a = m.M
	aj = nI
di:
	if aj != 0 {
		goto dj
	}
	A = c
	B = b
	C = d
	D = g
	E = 1604
	F = f
	G = e
	H = r
	goto a
df:
	iz = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= iz {
		iA = iz
		goto dg
	}
	A = c
	B = b
	C = d
	D = g
	E = 1603
	F = f
	G = e
	H = r
	goto a
bg:
	iJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ + 1
dk:
	iK = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, nN, b+112, int32(-2147483646), int32(0))
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iL {
		goto bh
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iM
	if iM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bh:
	if bH != 0 {
		goto dl
	}
	A = c
	B = b
	C = d
	D = g
	E = 1605
	F = f
	G = e
	H = i
	goto a
dh:
	nJ = m.Env.PyObject_GetAttr(m, r, iB)
	a = m.M
	aj = nJ
	goto di
dj:
	iD = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[597])))
	iE = Fn4678(m, aj, nL, iD)
	a = m.M
	if iE == 0 {
		eC = aj
		eD = 1604
		eE = r
		eF = iD
		goto P
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iF {
		goto bi
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iG
	if iG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bi:
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bj:
	i = iE
	goto bg
dl:
	iN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iN {
		goto bk
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iO
	if iO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bk:
	nO = m.G14
	nP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[267])))
	nQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if bH != nO {
		goto dm
	}
	if cZ == 0 {
		goto dn
	}
	nR = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	c0 = nR
do:
	if c0 != 0 {
		goto dp
	}
	A = c
	B = b
	C = d
	D = g
	E = 1606
	F = f
	G = e
	H = i
	goto a
dm:
	if cZ == 0 {
		goto dq
	}
	nU = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	Q = nU
dr:
	if Q != 0 {
		goto ds
	}
	A = c
	B = b
	C = d
	D = g
	E = 1607
	F = f
	G = e
	H = i
	goto a
dn:
	nS = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	c0 = nS
	goto do
dp:
	bI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bI == 0 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1606
		ck = c0
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = c0
	iP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iP {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iP + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = i
	es = m.Env.PyList_New(m, int32(1))
	a = m.M
	if es == 0 {
		eC = bI
		eD = 1606
		eE = i
		eF = 0
		goto P
	}
	nT = *(*int32)(unsafe.Add(a, uint32(es)+12))
	*(*int32)(unsafe.Add(a, uint32(nT))) = bI
	jD = es
	jE = i
	goto aK
dq:
	nV = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	Q = nV
	goto dr
ds:
	R = 0
	o = m.Env.PyList_New(m, R)
	a = m.M
	if o == R {
		aJ = R
		aK = R
		bO = R
		aL = R
		aM = R
		aN = R
		bP = R
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		iR = et
		goto du
	}
	iQ = et + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = iQ
	iR = iQ
du:
	nW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= nW {
		goto dv
	}
	iS = 0
	eB = iR
	jo = iS
	jp = iS
dw:
	if 1073741823 < eB {
		goto bl
	}
	jq = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jq
	if jq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bl:
	Fn4597(m, jp)
	a = m.M
	Fn4597(m, jo)
	a = m.M
	jr = 0
	js = m.Env.PySequence_Contains(m, o, Q)
	a = m.M
	if jr <= js {
		goto dx
	}
	jN = o
	jO = 1607
	jP = Q
	jQ = i
	jR = jr
	goto aH
dv:
	c1 = 0
	eu = c1
	W = c1
	iT = c1
	X = c1
dy:
	nX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = *(*int32)(unsafe.Add(a, uint32(nX+eu)))
	iU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iU {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iU + 1
dz:
	iV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nY = m.G13
	if iV == nY {
		goto dA
	}
	nZ = m.G11
	if iV != nZ {
		goto dB
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iW != 2 {
		bJ = iW
		goto bm
	}
	iX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iY {
		iZ = iX
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = iY + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iZ = n0
dC:
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if i0 <= 1073741823 {
		i6 = c2
		i7 = i0
		ey = ev
		goto bn
	}
	bK = c2
	bL = ev
bo:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i8 {
		v = bK
		al = bL
		goto v
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i9
	if i9 == 0 {
		jf = k
		jg = bK
		jh = bL
		goto bp
	}
	v = bK
	al = bL
v:
	if X == 0 {
		goto X
	}
	ji = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ji {
		goto X
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jj
	if jj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	if W == 0 {
		goto Y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	ob = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ob <= eA {
		goto dD
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jm {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jm + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eA + 1
	oc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(oc+eA<<2))) = v
dF:
	jn = iT + 1
	oe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jn < oe {
		eu = eu + 4
		W = al
		iT = jn
		X = v
		goto dy
	}
	of = *(*int32)(unsafe.Add(a, uint32(g)))
	eB = of
	jo = v
	jp = al
	goto dw
bp:
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
	v = jg
	al = jh
	goto v
dB:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if s != 0 {
		goto dG
	}
	c6 = 0
	goto t
bn:
	*(*int32)(unsafe.Add(a, uint32(ey))) = i7 + 1
	bK = i6
	bL = ey
	goto bo
dH:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i4 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i4 + 1
dI:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741824 <= i5 {
		bK = c3
		bL = ex
		goto bo
	}
	i6 = c3
	i7 = i5
	ey = ex
	goto bn
bm:
	if bJ < 3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n1 = m.G1
	n2 = m.G34
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_Format(m, n3, n1+106052, b)
	a = m.M
	c6 = 0
	goto t
dA:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i1 == 2 {
		goto dH
	}
	bJ = i1
	goto bm
dJ:
	ew = 0
	if bJ < ew {
		c6 = ew
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	i2 = m.G1
	if bJ == 1 {
		goto dK
	}
	i3 = 29034
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2 + i3
	n5 = m.G34
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, i2+55203, b+16)
	a = m.M
	c6 = ew
	goto t
dK:
	i3 = 106588
	goto dL
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ja {
		goto bq
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jb
	if jb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bq:
	n8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(n8)+112))
	ak = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ak == 0 {
		jF = 0
		goto aI
	}
	bM = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bM == 0 {
		jF = 1
		goto aI
	}
	jc = 0
	n9 = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	oa = Fn4914(m, n9, 2)
	a = m.M
	if !(jc <= oa) {
		aJ = jc
		aK = bM
		bO = W
		aL = g
		aM = ak
		aN = s
		bP = X
		goto h
	}
	jd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jd {
		v = ak
		al = bM
		goto v
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = je
	if je != 0 {
		v = ak
		al = bM
		goto v
	}
	jf = s
	jg = ak
	jh = bM
	goto bp
dD:
	od = m.Env.PyList_Append(m, o, v)
	a = m.M
	if od == 0 {
		goto dF
	}
	c4 = 0
	aJ = c4
	aK = c4
	bO = al
	aL = g
	aM = c4
	aN = c4
	bP = v
	goto h
dx:
	jt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	jv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jv {
		goto bs
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jw
	if jw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bs:
	if js != 0 {
		bN = i
		goto i
	}
	og = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[267])))
	oh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if jy == 0 {
		goto dM
	}
	oi = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, h, jx)
	a = m.M
	c5 = oi
dN:
	if c5 != 0 {
		goto dO
	}
	A = c
	B = b
	C = d
	D = g
	E = 1608
	F = f
	G = e
	H = i
	goto a
dM:
	oj = m.Env.PyObject_GetAttr(m, h, jx)
	a = m.M
	c5 = oj
	goto dN
dO:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y == 0 {
		eC = c5
		eD = 1608
		eE = i
		eF = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = c5
	jz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jz {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = jz + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = i
	ok = Fn4932(m, g, Y)
	a = m.M
	if ok == -1 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1608
		ck = Y
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	jA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jA {
		bN = i
		goto i
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jB
	if jB != 0 {
		bN = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bN = i
	goto i
cp:
	jJ = 106588
	goto cq
}
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ic, b, aj, id, bH, cB, bI, cC, bJ, ie, ig, cD, ih, bg, cE, cF int32
	var cG, ii, cH, ij, cI, Q, cJ, ik, cK, il, cL, R, cM, bh, cN, cO int32
	var cP, im, cQ, in, cR, S, cS, io, cT, ip, cU, T, cV, iq, cW, ir int32
	var cX, U, cY, is, cZ, it, c0, aU, c1, bi, c2, c3, c4, iu, c5, iv int32
	var c6, bK, c7, iw, c8, ix, c9, da, iy, c, ak, bL, iz, iA, iB, iC int32
	var bj, iD, iE, iF, db, j, iG, bM, iH, aV, dc, dd, iI, iJ, iK, de int32
	var bk, iL, iM, iN, ac, iO, iP, bN, bO, df, dg, dh, di, aJ, dj, aW int32
	var dk, dl, bl, dm, dn, do, dp, dq, dr, ds, dt, iQ, bP, iR, aX, du int32
	var dv, iS, iT, iU, dw, ad, iV, iW, bQ, bR, dx, dy, dz, dA, aY, aK int32
	var dB, dC, dD, E, dE, dF, dG, dH, bS, al, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, bm, dI, dJ, bT, i5, bn, dK, dL, dM, d, i6, dN, i7, dO int32
	var i8, i9, V, bo, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, dP, dQ, jp, dR, jq, dS, jr, js, ao, dT, dU, f, dV int32
	var dW, dX, dY, dZ, jt, d0, ju, d1, jv, jw, I, aZ, d2, jx, jy, jz int32
	var d3, d4, d5, jA, bU, bp, d6, e, jB, jC, jD, jE, d7, d8, d9, ea int32
	var bV, ae, a0, W, eb, jF, ec, ed, jG, ee, jH, ef, jI, jJ, J, bq int32
	var bW, jK, jL, jM, eg, eh, ei, jN, br, bX, ej, g, jO, jP, jQ, jR int32
	var ek, el, em, en, bY, af, a1, X, eo, jS, ep, eq, er, jT, bZ, jU int32
	var a2, es, et, jV, jW, jX, eu, Y, jY, ev, jZ, ew, j0, j1, aL, ex int32
	var j2, j3, b0, b1, ey, ez, eA, eB, aM, eC, a3, eD, eE, k, eF, eG int32
	var eH, eI, eJ, eK, ag, j4, eL, j5, eM, j6, j7, F, am, j8, j9, ka int32
	var kb, kc, eN, kd, ke, kf, bs, b2, eO, eP, b3, kg, bt, b4, eQ, eR int32
	var eS, eT, a4, eU, eV, eW, h, kh, ki, kj, kk, eX, eY, eZ, e0, e1 int32
	var ah, a5, K, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, e2, e3, kA, e4, kB, e5, kC, kD, L, a6, kE, kF, kG, e6 int32
	var e7, e8, kH, bu, b5, e9, i, kI, kJ, kK, kL, fa, fb, fc, fd, b6 int32
	var ai, a7, Z, a8, kM, fe, ff, kN, kO, kP, kQ, fg, fh, fi, fj, kR int32
	var fk, kS, fl, kT, kU, aa, a9, l, kV, fm, kW, fn, kX, kY, n, fo int32
	var kZ, k0, k1, k2, fp, fq, ba, fr, ap, fs, ft, G, fu, k3, b7, k4 int32
	var bb, fv, fw, k5, k6, k7, fx, ab, k8, fy, k9, fz, la, lb, aN, bv int32
	var lc, ld, b8, b9, fA, fB, fC, fD, aO, bc, fE, fF, fG, N, fH, fI int32
	var fJ, fK, fL, fM, aP, le, fN, lf, fO, lg, lh, O, bw, fP, li, ca int32
	var lj, bd, fQ, fR, lk, ll, lm, fS, P, ln, fT, lo, fU, lp, lq, aq int32
	var fV, lr, fW, ls, fX, lt, lu, aQ, lv, lw, cb, cc, fY, fZ, f0, f1 int32
	var aR, f2, be, f3, f4, ar, f5, f6, f7, f8, f9, ga, gb, gc, cd, lx int32
	var gd, ly, ge, lz, lA, as, gf, lB, lC, ce, cf, gg, gh, gi, gj, gk int32
	var at, gl, aS, lD, au, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, cg, ch, gV, gW, gX, bx, av, aw, ax int32
	var gY, gZ, g0, g1, g2, ci, cj, ck, cl, cm, cn, bf, g3, g4, g5, g6 int32
	var g7, g8, co, cp, g9, ha, hb, hc, hd, he, hf, hg, hh, ay, az, aA int32
	var aB, hi, aC, aD, aE, aF, aG, aH, by, bz, bA, bB, bC, bD, bE, hj int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, aT, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, H, B, C, D, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, an, h0, h1, cz, bF, h2, h3, h4, h5, h6, lE int32
	var lF, lG, lH, lI, cA, bG, h7, h8, h9, ia, ib int32
	var aI, lJ, lK, lL, lM, lN, lO, lP int64
	_, _, _, _, _, _ = iC, iF, iN, jo, kz, lI
	ic = m.G0
	b = ic - 256
	m.G0 = b
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aj = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = id
	lJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[615])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[616])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[617])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[618])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[619])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[620])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lP
	if l3 == 0 {
		goto R
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH < 0 {
		goto f
	}
	if bH == 0 {
		goto R
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto S
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj + 72265
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj + 106588
	iD = m.G16
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, bj+105968, b+16)
	a = m.M
f:
	cA = 0
bh:
	bG = *(*int32)(unsafe.Add(a, uint32(b+128+cA)))
	if bG == 0 {
		goto n
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h7 {
		goto n
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h8
	if h8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
n:
	h9 = cA + 4
	if h9 != 56 {
		cA = h9
		goto bh
	}
	ia = m.G1
	Fn6231(m, ia+72227, 1449, ia+2714)
	a = m.M
	ib = 0
bi:
	m.G0 = b + 256
	return ib
T:
	h6 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(h5)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h6 + 72265
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lF
	lG = m.G16
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_Format(m, lH, h6+96123, b+80)
	a = m.M
	goto f
U:
	cz = 0
bj:
	bF = *(*int32)(unsafe.Add(a, uint32(b+128+cz)))
	if bF == 0 {
		goto o
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h2 {
		goto o
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h3
	if h3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
o:
	h4 = cz + 4
	if h4 != 56 {
		cz = h4
		goto bj
	}
	ib = h1
	goto bi
b:
	h0 = m.G1
	Fn6231(m, h0+72227, an, h0+2714)
	a = m.M
	h1 = 0
	goto U
p:
	iO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iP = m.G32
	if iO == iP {
		goto bk
	}
	aJ = 0
	dj = b + 196
	aW = ac
	dk = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aJ
	dl = 0
	bl = Fn6211(m, aW, dj, dk, dl)
	a = m.M
	if aJ == dl {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < do {
		goto V
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dp
	if dp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	if bl != 0 {
		goto bm
	}
	an = 1470
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk + 72265
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk + 106588
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, bk+105968, b+48)
	a = m.M
	goto f
bo:
	db = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iG = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[622])))
	bM = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[623])))
	iH = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, iG, bM, iH)
	a = m.M
	if aV == 0 {
		goto bp
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dc {
		ac = aV
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dc + 1
	ac = aV
	goto p
R:
	if l2 != 1 {
		goto bg
	}
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL + 72265
	iz = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iz
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, bL+96123, b)
	a = m.M
	goto f
S:
	bJ = 0
	ie = m.G1
	ig = Fn6662(m, l3, l1+l2<<2, b+192, bJ, b+128, l2, bH, ie+72265, bJ)
	a = m.M
	if ig < bJ {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cD != 0 {
		cF = cD
		goto bq
	}
	ih = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[624])))
	cE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cE {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cE + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	cF = bg
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cG != 0 {
		Q = cG
		goto bs
	}
	ii = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < cH {
		goto bt
	}
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(ij))) = cH + 1
bt:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cI
	Q = cI
bs:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cJ != 0 {
		R = cJ
		goto bu
	}
	ik = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < cK {
		goto bv
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = cK + 1
bv:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cL
	R = cL
bu:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cM != 0 {
		cO = cM
		goto bw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cN + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	cO = bh
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cP != 0 {
		S = cP
		goto by
	}
	im = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < cQ {
		goto bz
	}
	in = m.G5
	*(*int32)(unsafe.Add(a, uint32(in))) = cQ + 1
bz:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cR
	S = cR
by:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cS != 0 {
		T = cS
		goto bA
	}
	io = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < cT {
		goto bB
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = cT + 1
bB:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	T = cU
bA:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cV != 0 {
		U = cV
		goto bC
	}
	iq = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < cW {
		goto bD
	}
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(ir))) = cW + 1
bD:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	U = cX
bC:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cY != 0 {
		aU = cY
		goto bE
	}
	is = m.G26
	cZ = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < cZ {
		goto bF
	}
	it = m.G26
	*(*int32)(unsafe.Add(a, uint32(it))) = cZ + 1
bF:
	c0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	aU = c0
bE:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c1 != 0 {
		c3 = c1
		goto bG
	}
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c2 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c2 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	c3 = bi
bG:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c4 != 0 {
		bK = c4
		goto bI
	}
	iu = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < c5 {
		goto bJ
	}
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(iv))) = c5 + 1
bJ:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	bK = c6
bI:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if c7 != 0 {
		da = c7
		goto bK
	}
	iw = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < c8 {
		goto bL
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = c8 + 1
bL:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c9
	da = c9
bK:
	if l2 != 0 {
		goto bM
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if iy == 0 {
		goto bn
	}
bM:
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c != 0 {
		goto bN
	}
	h5 = b + 192 | 4
	goto T
bf:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	goto S
bN:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ak != 0 {
		goto bo
	}
	h5 = b + 192 | 8
	goto T
bp:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto W
	}
	iI = m.G20
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, dd, iJ)
	a = m.M
	if iK != 0 {
		goto bP
	}
	an = 1470
	goto b
W:
	de = Fn6234(m, bM)
	a = m.M
	if de != 0 {
		ac = de
		goto p
	}
	an = 1470
	goto b
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bk:
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = df + 1
bQ:
	dg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dg + 1
bR:
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	aJ = bO
	dj = b + 192
	aW = bN
	dk = 2
	goto bl
bm:
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ds {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ds + 1
bS:
	dt = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[622])))
	bP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[625])))
	iR = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, bP, iR)
	a = m.M
	if aX == 0 {
		goto bT
	}
	du = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < du {
		ad = aX
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = du + 1
	ad = aX
Z:
	iV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iW = m.G32
	if iV == iW {
		goto bU
	}
	aY = ad
	aK = 0
	dB = b + 196
	dC = -2147483647
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	dD = 0
	E = Fn6211(m, aY, dB, dC, dD)
	a = m.M
	if aK == dD {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		goto r
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	dG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dG {
		goto aa
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dH
	if dH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aa:
	bS = 1474
	al = 0
	if E == al {
		hd = al
		he = bS
		goto ab
	}
	iX = m.G5
	if E != iX {
		goto bW
	}
	iY = m.G1
	iZ = m.G16
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m.Env.PyErr_SetString(m, i0, iY+66830)
	a = m.M
	i1 = m.G5
	ay = al
	az = i1
	aA = bS
	aB = 0
c:
	hi = 0
	aC = hi
	aD = ay
	aE = az
	aF = aA
	aG = hi
	aH = aB
d:
	by = aC
	bz = aD
	bA = aE
	bB = 0
	bC = aF
	bD = aG
	bE = aH
s:
	hj = 0
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = hj
	cv = hj
	cw = bC
	cx = bD
	cy = bE
ac:
	hk = 0
	hl = cq
	hm = cr
	hn = cs
	ho = ct
	hp = cu
	hq = cv
	hr = cw
	hs = cx
	ht = cy
bX:
	aT = 0
	o = aT
	p = hk
	q = hl
	r = hm
	s = hn
	t = ho
	u = hp
	v = aT
	w = aT
	x = hq
	y = aT
	z = aT
	A = hr
	H = j
	B = aT
	C = hs
	D = ht
a:
	hu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hu {
		goto ad
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hv
	if hv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	if r == 0 {
		goto t
	}
	hw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hw {
		goto t
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hx
	if hx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	hy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hy {
		goto u
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hz
	if hz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	hA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hA {
		goto v
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hB
	if hB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if q == 0 {
		goto w
	}
	hC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hC {
		goto w
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hD
	if hD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	hE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hE {
		goto x
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hF
	if hF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if t == 0 {
		goto y
	}
	hG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hG {
		goto y
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hH
	if hH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if x == 0 {
		goto z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hI {
		goto z
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hJ
	if hJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	hK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hK {
		goto A
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hL
	if hL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if o == 0 {
		goto B
	}
	hM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hM {
		goto B
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hN
	if hN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if y == 0 {
		goto C
	}
	hO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hO {
		goto C
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hP
	if hP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hQ {
		goto D
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hR
	if hR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if v == 0 {
		goto E
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto E
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if z == 0 {
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hU {
		goto F
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hV
	if hV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if B == 0 {
		goto G
	}
	hW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hW {
		goto G
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hX
	if hX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if p == 0 {
		an = A
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hY {
		an = A
		goto b
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hZ
	if hZ != 0 {
		an = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	an = A
	goto b
ae:
	ay = hf
	az = 0
	aA = hg
	aB = hh
	goto c
ab:
	hf = hd
	hg = he
	hh = 0
	goto ae
af:
	hd = 0
	he = 1474
	goto ab
bT:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto bY
	}
	iS = m.G20
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, dv, iT)
	a = m.M
	if iU == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dw = Fn6234(m, bP)
	a = m.M
	if dw == 0 {
		goto af
	}
	ad = dw
	goto Z
bU:
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dx {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dx + 1
bZ:
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dy {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dy + 1
b0:
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		goto ag
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	aY = bQ
	aK = bR
	dB = b + 192
	dC = 2
	goto bV
bW:
	i2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i3 = m.G9
	if i2 != i3 {
		goto b1
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if i4 != 1 {
		goto b2
	}
	d = E
g:
	i6 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[626])))
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dO == 0 {
		goto b3
	}
	i8 = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, ak, dN)
	a = m.M
	V = i8
b4:
	bo = 1475
	if V == 0 {
		hc = bo
		goto ah
	}
	ja = m.G5
	if V != ja {
		goto b5
	}
	jb = m.G1
	jc = m.G16
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+66830)
	a = m.M
	je = m.G5
	ay = al
	az = je
	aA = bo
	aB = d
	goto c
ai:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = dM
	goto g
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = E
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	i5 = m.G9
	bn = Fn6211(m, i5, b+196, -2147483647, bT)
	a = m.M
	if bn != 0 {
		goto b6
	}
	ay = 0
	az = E
	aA = 1473
	aB = bT
	goto c
b2:
	bm = m.Env.PyDict_Copy(m, E)
	a = m.M
	if bm == 0 {
		ay = al
		az = E
		aA = bS
		aB = 0
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		d = bm
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ == 0 {
		dM = bm
		goto ai
	}
	d = bm
	goto g
b6:
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		d = bn
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		d = bn
		goto g
	}
	dM = bn
	goto ai
b3:
	i9 = m.Env.PyObject_GetAttr(m, ak, dN)
	a = m.M
	V = i9
	goto b4
ah:
	hf = al
	hg = hc
	hh = d
	goto ae
b5:
	jf = m.Env.PyDict_Update(m, d, V)
	a = m.M
	if -1 < jf {
		goto b7
	}
	jg = m.G4
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_ExceptionMatches(m, jh)
	a = m.M
	if ji == 0 {
		dV = al
		dW = V
		dX = bo
		goto aj
	}
	jj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jk
	jl = m.G1
	jm = m.G16
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, jl+58496, b+96)
	a = m.M
	ay = al
	az = V
	aA = bo
	aB = d
	goto c
b8:
	dY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dY {
		goto ak
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dZ
	if dZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	jt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[627])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if d1 == 0 {
		goto b9
	}
	jv = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, c, d0)
	a = m.M
	I = jv
ca:
	aZ = 1478
	d2 = 0
	if I != 0 {
		goto cb
	}
	g9 = d2
	ha = 0
	hb = aZ
cc:
	aC = 0
	aD = g9
	aE = ha
	aF = hb
	aG = f
	aH = d
	goto d
aj:
	ay = dV
	az = dW
	aA = dX
	aB = d
	goto c
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	jp = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[628])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if dS == 0 {
		goto cd
	}
	jr = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	ao = jr
ce:
	dT = 1477
	if ao == 0 {
		hc = dT
		goto ah
	}
	dU = 0
	f = Fn6793(m, ao, cF, dU)
	a = m.M
	if f != 0 {
		goto b8
	}
	dV = dU
	dW = ao
	dX = dT
	goto aj
cd:
	js = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	ao = js
	goto ce
b9:
	jw = m.Env.PyObject_GetAttr(m, c, d0)
	a = m.M
	I = jw
	goto ca
cb:
	jx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jy = m.G11
	if jx != jy {
		goto am
	}
	jz = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, I)
	a = m.M
	if jz == 0 {
		goto am
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d3 <= 1073741823 {
		goto cf
	}
	e = I
H:
	jB = m.G26
	if Q == jB {
		goto an
	}
	jC = m.G14
	if Q == jC {
		goto an
	}
	jD = m.G5
	if Q != jD {
		goto cg
	}
an:
	jE = m.G26
	d9 = base.B2i32(Q == jE)
ch:
	if d9 == 0 {
		goto ci
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ea {
		W = Q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ea + 1
	W = Q
h:
	eb = 0
	jF = m.Env.PyList_Extend(m, e, W)
	a = m.M
	if eb <= jF {
		goto cj
	}
	aC = W
	aD = eb
	aE = e
	aF = aZ
	aG = f
	aH = d
	goto d
ao:
	if 1073741823 < bU {
		e = bp
		goto H
	}
	d6 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		e = bp
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = bp
	goto H
am:
	d5 = m.Env.PySequence_List(m, I)
	a = m.M
	if d5 != 0 {
		goto ck
	}
	aC = I
	aD = d2
	aE = 0
	aF = aZ
	aG = f
	aH = d
	goto d
cf:
	d4 = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	bU = d4
	bp = I
	goto ao
ck:
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	bU = jA
	bp = d5
	goto ao
I:
	g9 = co
	ha = e
	hb = cp
	goto cc
cg:
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if d8 < d7 {
		co = d7
		cp = aZ
		goto I
	}
	d9 = d8
	goto ch
ci:
	bV = 0
	ae = m.Env.PyList_New(m, bV)
	a = m.M
	if ae == bV {
		co = bV
		cp = aZ
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		W = ae
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
	if a0 == 1073741823 {
		W = ae
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0
	if a0 != 0 {
		W = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	W = ae
	goto h
cj:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto ap
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	jG = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[629])))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if ef == 0 {
		goto cl
	}
	jI = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	J = jI
cm:
	bq = 1479
	bW = 0
	if J == bW {
		co = bW
		cp = bq
		goto I
	}
	jK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jL = m.G11
	if jK != jL {
		goto aq
	}
	jM = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, J)
	a = m.M
	if jM == 0 {
		goto aq
	}
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if eg <= 1073741823 {
		goto cn
	}
	g = J
J:
	jO = m.G26
	if R == jO {
		goto ar
	}
	jP = m.G14
	if R == jP {
		goto ar
	}
	jQ = m.G5
	if R != jQ {
		goto co
	}
ar:
	jR = m.G26
	em = base.B2i32(R == jR)
cp:
	if em == 0 {
		goto cq
	}
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		X = R
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = en + 1
	X = R
i:
	eo = 0
	jS = m.Env.PyList_Extend(m, g, X)
	a = m.M
	if eo <= jS {
		goto cr
	}
	by = g
	bz = eo
	bA = e
	bB = X
	bC = bq
	bD = f
	bE = d
	goto s
cl:
	jJ = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	J = jJ
	goto cm
as:
	if 1073741823 < bX {
		g = br
		goto J
	}
	ej = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ej
	if ej != 0 {
		g = br
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = br
	goto J
aq:
	ei = m.Env.PySequence_List(m, J)
	a = m.M
	if ei != 0 {
		goto cs
	}
	by = 0
	bz = bW
	bA = e
	bB = J
	bC = bq
	bD = f
	bE = d
	goto s
cn:
	eh = eg + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = eh
	br = J
	bX = eh
	goto as
cs:
	jN = *(*int32)(unsafe.Add(a, uint32(J)))
	br = ei
	bX = jN
	goto as
at:
	aC = g
	aD = g8
	aE = e
	aF = bq
	aG = f
	aH = d
	goto d
co:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if el < ek {
		g8 = ek
		goto at
	}
	em = el
	goto cp
cq:
	bY = 0
	af = m.Env.PyList_New(m, bY)
	a = m.M
	if af == bY {
		g8 = bY
		goto at
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a1 {
		X = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1 + 1
	if a1 == 1073741823 {
		X = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1
	if a1 != 0 {
		X = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	X = af
	goto i
cr:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
au:
	er = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[622])))
	bZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[630])))
	jU = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jT, bZ, jU)
	a = m.M
	if a2 == 0 {
		goto ct
	}
	es = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < es {
		Y = a2
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = es + 1
	Y = a2
av:
	jY = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[631])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if ew == 0 {
		goto cu
	}
	j0 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	aL = j0
cv:
	if aL != 0 {
		goto cw
	}
	ex = 0
	g4 = ex
	g5 = ex
	g6 = Y
	g7 = 1481
cx:
	cq = g
	cr = g4
	cs = e
	ct = g5
	cu = g6
	cv = 0
	cw = g7
	cx = f
	cy = d
	goto ac
aw:
	aC = g
	aD = 0
	aE = e
	aF = 1480
	aG = f
	aH = d
	goto d
ct:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cy
	}
	jV = m.G20
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_GivenExceptionMatches(m, et, jW)
	a = m.M
	if jX == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eu = Fn6234(m, bZ)
	a = m.M
	if eu == 0 {
		goto aw
	}
	Y = eu
	goto av
cu:
	j1 = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	aL = j1
	goto cv
cw:
	j2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j3 = m.G32
	if j2 == j3 {
		goto cz
	}
	aM = 0
	eC = b + 196
	a3 = Y
	eD = -2147483646
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aM
	eE = 0
	k = Fn6211(m, a3, eC, eD, eE)
	a = m.M
	if aM == eE {
		goto K
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto K
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	eH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eH {
		goto ax
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eI
	if eI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ax:
	eJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ay:
	ag = 0
	if k != 0 {
		goto cB
	}
	aC = g
	aD = ag
	aE = e
	aF = 1480
	aG = f
	aH = d
	goto d
cz:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ey {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ey + 1
cC:
	ez = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ez {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ez + 1
cD:
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eA {
		goto az
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eB
	if eB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	aM = b1
	eC = b + 192
	a3 = b0
	eD = 3
	goto cA
cB:
	j4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[632])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eM == 0 {
		goto cE
	}
	j6 = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	F = j6
cF:
	am = 1483
	if F != 0 {
		goto cG
	}
	by = g
	bz = ag
	bA = e
	bB = k
	bC = am
	bD = f
	bE = d
	goto s
cE:
	j7 = m.Env.PyObject_GetAttr(m, c, eL)
	a = m.M
	F = j7
	goto cF
cG:
	j8 = m.G5
	if F != j8 {
		goto cH
	}
	j9 = m.G1
	ka = m.G16
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	m.Env.PyErr_SetString(m, kb, j9+66830)
	a = m.M
	kc = m.G5
	eN = 0
	gY = kc
	gZ = ag
	g0 = eN
	g1 = eN
	g2 = am
cI:
	ci = gY
	cj = 0
	ck = gZ
	cl = g0
	cm = g1
	cn = g2
aA:
	bf = 0
	o = ci
	p = cj
	q = g
	r = ck
	s = e
	t = k
	u = cl
	v = bf
	w = bf
	x = cm
	y = bf
	z = bf
	A = cn
	H = j
	B = bf
	C = f
	D = d
	goto a
aB:
	g4 = ag
	g5 = k
	g6 = h
	g7 = g3
	goto cx
cH:
	kd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ke = m.G9
	if kd != ke {
		goto cJ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(F)))
	if kf != 1 {
		goto cK
	}
	h = F
j:
	kh = m.G26
	if S == kh {
		goto aC
	}
	ki = m.G14
	if S == ki {
		goto aC
	}
	kj = m.G5
	if S != kj {
		goto cL
	}
aC:
	kk = m.G26
	e0 = base.B2i32(S == kk)
cM:
	if e0 == 0 {
		goto cN
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e1 {
		K = S
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e1 + 1
	K = S
k:
	kl = m.G5
	if K != kl {
		goto cO
	}
	km = m.G1
	kn = m.G16
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	m.Env.PyErr_SetString(m, ko, km+66830)
	a = m.M
	kp = m.G5
	av = kp
	aw = ag
	ax = am
e:
	gY = av
	gZ = aw
	g0 = h
	g1 = 0
	g2 = ax
	goto cI
aD:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	h = eW
	goto j
cP:
	eU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eU {
		h = bt
		goto j
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eV
	if eV != 0 {
		h = bt
		goto j
	}
	eW = bt
	goto aD
aE:
	a4 = 0
	o = F
	p = eQ
	q = g
	r = eR
	s = e
	t = k
	u = eS
	v = a4
	w = a4
	x = eT
	y = a4
	z = a4
	A = am
	H = j
	B = a4
	C = f
	D = d
	goto a
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	kg = m.G9
	bt = Fn6211(m, kg, b+196, -2147483647, b3)
	a = m.M
	if bt != 0 {
		goto cP
	}
	b4 = 0
	eQ = b3
	eR = b4
	eS = b4
	eT = b4
	goto aE
cK:
	bs = m.Env.PyDict_Copy(m, F)
	a = m.M
	if bs == 0 {
		b2 = 0
		eQ = b2
		eR = ag
		eS = b2
		eT = b2
		goto aE
	}
	eO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eO {
		h = bs
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eP
	if eP == 0 {
		eW = bs
		goto aD
	}
	h = bs
	goto j
cL:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if eX <= eY {
		e0 = eY
		goto cM
	}
	eZ = 0
	hk = eX
	hl = g
	hm = eZ
	hn = e
	ho = k
	hp = h
	hq = eZ
	hr = am
	hs = f
	ht = d
	goto bX
cN:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		g3 = am
		goto aB
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		K = ah
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	if a5 == 1073741823 {
		K = ah
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5
	if a5 != 0 {
		K = ah
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	K = ah
	goto k
cO:
	kq = m.Env.PyDict_Update(m, h, K)
	a = m.M
	if -1 < kq {
		goto cQ
	}
	kr = m.G4
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_ExceptionMatches(m, ks)
	a = m.M
	if kt == 0 {
		av = K
		aw = ag
		ax = am
		goto e
	}
	ku = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kv
	kw = m.G1
	kx = m.G16
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+58496, b+112)
	a = m.M
	av = K
	aw = ag
	ax = am
	goto e
cQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e2 {
		goto aF
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e3
	if e3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	kA = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[633])))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if e5 == 0 {
		goto cR
	}
	kC = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	L = kC
cS:
	a6 = 1484
	if L == 0 {
		g3 = a6
		goto aB
	}
	kE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kF = m.G11
	if kE != kF {
		goto aG
	}
	kG = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, L)
	a = m.M
	if kG == 0 {
		goto aG
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e6 <= 1073741823 {
		goto cT
	}
	i = L
L:
	kI = m.G26
	if T == kI {
		goto aH
	}
	kJ = m.G14
	if T == kJ {
		goto aH
	}
	kK = m.G5
	if T != kK {
		goto cU
	}
aH:
	kL = m.G26
	fc = base.B2i32(T == kL)
cV:
	if fc == 0 {
		goto cW
	}
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		Z = T
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fd + 1
	Z = T
l:
	a8 = 0
	kM = m.Env.PyList_Extend(m, i, Z)
	a = m.M
	if a8 <= kM {
		goto cX
	}
	ci = i
	cj = a8
	ck = 0
	cl = h
	cm = Z
	cn = a6
	goto aA
cR:
	kD = m.Env.PyObject_GetAttr(m, c, e4)
	a = m.M
	L = kD
	goto cS
aI:
	if 1073741823 < b5 {
		i = bu
		goto L
	}
	e9 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e9
	if e9 != 0 {
		i = bu
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = bu
	goto L
aG:
	e8 = m.Env.PySequence_List(m, L)
	a = m.M
	if e8 != 0 {
		goto cY
	}
	cq = g
	cr = ag
	cs = e
	ct = k
	cu = h
	cv = L
	cw = a6
	cx = f
	cy = d
	goto ac
cT:
	e7 = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = e7
	bu = L
	b5 = e7
	goto aI
cY:
	kH = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = e8
	b5 = kH
	goto aI
cU:
	fa = 0
	fb = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if fb < fa {
		av = i
		aw = fa
		ax = a6
		goto e
	}
	fc = fb
	goto cV
cW:
	b6 = 0
	ai = m.Env.PyList_New(m, b6)
	a = m.M
	if ai == b6 {
		av = i
		aw = b6
		ax = a6
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		Z = ai
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
	if a7 == 1073741823 {
		Z = ai
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7
	if a7 != 0 {
		Z = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	Z = ai
	goto l
cX:
	fe = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fe {
		goto aJ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ff
	if ff != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	kN = m.G26
	if U == kN {
		goto aK
	}
	kO = m.G14
	if U == kO {
		goto aK
	}
	kP = m.G5
	if U != kP {
		goto cZ
	}
aK:
	kQ = m.G26
	fi = base.B2i32(U == kQ)
c0:
	if fi == 0 {
		goto c1
	}
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fj {
		l = U
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fj + 1
	l = U
m:
	kV = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[634])))
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fn == 0 {
		goto c2
	}
	kX = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	n = kX
c3:
	fo = 1486
	if n != 0 {
		goto c4
	}
	ci = i
	cj = a8
	ck = 0
	cl = h
	cm = l
	cn = fo
	goto aA
cZ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if fg <= fh {
		fi = fh
		goto c0
	}
	av = i
	aw = fg
	ax = 1485
	goto e
c1:
	kR = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[635])))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if fl == 0 {
		goto c5
	}
	kT = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, c, fk)
	a = m.M
	aa = kT
c6:
	if aa != 0 {
		goto c7
	}
	av = i
	aw = 0
	ax = 1485
	goto e
c5:
	kU = m.Env.PyObject_GetAttr(m, c, fk)
	a = m.M
	aa = kU
	goto c6
c7:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a9 {
		l = aa
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9 + 1
	if a9 == 1073741823 {
		l = aa
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	if a9 != 0 {
		l = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	l = aa
	goto m
c2:
	kY = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	n = kY
	goto c3
c4:
	kZ = m.G26
	if n == kZ {
		goto aL
	}
	k0 = m.G14
	if n == k0 {
		goto aL
	}
	k1 = m.G5
	if n != k1 {
		goto c8
	}
aL:
	k2 = m.G26
	fr = base.B2i32(n == k2)
c9:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if fr == 0 {
		goto da
	}
	if 1073741823 < ap {
		goto aM
	}
	fs = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	ft = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ft {
		G = aU
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ft + 1
	G = aU
aN:
	fu = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[622])))
	b7 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[630])))
	k4 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, k3, b7, k4)
	a = m.M
	if bb == 0 {
		goto db
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fv {
		ab = bb
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fv + 1
	ab = bb
aO:
	k8 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[636])))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fz == 0 {
		goto dc
	}
	la = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	aN = la
dd:
	if aN != 0 {
		goto de
	}
	bv = 0
	o = i
	p = a8
	q = g
	r = bv
	s = e
	t = k
	u = h
	v = ab
	w = bv
	x = l
	y = G
	z = bv
	A = 1488
	H = j
	B = bv
	C = f
	D = d
	goto a
c8:
	fp = 0
	fq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fp <= fq {
		fr = fq
		goto c9
	}
	ba = 0
	o = i
	p = ba
	q = g
	r = fp
	s = e
	t = k
	u = h
	v = ba
	w = n
	x = l
	y = ba
	z = ba
	A = fo
	H = j
	B = ba
	C = f
	D = d
	goto a
da:
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	if ap == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	G = n
	goto aN
aP:
	bx = 0
	o = i
	p = gV
	q = g
	r = gW
	s = e
	t = k
	u = h
	v = bx
	w = bx
	x = l
	y = G
	z = bx
	A = gX
	H = j
	B = bx
	C = f
	D = d
	goto a
aQ:
	gV = a8
	gW = 0
	gX = 1487
	goto aP
db:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto df
	}
	k5 = m.G20
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_GivenExceptionMatches(m, fw, k6)
	a = m.M
	if k7 == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fx = Fn6234(m, b7)
	a = m.M
	if fx == 0 {
		goto aQ
	}
	ab = fx
	goto aO
dc:
	lb = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	aN = lb
	goto dd
de:
	lc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ld = m.G32
	if lc == ld {
		goto dg
	}
	aO = 0
	bc = ab
	fE = -2147483646
	fF = b + 196
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aO
	fG = 0
	N = Fn6211(m, bc, fF, fE, fG)
	a = m.M
	if aO == fG {
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fH {
		goto N
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI
	if fI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	fJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fJ {
		goto aR
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fK
	if fK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	fL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aS:
	aP = 0
	if N != 0 {
		goto di
	}
	gV = 0
	gW = aP
	gX = 1487
	goto aP
dg:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fA {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fA + 1
dj:
	fB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fB {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fB + 1
dk:
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fC {
		goto aT
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fD
	if fD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	aO = b9
	bc = b8
	fE = 3
	fF = b + 192
	goto dh
di:
	le = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[637])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if fO == 0 {
		goto dl
	}
	lg = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, c, fN)
	a = m.M
	O = lg
dm:
	if O != 0 {
		goto dn
	}
	bw = 0
	o = i
	p = bw
	q = g
	r = aP
	s = e
	t = k
	u = h
	v = bw
	w = N
	x = l
	y = G
	z = bw
	A = 1490
	H = j
	B = bw
	C = f
	D = d
	goto a
dl:
	lh = m.Env.PyObject_GetAttr(m, c, fN)
	a = m.M
	O = lh
	goto dm
dn:
	fP = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[622])))
	ca = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[638])))
	lj = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, li, ca, lj)
	a = m.M
	if bd == 0 {
		goto do
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fQ {
		P = bd
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fQ + 1
	P = bd
aU:
	ln = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[639])))
	lo = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if fU == 0 {
		goto dp
	}
	lp = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ak, fT)
	a = m.M
	aq = lp
dq:
	if aq != 0 {
		goto dr
	}
	fV = 0
	o = i
	p = fV
	q = g
	r = aP
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = fV
	A = 1492
	H = j
	B = P
	C = f
	D = d
	goto a
O:
	ch = 0
	o = i
	p = ch
	q = g
	r = cg
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = ch
	A = 1491
	H = j
	B = ch
	C = f
	D = d
	goto a
do:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto ds
	}
	lk = m.G20
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, fR, ll)
	a = m.M
	if lm == 0 {
		cg = aP
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	fS = Fn6234(m, ca)
	a = m.M
	if fS == 0 {
		cg = aP
		goto O
	}
	P = fS
	goto aU
dp:
	lq = m.Env.PyObject_GetAttr(m, ak, fT)
	a = m.M
	aq = lq
	goto dq
dr:
	lr = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[639])))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fX == 0 {
		goto dt
	}
	lt = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, c, fW)
	a = m.M
	aQ = lt
du:
	if aQ != 0 {
		goto dv
	}
	o = i
	p = aq
	q = g
	r = aP
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = 0
	A = 1494
	H = j
	B = P
	C = f
	D = d
	goto a
dt:
	lu = m.Env.PyObject_GetAttr(m, c, fW)
	a = m.M
	aQ = lu
	goto du
dv:
	lv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lw = m.G32
	if lv == lw {
		goto dw
	}
	aR = 0
	f2 = b + 192 | 4
	be = P
	f3 = -2147483645
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aR
	f4 = 0
	ar = Fn6211(m, be, f2, f3, f4)
	a = m.M
	if aR == f4 {
		goto P
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f5 {
		goto P
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f6
	if f6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	f7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f7 {
		goto aV
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f8
	if f8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aV:
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f9 {
		goto aW
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ga
	if ga != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aX:
	cd = 0
	if ar == cd {
		cg = cd
		goto O
	}
	lx = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[640])))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if ge == 0 {
		goto dy
	}
	lz = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, c, gd)
	a = m.M
	as = lz
dz:
	if as != 0 {
		goto dA
	}
	gf = 0
	o = i
	p = gf
	q = g
	r = cd
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = ar
	A = 1496
	H = j
	B = gf
	C = f
	D = d
	goto a
dw:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fY {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fY + 1
dB:
	fZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fZ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fZ + 1
dC:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f0 {
		goto aY
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	if f1 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aY:
	aR = cc
	f2 = b + 192
	be = cb
	f3 = 4
	goto dx
dy:
	lA = m.Env.PyObject_GetAttr(m, c, gd)
	a = m.M
	as = lA
	goto dz
dA:
	lB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lC = m.G32
	if lB == lC {
		goto dD
	}
	gk = b + 192 | 4
	at = 0
	gl = -2147483648
	aS = j
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = at
	lD = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[641])))
	if au == 0 {
		goto dF
	}
	gm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gm {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = gm + 1
dG:
	gn = m.Env.PyObject_Vectorcall(m, aS, gk, gl, au)
	a = m.M
	if at == 0 {
		goto Q
	}
	gp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gp {
		goto Q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gq
	if gq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Q:
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto aZ
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	gt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gt {
		goto a0
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gu
	if gu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a0:
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gv {
		goto a1
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gw
	if gw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	gx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gx {
		goto a2
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gy
	if gy != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		goto a3
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gA
	if gA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a3:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gB {
		goto a4
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gC
	if gC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	gD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gD {
		goto a5
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gE
	if gE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	gF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gF {
		goto a6
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gG
	if gG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a6:
	gH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a7:
	gJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gJ {
		goto a8
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gK
	if gK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a8:
	gL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a9:
	gN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gN {
		goto ba
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gO
	if gO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ba:
	gP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gP {
		goto bb
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gQ
	if gQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	gR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gR {
		goto bc
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gS
	if gS != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bc:
	gT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gT {
		goto bd
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU
	if gU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bd:
	if gn != 0 {
		h1 = gn
		goto U
	}
	an = 1471
	goto b
dD:
	ce = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gg {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gg + 1
dH:
	gh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gh {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gh + 1
dI:
	gi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gi {
		goto be
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gj
	if gj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
be:
	gk = b + 192
	at = cf
	gl = 1
	aS = ce
	goto dE
dF:
	o = i
	p = 0
	q = g
	r = at
	s = e
	t = k
	u = h
	v = O
	w = N
	x = l
	y = G
	z = ar
	A = 1471
	H = aS
	B = as
	C = f
	D = d
	goto a
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, km, b, d, ej, ek, f, el, em, en, c7, c8, eo, c9, ep, eq int32
	var kn, ko, kp, kq, cj, er, ck, es, e, da, et, eu, ev, kr, db, ks int32
	var ba, ew, cl, kt, ku, kv, cm, ex, ey, cn, ez, eA, eB, eC, kw, kx int32
	var ky, eD, ab, eE, eF, eG, kz, eH, kA, dc, kB, bb, eI, eJ, kC, kD int32
	var kE, eK, ac, kF, kG, dd, kH, kI, co, kJ, kK, bc, aI, eL, eM, kL int32
	var de, kM, bd, eN, eO, kN, kO, kP, eP, s, kQ, kR, F, kS, kT, kU int32
	var kV, eQ, cp, kW, kX, kY, eR, I, eS, kZ, k0, k1, eT, eU, aJ, aK int32
	var eV, eW, eX, k2, k3, be, eY, eZ, e0, cq, aL, e1, e2, g, e3, J int32
	var e4, e5, k4, df, k5, bf, e6, e7, k6, k7, k8, dg, dh, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, aM, fh, fi, fj, fk, di, k9, la, lb, lc int32
	var aN, fl, cr, fm, fn, fo, fp, fq, ld, fr, h, le, dj, fs, lf, r int32
	var ft, fu, fv, lg, cs, lh, bg, fw, fx, li, lj, lk, ll, lm, ln, dk int32
	var lo, fy, fz, lp, lq, lr, ls, lt, fA, bh, dl, fB, lu, fC, lv, lw int32
	var lx, fD, fE, G, ly, lz, fF, lA, fG, lB, lC, c, lD, fH, lE, fI int32
	var lF, lG, A, bi, lH, k, dm, fJ, fK, lI, lJ, lK, lL, fL, fM, fN int32
	var lM, fO, lN, fP, lO, lP, dn, fQ, fR, fS, lQ, do, lR, bj, fT, fU int32
	var lS, lT, lU, fV, dp, dq, K, lV, lW, ct, dr, fW, fX, fY, fZ, bk int32
	var aO, f0, f1, n, f2, f3, f4, f5, f6, f7, lX, lY, f8, f9, bl, ga int32
	var lZ, gb, ds, gc, gd, bm, l4, l5, l6, l7, dt, ge, gf, gg, l8, l9 int32
	var ma, bn, gh, du, gi, dv, gj, gk, bo, bp, gl, gm, t, gn, gp, mb int32
	var dw, aP, bq, gq, mc, md, dx, gr, gs, gt, gu, gv, br, bs, dy, gw int32
	var gx, gy, gz, gA, me, gB, gC, mf, mg, mh, cu, cv, dz, dA, bt, gD int32
	var gE, gF, cw, mi, mj, gG, mk, ml, i, mm, gH, mn, bu, dB, gI, dC int32
	var gJ, gK, gL, gM, bv, gN, dD, dE, dF, mo, mp, dG, gO, mq, mr, ms int32
	var mt, dH, gP, mu, mv, bw, gQ, cx, gR, mw, mx, dI, gS, dJ, ad, gT int32
	var gU, ae, aQ, gV, gW, gX, gY, gZ, g0, cy, g1, g2, g3, g4, y, g5 int32
	var my, mz, g6, H, g7, g8, g9, ha, hb, hc, dK, hd, he, mA, dL, mB int32
	var mC, hf, mD, cz, dM, hg, dN, hh, hi, hj, dO, hk, hl, hm, aR, cA int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, dP int32
	var hC, hD, hE, hF, q, o, hG, mE, dQ, mF, bx, hH, hI, mG, mH, mI int32
	var hJ, dR, hK, by, dS, dT, L, mJ, mK, cB, dU, hL, hM, hN, hO, bz int32
	var hP, aS, hQ, l, hR, hS, hT, hU, hV, hW, mL, mM, hX, hY, bA, hZ int32
	var mN, h0, dV, h1, h2, bB, mO, mP, mQ, mR, dW, h3, h4, h5, mS, mT int32
	var mU, bC, h6, dX, h7, dY, h8, h9, bD, bE, ia, ib, u, ic, id, mV int32
	var dZ, aT, bF, ie, mW, mX, ig, ih, ii, ij, ik, il, bG, bH, B, C int32
	var D, E, mY, im, mZ, in, m0, m1, p, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, cC, io, ip, iq, na, cD, ir, is, it, z, nb, iu, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, iv, iw, nl, ix, nm, iy, nn, no, bI, iz int32
	var iA, N, O, aU, P, aV, Q, R, np, aW, iB, nq, nr, iC, j, iD int32
	var iE, ns, iF, nt, iG, nu, nv, iH, nw, iI, nx, iJ, ny, nz, iK, nA int32
	var iL, nB, iM, nC, nD, iN, nE, iO, nF, iP, nG, nH, iQ, nI, iR, nJ int32
	var iS, nK, nL, iT, iU, bJ, aX, S, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, iV, iW, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, iX, iY, iZ, i0, i1, nM, i2, i3, nN, nO, nP, cS, cT, cU, cV int32
	var cW, i4, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var i5, i6, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, i7 int32
	var i8, i9, d0, ja, jb, jc, jd, je, jf, jg, jh, ji, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, T, U, V, W, ef, jj int32
	var jk, eg, nQ, nR, cX, nS, nT, bX, a7, jl, jm, X, Y, Z, jn, jo int32
	var jp, jq, eh, jr, js, jt, ju, jv, jw, jx, cY, jy, jz, v, w, x int32
	var ei, jA, jB, jC, jD, jE, jF, jG, jH, jI, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, jJ, at, au, av, aa, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, cZ, jK, jL, jM, cb, cc, cd, a8, c0, c1 int32
	var c2, c3, ce, c4, cf, cg, ch, ci, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, c5, j7, j8, c6 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, aG, aH int32
	_, _, _, _, _, _, _, _, _, _ = kv, ln, lt, l7, ma, mh, mR, mU, nk, nP
	a9 = 0
	km = m.G0
	b = km - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == a9 {
		aG = b
		aH = a9
		goto d
	}
	ej = 2
	if ej < l2 {
		goto bi
	}
	ek = ej
bj:
	f = m.Env.PyTuple_FromArray(m, l1+8, ek+-2)
	a = m.M
	if f != 0 {
		goto bk
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		aG = b
		aH = a9
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em == 0 {
		kf = b
		kg = a9
		kh = d
		goto V
	}
	aG = b
	aH = a9
d:
	m.G0 = aG + 192
	return aH
u:
	kj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kj {
		goto W
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kk
	if kk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	kl = m.G1
	Fn8790(m, kl+5372, 313, kl+1770)
	a = m.M
	aG = b
	aH = 0
	goto d
bl:
	ki = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ki
	if ki != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto u
V:
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
	aG = kf
	aH = kg
	goto d
bk:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	if l3 == en {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 <= -1 {
		goto e
	}
	if c7 == 0 {
		goto X
	}
	if uint32(l2) < 2 {
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eo {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eo + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ep {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ep + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c9
	eq = 0
	kn = m.G1
	ko = Fn8950(m, l3, l1+l2<<2, b+180, d, b+152, eq, c7, kn+5382, 1)
	a = m.M
	if ko < eq {
		goto bo
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = kp
	da = kq
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= et {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = et + 1
bq:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
br:
	ev = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[642])))
	db = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[643])))
	ks = *(*int32)(unsafe.Add(a, uint32(db)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kr, db, ks)
	a = m.M
	if ba == 0 {
		goto bs
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ew {
		ab = ba
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ew + 1
	ab = ba
Z:
	eE = m.Env.PyObject_IsSubclass(m, da, ab)
	a = m.M
	if eE != -1 {
		goto bt
	}
	e8 = ab
	e9 = 0
	fa = 314
bu:
	fb = 0
	fc = e8
	fd = e9
	fe = 0
	ff = fa
bv:
	fg = 0
	hn = fb
	ho = fc
	hp = fd
	hq = fe
	hr = ff
	hs = fg
	ht = fg
bw:
	hu = hn
	hv = ho
	hw = hp
	hx = hq
	hy = hr
	hz = hs
	hA = 0
	hB = ht
bx:
	dP = 0
	aX = hu
	S = hv
	aY = dP
	aZ = hw
	a0 = hx
	a1 = hy
	a2 = dP
	a3 = hz
	a4 = hA
	a5 = dP
	a6 = hB
h:
	iV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iV {
		goto aa
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iW
	if iW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cE = aX
	cF = aY
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = aZ
	cL = a0
	cM = a1
	cN = a2
	cO = a3
	cP = a5
	cQ = a4
	cR = a6
ab:
	if cN != 0 {
		af = cE
		ag = cF
		ah = cG
		ai = cH
		aj = cI
		ak = cJ
		al = cK
		am = cL
		an = cM
		ao = cN
		ap = cO
		aq = cP
		ar = cQ
		as = cR
		goto i
	}
	bK = cE
	bL = cF
	bM = cG
	bN = cH
	bO = cI
	bP = cJ
	bQ = cK
	bR = cL
	bS = cM
	bT = cO
	bU = cP
	bV = cQ
	bW = cR
v:
	if bU == 0 {
		goto by
	}
	jn = bK
	jo = bL
	jp = bW
	jq = bM
	eh = bN
	jr = bO
	js = bP
	jt = bQ
	ju = bS
	jv = bR
	jw = bT
	jx = bV
	cY = bU
bz:
	jy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jy {
		goto ac
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jz
	if jz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ac:
	at = jn
	au = jo
	av = jp
	aa = jq
	aw = eh
	ax = jr
	ay = js
	az = jt
	aA = ju
	aB = eh
	aC = jv
	aD = jw
	aE = jx
	aF = 0
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if cZ == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
w:
	jM = m.G1
	Fn8790(m, jM+5372, aA, jM+1770)
	a = m.M
	cb = at
	cc = au
	cd = av
	a8 = aa
	c0 = 0
	c1 = aw
	c2 = ax
	c3 = ay
	ce = az
	c4 = aB
	cf = aC
	cg = aD
	ch = aE
	ci = aF
bA:
	jN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jN {
		goto ad
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jO
	if jO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ad:
	if ce == 0 {
		goto x
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jP {
		goto x
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jQ
	if jQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
x:
	if cb == 0 {
		goto y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jR {
		goto y
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jS
	if jS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	if cf == 0 {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jT {
		goto z
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jU
	if jU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
z:
	if cd == 0 {
		goto A
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jV {
		goto A
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jW
	if jW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
A:
	if cg == 0 {
		goto B
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jX {
		goto B
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jY
	if jY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if ch == 0 {
		goto C
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jZ {
		goto C
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j0
	if j0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
C:
	if cc == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
D:
	if ci == 0 {
		goto E
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto E
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
E:
	j5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j5 {
		goto ae
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = j6
	if j6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)+152))
	if c5 == 0 {
		goto F
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < j7 {
		goto F
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = j8
	if j8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+156))
	if c6 == 0 {
		goto G
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j9 {
		goto G
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ka
	if ka != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
G:
	kb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741824 <= kb {
		goto af
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = kc
	if kc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
af:
	kd = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kd {
		aG = a8
		aH = c0
		goto d
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ke
	if ke != 0 {
		aG = a8
		aH = c0
		goto d
	}
	kf = a8
	kg = c0
	kh = c1
	goto V
bi:
	ek = l2
	goto bj
j:
	jJ = 0
	at = b4
	au = jJ
	av = b5
	aa = b
	aw = d
	ax = f
	ay = e
	az = b6
	aA = b7
	aB = d
	aC = b8
	aD = b9
	aE = ca
	aF = jJ
	goto f
k:
	b4 = bY
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	ca = 0
	goto j
ag:
	jI = 0
	bY = jE
	bZ = jI
	b0 = jF
	b1 = jG
	b2 = jH
	b3 = jI
	goto k
ah:
	jE = jB
	jF = jC
	jG = jD
	jH = 0
	goto ag
H:
	jA = 0
	jB = jA
	jC = jA
	jD = ei
	goto ah
ai:
	ei = 314
	goto H
bs:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto bB
	}
	kw = m.G20
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eC, kx)
	a = m.M
	if ky == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	eD = Fn8788(m, db)
	a = m.M
	if eD == 0 {
		goto ai
	}
	ab = eD
	goto Z
e:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cn == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
I:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if eB < 1073741824 {
		goto bl
	}
	goto u
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm == 0 {
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ex {
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ey
	if ey != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl + 29034
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, cl+105968, b)
	a = m.M
	goto e
X:
	if l2 < 2 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < er {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = er + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < es {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = es + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	e = ck
	da = cj
	goto bp
aj:
	ei = 315
	goto H
a:
	jB = v
	jC = w
	jD = x
	goto ah
ak:
	ei = 319
	goto H
b:
	jE = X
	jF = g
	jG = Y
	jH = Z
	goto ag
J:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eg
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nR
	cX = 328
	nS = m.G16
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bX = Fn8778(m, nT, b+184, -2147483647)
	a = m.M
	if bX == eg {
		X = r
		Y = cX
		Z = eg
		goto b
	}
	a7 = 0
	Fn8823(m, bX, a7, a7, a7)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jl {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jm
	if jm != 0 {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	X = r
	Y = cX
	Z = a7
	goto b
al:
	bY = h
	bZ = 0
	b0 = g
	b1 = jj
	b2 = jk
	b3 = G
	goto k
K:
	b4 = h
	b5 = k
	b6 = g
	b7 = 336
	b8 = c
	b9 = 0
	ca = ef
	goto j
c:
	b4 = h
	b5 = W
	b6 = g
	b7 = T
	b8 = c
	b9 = U
	ca = V
	goto j
L:
	at = d1
	au = d2
	av = ee
	aa = d3
	aw = d4
	ax = d5
	ay = d6
	az = d7
	aA = d9
	aB = ea
	aC = d8
	aD = eb
	aE = ed
	aF = ec
	goto f
am:
	d1 = i7
	d2 = i8
	d3 = i9
	d4 = d0
	d5 = ja
	d6 = jb
	d7 = jc
	d8 = jd
	d9 = je
	ea = d0
	eb = jf
	ec = jg
	ed = jh
	ee = ji
	goto L
i:
	i5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i5 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i6
	if i6 != 0 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	bK = af
	bL = ag
	bM = ah
	bN = ai
	bO = aj
	bP = ak
	bQ = al
	bR = am
	bS = an
	bT = ap
	bU = aq
	bV = ar
	bW = as
	goto v
n:
	i4 = 0
	af = h
	ag = i4
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = cS
	ao = cT
	ap = cU
	aq = cV
	ar = i4
	as = cW
	goto i
an:
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iY {
		goto ao
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iZ
	if iZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	i0 = 342
	i1 = 0
	nM = Fn8985(m)
	a = m.M
	if nM != 0 {
		T = i0
		U = q
		V = i1
		W = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iX
	i2 = m.G1
	if aT != 0 {
		goto bE
	}
	i3 = 29034
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2 + i3
	nN = m.G34
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_Format(m, nO, i2+55203, b+80)
	a = m.M
	T = i0
	U = q
	V = i1
	W = o
	goto c
ap:
	aX = h
	S = z
	aY = B
	aZ = g
	a0 = c
	a1 = 345
	a2 = iu
	a3 = C
	a4 = D
	a5 = 0
	a6 = E
	goto h
o:
	np = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[645])))
	iB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = da
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	iC = 0
	j = m.Env.PyObject_VectorcallMethod(m, nr, b+180, int32(-2147483646), iC)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iD {
		goto aq
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iE
	if iE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aq:
	if j != 0 {
		goto bH
	}
	d1 = h
	d2 = N
	d3 = b
	d4 = d
	d5 = f
	d6 = O
	d7 = g
	d8 = aU
	d9 = 351
	ea = P
	eb = aV
	ec = iC
	ed = Q
	ee = R
	goto L
ar:
	mY = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[647])))
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	in = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if in == 0 {
		goto bI
	}
	m0 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, e, im)
	a = m.M
	p = m0
bJ:
	if p != 0 {
		goto bK
	}
	i7 = h
	i8 = B
	i9 = b
	d0 = d
	ja = f
	jb = e
	jc = g
	jd = c
	je = 345
	jf = C
	jg = bi
	jh = D
	ji = E
	goto am
as:
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mK = m.G32
	if mJ == mK {
		goto bL
	}
	bz = L
	hP = -2147483647
	aS = 0
	hQ = fr
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	l = Fn8778(m, bz, hQ, hP)
	a = m.M
	if aS == 0 {
		goto M
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hR {
		goto M
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hS
	if hS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	hT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
at:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hV
	if l != 0 {
		goto bN
	}
	T = 342
	U = q
	V = hV
	W = o
	goto c
N:
	b4 = h
	b5 = H
	b6 = g
	b7 = dS
	b8 = c
	b9 = i
	ca = dT
	goto j
bO:
	hK = 341
	by = 0
	if c != 0 {
		aX = h
		S = c
		aY = by
		aZ = g
		a0 = c
		a1 = hK
		a2 = by
		a3 = i
		a4 = by
		a5 = by
		a6 = H
		goto h
	}
	dS = hK
	dT = by
	goto N
l:
	hG = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[642])))
	dQ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[648])))
	mF = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mE, dQ, mF)
	a = m.M
	if bx == 0 {
		goto bP
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hH {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hH + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	L = bx
	goto as
bR:
	hC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hC {
		goto au
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hD
	if hD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
au:
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		q = i
		o = cA
		goto l
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		q = i
		o = cA
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = i
	o = cA
	goto l
av:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fo
	fp = m.Env.PyDict_Size(m, d)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fq + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	ld = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp != ld {
		fC = fo
		goto aw
	}
	fr = b + 184
	h = 0
bT:
	le = m.Env.PyDict_Next(m, d, b+176, b+180, b+164)
	a = m.M
	if le == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fs {
		r = dj
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fs + 1
	lf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r = lf
bV:
	if h == 0 {
		goto O
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		goto O
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	fv = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[642])))
	cs = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[649])))
	lh = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cs, lh)
	a = m.M
	if bg == 0 {
		goto bW
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fw < 1073741824 {
		goto bX
	}
	if r != bg {
		goto P
	}
	goto J
Q:
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	if J != aM {
		goto av
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = la
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	aN = Fn8778(m, lc, b+184, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	fl = 325
	if aN == di {
		v = di
		w = g
		x = fl
		goto a
	}
	cr = 0
	Fn8823(m, aN, cr, cr, cr)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fm {
		goto az
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fn
	if fn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	v = cr
	w = g
	x = fl
	goto a
bt:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	kz = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[642])))
	if eE == 0 {
		goto bY
	}
	kA = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[643])))
	kB = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, eH, dc, kB)
	a = m.M
	if bb == 0 {
		goto bZ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eI {
		ac = bb
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eI + 1
	ac = bb
aB:
	kF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+64))
	if kG != 0 {
		g = ac
		goto R
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kI
	co = 317
	kJ = m.G16
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	bc = Fn8778(m, kK, b+184, -2147483647)
	a = m.M
	if bc == dd {
		v = dd
		w = ac
		x = co
		goto a
	}
	aI = 0
	Fn8823(m, bc, aI, aI, aI)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eL {
		v = aI
		w = ac
		x = co
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eM
	if eM != 0 {
		v = aI
		w = ac
		x = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	v = aI
	w = ac
	x = co
	goto a
R:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e3 == 0 {
		goto av
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+e3<<2+12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = e4 + 1
b0:
	e5 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[642])))
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[649])))
	k5 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, k4, df, k5)
	a = m.M
	if bf == 0 {
		goto b1
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e6 {
		aM = bf
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e6 + 1
	aM = bf
	goto Q
bY:
	kL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[652])))
	kM = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, eH, de, kM)
	a = m.M
	if bd == 0 {
		goto b2
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eN {
		s = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eN + 1
	s = bd
aC:
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+64))
	if kR != 0 {
		g = s
		goto R
	}
	F = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[653])))
	kU = m.Env.PyObject_HasAttrWithError(m, e, kT)
	a = m.M
	switch kU + 1 {
	case 0:
		at = F
		au = F
		av = F
		aa = b
		aw = d
		ax = f
		ay = e
		az = s
		aA = 321
		aB = d
		aC = F
		aD = F
		aE = F
		aF = F
		goto f
	case 1:
		goto b3
	default:
		g = s
		goto R
	}
bZ:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b4
	}
	kC = m.G20
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, eJ, kD)
	a = m.M
	if kE == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	eK = Fn8788(m, dc)
	a = m.M
	if eK == 0 {
		goto aj
	}
	ac = eK
	goto aB
b2:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto b5
	}
	kN = m.G20
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, eO, kO)
	a = m.M
	if kP == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eP = Fn8788(m, de)
	a = m.M
	if eP == 0 {
		goto ak
	}
	s = eP
	goto aC
b3:
	kV = m.G1
	eQ = 322
	cp = m.Env.PyObject_Repr(m, e)
	a = m.M
	if cp == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[654])))
	kX = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kY = m.G33
	if kX == kY {
		I = cp
		goto b6
	}
	eR = Fn9012(m, cp, kW)
	a = m.M
	if eR == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	I = eR
b6:
	eS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[656])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	k1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eT = k1 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aJ = Fn9004(m, b+180, 3, eT, eU<<25>>31+int32(uint32(eU)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	if aJ == 0 {
		aK = 0
		jn = aK
		jo = aK
		jp = aK
		jq = b
		eh = d
		jr = f
		js = e
		jt = s
		ju = 322
		jv = aK
		jw = aK
		jx = aK
		cY = I
		goto bz
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	k2 = m.G16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	be = Fn8778(m, k3, b+168, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	cq = 322
	if be == e0 {
		v = eX
		w = s
		x = cq
		goto a
	}
	aL = 0
	Fn8823(m, be, aL, aL, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e1 {
		v = aL
		w = s
		x = cq
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e2
	if e2 != 0 {
		v = aL
		w = s
		x = cq
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	v = aL
	w = s
	x = cq
	goto a
b1:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aF
	}
	k6 = m.G20
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, e7, k7)
	a = m.M
	if k8 != 0 {
		goto b7
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	fb = dg
	fc = J
	fd = g
	fe = dg
	ff = 324
	goto bv
aF:
	dh = Fn8788(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	if dh != 0 {
		aM = dh
		goto Q
	}
	e8 = J
	e9 = g
	fa = 324
	goto bu
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bU:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aG
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	ly = m.Env.PyObject_IsInstance(m, e, g)
	a = m.M
	switch ly + 1 {
	case 0:
		at = h
		au = G
		av = G
		aa = b
		aw = d
		ax = f
		ay = e
		az = g
		aA = 329
		aB = d
		aC = G
		aD = G
		aE = G
		aF = G
		goto f
	case 1:
		goto b8
	default:
	}
	lz = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[657])))
	lA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto b9
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, e, fF)
	a = m.M
	c = lB
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto cb
	}
	jj = 330
	jk = 0
	goto al
aw:
	lv = m.G1
	lw = m.G6
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+48930)
	a = m.M
	X = fC
	Y = 326
	Z = 0
	goto b
cc:
	fC = r
	goto aw
P:
	lu = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp == lu {
		h = r
		goto bT
	}
	goto cc
aH:
	if 1073741823 < dl {
		goto aI
	}
	fB = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fB
	if fB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	if r == bh {
		goto J
	}
	goto P
bX:
	fA = fw + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	bh = bg
	dl = fA
	goto aH
bW:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto aJ
	}
	li = m.G20
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, fx, lj)
	a = m.M
	if lk != 0 {
		goto cd
	}
	X = r
	Y = 327
	Z = 0
	goto b
aJ:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[658])))
	ln = m.Env.PyObject_GetOptionalAttr(m, lm, cs, b+180)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dk == 0 {
		goto ce
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dk)))
	bh = dk
	dl = lo
	goto aH
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ce:
	fy = 327
	fz = 0
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp != 0 {
		X = r
		Y = fy
		Z = fz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	lq = m.G1
	lr = m.G17
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_Format(m, ls, lq+77045, b+144)
	a = m.M
	X = r
	Y = fy
	Z = fz
	goto b
aI:
	if r == bh {
		goto J
	}
	goto P
aK:
	if gD != 0 {
		goto cf
	}
	q = 0
	o = k
	goto l
S:
	bt = 0
	aX = h
	S = n
	aY = bt
	aZ = g
	a0 = dz
	a1 = dA
	a2 = bt
	a3 = bt
	a4 = bt
	a5 = bt
	a6 = f
	goto h
p:
	bY = h
	bZ = f
	b0 = g
	b1 = cu
	b2 = cv
	b3 = 0
	goto k
aL:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G32
	if lV == lW {
		goto cg
	}
	bk = K
	aO = 0
	f0 = -2147483647
	f1 = fr
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	n = Fn8778(m, bk, f1, f0)
	a = m.M
	if aO == 0 {
		goto T
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f2 {
		goto T
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f3
	if f3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	f4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aM:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	if n != 0 {
		goto ci
	}
	cu = 349
	cv = f6
	goto p
cj:
	dq = 0
	af = h
	ag = dq
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = 344
	ao = c
	ap = dq
	aq = fQ
	ar = dq
	as = A
	goto i
b8:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fR + 1
ck:
	fS = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[642])))
	do = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[648])))
	lR = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, do, lR)
	a = m.M
	if bj == 0 {
		goto cl
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fT + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	K = bj
	goto aL
b9:
	lC = m.Env.PyObject_GetAttr(m, e, fF)
	a = m.M
	c = lC
	goto ca
cb:
	lD = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[659])))
	lE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if fI == 0 {
		goto cn
	}
	lF = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, e, fH)
	a = m.M
	A = lF
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	if A != 0 {
		goto cp
	}
	jj = 331
	jk = c
	goto al
cn:
	lG = m.Env.PyObject_GetAttr(m, e, fH)
	a = m.M
	A = lG
	goto co
cp:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	lH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lH == bi {
		goto cq
	}
	k = m.Env.PyNumber_InPlaceAdd(m, A, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k != 0 {
		goto cr
	}
	dm = 0
	at = h
	au = dm
	av = A
	aa = b
	aw = d
	ax = f
	ay = e
	az = g
	aA = 333
	aB = d
	aC = c
	aD = dm
	aE = dm
	aF = bi
	goto f
cq:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
cs:
	lM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[660])))
	lN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fP == 0 {
		goto ct
	}
	lO = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, e, fO)
	a = m.M
	dn = lO
cu:
	fQ = 0
	if dn == fQ {
		goto cj
	}
	B = dn
	C = 0
	D = c
	E = A
	goto ar
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lI = m.G26
	if c == lI {
		goto aO
	}
	lJ = m.G14
	if c == lJ {
		goto aO
	}
	lK = m.G5
	if c != lK {
		goto cv
	}
aO:
	lL = m.G26
	gD = base.B2i32(c == lL)
	goto aK
cv:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fL <= fM {
		gD = fM
		goto aK
	}
	bY = h
	bZ = k
	b0 = g
	b1 = 334
	b2 = c
	b3 = fL
	goto k
ct:
	lP = m.Env.PyObject_GetAttr(m, e, fO)
	a = m.M
	dn = lP
	goto cu
cl:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto aP
	}
	lS = m.G20
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, fU, lT)
	a = m.M
	if lU != 0 {
		goto cw
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	cu = 349
	cv = fV
	goto p
aP:
	dp = Fn8788(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	if dp != 0 {
		K = dp
		goto aL
	}
	bY = h
	bZ = f
	b0 = g
	b1 = 349
	b2 = 0
	b3 = G
	goto k
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cg:
	ct = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fW + 1
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fX {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fX + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	bk = ct
	aO = dr
	f0 = 2
	f1 = b + 180
	goto ch
ci:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lX = m.G13
	if f7 == lX {
		goto cz
	}
	lY = m.G11
	if f7 != lY {
		goto cA
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if f8 != 2 {
		bm = f8
		goto aR
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		gb = f9
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ga + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gb = lZ
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	ds = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gc <= 1073741823 {
		dv = ds
		gj = gc
		gk = bl
		goto aS
	}
	bo = ds
	bp = bl
aT:
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		br = bo
		bs = bp
		goto q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm == 0 {
		gt = bo
		gu = n
		gv = bp
		goto aU
	}
	br = bo
	bs = bp
q:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dy
	N = br
	O = e
	aU = dy
	P = d
	aV = dy
	Q = bs
	R = f
	goto o
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	gz = 349
	gA = 0
	me = Fn8985(m)
	a = m.M
	if me != 0 {
		cu = gz
		cv = gA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gw
	gB = m.G1
	if aP != 0 {
		goto cC
	}
	gC = 29034
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gB + gC
	mf = m.G34
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gB+55203, b+128)
	a = m.M
	cu = gz
	cv = gA
	goto p
aU:
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
	br = gt
	bs = gv
	goto q
cE:
	gn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gn {
		goto aX
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gp
	if gp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	mb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mb)+112))
	aP = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	if aP != 0 {
		goto cF
	}
	gw = 0
	goto aV
aY:
	dz = 0
	dA = 349
	goto S
cA:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t != 0 {
		goto cE
	}
	goto aY
aS:
	*(*int32)(unsafe.Add(a, uint32(dv))) = gj + 1
	bo = dv
	bp = gk
	goto aT
cG:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	gh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gh {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gh + 1
cH:
	du = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741824 <= gi {
		bo = du
		bp = bn
		goto aT
	}
	dv = du
	gj = gi
	gk = bn
	goto aS
aR:
	if bm < 3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	l4 = m.G1
	l5 = m.G34
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, l4+106052, b+96)
	a = m.M
	goto aY
cz:
	gd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gd == 2 {
		goto cG
	}
	bm = gd
	goto aR
cI:
	dt = 0
	ge = 349
	if bm < dt {
		dz = dt
		dA = ge
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	gf = m.G1
	if bm == 1 {
		goto cJ
	}
	gg = 29034
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gf + gg
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, gf+55203, b+112)
	a = m.M
	dz = dt
	dA = ge
	goto S
cJ:
	gg = 106588
	goto cK
cF:
	bq = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bq == 0 {
		gw = 1
		goto aV
	}
	gq = 0
	mc = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	md = Fn8983(m, mc, 2)
	a = m.M
	if !(gq <= md) {
		dx = 0
		af = h
		ag = dx
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = dx
		an = 349
		ao = bq
		ap = gq
		aq = t
		ar = dx
		as = f
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		br = bq
		bs = aP
		goto q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		br = bq
		bs = aP
		goto q
	}
	gt = bq
	gu = t
	gv = aP
	goto aU
cC:
	gC = 106588
	goto cD
cf:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gF == -1 {
		ef = gE
		goto K
	}
	cw = m.Env.PyLong_FromSsize_t(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	if cw == 0 {
		ef = gE
		goto K
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	mj = m.G27
	if mi == mj {
		i = cw
		goto cL
	}
	gG = 0
	mk = Fn9009(m, b+172)
	a = m.M
	if mk < gG {
		ef = gG
		goto K
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i = ml
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mm = m.G5
	if i == mm {
		goto aZ
	}
	if i != c {
		goto cM
	}
	y = k
g:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g5 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g5 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	g6 = 0
	H = m.Env.PyObject_VectorcallMethod(m, mz, b+180, int32(-2147483646), g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g7 {
		goto a0
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g8
	if g8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	if H != 0 {
		goto cO
	}
	b4 = h
	b5 = y
	b6 = g
	b7 = 339
	b8 = c
	b9 = i
	ca = g6
	goto j
a1:
	if gR != 0 {
		goto cP
	}
	y = k
	goto g
r:
	gR = int32(uint32(cx) >> 31)
	goto a1
U:
	if bw != 0 {
		goto cQ
	}
	y = k
	goto g
cR:
	mu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = mu - mv
	goto U
a2:
	gP = 0
	if gP <= dH {
		gR = dH
		goto a1
	}
	T = 337
	U = i
	V = gP
	W = k
	goto c
aZ:
	ms = m.Env.PyObject_RichCompare(m, i, c, int32(0))
	a = m.M
	mt = Fn9014(m, ms)
	a = m.M
	dH = mt
	goto a2
cM:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = m.G27
	if gH != mn {
		goto cS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != dB {
		goto cT
	}
	bv = int32(uint32(bu) >> 3)
cU:
	if bv != 0 {
		goto cV
	}
	y = k
	goto g
cS:
	mq = m.G25
	if gH != mq {
		goto aZ
	}
	mr = Fn9013(m, i, c)
	a = m.M
	dH = mr
	goto a2
cT:
	gI = 3
	dC = bu & gI
	gJ = dB & gI
	if !(uint32(dC) <= uint32(gJ)) {
		cx = -1
		goto r
	}
	if !(uint32(gJ) <= uint32(dC)) {
		cx = 1
		goto r
	}
	gK = 3
	gL = int32(uint32(bu) >> (uint(gK) % 32))
	gM = (gL - int32(uint32(dB)>>(uint(gK)%32))) * (1 - dC)
	if gM != 0 {
		cx = gM
		goto r
	}
	bv = gL
	goto cU
cV:
	if bv == 1 {
		goto cR
	}
	gN = bv<<2 + 8
	dD = bv
	dE = c + gN
	dF = i + gN
cW:
	mo = *(*int32)(unsafe.Add(a, uint32(dF)))
	mp = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = mo - mp
	if uint32(dD) < 2 {
		bw = dG
		goto U
	}
	gO = -4
	if dG == 0 {
		dD = dD + -1
		dE = dE + gO
		dF = dF + gO
		goto cW
	}
	bw = dG
	goto U
cQ:
	if bu&2 != 0 {
		goto cX
	}
	gQ = bw
cY:
	cx = gQ
	goto r
cX:
	gQ = 0 - bw
	goto cY
cP:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[649])))
	dI = Fn8775(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	gS = 338
	dJ = 0
	if dI == dJ {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	ad = Fn9015(m, c, i)
	a = m.M
	if ad == 0 {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	gT = 338
	gU = 0
	ae = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ae == 0 {
		hu = h
		hv = ad
		hw = g
		hx = c
		hy = gT
		hz = i
		hA = gU
		hB = k
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = dI
	aQ = m.Env.PyNumber_InPlaceMultiply(m, ae, ad)
	a = m.M
	if aQ == 0 {
		gV = 0
		aX = h
		S = ad
		aY = gV
		aZ = g
		a0 = c
		a1 = gT
		a2 = ae
		a3 = i
		a4 = gU
		a5 = gV
		a6 = k
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gZ {
		goto a4
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g0
	if g0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	cy = m.Env.PyNumber_InPlaceAdd(m, k, aQ)
	a = m.M
	if cy == 0 {
		cS = 338
		cT = aQ
		cU = i
		cV = gY
		cW = k
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a5:
	g3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g3 {
		y = cy
		goto g
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g4
	if g4 != 0 {
		y = cy
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = cy
	goto g
cO:
	g9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g9 {
		goto a6
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ha
	if ha != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	hb = 0
	hc = Fn9016(m, i, c)
	a = m.M
	if !(hb <= hc) {
		dS = 340
		dT = hb
		goto N
	}
	if hc == 0 {
		q = i
		o = H
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		he = dK
		goto cZ
	}
	hd = dK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	he = hd
cZ:
	mA = m.G5
	if c != mA {
		goto c0
	}
	cz = 0
	dM = he
c1:
	if 1073741823 < dM {
		goto a7
	}
	hg = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	dN = 0
	hh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hi = hh + cz
	if dN < hi {
		goto c2
	}
	hj = dN
c3:
	if cz < 0 {
		goto c4
	}
	dO = cz
c5:
	hk = hh - dO
	hl = 0
	if hl < hk {
		goto c6
	}
	hm = hl
c7:
	aR = m.Env.PyTuple_FromArray(m, f+dO<<2+16, hm)
	a = m.M
	if aR != 0 {
		goto c8
	}
	dS = 341
	dT = dN
	goto N
c0:
	dL = Fn8988(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dL
	if dL != -1 {
		hf = dL
		goto c9
	}
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB != 0 {
		goto bO
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hf = mC
c9:
	mD = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = hf
	dM = mD
	goto c1
c8:
	cA = m.Env.PyNumber_InPlaceAdd(m, H, aR)
	a = m.M
	if cA != 0 {
		goto bR
	}
	hn = h
	ho = aR
	hp = g
	hq = c
	hr = 341
	hs = i
	ht = H
	goto bw
c2:
	hj = hi
	goto c3
c4:
	dO = hj
	goto c5
c6:
	hm = hk
	goto c7
bP:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto a8
	}
	mG = m.G20
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hI, mH)
	a = m.M
	if mI != 0 {
		goto da
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hJ
	T = 342
	U = q
	V = hJ
	W = o
	goto c
a8:
	dR = Fn8788(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	if dR != 0 {
		L = dR
		goto as
	}
	T = 342
	U = q
	V = 0
	W = o
	goto c
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
bL:
	cB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hL {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hL + 1
db:
	hM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hM {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hM + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	hN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hN {
		goto a9
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hO
	if hO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	bz = cB
	hP = 2
	aS = dU
	hQ = b + 180
	goto bM
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mL = m.G13
	if hW == mL {
		goto dd
	}
	mM = m.G11
	if hW != mM {
		goto de
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hX != 2 {
		bB = hX
		goto ba
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hZ {
		h0 = hY
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hZ + 1
	mN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h0 = mN
df:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bA
	dV = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if h1 <= 1073741823 {
		dY = dV
		h8 = h1
		h9 = bA
		goto bb
	}
	bD = dV
	bE = bA
bc:
	ia = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ia {
		bG = bD
		bH = bE
		goto s
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ib
	if ib == 0 {
		ij = bD
		ik = l
		il = bE
		goto bd
	}
	bG = bD
	bH = bE
s:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	B = bG
	C = q
	D = bH
	E = o
	goto ar
bd:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	bG = ij
	bH = il
	goto s
dg:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto be
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	mV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	aT = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	if aT != 0 {
		goto dh
	}
	iX = 0
	goto an
bf:
	cS = 342
	cT = l
	cU = q
	cV = 0
	cW = o
	goto n
de:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto dg
	}
	goto bf
bb:
	*(*int32)(unsafe.Add(a, uint32(dY))) = h8 + 1
	bD = dY
	bE = h9
	goto bc
di:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	h6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h6 + 1
dj:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741824 <= h7 {
		bD = dX
		bE = bC
		goto bc
	}
	dY = dX
	h8 = h7
	h9 = bC
	goto bb
ba:
	if bB < 3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mO = m.G1
	mP = m.G34
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+106052, b+48)
	a = m.M
	goto bf
dd:
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h2 == 2 {
		goto di
	}
	bB = h2
	goto ba
dk:
	dW = 0
	h3 = 342
	if bB < dW {
		cS = h3
		cT = l
		cU = q
		cV = dW
		cW = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	h4 = m.G1
	if bB == 1 {
		goto dl
	}
	h5 = 29034
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4 + h5
	mS = m.G34
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, h4+55203, b+64)
	a = m.M
	cS = h3
	cT = l
	cU = q
	cV = dW
	cW = o
	goto n
dl:
	h5 = 106588
	goto dm
dh:
	bF = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bF == 0 {
		iX = 1
		goto an
	}
	ie = 0
	mW = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mX = Fn8983(m, mW, 2)
	a = m.M
	if !(ie <= mX) {
		ig = 0
		aX = h
		S = bF
		aY = ig
		aZ = g
		a0 = c
		a1 = 342
		a2 = ig
		a3 = q
		a4 = ie
		a5 = u
		a6 = o
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		bG = bF
		bH = aT
		goto s
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		bG = bF
		bH = aT
		goto s
	}
	ij = bF
	ik = u
	il = aT
	goto bd
bI:
	m1 = m.Env.PyObject_GetAttr(m, e, im)
	a = m.M
	p = m1
	goto bJ
bK:
	m2 = m.G5
	if p == m2 {
		m3 = m.G1
		m4 = m.G16
		m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
		m.Env.PyErr_SetString(m, m5, m3+66830)
		a = m.M
		m6 = m.G5
		af = h
		ag = B
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = c
		an = 345
		ao = m6
		ap = C
		aq = 0
		ar = D
		as = E
		goto i
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m8 = m.G9
	if m7 != m8 {
		goto dn
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if m9 != 1 {
		goto do
	}
	z = p
m:
	nb = m.Env.PyDict_Update(m, z, d)
	a = m.M
	if -1 < nb {
		goto dp
	}
	iu = 0
	nc = m.G4
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_ExceptionMatches(m, nd)
	a = m.M
	if ne == iu {
		goto ap
	}
	nf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ng
	nh = m.G1
	ni = m.G16
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+58496, b+32)
	a = m.M
	goto ap
bg:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = it
	goto m
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iq
	na = m.G9
	cD = Fn8778(m, na, b+184, -2147483647)
	a = m.M
	if cD != 0 {
		goto dq
	}
	cE = h
	cF = B
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = g
	cL = c
	cM = 345
	cN = p
	cO = C
	cP = iq
	cQ = D
	cR = E
	goto ab
do:
	cC = m.Env.PyDict_Copy(m, p)
	a = m.M
	if cC == 0 {
		cE = h
		cF = B
		cG = b
		cH = d
		cI = f
		cJ = e
		cK = g
		cL = c
		cM = 345
		cN = p
		cO = C
		cP = 0
		cQ = D
		cR = E
		goto ab
	}
	io = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < io {
		z = cC
		goto m
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ip
	if ip == 0 {
		it = cC
		goto bg
	}
	z = cC
	goto m
dq:
	ir = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ir {
		z = cD
		goto m
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = is
	if is != 0 {
		z = cD
		goto m
	}
	it = cD
	goto bg
dp:
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iw
	if iw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	nl = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[661])))
	nm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if iy == 0 {
		goto dr
	}
	nn = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, e, ix)
	a = m.M
	bI = nn
ds:
	if bI != 0 {
		goto dt
	}
	d1 = h
	d2 = B
	d3 = b
	d4 = d
	d5 = f
	d6 = e
	d7 = g
	d8 = c
	d9 = 346
	ea = z
	eb = C
	ec = bi
	ed = D
	ee = E
	goto L
dr:
	no = m.Env.PyObject_GetAttr(m, e, ix)
	a = m.M
	bI = no
	goto ds
dt:
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(iz <= 1073741823) {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	if iA != 0 {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = B
	O = bI
	aU = c
	P = z
	aV = C
	Q = D
	R = E
	goto o
bH:
	ns = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[661])))
	nt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if iG == 0 {
		goto du
	}
	nu = m.T0[iG].(func(*base.Module, int32, int32, int32) int32)(m, j, iF, O)
	a = m.M
	iH = nu
dv:
	if 0 <= iH {
		goto dw
	}
	bJ = 352
t:
	at = h
	au = N
	av = R
	aa = b
	aw = d
	ax = f
	ay = O
	az = g
	aA = bJ
	aB = P
	aC = aU
	aD = aV
	aE = Q
	aF = j
	goto f
du:
	nv = m.Env.PyObject_SetAttr(m, j, iF, O)
	a = m.M
	iH = nv
	goto dv
dw:
	nw = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[659])))
	nx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(nx)+76))
	if iJ == 0 {
		goto dx
	}
	ny = m.T0[iJ].(func(*base.Module, int32, int32, int32) int32)(m, j, iI, R)
	a = m.M
	iK = ny
dy:
	if 0 <= iK {
		goto dz
	}
	bJ = 353
	goto t
dx:
	nz = m.Env.PyObject_SetAttr(m, j, iI, R)
	a = m.M
	iK = nz
	goto dy
dz:
	nA = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[647])))
	nB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(nB)+76))
	if iM == 0 {
		goto dA
	}
	nC = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, j, iL, P)
	a = m.M
	iN = nC
dB:
	if 0 <= iN {
		goto dC
	}
	bJ = 354
	goto t
dA:
	nD = m.Env.PyObject_SetAttr(m, j, iL, P)
	a = m.M
	iN = nD
	goto dB
dC:
	nE = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[657])))
	nF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(nF)+76))
	if iP == 0 {
		goto dD
	}
	nG = m.T0[iP].(func(*base.Module, int32, int32, int32) int32)(m, j, iO, Q)
	a = m.M
	iQ = nG
dE:
	if 0 <= iQ {
		goto dF
	}
	bJ = 355
	goto t
dD:
	nH = m.Env.PyObject_SetAttr(m, j, iO, Q)
	a = m.M
	iQ = nH
	goto dE
dF:
	nI = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[660])))
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if iS == 0 {
		goto dG
	}
	nK = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, j, iR, N)
	a = m.M
	iT = nK
dH:
	if 0 <= iT {
		goto dI
	}
	bJ = 356
	goto t
dG:
	nL = m.Env.PyObject_SetAttr(m, j, iR, N)
	a = m.M
	iT = nL
	goto dH
dI:
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iU + 1
dJ:
	cb = h
	cc = N
	cd = R
	a8 = b
	c0 = j
	c1 = d
	c2 = f
	c3 = O
	ce = g
	c4 = P
	cf = aU
	cg = aV
	ch = Q
	ci = j
	goto bA
bE:
	i3 = 106588
	goto bF
by:
	i7 = bK
	i8 = bL
	i9 = bM
	d0 = bN
	ja = bO
	jb = bP
	jc = bQ
	jd = bR
	je = bS
	jf = bT
	jg = 0
	jh = bV
	ji = bW
	goto am
}
