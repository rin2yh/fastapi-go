//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p35"
	"unsafe"
)

func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bw, b, c, bx, by, ag, bz, bA, bB, j, ah, bC, bD, bE, F, bF int32
	var bG, ai, aj, G, bH, ak, al, H, am, an, ao, bI, k, R, h, bJ int32
	var ap, bK, S, aq, T, ar, as, U, V, at, q, W, au, av, bL, bM int32
	var bN, r, aw, ax, ay, az, aA, aB, d, aC, aD, I, aE, aF, bO, bP int32
	var bQ, bR, e, aG, bS, bT, bU, aH, aI, bV, X, bW, w, aJ, aK, bX int32
	var bY, bZ, aL, l, J, aM, aN, aO, aP, aQ, aR, b0, Y, b1, x, aS int32
	var aT, b2, b3, b4, aU, f, b5, b6, Z, aa, aV, aW, aX, aY, aZ, y int32
	var s, a0, b7, a1, a2, a3, a4, a5, a6, b8, ab, b9, z, a7, a8, ca int32
	var cb, cc, a9, g, cd, ce, ac, ad, ba, bb, bc, bd, be, bf, A, t int32
	var cf, bg, bh, bi, bj, bk, bl, K, bm, bn, u, v, bo, B, C, D int32
	var E, L, N, O, P, bp, bq, n, o, p, br, bs, bt, bu, i, ae int32
	var cg, bv, Q, af int32
	_, _ = bE, bU
	bw = m.G0
	b = bw - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto G
	case 1:
		goto H
	default:
		af = 0
	}
n:
	m.G0 = b + 32
	return af
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn784(m, l0)
	a = m.M
	af = Q
	goto n
a:
	ae = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == ae {
		Q = ae
		goto c
	}
	bv = m.G1
	Fn889(m)
	a = m.M
	Fn762(m, bv+22065, i, bv+2085)
	a = m.M
	Q = ae
	goto c
d:
	if p == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if n == 0 {
		i = o
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		i = o
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		i = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto a
o:
	bp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bp {
		n = L
		o = N
		p = P
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bq
	if bq != 0 {
		n = L
		o = N
		p = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	n = L
	o = N
	p = P
	goto d
e:
	if D == 0 {
		n = B
		o = C
		p = E
		goto d
	}
	L = B
	N = C
	O = D
	P = E
	goto o
p:
	B = 0
	C = 240
	D = d
	E = e
	goto e
b:
	bo = 0
	B = bo
	C = u
	D = v
	E = bo
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	if I == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if bQ&16 == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if e != 0 {
		goto I
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG + 29032
	bS = m.G19
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aG+48262, b+16)
	a = m.M
	u = 240
	v = d
	goto b
f:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		Q = ay
		goto c
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	Q = aA
	goto c
t:
	au = m.T0[W].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if au != 0 {
		aB = at
		d = q
		aC = au
		aD = W
		goto q
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		r = q
		goto f
	}
	bL = m.G37
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = Fn795(m, av, bM)
	a = m.M
	if bN != 0 {
		goto J
	}
	u = 241
	v = q
	goto b
i:
	bJ = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if R != bJ {
		goto K
	}
	if ap <= k {
		r = h
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(bK+k<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if aq < 1073741824 {
		as = aq
		U = S
		goto u
	}
	V = S
v:
	aB = k + 1
	d = h
	aC = V
	aD = 0
	goto q
H:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	if l2 != 0 {
		goto L
	}
	B = am
	C = 240
	D = H
	E = 0
	goto e
G:
	by = m.G5
	if l2 == by {
		goto M
	}
	ag = 240
	if l2 == 0 {
		i = ag
		goto a
	}
	bz = m.G1
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+22475)
	a = m.M
	i = ag
	goto a
M:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ah + 82728
		bC = m.G42
		bD = *(*int32)(unsafe.Add(a, uint32(bC)))
		bE = m.Env.PyErr_Format(m, bD, ah+6390, b)
		a = m.M
		i = 241
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = m.G20
	if F == bF {
		goto N
	}
	bG = m.G21
	if F != bG {
		goto O
	}
N:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		k = ai
		R = F
		h = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	k = ai
	R = F
	h = j
	goto i
O:
	G = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if G == 0 {
		i = 241
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	if ak != 0 {
		at = -1
		q = G
		W = ak
		goto t
	}
	al = 0
	L = al
	N = 241
	O = G
	P = al
	goto o
L:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ao != 0 {
		at = an
		q = H
		W = ao
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = an
	R = bI
	h = H
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
	V = U
	goto v
K:
	if ap <= k {
		r = h
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+k<<2+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		V = T
		goto v
	}
	as = ar
	U = T
	goto u
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	r = q
	goto f
j:
	u = 240
	v = d
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = bl
	goto n
r:
	a6 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[0])))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ab, b9)
	a = m.M
	if z == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		g = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
	g = z
x:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ce = m.G28
	if cd == ce {
		goto Q
	}
	be = b + 28
	bf = -2147483647
	A = g
	t = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cf
	bg = Fn768(m, A, be, bf)
	a = m.M
	if t == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if bg == 0 {
		goto j
	}
	bl = bg
	goto w
I:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
S:
	aI = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	X = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[2])))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bV, X, bW)
	a = m.M
	if w == 0 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		l = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
	l = w
z:
	J = 240
	aM = m.Env.PyObject_IsInstance(m, e, l)
	a = m.M
	if aM == -1 {
		B = l
		C = J
		D = d
		E = e
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if aM == 0 {
		goto r
	}
	aR = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, Y, b1)
	a = m.M
	if x == 0 {
		goto U
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		f = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	f = x
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = m.G28
	if b5 == b6 {
		goto V
	}
	aZ = b + 28
	y = f
	s = 0
	a0 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	a1 = Fn768(m, y, aZ, a0)
	a = m.M
	if s == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if a1 == 0 {
		u = J
		v = d
		goto b
	}
	bl = a1
	goto w
T:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto X
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aK, bY)
	a = m.M
	if bZ == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aL = Fn774(m, X)
	a = m.M
	if aL == 0 {
		goto p
	}
	l = aL
	goto z
U:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto Y
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aT, b3)
	a = m.M
	if b4 == 0 {
		u = J
		v = d
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aU = Fn774(m, Y)
	a = m.M
	if aU == 0 {
		u = J
		v = d
		goto b
	}
	f = aU
	goto C
V:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aV + 1
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aW {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW + 1
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aZ = b + 24
	y = Z
	s = aa
	a0 = 2
	goto W
P:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto ab
	}
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, a8, cb)
	a = m.M
	if cc == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	a9 = Fn774(m, ab)
	a = m.M
	if a9 == 0 {
		goto j
	}
	g = a9
	goto x
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ba + 1
ac:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	be = b + 24
	bf = 2
	A = ac
	t = ad
	goto R
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var R, j4, b, ef, eg, eh, ei, ej, j5, c0, j6, bt, ek, el, j7, j8 int32
	var j9, em, S, ka, en, kb, eo, kc, kd, F, ep, eq, ke, kf, b8, b9 int32
	var er, es, et, eu, ev, bu, ew, ex, kg, kh, ey, bv, ca, ez, eA, eB int32
	var eC, eD, eE, eF, eG, G, cb, ki, c1, ad, kj, eH, bw, eI, cc, eJ int32
	var kk, bx, az, by, eK, kl, c2, km, bz, eL, eM, kn, ko, kp, eN, c3 int32
	var eO, T, eP, eQ, eR, eS, kq, kr, ks, kt, e, eT, eU, c4, eV, eW int32
	var eX, eY, eZ, c5, e0, e1, e2, d, e3, ku, kv, kw, e4, kx, ky, kz int32
	var e5, kA, kB, kC, e6, kD, kE, kF, c6, c, ae, c7, H, af, e7, kG int32
	var kH, e8, e9, fa, fb, c8, kI, fc, kJ, cd, c9, ce, fd, bA, cf, fe int32
	var h, aA, i, ag, kK, kL, ff, kM, da, fg, db, fh, dc, fi, cg, dd int32
	var fj, kN, kO, kP, fk, fl, bB, de, kQ, kR, ah, kS, fm, kT, fn, kU int32
	var kV, I, fo, fp, kW, kX, aT, aU, fq, fr, df, dg, fs, ft, aB, bC int32
	var ch, ci, fu, A, fv, fw, aV, fx, fy, kY, kZ, k0, ai, k1, fz, k2 int32
	var fA, k3, fB, k4, k5, aW, k6, bD, fC, fD, k7, fE, fF, fG, dh, k8 int32
	var k9, aj, fH, la, fI, lb, fJ, lc, ld, U, fK, fL, le, lf, aX, bE int32
	var fM, fN, di, dj, fO, fP, cj, aC, ck, cl, fQ, lg, lh, fR, fS, cm int32
	var fT, fU, fV, fW, fX, k, li, lj, lk, j, fY, ll, fZ, lm, dk, ln int32
	var lo, ak, lp, dl, lq, f0, lr, f1, ls, lt, J, lu, f2, f3, lv, lw int32
	var aY, bF, f4, f5, dm, dn, f6, f7, aD, bG, cn, co, D, f8, f9, do int32
	var lx, ga, gb, bH, ly, lz, lA, al, lB, gc, lC, gd, lD, lE, K, lF int32
	var ge, gf, lG, lH, aZ, a0, gg, gh, dp, dq, gi, gj, cp, aE, cq, bI int32
	var gk, am, gl, gm, cr, lI, lJ, gn, lK, gp, lL, lM, V, lN, gq, gr int32
	var bJ, lO, lP, an, lQ, cs, lR, gs, lS, gt, lT, lU, W, lV, gu, gv int32
	var lW, lX, a1, bK, gw, gx, dr, ds, gy, gz, aF, ct, cu, cv, gA, lY int32
	var lZ, gB, gC, X, l8, l9, ma, mb, mc, gD, gE, md, gF, gG, gH, dt int32
	var me, mf, ao, mg, cw, mh, gI, mi, gJ, mj, mk, aG, ml, gK, gL, cx int32
	var mm, mn, mo, mp, a2, gM, gN, gO, mq, cy, gP, gQ, gR, mr, ms, mt int32
	var mu, mv, gS, gT, mw, gU, gV, mx, my, mz, gW, cz, mA, mB, mC, du int32
	var ap, mD, gX, mE, gY, mF, mG, L, mH, gZ, g0, mI, mJ, a3, a4, g1 int32
	var g2, dv, dw, g3, g4, aH, cA, cB, bL, dx, aI, g5, g6, g7, mK, g8 int32
	var mL, g9, mM, ha, mN, hb, mO, hc, hd, mP, dy, mQ, bM, he, hf, mR int32
	var mS, aq, hg, mT, hh, mU, hi, mV, mW, Y, hj, hk, hl, mX, mY, hm int32
	var cC, hn, ho, hp, hq, mZ, m0, m1, m2, hr, hs, ht, m3, m4, ar, dz int32
	var dA, m5, hu, m6, hv, m7, m8, N, hw, hx, m9, na, a5, bN, hy, hz int32
	var dB, dC, hA, hB, cD, aJ, cE, bO, bP, hC, hD, dD, hE, hF, O, Z int32
	var z, aa, hG, bQ, nb, nc, nd, a6, bR, hH, hI, dE, dF, hJ, hK, aK int32
	var bS, cF, cG, E, hL, hM, hN, hO, hP, hQ, ne, nf, hR, hS, ng, hT int32
	var nh, bT, hU, hV, ni, nj, as, hW, dG, nk, hX, nl, hY, nm, nn, P int32
	var hZ, h0, no, np, a7, bU, h1, h2, dH, dI, h3, h4, aL, bV, cH, cI int32
	var bW, h5, h6, h7, h8, h9, ia, ib, ic, at, bX, nq, nr, id, ie, ns int32
	var dJ, nt, bY, ig, ih, dK, dL, nu, nv, au, nw, ii, nx, ij, ny, nz int32
	var Q, ik, il, nA, nB, a8, a9, im, in, dM, dN, io, ip, bZ, aM, cJ int32
	var cK, iq, b0, ir, is, dO, it, iu, nC, nD, nE, nF, nG, nH, aN, cL int32
	var cM, nI, nJ, nK, nL, aO, nM, nN, iv, iw, ix, cN, cO, iy, iz, iA int32
	var iB, aP, aQ, aR, av, aw, ax, ay, dP, dQ, iC, iD, iE, iF, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, cP, cQ, cR, cS, cT, B, iG, iH, nO int32
	var nP, iI, iJ, d0, iK, nQ, iL, d1, iM, iN, b1, nR, nS, nT, nU, iO int32
	var d2, iP, iQ, nV, nW, nX, d3, iR, d4, iS, d5, iT, d6, iU, iV, nY int32
	var C, d7, iW, iX, d8, nZ, d9, ba, b2, iY, iZ, i0, i1, n0, i2, i3 int32
	var n1, n2, n3, i4, n4, n5, i5, i6, bb, bc, i7, i8, i9, ja, jb, jc int32
	var n6, b3, cU, cV, jd, bd, be, bf, je, jf, jg, jh, ea, aS, b4, ab int32
	var eb, cW, n7, n8, n9, oa, ob, ec, ed, oc, ji, od, oe, of, og, bg int32
	var b5, jj, oh, oi, b6, jk, jl, jm, oj, jn, jo, bh, ok, ol, jp, jq int32
	var jr, js, jt, ju, ac, l, n, o, p, q, r, f, s, t, u, v int32
	var w, g, x, y, cX, jv, jw, cY, jx, jy, jz, jA, cZ, jB, jC, jD int32
	var jE, jF, bi, bj, bk, b7, bl, bm, ee, bn, bo, bp, bq, br, bs, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, j3 int32
	_, _, _ = nU, nX, n3
	R = 0
	j4 = m.G0
	b = j4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ef {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef + 1
bp:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eg + 1
bq:
	eh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < eh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = eh + 1
br:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ei
	ej = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[4])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[5])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, j5, c0, j6)
	a = m.M
	if bt == ei {
		goto bs
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ek {
		S = bt
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ek + 1
	S = bt
Y:
	ka = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[6])))
	kb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if eo == 0 {
		goto bt
	}
	kc = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, S, en)
	a = m.M
	F = kc
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	if F == 0 {
		jp = S
		goto Z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto aa
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	ke = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kf = m.G28
	if ke == kf {
		goto bv
	}
	ev = 0
	bu = F
	ew = b + 48 | 4
	ex = -2147483643
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh
	ey = 0
	bv = Fn3502(m, bu, ew, ex, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == ey {
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
k:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ab:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eE
	if bv == eE {
		jp = eB
		goto Z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eF {
		goto ac
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = eG
	if eG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	G = b + 52
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(cb)+92))
	c1 = ki
bx:
	ad = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ad == 0 {
		goto by
	}
	kj = m.G5
	if ad != kj {
		goto bz
	}
by:
	eH = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if eH != 0 {
		c1 = eH
		goto bx
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	bx = bw
	az = bw
	by = bw
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	eK = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[4])))
	c2 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[8])))
	km = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, kl, c2, km)
	a = m.M
	if bz == 0 {
		goto bB
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eL {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eL + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	T = bz
bD:
	eP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(eP)+56))
	if eR == 0 {
		goto ad
	}
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if eS == 0 {
		goto ad
	}
	kq = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, T, l1)
	a = m.M
	e = kq
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e != 0 {
		goto bE
	}
	eb = T
af:
	Fn3459(m, eb)
	a = m.M
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3459(m, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3459(m, n8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	n9 = m.G46
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = Fn3476(m, cb, oa)
	a = m.M
	if ob != 0 {
		goto bF
	}
	bh = 1215
e:
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3479(m, cb, ok, ol, az)
	a = m.M
	jq = bh
	jr = cW
bG:
	js = 0
	jt = jq
	ju = jr
bH:
	ac = 0
	l = l0
	n = ac
	o = l2
	p = l3
	q = ac
	r = ac
	f = js
	s = ac
	t = jt
	u = ac
	v = ac
	w = ac
	g = ju
	x = ac
	y = ac
a:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX == 0 {
		goto l
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jv {
		goto l
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jw
	if jw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
l:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cY == 0 {
		goto m
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jx {
		goto m
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jy
	if jy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	jz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jz {
		goto n
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jA
	if jA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cZ == 0 {
		goto o
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jB {
		goto o
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jC
	if jC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	jD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jD {
		goto p
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jE
	if jE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	jF = m.G1
	Fn3477(m, jF+41387, t, jF+1979)
	a = m.M
	bi = l
	bj = n
	bk = o
	b7 = p
	bl = q
	bm = r
	ee = 0
	bn = s
	bo = u
	bp = v
	bq = w
	br = x
	bs = y
ag:
	if br == 0 {
		goto q
	}
	jG = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jG {
		goto q
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jH
	if jH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
q:
	if bp == 0 {
		goto r
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jI {
		goto r
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jJ
	if jJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
r:
	if bl == 0 {
		goto s
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jK {
		goto s
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jL
	if jL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
s:
	if bj == 0 {
		goto t
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jM {
		goto t
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jN
	if jN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	if bn == 0 {
		goto u
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jO {
		goto u
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jP
	if jP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if bm == 0 {
		goto v
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jQ {
		goto v
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jR
	if jR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
v:
	if bo == 0 {
		goto w
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jS {
		goto w
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jT
	if jT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
w:
	if bq == 0 {
		goto x
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jU {
		goto x
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jV
	if jV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
x:
	if bs == 0 {
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jW {
		goto y
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jX
	if jX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
y:
	if bi == 0 {
		goto z
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jY {
		goto z
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jZ
	if jZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	if bk == 0 {
		goto A
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < j0 {
		goto A
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = j1
	if j1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	j2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < j2 {
		goto ah
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = j3
	if j3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ah:
	m.G0 = b + 112
	return ee
ai:
	jq = 1213
	jr = 0
	goto bG
bs:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto bI
	}
	j7 = m.G15
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, el, j8)
	a = m.M
	if j9 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	em = Fn3501(m, c0)
	a = m.M
	if em == 0 {
		goto ai
	}
	S = em
	goto Y
bt:
	kd = m.Env.PyObject_GetAttr(m, S, en)
	a = m.M
	F = kd
	goto bu
Z:
	js = jp
	jt = 1213
	ju = 0
	goto bH
bv:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	er = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < er {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = er + 1
bJ:
	es = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < es {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = es + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	et = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < et {
		goto aj
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	if eu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	ev = b8
	bu = b9
	ew = b + 48
	ex = 6
	goto bw
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	eI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eI + 1
bL:
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	eJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eJ + 1
bM:
	kk = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	bx = ad
	az = kk
	by = cc
	goto bA
bB:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto ak
	}
	kn = m.G15
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, eM, ko)
	a = m.M
	if kp != 0 {
		goto bN
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eN
	eb = eN
	goto af
ak:
	c3 = Fn3501(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c3
	eO = 0
	if c3 == eO {
		eb = eO
		goto af
	}
	T = c3
	goto bD
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ad:
	if eQ == 0 {
		goto bO
	}
	kr = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	if kr != 0 {
		ks = Fn3729(m, T, l1)
		a = m.M
		e = ks
		goto ae
	}
bO:
	kt = Fn3730(m, T, l1)
	a = m.M
	e = kt
	goto ae
bE:
	eT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eT {
		goto al
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eU
	if eU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c4
	if by == c4 {
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eV {
		goto B
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eW
	if eW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
B:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eX
	if bx == eX {
		goto C
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
C:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c5
	if az == c5 {
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e0 {
		goto D
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e1
	if e1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
D:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e2
	d = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	if d == e2 {
		b4 = c5
		goto f
	}
	e3 = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[9])))
	kw = m.Env.PyDict_SetItem(m, d, kv, l4)
	a = m.M
	if kw < e3 {
		b4 = e3
		goto f
	}
	e4 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[10])))
	kz = m.Env.PyDict_SetItem(m, d, ky, l7)
	a = m.M
	if kz < e4 {
		b4 = e4
		goto f
	}
	e5 = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[11])))
	kC = m.Env.PyDict_SetItem(m, d, kB, l5)
	a = m.M
	if kC < e5 {
		b4 = e5
		goto f
	}
	e6 = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[12])))
	kF = m.Env.PyDict_SetItem(m, d, kE, l6)
	a = m.M
	if kF < e6 {
		b4 = e6
		goto f
	}
	c6 = 0
	c = Fn3680(m, e, c6, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if c != 0 {
		goto bP
	}
	ae = 0
	l = l0
	n = ae
	o = l2
	p = l3
	q = ae
	r = ae
	f = ae
	s = ae
	t = 1222
	u = ae
	v = d
	w = ae
	g = c6
	x = e
	y = ae
	goto a
f:
	ab = 0
	l = l0
	n = ab
	o = l2
	p = l3
	q = ab
	r = ab
	f = ab
	s = ab
	t = 1219
	u = ab
	v = ab
	w = ab
	g = b4
	x = e
	y = ab
	goto a
bP:
	c7 = 0
	H = Fn3680(m, e, 1, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	af = 1223
	if H == c7 {
		goto E
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kG = m.G20
	if e7 == kG {
		goto bQ
	}
	kH = m.G21
	if e7 != kH {
		goto bR
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e9 {
		bA = e8
		cf = e8
		goto F
	}
	fa = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = fa
	fb = 0
	cd = fb
	c9 = fa
	ce = fb
bS:
	if 1073741823 < c9 {
		bA = cd
		cf = ce
		goto F
	}
	fd = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		bA = cd
		cf = ce
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bA = cd
	cf = ce
F:
	fe = 0
	h = fe
	aA = cf
	i = fe
bT:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA != 0 {
		goto bU
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kL = m.G20
	ff = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if kK != kL {
		goto bV
	}
	if ff <= aA {
		goto h
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	da = *(*int32)(unsafe.Add(a, uint32(kM+aA<<2)))
	fg = *(*int32)(unsafe.Add(a, uint32(da)))
	if fg < 1073741824 {
		dc = da
		fi = fg
		goto am
	}
	cg = da
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	B = cg
	iG = aA + 1
bW:
	iH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nO = m.G21
	if iH == nO {
		goto bX
	}
	nP = m.G20
	if iH != nP {
		goto bY
	}
	iI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if iI != 2 {
		b1 = iI
		goto ao
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iK {
		iL = iJ
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iK + 1
	nQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iL = nQ
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(d1)))
	if iM <= 1073741823 {
		d5 = d1
		iT = iM
		goto ap
	}
	d6 = d1
aq:
	iU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iU {
		goto ar
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iV
	if iV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	nY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = d6
	bc = nY
G:
	if i == 0 {
		goto H
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i7 {
		goto H
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i8
	if i8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i9
	if h == i9 {
		goto I
	}
	ja = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ja {
		goto I
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jb
	if jb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	jc = 0
	n6 = m.Env.PyDict_SetItem(m, d, bc, bb)
	a = m.M
	if jc <= n6 {
		h = bb
		aA = iG
		i = bc
		goto bT
	}
	b3 = 0
	l = l0
	n = bc
	o = l2
	p = l3
	q = c
	r = b3
	f = b3
	s = bb
	t = 1224
	u = b3
	v = d
	w = b3
	g = jc
	x = e
	y = b3
	goto a
E:
	aS = 0
	l = l0
	n = aS
	o = l2
	p = l3
	q = c
	r = aS
	f = aS
	s = aS
	t = af
	u = aS
	v = d
	w = aS
	g = c7
	x = e
	y = aS
	goto a
bR:
	c8 = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	if c8 == 0 {
		goto E
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kI)+112))
	if fc == 0 {
		goto E
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(H)))
	cd = fc
	c9 = kJ
	ce = -1
	goto bS
as:
	ea = 0
	l = l0
	n = i
	o = l2
	p = l3
	q = c
	r = ea
	f = je
	s = h
	t = jf
	u = ea
	v = d
	w = ea
	g = jg
	x = e
	y = jh
	goto a
d:
	je = bd
	jf = be
	jg = bf
	jh = 0
	goto as
at:
	jd = 0
	bd = jd
	be = af
	bf = jd
	goto d
i:
	bd = 0
	be = cU
	bf = cV
	goto d
h:
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto au
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
au:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	de = 1226
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[13])))
	ah = Fn3481(m, kR)
	a = m.M
	if ah == bB {
		cU = de
		cV = bB
		goto i
	}
	kS = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[14])))
	kT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fn == 0 {
		goto b0
	}
	kU = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, ah, fm)
	a = m.M
	I = kU
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	if I == 0 {
		bd = ah
		be = de
		bf = bB
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		goto av
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
av:
	kW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kX = m.G28
	if kW == kX {
		goto b2
	}
	aB = I
	bC = 0
	ch = -2147483647
	ci = G
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	fu = 0
	A = Fn3502(m, aB, ci, ch, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	Fn3459(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	if A == aV {
		cU = de
		cV = aV
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ax:
	kY = m.G5
	if l3 != kY {
		goto b3
	}
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[13])))
	ai = Fn3481(m, k0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	k1 = m.G5
	fz = 1229
	if ai != 0 {
		goto b4
	}
	cP = k1
	cQ = 0
	cR = fz
	cS = aV
K:
	cT = 0
	l = A
	n = i
	o = l2
	p = cP
	q = c
	r = cT
	f = cQ
	s = h
	t = cR
	u = cT
	v = d
	w = cT
	g = cS
	x = e
	y = cT
	goto a
bU:
	dd = m.T0[bA].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	if dd != 0 {
		B = dd
		iG = aA
		goto bW
	}
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto h
	}
	kN = m.G37
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = Fn3521(m, fj, kO)
	a = m.M
	if kP == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(dc))) = fi + 1
	cg = dc
	goto an
bV:
	if ff <= aA {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(ag+aA<<2+16)))
	fh = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fh {
		cg = db
		goto an
	}
	dc = db
	fi = fh
	goto am
b0:
	kV = m.Env.PyObject_GetAttr(m, ah, fm)
	a = m.M
	I = kV
	goto b1
b2:
	aT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fq {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq + 1
b5:
	fr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fr {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fr + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	df = 2
	dg = b + 48
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		aB = aU
		bC = aT
		ch = df
		ci = dg
		goto J
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		aB = aU
		bC = aT
		ch = df
		ci = dg
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aB = aU
	bC = aT
	ch = df
	ci = dg
	goto J
ay:
	cP = l3
	cQ = dh
	cR = fH
	cS = 0
	goto K
g:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[15])))
	lk = m.G12
	j = Fn3671(m, c, lj, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	if j != 0 {
		goto b7
	}
	cP = k
	cQ = 0
	cR = 1233
	cS = aV
	goto K
az:
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	k = fW
	goto g
b3:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[13])))
	aj = Fn3481(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	fH = 1231
	if aj == dh {
		goto ay
	}
	la = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[14])))
	lb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if fJ == 0 {
		goto b8
	}
	lc = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, aj, fI)
	a = m.M
	U = lc
b9:
	if U == 0 {
		goto ay
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fK {
		goto aA
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lf = m.G28
	if le == lf {
		goto ca
	}
	cj = -2147483647
	aC = U
	ck = 0
	cl = G
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ck
	fQ = 0
	lg = Fn3502(m, aC, cl, cj, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn3459(m, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cm != 0 {
		goto cb
	}
	fT = 0
	cP = l3
	cQ = fT
	cR = fH
	cS = fT
	goto K
b4:
	k2 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[16])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fB == 0 {
		goto cc
	}
	k4 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, ai, fA)
	a = m.M
	aW = k4
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	k6 = m.G5
	if aW != 0 {
		goto ce
	}
	bD = 0
	l = A
	n = i
	o = l2
	p = k6
	q = c
	r = bD
	f = bD
	s = h
	t = fz
	u = bD
	v = d
	w = bD
	g = aV
	x = e
	y = bD
	goto a
cc:
	k5 = m.Env.PyObject_GetAttr(m, ai, fA)
	a = m.M
	aW = k5
	goto cd
ce:
	fC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fC {
		goto aC
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fD
	if fD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	k7 = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < fE {
		k = aW
		goto g
	}
	fF = m.G5
	fG = fE + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	if fG == 0 {
		fW = aW
		fX = fF
		goto az
	}
	k = aW
	goto g
b8:
	ld = m.Env.PyObject_GetAttr(m, aj, fI)
	a = m.M
	U = ld
	goto b9
ca:
	aX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	bE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fM + 1
cf:
	fN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fN + 1
cg:
	di = 2
	dj = b + 48
	fO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fO {
		cj = di
		aC = bE
		ck = aX
		cl = dj
		goto L
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fP
	if fP != 0 {
		cj = di
		aC = bE
		ck = aX
		cl = dj
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	cj = di
	aC = bE
	ck = aX
	cl = dj
	goto L
cb:
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(fU <= 1073741823) {
		k = cm
		goto g
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = fV
	if fV != 0 {
		k = cm
		goto g
	}
	fW = cm
	fX = l3
	goto az
b7:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fY
	ll = m.G5
	fZ = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < fZ {
		goto ch
	}
	lm = m.G5
	*(*int32)(unsafe.Add(a, uint32(lm))) = fZ + 1
ch:
	dk = m.G5
	if l2 != dk {
		goto ci
	}
	O = A
	Z = dk
	z = dk
	aa = fY
aD:
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hG {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hG + 1
cj:
	bQ = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bQ != 0 {
		goto ck
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ib = c
	ic = nb
cl:
	at = 0
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	Fn3459(m, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	Fn3459(m, at)
	a = m.M
	Fn3459(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	Fn3459(m, ib)
	a = m.M
	Fn3459(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	Fn3626(m, bX, b+84, b+80, b+76)
	a = m.M
	Fn3478(m, bX, b+88, b+92, b+96)
	a = m.M
	nq = m.G5
	if z == nq {
		goto aE
	}
	nr = m.G5
	if l7 == nr {
		goto aF
	}
	id = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < id {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = id + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	ie = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ns
	dJ = 0
	nt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[18])))
	bY = m.Env.PyObject_VectorcallMethod(m, nt, b+48, int32(-2147483645), dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	Fn3459(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if bY != 0 {
		goto cn
	}
	cL = dJ
	cM = 1256
M:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3479(m, bX, nI, nJ, nK)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3459(m, nL)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	nM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3459(m, nM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	nN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3459(m, nN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	iv = cL
	iw = cM
	ix = aO
co:
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = iv
	s = h
	t = iw
	u = z
	v = d
	w = aa
	g = ix
	x = e
	y = 0
	goto a
N:
	dZ = 0
	l = A
	n = i
	o = l2
	p = k
	q = c
	r = j
	f = dZ
	s = h
	t = 1236
	u = dX
	v = d
	w = dZ
	g = dY
	x = e
	y = dZ
	goto a
O:
	l = A
	n = i
	o = D
	p = k
	q = c
	r = j
	f = dR
	s = h
	t = dS
	u = dT
	v = d
	w = dU
	g = dV
	x = e
	y = dW
	goto a
aG:
	iF = 0
	dR = iC
	dS = 1237
	dT = iD
	dU = iF
	dV = iE
	dW = iF
	goto O
P:
	iC = 0
	iD = dP
	iE = dQ
	goto aG
b:
	dR = av
	dS = aw
	dT = ax
	dU = V
	dV = ay
	dW = 0
	goto O
c:
	av = 0
	aw = aP
	ax = aQ
	ay = aR
	goto b
aH:
	iB = 0
	av = iB
	aw = iz
	ax = iA
	ay = iB
	goto b
aI:
	av = hb
	aw = hg
	ax = aI
	ay = 0
	goto b
j:
	iy = 0
	l = cC
	n = i
	o = D
	p = k
	q = c
	r = j
	f = iy
	s = h
	t = cN
	u = aI
	v = d
	w = V
	g = cO
	x = e
	y = iy
	goto a
ci:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[13])))
	ak = Fn3481(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	lp = m.G5
	dl = 0
	if ak == dl {
		dX = lp
		dY = dl
		goto N
	}
	lq = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[14])))
	lr = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if f1 == 0 {
		goto cp
	}
	ls = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, ak, f0)
	a = m.M
	J = ls
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	lu = m.G5
	if J == 0 {
		dX = lu
		dY = dl
		goto N
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f2 {
		goto aJ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f3
	if f3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	lv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lw = m.G28
	if lv == lw {
		goto cr
	}
	aD = J
	bG = 0
	cn = G
	co = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	D = Fn3502(m, aD, cn, co, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	Fn3459(m, bG)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f8 {
		goto aK
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f9
	if f9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aK:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = do
	lx = m.G5
	if D == do {
		dX = lx
		dY = do
		goto N
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aL:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[13])))
	lA = m.G5
	al = Fn3481(m, lz)
	a = m.M
	if al == bH {
		dP = lA
		dQ = bH
		goto P
	}
	lB = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[19])))
	lC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if gd == 0 {
		goto cs
	}
	lD = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, al, gc)
	a = m.M
	K = lD
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	lF = m.G5
	if K == 0 {
		iC = al
		iD = lF
		iE = bH
		goto aG
	}
	ge = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aM:
	lG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lH = m.G28
	if lG == lH {
		goto cu
	}
	cp = -2147483647
	aE = K
	cq = G
	bI = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	gk = 0
	am = Fn3502(m, aE, cq, cp, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	Fn3459(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gl {
		goto aN
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gm
	if gm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	lI = m.G5
	if am == cr {
		dP = lI
		dQ = cr
		goto P
	}
	lJ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[20])))
	lK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if gp == 0 {
		goto cv
	}
	lL = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, am, gn)
	a = m.M
	V = lL
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	lN = m.G5
	if V == 0 {
		dP = lN
		dQ = cr
		goto P
	}
	gq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gq {
		goto aO
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gr
	if gr != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aO:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[19])))
	an = Fn3481(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	lQ = m.G5
	cs = 1238
	if an == bJ {
		aP = cs
		aQ = lQ
		aR = bJ
		goto c
	}
	lR = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[21])))
	lS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if gt == 0 {
		goto cx
	}
	lT = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, an, gs)
	a = m.M
	W = lT
cy:
	lV = m.G5
	if W == 0 {
		aP = cs
		aQ = lV
		aR = bJ
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gu {
		goto aP
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gv
	if gv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	lX = m.G28
	if lW == lX {
		goto cz
	}
	aF = W
	ct = 0
	cu = G
	cv = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	gA = 0
	lY = Fn3502(m, aF, cu, cv, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3459(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l8 = m.G5
	if X == 0 {
		iz = cs
		iA = l8
		goto aH
	}
	l9 = m.G11
	if X == l9 {
		goto aR
	}
	ma = m.G12
	if X == ma {
		goto aR
	}
	mb = m.G5
	if X != mb {
		goto cA
	}
aR:
	mc = m.G11
	gF = base.B2i32(X == mc)
cB:
	gG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gG {
		goto aS
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gH
	if gH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt
	if gF != 0 {
		goto cC
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[22])))
	ao = Fn3481(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	mg = m.G5
	cw = 1239
	if ao == 0 {
		aP = cw
		aQ = mg
		aR = dt
		goto c
	}
	mh = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[23])))
	mi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gJ == 0 {
		goto cD
	}
	mj = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, ao, gI)
	a = m.M
	aG = mj
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	ml = m.G5
	if aG == 0 {
		aP = cw
		aQ = ml
		aR = dt
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gK {
		goto aT
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gL
	if gL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	mo = m.G67
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	a2 = Fn3502(m, mp, b+48|4, -2147483645, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	gM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aU:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gO
	mq = m.G5
	if a2 == gO {
		aP = cw
		aQ = mq
		aR = cx
		goto c
	}
	cy = 0
	Fn3531(m, a2, cy, cy, cy)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gP {
		goto aV
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gQ
	if gQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aV:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	mr = m.G5
	av = gR
	aw = cw
	ax = mr
	ay = cy
	goto b
cp:
	lt = m.Env.PyObject_GetAttr(m, ak, f0)
	a = m.M
	J = lt
	goto cq
cr:
	aY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f4 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f4 + 1
cF:
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f5 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	dm = 2
	dn = b + 48
	f6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f6 {
		aD = aY
		bG = bF
		cn = dn
		co = dm
		goto Q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f7
	if f7 != 0 {
		aD = aY
		bG = bF
		cn = dn
		co = dm
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aD = aY
	bG = bF
	cn = dn
	co = dm
	goto Q
cs:
	lE = m.Env.PyObject_GetAttr(m, al, gc)
	a = m.M
	K = lE
	goto ct
cu:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gg {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gg + 1
cH:
	gh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gh {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gh + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	dp = 2
	dq = b + 48
	gi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gi {
		cp = dp
		aE = a0
		cq = dq
		bI = aZ
		goto R
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gj
	if gj != 0 {
		cp = dp
		aE = a0
		cq = dq
		bI = aZ
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	cp = dp
	aE = a0
	cq = dq
	bI = aZ
	goto R
cv:
	lM = m.Env.PyObject_GetAttr(m, am, gn)
	a = m.M
	V = lM
	goto cw
cx:
	lU = m.Env.PyObject_GetAttr(m, an, gs)
	a = m.M
	W = lU
	goto cy
cz:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	bK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gw + 1
cJ:
	gx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gx {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx + 1
cK:
	dr = 2
	ds = b + 48
	gy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gy {
		aF = bK
		ct = a1
		cu = ds
		cv = dr
		goto S
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gz
	if gz != 0 {
		aF = bK
		ct = a1
		cu = ds
		cv = dr
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aF = bK
	ct = a1
	cu = ds
	cv = dr
	goto S
cA:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	md = m.G5
	if gE < gD {
		aP = cs
		aQ = md
		aR = gD
		goto c
	}
	gF = gE
	goto cB
cC:
	ms = m.G11
	if j == ms {
		goto aW
	}
	mt = m.G12
	if j == mt {
		goto aW
	}
	mu = m.G5
	if j != mu {
		goto cL
	}
aW:
	mv = m.G11
	gU = base.B2i32(j == mv)
cM:
	if gU == 0 {
		goto cN
	}
	gV = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[25])))
	mz = m.Env.PyDict_SetItem(m, d, my, D)
	a = m.M
	gW = m.G5
	if mz < gV {
		goto cO
	}
	O = A
	Z = D
	z = gW
	aa = V
	goto aD
cD:
	mk = m.Env.PyObject_GetAttr(m, ao, gI)
	a = m.M
	aG = mk
	goto cE
cL:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	mw = m.G5
	if gS <= gT {
		gU = gT
		goto cM
	}
	av = 0
	aw = 1241
	ax = mw
	ay = gS
	goto b
cN:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[13])))
	mC = m.G5
	du = 1244
	ap = Fn3481(m, mB)
	a = m.M
	if ap == cz {
		aP = du
		aQ = mC
		aR = cz
		goto c
	}
	mD = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[26])))
	mE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gY == 0 {
		goto cP
	}
	mF = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, ap, gX)
	a = m.M
	L = mF
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	mH = m.G5
	if L == 0 {
		av = ap
		aw = du
		ax = mH
		ay = cz
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gZ {
		goto aX
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g0
	if g0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aX:
	mI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mJ = m.G28
	if mI == mJ {
		goto cR
	}
	aH = L
	cA = -2147483648
	cB = G
	bL = 0
T:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	aI = Fn3502(m, aH, cB, cA, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	Fn3459(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	g5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g5 {
		goto aY
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g6
	if g6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g7
	mK = m.G5
	if aI != 0 {
		goto cS
	}
	g8 = 0
	dR = g8
	dS = du
	dT = mK
	dU = V
	dV = g7
	dW = g8
	goto O
cO:
	av = 0
	aw = 1242
	ax = gW
	ay = gV
	goto b
cP:
	mG = m.Env.PyObject_GetAttr(m, ap, gX)
	a = m.M
	L = mG
	goto cQ
cR:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = g1 + 1
cT:
	g2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g2 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = g2 + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	dv = 1
	dw = b + 48
	g3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g3 {
		aH = a4
		cA = dv
		cB = dw
		bL = a3
		goto T
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g4
	if g4 != 0 {
		aH = a4
		cA = dv
		cB = dw
		bL = a3
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aH = a4
	cA = dv
	cB = dw
	bL = a3
	goto T
cS:
	mL = m.G5
	g9 = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < g9 {
		goto aZ
	}
	mM = m.G5
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = ha
	if ha != 0 {
		goto aZ
	}
	mN = m.G5
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
aZ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hb
	mO = m.G5
	if l7 == mO {
		goto a0
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < hc {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = hc + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	hd = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mP
	dy = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[18])))
	bM = m.Env.PyObject_VectorcallMethod(m, mQ, b+48, int32(-2147483645), dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	Fn3459(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	if bM != 0 {
		goto cW
	}
	av = 0
	aw = 1246
	ax = aI
	ay = dy
	goto b
a0:
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[13])))
	aq = Fn3481(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	hg = 1247
	if aq == 0 {
		goto aI
	}
	mT = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[28])))
	mU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if hi == 0 {
		goto cX
	}
	mV = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, aq, hh)
	a = m.M
	Y = mV
cY:
	if Y == 0 {
		goto aI
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hj {
		goto a1
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hk
	if hk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hl {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hl + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[29])))
	hm = 0
	cC = m.Env.PyObject_VectorcallMethod(m, mY, b+48, int32(-2147483646), hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
	Fn3459(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		goto a2
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a2:
	if cC == 0 {
		iz = hg
		iA = aI
		goto aH
	}
	hp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hp {
		goto a3
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hq
	if hq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	mZ = m.G11
	if l4 == mZ {
		goto a4
	}
	m0 = m.G12
	if l4 == m0 {
		goto a4
	}
	m1 = m.G5
	if l4 != m1 {
		goto c0
	}
a4:
	m2 = m.G11
	ht = base.B2i32(l4 == m2)
c1:
	if ht != 0 {
		goto c2
	}
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[13])))
	ar = Fn3481(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	dz = 0
	dA = 1249
	if ar == dz {
		cN = dA
		cO = dz
		goto j
	}
	m5 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[30])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hv == 0 {
		goto c3
	}
	m7 = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, ar, hu)
	a = m.M
	N = m7
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	if N == 0 {
		cN = dA
		cO = dz
		goto j
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hw {
		goto a5
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hx
	if hx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	na = m.G28
	if m9 == na {
		goto c5
	}
	cD = -2147483647
	aJ = N
	cE = G
	bO = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = Fn3502(m, aJ, cE, cD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	Fn3459(m, bO)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hC {
		goto a6
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hD
	if hD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a6:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	if bP == dD {
		cN = dA
		cO = dD
		goto j
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hE {
		goto a7
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hF
	if hF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
c2:
	O = cC
	Z = D
	z = aI
	aa = V
	goto aD
cW:
	he = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < he {
		goto a8
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hf
	if hf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto a0
cX:
	mW = m.Env.PyObject_GetAttr(m, aq, hh)
	a = m.M
	Y = mW
	goto cY
c0:
	hr = 0
	hs = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if hr <= hs {
		ht = hs
		goto c1
	}
	cN = 1248
	cO = hr
	goto j
c3:
	m8 = m.Env.PyObject_GetAttr(m, ar, hu)
	a = m.M
	N = m8
	goto c4
c5:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hy {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hy + 1
c6:
	hz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hz {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hz + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	dB = 2
	dC = b + 48
	hA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hA {
		cD = dB
		aJ = a5
		cE = dC
		bO = bN
		goto U
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hB
	if hB != 0 {
		cD = dB
		aJ = a5
		cE = dC
		bO = bN
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	cD = dB
	aJ = a5
	cE = dC
	bO = bN
	goto U
ck:
	nc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nd = m.G28
	if nc != nd {
		aK = c
		bS = 0
		cF = G
		cG = -2147483646
		goto V
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hH {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hH + 1
c8:
	hI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hI {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hI + 1
c9:
	dE = 3
	dF = b + 48
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hJ {
		aK = bR
		bS = a6
		cF = dF
		cG = dE
		goto V
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hK
	if hK != 0 {
		aK = bR
		bS = a6
		cF = dF
		cG = dE
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aK = bR
	bS = a6
	cF = dF
	cG = dE
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	E = Fn3502(m, aK, cF, cG, bQ)
	a = m.M
	Fn3459(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hL {
		goto a9
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hM
	if hM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a9:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hO {
		goto ba
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hP
	if hP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ba:
	hQ = 0
	if E == hQ {
		ib = hQ
		ic = hN
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ne = m.G5
	if z == ne {
		goto bb
	}
	nf = m.G5
	if l7 == nf {
		goto bc
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = hR + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	hS = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	hT = 0
	nh = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[18])))
	bT = m.Env.PyObject_VectorcallMethod(m, nh, b+48, int32(-2147483645), hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	Fn3459(m, l7)
	a = m.M
	if bT != 0 {
		goto db
	}
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = 0
	s = h
	t = 1256
	u = z
	v = d
	w = aa
	g = hT
	x = e
	y = E
	goto a
bb:
	ia = *(*int32)(unsafe.Add(a, uint32(E)))
	if ia <= 1073741823 {
		goto dc
	}
	bi = O
	bj = i
	bk = Z
	b7 = k
	bl = c
	bm = j
	ee = E
	bn = h
	bo = z
	bp = d
	bq = aa
	br = e
	bs = E
	goto ag
bc:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[13])))
	as = Fn3481(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	hW = 0
	dG = 1257
	if as != 0 {
		goto dd
	}
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = 0
	s = h
	t = dG
	u = z
	v = d
	w = aa
	g = hW
	x = e
	y = E
	goto a
db:
	hU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hU {
		goto bd
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hV
	if hV != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto bc
dd:
	nk = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[30])))
	nl = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if hY == 0 {
		goto de
	}
	nm = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, as, hX)
	a = m.M
	P = nm
df:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	if P != 0 {
		goto dg
	}
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = 0
	s = h
	t = dG
	u = z
	v = d
	w = aa
	g = hW
	x = e
	y = E
	goto a
de:
	nn = m.Env.PyObject_GetAttr(m, as, hX)
	a = m.M
	P = nn
	goto df
dg:
	hZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hZ {
		goto be
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h0
	if h0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	no = *(*int32)(unsafe.Add(a, uint32(P)+4))
	np = m.G28
	if no == np {
		goto dh
	}
	aL = P
	bV = 0
	cH = G
	cI = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = Fn3502(m, aL, cH, cI, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	Fn3459(m, bV)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h5 {
		goto bf
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h6
	if h6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bf:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h7
	if bW != 0 {
		goto di
	}
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = 0
	s = h
	t = dG
	u = z
	v = d
	w = aa
	g = h7
	x = e
	y = E
	goto a
dh:
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h1 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = h1 + 1
dj:
	h2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h2 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = h2 + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	dH = 2
	dI = b + 48
	h3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h3 {
		aL = a7
		bV = bU
		cH = dI
		cI = dH
		goto W
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h4
	if h4 != 0 {
		aL = a7
		bV = bU
		cH = dI
		cI = dH
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aL = a7
	bV = bU
	cH = dI
	cI = dH
	goto W
di:
	h8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h8 {
		goto bg
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h9
	if h9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto bb
dc:
	*(*int32)(unsafe.Add(a, uint32(E))) = ia + 1
	bi = O
	bj = i
	bk = Z
	b7 = k
	bl = c
	bm = j
	ee = E
	bn = h
	bo = z
	bp = d
	bq = aa
	br = e
	bs = E
	goto ag
aE:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3479(m, bX, nC, nD, nE)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3522(m, bX, nF, nG, nH)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	iv = aN
	iw = 1252
	ix = at
	goto co
aF:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = 1257
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[13])))
	au = Fn3481(m, nv)
	a = m.M
	if au == dK {
		cL = dK
		cM = dL
		goto M
	}
	nw = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[30])))
	nx = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if ij == 0 {
		goto dl
	}
	ny = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, au, ii)
	a = m.M
	Q = ny
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	if Q != 0 {
		goto dn
	}
	cL = au
	cM = dL
	goto M
cn:
	ig = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ig {
		goto bh
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ih
	if ih != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aF
dl:
	nz = m.Env.PyObject_GetAttr(m, au, ii)
	a = m.M
	Q = nz
	goto dm
dn:
	ik = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ik {
		goto bi
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = il
	if il != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bi:
	nA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nB = m.G28
	if nA == nB {
		goto do
	}
	bZ = 0
	aM = Q
	cJ = G
	cK = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	iq = 0
	b0 = Fn3502(m, aM, cJ, cK, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	Fn3459(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ir {
		goto bj
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = is
	if is != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bj:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	if b0 == dO {
		cL = dO
		cM = dL
		goto M
	}
	it = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < it {
		goto bk
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iu
	if iu != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aE
do:
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	im = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < im {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = im + 1
dp:
	in = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < in {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = in + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	dM = 2
	dN = b + 48
	io = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < io {
		bZ = a8
		aM = a9
		cJ = dN
		cK = dM
		goto X
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ip
	if ip != 0 {
		bZ = a8
		aM = a9
		cJ = dN
		cK = dM
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bZ = a8
	aM = a9
	cJ = dN
	cK = dM
	goto X
bY:
	C = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if C == 0 {
		goto at
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iW = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < iW {
		goto bl
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = iX
	if iX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bl:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d8
	nZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	ba = m.T0[d9].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	if ba == d8 {
		iY = d8
		goto dr
	}
	b2 = m.T0[d9].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if b2 != 0 {
		goto ds
	}
	iY = 1
dr:
	iZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iZ {
		goto bm
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i0
	if i0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bm:
	i1 = 0
	n0 = Fn3691(m)
	a = m.M
	if n0 != 0 {
		cU = af
		cV = i1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iY
	i2 = m.G1
	if ba != 0 {
		goto dt
	}
	i3 = 18628
du:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i2 + i3
	n1 = m.G38
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, i2+37992, b+32)
	a = m.M
	bd = 0
	be = af
	bf = i1
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(d5))) = iT + 1
	d6 = d5
	goto aq
dv:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	iR = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iR {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iR + 1
dw:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	iS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741824 <= iS {
		d6 = d4
		goto aq
	}
	d5 = d4
	iT = iS
	goto ap
ao:
	if b1 < 3 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nR = m.G1
	nS = m.G38
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_Format(m, nT, nR+88972, b)
	a = m.M
	iO = 0
	bd = iO
	be = af
	bf = iO
	goto d
bX:
	iN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if iN == 2 {
		goto dv
	}
	b1 = iN
	goto ao
dx:
	d2 = 0
	if b1 < d2 {
		cU = af
		cV = d2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1
	iP = m.G1
	if b1 == 1 {
		goto dy
	}
	iQ = 18628
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iP + iQ
	nV = m.G38
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_Format(m, nW, iP+37992, b+16)
	a = m.M
	bd = 0
	be = af
	bf = d2
	goto d
dy:
	iQ = 89434
	goto dz
ds:
	i4 = 0
	n4 = m.T0[d9].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	n5 = Fn3690(m, n4, 2)
	a = m.M
	if i4 <= n5 {
		goto dA
	}
	je = b2
	jf = af
	jg = C
	jh = i4
	goto as
dt:
	i3 = 89434
	goto du
dA:
	i5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i5 {
		bb = b2
		bc = ba
		goto G
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i6
	if i6 != 0 {
		bb = b2
		bc = ba
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bb = b2
	bc = ba
	goto G
bF:
	ec = m.G1
	Fn3477(m, ec+41387, 1215, ec+1979)
	a = m.M
	Fn3478(m, cb, b+100, b+108, b+104)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[31])))
	oc = m.G5
	if ed == oc {
		goto dB
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	od = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	oe = m.G10
	if ji == oe {
		goto bn
	}
	if od&268435456 == 0 {
		goto bn
	}
dB:
	of = m.Env.PyNumber_Remainder(m, ed, l1)
	a = m.M
	bg = of
dC:
	b5 = 1217
	if bg == 0 {
		bh = b5
		goto e
	}
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	oh = m.G38
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	b6 = Fn3502(m, oi, b+52, -2147483647, jj)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jk {
		goto bo
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jl
	if jl != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bo:
	if b6 == 0 {
		bh = b5
		goto e
	}
	jm = 0
	oj = m.G5
	Fn3531(m, b6, jm, jm, oj)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jn {
		bh = b5
		goto e
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jo
	if jo != 0 {
		bh = b5
		goto e
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	bh = b5
	goto e
bn:
	og = m.Env.PyUnicode_Format(m, ed, l1)
	a = m.M
	bg = og
	goto dC
}
func Fn4044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, iY, b, db, iZ, b0, i0, aq, dc, dd, i1, i2, i3, de, b1, ar int32
	var df, dg, dh, di, dj, i4, dk, i5, b2, i6, a4, dl, b3, dm, i7, i8 int32
	var i9, dn, b4, ja, b5, jb, as, do, dp, jc, jd, je, dq, b6, at, dr int32
	var ds, dt, du, b7, dv, jf, b8, jg, a5, dw, dx, dy, jh, ji, jj, dz int32
	var b9, ca, jk, jl, jm, jn, jo, dA, dB, dC, dD, cb, dE, dF, G, H int32
	var dG, dH, dI, dJ, dK, a6, dL, cc, h, dM, dN, jp, cd, jq, au, dO int32
	var dP, jr, js, jt, dQ, ce, av, dR, dS, dT, dU, cf, a7, ju, jv, jw int32
	var jx, jy, a8, dV, a9, cg, dW, dX, ch, jz, dY, dZ, jA, jB, jC, d0 int32
	var jD, d1, ci, aw, jE, jF, jG, jH, jI, ba, d2, bb, cj, d3, d4, d5 int32
	var d6, jJ, ck, jK, ax, d7, d8, jL, jM, jN, d9, cl, I, jO, jP, bc int32
	var bd, ea, eb, ec, ed, ay, ad, ee, ef, jQ, eg, eh, ei, ej, ek, d int32
	var el, em, J, en, eo, jR, cm, ep, jS, jT, eq, jU, jV, jW, er, es int32
	var et, eu, ae, be, ev, ew, ex, ey, jX, jY, ez, eA, eB, jZ, az, eC int32
	var eD, eE, eF, eG, j0, j1, eH, eI, eJ, j2, bf, bg, C, eK, eL, eM int32
	var j3, j4, j5, j6, j7, cn, j8, j9, i, co, eN, eO, eP, ka, kb, eQ int32
	var eR, cp, eS, kc, eT, bh, eU, eV, aA, kd, ke, kf, kg, cq, eW, eX int32
	var kh, ki, kj, cr, eY, aB, eZ, cs, e0, e1, k, e2, e3, e4, ct, kk int32
	var cu, cv, aC, e5, e6, e7, e8, kl, e9, fa, km, kn, ko, fb, kp, kq int32
	var fc, fd, g, cw, j, fe, kr, cx, ks, aD, ff, fg, kt, ku, kv, fh int32
	var cy, bi, kw, kx, af, cz, fi, fj, cA, cB, cC, fk, fl, bj, bk, K int32
	var ky, c, fm, fn, fo, cD, fp, fq, cE, cF, kz, cG, U, kA, fr, cH int32
	var fs, cI, ft, kB, fu, fv, kC, fw, kD, kE, kF, fx, bl, bm, fy, fz int32
	var fA, fB, fC, ag, kG, cJ, V, kH, fD, cK, fE, cL, fF, kI, cM, fG int32
	var L, fH, fI, kJ, kK, kL, fJ, aE, bn, fK, fL, fM, fN, fO, fP, bo int32
	var kM, kN, kO, N, fQ, kP, fR, kQ, kR, kS, kT, kU, bp, fS, fT, fU int32
	var kV, kW, kX, fV, kY, cN, kZ, k0, bq, fW, fX, br, fY, cO, k1, k2 int32
	var f, W, fZ, k3, k4, f0, f1, bs, f2, k5, f3, cP, f4, f5, aF, k6 int32
	var k7, k8, k9, cQ, f6, f7, la, lb, lc, aG, f8, cR, f9, cS, ga, gb int32
	var l, gc, gd, cT, ld, cU, ah, ge, gf, gg, gh, le, gi, gj, lf, lg int32
	var lh, gk, li, lj, gl, gm, e, X, bt, lk, ll, lm, gn, ln, gp, cV int32
	var lo, lp, aH, lq, gq, gr, lr, ls, O, cW, lt, gs, lu, gt, lv, lw int32
	var cX, gu, gv, lx, ly, gw, lz, gx, cY, gy, gz, gA, cZ, gB, bu, lA int32
	var lB, lC, lD, lE, gC, bv, lF, lG, ai, gD, gE, gF, gG, bw, gH, gI int32
	var gJ, gK, gL, lH, gM, aI, lI, lJ, aj, lK, c0, gN, ak, lL, lM, lN int32
	var gO, gP, lO, gQ, gR, c1, gS, gT, gU, aJ, lP, lQ, lR, lS, lT, gV int32
	var gW, gX, c2, gY, gZ, bx, by, aK, aL, aM, g0, lU, g1, g2, g3, lV int32
	var lW, bz, g4, g5, g6, g7, lX, lY, bA, g8, g9, lZ, l3, l4, l5, c3 int32
	var c4, l6, l7, l8, l9, c5, ma, mb, aN, ha, hb, mc, md, me, hc, n int32
	var o, p, bB, hd, he, hf, hg, hh, P, aO, hi, bC, hj, hk, hl, hm int32
	var hn, ho, hp, hq, mf, mg, bD, hr, hs, ht, hu, hv, al, bE, bF, mh int32
	var mi, bG, hw, hx, hy, hz, hA, hB, c6, aP, hC, bH, mj, bI, bJ, hD int32
	var hE, hF, hG, aQ, hH, hI, aR, aS, Y, Z, aa, hJ, ab, Q, R, S int32
	var r, am, ac, bK, hK, hL, hM, bL, hN, hO, hP, bM, hQ, hR, hS, hT int32
	var hU, hV, D, c7, mk, hW, hX, c8, hY, aT, hZ, c9, h0, s, bN, t int32
	var h1, ml, h2, da, mm, mn, aU, bO, h3, h4, h5, h6, h7, h8, bP, h9 int32
	var ia, ib, ic, id, ie, ig, an, bQ, bR, mo, mp, bS, ih, ii, ij, ik int32
	var il, im, T, in, bT, io, ip, iq, ir, is, it, bU, iu, iv, iw, bV int32
	var ix, iy, iz, bW, iA, iB, ao, ap, aV, E, F, aW, u, v, w, x int32
	var y, z, A, B, bX, iC, iD, bY, iE, iF, bZ, iG, iH, iI, iJ, aX int32
	var aY, aZ, a0, a1, a2, a3, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, iX int32
	var mq float64
	_, _, _, _, _, _, _, _, _ = j7, kg, kj, ko, k9, lc, lh, mi, mp
	q = 0
	iY = m.G0
	b = iY - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	db = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[32])))
	b0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[33])))
	i0 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, b0, i0)
	a = m.M
	if aq == q {
		goto bd
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dc + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	ar = aq
bf:
	df = 0
	dg = Fn4037(m, l0, ar)
	a = m.M
	if dg < df {
		b3 = df
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	i4 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[32])))
	if dg == dj {
		goto bg
	}
	i5 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[34])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, dk, b2, i6)
	a = m.M
	if a4 == 0 {
		goto bh
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= dl {
		h = a4
		goto h
	}
	dL = dl
	cc = a4
bi:
	*(*int32)(unsafe.Add(a, uint32(cc))) = dL + 1
	h = cc
h:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	dN = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[32])))
	cd = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[35])))
	jq = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jp, cd, jq)
	a = m.M
	if au == dM {
		goto bj
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	av = au
bl:
	dR = 0
	dS = Fn4045(m, l1, av)
	a = m.M
	if dS < dR {
		ch = dR
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto ah
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	if dS == cf {
		goto bm
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jv
	jw = m.G38
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = Fn3901(m, jx, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jy
	Fn3881(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = 622
	dV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dV == a7 {
		E = cf
		F = a8
		goto b
	}
	a9 = 0
	Fn3994(m, dV, a9)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dW {
		ap = a9
		aV = a8
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = dX
	if dX != 0 {
		ap = a9
		aV = a8
		goto i
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	ap = a9
	aV = a8
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	E = ap
	F = aV
b:
	aW = 0
	u = aW
	v = aW
	w = E
	x = h
	y = F
	z = aW
	A = aW
	B = aW
a:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bX == 0 {
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iC {
		goto o
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iD
	if iD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bY == 0 {
		goto p
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iE {
		goto p
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iF
	if iF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bZ == 0 {
		goto q
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iG {
		goto q
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iH
	if iH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
q:
	iI = m.G1
	Fn3895(m, iI+26256, y, iI+820)
	a = m.M
	iJ = 0
	aX = u
	aY = v
	aZ = w
	a0 = x
	a1 = z
	a2 = A
	a3 = B
bn:
	if a0 == 0 {
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iK {
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iL
	if iL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
r:
	if aY == 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iM {
		goto s
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iN
	if iN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if a3 == 0 {
		goto t
	}
	iO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iO {
		goto t
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iP
	if iP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if a2 == 0 {
		goto u
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iQ {
		goto u
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iR
	if iR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if a1 == 0 {
		goto v
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iS {
		goto v
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iT
	if iT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	if aX == 0 {
		goto w
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iU {
		goto w
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iV
	if iV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	if aZ == 0 {
		goto x
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iW {
		goto x
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iX
	if iX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	m.G0 = b + 176
	return iJ
ai:
	a6 = 0
	u = dH
	v = a6
	w = dI
	x = a6
	y = dJ
	z = dK
	A = a6
	B = a6
	goto a
c:
	dG = 0
	dH = dG
	dI = G
	dJ = H
	dK = dG
	goto ai
bg:
	ja = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[37])))
	jb = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, dk, b5, jb)
	a = m.M
	if as == 0 {
		goto bo
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = do + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	at = as
bq:
	dr = 0
	ds = Fn4037(m, l0, at)
	a = m.M
	if ds < dr {
		dx = dr
		goto aj
	}
	dt = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	if ds == b7 {
		goto br
	}
	dv = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[32])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[38])))
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jf, b8, jg)
	a = m.M
	if a5 == 0 {
		goto bs
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if dw < 1073741824 {
		dL = dw
		cc = a5
		goto bi
	}
	h = a5
	goto h
bh:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto al
	}
	i7 = m.G15
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dm, i8)
	a = m.M
	if i9 != 0 {
		goto bt
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	G = dn
	H = 615
	goto c
m:
	G = b3
	H = 614
	goto c
bd:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto am
	}
	i1 = m.G15
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, dd, i2)
	a = m.M
	if i3 != 0 {
		goto bu
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = de
	b3 = de
	goto m
am:
	b1 = Fn3919(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	if b1 != 0 {
		ar = b1
		goto bf
	}
	b3 = 0
	goto m
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
al:
	b4 = Fn3919(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	if b4 != 0 {
		h = b4
		goto h
	}
	G = 0
	H = 615
	goto c
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
br:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jl
	jm = m.G38
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = Fn3901(m, jn, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jo
	Fn3881(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ca
	dA = 619
	dB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dB != 0 {
		goto bv
	}
	dC = 0
	dH = dC
	dI = dC
	dJ = dA
	dK = b7
	goto ai
bs:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto an
	}
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_GivenExceptionMatches(m, dy, ji)
	a = m.M
	if jj != 0 {
		goto bw
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	G = dz
	H = 617
	goto c
aj:
	G = dx
	H = 616
	goto c
bo:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ao
	}
	jc = m.G15
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dp, jd)
	a = m.M
	if je != 0 {
		goto bx
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dq
	G = dq
	H = 616
	goto c
ao:
	b6 = Fn3919(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	if b6 != 0 {
		at = b6
		goto bq
	}
	dx = 0
	goto aj
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
an:
	b9 = Fn3919(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	if b9 != 0 {
		h = b9
		goto h
	}
	G = 0
	H = 617
	goto c
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bv:
	dD = 0
	Fn3994(m, dB, dD)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	G = dD
	H = dA
	goto c
bm:
	jz = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[40])))
	if l2 == dY {
		goto aq
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jA = m.G26
	if dZ != jA {
		goto by
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ci = (jB ^ -1) & 1
ar:
	if ci == 0 {
		goto aq
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jF
	jG = m.G38
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = Fn3901(m, jH, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jI
	Fn3881(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	ba = 624
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d2 == aw {
		E = aw
		F = ba
		goto b
	}
	bb = 0
	Fn3994(m, d2, bb)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	d3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < d3 {
		ap = bb
		aV = ba
		goto i
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = d4
	if d4 != 0 {
		ap = bb
		aV = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	E = bb
	F = ba
	goto b
n:
	E = ch
	F = 621
	goto b
bj:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto as
	}
	jr = m.G15
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_GivenExceptionMatches(m, dP, js)
	a = m.M
	if jt != 0 {
		goto bz
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dQ
	ch = dQ
	goto n
as:
	ce = Fn3919(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	if ce != 0 {
		av = ce
		goto bl
	}
	ch = 0
	goto n
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
aq:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d5
	d6 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[32])))
	ck = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[42])))
	jK = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, ck, jK)
	a = m.M
	if ax == d5 {
		goto bA
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d7 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	I = ax
bC:
	jO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jP = m.G28
	if jO == jP {
		goto bD
	}
	ay = I
	ad = 0
	ee = b + 112 | 4
	ef = -2147483645
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	jQ = Fn3901(m, ay, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jQ
	if ad == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d != 0 {
		goto bF
	}
	E = ei
	F = 628
	goto b
by:
	jC = m.G27
	if dZ == jC {
		mq = *(*float64)(unsafe.Add(a, uint32(l2)+8))
		ci = base.F64_ne(mq, float64(0))
		goto ar
	}
	d0 = 0
	jD = m.Env.PyObject_RichCompare(m, l2, dY, int32(3))
	a = m.M
	d1 = Fn3984(m, jD)
	a = m.M
	if d0 <= d1 {
		ci = d1
		goto ar
	}
	E = d0
	F = 623
	goto b
bA:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto au
	}
	jL = m.G15
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, d8, jM)
	a = m.M
	if jN != 0 {
		goto bG
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d9
	E = d9
	F = 628
	goto b
au:
	cl = Fn3919(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	if cl != 0 {
		I = cl
		goto bC
	}
	E = 0
	F = 628
	goto b
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bD:
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ea + 1
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eb + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	ay = bd
	ad = bc
	ee = b + 112
	ef = 4
	goto bE
bF:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
bJ:
	J = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	en = 630
	if J == 0 {
		aR = en
		aS = el
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eo + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h
	jR = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[40])))
	ep = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ep {
		eq = cm
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ep + 1
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[40])))
	eq = jT
bL:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	jW = m.Env.PyObject_VectorcallMethod(m, jV, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jW
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < et {
		goto ax
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eu
	if eu != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	be = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if be == ae {
		ab = en
		Q = ae
		R = ae
		S = ae
		r = ae
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ev {
		goto ay
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ew
	if ew != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ex {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ex + 1
bM:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	ez = m.Env.PyObject_VectorcallMethod(m, jY, b+112, int32(-2147483647), ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		az = ez
		goto bN
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bO:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	az = jZ
bN:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eC
	if az != 0 {
		goto bP
	}
	Y = 631
	Z = 0
	aa = eC
f:
	hJ = 0
	ab = Y
	Q = Z
	R = hJ
	S = hJ
	r = aa
e:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	bK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bK == ac {
		goto z
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hK {
		goto z
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hL
	if hL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
z:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hM
	bL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bL == hM {
		goto A
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hN {
		goto A
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hO
	if hO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hP
	bM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bM == hP {
		goto B
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hQ {
		goto B
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hR
	if hR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hS
	if r == hS {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hT {
		goto C
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hU
	if hU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	hV = *(*int32)(unsafe.Add(a, uint32(am)+92))
	D = *(*int32)(unsafe.Add(a, uint32(hV)))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(hV))) = c7
	if D == c7 {
		goto bQ
	}
	mk = m.G5
	if D != mk {
		goto bR
	}
bQ:
	if D == 0 {
		goto D
	}
	hW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hW {
		goto D
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hX
	if hX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	h0 = 0
	s = h0
	bN = c7
	t = h0
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	Fn3896(m, am, b+152, b+156, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h1 {
		h2 = d
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h1 + 1
	ml = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h2 = ml
bT:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h2
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[45])))
	aU = m.Env.PyObject_VectorcallMethod(m, mn, b+112, int32(-2147483647), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	bO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bO == da {
		goto E
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < h3 {
		goto E
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h4
	if h4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
E:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h5
	if aU == h5 {
		goto bU
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h6 {
		goto az
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = h7
	if h7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	h8 = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bN
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h9
	if bP == h9 {
		goto F
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ia {
		goto F
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ib
	if ib != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
F:
	if t == 0 {
		goto G
	}
	ic = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ic {
		goto G
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = id
	if id != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ie {
		goto H
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ig
	if ig != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		goto aA
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if mo == an {
		goto aA
	}
	mp = m.Env.PyException_SetTraceback(m, bR, an)
	a = m.M
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = bR
	if bS == 0 {
		goto I
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ih {
		goto I
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ii
	if ii != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
I:
	if bQ == 0 {
		goto J
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ij {
		goto J
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ik
	if ik != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
J:
	if an == 0 {
		goto K
	}
	il = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < il {
		goto K
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = im
	if im != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	u = T
	v = d
	w = T
	x = h
	y = ab
	z = Q
	A = R
	B = S
	goto a
g:
	Y = aR
	Z = 0
	aa = aS
	goto f
bP:
	eD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eD {
		goto aB
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eE
	if eE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
bV:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eG
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	eH = m.Env.PyObject_VectorcallMethod(m, j1, b+112, int32(-2147483647), eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		bf = eH
		goto bW
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bX:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bf = j2
bW:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	C = 633
	if bf == bg {
		aR = C
		aS = bg
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	if eL == 0 {
		goto bY
	}
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if eM != 0 {
		goto bZ
	}
bY:
	j3 = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = j3
	j4 = m.G1
	j5 = m.G13
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, j4+52105, b)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cn
	Y = C
	Z = cn
	aa = cn
	goto f
bZ:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[47])))
	i = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, bf, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	if i == 0 {
		aR = C
		aS = bg
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eN = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eN {
		goto aC
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = eO
	if eO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ka = m.G21
	if eP == ka {
		goto b0
	}
	kb = m.G20
	if eP != kb {
		goto b1
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eQ != 2 {
		aA = eQ
		goto aD
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eS {
		eT = eR
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eS + 1
	kc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eT = kc
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cp
	bh = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eU {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eU + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	cs = bh
aE:
	e0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e0 {
		goto aF
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e1
	if e1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	g = cs
L:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	fe = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[32])))
	cx = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[42])))
	ks = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cx, ks)
	a = m.M
	if aD == cw {
		goto b4
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ff {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ff + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	bi = aD
b6:
	kw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	kx = m.G28
	if kw == kx {
		goto b7
	}
	bj = b + 112 | 4
	bk = -2147483645
	K = 0
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	ky = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c = Fn3901(m, ky, bj, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if K == 0 {
		goto N
	}
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fm {
		goto N
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fn
	if fn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fo
	cD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c != 0 {
		goto b8
	}
	cE = fo
aH:
	ab = 634
	Q = 0
	R = g
	S = j
	r = cE
	goto e
b9:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto aI
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if e4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	kk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(kk)+112))
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	if cv == ct {
		e5 = ct
		goto ca
	}
	aC = m.T0[cu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aC
	if aC != 0 {
		goto cb
	}
	e5 = 1
ca:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e6 {
		goto aJ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e7
	if e7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	e8 = 0
	kl = Fn3998(m)
	a = m.M
	if kl != 0 {
		aR = C
		aS = e8
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e5
	e9 = m.G1
	if cv != 0 {
		goto cc
	}
	fa = 18628
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9 + fa
	km = m.G38
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, e9+37992, b+96)
	a = m.M
	Y = C
	Z = 0
	aa = e8
	goto f
aK:
	e2 = 0
	Y = C
	Z = e2
	aa = e2
	goto f
b1:
	k = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if k != 0 {
		goto b9
	}
	goto aK
ce:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cr
	eY = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eY {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eY + 1
cf:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eZ {
		cs = aB
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eZ + 1
	cs = aB
	goto aE
aD:
	if aA < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kd = m.G1
	ke = m.G38
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, kd+88972, b+64)
	a = m.M
	goto aK
b0:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eV == 2 {
		goto ce
	}
	aA = eV
	goto aD
cg:
	cq = 0
	if aA < cq {
		aR = C
		aS = cq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	eW = m.G1
	if aA == 1 {
		goto ch
	}
	eX = 18628
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW + eX
	kh = m.G38
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, eW+37992, b+80)
	a = m.M
	Y = C
	Z = 0
	aa = cq
	goto f
ch:
	eX = 89434
	goto ci
cb:
	fb = 0
	kp = m.T0[cu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	kq = Fn3997(m, kp, 2)
	a = m.M
	if kq < fb {
		Y = C
		Z = fb
		aa = k
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fc {
		g = aC
		goto L
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fd
	if fd != 0 {
		g = aC
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = aC
	goto L
cc:
	fa = 89434
	goto cd
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(cF)+92))
	cG = kz
cj:
	U = *(*int32)(unsafe.Add(a, uint32(cG)))
	if U == 0 {
		goto ck
	}
	kA = m.G5
	if U != kA {
		goto cl
	}
ck:
	fr = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if fr != 0 {
		cG = fr
		goto cj
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cH
	fu = cH
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		fw = c
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fv + 1
	kC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fw = kC
cn:
	kD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fw
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[48])))
	fx = 0
	bl = m.Env.PyObject_VectorcallMethod(m, kF, b+112, int32(-2147483646), fx)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bm == fx {
		goto O
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fy {
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fz
	if fz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if bl != 0 {
		goto co
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fA
	P = fA
	aO = 636
j:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hi
	bC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bC == hi {
		goto P
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hj {
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hk
	if hk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
P:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hl
	if P == hl {
		goto Q
	}
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hm {
		goto Q
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hn
	if hn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	ho = m.G1
	Fn3895(m, ho+26256, aO, ho+820)
	a = m.M
	Fn3896(m, cF, b+168, b+172, b+164)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hp {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hp + 1
cp:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hq
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bD = m.Env.PyObject_VectorcallMethod(m, mg, b+112, int32(-2147483647), hq)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hr {
		goto aL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hs
	if hs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if bD != 0 {
		goto cq
	}
	aP = 644
cr:
	hC = *(*int32)(unsafe.Add(a, uint32(cF)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hC)))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(hC))) = mj
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bH == 0 {
		goto R
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hD {
		goto R
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hE
	if hE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	if bJ == 0 {
		goto S
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hF {
		goto S
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hG
	if hG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
S:
	aQ = 0
	if bI == aQ {
		ab = aP
		Q = c
		R = g
		S = j
		r = aQ
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hH {
		ab = aP
		Q = c
		R = g
		S = j
		r = aQ
		goto e
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hI
	if hI != 0 {
		ab = aP
		Q = c
		R = g
		S = j
		r = aQ
		goto e
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ab = aP
	Q = c
	R = g
	S = j
	r = aQ
	goto e
b4:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto aM
	}
	kt = m.G15
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, fg, ku)
	a = m.M
	if kv != 0 {
		goto cs
	}
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fh
	cE = fh
	goto aH
aM:
	cy = Fn3919(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cy
	if cy != 0 {
		bi = cy
		goto b6
	}
	cE = 0
	goto aH
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
b7:
	af = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	cz = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fi + 1
ct:
	fj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fj {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fj + 1
cu:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	cB = 4
	cC = b + 112
	fk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fk {
		bj = cC
		bk = cB
		K = af
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = fl
	if fl != 0 {
		bj = cC
		bk = cB
		K = af
		goto M
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	bj = cC
	bk = cB
	K = af
	goto M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fs + 1
cv:
	cI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cI
	ft = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ft {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ft + 1
cw:
	kB = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	fu = kB
	goto cm
co:
	fB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fB {
		goto aN
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fC
	if fC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cJ = kG
cx:
	V = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if V == 0 {
		goto cy
	}
	kH = m.G5
	if V != kH {
		goto cz
	}
cy:
	fD = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if fD != 0 {
		cJ = fD
		goto cx
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	cM = cK
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fG + 1
cB:
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	if L == 0 {
		goto aO
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fH {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fH + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = j
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fI {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fI + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kJ
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[49])))
	fJ = 0
	aE = m.Env.PyObject_VectorcallMethod(m, kL, b+112, int32(-2147483646), fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bn == fJ {
		goto T
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fK {
		goto T
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fL
	if fL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fM {
		goto aP
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fN
	if fN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	if aE == 0 {
		goto aO
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fO {
		goto aQ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fP
	if fP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aQ:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	kM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3881(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	kN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3881(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn3881(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bo
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fV + 1
cF:
	kY = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cN = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[48])))
	bq = m.Env.PyObject_VectorcallMethod(m, k0, b+112, int32(-2147483646), cN)
	a = m.M
	Fn3881(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	if bq != 0 {
		goto cG
	}
	n = 0
	o = cN
	p = 641
d:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bB == 0 {
		goto U
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hd {
		goto U
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = he
	if he != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
U:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hf
	if o == hf {
		P = n
		aO = p
		goto j
	}
	hg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hg {
		P = n
		aO = p
		goto j
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hh
	if hh != 0 {
		P = n
		aO = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	P = n
	aO = p
	goto j
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	fE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fE {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fE + 1
cH:
	cL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cL
	fF = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fF {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fF + 1
cI:
	kI = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	cM = kI
	goto cA
cJ:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	md = *(*int32)(unsafe.Add(a, uint32(b)+144))
	me = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3897(m, ag, mc, md, me)
	a = m.M
	hc = 0
	n = hc
	o = hc
	p = 638
	goto d
aO:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn3881(m, kO)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	Fn3881(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	Fn3881(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	Fn3881(m, N)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if fQ == N {
		fR = N
		goto cK
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = kP
cK:
	kQ = m.G60
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.G70
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = Fn3990(m, fR, kT, kR)
	a = m.M
	if kU == 0 {
		goto cJ
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = fS
	if bp == fS {
		goto V
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fT {
		goto V
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU
	if fU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3897(m, ag, kV, kW, kX)
	a = m.M
	goto cE
cG:
	fW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fW {
		goto aR
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fX
	if fX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aR:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
cL:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[50])))
	f = m.Env.PyObject_VectorcallMethod(m, k2, b+112, int32(-2147483647), cO)
	a = m.M
	Fn3881(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	W = 642
	if f == 0 {
		n = br
		o = 0
		p = W
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k3 = m.G21
	if fZ == k3 {
		goto cM
	}
	k4 = m.G20
	if fZ != k4 {
		goto cN
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f0 != 2 {
		aF = f0
		goto aS
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f2 {
		f3 = f1
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = f2 + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f3 = k5
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	cP = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < f4 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = f4 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	cS = bs
aT:
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ga {
		goto aU
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gb
	if gb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e = cS
W:
	X = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	lk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn3881(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	ll = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3881(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	lm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3881(m, lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gn {
		gp = d
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gn + 1
	ln = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gp = ln
cQ:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gp
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[45])))
	aH = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	lq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn3881(m, lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	if aH != 0 {
		goto cR
	}
	u = e
	v = d
	w = X
	x = h
	y = 647
	z = c
	A = g
	B = j
	goto a
cN:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l == 0 {
		n = br
		o = f
		p = W
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gc {
		goto aV
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gd
	if gd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	ld = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ld)+112))
	ah = m.T0[cU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	if ah == cT {
		gf = cT
		goto cS
	}
	ge = m.T0[cU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ge
	if ge != 0 {
		goto cT
	}
	gf = 1
cS:
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto aW
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	le = Fn3998(m)
	a = m.M
	if le != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	gi = m.G1
	if ah != 0 {
		goto cV
	}
	gj = 18628
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi + gj
	lf = m.G38
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, gi+37992, b+48)
	a = m.M
cU:
	n = 0
	o = 0
	p = W
	goto d
cX:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	f8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f8 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f8 + 1
cY:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cR
	f9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < f9 {
		cS = aG
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = f9 + 1
	cS = aG
	goto aT
aS:
	if aF < 3 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k6 = m.G1
	k7 = m.G38
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+88972, b+16)
	a = m.M
	n = br
	o = f
	p = W
	goto d
cM:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f5 == 2 {
		goto cX
	}
	aF = f5
	goto aS
cZ:
	cQ = 0
	if aF < cQ {
		n = cQ
		o = f
		p = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	f6 = m.G1
	if aF == 1 {
		goto c0
	}
	f7 = 18628
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6 + f7
	la = m.G38
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, f6+37992, b+32)
	a = m.M
	n = cQ
	o = f
	p = W
	goto d
c0:
	f7 = 89434
	goto c1
cT:
	gk = 0
	li = m.T0[cU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lj = Fn3997(m, li, 2)
	a = m.M
	if gk <= lj {
		goto c2
	}
	n = l
	o = gk
	p = W
	goto d
cV:
	gj = 89434
	goto cW
c2:
	gl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gl {
		e = ah
		goto W
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gm
	if gm != 0 {
		e = ah
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = ah
	goto W
cR:
	gq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gq {
		goto aX
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gr
	if gr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[51])))
	O = Fn3898(m, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	cW = 655
	if O == 0 {
		u = e
		v = d
		w = X
		x = h
		y = cW
		z = c
		A = g
		B = j
		goto a
	}
	lt = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[52])))
	lu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gt == 0 {
		goto c3
	}
	lv = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, O, gs)
	a = m.M
	cX = lv
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	if cX == 0 {
		u = e
		v = d
		w = X
		x = h
		y = cW
		z = c
		A = g
		B = j
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gu {
		goto aY
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gv
	if gv != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aY:
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[53])))
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gw
	lz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gx = Fn4046(m, lz, ly)
	a = m.M
	if gx < gw {
		u = e
		v = d
		w = X
		x = h
		y = cW
		z = c
		A = g
		B = j
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gy {
		goto aZ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gz
	if gz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aZ:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gA
	if gx == gA {
		goto a0
	}
	cZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3893(m, cZ, b+148, b+144, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	gB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gB {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gB + 1
c5:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[46])))
	lC = m.Env.PyObject_VectorcallMethod(m, lB, b+112, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lC
	Fn3881(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	lD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if lD != 0 {
		goto c6
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aK = bu
	aL = lE
	aM = 658
k:
	Fn3881(m, aK)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g0
	Fn3881(m, aL)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3881(m, lU)
	a = m.M
	Fn3881(m, g0)
	a = m.M
	g1 = m.G1
	Fn3895(m, g1+26256, aM, g1+820)
	a = m.M
	Fn3896(m, cZ, b+172, b+164, b+168)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g2 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g2 + 1
c7:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[45])))
	bz = m.Env.PyObject_VectorcallMethod(m, lW, b+112, int32(-2147483647), g3)
	a = m.M
	Fn3881(m, e)
	a = m.M
	if bz != 0 {
		goto c8
	}
	c4 = 665
a1:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3897(m, cZ, l6, l7, l8)
	a = m.M
	u = e
	v = d
	w = X
	x = h
	y = c4
	z = c
	A = g
	B = j
	goto a
c3:
	lw = m.Env.PyObject_GetAttr(m, O, gs)
	a = m.M
	cX = lw
	goto c4
a0:
	aN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	if aN != 0 {
		goto c9
	}
	u = e
	v = d
	w = X
	x = h
	y = 669
	z = c
	A = g
	B = j
	goto a
da:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3881(m, l9)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	ma = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3881(m, ma)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	mb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3881(m, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	goto a0
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gC {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gC + 1
db:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[54])))
	ai = m.Env.PyObject_VectorcallMethod(m, lG, b+112, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ai
	Fn3881(m, c)
	a = m.M
	gD = 658
	gE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai == bv {
		aK = gE
		aL = bv
		aM = gD
		goto k
	}
	gF = 0
	gG = Fn4045(m, gE, ai)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gG < gF {
		aK = bw
		aL = gF
		aM = gD
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gH {
		goto a2
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gI
	if gI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a3:
	if gG != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gL {
		gM = c
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gL + 1
	lH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gM = lH
dc:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gM
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[46])))
	aj = m.Env.PyObject_VectorcallMethod(m, lJ, b+112, int32(-2147483647), aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn3881(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	c0 = 659
	if aj == aI {
		bx = aI
		by = c0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	gN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gN {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gN + 1
dd:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[54])))
	lN = m.Env.PyObject_VectorcallMethod(m, lM, b+112, int32(-2147483647), ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lN
	Fn3881(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	gO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gO == ak {
		bx = ak
		by = c0
		goto l
	}
	gP = Fn4045(m, aj, gO)
	a = m.M
	if -1 < gP {
		goto de
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aK = lO
	aL = ak
	aM = c0
	goto k
l:
	aK = 0
	aL = bx
	aM = by
	goto k
a4:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lQ
	lR = m.G71
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = Fn3901(m, lS, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lT
	Fn3881(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	gV = 661
	gW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gW == aJ {
		bx = aJ
		by = gV
		goto l
	}
	gX = 0
	Fn3994(m, gW, gX)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gY {
		goto a5
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gZ
	if gZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bx = gX
	by = gV
	goto l
de:
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gS {
		goto a7
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gT
	if gT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
a7:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gU
	if gP == gU {
		goto da
	}
	goto a4
c8:
	g4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g4 {
		goto a8
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g5
	if g5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a8:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g6 + 1
df:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[45])))
	bA = m.Env.PyObject_VectorcallMethod(m, lY, b+112, int32(-2147483647), g7)
	a = m.M
	Fn3881(m, c)
	a = m.M
	if bA == 0 {
		c4 = 666
		goto a1
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g8 {
		goto a9
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g9
	if g9 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a9:
	lZ = m.Env.PyThreadState_Get(m)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3972(m, lZ, l3, l4, l5)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c3
	c4 = 667
	goto a1
c9:
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ha {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ha + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = e
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hb + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iJ = aN
	aX = e
	aY = d
	aZ = X
	a0 = h
	a1 = c
	a2 = g
	a3 = j
	goto bn
cq:
	ht = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ht {
		goto ba
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hu
	if hu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ba:
	hv = m.Env.PyThreadState_Get(m)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bF == 0 {
		goto bb
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if mh == al {
		goto bb
	}
	mi = m.Env.PyException_SetTraceback(m, bF, al)
	a = m.M
bb:
	bG = *(*int32)(unsafe.Add(a, uint32(hv)+88))
	*(*int32)(unsafe.Add(a, uint32(hv)+88)) = bF
	if bG == 0 {
		goto X
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hw {
		goto X
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hx
	if hx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
X:
	if bE == 0 {
		goto Y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hy {
		goto Y
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hz
	if hz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Y:
	if al == 0 {
		goto Z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hA {
		goto Z
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hB
	if hB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	aP = 645
	goto cr
bR:
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hY {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hY + 1
di:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aT != 0 {
		goto dj
	}
	c9 = 0
bc:
	s = c9
	bN = D
	t = c8
	goto bS
dj:
	hZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hZ {
		c9 = aT
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hZ + 1
	c9 = aT
	goto bc
bU:
	in = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(in))) = bN
	if bT == 0 {
		goto aa
	}
	io = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < io {
		goto aa
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ip
	if ip != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aa:
	if t == 0 {
		goto ab
	}
	iq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iq {
		goto ab
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ir
	if ir != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if s == 0 {
		goto ac
	}
	is = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < is {
		goto ac
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = it
	if it != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bU == 0 {
		goto ad
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iu {
		goto ad
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iv
	if iv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iw
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bV == iw {
		goto ae
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ix {
		goto ae
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iy
	if iy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ae:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iz
	bW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bW == iz {
		goto af
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iA {
		goto af
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iB
	if iB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
af:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ao
	u = ao
	v = d
	w = ao
	x = h
	y = 647
	z = Q
	A = R
	B = S
	goto a
}
func Fn6658(m *base.Module, l0 int32) int32 {
	a := m.M
	var je, e, jf, c8, jg, jh, ji, c9, da, bG, b9, db, dc, dd, de, df int32
	var dg, ca, jj, jk, jl, jm, cb, dh, cc, di, jn, dj, cd, jo, dk, jp int32
	var dl, dm, dn, do, dp, dq, dr, ce, v, bc, ds, dt, cf, jq, jr, aF int32
	var bH, ap, js, jt, du, dv, ju, dw, dx, cg, bd, jv, jw, ch, bI, ci int32
	var cj, bJ, bK, ck, bL, cl, cm, jx, jy, dy, dz, bM, jz, bN, dA, dB int32
	var jA, dC, dD, jB, L, dE, jC, dF, jD, dG, jE, dH, jF, dI, jG, dJ int32
	var jH, dK, jI, dL, jJ, dM, jK, dN, dO, dP, cn, aG, aH, jL, jM, jN int32
	var dQ, jO, dR, jP, dS, jQ, dT, jR, dU, jS, dV, jT, dW, jU, be, bf int32
	var dX, dY, dZ, d0, d1, jV, d2, jW, jX, jY, d3, bg, d4, d5, d6, d7 int32
	var jZ, j0, co, j1, j2, j3, d8, d9, ea, eb, ec, ed, ee, j4, j5, j6 int32
	var j7, j8, cp, j9, ka, kb, kc, cq, kd, ke, ef, kf, kg, kh, ki, kj int32
	var kk, kl, km, T, kn, ko, kp, eg, aI, eh, ei, kq, kr, ks, ej, ek int32
	var cr, kt, ku, aJ, el, kv, kw, kx, em, en, cs, ky, kz, aK, eo, kA int32
	var kB, kC, ep, eq, bO, kD, kE, aL, er, kF, kG, kH, es, et, eu, kI int32
	var kJ, aq, ev, kK, ew, aM, ex, kL, kM, kN, ey, ez, eA, eB, eC, kO int32
	var kP, ar, eD, kQ, eE, aN, eF, kR, kS, kT, eG, eH, eI, eJ, ct, kU int32
	var kV, aO, eK, kW, kX, kY, eL, eM, bP, kZ, k0, aP, eN, k1, k2, k3 int32
	var eO, eP, eQ, k4, k5, as, eR, k6, eS, aQ, eT, k7, k8, k9, eU, eV int32
	var eW, eX, cu, la, lb, lc, N, eY, eZ, bQ, e0, aR, e1, ld, le, lf int32
	var e2, e3, aS, e4, lg, lh, li, e5, e6, e7, e8, e9, lj, lk, at, fa int32
	var ll, fb, aT, fc, lm, ln, lo, fd, fe, ff, fg, cv, lp, lq, w, cw int32
	var fh, fi, aU, fj, aV, fk, lr, ls, lt, fl, fm, aW, fn, lu, lv, lw int32
	var fo, fp, aX, fq, lx, ly, lz, fr, fs, ft, fu, cx, lA, lB, x, cy int32
	var fv, fw, aY, fx, aZ, fy, lC, lD, lE, fz, fA, a0, fB, lF, lG, lH int32
	var fC, fD, a1, fE, lI, lJ, lK, fF, fG, fH, fI, fJ, lL, lM, au, fK int32
	var lN, fL, a2, fM, lO, lP, lQ, fN, fO, fP, fQ, lR, lS, av, lT, lU int32
	var lV, cz, fR, a3, a4, fS, fT, fU, fV, fW, fX, lW, lX, lY, fY, fZ int32
	var lZ, l1, a5, s, f0, f1, f2, u, cA, f3, f4, cB, a6, y, f5, f6 int32
	var l2, r, f7, f8, l3, l4, f9, ga, cC, D, l5, l6, gb, gc, gd, l7 int32
	var l8, ge, cD, U, gf, gg, l9, ma, mb, gh, bh, mc, md, me, mf, O int32
	var mg, mh, bi, mi, mj, mk, gi, ml, mm, gj, gk, gl, gm, mn, mo, ad int32
	var mp, gn, gp, gq, gr, mq, mr, ms, gs, gt, gu, gv, gw, gx, gy, gz int32
	var gA, cE, mt, gB, mu, b, P, j, gC, mv, mw, mx, my, gD, mz, mA int32
	var mB, mC, gE, mD, mE, mF, mG, gF, mH, mI, mJ, mK, cF, mL, mM, mN int32
	var mO, k, gG, gH, mP, mQ, mR, gI, gJ, mS, mT, mU, gK, gL, mV, mW int32
	var mX, gM, gN, mY, mZ, m0, gO, gP, m1, m2, m3, gQ, gR, m4, m5, m6 int32
	var cG, bj, m7, m8, m9, na, Q, nb, gS, gT, gU, gV, gW, gX, nc, nd int32
	var ne, gY, nf, ng, gZ, g0, g1, g2, a7, z, g3, g4, nh, ni, nj, g5 int32
	var g6, nk, nl, nm, g7, g8, nn, no, np, cH, bk, nq, nr, ns, nt, R int32
	var nu, nv, cI, g9, bl, nw, nx, ny, ha, nz, nA, hb, hc, hd, he, bm int32
	var A, hf, hg, nB, nC, nD, hh, hi, nE, nF, nG, hj, hk, nH, nI, nJ int32
	var cJ, hl, nK, nL, nM, bn, nN, nO, nP, nQ, V, nR, bo, nS, nT, nU int32
	var hm, nV, nW, hn, ho, hp, hq, cK, W, hr, hs, nX, nY, nZ, ht, hu int32
	var n0, n1, n2, cL, bp, n3, n4, n5, n6, X, n7, bq, n8, n9, oa, hv int32
	var ob, oc, hw, hx, hy, hz, a8, B, hA, hB, od, oe, of, hC, hD, og int32
	var oh, oi, cM, hE, oj, ok, ol, br, om, on, oo, op, Y, oq, bs, or int32
	var os, ot, hF, ou, ov, hG, hH, hI, hJ, cN, Z, hK, hL, ow, ox, oy int32
	var hM, hN, oz, oA, oB, cO, bt, oC, oD, oE, oF, aa, oG, bu, oH, oI int32
	var oJ, hO, oK, oL, hP, hQ, hR, hS, ae, t, hT, hU, oM, oN, oO, hV int32
	var hW, oP, oQ, oR, hX, hY, oS, oT, oU, hZ, h0, oV, oW, oX, h1, h2 int32
	var oY, oZ, o0, cP, bv, o1, o2, o3, o4, S, o5, o6, cQ, h3, bw, o7 int32
	var o8, o9, h4, pa, pb, h5, h6, h7, h8, cR, af, h9, ia, pc, pd, pe int32
	var bx, pf, pg, ph, pi, ab, pj, by, pk, pl, pm, ib, pn, po, ic, id int32
	var ie, ig, a9, C, ih, ii, pp, pq, pr, ij, ik, ps, pt, pu, il, im int32
	var pv, pw, px, cS, bz, py, pz, pA, pB, ac, pC, bA, pD, pE, pF, in int32
	var pG, pH, io, ip, iq, ir, is, pI, pJ, it, pK, aw, pL, iu, iv, pM int32
	var pN, pO, iw, ix, iy, iz, ba, iA, iB, pP, pQ, pR, iC, iD, cT, cU int32
	var l, n, o, cV, bb, cW, bR, bS, bT, ag, ah, ai, aj, ak, iE, iF int32
	var iG, iH, ax, ay, az, aA, p, q, iI, al, am, an, ao, iJ, iK, iL int32
	var iM, iN, iO, bU, bV, bW, f, g, h, i, cX, cY, cZ, c0, c1, iP int32
	var E, F, G, H, I, J, K, iQ, iR, bX, bY, bZ, b0, b1, b2, iS int32
	var iT, bB, bC, bD, bE, bF, b3, b4, b5, b6, b7, iU, iV, aB, aC, aD int32
	var aE, iW, iX, iY, iZ, i0, i1, i2, c2, c3, i3, i4, pS, pT, pU, c4 int32
	var c5, i5, i6, i7, i8, c, d, pV, i9, pW, pX, c6, ja, b8, pY, jb int32
	var jc, pZ, p0, p1, p2, p3, p4, jd, c7 int32
	var p5, p6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = jn, mg, mh, mp, nb, nu, nR, n7, oq, oG, o5, pj, pC, pL
	je = m.G0
	e = je - 256
	m.G0 = e
	jf = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[56])))
	if c8 == 0 {
		goto aS
	}
	if c8 != l0 {
		goto aT
	}
	c7 = 0
F:
	m.G0 = e + 256
	return c7
aS:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c9 + 1
aU:
	da = m.G1
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[56]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[57]))) = bG
	b9 = 0
	if bG != 0 {
		goto aV
	}
	c = b9
	d = 1
a:
	pV = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[56])))
	if i9 == 0 {
		goto aW
	}
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[57])))
	if c^1|base.B2i32(pX == 0) != 0 {
		b8 = i9
		goto aX
	}
	c6 = m.G1
	Fn6677(m, c6+17198, d, c6+1615)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[56])))
	if ja == 0 {
		goto h
	}
	b8 = ja
aX:
	pY = m.G1
	*(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[56]))) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jb {
		goto h
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jc
	if jc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
h:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[56])))
	if p4 != 0 {
		goto aY
	}
	jd = -1
aZ:
	c7 = jd
	goto F
aT:
	jg = m.G1
	jh = m.G6
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	m.Env.PyErr_SetString(m, ji, jg+85980)
	a = m.M
	c7 = -1
	goto F
aV:
	db = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < db {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = db + 1
a0:
	dc = m.G1
	dd = m.Env.PyImport_AddModuleRef(m, dc+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58]))) = dd
	if dd == 0 {
		c = b9
		d = 1
		goto a
	}
	de = m.G1
	df = m.Env.PyImport_AddModuleRef(m, de+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[59]))) = df
	if df == 0 {
		c = b9
		d = 1
		goto a
	}
	dg = 0
	ca = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[56])))
	jk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[58])))
	jl = m.Env.PyObject_SetAttrString(m, jj, ca+71284, jk)
	a = m.M
	if !(dg <= jl) {
		c = dg
		d = 1
		goto a
	}
	jm = m.G7
	cb = *(*int32)(unsafe.Add(a, uint32(jm)))
	if cb&-65536 == 51314688 {
		goto a1
	}
	dh = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cb)>>(uint(dh)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cc + 17203
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cc + 38923
	di = e + 48
	jn = m.Env.PyOS_snprintf(m, di, int32(200), cc+58098, e+dh)
	a = m.M
	dj = 1
	cd = 0
	jo = m.Env.PyErr_WarnEx(m, cd, di, dj)
	a = m.M
	if jo < cd {
		c = cd
		d = dj
		goto a
	}
a1:
	dk = 0
	jp = m.G1
	dl = m.Env.PyTuple_New(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[60]))) = dl
	if dl == 0 {
		c = dk
		d = 1
		goto a
	}
	dm = 0
	dn = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, dn+89434, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[61]))) = do
	if do == 0 {
		c = dm
		d = 1
		goto a
	}
	dp = 0
	dq = m.G1
	dr = m.Env.PyUnicode_FromStringAndSize(m, dq+89434, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[62]))) = dr
	if dr == 0 {
		c = dp
		d = 1
		goto a
	}
	ce = 0
	v = m.Env.PyBytes_FromStringAndSize(m, ce, int32(2859))
	a = m.M
	if v == ce {
		c = ce
		d = 1
		goto a
	}
	bc = v + 16
	ds = 0
	dt = ds
	cf = ds
a2:
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+403792+cf))))
	aF = dt
	bH = jr | 65280
	ap = cf + 1
a3:
	if bH&1 == 0 {
		goto a4
	}
	js = m.G1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+403792+ap))))
	*(*uint8)(unsafe.Add(a, uint32(bc+aF))) = uint8(jt)
	du = 1
	bJ = aF + du
	bK = ap + du
a5:
	if 2859 <= uint32(bJ) {
		goto a6
	}
	if bH&512 == 0 {
		dt = bJ
		cf = bK
		goto a2
	}
	aF = bJ
	bH = int32(uint32(bH) >> 1)
	ap = bK
	goto a3
a6:
	if bK != 2129 {
		goto a7
	}
	ck = 0
	bL = ck
	cl = ck
	cm = ck
a8:
	jx = m.G1
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+403024+bL))))
	dy = jy & 63
	dz = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, bc+cl, dy, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bM
	if bM == dz {
		bN = bM
		goto G
	}
	if uint32(cm) < 38 {
		bN = bM
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bN = jz
G:
	if bN != 0 {
		goto a9
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	c = 0
	d = 1
	goto a
a4:
	dv = ap + 2
	ju = m.G1
	dw = ju + 403792 + ap
	dx = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	cg = dx & 255
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(dw+1))))
	if dx <= -1 {
		goto ba
	}
	ch = dv
	bI = bd
	ci = cg
I:
	cj = bI + 3
	if cj == 0 {
		goto bb
	}
	base.MemoryCopy(m, bc+aF, bc+(aF-(ci+bI))+-3, cj)
bb:
	bJ = cj + aF
	bK = ch
	goto a5
ba:
	if !(base.I32_extend8_s(bd) < 0) {
		ch = dv
		bI = bd & 31
		ci = bd<<2&384 + cg
		goto I
	}
	jv = m.G1
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+403792+ap+2))))
	ch = ap + 3
	bI = jw
	ci = bd<<7&16256 + cg
	goto I
J:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = i7
	d = i8
	goto a
a7:
	pS = m.G1
	pT = m.G6
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	m.Env.PyErr_SetString(m, pU, pS+57320)
	a = m.M
	c4 = 0
	c5 = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i5 {
		c = c4
		d = c5
		goto a
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i6
	if i6 != 0 {
		c = c4
		d = c5
		goto a
	}
	i7 = c4
	i8 = c5
	goto J
bc:
	jB = m.G1
	L = bc + dC
	dE = m.Env.PyBytes_FromStringAndSize(m, L, int32(186))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[63]))) = dE
	if dE == 0 {
		goto f
	}
	jC = m.G1
	dF = m.Env.PyBytes_FromStringAndSize(m, L+186, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[64]))) = dF
	if dF == 0 {
		goto f
	}
	jD = m.G1
	dG = m.Env.PyBytes_FromStringAndSize(m, L+267, int32(126))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[65]))) = dG
	if dG == 0 {
		goto f
	}
	jE = m.G1
	dH = m.Env.PyBytes_FromStringAndSize(m, L+393, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[66]))) = dH
	if dH == 0 {
		goto f
	}
	jF = m.G1
	dI = m.Env.PyBytes_FromStringAndSize(m, L+438, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[67]))) = dI
	if dI == 0 {
		goto f
	}
	jG = m.G1
	dJ = m.Env.PyBytes_FromStringAndSize(m, L+489, int32(187))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[68]))) = dJ
	if dJ == 0 {
		goto f
	}
	jH = m.G1
	dK = m.Env.PyBytes_FromStringAndSize(m, L+676, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[69]))) = dK
	if dK == 0 {
		goto f
	}
	jI = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, L+842, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[70]))) = dL
	if dL == 0 {
		goto f
	}
	jJ = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, L+847, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[71]))) = dM
	if dM == 0 {
		goto f
	}
	jK = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, L+859, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[72]))) = dN
	if dN == 0 {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cn = 196
bd:
	aG = 0
	aH = 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL+809460+cn)))
	jN = m.Env.PyObject_Hash(m, jM)
	a = m.M
	if jN == -1 {
		c = aG
		d = aH
		goto a
	}
	dQ = cn + 4
	if dQ != 1004 {
		cn = dQ
		goto bd
	}
	jO = m.G1
	dR = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[73]))) = dR
	if dR == 0 {
		c = aG
		d = aH
		goto a
	}
	jP = m.G1
	dS = m.Env.PyLong_FromLong(m, int32(304))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[74]))) = dS
	if dS == 0 {
		c = aG
		d = aH
		goto a
	}
	jQ = m.G1
	dT = m.Env.PyLong_FromLong(m, int32(401))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[75]))) = dT
	if dT == 0 {
		c = aG
		d = aH
		goto a
	}
	jR = m.G1
	dU = m.Env.PyLong_FromLong(m, int32(404))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[76]))) = dU
	if dU == 0 {
		c = aG
		d = aH
		goto a
	}
	jS = m.G1
	dV = m.Env.PyLong_FromLong(m, int32(405))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[77]))) = dV
	if dV == 0 {
		c = aG
		d = aH
		goto a
	}
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT != 0 {
		goto e
	}
	dW = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dW == 0 {
		goto m
	}
	jU = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, jU+80167, int32(9))
	a = m.M
	if be == 0 {
		goto m
	}
	bf = m.Env.PyObject_GetItem(m, dW, be)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
L:
	if bf == 0 {
		goto m
	}
	dZ = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
M:
	if dZ == -1 {
		goto m
	}
	jV = m.G1
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[78]))) = dZ
be:
	jY = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = jY
	d3 = 1
	bg = m.Env.PyTuple_Pack(m, d3, e)
	a = m.M
	if bg == 0 {
		goto bf
	}
	d4 = m.G1
	d5 = Fn6659(m, 0, d4+695408, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[79]))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d6 {
		co = d5
		goto bg
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d7
	if d7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bh:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[79])))
	co = j0
bg:
	if co != 0 {
		d8 = co
		goto N
	}
bf:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 == 0 {
		goto bi
	}
	c = 1
	d = d3
	goto a
a9:
	jA = m.G1
	*(*int32)(unsafe.Add(a, uint32(jA+809460+bL+196))) = bN
	dC = cl + dy
	dD = cm + 1
	if dD != 192 {
		bL = bL + 4
		cl = dC
		cm = dD
		goto a8
	}
	goto bc
f:
	c2 = 0
	c3 = 1
	i3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i3 {
		c = c2
		d = c3
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i4
	if i4 == 0 {
		i7 = c2
		i8 = c3
		goto J
	}
	c = c2
	d = c3
	goto a
e:
	i2 = 1
	c = i2
	d = i2
	goto a
m:
	d2 = 1
	jW = m.G1
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[78]))) = d2
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX == 0 {
		goto be
	}
	c = 1
	d = d2
	goto a
N:
	d9 = m.G1
	ea = 0
	eb = Fn6659(m, d8, d9+695496, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[80]))) = eb
	if eb == ea {
		goto bj
	}
	ec = m.G1
	ed = 0
	ee = Fn6659(m, ed, ec+695516, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[81]))) = ee
	if ee != 0 {
		goto bk
	}
bj:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto e
	}
bk:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto e
	}
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 != 0 {
		goto e
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[82])))
	if j8 == 0 {
		goto bl
	}
	cp = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[56])))
	ka = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[83])))
	kb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[84])))
	kc = m.Env.PyObject_SetAttr(m, j9, ka, kb)
	a = m.M
	if kc < 0 {
		goto e
	}
bl:
	cq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cq == 0 {
		goto e
	}
	kd = m.G1
	ke = m.Env.PyDict_GetItemString(m, cq, kd+17203)
	a = m.M
	if ke != 0 {
		goto bm
	}
	ef = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[56])))
	kg = m.Env.PyDict_SetItemString(m, cq, ef+17203, kf)
	a = m.M
	if kg < 0 {
		goto e
	}
bm:
	kh = Fn6660(m)
	a = m.M
	if kh < 0 {
		goto e
	}
	ki = Fn6661(m)
	a = m.M
	if ki < 0 {
		goto e
	}
	kj = Fn6662(m)
	a = m.M
	if kj < 0 {
		goto e
	}
	kk = Fn6663(m)
	a = m.M
	if kk < 0 {
		goto e
	}
	kl = Fn6664(m)
	a = m.M
	if kl < 0 {
		goto e
	}
	km = Fn6665(m)
	a = m.M
	if km < 0 {
		goto e
	}
	T = 1
	kn = Fn6666(m)
	a = m.M
	if 0 <= kn {
		goto bn
	}
	c = T
	d = 1
	goto a
bi:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[79])))
	d8 = j3
	goto N
bn:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[85])))
	eg = 0
	aI = Fn6667(m, kp, eg, eg)
	a = m.M
	if aI == 0 {
		c = T
		d = 3
		goto a
	}
	eh = 0
	ei = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[57])))
	kr = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[85])))
	ks = m.Env.PyDict_SetItem(m, kq, kr, aI)
	a = m.M
	if eh <= ks {
		goto bo
	}
	f = aI
	g = 3
	h = eh
	i = 0
b:
	cX = f
	cY = g
	cZ = 0
	c0 = h
	c1 = i
O:
	iP = 0
	E = cX
	F = cY
	G = iP
	H = cZ
	I = c0
	J = c1
	K = iP
g:
	iQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iQ {
		goto P
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iR
	if iR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if G == 0 {
		bB = F
		bC = H
		bD = I
		bE = J
		bF = K
		goto o
	}
	bX = F
	bY = G
	bZ = H
	b0 = I
	b1 = J
	b2 = K
bp:
	iS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iS {
		bB = bX
		bC = bZ
		bD = b0
		bE = b1
		bF = b2
		goto o
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iT
	if iT != 0 {
		bB = bX
		bC = bZ
		bD = b0
		bE = b1
		bF = b2
		goto o
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	bB = bX
	bC = bZ
	bD = b0
	bE = b1
	bF = b2
o:
	if bF == 0 {
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		goto p
	}
	b3 = bB
	b4 = bC
	b5 = bD
	b6 = bE
	b7 = bF
bq:
	iU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iU {
		aB = b3
		aC = b4
		aD = b5
		aE = b6
		goto p
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iV
	if iV != 0 {
		aB = b3
		aC = b4
		aD = b5
		aE = b6
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	aB = b3
	aC = b4
	aD = b5
	aE = b6
p:
	if aC == 0 {
		goto q
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iW {
		goto q
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iX
	if iX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	if aE == 0 {
		goto r
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iY {
		goto r
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iZ
	if iZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	if aD == 0 {
		c = T
		d = aB
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i0 {
		c = T
		d = aB
		goto a
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i1
	if i1 != 0 {
		c = T
		d = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	c = T
	d = aB
	goto a
bo:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	cr = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[86])))
	aJ = Fn6667(m, ku, cr, cr)
	a = m.M
	if aJ == 0 {
		c = T
		d = 4
		goto a
	}
	el = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[57])))
	kw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[87])))
	kx = m.Env.PyDict_SetItem(m, kv, kw, aJ)
	a = m.M
	if !(0 <= kx) {
		f = aJ
		g = 4
		h = cr
		i = 0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	cs = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[88])))
	aK = Fn6667(m, kz, cs, cs)
	a = m.M
	if aK == 0 {
		c = T
		d = 5
		goto a
	}
	eo = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[57])))
	kB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[88])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, aK)
	a = m.M
	if !(0 <= kC) {
		f = aK
		g = 5
		h = cs
		i = 0
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	bO = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[89])))
	aL = Fn6667(m, kE, bO, bO)
	a = m.M
	if aL == 0 {
		c = T
		d = 6
		goto a
	}
	er = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[57])))
	kG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[89])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aL)
	a = m.M
	if !(0 <= kH) {
		f = aL
		g = 6
		h = bO
		i = 0
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
T:
	eu = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[91])))
	aq = Fn6667(m, kJ, e+48, 1)
	a = m.M
	if aq == 0 {
		c = 1
		d = 7
		goto a
	}
	ev = 7
	kK = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[90])))
	aM = Fn6668(m, aq, ew)
	a = m.M
	if aM == 0 {
		bU = aq
		bV = ev
		bW = bO
		goto n
	}
	ex = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[57])))
	kN = m.Env.PyDict_SetItem(m, kM, ew, aM)
	a = m.M
	if kN < ex {
		al = aq
		am = ev
		an = aM
		ao = ex
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ey {
		goto U
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ez
	if ez != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto V
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	eC = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[93])))
	ar = Fn6667(m, kP, e+48, 1)
	a = m.M
	if ar != 0 {
		goto br
	}
	c = 1
	d = 8
	goto a
n:
	f = bU
	g = bV
	h = bW
	i = 0
	goto b
W:
	iO = 0
	E = iJ
	F = iK
	G = iL
	H = iO
	I = iM
	J = iN
	K = iO
	goto g
i:
	iJ = al
	iK = am
	iL = an
	iM = 0
	iN = ao
	goto W
br:
	eD = 8
	kQ = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[92])))
	aN = Fn6668(m, ar, eE)
	a = m.M
	if aN == 0 {
		p = ar
		q = eD
		goto c
	}
	eF = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[57])))
	kT = m.Env.PyDict_SetItem(m, kS, eE, aN)
	a = m.M
	if kT < eF {
		al = ar
		am = eD
		an = aN
		ao = eF
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	ct = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[94])))
	aO = Fn6667(m, kV, ct, ct)
	a = m.M
	if aO != 0 {
		goto bs
	}
	c = 1
	d = 10
	goto a
c:
	iI = 0
	f = p
	g = q
	h = iI
	i = iI
	goto b
bs:
	eK = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[57])))
	kX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[94])))
	kY = m.Env.PyDict_SetItem(m, kW, kX, aO)
	a = m.M
	if !(0 <= kY) {
		f = aO
		g = 10
		h = ct
		i = 0
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto Z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	bP = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[95])))
	aP = Fn6667(m, k0, bP, bP)
	a = m.M
	if aP == 0 {
		c = 1
		d = 11
		goto a
	}
	eN = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[57])))
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[94])))
	k3 = m.Env.PyDict_SetItem(m, k1, k2, aP)
	a = m.M
	if !(0 <= k3) {
		f = aP
		g = 11
		h = bP
		i = 0
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eO {
		goto aa
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eP
	if eP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	eQ = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[97])))
	as = Fn6667(m, k5, e+48, 1)
	a = m.M
	if as == 0 {
		c = 1
		d = 13
		goto a
	}
	eR = 13
	k6 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[96])))
	aQ = Fn6668(m, as, eS)
	a = m.M
	if aQ == 0 {
		bU = as
		bV = eR
		bW = bP
		goto n
	}
	eT = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[57])))
	k9 = m.Env.PyDict_SetItem(m, k8, eS, aQ)
	a = m.M
	if k9 < eT {
		al = as
		am = eR
		an = aQ
		ao = eT
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eU {
		goto ab
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV
	if eV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto ac
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	cu = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[100])))
	N = Fn6667(m, lc, e+48, 2)
	a = m.M
	if N == 0 {
		c = 1
		d = 14
		goto a
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[99])))
	bQ = 14
	e0 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[98])))
	aR = Fn6668(m, N, e0)
	a = m.M
	if aR == 0 {
		p = N
		q = bQ
		goto c
	}
	e1 = 0
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[57])))
	lf = m.Env.PyDict_SetItem(m, le, e0, aR)
	a = m.M
	if lf < e1 {
		ax = N
		ay = bQ
		az = aR
		aA = e1
		goto k
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e2 {
		goto ad
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e3
	if e3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ad:
	aS = Fn6668(m, N, eZ)
	a = m.M
	if aS == 0 {
		p = N
		q = bQ
		goto c
	}
	e4 = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[57])))
	li = m.Env.PyDict_SetItem(m, lh, eZ, aS)
	a = m.M
	if li < e4 {
		al = N
		am = bQ
		an = aS
		ao = e4
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e5 {
		goto ae
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6
	if e6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e7 {
		goto af
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e8
	if e8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	e9 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[102])))
	at = Fn6667(m, lk, e+48, 1)
	a = m.M
	if at != 0 {
		goto bt
	}
	c = 1
	d = 15
	goto a
k:
	iJ = ax
	iK = ay
	iL = az
	iM = aA
	iN = 0
	goto W
bt:
	fa = 15
	ll = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[101])))
	aT = Fn6668(m, at, fb)
	a = m.M
	if aT == 0 {
		p = at
		q = fa
		goto c
	}
	fc = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[57])))
	lo = m.Env.PyDict_SetItem(m, ln, fb, aT)
	a = m.M
	if lo < fc {
		al = at
		am = fa
		an = aT
		ao = fc
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fd {
		goto ag
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fe
	if fe != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto ah
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	cv = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lp
	p5 = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = p5
	lq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[105])))
	w = Fn6667(m, lq, e+48, 3)
	a = m.M
	if w == 0 {
		c = 1
		d = 16
		goto a
	}
	cw = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[106])))
	fi = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[104])))
	aU = 16
	fj = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[103])))
	aV = Fn6668(m, w, fj)
	a = m.M
	if aV == 0 {
		p = w
		q = aU
		goto c
	}
	fk = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[57])))
	lt = m.Env.PyDict_SetItem(m, ls, fj, aV)
	a = m.M
	if lt < fk {
		ax = w
		ay = aU
		az = aV
		aA = fk
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	aW = Fn6668(m, w, fi)
	a = m.M
	if aW == 0 {
		p = w
		q = aU
		goto c
	}
	fn = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[57])))
	lw = m.Env.PyDict_SetItem(m, lv, fi, aW)
	a = m.M
	if lw < fn {
		ax = w
		ay = aU
		az = aW
		aA = fn
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aj:
	aX = Fn6668(m, w, fh)
	a = m.M
	if aX == 0 {
		p = w
		q = aU
		goto c
	}
	fq = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[57])))
	lz = m.Env.PyDict_SetItem(m, ly, fh, aX)
	a = m.M
	if lz < fq {
		al = w
		am = aU
		an = aX
		ao = fq
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fr {
		goto ak
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fs
	if fs != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ak:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto al
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	cx = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lA
	p6 = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = p6
	lB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[109])))
	x = Fn6667(m, lB, e+48, 3)
	a = m.M
	if x == 0 {
		c = 1
		d = 17
		goto a
	}
	cy = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[110])))
	fw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[108])))
	aY = 17
	fx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[107])))
	aZ = Fn6668(m, x, fx)
	a = m.M
	if aZ == 0 {
		p = x
		q = aY
		goto c
	}
	fy = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[57])))
	lE = m.Env.PyDict_SetItem(m, lD, fx, aZ)
	a = m.M
	if lE < fy {
		ax = x
		ay = aY
		az = aZ
		aA = fy
		goto k
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	a0 = Fn6668(m, x, fw)
	a = m.M
	if a0 == 0 {
		p = x
		q = aY
		goto c
	}
	fB = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[57])))
	lH = m.Env.PyDict_SetItem(m, lG, fw, a0)
	a = m.M
	if lH < fB {
		ax = x
		ay = aY
		az = a0
		aA = fB
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fC {
		goto an
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fD
	if fD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
an:
	a1 = Fn6668(m, x, fv)
	a = m.M
	if a1 == 0 {
		p = x
		q = aY
		goto c
	}
	fE = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[57])))
	lK = m.Env.PyDict_SetItem(m, lJ, fv, a1)
	a = m.M
	if lK < fE {
		al = x
		am = aY
		an = a1
		ao = fE
		goto i
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto ao
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	fH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fH {
		goto ap
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fI
	if fI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	fJ = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[112])))
	au = Fn6667(m, lM, e+48, 1)
	a = m.M
	if au == 0 {
		c = 1
		d = 18
		goto a
	}
	fK = 18
	lN = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[111])))
	a2 = Fn6668(m, au, fL)
	a = m.M
	if a2 == 0 {
		p = au
		q = fK
		goto c
	}
	fM = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[57])))
	lQ = m.Env.PyDict_SetItem(m, lP, fL, a2)
	a = m.M
	if lQ < fM {
		al = au
		am = fK
		an = a2
		ao = fM
		goto i
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fN {
		goto aq
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fO
	if fO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aq:
	fP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fP {
		goto ar
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fQ
	if fQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[92])))
	av = Fn6669(m, lS)
	a = m.M
	if av == 0 {
		c = 1
		d = 20
		goto a
	}
	lT = m.G10
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lT
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lV
	cz = 0
	fR = 20
	a3 = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if a3 == cz {
		bU = av
		bV = fR
		bW = cz
		goto n
	}
	a4 = Fn6670(m, av, a3)
	a = m.M
	if a4 == 0 {
		ax = av
		ay = fR
		az = a3
		aA = cz
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fS {
		goto as
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fT
	if fT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto at
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV
	if fV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
at:
	fW = 0
	fX = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[57])))
	lX = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[114])))
	lY = m.Env.PyDict_SetItem(m, lW, lX, a4)
	a = m.M
	if fW <= lY {
		goto bu
	}
	iF = 20
	iG = a4
bv:
	iH = 0
	b3 = iF
	b4 = iH
	b5 = fW
	b6 = iH
	b7 = iG
	goto bq
bu:
	fY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fY {
		goto au
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fZ
	if fZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
au:
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[106])))
	a5 = Fn6669(m, l1)
	a = m.M
	if a5 == 0 {
		c = 1
		d = 23
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a5
	s = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if s == 0 {
		iF = 23
		iG = a5
		goto bv
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f0 {
		goto av
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f1
	if f1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
av:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = f2 + 1
bw:
	u = Fn6671(m, s)
	a = m.M
	if u == 0 {
		cA = 0
		bX = 23
		bY = s
		bZ = cA
		b0 = cA
		b1 = cA
		b2 = s
		goto bp
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		goto aw
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	if f4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aw:
	cB = 0
	a6 = 23
	y = Fn6672(m, u)
	a = m.M
	if y == cB {
		ax = u
		ay = a6
		az = s
		aA = cB
		goto k
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[115])))
	l2 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[116])))
	r = Fn6673(m, y, u, f6, f6, l2)
	a = m.M
	if r == 0 {
		f7 = 0
		E = u
		F = a6
		G = s
		H = f7
		I = cB
		J = f7
		K = y
		goto g
	}
	if u == s {
		goto bx
	}
	f8 = 0
	l3 = m.G1
	l4 = m.Env.PyDict_SetItemString(m, r, l3+71720, s)
	a = m.M
	if l4 < f8 {
		bR = a6
		bS = s
		bT = f8
		goto s
	}
bx:
	f9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f9 {
		goto ax
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ga
	if ga != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	cC = 0
	D = m.Env.PyList_New(m, cC)
	a = m.M
	if D == cC {
		ag = u
		ah = a6
		ai = r
		aj = cC
		ak = y
		goto j
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l6 = m.G9
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[117])))
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[118])))
	if l5 != l6 {
		goto by
	}
	l7 = m.Env.PyDict_SetItem(m, r, gd, gc)
	a = m.M
	ge = l7
bz:
	cD = 0
	if cD <= ge {
		goto bA
	}
	bR = 24
	bS = D
	bT = cD
s:
	E = u
	F = bR
	G = bS
	H = r
	I = bT
	J = 0
	K = y
	goto g
j:
	iE = 0
	E = ag
	F = ah
	G = iE
	H = ai
	I = aj
	J = iE
	K = ak
	goto g
by:
	l8 = m.Env.PyObject_SetItem(m, r, gd, gc)
	a = m.M
	ge = l8
	goto bz
bA:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		bR = 33
		bS = D
		bT = cD
		goto s
	}
	gf = 0
	gg = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[119])))
	ma = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[99])))
	mb = m.Env.PyDict_SetItem(m, U, l9, ma)
	a = m.M
	if !(gf <= mb) {
		E = u
		F = 33
		G = D
		H = r
		I = gf
		J = U
		K = y
		goto g
	}
	gh = 0
	bh = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[120])))
	md = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[116])))
	me = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[57])))
	mf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[121])))
	O = Fn6674(m, bh+695248, gh, mc, md, me, mf)
	a = m.M
	if O == 0 {
		E = u
		F = 33
		G = D
		H = r
		I = gh
		J = U
		K = y
		goto g
	}
	mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mh = m.Env.PyList_Append(m, D, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = U
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bi {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bi + 1
	if bi == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	mi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mj = m.G9
	mk = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[122])))
	if mi != mj {
		goto bB
	}
	ml = m.Env.PyDict_SetItem(m, r, gi, O)
	a = m.M
	gj = ml
bC:
	gk = 0
	if gk <= gj {
		goto bD
	}
	E = u
	F = 33
	G = D
	H = r
	I = O
	J = gk
	K = y
	goto g
bB:
	mm = m.Env.PyObject_SetItem(m, r, gi, O)
	a = m.M
	gj = mm
	goto bC
bD:
	gl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gl {
		goto ay
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gm
	if gm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[115])))
	ad = Fn6675(m, y, mo, u, r)
	a = m.M
	if ad == 0 {
		bR = a6
		bS = D
		bT = 0
		goto s
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	Fn6676(m, D, ad)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	gq = 0
	gr = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[57])))
	mr = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[115])))
	ms = m.Env.PyDict_SetItem(m, mq, mr, ad)
	a = m.M
	if !(gq <= ms) {
		E = u
		F = a6
		G = 0
		H = r
		I = ad
		J = gq
		K = y
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gs {
		goto aA
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gt
	if gt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	gu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gu {
		goto aB
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gv
	if gv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	gw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gw {
		goto aC
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gx
	if gx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	gy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gy {
		goto aD
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gz
	if gz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	gA = 0
	cE = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[60])))
	gB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[123])))
	mu = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[116])))
	b = Fn6673(m, gA, mt, gB, gB, mu)
	a = m.M
	if b == 0 {
		c = 1
		d = 40
		goto a
	}
	P = 41
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		bU = b
		bV = P
		bW = gA
		goto n
	}
	gC = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[124])))
	mx = m.G5
	my = m.Env.PyDict_SetItem(m, j, mw, mx)
	a = m.M
	if my < gC {
		bb = gC
		goto l
	}
	gD = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[125])))
	mB = m.G5
	mC = m.Env.PyDict_SetItem(m, j, mA, mB)
	a = m.M
	if mC < gD {
		bb = gD
		goto l
	}
	gE = 0
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[126])))
	mF = m.G12
	mG = m.Env.PyDict_SetItem(m, j, mE, mF)
	a = m.M
	if mG < gE {
		bb = gE
		goto l
	}
	gF = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[127])))
	mJ = m.G11
	mK = m.Env.PyDict_SetItem(m, j, mI, mJ)
	a = m.M
	if mK < gF {
		bb = gF
		goto l
	}
	cF = 0
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[128])))
	mN = m.G12
	mO = m.Env.PyDict_SetItem(m, j, mM, mN)
	a = m.M
	if mO < cF {
		bb = cF
		goto l
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		bb = cF
		goto l
	}
	gG = 0
	gH = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[124])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[129])))
	mR = m.Env.PyDict_SetItem(m, k, mP, mQ)
	a = m.M
	if mR < gG {
		ag = b
		ah = P
		ai = k
		aj = gG
		ak = j
		goto j
	}
	gI = 0
	gJ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[125])))
	mT = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[130])))
	mU = m.Env.PyDict_SetItem(m, k, mS, mT)
	a = m.M
	if mU < gI {
		ag = b
		ah = P
		ai = k
		aj = gI
		ak = j
		goto j
	}
	gK = 0
	gL = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[126])))
	mW = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[131])))
	mX = m.Env.PyDict_SetItem(m, k, mV, mW)
	a = m.M
	if mX < gK {
		ag = b
		ah = P
		ai = k
		aj = gK
		ak = j
		goto j
	}
	gM = 0
	gN = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[127])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[131])))
	m0 = m.Env.PyDict_SetItem(m, k, mY, mZ)
	a = m.M
	if m0 < gM {
		ag = b
		ah = P
		ai = k
		aj = gM
		ak = j
		goto j
	}
	gO = 0
	gP = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[128])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[131])))
	m3 = m.Env.PyDict_SetItem(m, k, m1, m2)
	a = m.M
	if m3 < gO {
		ag = b
		ah = P
		ai = k
		aj = gO
		ak = j
		goto j
	}
	gQ = 0
	gR = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[132])))
	m5 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[133])))
	m6 = m.Env.PyDict_SetItem(m, k, m4, m5)
	a = m.M
	if m6 < gQ {
		ag = b
		ah = P
		ai = k
		aj = gQ
		ak = j
		goto j
	}
	cG = 0
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[134])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[116])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[57])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[135])))
	Q = Fn6674(m, bj+695264, cG, m7, m8, m9, na)
	a = m.M
	if Q == cG {
		ag = b
		ah = P
		ai = k
		aj = cG
		ak = j
		goto j
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = j
	gS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = k
	gT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gT + 1
bF:
	gU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	gW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gW {
		goto aF
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gX
	if gX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nd = m.G9
	ne = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[122])))
	if nc != nd {
		goto bG
	}
	nf = m.Env.PyDict_SetItem(m, b, gY, Q)
	a = m.M
	gZ = nf
bH:
	g0 = 0
	if g0 <= gZ {
		goto bI
	}
	f = b
	g = P
	h = Q
	i = g0
	goto b
l:
	cW = 0
	E = b
	F = P
	G = cW
	H = cW
	I = bb
	J = cW
	K = j
	goto g
bG:
	ng = m.Env.PyObject_SetItem(m, b, gY, Q)
	a = m.M
	gZ = ng
	goto bH
bI:
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g1 {
		goto aG
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g2
	if g2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	a7 = 59
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		p = b
		q = a7
		goto c
	}
	g3 = 0
	g4 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[124])))
	ni = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[129])))
	nj = m.Env.PyDict_SetItem(m, z, nh, ni)
	a = m.M
	if nj < g3 {
		f = b
		g = a7
		h = z
		i = g3
		goto b
	}
	g5 = 0
	g6 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[125])))
	nl = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[130])))
	nm = m.Env.PyDict_SetItem(m, z, nk, nl)
	a = m.M
	if nm < g5 {
		f = b
		g = a7
		h = z
		i = g5
		goto b
	}
	g7 = 0
	g8 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[132])))
	no = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[136])))
	np = m.Env.PyDict_SetItem(m, z, nn, no)
	a = m.M
	if np < g7 {
		f = b
		g = a7
		h = z
		i = g7
		goto b
	}
	cH = 0
	bk = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[137])))
	nr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[116])))
	ns = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[57])))
	nt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[138])))
	R = Fn6674(m, bk+695280, cH, nq, nr, ns, nt)
	a = m.M
	if R == cH {
		f = b
		g = a7
		h = z
		i = cH
		goto b
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cI
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g9 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g9 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = z
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl + 1
	if bl == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	ny = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[140])))
	if nw != nx {
		goto bK
	}
	nz = m.Env.PyDict_SetItem(m, b, ha, R)
	a = m.M
	hb = nz
bL:
	hc = 0
	if hb < hc {
		l = a7
		n = R
		o = hc
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hd {
		goto aH
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = he
	if he != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	bm = 88
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		p = b
		q = bm
		goto c
	}
	hf = 0
	hg = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[141])))
	nC = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[108])))
	nD = m.Env.PyDict_SetItem(m, A, nB, nC)
	a = m.M
	if nD < hf {
		cV = hf
		goto v
	}
	hh = 0
	hi = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[142])))
	nF = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[107])))
	nG = m.Env.PyDict_SetItem(m, A, nE, nF)
	a = m.M
	if nG < hh {
		cV = hh
		goto v
	}
	hj = 0
	hk = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[143])))
	nI = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[110])))
	nJ = m.Env.PyDict_SetItem(m, A, nH, nI)
	a = m.M
	if nJ < hj {
		cV = hj
		goto v
	}
	cJ = 0
	hl = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[132])))
	nL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[133])))
	nM = m.Env.PyDict_SetItem(m, A, nK, nL)
	a = m.M
	if nM < cJ {
		l = bm
		n = A
		o = cJ
		goto d
	}
	bn = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[144])))
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[116])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[57])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[145])))
	V = Fn6674(m, bn+695296, 8, nN, nO, nP, nQ)
	a = m.M
	if V == 0 {
		l = bm
		n = A
		o = cJ
		goto d
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = A
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	if bo == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nT = m.G9
	nU = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[146])))
	if nS != nT {
		goto bM
	}
	nV = m.Env.PyDict_SetItem(m, b, hm, V)
	a = m.M
	hn = nV
bN:
	ho = 0
	if ho <= hn {
		goto bO
	}
	f = b
	g = bm
	h = V
	i = ho
	goto b
bK:
	nA = m.Env.PyObject_SetItem(m, b, ha, R)
	a = m.M
	hb = nA
	goto bL
v:
	cX = b
	cY = bm
	cZ = A
	c0 = cV
	c1 = 0
	goto O
d:
	cX = b
	cY = l
	cZ = n
	c0 = 0
	c1 = o
	goto O
bM:
	nW = m.Env.PyObject_SetItem(m, b, hm, V)
	a = m.M
	hn = nW
	goto bN
bO:
	hp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hp {
		goto aI
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hq
	if hq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aI:
	cK = 107
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		p = b
		q = cK
		goto c
	}
	hr = 0
	hs = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[141])))
	nY = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[108])))
	nZ = m.Env.PyDict_SetItem(m, W, nX, nY)
	a = m.M
	if nZ < hr {
		cU = hr
		goto x
	}
	ht = 0
	hu = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[132])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[147])))
	n2 = m.Env.PyDict_SetItem(m, W, n0, n1)
	a = m.M
	if n2 < ht {
		cU = ht
		goto x
	}
	cL = 0
	bp = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[148])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[116])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[57])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[149])))
	X = Fn6674(m, bp+695312, cL, n3, n4, n5, n6)
	a = m.M
	if X == cL {
		cU = cL
		goto x
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bq {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bq + 1
	if bq == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n9 = m.G9
	oa = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[150])))
	if n8 != n9 {
		goto bP
	}
	ob = m.Env.PyDict_SetItem(m, b, hv, X)
	a = m.M
	hw = ob
bQ:
	hx = 0
	if hw < hx {
		l = cK
		n = X
		o = hx
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hy {
		goto aJ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hz
	if hz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	a8 = 115
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		p = b
		q = a8
		goto c
	}
	hA = 0
	hB = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[151])))
	oe = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[147])))
	of = m.Env.PyDict_SetItem(m, B, od, oe)
	a = m.M
	if of < hA {
		l = a8
		n = B
		o = hA
		goto d
	}
	hC = 0
	hD = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[141])))
	oh = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[108])))
	oi = m.Env.PyDict_SetItem(m, B, og, oh)
	a = m.M
	if oi < hC {
		l = a8
		n = B
		o = hC
		goto d
	}
	cM = 0
	hE = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[132])))
	ok = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[106])))
	ol = m.Env.PyDict_SetItem(m, B, oj, ok)
	a = m.M
	if ol < cM {
		l = a8
		n = B
		o = cM
		goto d
	}
	br = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[152])))
	on = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[116])))
	oo = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[57])))
	op = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[153])))
	Y = Fn6674(m, br+695328, 8, om, on, oo, op)
	a = m.M
	if Y == 0 {
		l = a8
		n = B
		o = cM
		goto d
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = B
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
	if bs == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	or = *(*int32)(unsafe.Add(a, uint32(b)+4))
	os = m.G9
	ot = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[154])))
	if or != os {
		goto bR
	}
	ou = m.Env.PyDict_SetItem(m, b, hF, Y)
	a = m.M
	hG = ou
bS:
	hH = 0
	if hH <= hG {
		goto bT
	}
	f = b
	g = a8
	h = Y
	i = hH
	goto b
x:
	f = b
	g = cK
	h = W
	i = cU
	goto b
bP:
	oc = m.Env.PyObject_SetItem(m, b, hv, X)
	a = m.M
	hw = oc
	goto bQ
bR:
	ov = m.Env.PyObject_SetItem(m, b, hF, Y)
	a = m.M
	hG = ov
	goto bS
bT:
	hI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hI {
		goto aK
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hJ
	if hJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	cN = 160
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		p = b
		q = cN
		goto c
	}
	hK = 0
	hL = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[151])))
	ox = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[147])))
	oy = m.Env.PyDict_SetItem(m, Z, ow, ox)
	a = m.M
	if oy < hK {
		cT = hK
		goto A
	}
	hM = 0
	hN = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[132])))
	oA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[155])))
	oB = m.Env.PyDict_SetItem(m, Z, oz, oA)
	a = m.M
	if oB < hM {
		cT = hM
		goto A
	}
	cO = 0
	bt = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[156])))
	oD = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[116])))
	oE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[57])))
	oF = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[157])))
	aa = Fn6674(m, bt+695344, cO, oC, oD, oE, oF)
	a = m.M
	if aa == cO {
		cT = cO
		goto A
	}
	oG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
	if bu == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oI = m.G9
	oJ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[158])))
	if oH != oI {
		goto bU
	}
	oK = m.Env.PyDict_SetItem(m, b, hO, aa)
	a = m.M
	hP = oK
bV:
	hQ = 0
	if hP < hQ {
		l = cN
		n = aa
		o = hQ
		goto d
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hR {
		goto aL
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hS
	if hS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	ae = 181
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		p = b
		q = ae
		goto c
	}
	hT = 0
	hU = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[159])))
	oN = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[114])))
	oO = m.Env.PyDict_SetItem(m, t, oM, oN)
	a = m.M
	if oO < hT {
		l = ae
		n = t
		o = hT
		goto d
	}
	hV = 0
	hW = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[160])))
	oQ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[161])))
	oR = m.Env.PyDict_SetItem(m, t, oP, oQ)
	a = m.M
	if oR < hV {
		l = ae
		n = t
		o = hV
		goto d
	}
	hX = 0
	hY = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[141])))
	oT = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[108])))
	oU = m.Env.PyDict_SetItem(m, t, oS, oT)
	a = m.M
	if oU < hX {
		l = ae
		n = t
		o = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[162])))
	oW = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[163])))
	oX = m.Env.PyDict_SetItem(m, t, oV, oW)
	a = m.M
	if oX < hZ {
		l = ae
		n = t
		o = hZ
		goto d
	}
	h1 = 0
	h2 = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[132])))
	oZ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[106])))
	o0 = m.Env.PyDict_SetItem(m, t, oY, oZ)
	a = m.M
	if o0 < h1 {
		l = ae
		n = t
		o = h1
		goto d
	}
	cP = 0
	bv = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[164])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[116])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[57])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[165])))
	S = Fn6674(m, bv+695360, cP, o1, o2, o3, o4)
	a = m.M
	if S == cP {
		l = ae
		n = t
		o = cP
		goto d
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	o6 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cQ
	h3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < h3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = h3 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = t
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bw + 1
	if bw == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o8 = m.G9
	o9 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[167])))
	if o7 != o8 {
		goto bX
	}
	pa = m.Env.PyDict_SetItem(m, b, h4, S)
	a = m.M
	h5 = pa
bY:
	h6 = 0
	if h6 <= h5 {
		goto bZ
	}
	f = b
	g = ae
	h = S
	i = h6
	goto b
A:
	f = b
	g = cN
	h = Z
	i = cT
	goto b
bU:
	oL = m.Env.PyObject_SetItem(m, b, hO, aa)
	a = m.M
	hP = oL
	goto bV
bX:
	pb = m.Env.PyObject_SetItem(m, b, h4, S)
	a = m.M
	h5 = pb
	goto bY
bZ:
	h7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	cR = 195
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		p = b
		q = cR
		goto c
	}
	h9 = 0
	ia = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[132])))
	pd = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[133])))
	pe = m.Env.PyDict_SetItem(m, af, pc, pd)
	a = m.M
	if pe < h9 {
		goto aN
	}
	bx = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[168])))
	pg = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[116])))
	ph = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[57])))
	pi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[169])))
	ab = Fn6674(m, bx+695376, 8, pf, pg, ph, pi)
	a = m.M
	if ab == 0 {
		goto aN
	}
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = af
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < by {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = by + 1
	if by == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	pk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pl = m.G9
	pm = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[170])))
	if pk != pl {
		goto b0
	}
	pn = m.Env.PyDict_SetItem(m, b, ib, ab)
	a = m.M
	ic = pn
b1:
	id = 0
	if ic < id {
		l = cR
		n = ab
		o = id
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ie {
		goto aO
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ig
	if ig != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	a9 = 211
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		p = b
		q = a9
		goto c
	}
	ih = 0
	ii = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[171])))
	pq = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[99])))
	pr = m.Env.PyDict_SetItem(m, C, pp, pq)
	a = m.M
	if pr < ih {
		l = a9
		n = C
		o = ih
		goto d
	}
	ij = 0
	ik = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[172])))
	pt = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[99])))
	pu = m.Env.PyDict_SetItem(m, C, ps, pt)
	a = m.M
	if pu < ij {
		l = a9
		n = C
		o = ij
		goto d
	}
	il = 0
	im = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[132])))
	pw = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[131])))
	px = m.Env.PyDict_SetItem(m, C, pv, pw)
	a = m.M
	if px < il {
		l = a9
		n = C
		o = il
		goto d
	}
	cS = 0
	bz = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[173])))
	pz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[116])))
	pA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[57])))
	pB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[174])))
	ac = Fn6674(m, bz+695392, cS, py, pz, pA, pB)
	a = m.M
	if ac == cS {
		l = a9
		n = C
		o = cS
		goto d
	}
	pC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = C
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA + 1
	if bA == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	pD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pE = m.G9
	pF = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[175])))
	if pD != pE {
		goto b2
	}
	pG = m.Env.PyDict_SetItem(m, b, in, ac)
	a = m.M
	io = pG
b3:
	ip = 0
	if ip <= io {
		goto b4
	}
	f = b
	g = a9
	h = ac
	i = ip
	goto b
aN:
	f = b
	g = cR
	h = af
	i = h9
	goto b
b0:
	po = m.Env.PyObject_SetItem(m, b, ib, ab)
	a = m.M
	ic = po
	goto b1
b2:
	pH = m.Env.PyObject_SetItem(m, b, in, ac)
	a = m.M
	io = pH
	goto b3
b4:
	iq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iq {
		goto aP
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ir
	if ir != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	is = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[60])))
	pJ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[123])))
	it = 40
	pK = m.G8
	aw = Fn6675(m, pK, pJ, pI, b)
	a = m.M
	if aw == 0 {
		p = b
		q = it
		goto c
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	iu = 0
	iv = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[57])))
	pN = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[123])))
	pO = m.Env.PyDict_SetItem(m, pM, pN, aw)
	a = m.M
	if !(iu <= pO) {
		f = b
		g = it
		h = aw
		i = iu
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aR:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		goto e
	}
	iA = 0
	iB = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[57])))
	pQ = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[176])))
	pR = m.Env.PyDict_SetItem(m, pP, pQ, ba)
	a = m.M
	if !(iA <= pR) {
		f = ba
		g = 1
		h = iA
		i = 0
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iC {
		goto h
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iD
	if iD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto h
aW:
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ != 0 {
		goto h
	}
	p0 = m.G1
	p1 = m.G3
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	m.Env.PyErr_SetString(m, p2, p0+17198)
	a = m.M
	goto h
aY:
	jd = 0
	goto aZ
}
func Fn7310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, lj, b, bV, cZ, c0, eg, c1, eh, c2, ei, c3, ej, c4, ek, c5 int32
	var el, c6, em, c7, lk, ll, en, lm, bW, eo, az, ln, c8, lo, c9, lp int32
	var da, lq, db, lr, dc, ls, bX, ep, dd, de, eq, df, er, dg, es, dh int32
	var et, di, eu, dj, ev, lt, bY, ew, a3, lu, ex, ey, lv, lw, lx, v int32
	var s, aF, ez, eA, ly, e, eB, lz, ac, lA, eC, lB, dk, lC, eD, ad int32
	var lD, lE, lF, lG, lH, bZ, eE, eF, lI, a4, dl, eG, dm, eH, eI, eJ int32
	var eK, a5, eL, dn, do, dp, lJ, lK, dq, eM, lL, lM, a6, lN, lO, a7 int32
	var eN, b0, eO, eP, lP, lQ, b1, lR, lS, a8, eQ, eR, w, aG, eS, eT int32
	var lT, lU, eU, O, eV, eW, aH, eX, lV, lW, eY, eZ, e0, e1, e2, b2 int32
	var aa, lX, e3, ae, lY, b3, dr, b4, b5, e4, b6, f, a9, aA, ab, P int32
	var c, Q, R, S, k, l, T, U, lZ, l4, e5, l5, ds, e6, dt, e7 int32
	var du, e8, dv, e9, fa, l6, l7, l8, fb, fc, l9, ma, dw, b7, fd, fe int32
	var ff, b8, o, ba, fg, mb, mc, fh, fi, b9, fj, md, dx, ca, fk, me int32
	var dy, cb, fl, mf, fm, dz, fn, fo, bb, mg, mh, mi, mj, dA, fp, fq int32
	var fr, mk, ml, mm, cc, fs, cd, ft, ce, fu, dB, fv, fw, fx, dC, fy int32
	var fz, bc, bd, be, bf, fA, fB, y, fC, fD, mn, mo, bg, aO, dD, mp int32
	var fE, aI, mq, aP, mr, bh, ms, mt, fF, fG, fH, fI, fJ, fK, fL, d int32
	var i, h, q, fM, fN, fO, fP, fQ, fR, fS, fT, mu, mv, mw, mx, fU int32
	var fV, fW, fX, cf, fY, my, mz, fZ, f0, mA, dE, mB, bi, f1, f2, mC int32
	var mD, mE, f3, af, mF, f4, mG, f5, mH, mI, ag, f6, f7, f8, f9, mJ int32
	var mK, dF, dG, ga, gb, gc, gd, ge, bj, aQ, gf, t, gg, gh, gi, gj int32
	var gk, gl, mL, mM, gm, gn, cg, gp, mN, gq, dH, gr, gs, bk, mO, mP int32
	var mQ, mR, dI, gt, gu, gv, mS, mT, mU, ch, gw, dJ, gx, gy, gz, dK int32
	var bl, bm, gA, gB, V, gC, gD, mV, dL, aB, bn, gE, mW, mX, gF, gG int32
	var gH, gI, gJ, g, j, gK, gL, gM, gN, mY, bo, mZ, m0, dM, m1, m2 int32
	var m3, m4, gO, ah, m5, m6, m7, m8, m9, dN, gP, gQ, gR, gS, na, nb int32
	var nc, nd, ne, nf, gT, gU, gV, gW, ng, nh, ni, nj, bp, gX, gY, nk int32
	var gZ, nl, g0, nm, g1, g2, g3, nn, dO, no, np, nq, nr, bq, ns, g4 int32
	var nt, g5, nu, nv, nw, nx, g6, ny, aC, br, g7, g8, g9, ha, hb, hc int32
	var nz, nA, aR, dP, hd, he, hf, nB, nC, nD, nE, nF, nG, nH, nI, hg int32
	var hh, nJ, aS, bs, bt, hi, hj, hk, hl, n, p, hm, nK, nL, r, hn int32
	var ho, dQ, ci, hp, hq, nM, nN, hr, hs, cj, ht, nO, hu, dR, hv, hw int32
	var bu, nP, nQ, nR, nS, hx, hy, hz, nT, nU, nV, ck, hA, dS, hB, hC int32
	var hD, dT, bv, bw, hE, hF, W, hG, hH, nW, dU, aJ, bx, nX, nY, hI int32
	var hJ, hK, hL, hM, ai, x, hN, hO, hP, hQ, hR, nZ, n0, cl, hS, hT int32
	var hU, hV, hW, n1, n2, Y, hX, hY, hZ, h0, h1, h2, n3, n4, h3, dV int32
	var n5, h4, h5, n6, n7, n8, n9, oa, ob, oc, od, h6, h7, oe, Z, of int32
	var aK, h8, og, oh, u, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, oi int32
	var oj, ik, il, cm, im, ok, in, dW, io, ip, by, ol, om, on, oo, dX int32
	var iq, ir, is, op, oq, or, cn, it, dY, iu, iv, dZ, iw, bz, bA, ix int32
	var iy, iz, X, iA, iB, os, d0, aL, bB, ot, ou, iC, iD, iE, iF, iG int32
	var aj, aD, iH, iI, iJ, iK, iL, ov, ow, ak, iM, iN, iO, iP, co, iQ int32
	var ox, oy, iR, iS, iT, iU, iV, iW, iX, oz, iY, iZ, oA, oB, oC, cp int32
	var cq, i0, i1, i2, i3, i4, oD, i5, i6, oE, oF, oG, d1, d2, d3, d4 int32
	var d5, cr, i7, cs, ct, cu, d6, cv, cw, i8, i9, ja, jb, d7, oH, jc int32
	var jd, oI, oJ, oK, d8, d9, ea, eb, cx, cy, cz, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, cA, cB, cC, cD int32
	var jv, jw, oL, oM, oN, oO, oP, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, ec, ed, jK, jL, jM, jN, jO, jP, jQ, jR, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, ee, jS, jT, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, cE, bC, bD int32
	var aM, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aE, bO, bP, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, bQ, bR, bS, bT int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int32
	var ko, kp, kq, kr, cF, aT, aU, cG, aV, aW, aX, aY, aZ, a0, ks, kt int32
	var ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int32
	var cH, cI, kK, kL, aN, cJ, kM, kN, cK, kO, kP, cL, kQ, kR, cM, kS int32
	var kT, cN, kU, kV, cO, kW, kX, cP, kY, kZ, a1, cQ, oQ, oR, oS, cR int32
	var k0, k1, cS, k2, k3, cT, k4, k5, cU, k6, k7, cV, k8, k9, cW, la int32
	var lb, cX, lc, ld, le, bU int32
	var ef, oT, oU, oV, oW, oX, oY, lf, lg, oZ, o0, lh, li int64
	var a2, o1, o2 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lu, lx, mj, mm, mR, mU, nS, nV, oo, or, oC, oG, oK, oP, oS
	cY = 0
	ef = 0
	lj = m.G0
	b = lj - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	bV = m.G1
	oT = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oW
	if l3 == cY {
		goto as
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cZ < 0 {
		goto B
	}
	if cZ == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto bS
	default:
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 9888
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 18628
	lu = base.B2i32(l2 < 6)
	if l2 < 6 {
		goto bU
	}
	ex = a3 + 4318
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	if l2 < 6 {
		goto bW
	}
	ey = 7
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	lv = m.G13
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, a3+88888, b)
	a = m.M
j:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cS == 0 {
		goto C
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < k2 {
		goto C
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = k3
	if k3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
C:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cT == 0 {
		goto D
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < k4 {
		goto D
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = k5
	if k5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
D:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cU == 0 {
		goto E
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < k6 {
		goto E
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = k7
	if k7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cV == 0 {
		goto F
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < k8 {
		goto F
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = k9
	if k9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
F:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cW == 0 {
		goto G
	}
	la = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < la {
		goto G
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lb
	if lb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
G:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cX == 0 {
		goto H
	}
	lc = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lc {
		goto H
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ld
	if ld != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
H:
	le = m.G1
	Fn7211(m, le+9871, 218, le+2436)
	a = m.M
	bU = 0
k:
	m.G0 = b + 320
	return bU
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cR == 0 {
		goto j
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < k0 {
		goto j
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = k1
	if k1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+240))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 6
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cQ + 9888
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cQ + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cQ + 18628
	oQ = m.G13
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_Format(m, oR, cQ+88888, b+224)
	a = m.M
	goto B
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+292))
	e = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eB + 1
bY:
	lz = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[181])))
	lA = m.G5
	if ac == lA {
		goto aA
	}
	if s == ac {
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lB = m.G27
	if eC != lB {
		goto bZ
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 15 < uint32(dk) {
		goto b0
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if base.F64_lt(a2, base.F64_convert_i32_s(lC*(1-dk&3))) == 0 {
		goto c
	}
l:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eP
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lQ
	b1 = 221
	lR = m.G38
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	a8 = Fn7206(m, lS, b+260, -2147483647)
	a = m.M
	if a8 == eP {
		aG = b1
		goto f
	}
	Fn7286(m, a8)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eQ {
		aG = b1
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eR
	if eR != 0 {
		aG = b1
		goto f
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aG = b1
f:
	eS = m.G1
	Fn7211(m, eS+9871, aG, eS+2436)
	a = m.M
	cH = 0
	cI = v
b1:
	kK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kK {
		aN = cH
		goto I
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kL
	if kL != 0 {
		aN = cH
		goto I
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	aN = cH
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cJ == 0 {
		goto J
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kM {
		goto J
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kN
	if kN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
J:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cK == 0 {
		goto K
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kO {
		goto K
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kP
	if kP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
K:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cL == 0 {
		goto L
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kQ {
		goto L
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kR
	if kR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
L:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cM == 0 {
		goto M
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kS {
		goto M
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kT
	if kT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
M:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cN == 0 {
		goto N
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kU {
		goto N
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kV
	if kV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
N:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cO == 0 {
		goto O
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kW {
		goto O
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kX
	if kX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
O:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cP == 0 {
		bU = aN
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kY {
		bU = aN
		goto k
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kZ
	if kZ != 0 {
		bU = aN
		goto k
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	bU = aN
	goto k
as:
	switch l2 + -6 {
	case 0:
		dd = cY
		goto aB
	case 1:
		goto b2
	default:
		goto bT
	}
at:
	c7 = 0
	lk = m.G1
	ll = Fn7273(m, l3, l1+l2<<2, b+256, c7, b+288, l2, cZ, lk+9888, c7)
	a = m.M
	if ll < c7 {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if en != 0 {
		az = en
		goto b3
	}
	lm = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[181])))
	eo = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eo {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eo + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bW
	az = bW
b3:
	if 5 < uint32(l2) {
		v = az
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b+288+l2<<2)))
	if ln != 0 {
		goto b5
	}
	a1 = l2
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < em {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = em + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c6
	goto at
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	el = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < el {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = el + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c5
	goto au
aw:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ek {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ek + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c4
	goto av
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ej {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ej + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c3
	goto aw
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ei {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ei + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	goto ax
az:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eh {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eh + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c1
	goto ay
bS:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eg + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c0
	goto az
b5:
	c8 = l2 + 1
	if c8 == 6 {
		v = az
		goto b
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b+288+c8<<2)))
	if lo == 0 {
		a1 = c8
		goto e
	}
	c9 = l2 + 2
	if c9 == 6 {
		v = az
		goto b
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b+288+c9<<2)))
	if lp == 0 {
		a1 = c9
		goto e
	}
	da = l2 + 3
	if da == 6 {
		v = az
		goto b
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b+288+da<<2)))
	if lq == 0 {
		a1 = da
		goto e
	}
	db = l2 + 4
	if db == 6 {
		v = az
		goto b
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b+288+db<<2)))
	if lr == 0 {
		a1 = db
		goto e
	}
	dc = l2 + 5
	if dc == 6 {
		v = az
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b+288+dc<<2)))
	if ls == 0 {
		a1 = dc
		goto e
	}
	v = az
	goto b
aB:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < eq {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = eq + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	er = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < er {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = er + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	es = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < es {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = es + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	et = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = et + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < eu {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = eu + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ev {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ev + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	if dd != 0 {
		v = dd
		goto b
	}
	lt = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[181])))
	ew = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ew {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ew + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bY
	v = bY
	goto b
b2:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ep {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bX
	dd = bX
	goto aB
bU:
	ex = a3 + 5029
	goto bV
bW:
	ey = 6
	goto bX
cl:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ly
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	eU = 0
	O = m.Env.PyObject_VectorcallMethod(m, lU, b+256, int32(-2147483646), eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aC
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aC:
	if O != 0 {
		goto cn
	}
	aH = 0
	kh = 224
	ki = aH
	kj = eU
	kk = v
	kl = aH
	km = aH
	kn = aH
	ko = aH
	kp = aH
	kq = aH
co:
	kr = m.G1
	Fn7211(m, kr+9871, kh, kr+2436)
	a = m.M
	cF = 0
	aT = ki
	aU = kj
	cG = kk
	aV = kl
	aW = km
	aX = kn
	aY = ko
	aZ = kp
	a0 = kq
aD:
	ks = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ks {
		goto aE
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kt
	if kt != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aE:
	if aU == 0 {
		goto P
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ku {
		goto P
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kv
	if kv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	if aT == 0 {
		goto Q
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kw {
		goto Q
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kx
	if kx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	if aV == 0 {
		goto R
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ky {
		goto R
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kz
	if kz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	if aW == 0 {
		goto S
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kA {
		goto S
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kB
	if kB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	if aX == 0 {
		goto T
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kC {
		goto T
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kD
	if kD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if aY == 0 {
		goto U
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kE {
		goto U
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kF
	if kF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	if aZ == 0 {
		goto V
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kG {
		goto V
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kH
	if kH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
V:
	if a0 == 0 {
		goto W
	}
	kI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kI {
		goto W
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kJ
	if kJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
W:
	if cG == 0 {
		aN = cF
		goto I
	}
	cH = cF
	cI = cG
	goto b1
c:
	w = m.Env.PyList_New(m, int32(0))
	a = m.M
	if w != 0 {
		goto cl
	}
	aG = 222
	goto f
aF:
	if eO == 0 {
		goto c
	}
	goto l
m:
	eO = int32(uint32(b0) >> 31)
	goto aF
X:
	if a7 == 0 {
		goto c
	}
	if a4&2 != 0 {
		goto cp
	}
	eN = a7
cq:
	b0 = eN
	goto m
cr:
	lN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	lO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	a7 = lN - lO
	goto X
n:
	if 0 <= a6 {
		eO = a6
		goto aF
	}
	aG = 220
	goto f
aA:
	lL = m.Env.PyObject_RichCompare(m, s, ac, int32(0))
	a = m.M
	lM = Fn7311(m, lL)
	a = m.M
	a6 = lM
	goto n
bZ:
	lI = m.G26
	if eC != lI {
		goto aA
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if a4 != dl {
		goto cs
	}
	a5 = int32(uint32(a4) >> 3)
ct:
	if a5 == 0 {
		goto c
	}
	if a5 == 1 {
		goto cr
	}
	eL = a5<<2 + 8
	dn = a5
	do = ac + eL
	dp = s + eL
cu:
	lJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	lK = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = lJ - lK
	if uint32(dn) < 2 {
		a7 = dq
		goto X
	}
	eM = -4
	if dq == 0 {
		dn = dn + -1
		do = do + eM
		dp = dp + eM
		goto cu
	}
	a7 = dq
	goto X
b0:
	if uint64(base.I64_reinterpret_f64(a2)<<1) < 18437736874454810624 {
		goto cv
	}
	if base.F64_lt(a2, float64(0)) == 0 {
		goto c
	}
	goto l
cv:
	eD = dk & 3
	if base.F64_ge(a2, float64(0)) == 0 {
		goto cw
	}
	if 1 < uint32(eD) {
		goto c
	}
	if base.F64_lt(a2, float64(1.073741824e+09)) != 0 {
		goto l
	}
cx:
	ad = m.Env.PyObject_RichCompare(m, s, ac, int32(0))
	a = m.M
	if ad != 0 {
		goto cy
	}
	aG = 220
	goto f
cw:
	if eD == 0 {
		goto l
	}
	if base.F64_gt(a2, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto cx
cy:
	lD = m.G11
	if ad == lD {
		goto aG
	}
	lE = m.G12
	if ad == lE {
		goto aG
	}
	lF = m.G5
	if ad != lF {
		goto cz
	}
aG:
	lG = m.G11
	bZ = base.B2i32(ad == lG)
cA:
	eE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eE {
		a6 = bZ
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eF
	if eF != 0 {
		a6 = bZ
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	a6 = bZ
	goto n
cz:
	lH = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	bZ = lH
	goto cA
cs:
	eG = 3
	dm = a4 & eG
	eH = dl & eG
	if !(uint32(dm) <= uint32(eH)) {
		b0 = -1
		goto m
	}
	if !(uint32(eH) <= uint32(dm)) {
		b0 = 1
		goto m
	}
	eI = 3
	eJ = int32(uint32(a4) >> (uint(eI) % 32))
	eK = (eJ - int32(uint32(dl)>>(uint(eI)%32))) * (1 - dm)
	if eK != 0 {
		b0 = eK
		goto m
	}
	a5 = eJ
	goto ct
cp:
	eN = 0 - a7
	goto cq
cn:
	eX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lV = m.G20
	if eX == lV {
		goto cB
	}
	lW = m.G21
	if eX != lW {
		goto cC
	}
cB:
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if eY <= 1073741823 {
		goto cD
	}
	b6 = 0
	f = O
	a9 = 0
Y:
	aA = 0
	ab = b6
	P = aA
	c = v
	Q = aA
	R = aA
	S = aA
	k = aA
	l = aA
	T = aA
	U = aA
o:
	if a9 != 0 {
		goto cE
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l4 = m.G20
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lZ != l4 {
		goto cF
	}
	if e5 <= ab {
		goto p
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(l5+ab<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if e6 < 1073741824 {
		du = ds
		e8 = e6
		goto aH
	}
	dv = ds
aI:
	o = dv
	ba = ab + 1
cG:
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mb = m.G21
	if fg == mb {
		goto cH
	}
	mc = m.G20
	if fg != mc {
		goto cI
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fh != 4 {
		bb = fh
		goto aJ
	}
	fi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fj {
		dx = fi
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fj + 1
	md = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dx = md
cJ:
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fk {
		dy = dx
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fk + 1
	me = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dy = me
cK:
	cb = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fl {
		fm = dy
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fl + 1
	mf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fm = mf
cL:
	dz = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fn <= 1073741823 {
		fw = b9
		fx = cb
		dC = dz
		fy = fn
		fz = ca
		goto aK
	}
	bc = b9
	bd = cb
	be = dz
	bf = ca
aL:
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fA {
		d = bc
		i = bd
		h = be
		q = bf
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fB
	if fB == 0 {
		fH = o
		fI = bc
		fJ = bd
		fK = be
		fL = bf
		goto aM
	}
	d = bc
	i = bd
	h = be
	q = bf
q:
	if Q == 0 {
		goto Z
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fM {
		goto Z
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fN
	if fN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto aa
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if R == 0 {
		goto ab
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if S == 0 {
		goto ac
	}
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	mu = m.G11
	if d == mu {
		goto aN
	}
	mv = m.G12
	if d == mv {
		goto aN
	}
	mw = m.G5
	if d != mw {
		goto cM
	}
aN:
	mx = m.G11
	fW = base.B2i32(d == mx)
cN:
	if fW == 0 {
		goto aO
	}
	fX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if fX <= cf {
		goto aP
	}
	if cf <= fX>>1 {
		goto aP
	}
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cf + 1
	my = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(my+cf<<2))) = d
aO:
	fZ = m.G5
	if q == fZ {
		ab = ba
		P = fZ
		Q = d
		R = i
		S = h
		goto o
	}
	f0 = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[184])))
	dE = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[185])))
	mB = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mA, dE, mB)
	a = m.M
	if bi == 0 {
		goto cP
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f1 {
		af = bi
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = f1 + 1
	af = bi
aQ:
	mF = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[186])))
	mG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if f5 == 0 {
		goto cQ
	}
	mH = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, af, f4)
	a = m.M
	ag = mH
cR:
	f6 = 236
	if ag != 0 {
		goto cS
	}
	f7 = 0
	je = f6
	jf = f7
	jg = af
	jh = f7
cT:
	ji = je
	jj = jf
	jk = jg
	jl = jh
	jm = 0
cU:
	jn = U
	jo = T
	jp = ji
	jq = jj
	jr = jk
	js = jl
	jt = jm
	ju = 0
cV:
	bC = q
	bD = d
	aM = f
	bE = c
	bF = i
	bG = h
	bH = jn
	bI = jo
	bJ = k
	bK = l
	bL = jp
	bM = jq
	bN = jr
	aE = js
	bO = jt
	bP = ju
r:
	jU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jU {
		goto aR
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jV
	if jV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aR:
	if aE == 0 {
		goto ad
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jW {
		goto ad
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jX
	if jX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ad:
	jY = bC
	jZ = bD
	j0 = bE
	j1 = bF
	j2 = bG
	j3 = bH
	j4 = bI
	j5 = bJ
	j6 = bK
	j7 = bL
	bQ = bM
	bR = bN
	bS = bP
	bT = bO
cW:
	if bQ == 0 {
		goto ae
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < j8 {
		goto ae
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j9
	if j9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ae:
	if bR == 0 {
		goto af
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ka {
		goto af
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kb
	if kb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	if bT == 0 {
		goto ag
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kc {
		goto ag
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kd
	if kd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ag:
	if bS == 0 {
		goto ah
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ke {
		goto ah
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kf
	if kf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ah:
	kg = m.G1
	Fn7211(m, kg+9871, j7, kg+2436)
	a = m.M
	cF = 0
	aT = jY
	aU = jZ
	cG = j0
	aV = j1
	aW = j2
	aX = j3
	aY = j4
	aZ = j5
	a0 = j6
	goto aD
a:
	cE = 0
	if B == cE {
		jY = z
		jZ = A
		j0 = C
		j1 = D
		j2 = E
		j3 = F
		j4 = G
		j5 = H
		j6 = I
		j7 = J
		bQ = K
		bR = L
		bS = cE
		bT = N
		goto cW
	}
	bC = z
	bD = A
	aM = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	aE = cE
	bO = N
	bP = cE
	goto r
d:
	ee = 0
	jS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jS {
		z = am
		A = an
		B = ao
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		N = ee
		goto a
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jT
	if jT != 0 {
		z = am
		A = an
		B = ao
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		N = ee
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	z = am
	A = an
	B = ao
	C = ap
	D = aq
	E = ar
	F = as
	G = at
	H = au
	I = av
	J = aw
	K = ax
	L = ay
	N = ee
	goto a
aS:
	if 1073741823 < dr {
		b6 = b3
		f = b4
		a9 = b5
		goto Y
	}
	e4 = dr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		b6 = b3
		f = b4
		a9 = b5
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	b6 = b3
	f = b4
	a9 = b5
	goto Y
cC:
	e1 = 224
	e2 = 0
	b2 = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if b2 != 0 {
		goto cX
	}
	aa = 0
	al = O
	am = aa
	an = aa
	ao = aa
	ap = v
	aq = aa
	ar = aa
	as = aa
	at = aa
	au = aa
	av = aa
	aw = e1
	ax = e2
	ay = aa
	goto d
cD:
	eZ = eY + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	e0 = 0
	b3 = e0
	dr = eZ
	b4 = O
	b5 = e0
	goto aS
cX:
	lX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lX)+112))
	if e3 == 0 {
		ae = 0
		al = O
		am = ae
		an = ae
		ao = b2
		ap = v
		aq = ae
		ar = ae
		as = ae
		at = ae
		au = ae
		av = ae
		aw = e1
		ax = e2
		ay = ae
		goto d
	}
	lY = *(*int32)(unsafe.Add(a, uint32(O)))
	b3 = -1
	dr = lY
	b4 = b2
	b5 = e3
	goto aS
aT:
	al = jK
	am = jL
	an = jM
	ao = f
	ap = c
	aq = jN
	ar = jO
	as = U
	at = T
	au = k
	av = l
	aw = jP
	ax = jQ
	ay = jR
	goto d
ai:
	jK = o
	jL = P
	jM = Q
	jN = R
	jO = S
	jP = ec
	jQ = ed
	jR = 0
	goto aT
aU:
	bC = P
	bD = Q
	aM = jD
	bE = c
	bF = R
	bG = S
	bH = U
	bI = T
	bJ = k
	bK = l
	bL = jE
	bM = jF
	bN = jG
	aE = jH
	bO = jI
	bP = jJ
	goto r
aV:
	jD = jx
	jE = jy
	jF = jz
	jG = jA
	jH = jB
	jI = jC
	jJ = 0
	goto aU
s:
	jv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jv {
		goto aW
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jw
	if jw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	oL = Fn7309(m)
	a = m.M
	if oL != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	oM = m.G1
	oN = m.G38
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, oM+37992, b+208)
	a = m.M
cY:
	jx = f
	jy = 223
	jz = cD
	jA = cC
	jB = aO
	jC = 0
	goto aV
t:
	je = cx
	jf = cy
	jg = 0
	jh = cz
	goto cT
aj:
	cx = ea
	cy = 0
	cz = eb
	goto t
aX:
	ea = 236
	eb = 0
	goto aj
ak:
	jK = t
	jL = q
	jM = d
	jN = i
	jO = h
	jP = d8
	jQ = d9
	jR = 0
	goto aT
aY:
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i9 {
		goto aZ
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ja
	if ja != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aZ:
	jb = 236
	d7 = 0
	oH = Fn7309(m)
	a = m.M
	if oH == d7 {
		goto cZ
	}
	cx = jb
	cy = aB
	cz = d7
	goto t
u:
	cw = 0
	bC = q
	bD = d
	aM = f
	bE = cv
	bF = i
	bG = h
	bH = g
	bI = j
	bJ = k
	bK = l
	bL = 239
	bM = cw
	bN = cw
	aE = dO
	bO = cw
	bP = cw
	goto r
v:
	d6 = 0
	jn = g
	jo = j
	jp = cs
	jq = ct
	jr = d6
	js = cu
	jt = d6
	ju = d6
	goto cV
a0:
	cs = i7
	ct = gk
	cu = 0
	goto v
a1:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = hx
	L = 0
	N = r
	goto a
a2:
	cr = 0
	if d1 == cr {
		z = n
		A = d
		B = f
		C = p
		D = i
		E = h
		F = g
		G = j
		H = d2
		I = d3
		J = d4
		K = d5
		L = cr
		N = cr
		goto a
	}
	al = d1
	am = n
	an = d
	ao = f
	ap = p
	aq = i
	ar = h
	as = g
	at = j
	au = d2
	av = d3
	aw = d4
	ax = d5
	ay = cr
	goto d
a3:
	i3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i3 {
		goto a4
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i4
	if i4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	oD = Fn7309(m)
	a = m.M
	if oD != 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i2
	i5 = m.G1
	if aJ != 0 {
		goto c1
	}
	i6 = 18628
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i5 + i6
	oE = m.G38
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, i5+37992, b+112)
	a = m.M
c0:
	d1 = aJ
	d2 = k
	d3 = l
	d4 = 255
	d5 = 0
	goto a2
a5:
	i1 = 0
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = ai
	I = x
	J = i0
	K = i1
	L = ci
	N = i1
	goto a
w:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = cp
	K = cq
	L = 0
	N = u
	goto a
c3:
	iW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iW {
		goto a6
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iX
	if iX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	oz = Fn7309(m)
	a = m.M
	if oz != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iV
	iY = m.G1
	if aL != 0 {
		goto c5
	}
	iZ = 18628
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iY + iZ
	oA = m.G38
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, iY+37992, b+64)
	a = m.M
c4:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = iz
	K = 0
	L = aL
	N = 0
	goto a
a7:
	b8 = 0
	jx = fe
	jy = ff
	jz = b8
	jA = b8
	jB = b8
	jC = b8
	goto aV
p:
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto a8
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[187])))
	dw = m.Env.PyUnicode_Join(m, ma, w)
	a = m.M
	if dw != 0 {
		goto c7
	}
	kh = 270
	ki = P
	kj = Q
	kk = c
	kl = R
	km = S
	kn = U
	ko = T
	kp = k
	kq = l
	goto co
cE:
	e9 = m.T0[a9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if e9 != 0 {
		o = e9
		ba = ab
		goto cG
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto p
	}
	l6 = m.G37
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = Fn7303(m, fa, l7)
	a = m.M
	if l8 != 0 {
		goto c8
	}
	fe = f
	ff = 224
	goto a7
aH:
	*(*int32)(unsafe.Add(a, uint32(du))) = e8 + 1
	dv = du
	goto aI
cF:
	if e5 <= ab {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f+16+ab<<2)))
	e7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < e7 {
		dv = dt
		goto aI
	}
	du = dt
	e8 = e7
	goto aH
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
c7:
	b7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b7 == 0 {
		fe = dw
		ff = 270
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = dw
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = c
	cF = b7
	aT = P
	aU = Q
	cG = c
	aV = R
	aW = S
	aX = U
	aY = T
	aZ = k
	a0 = l
	goto aD
aM:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	d = fI
	i = fJ
	h = fK
	q = fL
	goto q
da:
	fC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fC {
		goto a9
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a9:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(mo)+112))
	aO = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aO != 0 {
		goto db
	}
	dD = 0
	cA = mn + 18628
	cB = dD
	cC = dD
	cD = dD
	goto s
ba:
	ec = 223
	ed = 0
	goto ai
cI:
	y = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if y != 0 {
		goto da
	}
	goto ba
aK:
	*(*int32)(unsafe.Add(a, uint32(dC))) = fy + 1
	bc = fw
	bd = fx
	be = dC
	bf = fz
	goto aL
dc:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fs {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fs + 1
dd:
	cd = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ft {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ft + 1
de:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fu {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fu + 1
df:
	dB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741824 <= fv {
		bc = cc
		bd = ce
		be = dB
		bf = cd
		goto aL
	}
	fw = cc
	fx = ce
	dC = dB
	fy = fv
	fz = cd
	goto aK
aJ:
	if bb < 5 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 4
	mg = m.G1
	mh = m.G38
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+88972, b+176)
	a = m.M
	goto ba
cH:
	fo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fo == 4 {
		goto dc
	}
	bb = fo
	goto aJ
dg:
	dA = 0
	fp = 223
	if bb < dA {
		ec = fp
		ed = dA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bb
	fq = m.G1
	if bb == 1 {
		goto dh
	}
	fr = 18628
di:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fq + fr
	mk = m.G38
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, fq+37992, b+192)
	a = m.M
	ec = fp
	ed = dA
	goto ai
dh:
	fr = 89434
	goto di
db:
	mp = m.G1
	fE = 0
	aI = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aI == 0 {
		cA = mp + 89434
		cB = 1
		cC = fE
		cD = 0
		goto s
	}
	mq = m.G1
	aP = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aP == 0 {
		cA = mq + 18628
		cB = 2
		cC = fE
		cD = aI
		goto s
	}
	mr = m.G1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bh == 0 {
		cA = mr + 18628
		cB = 3
		cC = aP
		cD = aI
		goto s
	}
	ms = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mt = Fn7308(m, ms, 4)
	a = m.M
	if !(0 <= mt) {
		jD = f
		jE = 223
		jF = aI
		jG = aP
		jH = aO
		jI = bh
		jJ = y
		goto aU
	}
	fF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fF {
		d = aO
		i = aP
		h = bh
		q = aI
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fG
	if fG != 0 {
		d = aO
		i = aP
		h = bh
		q = aI
		goto q
	}
	fH = y
	fI = aO
	fJ = aP
	fK = bh
	fL = aI
	goto aM
cM:
	fU = 0
	fV = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fU <= fV {
		fW = fV
		goto cN
	}
	ea = 227
	eb = fU
	goto aj
aP:
	mz = m.Env.PyList_Append(m, w, d)
	a = m.M
	if mz != -1 {
		goto aO
	}
	ea = 228
	eb = 0
	goto aj
cP:
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto dj
	}
	mC = m.G15
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, f2, mD)
	a = m.M
	if mE == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	f3 = Fn7214(m, dE)
	a = m.M
	if f3 == 0 {
		goto aX
	}
	af = f3
	goto aQ
cQ:
	mI = m.Env.PyObject_GetAttr(m, af, f4)
	a = m.M
	ag = mI
	goto cR
cS:
	f8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f8 {
		goto bb
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f9
	if f9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bb:
	mJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mK = m.G28
	if mJ == mK {
		goto dk
	}
	ge = -2147483647
	bj = ag
	aQ = 0
	gf = b + 260
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aQ
	t = Fn7206(m, bj, gf, ge)
	a = m.M
	if aQ == 0 {
		goto al
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gg {
		goto al
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gh
	if gh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
al:
	gi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gi {
		goto bc
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gj
	if gj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bc:
	gk = 0
	if t != 0 {
		goto dm
	}
	cx = f6
	cy = gk
	cz = 0
	goto t
dk:
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ga {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = ga + 1
dn:
	gb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < gb {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = gb + 1
do:
	gc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gc {
		goto bd
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gd
	if gd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bd:
	ge = 2
	bj = dF
	aQ = dG
	gf = b + 256
	goto dl
dm:
	gl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mL = m.G21
	if gl == mL {
		goto dp
	}
	mM = m.G20
	if gl != mM {
		goto dq
	}
	gm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gm != 2 {
		bk = gm
		goto be
	}
	gn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gp {
		gq = gn
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gp + 1
	mN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gq = mN
dr:
	dH = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(dH)))
	if gr <= 1073741823 {
		gy = gr
		gz = cg
		dK = dH
		goto bf
	}
	bl = cg
	bm = dH
bg:
	gA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gA {
		g = bl
		j = bm
		goto x
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gB
	if gB == 0 {
		gH = t
		gI = bl
		gJ = bm
		goto bh
	}
	g = bl
	j = bm
x:
	if U == 0 {
		goto am
	}
	gK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gK {
		goto am
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gL
	if gL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if T == 0 {
		goto an
	}
	gM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gM {
		goto an
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gN
	if gN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	mY = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[187])))
	mZ = m.G5
	if bo != mZ {
		goto ds
	}
	m0 = m.G5
	if g != m0 {
		goto y
	}
ao:
	nn = m.G12
	if c != nn {
		goto dt
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dO
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = np
	nq = m.G38
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	bq = Fn7206(m, nr, b+260, -2147483647)
	a = m.M
	ns = m.G12
	if bq == dO {
		cv = ns
		goto u
	}
	Fn7286(m, bq)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	nt = m.G12
	if 1073741823 < g4 {
		cv = nt
		goto u
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g5
	nu = m.G12
	if g5 != 0 {
		cv = nu
		goto u
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	nv = m.G12
	cv = nv
	goto u
bh:
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	g = gI
	j = gJ
	goto x
du:
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gC {
		goto bi
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gD
	if gD != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bi:
	mV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	aB = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if aB != 0 {
		goto dv
	}
	i8 = 0
	goto aY
bj:
	d8 = 236
	d9 = 0
	goto ak
dq:
	V = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if V != 0 {
		goto du
	}
	goto bj
bf:
	*(*int32)(unsafe.Add(a, uint32(dK))) = gy + 1
	bl = gz
	bm = dK
	goto bg
dw:
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gw {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gw + 1
dx:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741824 <= gx {
		bl = ch
		bm = dJ
		goto bg
	}
	gy = gx
	gz = ch
	dK = dJ
	goto bf
be:
	if bk < 3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	mO = m.G1
	mP = m.G38
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+88972, b+128)
	a = m.M
	goto bj
dp:
	gs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gs == 2 {
		goto dw
	}
	bk = gs
	goto be
dy:
	dI = 0
	gt = 236
	if bk < dI {
		d8 = gt
		d9 = dI
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	gu = m.G1
	if bk == 1 {
		goto dz
	}
	gv = 18628
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu + gv
	mS = m.G38
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, gu+37992, b+144)
	a = m.M
	d8 = gt
	d9 = dI
	goto ak
dz:
	gv = 89434
	goto dA
dv:
	bn = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bn == 0 {
		i8 = 1
		goto aY
	}
	gE = 0
	mW = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	mX = Fn7308(m, mW, 2)
	a = m.M
	if !(gE <= mX) {
		ji = 236
		jj = aB
		jk = V
		jl = gE
		jm = bn
		goto cU
	}
	gF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gF {
		g = aB
		j = bn
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gG
	if gG != 0 {
		g = aB
		j = bn
		goto x
	}
	gH = V
	gI = aB
	gJ = bn
	goto bh
g:
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hm {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hm + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	r = m.Env.PyObject_VectorcallMethod(m, nL, b+256, int32(-2147483644), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hn {
		goto bk
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bk:
	dQ = 255
	ci = 0
	if r != 0 {
		goto dC
	}
	hp = 0
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = hp
	L = ci
	N = hp
	goto a
bl:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = hk
	p = hl
	goto g
bm:
	if gS != 0 {
		goto ao
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(na)+87)))
	if nb&1 != 0 {
		goto dD
	}
	n = q
	p = c
	goto g
y:
	gO = 237
	ah = m.Env.PyObject_RichCompare(m, g, bo, int32(2))
	a = m.M
	if ah == 0 {
		i7 = gO
		goto a0
	}
	m5 = m.G11
	if ah == m5 {
		goto bn
	}
	m6 = m.G12
	if ah == m6 {
		goto bn
	}
	m7 = m.G5
	if ah != m7 {
		goto dE
	}
bn:
	m8 = m.G11
	dN = base.B2i32(ah == m8)
dF:
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gP {
		goto bo
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gQ
	if gQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	gR = 0
	if gR <= dN {
		gS = dN
		goto bm
	}
	cs = gO
	ct = 0
	cu = gR
	goto v
ds:
	dM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m1 = m.G27
	if dM == m1 {
		goto y
	}
	m2 = m.G26
	if dM != m2 {
		goto dG
	}
	if g == bo {
		goto ao
	}
	goto y
dG:
	m3 = m.G10
	if dM != m3 {
		goto y
	}
	if g == bo {
		goto ao
	}
	m4 = m.Env.PyUnicode_Equal(m, g, bo)
	a = m.M
	gS = base.B2i32(m4 != 0)
	goto bm
dE:
	m9 = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	dN = m9
	goto dF
dD:
	nc = m.G11
	if c == nc {
		goto bp
	}
	nd = m.G12
	if c == nd {
		goto bp
	}
	ne = m.G5
	if c != ne {
		goto dH
	}
bp:
	nf = m.G11
	gV = base.B2i32(c == nf)
dI:
	if gV == 0 {
		goto dJ
	}
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gW
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nh
	ni = m.G38
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	bp = Fn7206(m, nj, b+260, -2147483647)
	a = m.M
	if bp != 0 {
		goto dK
	}
	cs = 246
	ct = 0
	cu = gW
	goto v
dH:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gT <= gU {
		gV = gU
		goto dI
	}
	cs = 245
	ct = 0
	cu = gT
	goto v
ap:
	g3 = 0
	z = q
	A = d
	B = f
	C = c
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = 246
	K = 0
	L = g3
	N = g3
	goto a
dJ:
	nk = m.G12
	gZ = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < gZ {
		goto dL
	}
	nl = m.G12
	*(*int32)(unsafe.Add(a, uint32(nl))) = gZ + 1
dL:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	nm = m.G12
	if g0 <= 1073741823 {
		goto dM
	}
	n = q
	p = nm
	goto g
dK:
	Fn7286(m, bp)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gX {
		goto ap
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gY
	if gY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto ap
dM:
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g1
	g2 = m.G12
	if g1 != 0 {
		n = q
		p = g2
		goto g
	}
	hk = q
	hl = g2
	goto bl
dt:
	nw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nx = m.G10
	if nw != nx {
		goto dN
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		aC = c
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g6 + 1
	aC = c
bq:
	if aC != 0 {
		goto dO
	}
	i7 = 242
	goto a0
dN:
	ny = m.Env.PyObject_Str(m, c)
	a = m.M
	aC = ny
	goto bq
dO:
	br = m.Env.PyNumber_Add(m, aC, q)
	a = m.M
	if br == 0 {
		g7 = 0
		al = aC
		am = q
		an = d
		ao = f
		ap = c
		aq = i
		ar = h
		as = g
		at = j
		au = k
		av = l
		aw = 242
		ax = g7
		ay = g7
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g8 {
		goto br
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g9
	if g9 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
br:
	ha = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ha {
		goto bs
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hb
	if hb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bs:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nz = m.G26
	nA = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[191])))
	if hc != nz {
		goto dP
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dP&1 == 0 {
		goto dQ
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hd {
		bt = aR
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hd + 1
	bt = aR
bt:
	hi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hi {
		n = br
		p = bt
		goto g
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hj
	if hj != 0 {
		n = br
		p = bt
		goto g
	}
	hk = br
	hl = bt
	goto bl
h:
	if aS != 0 {
		bt = aS
		goto bt
	}
	bs = 0
	bC = br
	bD = d
	aM = f
	bE = c
	bF = i
	bG = h
	bH = g
	bI = j
	bJ = k
	bK = l
	bL = 243
	bM = bs
	bN = bs
	aE = bs
	bO = bs
	bP = bs
	goto r
dR:
	hg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if he != 0 {
		goto dS
	}
	hh = hg
dT:
	nJ = m.Env.PyLong_FromLong(m, hh+1)
	a = m.M
	aS = nJ
	goto h
dP:
	nG = m.G27
	if hc != nG {
		goto dU
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	nH = m.Env.PyFloat_FromDouble(m, base.F64_add(o1, float64(1)))
	a = m.M
	aS = nH
	goto h
dQ:
	he = dP & 2
	hf = int32(uint32(dP) >> 3)
	if hf == 1 {
		goto dR
	}
	if hf != 2 {
		goto dV
	}
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lf = oX<<30 | oY
	if he != 0 {
		goto dW
	}
	lg = lf
dX:
	nB = m.Env.PyLong_FromLongLong(m, lg+1)
	a = m.M
	aS = nB
	goto h
dV:
	nC = m.G26
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+48))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	aS = nF
	goto h
dW:
	lg = 0 - lf
	goto dX
dU:
	nI = m.Env.PyNumber_InPlaceAdd(m, c, aR)
	a = m.M
	aS = nI
	goto h
dS:
	hh = 0 - hg
	goto dT
dC:
	hq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nM = m.G21
	if hq == nM {
		goto dY
	}
	nN = m.G20
	if hq != nN {
		goto dZ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hr != 2 {
		bu = hr
		goto bu
	}
	hs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ht {
		hu = hs
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ht + 1
	nO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hu = nO
d0:
	dR = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hv <= 1073741823 {
		hC = cj
		hD = hv
		dT = dR
		goto bv
	}
	bv = cj
	bw = dR
bw:
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		ai = bv
		x = bw
		goto z
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hF
	if hF == 0 {
		hK = bv
		hL = bw
		hM = r
		goto bx
	}
	ai = bv
	x = bw
z:
	if k == 0 {
		goto aq
	}
	hN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hN {
		goto aq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hO
	if hO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	if l == 0 {
		goto ar
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hP {
		goto ar
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hQ
	if hQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	hR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hR {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hR + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aF
	cl = m.Env.PyObject_VectorcallMethod(m, n0, b+256, int32(-2147483646), int32(0))
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hS {
		goto by
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hT
	if hT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
by:
	if cl != 0 {
		goto d2
	}
	i0 = 256
	goto a5
bx:
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	ai = hK
	x = hL
	goto z
d3:
	hG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hG {
		goto bz
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hH
	if hH != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bz:
	nW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(nW)+112))
	aJ = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if aJ != 0 {
		goto d4
	}
	i2 = 0
	goto a3
bA:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = 0
	L = ci
	N = r
	goto a
dZ:
	W = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if W != 0 {
		goto d3
	}
	goto bA
bv:
	*(*int32)(unsafe.Add(a, uint32(dT))) = hD + 1
	bv = hC
	bw = dT
	goto bw
d5:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hA {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hA + 1
d6:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= hB {
		bv = ck
		bw = dS
		goto bw
	}
	hC = ck
	hD = hB
	dT = dS
	goto bv
bu:
	if bu < 3 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	nP = m.G1
	nQ = m.G38
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, nP+88972, b+80)
	a = m.M
	goto bA
dY:
	hw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hw == 2 {
		goto d5
	}
	bu = hw
	goto bu
d7:
	hx = 0
	if bu < hx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	hy = m.G1
	if bu == 1 {
		goto d8
	}
	hz = 18628
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hy + hz
	nT = m.G38
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, hy+37992, b+96)
	a = m.M
	goto a1
d8:
	hz = 89434
	goto d9
d4:
	bx = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if bx == 0 {
		i2 = 1
		goto a3
	}
	nX = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	nY = Fn7308(m, nX, 2)
	a = m.M
	if !(0 <= nY) {
		al = aJ
		am = n
		an = d
		ao = f
		ap = p
		aq = i
		ar = h
		as = g
		at = j
		au = k
		av = l
		aw = 255
		ax = bx
		ay = W
		goto d
	}
	hI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hI {
		ai = aJ
		x = bx
		goto z
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hJ
	if hJ != 0 {
		ai = aJ
		x = bx
		goto z
	}
	hK = aJ
	hL = bx
	hM = W
	goto bx
d2:
	hU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hU {
		goto bB
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hV
	if hV != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bB:
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hW {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hW + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ai
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, n2, b+256, int32(-2147483645), int32(0))
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hX {
		goto bC
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hY
	if hY != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bC:
	if Y == 0 {
		i0 = 259
		goto a5
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hZ {
		goto bD
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = h0
	if h0 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bD:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h1 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h1 + 1
eb:
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n3 = m.G26
	n4 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[191])))
	if h2 != n3 {
		goto ec
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dV&1 == 0 {
		goto ed
	}
	n5 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	Z = n5
i:
	if Z != 0 {
		goto ee
	}
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = 264
	K = e
	L = ci
	N = 0
	goto a
ef:
	h6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h4 != 0 {
		goto eg
	}
	h7 = h6
eh:
	oe = m.Env.PyLong_FromLong(m, h7+-1)
	a = m.M
	Z = oe
	goto i
ec:
	ob = m.G27
	if h2 != ob {
		goto ei
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	oc = m.Env.PyFloat_FromDouble(m, base.F64_add(o2, float64(-1)))
	a = m.M
	Z = oc
	goto i
ed:
	h4 = dV & 2
	h5 = int32(uint32(dV) >> 3)
	if h5 == 1 {
		goto ef
	}
	if h5 != 2 {
		goto ej
	}
	oZ = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	o0 = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	lh = oZ<<30 | o0
	if h4 != 0 {
		goto ek
	}
	li = lh
el:
	n6 = m.Env.PyLong_FromLongLong(m, li+-1)
	a = m.M
	Z = n6
	goto i
ej:
	n7 = m.G26
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+48))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+4))
	oa = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, s, h3)
	a = m.M
	Z = oa
	goto i
ek:
	li = 0 - lh
	goto el
ei:
	od = m.Env.PyNumber_Subtract(m, s, h3)
	a = m.M
	Z = od
	goto i
eg:
	h7 = 0 - h6
	goto eh
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	of = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[194])))
	if aK != 0 {
		goto em
	}
	ih = Z
	ii = e
en:
	d1 = ih
	d2 = Y
	d3 = x
	d4 = 262
	d5 = ii
	goto a2
eo:
	ij = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oi = m.G21
	if ij == oi {
		goto ep
	}
	oj = m.G20
	if ij != oj {
		goto eq
	}
	ik = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ik != 2 {
		by = ik
		goto bE
	}
	il = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < im {
		in = il
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = im + 1
	ok = *(*int32)(unsafe.Add(a, uint32(u)+12))
	in = ok
er:
	dW = *(*int32)(unsafe.Add(a, uint32(in)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dW)))
	if io <= 1073741823 {
		iv = cm
		dZ = dW
		iw = io
		goto bF
	}
	bz = cm
	bA = dW
bG:
	ix = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ix {
		aj = bz
		aD = bA
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iy
	if iy == 0 {
		iE = bz
		iF = bA
		iG = u
		goto bH
	}
	aj = bz
	aD = bA
A:
	iH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iH {
		goto bI
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iI
	if iI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bI:
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iJ {
		goto bJ
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iK
	if iK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bJ:
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iL {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iL + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Y
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	ak = m.Env.PyObject_VectorcallMethod(m, ow, b+256, int32(-2147483645), int32(0))
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iM {
		goto bK
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iN
	if iN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bK:
	if ak != 0 {
		goto et
	}
	iO = 0
	iR = iO
	iS = iO
eu:
	z = n
	A = d
	B = f
	C = aD
	D = aj
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = 268
	K = 0
	L = iR
	N = iS
	goto a
em:
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h8 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = h8 + 1
ev:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[196])))
	u = m.Env.PyObject_VectorcallMethod(m, oh, b+256, int32(-2147483642), aK)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h9 {
		goto bL
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ia
	if ia != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bL:
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto bM
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ic
	if ic != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bM:
	id = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < id {
		goto bN
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ie
	if ie != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bN:
	if u != 0 {
		goto eo
	}
	ig = 0
	ih = ig
	ii = ig
	goto en
bO:
	goto c3
bH:
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
	aj = iE
	aD = iF
	goto A
eq:
	iz = 262
	X = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if X != 0 {
		goto ew
	}
	cp = iz
	cq = 0
	goto w
bF:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = iw + 1
	bz = iv
	bA = dZ
	goto bG
ex:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < it {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = it + 1
ey:
	dY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741824 <= iu {
		bz = cn
		bA = dY
		goto bG
	}
	iv = cn
	dZ = dY
	iw = iu
	goto bF
bE:
	if by < 3 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ol = m.G1
	om = m.G38
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, ol+88972, b+32)
	a = m.M
	cp = 262
	cq = 0
	goto w
ep:
	ip = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ip == 2 {
		goto ex
	}
	by = ip
	goto bE
ez:
	dX = 0
	iq = 262
	if by < dX {
		cp = iq
		cq = dX
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	ir = m.G1
	if by == 1 {
		goto eA
	}
	is = 18628
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ir + is
	op = m.G38
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, ir+37992, b+48)
	a = m.M
	cp = iq
	cq = dX
	goto w
eA:
	is = 89434
	goto eB
ew:
	iA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iA {
		goto bP
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iB
	if iB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bP:
	os = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(os)+112))
	aL = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if aL == 0 {
		iV = 0
		goto bO
	}
	bB = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if bB == 0 {
		iV = 1
		goto bO
	}
	ot = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	ou = Fn7308(m, ot, 2)
	a = m.M
	if !(0 <= ou) {
		al = bB
		am = n
		an = d
		ao = f
		ap = p
		aq = i
		ar = h
		as = g
		at = j
		au = Y
		av = x
		aw = 262
		ax = X
		ay = aL
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iC {
		aj = aL
		aD = bB
		goto A
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iD
	if iD != 0 {
		aj = aL
		aD = bB
		goto A
	}
	iE = aL
	iF = bB
	iG = X
	goto bH
bQ:
	iT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iT {
		ab = ba
		P = n
		c = aD
		Q = d
		R = aj
		S = h
		k = Y
		l = x
		T = j
		U = g
		goto o
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iU
	if iU != 0 {
		ab = ba
		P = n
		c = aD
		Q = d
		R = aj
		S = h
		k = Y
		l = x
		T = j
		U = g
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ab = ba
	P = n
	c = aD
	Q = d
	R = aj
	S = h
	k = Y
	l = x
	T = j
	U = g
	goto o
et:
	iP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	co = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if iP <= co {
		goto bR
	}
	if co <= iP>>1 {
		goto bR
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iQ {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = iQ + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = co + 1
	ox = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(ox+co<<2))) = ak
	goto bQ
bR:
	oy = m.Env.PyList_Append(m, w, ak)
	a = m.M
	if oy != -1 {
		goto bQ
	}
	iR = 0
	iS = ak
	goto eu
c5:
	iZ = 89434
	goto c6
c1:
	i6 = 89434
	goto c2
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i8
	jc = m.G1
	if aB != 0 {
		goto eD
	}
	jd = 18628
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jc + jd
	oI = m.G38
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, jc+37992, b+160)
	a = m.M
	cx = jb
	cy = aB
	cz = d7
	goto t
eD:
	jd = 89434
	goto eE
}
func Fn7875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, jT, b, g, jU, dD, jV, dE, jW, jX, I, jY, aR, jZ, dF, dG int32
	var j0, j1, j2, bu, cx, dH, cy, dI, dJ, dK, dL, bv, dM, cz, cA, cB int32
	var j3, j4, cC, dN, j5, j6, cD, dO, j7, j8, bw, dP, b0, bx, dQ, dR int32
	var j9, b1, ka, dS, kb, kc, ak, aF, kd, cE, ke, dT, kf, kg, kh, ki int32
	var aS, b2, dU, dV, kj, kk, by, dW, dX, dY, a6, dZ, d0, kl, d1, km int32
	var kn, a7, d2, d3, ko, kp, d4, kq, d5, kr, ks, aT, d6, kt, ku, d7 int32
	var d8, d9, kv, b3, kw, ea, kx, ky, cF, kz, eb, kA, kB, cG, J, cH int32
	var ec, ed, kC, ee, kD, ef, kE, kF, aa, eg, eh, kG, kH, a8, ei, cI int32
	var ej, ek, el, em, en, eo, aU, kI, ep, kJ, eq, kK, kL, aV, er, es int32
	var et, eu, ev, b4, ew, ex, ey, ez, cJ, kM, kN, b5, kO, kP, bz, a9 int32
	var eA, eB, eC, D, E, cK, eD, cL, kQ, kR, b6, eE, eF, eG, eH, kS int32
	var kT, kU, bA, b7, cM, b8, ab, G, B, H, ac, eI, eJ, eK, cN, c int32
	var eL, eM, kV, cO, eN, kW, kX, X, eO, eP, kY, b9, kZ, k0, eQ, k1 int32
	var k2, ba, eR, eS, k3, eT, k4, k5, bb, eU, eV, eW, d, k6, eX, k7 int32
	var eY, k8, k9, aG, eZ, bc, e0, e, e1, e2, e3, e4, e5, e6, la, e7 int32
	var lb, e8, lc, ld, ad, bd, le, lf, lg, lh, e9, fa, fb, fc, fd, fe int32
	var al, ff, fg, li, lj, ae, fh, cP, fi, fj, fk, lk, bB, ll, lm, cQ int32
	var ln, lo, lp, av, lq, lr, ls, lt, lu, cR, fl, fm, fn, lv, bC, fo int32
	var fp, fq, lw, fr, lx, r, af, fs, ft, fu, be, ca, fv, fw, fx, cb int32
	var ly, lz, fy, lA, lB, C, fz, fA, cS, bf, fB, bD, fC, fD, fE, f int32
	var fF, fG, lC, lD, fH, lE, fI, lF, lG, lH, lI, ag, fJ, fK, cc, fL int32
	var lJ, lK, fM, fN, lL, lM, fO, lN, fP, fQ, fR, lO, fS, fT, lP, lQ int32
	var fU, lR, fV, fW, lS, lT, fX, fY, lU, fZ, lV, f0, lW, f1, lX, lY int32
	var lZ, l2, l3, l4, l5, l6, l7, f2, l8, l9, Y, f3, f4, f5, bg, cd int32
	var f6, f7, f8, bh, aW, f9, ga, gb, gc, ma, mb, bE, gd, ge, gf, gg int32
	var gh, mc, gi, md, bF, gj, me, mf, mg, mh, mi, gk, ce, cT, mj, mk int32
	var ml, gl, gm, mm, mn, bi, gn, gp, gq, mo, mp, bG, gr, gs, gt, gu int32
	var A, mq, gv, mr, gw, ms, mt, ah, bH, mu, mv, mw, mx, gx, gy, gz int32
	var gA, gB, gC, cU, my, am, cf, gD, mz, mA, ai, gE, cV, gF, gG, gH int32
	var mB, bI, mC, mD, cW, mE, mF, mG, aw, mH, mI, mJ, mK, mL, cX, gI int32
	var gJ, gK, mM, bJ, gL, gM, gN, cY, mN, cg, gO, cZ, bK, c0, gP, gQ int32
	var gR, c1, c2, c3, gS, gT, gU, gV, gW, mO, mP, c4, t, mQ, gX, mR int32
	var gY, mS, mT, bj, gZ, g0, mU, g1, g2, K, mV, g3, mW, g4, mX, mY int32
	var L, mZ, c5, g5, m0, bL, c6, g6, c7, g7, g8, g9, ha, bM, hb, hc int32
	var c8, c9, da, m1, m2, db, hd, m3, m4, m5, m6, dc, he, m7, m8, bN int32
	var hf, hg, aX, hh, hi, hj, hk, hl, hm, hn, m9, ho, na, hp, nb, nc int32
	var aj, hq, dd, nd, ne, nf, ng, hr, hs, ht, hu, hv, nh, de, bO, an int32
	var hw, hx, ni, nj, ao, hy, df, hz, hA, hB, nk, nl, nm, nn, hC, hD int32
	var hE, hF, hG, hH, hI, no, np, dg, hJ, ax, dh, hK, hL, hM, ch, hN int32
	var nq, nr, j, hO, ns, ap, ci, hP, nt, nu, aq, hQ, di, hR, hS, hT int32
	var dj, nv, nw, nx, ny, hU, hV, nz, hW, hX, hY, nA, cj, hZ, nB, h0 int32
	var Z, h1, h2, h3, nC, nD, F, h4, dk, h5, h6, h7, h8, h9, ia, nE int32
	var ib, nF, ic, nG, nH, aY, id, ie, ig, aZ, nI, ih, nJ, ii, nK, nL int32
	var a0, ij, ik, il, im, in, io, nM, ip, nN, iq, nO, nP, a1, ir, bk int32
	var is, it, iu, nQ, iv, iw, aH, nR, ix, nS, iy, nT, nU, ay, iz, iA int32
	var dl, nV, nW, bl, iB, iC, bm, iD, iE, nX, iF, iG, iH, iI, iJ, nY int32
	var iK, nZ, iL, n0, n1, a2, iM, iN, iO, bn, bo, iP, iQ, iR, iS, iT int32
	var n2, iU, n3, iV, n4, n5, a3, n6, iW, iX, n7, n8, bp, bq, iY, iZ int32
	var n9, i0, i1, dm, i2, oa, ck, i3, i4, dn, do, a4, i5, i6, i7, br int32
	var dp, i8, i9, ja, jb, jc, ob, az, aA, aB, aC, aD, aE, jd, je, jf int32
	var jg, cl, cm, cn, jh, ji, jj, jk, jl, jm, aI, aJ, aK, dq, bs, bt int32
	var ar, as, at, u, v, w, x, y, z, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, bP, bQ, a5, bR, bS, bT, bU, bV, bW, bX, jz int32
	var jA, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, N, O, P, Q, R int32
	var S, T, U, V, W, jB, jC, h, k, i, s, l, n, o, p, q int32
	var co, jD, jE, jF, oc, cp, cq, dB, cr, dC, cs, ct, cu, cv, cw, jG int32
	var bY, aL, bZ, aM, aN, aO, aP, aQ, jH, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, jS int32
	_, _, _ = l7, md, mi
	au = 0
	jT = m.G0
	b = jT - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	g = m.Env.PyList_New(m, au)
	a = m.M
	if g != 0 {
		goto bF
	}
	D = au
	E = 251
c:
	aI = D
	aJ = E
	aK = 0
g:
	dq = 0
	u = aI
	v = aJ
	w = aK
	x = dq
	y = dq
	z = dq
b:
	h = b
	k = u
	i = g
	s = v
	l = w
	n = x
	o = 0
	p = y
	q = z
a:
	co = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if co == 0 {
		goto z
	}
	jD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jD {
		goto z
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jE
	if jE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
z:
	jF = m.G1
	Fn7766(m, jF+14496, s, jF+1722)
	a = m.M
	if i != 0 {
		goto bG
	}
	bY = h
	aL = k
	bZ = 0
	aM = l
	aN = n
	aO = o
	aP = p
	aQ = q
o:
	if aL == 0 {
		goto A
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jH {
		goto A
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jI
	if jI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if aM == 0 {
		goto B
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jJ {
		goto B
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jK
	if jK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
B:
	if aP == 0 {
		goto C
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jL {
		goto C
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jM
	if jM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	if aQ == 0 {
		goto D
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto D
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
D:
	if aN == 0 {
		goto E
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jP {
		goto E
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jQ
	if jQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	if aO == 0 {
		goto F
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jR {
		goto F
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jS
	if jS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	m.G0 = bY + 64
	return bZ
W:
	if 1073741823 < dC {
		bY = cp
		aL = cq
		bZ = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		goto o
	}
	jG = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = jG
	if jG != 0 {
		bY = cp
		aL = cq
		bZ = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		goto o
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	bY = cp
	aL = cq
	bZ = cr
	aM = cs
	aN = ct
	aO = cu
	aP = cv
	aQ = cw
	goto o
d:
	jB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jB {
		h = N
		k = O
		i = P
		s = Q
		l = R
		n = T
		o = U
		p = V
		q = W
		goto a
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jC
	if jC != 0 {
		h = N
		k = O
		i = P
		s = Q
		l = R
		n = T
		o = U
		p = V
		q = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = N
	k = O
	i = P
	s = Q
	l = R
	n = T
	o = U
	p = V
	q = W
	goto a
X:
	if dw == 0 {
		h = dr
		k = ds
		i = dt
		s = du
		l = dv
		n = dx
		o = dy
		p = dz
		q = dA
		goto a
	}
	N = dr
	O = ds
	P = dt
	Q = du
	R = dv
	S = dw
	T = dx
	U = dy
	V = dz
	W = dA
	goto d
l:
	jz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jz {
		goto Y
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jA
	if jA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	dr = b
	ds = bV
	dt = g
	du = bQ
	dv = bS
	dw = bT
	dx = bU
	dy = bX
	dz = bR
	dA = bW
	goto X
Z:
	bP = 0
	bQ = jv
	a5 = jw
	bR = bP
	bS = jx
	bT = bP
	bU = bP
	bV = jy
	bW = bP
	bX = bP
	goto l
aa:
	jv = js
	jw = jt
	jx = 0
	jy = ju
	goto Z
ab:
	h = b
	k = G
	i = g
	s = jq
	l = ab
	n = B
	o = jr
	p = ac
	q = H
	goto a
ac:
	h = b
	k = jo
	i = g
	s = jp
	l = c
	n = B
	o = cN
	p = X
	q = H
	goto a
ad:
	jo = G
	jp = jn
	goto ac
ae:
	N = b
	O = d
	P = g
	Q = 280
	R = c
	S = aG
	T = B
	U = 0
	V = X
	W = H
	goto d
e:
	u = d
	v = ar
	w = c
	x = at
	y = as
	z = e
	goto b
j:
	h = b
	k = d
	i = g
	s = bs
	l = c
	n = C
	o = bt
	p = r
	q = e
	goto a
af:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eD + 1
bH:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	b6 = m.Env.PyObject_VectorcallMethod(m, kR, b+32, int32(-2147483647), cL)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
ag:
	if b6 != 0 {
		goto bI
	}
	aI = cK
	aJ = 264
	aK = cL
	goto g
bF:
	jU = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[198])))
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if dE == 0 {
		goto bJ
	}
	jW = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, l0, dD)
	a = m.M
	I = jW
bK:
	if I != 0 {
		goto bL
	}
	D = au
	E = 252
	goto c
bJ:
	jX = m.Env.PyObject_GetAttr(m, l0, dD)
	a = m.M
	I = jX
	goto bK
bL:
	jY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[199])))
	jZ = m.G5
	if aR == jZ {
		goto ah
	}
	dF = 1
	if I == aR {
		bx = dF
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j0 = m.G27
	if dG != j0 {
		goto bM
	}
	j1 = Fn7876(m, I, aR)
	a = m.M
	cD = j1
bN:
	dO = 0
	if dO <= cD {
		bx = cD
		goto m
	}
	js = 252
	jt = I
	ju = dO
	goto aa
m:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if bx == 0 {
		goto bO
	}
	ka = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[198])))
	if b1 == 0 {
		goto bP
	}
	kb = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, l0, dS)
	a = m.M
	ak = kb
bQ:
	aF = 253
	if ak == 0 {
		D = au
		E = aF
		goto c
	}
	kd = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[200])))
	ke = m.G5
	if cE == ke {
		goto bR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(dT)+84))
	kg = m.G10
	if dT == kg {
		goto aj
	}
	if kf&268435456 == 0 {
		goto aj
	}
bR:
	kh = m.Env.PyNumber_Remainder(m, cE, ak)
	a = m.M
	aS = kh
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aS == 0 {
		goto bT
	}
	if 1073741823 < b2 {
		goto ak
	}
	dU = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	kj = m.G38
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	by = Fn7762(m, kk, b+36, -2147483647)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dW {
		goto al
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dX
	if dX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
al:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dY
	if by == dY {
		D = dV
		E = aF
		goto c
	}
	a6 = 0
	Fn7797(m, by, a6, a6, a6)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dZ {
		D = a6
		E = aF
		goto c
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = d0
	if d0 != 0 {
		D = a6
		E = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	D = a6
	E = aF
	goto c
p:
	bx = base.B2i32(b0 < 1)
	goto m
G:
	if bw != 0 {
		goto bU
	}
	bx = 1
	goto m
bV:
	j7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bw = j7 - j8
	goto G
ah:
	j5 = m.Env.PyObject_RichCompare(m, I, aR, int32(1))
	a = m.M
	j6 = Fn7849(m, j5)
	a = m.M
	cD = j6
	goto bN
bM:
	j2 = m.G26
	if dG != j2 {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if bu != cx {
		goto bW
	}
	bv = int32(uint32(bu) >> 3)
bX:
	if bv == 0 {
		bx = dF
		goto m
	}
	if bv == 1 {
		goto bV
	}
	dM = bv<<2 + 8
	cz = bv
	cA = aR + dM
	cB = I + dM
bY:
	j3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = j3 - j4
	if uint32(cz) < 2 {
		bw = cC
		goto G
	}
	dN = -4
	if cC == 0 {
		cz = cz + -1
		cA = cA + dN
		cB = cB + dN
		goto bY
	}
	bw = cC
	goto G
bW:
	dH = 3
	cy = bu & dH
	dI = cx & dH
	if !(uint32(cy) <= uint32(dI)) {
		b0 = -1
		goto p
	}
	if !(uint32(dI) <= uint32(cy)) {
		b0 = 1
		goto p
	}
	dJ = 3
	dK = int32(uint32(bu) >> (uint(dJ) % 32))
	dL = (dK - int32(uint32(cx)>>(uint(dJ)%32))) * (1 - cy)
	if dL != 0 {
		b0 = dL
		goto p
	}
	bv = dK
	goto bX
bU:
	if bu&2 != 0 {
		goto bZ
	}
	dP = bw
b0:
	b0 = dP
	goto p
bZ:
	dP = 0 - bw
	goto b0
bT:
	if 1073741823 < b2 {
		D = au
		E = aF
		goto c
	}
	eC = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eC
	if eC != 0 {
		D = au
		E = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	D = au
	E = aF
	goto c
bO:
	kl = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[201])))
	if b1 == 0 {
		goto b1
	}
	km = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, l0, d1)
	a = m.M
	a7 = km
b2:
	if a7 != 0 {
		goto b3
	}
	D = au
	E = 254
	goto c
bP:
	kc = m.Env.PyObject_GetAttr(m, l0, dS)
	a = m.M
	ak = kc
	goto bQ
aj:
	ki = m.Env.PyUnicode_Format(m, cE, ak)
	a = m.M
	aS = ki
	goto bS
b1:
	kn = m.Env.PyObject_GetAttr(m, l0, d1)
	a = m.M
	a7 = kn
	goto b2
b3:
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d2 {
		goto am
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d3
	if d3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
am:
	ko = m.G5
	if a7 == ko {
		cK = 0
		goto af
	}
	kp = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[201])))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if d5 == 0 {
		goto b4
	}
	kr = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, l0, d4)
	a = m.M
	aT = kr
b5:
	if aT != 0 {
		goto b6
	}
	D = 0
	E = 255
	goto c
b4:
	ks = m.Env.PyObject_GetAttr(m, l0, d4)
	a = m.M
	aT = ks
	goto b5
b6:
	d6 = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[202])))
	d7 = Fn7859(m, aT, ku)
	a = m.M
	if !(d6 <= d7) {
		js = 255
		jt = aT
		ju = d6
		goto aa
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if d7 == 0 {
		goto b7
	}
	kw = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[203])))
	if b3 == 0 {
		goto b8
	}
	kx = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, l0, ea)
	a = m.M
	cF = kx
b9:
	if cF != 0 {
		J = cF
		goto ao
	}
	D = 0
	E = 256
	goto c
ao:
	cH = 259
	ec = 0
	ed = m.Env.PyObject_Size(m, J)
	a = m.M
	if ed == -1 {
		aI = J
		aJ = cH
		aK = ec
		goto g
	}
	kC = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[204])))
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if ef == 0 {
		goto ca
	}
	kE = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, l0, ee)
	a = m.M
	aa = kE
cb:
	if aa == 0 {
		aI = J
		aJ = cH
		aK = ec
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg + 1
cc:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eh
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	a8 = m.Env.PyObject_VectorcallMethod(m, kH, b+32, int32(-2147483647), eh)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ei < 1073741824 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
H:
	if a8 == 0 {
		D = J
		E = cH
		goto c
	}
	em = m.Env.PyObject_Size(m, a8)
	a = m.M
	if em != -1 {
		goto ce
	}
	es = 259
	et = a8
cf:
	jv = es
	jw = et
	jx = 0
	jy = J
	goto Z
b7:
	kz = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[206])))
	if b3 == 0 {
		goto cg
	}
	kA = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, l0, eb)
	a = m.M
	cG = kA
ch:
	if cG != 0 {
		J = cG
		goto ao
	}
	D = 0
	E = 258
	goto c
b8:
	ky = m.Env.PyObject_GetAttr(m, l0, ea)
	a = m.M
	cF = ky
	goto b9
cg:
	kB = m.Env.PyObject_GetAttr(m, l0, eb)
	a = m.M
	cG = kB
	goto ch
ca:
	kF = m.Env.PyObject_GetAttr(m, l0, ee)
	a = m.M
	aa = kF
	goto cb
cd:
	cI = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI == 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ek = cI
cj:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto H
ci:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto H
	}
	ek = ej
	goto cj
ck:
	eu = 0
	ev = Fn7862(m, aU, aV)
	a = m.M
	if eu <= ev {
		goto cl
	}
	b4 = 0
	bQ = er
	a5 = aU
	bR = b4
	bS = eu
	bT = aV
	bU = b4
	bV = J
	bW = b4
	bX = b4
	goto l
ce:
	en = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < en {
		goto ap
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo
	if eo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ap:
	aU = m.Env.PyLong_FromSsize_t(m, em+ed)
	a = m.M
	if aU == 0 {
		D = J
		E = 259
		goto c
	}
	kI = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[198])))
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eq == 0 {
		goto cm
	}
	kK = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, l0, ep)
	a = m.M
	aV = kK
cn:
	er = 259
	if aV != 0 {
		goto ck
	}
	es = er
	et = aU
	goto cf
cm:
	kL = m.Env.PyObject_GetAttr(m, l0, ep)
	a = m.M
	aV = kL
	goto cn
cl:
	ew = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ew {
		goto aq
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ex
	if ex != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	ey = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ey {
		goto ar
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ez
	if ez != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ar:
	if ev == 0 {
		cK = J
		goto af
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	b5 = 260
	kO = m.G38
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	bz = Fn7762(m, kP, b+36, -2147483647)
	a = m.M
	if bz == cJ {
		aI = J
		aJ = b5
		aK = cJ
		goto g
	}
	a9 = 0
	Fn7797(m, bz, a9, a9, a9)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eA {
		aI = J
		aJ = b5
		aK = a9
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eB
	if eB != 0 {
		aI = J
		aJ = b5
		aK = a9
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aI = J
	aJ = b5
	aK = a9
	goto g
bI:
	eG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eG {
		goto as
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eH
	if eH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
as:
	kS = m.G5
	kT = m.G12
	kU = m.G11
	bA = base.B2i32(l1 == kU)
	b7 = bA | (base.B2i32(l1 == kT) | base.B2i32(l1 == kS))
	cM = b + 36
	b8 = 0
	ab = b8
	G = cK
	B = b8
	H = b8
	ac = b8
n:
	if b7 != 0 {
		eK = bA
		goto at
	}
	eI = 0
	eJ = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if eI <= eJ {
		eK = eJ
		goto at
	}
	jq = 266
	jr = eI
	goto ab
at:
	cN = 0
	if eK != 0 {
		goto co
	}
	az = G
	aA = ab
	aB = B
	aC = cN
	aD = ac
	aE = H
h:
	jd = *(*int32)(unsafe.Add(a, uint32(g)))
	if jd <= 1073741823 {
		goto cp
	}
	bY = b
	aL = az
	bZ = g
	aM = aA
	aN = aB
	aO = aC
	aP = aD
	aQ = aE
	goto o
au:
	jl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jl {
		ab = c
		G = d
		B = f
		H = e
		ac = t
		goto n
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jm
	if jm != 0 {
		ab = c
		G = d
		B = f
		H = e
		ac = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ab = c
	G = d
	B = f
	H = e
	ac = t
	goto n
av:
	bQ = jh
	a5 = ji
	bR = jk
	bS = c
	bT = 0
	bU = f
	bV = d
	bW = e
	bX = jj
	goto l
q:
	jh = cl
	ji = cm
	jj = 0
	jk = cn
	goto av
aw:
	cl = 323
	cm = jg
	cn = j
	goto q
ax:
	cl = 327
	cm = jf
	cn = j
	goto q
co:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		jq = 270
		jr = cN
		goto ab
	}
	if ab == 0 {
		goto I
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto I
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eM
	if eM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	kV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[199])))
	eN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eN {
		X = cO
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eN + 1
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[199])))
	X = kX
cq:
	if ac == 0 {
		goto J
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eO {
		goto J
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eP
	if eP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	kZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kZ == 0 {
		goto cr
	}
	k0 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[203])))
	if b9 == 0 {
		goto cs
	}
	k1 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, eQ)
	a = m.M
	ba = k1
ct:
	if ba != 0 {
		goto cu
	}
	jn = 275
	goto ad
i:
	k6 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[198])))
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if eY == 0 {
		goto cv
	}
	k8 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, l0, eX)
	a = m.M
	aG = k8
cw:
	if aG != 0 {
		goto cx
	}
	jo = d
	jp = 280
	goto ac
ay:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = eW
	goto i
cr:
	k3 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[206])))
	if b9 == 0 {
		goto cy
	}
	k4 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, eT)
	a = m.M
	bb = k4
cz:
	if bb != 0 {
		goto cA
	}
	jn = 277
	goto ad
cs:
	k2 = m.Env.PyObject_GetAttr(m, l0, eQ)
	a = m.M
	ba = k2
	goto ct
cu:
	if G == 0 {
		d = ba
		goto i
	}
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eR {
		d = ba
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eS
	if eS == 0 {
		eW = ba
		goto ay
	}
	d = ba
	goto i
cy:
	k5 = m.Env.PyObject_GetAttr(m, l0, eT)
	a = m.M
	bb = k5
	goto cz
cA:
	if G == 0 {
		d = bb
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eU {
		d = bb
		goto i
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eV
	if eV != 0 {
		d = bb
		goto i
	}
	eW = bb
	goto ay
cv:
	k9 = m.Env.PyObject_GetAttr(m, l0, eX)
	a = m.M
	aG = k9
	goto cw
cx:
	eZ = m.Env.PyObject_Size(m, d)
	a = m.M
	if eZ == -1 {
		goto ae
	}
	bc = m.Env.PyLong_FromSsize_t(m, eZ)
	a = m.M
	if bc == 0 {
		goto ae
	}
	e0 = 0
	e = Fn7877(m, aG, bc, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e == 0 {
		bQ = 280
		a5 = bc
		bR = X
		bS = c
		bT = aG
		bU = B
		bV = d
		bW = H
		bX = e0
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	e3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e3 {
		goto aA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e4
	if e4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aA:
	if H == 0 {
		goto K
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e5 {
		goto K
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e6
	if e6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	la = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[208])))
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if e8 == 0 {
		goto cB
	}
	lc = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, l0, e7)
	a = m.M
	ad = lc
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bd = 284
	if ad == 0 {
		ar = bd
		as = X
		at = B
		goto e
	}
	le = m.G11
	if ad == le {
		goto aB
	}
	lf = m.G12
	if ad == lf {
		goto aB
	}
	lg = m.G5
	if ad != lg {
		goto cD
	}
aB:
	lh = m.G11
	fb = base.B2i32(ad == lh)
cE:
	fc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fe
	if fb == fe {
		goto r
	}
	al = Fn7853(m, l1, -1, 1)
	a = m.M
	if al == 0 {
		ar = bd
		as = X
		at = B
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ff {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ff + 1
cF:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fg
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	ae = m.Env.PyObject_VectorcallMethod(m, lj, b+32, int32(-2147483647), fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	fh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fh {
		goto L
	}
	cP = fh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		fj = cP
		goto cG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fi {
		goto L
	}
	fj = fi
cG:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	if ae == 0 {
		ar = bd
		as = X
		at = B
		goto e
	}
	lk = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[210])))
	ll = m.G5
	if bB != ll {
		goto cH
	}
	lm = m.G5
	if ae != lm {
		goto s
	}
	bC = 1
t:
	fo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fo {
		goto aD
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fp
	if fp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fq
	if bC == fq {
		goto r
	}
	lw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if lw == 0 {
		goto r
	}
	fr = 0
	lx = Fn7878(m, l1)
	a = m.M
	if fr <= lx {
		goto r
	}
	h = b
	k = d
	i = g
	s = 285
	l = c
	n = B
	o = fr
	p = X
	q = e
	goto a
cB:
	ld = m.Env.PyObject_GetAttr(m, l0, e7)
	a = m.M
	ad = ld
	goto cC
cD:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto cE
	}
	h = b
	k = d
	i = g
	s = bd
	l = c
	n = B
	o = e9
	p = X
	q = e
	goto a
r:
	r = X
	af = B
cI:
	if b7 != 0 {
		fu = bA
		goto aE
	}
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if fs <= ft {
		fu = ft
		goto aE
	}
	h = b
	k = d
	i = g
	s = 287
	l = c
	n = af
	o = fs
	p = r
	q = e
	goto a
cJ:
	lv = m.Env.PyUnicode_Equal(m, ae, bB)
	a = m.M
	bC = base.B2i32(lv != 0)
	goto t
s:
	av = m.Env.PyObject_RichCompare(m, ae, bB, int32(2))
	a = m.M
	if av == 0 {
		ar = bd
		as = X
		at = B
		goto e
	}
	lq = m.G11
	if av == lq {
		goto aF
	}
	lr = m.G12
	if av == lr {
		goto aF
	}
	ls = m.G5
	if av != ls {
		goto cK
	}
aF:
	lt = m.G11
	cR = base.B2i32(av == lt)
cL:
	fl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fl {
		goto aG
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fm
	if fm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aG:
	fn = 0
	if fn <= cR {
		bC = cR
		goto t
	}
	h = b
	k = d
	i = g
	s = bd
	l = c
	n = B
	o = fn
	p = X
	q = e
	goto a
cH:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ln = m.G27
	if cQ == ln {
		goto s
	}
	lo = m.G26
	if cQ != lo {
		goto cM
	}
	if ae != bB {
		goto s
	}
	bC = 1
	goto t
cM:
	lp = m.G10
	if cQ != lp {
		goto s
	}
	if ae != bB {
		goto cJ
	}
	bC = 1
	goto t
cK:
	lu = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	cR = lu
	goto cL
cN:
	if f5 != 0 {
		goto cO
	}
	A = r
u:
	mq = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[208])))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if gw == 0 {
		goto cP
	}
	ms = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, l0, gv)
	a = m.M
	ah = ms
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bH = 306
	if ah == 0 {
		u = d
		v = bH
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	mu = m.G11
	if ah == mu {
		goto aH
	}
	mv = m.G12
	if ah == mv {
		goto aH
	}
	mw = m.G5
	if ah != mw {
		goto cR
	}
aH:
	mx = m.G11
	gz = base.B2i32(ah == mx)
cS:
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gA {
		goto aI
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gB
	if gB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aI:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gC
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gz == gC {
		c4 = cU
		t = A
		goto M
	}
	if cU == 0 {
		ab = c
		G = d
		B = f
		H = e
		ac = A
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(my+cU<<2+-4)))
	cf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cf {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cf + 1
	if cf == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cf + 2
aJ:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gD
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	ai = m.Env.PyObject_VectorcallMethod(m, mA, b+32, int32(-2147483647), gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	gE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gE {
		goto N
	}
	cV = gE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cV
	if cV != 0 {
		gG = cV
		goto cT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gF {
		goto N
	}
	gG = gF
cT:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gH
	if gH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	if ai == 0 {
		u = d
		v = bH
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	mB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[210])))
	mC = m.G5
	if bI != mC {
		goto cU
	}
	mD = m.G5
	if ai != mD {
		goto v
	}
	bJ = 1
w:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto aK
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aK:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gN
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ == gN {
		c4 = cY
		t = A
		goto M
	}
	if cY == 0 {
		goto cV
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(mN+cY<<2+-4)))
	gO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gO {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gO + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	bK = cg
cX:
	c0 = 307
	gP = m.Env.PyObject_Size(m, bK)
	a = m.M
	if gP == -1 {
		u = d
		v = c0
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gQ {
		goto aL
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gR
	if gR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aL:
	c1 = m.Env.PyLong_FromSsize_t(m, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	if c1 == 0 {
		u = d
		v = c0
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	c2 = Fn7877(m, A, c1, 1)
	a = m.M
	if c2 == 0 {
		u = d
		v = c0
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gS = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gS {
		goto aM
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = gT
	if gT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gU {
		goto aN
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gV
	if gV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	gW = 0
	mO = Fn7878(m, c)
	a = m.M
	if gW <= mO {
		goto cY
	}
	h = b
	k = d
	i = g
	s = 308
	l = c
	n = f
	o = gW
	p = c2
	q = e
	goto a
aE:
	if fu == 0 {
		f = af
		goto aO
	}
	be = Fn7853(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	ca = 288
	if be == 0 {
		ar = ca
		as = r
		at = af
		goto e
	}
	fv = m.Env.PyObject_Size(m, be)
	a = m.M
	if fv == -1 {
		ar = ca
		as = r
		at = af
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aP:
	cb = m.Env.PyLong_FromSsize_t(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	if cb == 0 {
		ar = ca
		as = r
		at = af
		goto e
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	lz = m.G26
	if ly == lz {
		C = cb
		goto aQ
	}
	fy = 0
	lA = Fn7879(m, b+60)
	a = m.M
	if fy <= lA {
		goto cZ
	}
	h = b
	k = d
	i = g
	s = ca
	l = c
	n = af
	o = fy
	p = r
	q = e
	goto a
aR:
	goto cN
c0:
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lD = m.G20
	if lC != lD {
		goto c1
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fH <= lE>>1 {
		goto c2
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fI
	lF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+fI<<2)))
	ag = lG
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	fJ = 292
	if ag == 0 {
		bs = fJ
		bt = bD
		goto j
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fK <= cc {
		goto aT
	}
	if cc <= fK>>1 {
		goto aT
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fL {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fL + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cc + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lJ+cc<<2))) = ag
c4:
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto aU
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	lL = m.G5
	if r == lL {
		goto c5
	}
	lM = m.G5
	if C == lM {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(fO) {
		goto c6
	}
	lN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fP = lN * (1 - fO&3)
	if fP != 0 {
		goto c7
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fQ {
		Y = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fQ + 1
	Y = C
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	if Y != 0 {
		goto c8
	}
	bs = 293
	bt = bD
	goto j
aO:
	if b7 != 0 {
		f5 = bA
		goto aR
	}
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if fF <= fG {
		f5 = fG
		goto aR
	}
	h = b
	k = d
	i = g
	s = 301
	l = c
	n = f
	o = fF
	p = r
	q = e
	goto a
aQ:
	if af == 0 {
		goto P
	}
	fz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fz {
		goto P
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fA
	if fA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	bf = Fn7880(m, r, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	fB = 291
	if bf == cS {
		bs = fB
		bt = cS
		goto j
	}
	bD = 0
	fC = Fn7881(m, bf, e)
	a = m.M
	if fC < bD {
		bs = fB
		bt = bD
		goto j
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fD {
		goto aV
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fE
	if fE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if fC != 0 {
		goto c0
	}
	f = C
	goto aO
cZ:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = lB
	goto aQ
c1:
	lI = Fn7861(m, l1)
	a = m.M
	ag = lI
	goto aS
c2:
	lH = Fn7860(m, l1)
	a = m.M
	ag = lH
	goto aS
aT:
	lK = m.Env.PyList_Append(m, c, ag)
	a = m.M
	if lK == -1 {
		bs = fJ
		bt = bD
		goto j
	}
	goto c4
c5:
	l8 = m.G5
	l9 = m.Env.PyNumber_InPlaceAdd(m, l8, C)
	a = m.M
	Y = l9
	goto f
O:
	lT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(lT)+48))
	if fX == 0 {
		goto x
	}
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if fY == 0 {
		goto x
	}
	lU = m.G43
	fZ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	if lU != fZ {
		Y = fZ
		goto f
	}
	lV = m.G43
	f0 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < f0 {
		goto x
	}
	lW = m.G43
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = f1
	if f1 != 0 {
		goto x
	}
	lX = m.G43
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 15659
	lY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+12))
	l2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lZ
	l4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	l5 = m.G13
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, l4+89279, b+16)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f2
	bs = 293
	bt = f2
	goto j
aW:
	lR = m.G26
	fV = *(*int32)(unsafe.Add(a, uint32(lR)+48))
	if fV == 0 {
		goto O
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if fW == 0 {
		goto O
	}
	lS = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	Y = lS
	goto f
c6:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if lQ&1 == 0 {
		goto aW
	}
	fU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fU {
		Y = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fU + 1
	Y = r
	goto f
c7:
	fR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 15 < uint32(fR) {
		goto aW
	}
	lO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fS = lO * (1 - fR&3)
	if fS != 0 {
		goto c9
	}
	fT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fT {
		Y = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fT + 1
	Y = r
	goto f
c9:
	lP = m.Env.PyLong_FromSsize_t(m, fS+fP)
	a = m.M
	Y = lP
	goto f
c8:
	f3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f3 {
		goto aX
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f4
	if f4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	r = Y
	af = C
	goto cI
cO:
	bg = Fn7853(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	cd = 301
	if bg == 0 {
		ar = cd
		as = r
		at = f
		goto e
	}
	f6 = m.Env.PyObject_Size(m, bg)
	a = m.M
	if f6 == -1 {
		ar = cd
		as = r
		at = f
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f7 {
		goto aY
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8
	if f8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aY:
	bh = m.Env.PyLong_FromSsize_t(m, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	if bh == 0 {
		ar = cd
		as = r
		at = f
		goto e
	}
	aW = 0
	f9 = Fn7862(m, bh, e)
	a = m.M
	if !(aW <= f9) {
		h = b
		k = d
		i = g
		s = cd
		l = c
		n = f
		o = aW
		p = r
		q = e
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ga {
		goto aZ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gb
	if gb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aZ:
	if f9 == 0 {
		A = r
		goto u
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gc {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gc + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	bE = m.Env.PyObject_VectorcallMethod(m, mb, b+32, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	gd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gd {
		goto a0
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ge
	if ge != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a0:
	if bE == 0 {
		h = b
		k = d
		i = g
		s = 302
		l = c
		n = f
		o = aW
		p = r
		q = e
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		goto a1
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gg
	if gg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gh = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[212])))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[213])))
	md = m.Env.PyObject_GetOptionalAttr(m, mc, gi, b+32)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bF != 0 {
		goto db
	}
	gj = 303
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto dc
	}
	h = b
	k = d
	i = g
	s = gj
	l = c
	n = f
	o = aW
	p = r
	q = e
	goto a
db:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gk = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[214])))
	cT = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[215])))
	if cT != mj {
		goto dd
	}
	gl = 24
de:
	gm = *(*int32)(unsafe.Add(a, uint32(ce+gl)))
	if gm == 0 {
		goto a2
	}
	mm = m.T0[gm].(func(*base.Module, int32, int32, int32, int32) int32)(m, ce, cM, -2147483646, 0)
	a = m.M
	bi = mm
df:
	gn = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gn {
		goto a3
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gp
	if gp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a3:
	gq = 303
	if bi != 0 {
		goto dg
	}
	h = b
	k = d
	i = g
	s = gq
	l = c
	n = f
	o = aW
	p = r
	q = e
	goto a
dc:
	*(*int32)(unsafe.Add(a, uint32(b))) = gi
	mf = m.G1
	mg = m.G19
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, mf+57295, b)
	a = m.M
	h = b
	k = d
	i = g
	s = gj
	l = c
	n = f
	o = aW
	p = r
	q = e
	goto a
a2:
	mn = m.Env.PyObject_VectorcallDict(m, ce, cM, int32(-2147483646), int32(0))
	a = m.M
	bi = mn
	goto df
dd:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+85)))
	if mk&8 == 0 {
		goto a2
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cT)+28))
	gl = ml
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	bG = Fn7762(m, mp, cM, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gr {
		goto a4
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gs
	if gs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a4:
	if bG == 0 {
		h = b
		k = d
		i = g
		s = gq
		l = c
		n = f
		o = aW
		p = r
		q = e
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gt {
		A = bG
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		A = bG
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = bG
	goto u
cP:
	mt = m.Env.PyObject_GetAttr(m, l0, gv)
	a = m.M
	ah = mt
	goto cQ
cR:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if gy < gx {
		h = b
		k = d
		i = g
		s = bH
		l = c
		n = f
		o = gx
		p = A
		q = e
		goto a
	}
	gz = gy
	goto cS
M:
	if c4 == 0 {
		ab = c
		G = d
		B = f
		H = e
		ac = t
		goto n
	}
	mQ = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[201])))
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if gY == 0 {
		goto dh
	}
	mS = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, l0, gX)
	a = m.M
	bj = mS
di:
	if bj != 0 {
		goto dj
	}
	u = d
	v = 311
	w = c
	x = f
	y = t
	z = e
	goto b
dk:
	mM = m.Env.PyUnicode_Equal(m, ai, bI)
	a = m.M
	bJ = base.B2i32(mM != 0)
	goto w
v:
	aw = m.Env.PyObject_RichCompare(m, ai, bI, int32(2))
	a = m.M
	if aw == 0 {
		u = d
		v = bH
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	mH = m.G11
	if aw == mH {
		goto a5
	}
	mI = m.G12
	if aw == mI {
		goto a5
	}
	mJ = m.G5
	if aw != mJ {
		goto dl
	}
a5:
	mK = m.G11
	cX = base.B2i32(aw == mK)
dm:
	gI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gI {
		goto a6
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gJ
	if gJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	gK = 0
	if gK <= cX {
		bJ = cX
		goto w
	}
	h = b
	k = d
	i = g
	s = bH
	l = c
	n = f
	o = gK
	p = A
	q = e
	goto a
cU:
	cW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mE = m.G27
	if cW == mE {
		goto v
	}
	mF = m.G26
	if cW != mF {
		goto dn
	}
	if ai != bI {
		goto v
	}
	bJ = 1
	goto w
dn:
	mG = m.G10
	if cW != mG {
		goto v
	}
	if ai != bI {
		goto dk
	}
	bJ = 1
	goto w
dl:
	mL = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	cX = mL
	goto dm
cV:
	cZ = Fn7856(m, c, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ
	if cZ != 0 {
		bK = cZ
		goto cX
	}
	u = d
	v = 307
	w = c
	x = f
	y = A
	z = e
	goto b
cY:
	mP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = mP
	t = c2
	goto M
dh:
	mT = m.Env.PyObject_GetAttr(m, l0, gX)
	a = m.M
	bj = mT
	goto di
dj:
	gZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gZ {
		goto a7
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g0
	if g0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a7:
	mU = m.G5
	if bj == mU {
		goto Q
	}
	g1 = 312
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g2 == -1 {
		u = d
		v = g1
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	K = m.Env.PyLong_FromSsize_t(m, g2+1)
	a = m.M
	if K == 0 {
		u = d
		v = g1
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	mV = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[201])))
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if g4 == 0 {
		goto do
	}
	mX = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, l0, g3)
	a = m.M
	L = mX
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L != 0 {
		goto dq
	}
	N = b
	O = d
	P = g
	Q = 312
	R = c
	S = K
	T = f
	U = 0
	V = t
	W = e
	goto d
y:
	j = t
dr:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hO == 0 {
		goto ds
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ns+hO<<2+-4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci + 1
	if ci == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci + 2
a8:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hP
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = m.Env.PyObject_VectorcallMethod(m, nu, b+32, int32(-2147483647), hP)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hQ < 1073741824 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
R:
	dj = 0
	if aq != 0 {
		goto du
	}
	h = b
	k = d
	i = g
	s = 322
	l = c
	n = f
	o = dj
	p = j
	q = e
	goto a
Q:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[210])))
	dg = m.Env.PyUnicode_Join(m, np, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dg
	hJ = 319
	if dg == 0 {
		u = d
		v = hJ
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	ax = m.Env.PyNumber_Add(m, d, dg)
	a = m.M
	if ax == 0 {
		u = d
		v = hJ
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hK {
		goto a9
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = hL
	if hL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hM <= ch {
		goto ba
	}
	if ch <= hM>>1 {
		goto ba
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hN {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hN + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ch + 1
	nq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(nq+ch<<2))) = ax
	goto au
do:
	mY = m.Env.PyObject_GetAttr(m, l0, g3)
	a = m.M
	L = mY
	goto dp
dq:
	mZ = m.G5
	if K == mZ {
		goto bb
	}
	c5 = 0
	if K == L {
		aX = c5
		goto k
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m0 = m.G26
	if g5 != m0 {
		goto dw
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bL != c6 {
		goto dx
	}
	bM = int32(uint32(bL) >> 3)
dy:
	if bM == 0 {
		aX = c5
		goto k
	}
	if bM == 1 {
		goto dz
	}
	hb = bM << 2
	hc = 8
	c8 = L + hb + hc
	c9 = bM
	da = K + hb + hc
dA:
	m1 = *(*int32)(unsafe.Add(a, uint32(da)))
	m2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	db = m1 - m2
	if uint32(c9) < 2 {
		bN = db
		goto bc
	}
	hd = -4
	if db == 0 {
		c8 = c8 + hd
		c9 = c9 + -1
		da = da + hd
		goto dA
	}
	bN = db
bc:
	if bN == 0 {
		aX = c5
		goto k
	}
	if bL&2 != 0 {
		goto dB
	}
	hf = bN
dC:
	hg = hf
dD:
	aX = int32(uint32(hg) >> 31)
k:
	hh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hh {
		goto bd
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hi
	if hi != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bd:
	hj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hj {
		goto be
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hk
	if hk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if aX != 0 {
		goto Q
	}
	if b7 != 0 {
		hn = bA
		goto bf
	}
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if hl <= hm {
		hn = hm
		goto bf
	}
	h = b
	k = d
	i = g
	s = 313
	l = c
	n = f
	o = hl
	p = t
	q = e
	goto a
dz:
	m7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bN = m7 - m8
	goto bc
bg:
	he = 0
	if dc < he {
		dr = b
		ds = d
		dt = g
		du = 312
		dv = c
		dw = K
		dx = f
		dy = he
		dz = t
		dA = e
		goto X
	}
	aX = dc
	goto k
bb:
	m5 = m.Env.PyObject_RichCompare(m, K, L, int32(0))
	a = m.M
	m6 = Fn7849(m, m5)
	a = m.M
	dc = m6
	goto bg
dw:
	m3 = m.G27
	if g5 != m3 {
		goto bb
	}
	m4 = Fn7882(m, K, L)
	a = m.M
	dc = m4
	goto bg
dx:
	g6 = 3
	c7 = bL & g6
	g7 = c6 & g6
	if !(uint32(c7) <= uint32(g7)) {
		aX = 1
		goto k
	}
	if !(uint32(g7) <= uint32(c7)) {
		aX = 0
		goto k
	}
	g8 = 3
	g9 = int32(uint32(bL) >> (uint(g8) % 32))
	ha = (g9 - int32(uint32(c6)>>(uint(g8)%32))) * (1 - c7)
	if ha != 0 {
		hg = ha
		goto dD
	}
	bM = g9
	goto dy
dB:
	hf = 0 - bN
	goto dC
bf:
	if hn == 0 {
		goto bh
	}
	m9 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[208])))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hp == 0 {
		goto dE
	}
	nb = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, l0, ho)
	a = m.M
	aj = nb
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	hq = 314
	dd = 0
	if aj == dd {
		h = b
		k = d
		i = g
		s = hq
		l = c
		n = f
		o = dd
		p = t
		q = e
		goto a
	}
	nd = m.G11
	if aj == nd {
		goto bi
	}
	ne = m.G12
	if aj == ne {
		goto bi
	}
	nf = m.G5
	if aj != nf {
		goto dG
	}
bi:
	ng = m.G11
	hs = base.B2i32(aj == ng)
dH:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ht {
		goto bj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hu
	if hu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bj:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hv
	if hs == hv {
		goto y
	}
	nh = m.Env.PyObject_Size(m, l1)
	a = m.M
	switch nh + 1 {
	case 0:
		h = b
		k = d
		i = g
		s = 315
		l = c
		n = f
		o = dd
		p = t
		q = e
		goto a
	default:
		goto y
	case 2:
		goto dI
	}
bh:
	hH = 0
	hI = Fn7881(m, t, e)
	a = m.M
	if hH <= hI {
		goto dJ
	}
	h = b
	k = d
	i = g
	s = 316
	l = c
	n = f
	o = hH
	p = t
	q = e
	goto a
dE:
	nc = m.Env.PyObject_GetAttr(m, l0, ho)
	a = m.M
	aj = nc
	goto dF
dG:
	hr = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if hr < 0 {
		u = d
		v = hq
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	hs = hr
	goto dH
dI:
	de = 316
	bO = 0
	an = Fn7853(m, l1, bO, bO)
	a = m.M
	if an == bO {
		h = b
		k = d
		i = g
		s = de
		l = c
		n = f
		o = bO
		p = t
		q = e
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hw {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = hw + 1
dK:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hx
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = m.Env.PyObject_VectorcallMethod(m, nj, b+32, int32(-2147483647), hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	hy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hy {
		goto S
	}
	df = hy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = df
	if df != 0 {
		hA = df
		goto dL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hz {
		goto S
	}
	hA = hz
dL:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hB
	if hB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	if ao == 0 {
		h = b
		k = d
		i = g
		s = de
		l = c
		n = f
		o = bO
		p = t
		q = e
		goto a
	}
	nk = m.G11
	if ao == nk {
		goto bk
	}
	nl = m.G12
	if ao == nl {
		goto bk
	}
	nm = m.G5
	if ao != nm {
		goto dM
	}
bk:
	nn = m.G11
	hE = base.B2i32(ao == nn)
dN:
	hF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hF {
		goto bl
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hG
	if hG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if hE != 0 {
		goto y
	}
	goto bh
dM:
	hC = 0
	hD = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if hD < hC {
		h = b
		k = d
		i = g
		s = de
		l = c
		n = f
		o = hC
		p = t
		q = e
		goto a
	}
	hE = hD
	goto dN
dJ:
	if hI == 0 {
		goto y
	}
	goto Q
ba:
	nr = m.Env.PyList_Append(m, g, ax)
	a = m.M
	if nr != -1 {
		goto au
	}
	cl = 319
	cm = ax
	cn = t
	goto q
dO:
	h = b
	k = d
	i = g
	s = 328
	l = c
	n = f
	o = jc
	p = dp
	q = e
	goto a
T:
	i5 = m.Env.PyObject_Size(m, a4)
	a = m.M
	if i5 == -1 {
		jf = a4
		goto ax
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i6 {
		goto bm
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i7
	if i7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bm:
	br = m.Env.PyLong_FromSsize_t(m, i5)
	a = m.M
	if br != 0 {
		goto dP
	}
	u = d
	v = 327
	w = c
	x = f
	y = j
	z = e
	goto b
U:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	az = d
	aA = c
	aB = f
	aC = do
	aD = j
	aE = e
	goto h
bn:
	iI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iI {
		goto bo
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iJ
	if iJ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bo:
	if iH == 0 {
		goto bp
	}
	nY = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[204])))
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(nZ)+72))
	if iL == 0 {
		goto dQ
	}
	n0 = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, l0, iK)
	a = m.M
	a2 = n0
dR:
	if a2 != 0 {
		goto dS
	}
	h = b
	k = d
	i = g
	s = 323
	l = c
	n = f
	o = dj
	p = j
	q = e
	goto a
ds:
	nz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nz != 0 {
		goto dT
	}
	aH = 0
dU:
	nR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[204])))
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if iy == 0 {
		goto dV
	}
	nT = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, l0, ix)
	a = m.M
	ay = nT
dW:
	iz = 336
	if ay == 0 {
		h = b
		k = d
		i = g
		s = iz
		l = c
		n = f
		o = aH
		p = j
		q = e
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iA {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = iA + 1
dX:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[205])))
	bl = m.Env.PyObject_VectorcallMethod(m, nW, b+32, int32(-2147483647), dl)
	a = m.M
	Fn7749(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dl
	iB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iB {
		goto bq
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iC
	if iC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bq:
	if bl == 0 {
		h = b
		k = d
		i = g
		s = iz
		l = c
		n = f
		o = aH
		p = j
		q = e
		goto a
	}
	bm = Fn7884(m, d, bl)
	a = m.M
	if bm != 0 {
		goto dY
	}
	N = b
	O = d
	P = g
	Q = 336
	R = c
	S = bl
	T = f
	U = aH
	V = j
	W = e
	goto d
dt:
	di = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = di
	if di == 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hS = di
d0:
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hT
	if hT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto R
dZ:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hR {
		goto R
	}
	hS = hR
	goto d0
du:
	nv = m.G11
	if aq == nv {
		goto br
	}
	nw = m.G12
	if aq == nw {
		goto br
	}
	nx = m.G5
	if aq != nx {
		goto d1
	}
br:
	ny = m.G11
	iH = base.B2i32(aq == ny)
	goto bn
d1:
	hU = 0
	hV = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if hU <= hV {
		iH = hV
		goto bn
	}
	jh = 322
	ji = aq
	jj = hU
	jk = j
	goto av
dT:
	hW = -1
	hX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hY = hX + hW
	if uint32(hX) <= uint32(hY) {
		goto d2
	}
	nA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(nA+hY<<2)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hZ {
		h0 = cj
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hZ + 1
	Z = cj
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	h1 = 331
	if Z == 0 {
		u = d
		v = h1
		w = c
		x = f
		y = j
		z = e
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h2 + 1
d4:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h3
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	F = m.Env.PyObject_VectorcallMethod(m, nD, b+32, int32(-2147483647), h3)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h4 {
		goto V
	}
	dk = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	if dk != 0 {
		h6 = dk
		goto d5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h5 {
		goto V
	}
	h6 = h5
d5:
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h7
	if h7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h8
	if F == h8 {
		u = d
		v = h1
		w = c
		x = f
		y = j
		z = e
		goto b
	}
	h9 = 332
	ia = m.Env.PyObject_Size(m, F)
	a = m.M
	if ia == -1 {
		h = b
		k = d
		i = g
		s = h9
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	nE = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[204])))
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if ic == 0 {
		goto d6
	}
	nG = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l0, ib)
	a = m.M
	aY = nG
d7:
	if aY == 0 {
		h = b
		k = d
		i = g
		s = h9
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	id = m.Env.PyObject_Size(m, aY)
	a = m.M
	if id != -1 {
		goto d8
	}
	N = b
	O = d
	P = g
	Q = 332
	R = c
	S = aY
	T = f
	U = F
	V = j
	W = e
	goto d
bs:
	Z = h0
	goto d3
d2:
	nB = Fn7856(m, g, hW)
	a = m.M
	h0 = nB
	goto bs
d6:
	nH = m.Env.PyObject_GetAttr(m, l0, ib)
	a = m.M
	aY = nH
	goto d7
d8:
	ie = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ie {
		goto bt
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ig
	if ig != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bt:
	aZ = m.Env.PyLong_FromSsize_t(m, id+ia)
	a = m.M
	if aZ == 0 {
		h = b
		k = d
		i = g
		s = 332
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	nI = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[198])))
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if ii == 0 {
		goto d9
	}
	nK = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, l0, ih)
	a = m.M
	a0 = nK
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	if a0 != 0 {
		goto eb
	}
	N = b
	O = d
	P = g
	Q = 333
	R = c
	S = aZ
	T = f
	U = F
	V = j
	W = e
	goto d
d9:
	nL = m.Env.PyObject_GetAttr(m, l0, ih)
	a = m.M
	a0 = nL
	goto ea
eb:
	ij = Fn7883(m, aZ, a0)
	a = m.M
	if !(0 <= ij) {
		N = b
		O = d
		P = g
		Q = 332
		R = c
		S = aZ
		T = f
		U = F
		V = j
		W = e
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ik {
		goto bu
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = il
	if il != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bu:
	im = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < im {
		goto bv
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = in
	if in != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = io
	if ij == io {
		aH = F
		goto dU
	}
	nM = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[204])))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if iq == 0 {
		goto ec
	}
	nO = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, l0, ip)
	a = m.M
	a1 = nO
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ir = 334
	if a1 == 0 {
		h = b
		k = d
		i = g
		s = ir
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	bk = Fn7884(m, F, a1)
	a = m.M
	if bk == 0 {
		h = b
		k = d
		i = g
		s = ir
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < is {
		goto bw
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = it
	if it != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bw:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iu
	nQ = Fn7864(m, g, bk)
	a = m.M
	if iu <= nQ {
		goto ee
	}
	N = b
	O = d
	P = g
	Q = 334
	R = c
	S = bk
	T = f
	U = F
	V = j
	W = e
	goto d
ec:
	nP = m.Env.PyObject_GetAttr(m, l0, ip)
	a = m.M
	a1 = nP
	goto ed
ee:
	iv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iv {
		az = d
		aA = c
		aB = f
		aC = F
		aD = j
		aE = e
		goto h
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iw
	if iw == 0 {
		dn = bk
		do = F
		goto U
	}
	az = d
	aA = c
	aB = f
	aC = F
	aD = j
	aE = e
	goto h
dV:
	nU = m.Env.PyObject_GetAttr(m, l0, ix)
	a = m.M
	ay = nU
	goto dW
dY:
	iD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iD {
		goto bx
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iE
	if iE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bx:
	nX = Fn7870(m, g, bm)
	a = m.M
	if nX == -1 {
		bQ = 336
		a5 = bm
		bR = j
		bS = c
		bT = 0
		bU = f
		bV = d
		bW = e
		bX = aH
		goto l
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iF {
		az = d
		aA = c
		aB = f
		aC = aH
		aD = j
		aE = e
		goto h
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iG
	if iG != 0 {
		az = d
		aA = c
		aB = f
		aC = aH
		aD = j
		aE = e
		goto h
	}
	dn = bm
	do = aH
	goto U
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i2 == 0 {
		goto ef
	}
	oa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(oa+i2<<2+-4)))
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i3 {
		a4 = ck
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = i3 + 1
	a4 = ck
	goto T
dQ:
	n1 = m.Env.PyObject_GetAttr(m, l0, iK)
	a = m.M
	a2 = n1
	goto dR
dS:
	iM = m.Env.PyObject_Size(m, a2)
	a = m.M
	if iM == -1 {
		jg = a2
		goto aw
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iN {
		goto by
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iO
	if iO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
by:
	bn = m.Env.PyLong_FromSsize_t(m, iM)
	a = m.M
	if bn == 0 {
		u = d
		v = 323
		w = c
		x = f
		y = j
		z = e
		goto b
	}
	bo = Fn7880(m, j, bn)
	a = m.M
	if bo == 0 {
		jg = bn
		goto aw
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iP {
		goto bz
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iQ
	if iQ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bz:
	iR = Fn7881(m, bo, e)
	a = m.M
	if !(0 <= iR) {
		N = b
		O = d
		P = g
		Q = 323
		R = c
		S = bo
		T = f
		U = 0
		V = j
		W = e
		goto d
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iS {
		goto bA
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iT
	if iT != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bA:
	if iR == 0 {
		goto bp
	}
	n2 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[204])))
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if iV == 0 {
		goto eg
	}
	n4 = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, l0, iU)
	a = m.M
	a3 = n4
eh:
	if a3 != 0 {
		goto ei
	}
	u = d
	v = 324
	w = c
	x = f
	y = j
	z = e
	goto b
eg:
	n5 = m.Env.PyObject_GetAttr(m, l0, iU)
	a = m.M
	a3 = n5
	goto eh
ei:
	n6 = Fn7870(m, c, a3)
	a = m.M
	if n6 == -1 {
		N = b
		O = d
		P = g
		Q = 324
		R = c
		S = a3
		T = f
		U = 0
		V = j
		W = e
		goto d
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iW {
		goto bB
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iX
	if iX != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bB:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[210])))
	bp = m.Env.PyUnicode_Join(m, n8, c)
	a = m.M
	if bp == 0 {
		u = d
		v = 325
		w = c
		x = f
		y = j
		z = e
		goto b
	}
	bq = m.Env.PyNumber_Add(m, d, bp)
	a = m.M
	if bq == 0 {
		N = b
		O = d
		P = g
		Q = 325
		R = c
		S = bp
		T = f
		U = 0
		V = j
		W = e
		goto d
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iY {
		goto bC
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iZ
	if iZ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bC:
	n9 = Fn7870(m, g, bq)
	a = m.M
	if n9 == -1 {
		cl = 325
		cm = bq
		cn = j
		goto q
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if !(i0 <= 1073741823) {
		az = d
		aA = c
		aB = f
		aC = 0
		aD = j
		aE = e
		goto h
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = i1
	dm = 0
	if i1 == dm {
		dn = bq
		do = dm
		goto U
	}
	az = d
	aA = c
	aB = f
	aC = dm
	aD = j
	aE = e
	goto h
ef:
	i4 = Fn7856(m, c, -1)
	a = m.M
	if i4 != 0 {
		a4 = i4
		goto T
	}
	h = b
	k = d
	i = g
	s = 327
	l = c
	n = f
	o = dj
	p = j
	q = e
	goto a
dP:
	dp = Fn7877(m, j, br, 1)
	a = m.M
	if dp == 0 {
		jf = br
		goto ax
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bD:
	ja = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ja {
		goto bE
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jb
	if jb != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bE:
	jc = 0
	ob = Fn7878(m, c)
	a = m.M
	if jc <= ob {
		j = dp
		goto dr
	}
	goto dO
cp:
	je = jd + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = je
	cp = b
	cq = az
	dB = g
	cr = g
	dC = je
	cs = aA
	ct = aB
	cu = aC
	cv = aD
	cw = aE
	goto W
bG:
	oc = *(*int32)(unsafe.Add(a, uint32(i)))
	cp = h
	cq = k
	dB = i
	cr = 0
	dC = oc
	cs = l
	ct = n
	cu = o
	cv = p
	cw = q
	goto W
}
