//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p38"
	"unsafe"
)

func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bh, b, U, V, c, W, bi, G, H, X, I, Y, Z, aa, bj int32
	var ab, bk, ac, J, K, ad, bl, ae, af, L, l, n, bm, bn, bo, bp int32
	var ag, N, ah, O, ai, v, bq, br, bs, bt, aj, bu, bv, bw, P, bx int32
	var q, ak, al, by, bz, bA, am, bB, Q, bC, r, an, ao, bD, bE, bF int32
	var ap, d, bG, w, aq, x, ar, f, bH, as, bI, at, bJ, bK, i, au int32
	var av, bL, y, aw, ax, g, bM, ay, bN, az, bO, bP, o, aA, aB, bQ int32
	var bR, R, S, aC, aD, aE, aF, s, p, aG, aH, bS, bT, bU, e, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, bV, bW, z, aR, aS, aT, aU, aV int32
	var A, aW, j, k, aX, aY, aZ, a0, a1, a2, a3, h, B, a4, a5, C int32
	var a6, a7, a8, a9, t, D, bX, bY, bZ, E, ba, bb, F, bc, bd, be int32
	var bf, bg, u int32
	var b0 int64
	_, _ = bs, bZ
	T = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = 2
	if U < l2 {
		goto C
	}
	V = U
D:
	c = m.Env.PyTuple_FromArray(m, l1+8, V+-2)
	a = m.M
	if c == 0 {
		u = T
		goto b
	}
	W = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	b0 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto o
	}
	if G == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
F:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
E:
	Z = 2
	if l2 < Z {
		goto I
	}
	aa = Z
J:
	bj = m.G1
	ab = 0
	bk = Fn524(m, l3, l1+l2<<2, b+64, 0, b+56, aa, G, bj+80910, ab)
	a = m.M
	if bk < ab {
		goto o
	}
	if 1 < l2 {
		goto c
	}
	ac = (2 - l2) & 3
	if ac == 0 {
		L = l2
		goto K
	}
	J = b + 56 + l2<<2
	K = l2
	ad = ac
L:
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if bl == 0 {
		t = K
		goto d
	}
	ae = K + 1
	af = ad + -1
	if af != 0 {
		J = J + 4
		K = ae
		ad = af
		goto L
	}
	L = ae
K:
	if uint32(l2+1) < 3 {
		goto c
	}
	l = b + 56 + L<<2
	n = L
M:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if bm == 0 {
		t = n
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bn != 0 {
		goto N
	}
	t = n + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 80910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, D+123345, b+32)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bg = m.G1
	Fn388(m, bg+80809, 158, bg+2422)
	a = m.M
	u = T
b:
	m.G0 = b + 96
	return u
C:
	V = l2
	goto D
O:
	t = n + 2
	goto d
P:
	t = n + 3
	goto d
c:
	bt = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu == 0 {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aj, P, bx)
	a = m.M
	if q == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		d = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	d = q
q:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG == 0 {
		goto S
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		f = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	f = w
r:
	bH = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if at == 0 {
		goto T
	}
	bJ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, as)
	a = m.M
	i = bJ
U:
	if i != 0 {
		goto V
	}
	j = f
	k = 0
h:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if j == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a3 = m.G1
	Fn388(m, a3+80809, 160, a3+2422)
	a = m.M
W:
	h = 0
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a8 {
		u = h
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		u = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = h
	goto b
n:
	if l2 < 2 {
		goto X
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto c
I:
	aa = l2
	goto J
N:
	bo = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bo == 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bp == 0 {
		goto P
	}
	ag = n + 4
	if ag != 2 {
		l = l + 16
		n = ag
		goto M
	}
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 80910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30434
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, v+123345, b)
	a = m.M
	goto e
f:
	aW = m.G1
	Fn388(m, aW+80809, A, aW+2422)
	a = m.M
	goto W
Q:
	bB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aj, Q, bC)
	a = m.M
	if r == 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		h = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	h = r
	goto a
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto t
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, al, bz)
	a = m.M
	if bA != 0 {
		goto ab
	}
	A = 160
	goto f
t:
	am = Fn410(m, P)
	a = m.M
	if am != 0 {
		d = am
		goto q
	}
	A = 160
	goto f
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
aa:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto ac
	}
	bD = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ao, bE)
	a = m.M
	if bF == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ap = Fn410(m, Q)
	a = m.M
	if ap != 0 {
		h = ap
		goto a
	}
ad:
	A = 162
	goto f
S:
	x = 0
	ar = Fn531(m, c, x)
	a = m.M
	if ar == x {
		j = x
		k = x
		goto h
	}
	f = ar
	goto r
T:
	bK = m.Env.PyObject_GetAttr(m, f, as)
	a = m.M
	i = bK
	goto U
V:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bL == 0 {
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		g = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aw + 1
	g = y
v:
	bM = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[6])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if az == 0 {
		goto af
	}
	bO = m.T0[az].(func(*base.Module, int32, int32) int32)(m, g, ay)
	a = m.M
	o = bO
ag:
	if o == 0 {
		j = g
		k = i
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G43
	if bQ == bR {
		goto ah
	}
	s = d
	p = 0
	aG = b + 64 | 4
	aH = -2147483644
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bS = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	e = Fn399(m, s, aG, aH)
	a = m.M
	if p == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if e != 0 {
		goto aj
	}
	A = 160
	goto f
ae:
	ax = Fn531(m, c, 0)
	a = m.M
	if ax != 0 {
		g = ax
		goto v
	}
	j = 0
	k = i
	goto h
af:
	bP = m.Env.PyObject_GetAttr(m, g, ay)
	a = m.M
	o = bP
	goto ag
ah:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
al:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	s = R
	p = S
	aG = b + 64
	aH = 5
	goto ai
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	z = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if z != 0 {
		goto an
	}
	aT = m.G1
	Fn388(m, aT+80809, 161, aT+2422)
	a = m.M
an:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		h = z
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = z
	goto a
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, iv, b, cO, bO, bP, cP, bQ, cQ, bR, cR, bS, iw, ix, cS, iy int32
	var cT, iz, cU, bg, iA, bT, iB, bh, cV, bU, bV, cW, bW, cX, iC, cY int32
	var iD, cZ, aO, iE, c0, c1, iF, iG, iH, u, aj, c2, e, c3, c4, iI int32
	var bX, iJ, aP, c5, c6, iK, iL, iM, c7, Q, iN, iO, bY, bZ, c8, c9 int32
	var da, db, aQ, dc, ax, dd, c, de, df, dg, dh, di, dj, iP, iQ, dk int32
	var dl, iR, dm, iS, b0, iT, aR, dn, do, iU, iV, iW, iX, iY, dp, R int32
	var iZ, i0, b1, b2, dq, dr, ds, dt, du, aS, ay, dv, dw, dx, dy, dz int32
	var dA, dB, i1, i2, dC, i3, dD, i4, i, i5, dE, i6, dF, i7, i8, V int32
	var i9, dG, ja, dH, jb, jc, ak, dI, dJ, dK, h, bi, dL, dM, dN, dO int32
	var jd, dP, je, dQ, jf, jg, v, dR, jh, ji, jj, jk, dS, dT, dU, dV int32
	var dW, jl, dX, jm, dY, jn, jo, w, aT, jp, jq, jr, js, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, jt, ju, d7, g, d8, d9, ea, eb, b3, jv, jw int32
	var jx, jy, ec, ed, ee, ef, eg, eh, bj, jz, jA, O, ei, ej, jB, jC int32
	var jD, jE, ek, el, em, en, eo, jF, jG, jH, jI, ep, eq, er, bk, jJ int32
	var jK, P, es, et, jL, jM, jN, jO, eu, ev, ew, ex, ey, jP, jQ, jR int32
	var jS, ez, eA, eB, eC, jT, jU, aU, eD, jV, jW, eE, eF, eG, eH, eI int32
	var b4, eJ, jX, jY, az, eK, eL, eM, eN, eO, eP, eQ, eR, eS, jZ, j0 int32
	var aV, eT, eU, j1, j2, eV, eW, eX, eY, eZ, b5, e0, j3, j4, aA, e1 int32
	var e2, e3, e4, f, j5, e5, j6, e6, j7, j8, W, j9, e7, ka, e8, kb int32
	var kc, al, e9, fa, fb, fc, fd, fe, b6, ff, d, fg, fh, fi, fj, fk int32
	var kd, ke, kf, kg, fl, fm, fn, kh, ki, kj, kk, fo, fp, fq, fr, kl int32
	var b7, km, aW, fs, ft, kn, ko, kp, fu, S, kq, kr, b8, b9, fv, fw int32
	var fx, fy, aX, fz, aB, fA, ks, kt, x, fB, fC, fD, fE, fF, ku, kv int32
	var fG, aY, fH, fI, fJ, fK, fL, fM, kw, fN, kx, fO, ky, kz, j, am int32
	var kA, fP, kB, kC, kD, kE, aZ, ca, fQ, fR, kF, fS, kG, kH, kI, kJ int32
	var kK, fT, kL, fU, kM, a0, fV, kN, fW, bl, fX, fY, kO, kP, T, kQ int32
	var fZ, kR, f0, kS, kT, aC, kU, kV, cb, cc, f1, f2, f3, f4, a1, f5 int32
	var cd, f6, y, f7, f8, f9, ga, gb, kW, kX, gc, a2, gd, ge, gf, gg int32
	var gh, gi, kY, gj, kZ, gk, k0, k1, k, k2, gl, k3, k4, k5, k6, a3 int32
	var ce, gm, gn, k7, gp, k8, k9, la, lb, lc, gq, ld, gr, le, a4, gs int32
	var lf, gt, bm, gu, gv, cf, lg, lh, z, li, gw, lj, gx, lk, ll, aD int32
	var lm, ln, cg, ch, gy, gz, gA, gB, a5, gC, ci, gD, A, gE, gF, gG int32
	var gH, gI, lo, lp, gJ, a6, gK, gL, gM, gN, gO, gP, gQ, lq, lr, X int32
	var ls, lt, cj, ck, gR, gS, gT, gU, a7, cl, gV, gW, l, gX, gY, cm int32
	var gZ, lu, lv, Y, lw, lx, cn, co, g0, g1, g2, g3, a8, cp, g4, g5 int32
	var s, g6, g7, ly, lz, t, lA, g8, lB, g9, lC, lD, Z, ha, lE, hb int32
	var lF, hc, lG, lH, an, hd, he, B, hf, hg, hh, hi, lI, lJ, hj, hk int32
	var hl, lK, cq, bn, hm, ao, lL, lM, cr, cs, hn, ho, hp, hq, hr, ct int32
	var a9, hs, C, ht, hu, hv, hw, hx, lN, lO, ap, hy, hz, hA, hB, hC int32
	var hD, hE, hF, U, aa, ab, hG, bo, bp, bq, br, bs, cu, bt, bu, bv int32
	var bw, bx, by, bz, bA, cv, bB, cw, cx, cy, cz, cA, cB, cC, hH, hI int32
	var cD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, hJ, hK, ba, aq, bb, bc int32
	var bC, bd, be, ar, hL, hM, hN, hO, hP, hQ, ac, ad, ae, hR, af, ag int32
	var ah, ai, hS, hT, hU, hV, hW, hX, hY, cE, cF, cG, D, E, F, G int32
	var n, o, p, q, r, hZ, H, I, J, K, L, N, h0, h1, as, bD int32
	var at, au, av, h2, h3, h4, h5, h6, h7, h8, h9, cH, cI, cJ, cK, ia int32
	var cL, ib, ic, lP, cM, cN, bE, bF, id, aN, aw, ie, ig, bG, ih, ii int32
	var bH, ij, ik, bI, il, im, in, bJ, lQ, lR, lS, bK, io, ip, bL, iq int32
	var ir, bM, is, it, iu, bf int32
	var lT, lU int64
	_, _, _ = iE, iH, lS
	bN = 0
	iv = m.G0
	b = iv - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cO = m.G1
	lT = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lU
	if l3 == bN {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bO < 0 {
		goto l
	}
	if bO == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 111064
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 30434
	iE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bg
	}
	c0 = aO + 6331
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	if l2 < 2 {
		goto bi
	}
	c1 = 3
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	iF = m.G10
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, aO+123345, b)
	a = m.M
h:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bL == 0 {
		goto m
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iq {
		goto m
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ir
	if ir != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
m:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bM == 0 {
		goto n
	}
	is = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < is {
		goto n
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = it
	if it != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
n:
	iu = m.G1
	Fn388(m, iu+111045, 1312, iu+2422)
	a = m.M
	bf = 0
i:
	m.G0 = b + 96
	return bf
l:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bK == 0 {
		goto h
	}
	io = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < io {
		goto h
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ip
	if ip != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = in
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 111064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 30434
	lQ = m.G10
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, bJ+123345, b+32)
	a = m.M
	goto l
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2 + 1
bk:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c3 + 1
bl:
	c4 = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[2])))
	bX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[11])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iI, bX, iJ)
	a = m.M
	if aP == 0 {
		goto bm
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c5 {
		Q = aP
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c5 + 1
	Q = aP
S:
	iN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iO = m.G43
	if iN == iO {
		goto bn
	}
	aQ = Q
	dc = b + 84
	ax = 0
	dd = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	c = Fn399(m, aQ, dc, dd)
	a = m.M
	if ax == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	dg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	if c == 0 {
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[12])))
	if c != iQ {
		goto bp
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto bq
	}
	aN = u
	aw = c
q:
	ie = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ie {
		goto V
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ig
	if ig != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bG == 0 {
		goto r
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ih {
		goto r
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ii
	if ii != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bH == 0 {
		goto s
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ij {
		goto s
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ik
	if ik != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bI == 0 {
		bf = aw
		goto i
	}
	il = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < il {
		bf = aw
		goto i
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = im
	if im != 0 {
		bf = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bf = aw
	goto i
N:
	switch l2 + -2 {
	case 0:
		bU = bN
		goto W
	case 1:
		goto br
	default:
		goto bf
	}
O:
	bS = 0
	iw = m.G1
	ix = Fn524(m, l3, l1+l2<<2, b+80, bS, b+64, l2, bO, iw+111064, bS)
	a = m.M
	if ix < bS {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS != 0 {
		bg = cS
		goto bs
	}
	iy = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < cT {
		goto bt
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = cT + 1
bt:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cU
	bg = cU
bs:
	if 1 < uint32(l2) {
		u = bg
		goto g
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if iA == 0 {
		in = l2
		goto R
	}
	bT = l2 + 1
	if bT == 2 {
		u = bg
		goto g
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b+64+bT<<2)))
	if iB == 0 {
		in = bT
		goto R
	}
	u = bg
	goto g
P:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cR + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	goto O
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cQ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	goto P
be:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cP + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	goto Q
W:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cW + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cX {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cX + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	if bU != 0 {
		u = bU
		goto g
	}
	iC = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < cY {
		goto bz
	}
	iD = m.G5
	*(*int32)(unsafe.Add(a, uint32(iD))) = cY + 1
bz:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	u = cZ
	goto g
br:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cV {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bU = bh
	goto W
bg:
	c0 = aO + 7301
	goto bh
bi:
	c1 = 2
	goto bj
X:
	if 1073741823 < cN {
		aN = bE
		aw = bF
		goto q
	}
	id = cN + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = id
	if id != 0 {
		aN = bE
		aw = bF
		goto q
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	aN = bE
	aw = bF
	goto q
Y:
	lP = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = cL
	cN = lP
	bE = ib
	bF = ic
	goto X
t:
	ia = m.G1
	Fn388(m, ia+111045, cJ, ia+2422)
	a = m.M
	cL = cI
	ib = cK
	ic = 0
	goto Y
p:
	cI = aj
	cJ = 1317
	cK = u
	goto t
bm:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bB
	}
	iK = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, c6, iL)
	a = m.M
	if iM == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	c7 = Fn410(m, bX)
	a = m.M
	if c7 == 0 {
		goto p
	}
	Q = c7
	goto S
bn:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c8 + 1
bC:
	c9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c9 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c9 + 1
bD:
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	aQ = bY
	dc = b + 80
	ax = bZ
	dd = 2
	goto bo
bp:
	iR = m.G5
	if u != iR {
		i = u
		goto bE
	}
	dm = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[2])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[13])))
	iT = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, iS, b0, iT)
	a = m.M
	if aR == 0 {
		goto bF
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dn {
		R = aR
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dn + 1
	R = aR
aa:
	iZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i0 = m.G43
	if iZ == i0 {
		goto bG
	}
	du = b + 84
	aS = R
	ay = 0
	dv = -2147483648
bH:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	dx = Fn399(m, aS, du, dv)
	a = m.M
	if ay == dw {
		goto u
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dy {
		goto u
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz
	if dz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	dA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dA {
		goto ab
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dB
	if dB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ab:
	i1 = m.G5
	if dx == 0 {
		cH = i1
		goto v
	}
	i2 = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < dC {
		goto ac
	}
	i3 = m.G5
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = dD
	if dD != 0 {
		goto ac
	}
	i4 = m.G5
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
ac:
	i = dx
bE:
	i5 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[4])))
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if dF == 0 {
		goto bI
	}
	i7 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, e, dE)
	a = m.M
	V = i7
bJ:
	if V != 0 {
		goto bK
	}
	cI = c
	cJ = 1324
	cK = i
	goto t
bq:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	cM = c
	cN = dl
	bE = u
	bF = c
	goto X
v:
	cI = c
	cJ = 1322
	cK = cH
	goto t
bF:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bL
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.G5
	iX = m.Env.PyErr_GivenExceptionMatches(m, do, iV)
	a = m.M
	if iX == 0 {
		cH = iW
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	iY = m.G5
	dp = Fn410(m, b0)
	a = m.M
	if dp == 0 {
		cH = iY
		goto v
	}
	R = dp
	goto aa
bG:
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dq {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dq + 1
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	du = b + 80
	aS = b1
	ay = b2
	dv = 1
	goto bH
bI:
	i8 = m.Env.PyObject_GetAttr(m, e, dE)
	a = m.M
	V = i8
	goto bJ
bK:
	i9 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[4])))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if dH == 0 {
		goto bO
	}
	jb = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	ak = jb
bP:
	dI = 1324
	dJ = 0
	if ak != 0 {
		goto bQ
	}
	dK = 0
	bo = dJ
	bp = V
	bq = dK
	br = dI
	bs = dK
w:
	cu = 0
	bt = bo
	bu = bp
	bv = cu
	bw = cu
	bx = bq
	by = br
	bz = bs
	bA = cu
x:
	cv = bt
	bB = bu
	cw = bv
	cx = bw
	cy = bx
	cz = by
	cA = bz
	cB = bA
	cC = 0
bR:
	hH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hH {
		goto ae
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hI
	if hI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ae:
	cD = 0
	if cw == cD {
		ba = cv
		aq = cD
		bb = cx
		bc = cy
		bC = cz
		bd = cA
		be = cB
		ar = cC
		goto y
	}
	aE = cv
	aF = cD
	aG = cw
	aH = cx
	aI = cy
	aJ = cz
	aK = cA
	aL = cB
	aM = cC
z:
	hJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hJ {
		ba = aE
		aq = aF
		bb = aH
		bc = aI
		bC = aJ
		bd = aK
		be = aL
		ar = aM
		goto y
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hK
	if hK != 0 {
		ba = aE
		aq = aF
		bb = aH
		bc = aI
		bC = aJ
		bd = aK
		be = aL
		ar = aM
		goto y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ba = aE
	aq = aF
	bb = aH
	bc = aI
	bC = aJ
	bd = aK
	be = aL
	ar = aM
y:
	if ar == 0 {
		goto A
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hL {
		goto A
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hM
	if hM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	if aq == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hN {
		goto B
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hO
	if hO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	hP = m.G1
	Fn388(m, hP+111045, bC, hP+2422)
	a = m.M
	hQ = 0
	if bd != 0 {
		H = ba
		I = hQ
		J = bb
		K = bc
		L = bd
		N = be
		goto c
	}
	as = ba
	bD = hQ
	at = bb
	au = bc
	av = be
C:
	if as == 0 {
		goto D
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h2 {
		goto D
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h3
	if h3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if au == 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h4 {
		goto E
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h5
	if h5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	if av == 0 {
		goto F
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h6 {
		goto F
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h7
	if h7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	if at == 0 {
		goto G
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h8 {
		goto G
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h9
	if h9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	cL = c
	ib = i
	ic = bD
	goto Y
bO:
	jc = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	ak = jc
	goto bP
c:
	h0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h0 {
		as = H
		bD = I
		at = J
		au = K
		av = N
		goto C
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h1
	if h1 != 0 {
		as = H
		bD = I
		at = J
		au = K
		av = N
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	as = H
	bD = I
	at = J
	au = K
	av = N
	goto C
a:
	hZ = m.G1
	Fn388(m, hZ+111045, o, hZ+2422)
	a = m.M
	H = n
	I = 0
	J = p
	K = q
	L = h
	N = r
	goto c
b:
	n = D
	o = E
	p = F
	q = G
	r = 0
	goto a
H:
	D = cE
	E = cF
	F = 0
	G = cG
	goto b
af:
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	cE = hV
	cF = hX
	cG = hY
	goto H
f:
	hS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hS {
		cE = af
		cF = ah
		cG = ai
		goto H
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hT
	hU = 0
	if hT != 0 {
		n = af
		o = ah
		p = hU
		q = ai
		r = hU
		goto a
	}
	hV = af
	hW = ag
	hX = ah
	hY = ai
	goto af
d:
	hR = 0
	n = ac
	o = ad
	p = ae
	q = hR
	r = hR
	goto a
bQ:
	h = Fn642(m, V, ak)
	a = m.M
	if h == 0 {
		bi = 0
		bt = dJ
		bu = V
		bv = ak
		bw = bi
		bx = bi
		by = dI
		bz = bi
		bA = bi
		goto x
	}
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	jd = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[14])))
	je = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if dQ == 0 {
		goto bS
	}
	jf = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, e, dP)
	a = m.M
	v = jf
bT:
	dR = 1326
	if v != 0 {
		goto bU
	}
	ea = dR
	eb = 0
bV:
	b3 = 0
	n = b3
	o = ea
	p = eb
	q = b3
	r = b3
	goto a
bS:
	jg = m.Env.PyObject_GetAttr(m, e, dP)
	a = m.M
	v = jg
	goto bT
ai:
	D = f
	E = 1344
	F = hG
	G = d
	goto b
I:
	D = f
	E = 1345
	F = 0
	G = d
	goto b
e:
	H = U
	I = U
	J = 0
	K = aa
	L = h
	N = ab
	goto c
bW:
	ff = 0
	d = Fn590(m, W, al, ff)
	a = m.M
	if d != 0 {
		goto bX
	}
	fg = 0
	bt = f
	bu = al
	bv = W
	bw = fg
	bx = fg
	by = 1341
	bz = h
	bA = ff
	goto x
aj:
	b6 = 0
	aE = fa
	aF = fb
	aG = fc
	aH = b6
	aI = b6
	aJ = fd
	aK = h
	aL = b6
	aM = fe
	goto z
ak:
	j5 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[15])))
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if e6 == 0 {
		goto bY
	}
	j7 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, e, e5)
	a = m.M
	W = j7
bZ:
	if W != 0 {
		goto b0
	}
	ac = f
	ad = 1341
	ae = 0
	goto d
b1:
	jv = m.G31
	if g == jv {
		goto al
	}
	jw = m.G30
	if g == jw {
		goto al
	}
	jx = m.G5
	if g != jx {
		goto b2
	}
al:
	jy = m.G31
	ee = base.B2i32(g == jy)
b3:
	if ee == 0 {
		goto b4
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if eg <= 1073741823 {
		goto b5
	}
	U = g
	aa = ef
	ab = 0
	goto e
bU:
	jh = m.G31
	if v == jh {
		goto am
	}
	ji = m.G30
	if v == ji {
		goto am
	}
	jj = m.G5
	if v != jj {
		goto b6
	}
am:
	jk = m.G31
	dU = base.B2i32(v == jk)
b7:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	if dU != 0 {
		goto b8
	}
	jl = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[14])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dY == 0 {
		goto b9
	}
	jn = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, c, dX)
	a = m.M
	w = jn
ca:
	aT = 0
	if w == aT {
		n = aT
		o = dR
		p = aT
		q = aT
		r = aT
		goto a
	}
	jp = m.G31
	if w == jp {
		goto ao
	}
	jq = m.G30
	if w == jq {
		goto ao
	}
	jr = m.G5
	if w != jr {
		goto cb
	}
ao:
	js = m.G31
	d1 = base.B2i32(w == js)
cc:
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d2 {
		goto ap
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d3
	if d3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	if d1 == 0 {
		f = 0
		goto ak
	}
b8:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d6 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	d7 = 0
	g = m.Env.PyObject_VectorcallMethod(m, ju, b+80, int32(-2147483645), d7)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if g != 0 {
		goto b1
	}
	ea = 1327
	eb = d7
	goto bV
ar:
	af = 0
	ag = d4
	ah = 1326
	ai = d5
	goto f
b6:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dT < dS {
		d4 = v
		d5 = dS
		goto ar
	}
	dU = dT
	goto b7
b9:
	jo = m.Env.PyObject_GetAttr(m, c, dX)
	a = m.M
	w = jo
	goto ca
cb:
	dZ = 0
	d0 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if d0 < dZ {
		d4 = w
		d5 = dZ
		goto ar
	}
	d1 = d0
	goto cc
b2:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ec <= ed {
		ee = ed
		goto b3
	}
	ac = g
	ad = 1328
	ae = ec
	goto d
b4:
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eh {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eh + 1
ce:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	O = m.Env.PyObject_VectorcallMethod(m, jA, b+80, int32(-2147483647), bj)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ei {
		goto as
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ej
	if ej != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if O != 0 {
		goto cf
	}
	ac = g
	ad = 1331
	ae = bj
	goto d
b5:
	*(*int32)(unsafe.Add(a, uint32(g))) = eg + 1
	U = g
	aa = ef
	ab = 0
	goto e
cf:
	jB = m.G31
	if O == jB {
		goto at
	}
	jC = m.G30
	if O == jC {
		goto at
	}
	jD = m.G5
	if O != jD {
		goto cg
	}
at:
	jE = m.G31
	em = base.B2i32(O == jE)
ch:
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	if em == 0 {
		goto ci
	}
	jF = m.G31
	if c == jF {
		goto av
	}
	jG = m.G30
	if c == jG {
		goto av
	}
	jH = m.G5
	if c != jH {
		goto cj
	}
av:
	jI = m.G31
	eR = base.B2i32(c == jI)
ck:
	if eR != 0 {
		goto cl
	}
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eS {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eS + 1
cm:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[18])))
	aV = Fn382(m, j0)
	a = m.M
	if aV != 0 {
		goto cn
	}
	eT = 0
	fa = g
	fb = eT
	fc = i
	fd = 1333
	fe = eT
	goto aj
cg:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if ek <= el {
		em = el
		goto ch
	}
	af = g
	ag = O
	ah = 1331
	ai = ek
	goto f
aw:
	eQ = 0
	n = g
	o = eO
	p = eQ
	q = eQ
	r = eP
	goto a
ci:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
co:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, jK, b+80, int32(-2147483647), bk)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < es {
		goto ax
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	if et != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if P != 0 {
		goto cp
	}
	ac = g
	ad = 1336
	ae = bk
	goto d
cj:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ep <= eq {
		eR = eq
		goto ck
	}
	eO = 1332
	eP = ep
	goto aw
cp:
	jL = m.G31
	if P == jL {
		goto ay
	}
	jM = m.G30
	if P == jM {
		goto ay
	}
	jN = m.G5
	if P != jN {
		goto cq
	}
ay:
	jO = m.G31
	ew = base.B2i32(P == jO)
cr:
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto az
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	if ew == 0 {
		f = g
		goto ak
	}
	jP = m.G31
	if e == jP {
		goto aA
	}
	jQ = m.G30
	if e == jQ {
		goto aA
	}
	jR = m.G5
	if e != jR {
		goto cs
	}
aA:
	jS = m.G31
	eB = base.B2i32(e == jS)
ct:
	if eB != 0 {
		goto cu
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eC {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eC + 1
cv:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[18])))
	aU = Fn382(m, jU)
	a = m.M
	if aU != 0 {
		goto cw
	}
	af = g
	ag = i
	ah = 1338
	ai = 0
	goto f
cq:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if eu <= ev {
		ew = ev
		goto cr
	}
	bo = g
	bp = P
	bq = eu
	br = 1336
	bs = h
	goto w
cs:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ez <= eA {
		eB = eA
		goto ct
	}
	eO = 1337
	eP = ez
	goto aw
cu:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[19])))
	az = Fn382(m, jY)
	a = m.M
	if az != 0 {
		goto cx
	}
	ac = g
	ad = 1339
	ae = bk
	goto d
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	eD = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	eE = m.Env.PyObject_VectorcallMethod(m, jW, b+80, int32(-2147483645), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aC:
	b4 = 0
	if eE != b4 {
		eJ = 0
		H = g
		I = eE
		J = b4
		K = eJ
		L = h
		N = eJ
		goto c
	}
	ac = g
	ad = 1338
	ae = b4
	goto d
cx:
	eK = Fn536(m, az, h)
	a = m.M
	if eK == 0 {
		bo = g
		bp = az
		bq = 0
		br = 1339
		bs = h
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eL {
		goto aD
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eM
	if eM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aD:
	eN = 0
	H = g
	I = eK
	J = eN
	K = 0
	L = h
	N = eN
	goto c
cl:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[19])))
	aA = Fn382(m, j4)
	a = m.M
	if aA != 0 {
		goto cy
	}
	ac = g
	ad = 1334
	ae = bj
	goto d
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	eU = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	eV = m.Env.PyObject_VectorcallMethod(m, j2, b+80, int32(-2147483645), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		goto aE
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	eY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eY {
		goto aF
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eZ
	if eZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	b5 = 0
	if eV != b5 {
		e0 = 0
		H = g
		I = eV
		J = b5
		K = e0
		L = h
		N = e0
		goto c
	}
	ac = g
	ad = 1333
	ae = b5
	goto d
cy:
	e1 = Fn536(m, aA, h)
	a = m.M
	if e1 == 0 {
		af = g
		ag = aA
		ah = 1334
		ai = 0
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	e4 = 0
	H = g
	I = e1
	J = e4
	K = 0
	L = h
	N = e4
	goto c
bY:
	j8 = m.Env.PyObject_GetAttr(m, e, e5)
	a = m.M
	W = j8
	goto bZ
b0:
	j9 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[15])))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if e8 == 0 {
		goto cz
	}
	kb = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, c, e7)
	a = m.M
	al = kb
cA:
	if al != 0 {
		goto bW
	}
	e9 = 0
	fa = f
	fb = e9
	fc = W
	fd = 1341
	fe = e9
	goto aj
cz:
	kc = m.Env.PyObject_GetAttr(m, c, e7)
	a = m.M
	al = kc
	goto cA
bX:
	fh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fh {
		goto aH
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fi
	if fi != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aH:
	fj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fj {
		goto aI
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	kd = m.G31
	if e == kd {
		goto aJ
	}
	ke = m.G30
	if e == ke {
		goto aJ
	}
	kf = m.G5
	if e != kf {
		goto cB
	}
aJ:
	kg = m.G31
	fn = base.B2i32(e == kg)
cC:
	if fn == 0 {
		goto cD
	}
	kh = m.G31
	if c == kh {
		goto aK
	}
	ki = m.G30
	if c == ki {
		goto aK
	}
	kj = m.G5
	if c != kj {
		goto cE
	}
aK:
	kk = m.G31
	fq = base.B2i32(c == kk)
cF:
	if fq != 0 {
		goto cG
	}
cD:
	fr = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[2])))
	b7 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[3])))
	km = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kl, b7, km)
	a = m.M
	if aW == 0 {
		goto cH
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		S = aW
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fs + 1
	S = aW
aL:
	kq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kr = m.G43
	if kq == kr {
		goto cI
	}
	aX = S
	fz = b + 80 | 4
	aB = 0
	fA = -2147483645
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kt
	x = Fn399(m, aX, fz, fA)
	a = m.M
	if aB == 0 {
		goto J
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fB {
		goto J
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fC
	if fC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	fD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fD {
		goto aM
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fE
	if fE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aM:
	if x == 0 {
		goto I
	}
	Fn368(m, f)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fF + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	fG = 0
	aY = m.Env.PyObject_VectorcallMethod(m, kv, b+80, int32(-2147483646), fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	if aY != 0 {
		goto cL
	}
	n = x
	o = 1347
	p = fG
	q = d
	r = 0
	goto a
cB:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fm < fl {
		hG = fl
		goto ai
	}
	fn = fm
	goto cC
cG:
	kw = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[6])))
	kx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fO == 0 {
		goto cM
	}
	ky = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, e, fN)
	a = m.M
	j = ky
cN:
	am = 0
	if j != 0 {
		goto cO
	}
	D = f
	E = 1351
	F = am
	G = d
	goto b
cE:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fp < fo {
		hG = fo
		goto ai
	}
	fq = fp
	goto cF
cH:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto cP
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, ft, ko)
	a = m.M
	if kp == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	fu = Fn410(m, b7)
	a = m.M
	if fu == 0 {
		goto I
	}
	S = fu
	goto aL
cI:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fv {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fv + 1
cQ:
	fw = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fw {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fw + 1
cR:
	fx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fx {
		goto aO
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fy
	if fy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	aX = b8
	fz = b + 80
	aB = b9
	fA = 4
	goto cJ
cL:
	fJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	fL = 0
	fM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fM {
		U = aY
		aa = d
		ab = fL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fM + 1
	U = aY
	aa = d
	ab = fL
	goto e
cM:
	kz = m.Env.PyObject_GetAttr(m, e, fN)
	a = m.M
	j = kz
	goto cN
cO:
	kA = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[25])))
	if j != fP {
		goto cS
	}
	bl = 1
K:
	fX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	if bl == 0 {
		goto cT
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[3])))
	T = Fn382(m, kP)
	a = m.M
	if T != 0 {
		goto cU
	}
	D = f
	E = 1352
	F = am
	G = d
	goto b
cS:
	kB = m.G5
	if j == kB {
		bl = 0
		goto K
	}
	kC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kD = m.G17
	if kC != kD {
		goto cV
	}
	kE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kE != 1 {
		goto cW
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ca = aZ & 32
	fQ = int32(uint32(aZ)>>2) & 7
	if fQ == 1 {
		goto cX
	}
	if fQ != 2 {
		goto cY
	}
	if ca == 0 {
		goto cZ
	}
	if aZ&64 != 0 {
		goto c0
	}
	fR = 28
c1:
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(j+fR))))
	a0 = kF
j:
	if a0 == 49 {
		fV = 1
		goto c2
	}
cW:
	fV = 0
c2:
	bl = fV
	goto K
cV:
	kN = m.Env.PyObject_RichCompare(m, j, fP, int32(2))
	a = m.M
	fW = Fn423(m, kN)
	a = m.M
	if 0 <= fW {
		bl = fW
		goto K
	}
	af = f
	ag = j
	ah = 1351
	ai = d
	goto f
cY:
	if ca == 0 {
		goto c3
	}
	if aZ&64 != 0 {
		goto c4
	}
	fT = 28
c5:
	fU = j + fT
c6:
	kM = *(*int32)(unsafe.Add(a, uint32(fU)))
	a0 = kM
	goto j
cZ:
	kJ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(kJ))))
	a0 = kK
	goto j
cX:
	if ca == 0 {
		goto c7
	}
	if aZ&64 != 0 {
		goto c8
	}
	fS = 28
c9:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(j+fS))))
	a0 = kG
	goto j
c0:
	fR = 20
	goto c1
c7:
	kH = *(*int32)(unsafe.Add(a, uint32(j)+28))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	a0 = kI
	goto j
c8:
	fS = 20
	goto c9
c3:
	kL = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fU = kL
	goto c6
c4:
	fT = 20
	goto c5
cT:
	kY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[6])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if gk == 0 {
		goto da
	}
	k0 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, c, gj)
	a = m.M
	k = k0
db:
	if k != 0 {
		goto dc
	}
	D = f
	E = 1355
	F = am
	G = d
	goto b
cU:
	kQ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[6])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if f0 == 0 {
		goto dd
	}
	kS = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, c, fZ)
	a = m.M
	aC = kS
de:
	if aC != 0 {
		goto df
	}
	bo = f
	bp = T
	bq = d
	br = 1352
	bs = h
	goto w
dd:
	kT = m.Env.PyObject_GetAttr(m, c, fZ)
	a = m.M
	aC = kT
	goto de
df:
	kU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kV = m.G43
	if kU == kV {
		goto dg
	}
	a1 = T
	f5 = b + 80 | 4
	cd = 0
	f6 = -2147483645
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	y = Fn399(m, a1, f5, f6)
	a = m.M
	Fn368(m, cd)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	f9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f9 {
		goto aS
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ga
	if ga != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aS:
	if y != 0 {
		goto di
	}
	D = f
	E = 1352
	F = 0
	G = d
	goto b
dg:
	cb = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < f1 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = f1 + 1
dj:
	f2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < f2 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = f2 + 1
dk:
	f3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f3 {
		goto aT
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f4
	if f4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aT:
	a1 = cb
	f5 = b + 80
	cd = cc
	f6 = 4
	goto dh
di:
	Fn368(m, f)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gb {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gb + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	gc = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, kX, b+80, int32(-2147483646), gc)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gd {
		goto aU
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ge
	if ge != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if a2 == 0 {
		n = y
		o = 1353
		p = gc
		q = d
		r = 0
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gf {
		goto aV
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gg
	if gg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	gh = 0
	gi = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gi {
		U = a2
		aa = d
		ab = gh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gi + 1
	U = a2
	aa = d
	ab = gh
	goto e
da:
	k1 = m.Env.PyObject_GetAttr(m, c, gj)
	a = m.M
	k = k1
	goto db
dc:
	k2 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[25])))
	if k != gl {
		goto dm
	}
	bm = 1
L:
	gu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gu {
		goto aW
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gv
	if gv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aW:
	if bm == 0 {
		goto dn
	}
	cf = 1356
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[3])))
	z = Fn382(m, lh)
	a = m.M
	if z == 0 {
		D = f
		E = cf
		F = am
		G = d
		goto b
	}
	li = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[6])))
	lj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gx == 0 {
		goto do
	}
	lk = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, e, gw)
	a = m.M
	aD = lk
dp:
	if aD == 0 {
		goto dq
	}
	lm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ln = m.G43
	if lm == ln {
		goto dr
	}
	a5 = z
	gC = b + 80 | 4
	ci = 0
	gD = -2147483645
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	A = Fn399(m, a5, gC, gD)
	a = m.M
	Fn368(m, ci)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gE {
		goto aX
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gF
	if gF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aX:
	gG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gG {
		goto aY
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gH
	if gH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aY:
	if A == 0 {
		cE = f
		cF = cf
		cG = d
		goto H
	}
	Fn368(m, f)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gI {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gI + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	gJ = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, lp, b+80, int32(-2147483646), gJ)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gK {
		goto aZ
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gL
	if gL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	if a6 != 0 {
		goto du
	}
	n = A
	o = 1357
	p = gJ
	q = d
	r = 0
	goto a
dm:
	k3 = m.G5
	if k == k3 {
		bm = 0
		goto L
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k5 = m.G17
	if k4 != k5 {
		goto dv
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if k6 != 1 {
		goto dw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ce = a3 & 32
	gm = int32(uint32(a3)>>2) & 7
	if gm == 1 {
		goto dx
	}
	if gm != 2 {
		goto dy
	}
	if ce == 0 {
		goto dz
	}
	if a3&64 != 0 {
		goto dA
	}
	gn = 28
dB:
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(k+gn))))
	a4 = k7
k:
	if a4 == 49 {
		gs = 1
		goto dC
	}
dw:
	gs = 0
dC:
	bm = gs
	goto L
dv:
	lf = m.Env.PyObject_RichCompare(m, k, gl, int32(2))
	a = m.M
	gt = Fn423(m, lf)
	a = m.M
	if 0 <= gt {
		bm = gt
		goto L
	}
	af = f
	ag = k
	ah = 1355
	ai = d
	goto f
dy:
	if ce == 0 {
		goto dD
	}
	if a3&64 != 0 {
		goto dE
	}
	gq = 28
dF:
	gr = k + gq
dG:
	le = *(*int32)(unsafe.Add(a, uint32(gr)))
	a4 = le
	goto k
dz:
	lb = *(*int32)(unsafe.Add(a, uint32(k)+28))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(lb))))
	a4 = lc
	goto k
dx:
	if ce == 0 {
		goto dH
	}
	if a3&64 != 0 {
		goto dI
	}
	gp = 28
dJ:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k+gp))))
	a4 = k8
	goto k
dA:
	gn = 20
	goto dB
dH:
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9))))
	a4 = la
	goto k
dI:
	gp = 20
	goto dJ
dD:
	ld = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gr = ld
	goto dG
dE:
	gq = 20
	goto dF
dq:
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hD {
		D = f
		E = cf
		F = am
		G = d
		goto b
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hE
	hF = 1356
	if hE != 0 {
		n = f
		o = hF
		p = am
		q = d
		r = 0
		goto a
	}
	hV = f
	hW = z
	hX = hF
	hY = d
	goto af
dn:
	gQ = 1360
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[26])))
	X = Fn382(m, lr)
	a = m.M
	if X == 0 {
		D = f
		E = gQ
		F = am
		G = d
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lt = m.G43
	if ls == lt {
		goto dK
	}
	a7 = X
	cl = 0
	gV = -2147483647
	gW = b + 84
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	l = Fn399(m, a7, gW, gV)
	a = m.M
	Fn368(m, cl)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gX {
		goto a0
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gY
	if gY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a0:
	cm = 0
	if l == cm {
		D = f
		E = gQ
		F = cm
		G = d
		goto b
	}
	gZ = 1361
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[26])))
	Y = Fn382(m, lv)
	a = m.M
	if Y == 0 {
		n = f
		o = gZ
		p = cm
		q = d
		r = l
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lx = m.G43
	if lw == lx {
		goto dM
	}
	a8 = Y
	cp = 0
	g4 = b + 84
	g5 = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	s = Fn399(m, a8, g4, g5)
	a = m.M
	Fn368(m, cp)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g6 {
		goto a1
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = g7
	if g7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a1:
	if s != 0 {
		goto dO
	}
	n = f
	o = gZ
	p = 0
	q = d
	r = l
	goto a
do:
	ll = m.Env.PyObject_GetAttr(m, e, gw)
	a = m.M
	aD = ll
	goto dp
dr:
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gy {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gy + 1
dP:
	gz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gz {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gz + 1
dQ:
	gA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gA {
		goto a2
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gB
	if gB != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a2:
	a5 = cg
	gC = b + 80
	ci = ch
	gD = 4
	goto ds
du:
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gM {
		goto a3
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gN
	if gN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	gO = 0
	gP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gP {
		U = a6
		aa = d
		ab = gO
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gP + 1
	U = a6
	aa = d
	ab = gO
	goto e
dK:
	cj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gR {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gR + 1
dR:
	gS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gS {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gS + 1
dS:
	gT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gT {
		goto a4
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gU
	if gU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	a7 = cj
	cl = ck
	gV = 2
	gW = b + 80
	goto dL
dM:
	cn = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	co = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g0 + 1
dT:
	g1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g1 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g1 + 1
dU:
	g2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a5:
	a8 = cn
	cp = co
	g4 = b + 80
	g5 = 2
	goto dN
dO:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[3])))
	t = Fn382(m, lz)
	a = m.M
	if t == 0 {
		n = f
		o = 1363
		p = s
		q = d
		r = l
		goto a
	}
	lA = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[27])))
	lB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if g9 == 0 {
		goto dV
	}
	lC = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, l, g8)
	a = m.M
	Z = lC
dW:
	if Z != 0 {
		goto dX
	}
	ha = 0
	aE = f
	aF = ha
	aG = t
	aH = s
	aI = d
	aJ = 1363
	aK = h
	aL = l
	aM = ha
	goto z
dV:
	lD = m.Env.PyObject_GetAttr(m, l, g8)
	a = m.M
	Z = lD
	goto dW
dX:
	lE = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[27])))
	lF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if hc == 0 {
		goto dY
	}
	lG = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, s, hb)
	a = m.M
	an = lG
dZ:
	hd = 1363
	if an == 0 {
		bt = f
		bu = Z
		bv = t
		bw = s
		bx = d
		by = hd
		bz = h
		bA = l
		goto x
	}
	he = 0
	B = Fn572(m, Z, an, he)
	a = m.M
	if B == he {
		cv = f
		bB = Z
		cw = t
		cx = s
		cy = d
		cz = hd
		cA = h
		cB = l
		cC = an
		goto bR
	}
	hf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hf {
		goto a6
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hg
	if hg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a6:
	hh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hh {
		goto a7
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hi
	if hi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a7:
	lI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lJ = m.G17
	if lI != lJ {
		goto d0
	}
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if hj <= 1073741823 {
		goto d1
	}
	ao = B
M:
	lL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lM = m.G43
	if lL == lM {
		goto d2
	}
	hr = b + 80 | 4
	ct = 0
	a9 = t
	hs = -2147483645
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	C = Fn399(m, a9, hr, hs)
	a = m.M
	Fn368(m, ct)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ht {
		goto a8
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hu
	if hu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	hv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hv {
		goto a9
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hw
	if hw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a9:
	if C != 0 {
		goto d4
	}
	n = f
	o = 1363
	p = s
	q = d
	r = l
	goto a
dY:
	lH = m.Env.PyObject_GetAttr(m, s, hb)
	a = m.M
	an = lH
	goto dZ
ba:
	if 1073741823 < cq {
		ao = bn
		goto M
	}
	hm = cq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hm
	if hm != 0 {
		ao = bn
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ao = bn
	goto M
d0:
	hl = m.Env.PyObject_Str(m, B)
	a = m.M
	if hl != 0 {
		goto d5
	}
	aE = f
	aF = B
	aG = t
	aH = s
	aI = d
	aJ = 1363
	aK = h
	aL = l
	aM = 0
	goto z
d1:
	hk = hj + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	cq = hk
	bn = B
	goto ba
d5:
	lK = *(*int32)(unsafe.Add(a, uint32(B)))
	cq = lK
	bn = hl
	goto ba
d2:
	cr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hn + 1
d6:
	ho = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ho {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = ho + 1
d7:
	hp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hp {
		goto bb
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hq
	if hq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	hr = b + 80
	ct = cs
	a9 = cr
	hs = 4
	goto d3
d4:
	Fn368(m, f)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hx {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hx + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	ap = m.Env.PyObject_VectorcallMethod(m, lO, b+80, int32(-2147483646), int32(0))
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hy {
		goto bc
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hz
	if hz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	if ap == 0 {
		n = C
		o = 1364
		p = s
		q = d
		r = l
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hA {
		goto bd
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hB
	if hB != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bd:
	hC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if !(hC <= 1073741823) {
		H = ap
		I = ap
		J = s
		K = d
		L = h
		N = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hC + 1
	H = ap
	I = ap
	J = s
	K = d
	L = h
	N = l
	goto c
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, ib, b, cW, cX, x, cY, b8, b9, cZ, c0, c1, ic, id, c2, ie int32
	var a0, c3, a1, c4, ig, c5, ih, c6, a2, c7, ca, cb, c8, ii, c9, da int32
	var cc, Y, Z, ij, ik, il, im, db, cd, dc, in, a3, dd, io, de, ip int32
	var df, d, e, iq, j, dg, dh, ir, ce, is, au, di, a4, it, iu, iv int32
	var dj, iw, ix, iy, cf, cg, dk, y, iz, iA, a5, ch, dl, dm, dn, do int32
	var aa, av, dp, dq, dr, c, ds, dt, du, dv, dw, dx, ci, dy, dz, iB int32
	var iC, iD, iE, dA, dB, iF, dC, cj, dD, ck, iG, dE, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, a6, a7, a8, iS, cl, H, iT, dF, cm int32
	var dG, cn, dH, iU, ab, dI, dJ, iV, co, iW, aw, dK, dL, iX, iY, iZ int32
	var cp, z, i0, i1, a9, ba, dM, dN, dO, dP, ax, dQ, ac, dR, f, dS int32
	var dT, dU, dV, dW, dX, bb, dY, dZ, d0, bc, d1, d2, d3, d4, d5, i2 int32
	var d6, i3, d7, d8, d9, i4, cq, i5, ay, ea, bd, eb, ec, cr, be, ed int32
	var ee, ef, eg, i6, bf, I, A, i7, eh, i8, i9, ja, jb, jc, cs, ei int32
	var ej, ct, jd, ek, cu, el, je, jf, cv, em, J, en, eo, jg, cw, jh int32
	var az, ep, eq, ji, jj, jk, er, K, es, et, eu, ev, ew, jl, bg, ex int32
	var bh, jm, jn, jo, ey, k, cx, jp, ez, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, jA, bi, cy, jB, eA, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, bj, eB, jN, jO, jP, eC, cz, eD, L, cA, jQ, jR, aA int32
	var eE, eF, eG, eH, jS, jT, aB, eI, eJ, bk, eK, eL, eM, cB, l, cC int32
	var jU, jV, jW, eN, jX, jY, eO, eP, eQ, eR, eS, aC, eT, eU, eV, eW int32
	var eX, jZ, j0, aD, eY, eZ, e0, bl, e1, e2, e3, cD, e4, e5, e6, N int32
	var O, e7, aE, aF, aG, aH, P, Q, R, bm, S, aI, bn, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, n, cE, j1, fh, fi, cF, fj, aJ, fk, cG int32
	var fl, aK, aL, fm, fn, fo, fp, bo, fq, fr, fs, ft, fu, fv, ad, bp int32
	var bq, j2, j3, br, fw, fx, fy, fz, fA, fB, cH, B, fC, bs, j4, bt int32
	var bu, fD, fE, fF, fG, aM, fH, fI, C, j5, j6, bv, bw, fJ, fK, fL int32
	var fM, fN, ae, aN, fO, cI, fP, fQ, fR, fS, fT, j7, fU, j8, fV, j9 int32
	var af, ka, kb, kc, kd, fW, fX, fY, fZ, f0, T, aO, ke, f1, cJ, f2 int32
	var D, f3, ag, f4, kf, kg, cK, f5, f6, f7, f8, cL, cM, f9, kh, cN int32
	var ki, aP, ga, gb, kj, kk, kl, gc, cO, E, km, kn, bx, by, gd, ge int32
	var gf, gg, ah, aQ, gh, gi, aR, gj, gk, gl, gm, gn, gp, gq, gr, aS int32
	var U, bz, ai, bA, gs, gt, gu, bB, gv, gw, bC, gx, gy, gz, o, bD int32
	var ko, gA, gB, cP, gC, aT, gD, cQ, gE, p, cR, q, gF, gG, kp, cS int32
	var kq, aU, gH, gI, kr, ks, kt, cT, F, ku, kv, bE, bF, gJ, gK, gL int32
	var gM, aj, aV, gN, gO, aW, gP, gQ, gR, gS, gT, gU, gV, gW, bG, gX int32
	var gY, gZ, g0, g1, g2, g3, ak, bH, bI, kw, kx, bJ, g4, g5, g6, g7 int32
	var g8, g9, bK, ha, bL, hb, hc, hd, he, hf, hg, bM, hh, hi, hj, bN int32
	var hk, hl, hm, bO, hn, ho, hp, bP, bQ, r, hq, ky, kz, kA, hr, hs int32
	var al, ht, hu, hv, cU, kB, kC, am, hw, hx, hy, bR, hz, hA, hB, g int32
	var h, i, hC, an, ao, ap, aq, ar, as, bS, hD, hE, hF, hG, s, t int32
	var u, v, G, bT, hH, hI, bU, hJ, hK, hL, cV, bV, bW, bX, bY, bZ int32
	var hM, hN, V, W, w, at, X, hO, hP, hQ, hR, hS, hT, b0, hU, hV int32
	var b1, hW, hX, b2, hY, hZ, h0, h1, aX, b3, kD, kE, kF, b4, h2, h3 int32
	var b5, h4, h5, b6, h6, h7, h8, h9, ia, aY, aZ int32
	var kG, kH int64
	_, _, _, _ = iv, j3, kx, kF
	b7 = 0
	ib = m.G0
	b = ib - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cW = 1
	if cW < l2 {
		goto bi
	}
	cX = cW
bj:
	x = m.Env.PyTuple_FromArray(m, l1+4, cX+-1)
	a = m.M
	if x == 0 {
		aY = b
		aZ = b7
		goto g
	}
	cY = m.G1
	kG = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kH
	if l3 == 0 {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto at
	}
	if b8 == 0 {
		goto as
	}
	if l2 == 0 {
		goto bk
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = cZ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
bk:
	c0 = 1
	if l2 < c0 {
		goto bm
	}
	c1 = c0
bn:
	ic = m.G1
	id = Fn2128(m, l3, l1+l2<<2, b+96, b+64, c1, b8, ic+48936)
	a = m.M
	if id < 0 {
		goto at
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c2 != 0 {
		a1 = c2
		goto bo
	}
	ie = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[30])))
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c3 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a1 = a0
bo:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c4 != 0 {
		a2 = c4
		goto bq
	}
	ig = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < c5 {
		goto br
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = c5 + 1
br:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c6
	a2 = c6
bq:
	if 0 < l2 {
		d = a2
		e = a1
		goto h
	}
	c7 = (1 - l2) & 3
	if c7 == 0 {
		cc = l2
		goto bs
	}
	ca = l2
	cb = b + 64 + l2<<2
	c8 = c7
bt:
	ii = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ii == 0 {
		aX = ca
		goto i
	}
	c9 = ca + 1
	da = c8 + -1
	if da != 0 {
		ca = c9
		cb = cb + 4
		c8 = da
		goto bt
	}
	cc = c9
bs:
	if uint32(l2+2) < 3 {
		d = a2
		e = a1
		goto h
	}
	Y = cc
	Z = b + 64 + cc<<2
bu:
	ij = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ij == 0 {
		aX = Y
		goto i
	}
	ik = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if ik != 0 {
		goto bv
	}
	aX = Y + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3 + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b3 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3 + 123923
	kD = m.G10
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, b3+123345, b+32)
	a = m.M
at:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b4 == 0 {
		goto j
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < h2 {
		goto j
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = h3
	if h3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b5 == 0 {
		goto o
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h4 {
		goto o
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h5
	if h5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b6 == 0 {
		goto p
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h6 {
		goto p
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = h7
	if h7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	h8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= h8 {
		goto au
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h9
	if h9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	ia = m.G1
	Fn2018(m, ia+48853, 38, ia+2191)
	a = m.M
	aY = b
	aZ = b7
g:
	m.G0 = aY + 144
	return aZ
bi:
	cX = l2
	goto bj
bw:
	aX = Y + 2
	goto i
bx:
	aX = Y + 3
	goto i
k:
	if V == 0 {
		goto q
	}
	hO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hO {
		goto q
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hP
	if hP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if W == 0 {
		goto r
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hQ {
		goto r
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hR
	if hR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if X == 0 {
		goto s
	}
	hS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hS {
		goto s
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hT
	if hT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+64))
	if b0 == 0 {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hU {
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hV
	if hV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if b1 == 0 {
		goto u
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hW {
		goto u
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hX
	if hX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if b2 == 0 {
		goto v
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hY {
		goto v
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hZ
	if hZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
v:
	h0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= h0 {
		aY = w
		aZ = at
		goto g
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h1
	if h1 != 0 {
		aY = w
		aZ = at
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aY = w
	aZ = at
	goto g
av:
	hM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hM {
		V = bV
		W = bX
		w = b
		at = bY
		X = bZ
		goto k
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hN
	if hN != 0 {
		V = bV
		W = bX
		w = b
		at = bY
		X = bZ
		goto k
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	V = bV
	W = bX
	w = b
	at = bY
	X = bZ
	goto k
b:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bT == 0 {
		goto w
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hH {
		goto w
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hI
	if hI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bU == 0 {
		goto x
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hJ {
		goto x
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hK
	if hK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
x:
	hL = m.G1
	Fn2018(m, hL+48853, G, hL+2191)
	a = m.M
	cV = 0
	if t == cV {
		V = s
		W = u
		w = b
		at = cV
		X = v
		goto k
	}
	bV = s
	bW = t
	bX = u
	bY = cV
	bZ = v
	goto av
y:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bS == 0 {
		goto z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
z:
	if ar == 0 {
		s = an
		t = ao
		u = ap
		v = aq
		G = as
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hF {
		s = an
		t = ao
		u = ap
		v = aq
		G = as
		goto b
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hG
	if hG != 0 {
		s = an
		t = ao
		u = ap
		v = aq
		G = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	s = an
	t = ao
	u = ap
	v = aq
	G = as
	goto b
a:
	hC = 0
	an = hC
	ao = hC
	ap = g
	aq = d
	ar = h
	as = i
	goto y
aw:
	iz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iA = m.G43
	if iz == iA {
		goto by
	}
	aa = 0
	av = y
	dp = b + 100
	dq = -2147483648
bz:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	c = Fn2021(m, av, dp, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if aa == dr {
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ds {
		goto A
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dt
	if dt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto ax
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dw
	dx = 61
	if c != 0 {
		goto bA
	}
	g = 0
	h = dw
	i = dx
	goto a
bB:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto ay
	}
	iw = m.G11
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_GivenExceptionMatches(m, dj, ix)
	a = m.M
	if iy != 0 {
		goto bC
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cf
	g = cf
	h = cf
	i = 61
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 123923
	it = m.G10
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, a4+123345, b)
	a = m.M
	goto j
h:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
bE:
	dh = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[31])))
	ce = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[32])))
	is = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ir, ce, is)
	a = m.M
	if au == 0 {
		goto bB
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = di + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	y = au
	goto aw
as:
	if l2 < 1 {
		goto bD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dc {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dc + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	in = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[30])))
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dd {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dd + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	io = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < de {
		goto bI
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = de + 1
bI:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = df
	d = df
	e = a3
	goto h
bm:
	c1 = l2
	goto bn
bv:
	il = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if il == 0 {
		goto bw
	}
	im = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if im == 0 {
		goto bx
	}
	db = Y + 4
	if db != 1 {
		Y = db
		Z = Z + 16
		goto bu
	}
	d = a2
	e = a1
	goto h
ay:
	cg = Fn2025(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	if cg != 0 {
		y = cg
		goto aw
	}
	dk = 0
	g = dk
	h = dk
	i = 61
	goto a
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
by:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dl {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dl + 1
bJ:
	dm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dm {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto az
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	aa = ch
	av = a5
	dp = b + 96
	dq = 1
	goto bz
bA:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		dz = ci
		goto bL
	}
	dy = ci + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	dz = dy
bL:
	iB = m.G31
	if c == iB {
		goto aA
	}
	iC = m.G30
	if c == iC {
		goto aA
	}
	iD = m.G5
	if c != iD {
		goto bM
	}
aA:
	iE = m.G31
	dC = base.B2i32(c != iE)
	cj = dz
bN:
	if 1073741823 < cj {
		goto aB
	}
	dD = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if dC != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = m.G17
	if ck != iG {
		goto bP
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		r = c
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
	r = c
aC:
	hq = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	kA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hr = 31
	hs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	al = Fn2130(m, b+96, 3, kA+hr, hs<<25>>(uint(hr)%32)+int32(uint32(hs)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	ht = 62
	if al == 0 {
		g = c
		h = r
		i = ht
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hu {
		goto aD
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hv
	if hv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	kB = m.G6
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	am = Fn2021(m, kC, b+80, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	hw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hw {
		goto aE
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hx
	if hx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hy
	if am == hy {
		g = c
		h = cU
		i = ht
		goto a
	}
	bR = 0
	Fn2055(m, am, bR, bR, bR)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hz {
		goto aF
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hA
	if hA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hB
	s = bR
	t = hB
	u = c
	v = d
	G = 62
	goto b
bM:
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dB < dA {
		g = c
		h = dA
		i = dx
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = base.B2i32(dB == 0)
	cj = iF
	goto bN
bO:
	a7 = b + 100
	a8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	cl = iS
bQ:
	H = *(*int32)(unsafe.Add(a, uint32(cl)))
	if H == 0 {
		goto bR
	}
	iT = m.G5
	if H != iT {
		goto bS
	}
bR:
	dF = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if dF != 0 {
		cl = dF
		goto bQ
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	ab = cm
bT:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	dJ = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[31])))
	co = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[35])))
	iW = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iV, co, iW)
	a = m.M
	if aw == dI {
		goto bU
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dK + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	z = aw
bW:
	i0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i1 = m.G43
	if i0 == i1 {
		goto bX
	}
	ax = z
	dQ = -2147483647
	ac = 0
	dR = a7
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	f = Fn2021(m, ax, dR, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	if ac == 0 {
		goto B
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto aG
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dW
	if f == dW {
		goto bZ
	}
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == dX {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc == d0 {
		goto D
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d1 {
		goto D
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d2
	if d2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if ab == d3 {
		goto E
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d4 {
		goto E
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5
	if d5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	i2 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < d6 {
		goto b0
	}
	i3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i3))) = d6 + 1
b0:
	d7 = m.G5
	if c != d7 {
		af = d7
		goto aH
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d8
	d9 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[31])))
	cq = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[36])))
	i5 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, i4, cq, i5)
	a = m.M
	if ay == d8 {
		goto b1
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	C = ay
b3:
	j5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j6 = m.G43
	if j5 == j6 {
		goto b4
	}
	fN = -2147483647
	ae = 0
	aN = C
	fO = a7
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	cI = Fn2021(m, aN, fO, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cI
	if ae == 0 {
		goto F
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fP {
		goto F
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ
	if fQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fR {
		goto aI
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fS
	if fS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fT = m.G5
	if cI != 0 {
		goto b6
	}
	s = fT
	t = f
	u = fT
	v = d
	G = 79
	goto b
bP:
	iH = m.G36
	if ck != iH {
		goto b7
	}
	iI = m.G36
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+44))
	iK = m.T0[iJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a6 = iK
aJ:
	if a6 != 0 {
		r = a6
		goto aC
	}
	g = c
	h = 0
	i = 62
	goto a
b7:
	iL = m.G35
	if ck == iL {
		iM = m.G35
		iN = *(*int32)(unsafe.Add(a, uint32(iM)+44))
		iO = m.T0[iN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		a6 = iO
		goto aJ
	}
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[37])))
	iR = m.Env.PyObject_Format(m, c, iQ)
	a = m.M
	a6 = iR
	goto aJ
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dG + 1
b8:
	cn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	dH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dH {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dH + 1
b9:
	iU = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	ab = iU
	goto bT
aH:
	ka = m.G31
	if d == ka {
		goto aK
	}
	kb = m.G30
	if d == kb {
		goto aK
	}
	kc = m.G5
	if d != kc {
		goto ca
	}
aK:
	kd = m.G31
	fY = base.B2i32(d == kd)
cb:
	if fY == 0 {
		goto cc
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		D = d
		goto cd
	}
	f0 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	f1 = d
	cJ = f0
ce:
	if 1073741823 < cJ {
		goto aL
	}
	f2 = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	D = f1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f3 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f3 + 1
cf:
	ag = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	f4 = 83
	if ag != 0 {
		goto cg
	}
	aS = D
	U = f
	bz = f4
G:
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	if U == bA {
		goto H
	}
	gs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gs {
		goto H
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gt
	if gt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gu
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB == gu {
		goto I
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gv {
		goto I
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gw
	if gw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bC == 0 {
		goto J
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gx {
		goto J
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gy
	if gy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
J:
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	o = *(*int32)(unsafe.Add(a, uint32(gz)))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(gz))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	if o == bD {
		goto ch
	}
	ko = m.G5
	if o != ko {
		goto ci
	}
ch:
	if o == 0 {
		goto K
	}
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto K
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	gE = 0
	p = gE
	cR = bD
	q = gE
cj:
	Fn2019(m, ai, b+120, b+124, b+128)
	a = m.M
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gF
	gG = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[31])))
	cS = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[38])))
	kq = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cS, kq)
	a = m.M
	if aU == gF {
		goto ck
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gH {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gH + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	F = aU
cm:
	ku = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kv = m.G43
	if ku == kv {
		goto cn
	}
	aj = 0
	aV = F
	gN = a7
	gO = -2147483647
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	aW = Fn2021(m, aV, gN, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	if aj == 0 {
		goto L
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto L
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gR {
		goto aM
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gS
	if gS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aM:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gT
	if aW == gT {
		goto M
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gU {
		goto aN
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gV
	if gV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aN:
	gW = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = cR
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gX
	if bG == gX {
		goto N
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gY {
		goto N
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gZ
	if gZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
N:
	if q == 0 {
		goto O
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g0 {
		goto O
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g1
	if g1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if p == 0 {
		goto P
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g2 {
		goto P
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	if g3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bI == 0 {
		goto aO
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if kw == ak {
		goto aO
	}
	kx = m.Env.PyException_SetTraceback(m, bI, ak)
	a = m.M
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = bI
	if bJ == 0 {
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g4 {
		goto Q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g5
	if g5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Q:
	if bH == 0 {
		goto R
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g6 {
		goto R
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g7
	if g7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	if ak == 0 {
		goto S
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g8 {
		goto S
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = g9
	if g9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
S:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	an = af
	ao = f
	ap = c
	aq = aS
	ar = bK
	as = bz
	goto y
e:
	fC = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(fC)))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(fC))) = j4
	bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bs == 0 {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	if bu == 0 {
		goto U
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fF {
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fG
	if fG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
U:
	aM = 0
	if bt == aM {
		g = c
		h = aM
		i = B
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fH {
		g = c
		h = aM
		i = B
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fI
	if fI != 0 {
		g = c
		h = aM
		i = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	g = c
	h = aM
	i = B
	goto a
l:
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	if S == bn {
		goto V
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto V
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	if R == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if Q == 0 {
		goto X
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fc {
		goto X
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fd
	if fd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	if P == 0 {
		goto Y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	fg = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	n = *(*int32)(unsafe.Add(a, uint32(fg)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(fg))) = cE
	if n == cE {
		goto cp
	}
	j1 = m.G5
	if n != j1 {
		goto cq
	}
cp:
	if n == 0 {
		goto Z
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto Z
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fi
	if fi != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	fl = 0
	aK = fl
	aL = fl
	fm = cE
cr:
	Fn2019(m, aI, b+92, b+88, b+84)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fn {
		goto aP
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fo
	if fo != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	fp = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fm
	if bo == 0 {
		goto aa
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fq {
		goto aa
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fr
	if fr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aa:
	if aL == 0 {
		goto ab
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fs {
		goto ab
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ft
	if ft != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ab:
	if aK == 0 {
		goto ac
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fu {
		goto ac
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fv
	if fv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bq == 0 {
		goto aQ
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if j2 == ad {
		goto aQ
	}
	j3 = m.Env.PyException_SetTraceback(m, bq, ad)
	a = m.M
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = bq
	if br == 0 {
		goto ad
	}
	fw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fw {
		goto ad
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fx
	if fx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ad:
	if bp == 0 {
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fy {
		goto ae
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fz
	if fz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ae:
	if ad == 0 {
		goto af
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
af:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH
	B = bm
	goto e
f:
	P = 0
	Q = aE
	R = aF
	bm = aG
	S = aH
	goto l
c:
	e7 = 0
	aE = N
	aF = e7
	aG = O
	aH = e7
	goto f
aR:
	N = 0
	O = 67
	goto c
aS:
	e6 = 0
	aE = e6
	aF = e6
	aG = ex
	aH = bg
	goto f
aT:
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	N = 0
	O = e5
	goto c
ag:
	cC = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	eN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	jX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eP = 25
	eQ = 31
	eR = 2
	eS = 7
	aC = Fn2130(m, b+96, 5, jX+jY+63, eO<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eO)>>(uint(eR)%32))&eS|(eN<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eN)>>(uint(eR)%32))&eS))
	a = m.M
	if aC != 0 {
		goto cs
	}
	aE = l
	aF = k
	aG = ex
	aH = bg
	goto f
ah:
	cA = 73
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[42])))
	aA = m.Env.PyUnicode_Concat(m, jR, L)
	a = m.M
	if aA != 0 {
		goto ct
	}
	eE = 0
	aE = eE
	aF = eE
	aG = cA
	aH = L
	goto f
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aU
	}
	jN = m.G11
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, eB, jO)
	a = m.M
	if jP != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eC = m.G5
	s = eC
	t = f
	u = eC
	v = d
	G = 79
	goto b
d:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cr
	be = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if be == cr {
		goto ai
	}
	ed = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ed {
		goto ai
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ee
	if ee != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ai:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	i6 = m.G3
	bf = 65
	if eg == ef {
		B = bf
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	A = *(*int32)(unsafe.Add(a, uint32(i6)))
	if I == A {
		goto aj
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(i7)+84))
	if eh&67108864 == 0 {
		goto cv
	}
	i8 = Fn2026(m, I, A)
	a = m.M
	cv = i8
aV:
	if cv == 0 {
		B = bf
		goto e
	}
aj:
	em = m.G1
	Fn2018(m, em+48853, 65, em+2191)
	a = m.M
	Fn2019(m, a8, b+140, b+136, b+132)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = en + 1
cw:
	eo = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[31])))
	cw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[43])))
	jh = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cw, jh)
	a = m.M
	if az == 0 {
		goto cx
	}
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ep {
		K = az
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ep + 1
	K = az
aW:
	es = 0
	et = m.Env.PySequence_Contains(m, K, e)
	a = m.M
	if es <= et {
		goto cy
	}
	eu = 0
	P = K
	Q = es
	R = eu
	bm = 67
	S = eu
	goto l
bU:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cz
	}
	iX = m.G11
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_GivenExceptionMatches(m, dL, iY)
	a = m.M
	if iZ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	cp = Fn2025(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	if cp == 0 {
		goto d
	}
	z = cp
	goto bW
bX:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dM + 1
cA:
	dN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dN {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dN + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto aX
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	ax = ba
	dQ = 2
	ac = a9
	dR = b + 96
	goto bY
bZ:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bd == 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eb {
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ec
	if ec != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto d
cv:
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if -1 < ja {
		goto m
	}
	if -1 < eh {
		goto m
	}
	jb = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if jb&1073741824 == 0 {
		goto m
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if jc&64 == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if cs == 0 {
		goto cC
	}
	ei = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if ei < 1 {
		B = bf
		goto e
	}
	ej = ei
	ct = cs + 16
cD:
	jd = *(*int32)(unsafe.Add(a, uint32(ct)))
	if jd == A {
		goto aj
	}
	ek = ej + -1
	if ek == 0 {
		B = bf
		goto e
	}
	ej = ek
	ct = ct + 4
	goto cD
m:
	jf = m.Env.PyErr_GivenExceptionMatches(m, I, A)
	a = m.M
	cv = jf
	goto aV
cC:
	cu = I
cE:
	if cu == 0 {
		goto cF
	}
	el = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if el != A {
		cu = el
		goto cE
	}
	goto aj
cF:
	je = m.G14
	cv = base.B2i32(A == je)
	goto aV
cx:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cG
	}
	ji = m.G11
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eq, jj)
	a = m.M
	if jk == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	er = Fn2025(m, cw)
	a = m.M
	if er == 0 {
		goto aR
	}
	K = er
	goto aW
cy:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto aY
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aY:
	if et != 1 {
		goto cH
	}
	jl = m.G1
	bg = 0
	ex = 69
	bh = m.Env.PyObject_Repr(m, e)
	a = m.M
	if bh == bg {
		goto aS
	}
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[37])))
	jn = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	jo = m.G17
	if jn == jo {
		k = bh
		goto cI
	}
	ey = Fn2129(m, bh, jm)
	a = m.M
	if ey == 0 {
		goto aS
	}
	k = ey
cI:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jp = m.G17
	if cx != jp {
		goto cJ
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		l = e
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ez + 1
	l = e
	goto ag
cH:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jB = m.G17
	if cy != jB {
		goto cK
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eA {
		L = e
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eA + 1
	L = e
	goto ah
cJ:
	jq = m.G36
	if cx != jq {
		goto cL
	}
	jr = m.G36
	js = *(*int32)(unsafe.Add(a, uint32(jr)+44))
	jt = m.T0[js].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bi = jt
aZ:
	if bi != 0 {
		l = bi
		goto ag
	}
	aE = 0
	aF = k
	aG = 70
	aH = bg
	goto f
cL:
	ju = m.G35
	if cx == ju {
		jv = m.G35
		jw = *(*int32)(unsafe.Add(a, uint32(jv)+44))
		jx = m.T0[jw].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bi = jx
		goto aZ
	}
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[37])))
	jA = m.Env.PyObject_Format(m, e, jz)
	a = m.M
	bi = jA
	goto aZ
cK:
	jC = m.G36
	if cy != jC {
		goto cM
	}
	jD = m.G36
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+44))
	jF = m.T0[jE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bj = jF
a0:
	if bj != 0 {
		L = bj
		goto ah
	}
	N = 0
	O = 73
	goto c
cM:
	jG = m.G35
	if cy == jG {
		jH = m.G35
		jI = *(*int32)(unsafe.Add(a, uint32(jH)+44))
		jJ = m.T0[jI].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bj = jJ
		goto a0
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[37])))
	jM = m.Env.PyObject_Format(m, e, jL)
	a = m.M
	bj = jM
	goto a0
aU:
	cz = Fn2025(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	eD = m.G5
	if cz != 0 {
		C = cz
		goto b3
	}
	s = eD
	t = f
	u = eD
	v = d
	G = 79
	goto b
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
ct:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto a1
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	jS = m.G48
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	aB = Fn2021(m, jT, b+100, -2147483647)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eI {
		goto a2
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eJ
	if eJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a2:
	if aB == 0 {
		N = eH
		O = cA
		goto c
	}
	bk = 0
	Fn2055(m, aB, bk, bk, J)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eK {
		N = bk
		O = cA
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eL
	eM = 73
	cB = 0
	if eL != 0 {
		P = cB
		Q = bk
		R = cB
		bm = eM
		S = cB
		goto l
	}
	e4 = aB
	e5 = eM
	goto aT
cs:
	eT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eT {
		goto a3
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eU
	if eU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a3:
	eV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eV {
		goto a4
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eW
	if eW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a4:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	jZ = m.G48
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	aD = Fn2021(m, j0, b+80, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eY {
		goto a5
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eZ
	if eZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a5:
	e0 = 68
	if aD == 0 {
		N = eX
		O = e0
		goto c
	}
	bl = 0
	Fn2055(m, aD, bl, bl, J)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		N = bl
		O = e0
		goto c
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2
	e3 = 68
	cD = 0
	if e2 != 0 {
		P = cD
		Q = bl
		R = cD
		bm = e3
		S = cD
		goto l
	}
	e4 = aD
	e5 = e3
	goto aT
cq:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fj {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fj + 1
cN:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aJ != 0 {
		goto cO
	}
	cG = 0
a6:
	aK = cG
	aL = cF
	fm = n
	goto cr
cO:
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fk {
		cG = aJ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fk + 1
	cG = aJ
	goto a6
b4:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fJ + 1
cP:
	fK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fK + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		goto a7
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a7:
	fN = 2
	ae = bv
	aN = bw
	fO = b + 96
	goto b5
b6:
	j7 = m.G5
	fU = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < fU {
		goto a8
	}
	j8 = m.G5
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = fV
	if fV != 0 {
		goto a8
	}
	j9 = m.G5
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	af = cI
	goto aH
n:
	an = af
	ao = f
	ap = c
	aq = bP
	ar = bQ
	as = 85
	goto y
ca:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fW <= fX {
		fY = fX
		goto cb
	}
	aS = d
	U = fW
	bz = 82
	goto G
cc:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		aS = d
		U = 0
		bz = 82
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T)))
	if aO < 1073741824 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
ak:
	ke = *(*int32)(unsafe.Add(a, uint32(d)))
	f1 = T
	cJ = ke
	goto ce
cR:
	*(*int32)(unsafe.Add(a, uint32(T))) = aO + 1
	if aO == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto ak
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iq
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	cK = m.Env.PyObject_VectorcallMethod(m, kg, b+96, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto a9
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a9:
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f7 {
		goto ba
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f8
	if f8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ba:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	if cK == cL {
		aS = D
		U = cL
		bz = f4
		goto G
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cM
	f9 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[31])))
	cN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[38])))
	ki = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cN, ki)
	a = m.M
	if aP == cM {
		goto cS
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ga {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ga + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	E = aP
cU:
	km = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kn = m.G43
	if km == kn {
		goto cV
	}
	ah = 0
	aQ = E
	gh = -2147483647
	gi = a7
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	aR = Fn2021(m, aQ, gi, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	if ah == 0 {
		goto al
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gj {
		goto al
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gk
	if gk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gm {
		goto bb
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gn
	if gn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bb:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gp
	if aR == gp {
		bP = D
		bQ = gl
		goto n
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gq {
		goto bc
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gr
	if gr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bV = af
	bW = f
	bX = c
	bY = cK
	bZ = D
	goto av
cS:
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto bd
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, gb, kk)
	a = m.M
	if kl != 0 {
		goto cX
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gc
	bP = D
	bQ = gc
	goto n
bd:
	cO = Fn2025(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	if cO != 0 {
		E = cO
		goto cU
	}
	bP = D
	bQ = 0
	goto n
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cV:
	bx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gd + 1
cY:
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ge + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto be
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gg
	if gg != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	ah = bx
	aQ = by
	gh = 2
	gi = b + 96
	goto cW
ci:
	cP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gC {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gC + 1
c0:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aT != 0 {
		goto c1
	}
	cQ = 0
bf:
	p = cQ
	cR = o
	q = cP
	goto cj
c1:
	gD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gD {
		cQ = aT
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gD + 1
	cQ = aT
	goto bf
M:
	ha = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = cR
	if bL == 0 {
		goto am
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hb {
		goto am
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hc
	if hc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
am:
	if q == 0 {
		goto an
	}
	hd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hd {
		goto an
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = he
	if he != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if p == 0 {
		goto ao
	}
	hf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hf {
		goto ao
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hg
	if hg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bM == 0 {
		goto ap
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hh {
		goto ap
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hi
	if hi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ap:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hj
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bN == hj {
		goto aq
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hk {
		goto aq
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hl
	if hl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aq:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hm
	bO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bO == hm {
		goto ar
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hn {
		goto ar
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ho
	if ho != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ar:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hp
	bP = aS
	bQ = hp
	goto n
ck:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto bg
	}
	kr = m.G11
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, gI, ks)
	a = m.M
	if kt != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto M
bg:
	cT = Fn2025(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cT
	if cT == 0 {
		goto M
	}
	F = cT
	goto cm
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
cn:
	bE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gJ + 1
c3:
	gK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gK {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gK + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	gL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gL {
		goto bh
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gM
	if gM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bh:
	aj = bE
	aV = bF
	gN = b + 96
	gO = 2
	goto co
}
func Fn7121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, gU, b, c, gV, gW, gX, cC, cD, cE, gY, bI, gZ, ao, cF, cG int32
	var g0, g1, g2, g3, bJ, g4, aS, S, ap, cH, aq, g5, cI, g6, g7, g8 int32
	var g9, ha, cJ, cK, aT, ar, T, cL, as, hb, cM, hc, hd, he, hf, hg int32
	var cN, cO, cP, cQ, hh, hi, hj, hk, F, hl, hm, hn, ho, cR, cS, hp int32
	var cT, cU, hq, hr, hs, cV, ht, hu, y, hv, hw, aU, bK, cW, cX, cY int32
	var cZ, at, c0, U, c1, hx, n, c2, c3, c4, c5, hy, hz, aV, hA, c6 int32
	var c7, bL, c8, c9, da, hB, au, aW, aX, o, aY, db, av, bM, aZ, V int32
	var aw, dc, dd, de, hC, a0, df, dg, hD, hE, hF, p, dh, W, di, ax int32
	var hG, dj, hH, hI, hJ, hK, hL, hM, hN, X, ay, dk, dl, bN, bO, dm int32
	var dn, z, a1, G, a2, hO, k, do, dp, dq, dr, bP, hP, bQ, hQ, bR int32
	var ds, dt, du, dv, bS, hR, bT, dw, dx, Y, az, dy, dz, dA, hS, a3 int32
	var dB, dC, dD, dE, Z, dF, aA, hT, dG, hU, hV, hW, hX, hY, hZ, bU int32
	var bV, a4, dH, dI, bW, dJ, h0, aB, h1, a5, dK, dL, h2, dM, dN, dO int32
	var dP, h3, h4, dQ, dR, dS, a6, bX, bY, bZ, b0, h5, h6, h7, h8, h9 int32
	var d, e, j, b1, ia, ib, ic, id, ie, a7, ig, ih, b2, ii, ij, q int32
	var ik, il, a8, a9, dT, dU, dV, dW, aC, b3, dX, dY, im, in, H, dZ int32
	var I, d0, d1, d2, d3, d4, io, ip, A, iq, ir, r, is, it, ba, b4 int32
	var d5, d6, d7, d8, aD, d9, b5, ea, aE, eb, ec, ed, ee, ef, eg, eh int32
	var b6, b7, ei, iu, s, iv, iw, bb, bc, ej, ek, el, em, aF, b8, en int32
	var eo, ep, aa, eq, er, ix, iy, es, et, eu, ev, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, b9, ew, ex, iK, iL, bd, B, ca, cb, aG int32
	var ey, ez, eA, be, eB, eC, eD, bf, eE, eF, eG, iM, eH, iN, eI, iO int32
	var J, ab, cc, cd, ce, iP, eJ, eK, cf, cg, ch, aH, t, eL, eM, eN int32
	var eO, iQ, iR, iS, iT, iU, ci, eP, eQ, iV, cj, iW, iX, iY, iZ, i0 int32
	var eR, i1, i2, i3, i4, K, eS, eT, eU, eV, eW, eX, C, ck, i5, i6 int32
	var i7, L, bg, bh, eY, bi, i8, bj, bk, eZ, e0, e1, e2, e3, e4, ac int32
	var bl, bm, i9, ja, bn, e5, e6, e7, e8, e9, fa, ad, bo, cl, jb, jc int32
	var jd, je, ae, jf, jg, jh, af, fb, fc, fd, ji, jj, bp, jk, fe, jl int32
	var u, ff, jm, jn, bq, br, fg, fh, fi, fj, aI, fk, cm, fl, jo, jp int32
	var N, fm, D, fn, fo, fp, fq, jq, fr, jr, aJ, js, jt, v, ju, jv int32
	var bs, cn, fs, ft, fu, fv, aK, fw, fx, co, aL, fy, fz, fA, fB, fC int32
	var fD, fE, cp, cq, fF, jw, w, jx, jy, bt, bu, fG, fH, fI, fJ, fK int32
	var aM, fL, cr, fM, ag, fN, fO, jz, fP, fQ, fR, fS, cs, fT, fU, jA int32
	var aN, fV, fW, fX, bv, fY, fZ, f0, bw, f1, f2, f3, O, jB, f4, jC int32
	var f5, jD, jE, jF, jG, jH, ct, jI, f6, f7, cu, cv, cw, aO, bx, l int32
	var f8, f9, ga, gb, jJ, jK, jL, jM, jN, cx, gc, gd, ge, jO, cy, jP int32
	var jQ, jR, jS, jT, jU, gf, jV, jW, jX, jY, P, gg, gh, jZ, gi, gj int32
	var gk, gl, j0, j1, j2, j3, j4, gm, gn, j5, cz, j6, aP, gp, gq, j7 int32
	var j8, j9, ka, cA, kb, E, kc, kd, by, bz, gr, gs, gt, gu, gv, aQ int32
	var ah, gw, gx, ai, gy, gz, gA, gB, ke, gC, gD, gE, kf, bA, gF, gG int32
	var cB, gH, gI, gJ, gK, kg, g, h, i, gL, bB, bC, bD, bE, gM, gN int32
	var Q, aj, x, ak, al, bF, gO, gP, bG, gQ, gR, kh, ki, aR, bH, R int32
	var kj, am, an int32
	var gS, gT int64
	_, _ = h9, ja
	f = 0
	gU = m.G0
	b = gU - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gV {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	case 3:
		goto a3
	case 4:
		goto a4
	case 5:
		goto a5
	case 6:
		goto a6
	default:
		am = b
		an = f
	}
f:
	m.G0 = am + 80
	return an
d:
	kj = *(*int32)(unsafe.Add(a, uint32(R)+76))
	am = R
	an = kj
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = -1
	Fn6845(m, aR)
	a = m.M
	R = bH
	goto d
e:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if bF == 0 {
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gO {
		goto n
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gP
	if gP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
n:
	bG = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if bG == 0 {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gQ {
		goto o
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gR
	if gR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
o:
	kh = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if kh == 0 {
		aR = Q
		bH = x
		goto h
	}
	Fn7095(m, 1)
	a = m.M
	ki = m.G1
	Fn6832(m, ki+81587, ak, al)
	a = m.M
	aR = Q
	bH = x
	goto h
T:
	gM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gM {
		Q = l0
		aj = bB
		x = b
		ak = bD
		al = bE
		goto e
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gN
	if gN != 0 {
		Q = l0
		aj = bB
		x = b
		ak = bD
		al = bE
		goto e
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	Q = l0
	aj = bB
	x = b
	ak = bD
	al = bE
	goto e
b:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gL == 0 {
		Q = l0
		aj = g
		x = b
		ak = h
		al = i
		goto e
	}
	bB = g
	bC = gL
	bD = h
	bE = i
	goto T
g:
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < gK {
		aR = l0
		bH = b
		goto h
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = gK + 1
	aR = l0
	bH = b
	goto h
i:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j4 != 0 {
		goto g
	}
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm
	gn = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[45])))
	cz = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[46])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cz, j6)
	a = m.M
	if aP == gm {
		goto a7
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gp + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	E = aP
a9:
	kc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kd = m.G43
	if kc == kd {
		goto ba
	}
	gv = b + 20
	aQ = E
	ah = 0
	gw = -2147483648
bb:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = Fn6824(m, aQ, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ah == gx {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto p
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gA {
		goto U
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gB
	if gB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ke = m.G1
	if ai != 0 {
		goto bc
	}
	g = l1
	h = 229
	i = ke + 1506
	goto b
bd:
	Fn6787(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn6787(m, cv)
	a = m.M
	Fn6787(m, cw)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn7099(m, l1, j1, j2, j3)
	a = m.M
	goto i
V:
	gk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gk {
		goto W
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gl
	if gl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	j0 = m.G1
	g = l1
	h = 225
	i = j0 + 1506
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	gg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gg {
		goto X
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gh
	if gh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jZ = m.G1
	if P != 0 {
		goto be
	}
	g = l1
	h = 225
	i = jZ + 1506
	goto b
bf:
	jT = m.G1
	jU = m.Env.Py_EnterRecursiveCall(m, jT+19374)
	a = m.M
	if jU != 0 {
		goto Y
	}
	gf = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, O, f4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gf != 0 {
		P = gf
		goto q
	}
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		goto Y
	}
	jW = m.G1
	jX = m.G12
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+55649)
	a = m.M
Y:
	P = 0
	goto q
r:
	Fn6787(m, ct)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6787(m, jI)
	a = m.M
	f6 = 0
	Fn6787(m, f6)
	a = m.M
	f7 = m.G1
	Fn6832(m, f7+81565, 226, f7+1506)
	a = m.M
	Fn7094(m, l1, b+72, b+64, b+68)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cw
	aO = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aO == f6 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = Fn6872(m, bx, aO, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	f8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f8 {
		goto Z
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f9
	if f9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ga {
		goto aa
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gb
	if gb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aa:
	if l == 0 {
		goto s
	}
	jJ = m.G31
	if l == jJ {
		goto ab
	}
	jK = m.G30
	if l == jK {
		goto ab
	}
	jL = m.G5
	if l != jL {
		goto bg
	}
ab:
	jM = m.G31
	cx = base.B2i32(l == jM)
bh:
	gc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gc {
		goto ac
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	if gd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ge
	if cx < ge {
		goto s
	}
	if cx != 0 {
		goto bd
	}
	jO = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6863(m, jO, cu, cv, cw)
	a = m.M
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
s:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn7099(m, l1, jP, jQ, jR)
	a = m.M
	jS = m.G1
	g = l1
	h = 225
	i = jS + 1506
	goto b
bi:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jH
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	R = b
	goto d
ad:
	if aN == 0 {
		goto t
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fV {
		goto t
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW
	if fW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv == fX {
		goto u
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fY {
		goto u
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fZ
	if fZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
u:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bw == f0 {
		goto v
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f1 {
		goto v
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f2
	if f2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == f3 {
		goto i
	}
	jB = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[47])))
	jC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(jC)+64))
	if f5 != 0 {
		goto bf
	}
	jD = m.Env.PyObject_Call(m, O, f4, int32(0))
	a = m.M
	P = jD
	goto q
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	fd = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[48])))
	bp = Fn7123(m, ji, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	if bp != 0 {
		goto bj
	}
	Q = l0
	aj = l1
	x = b
	ak = 223
	al = fd + 1506
	goto e
w:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7099(m, bo, jb, jc, jd)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6787(m, je)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6787(m, jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	jg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6787(m, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	jh = m.G1
	g = bo
	h = cl
	i = jh + 1506
	goto b
k:
	eY = *(*int32)(unsafe.Add(a, uint32(L)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(eY)))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(eY))) = i8
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bi == 0 {
		goto x
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eZ {
		goto x
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e0
	if e0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bk == 0 {
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e1 {
		goto y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e2
	if e2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
y:
	if bj == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e3 {
		goto z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e4
	if e4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bm == 0 {
		goto af
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if i9 == ac {
		goto af
	}
	ja = m.Env.PyException_SetTraceback(m, bm, ac)
	a = m.M
af:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = bm
	if bn == 0 {
		goto A
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e5 {
		goto A
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e6
	if e6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
A:
	if bl == 0 {
		goto B
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e7 {
		goto B
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e8
	if e8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e9 {
		goto C
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fa
	if fa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	g = L
	h = bg
	i = bh
	goto b
bk:
	Fn6787(m, cf)
	a = m.M
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	Fn6787(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	Fn6787(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7099(m, J, i5, i6, i7)
	a = m.M
	L = J
	bg = cd
	bh = ce
	goto k
c:
	bo = C
	cl = 225
	goto w
ag:
	eW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eW {
		C = j
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eX
	if eX != 0 {
		C = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	C = j
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	eS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eS {
		goto ah
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eT
	if eT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	if K == 0 {
		C = bd
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eU {
		goto ai
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eV
	if eV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	L = bd
	bg = ca
	bh = cb
	goto k
bl:
	iZ = m.G1
	i0 = m.Env.Py_EnterRecursiveCall(m, iZ+19374)
	a = m.M
	if i0 != 0 {
		goto aj
	}
	eR = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, B, eH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eR != 0 {
		K = eR
		goto D
	}
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 != 0 {
		goto aj
	}
	i2 = m.G1
	i3 = m.G12
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	m.Env.PyErr_SetString(m, i4, i2+55649)
	a = m.M
aj:
	K = 0
	goto D
E:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6787(m, iP)
	a = m.M
	Fn6787(m, cc)
	a = m.M
	eJ = 0
	Fn6787(m, eJ)
	a = m.M
	eK = m.G1
	Fn6832(m, eK+81565, 226, eK+1506)
	a = m.M
	Fn7094(m, J, b+68, b+64, b+72)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ch
	aH = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aH == eJ {
		goto F
	}
	t = Fn6872(m, ab, aH, 0)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto ak
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eM
	if eM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eN {
		goto al
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eO
	if eO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
al:
	if t == 0 {
		goto F
	}
	iQ = m.G31
	if t == iQ {
		goto am
	}
	iR = m.G30
	if t == iR {
		goto am
	}
	iS = m.G5
	if t != iS {
		goto bm
	}
am:
	iT = m.G31
	ci = base.B2i32(t == iT)
bn:
	eP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eP {
		goto an
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eQ
	if eQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	if ci < 0 {
		goto F
	}
	if ci != 0 {
		goto bk
	}
	iV = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6863(m, iV, cf, cg, ch)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
F:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7099(m, J, iW, iX, iY)
	a = m.M
	bo = J
	cl = 225
	goto w
ao:
	if aG == 0 {
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ey {
		goto G
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ez
	if ez != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eA
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if be == eA {
		goto H
	}
	eB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eB {
		goto H
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eC
	if eC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
H:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eD
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bf == eD {
		goto I
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eE {
		goto I
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF
	if eF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
I:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eG
	if B == eG {
		L = bd
		bg = ca
		bh = cb
		goto k
	}
	iM = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[47])))
	iN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iN)+64))
	if eI != 0 {
		goto bl
	}
	iO = m.Env.PyObject_Call(m, B, eH, int32(0))
	a = m.M
	K = iO
	goto D
a:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	ia = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6787(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	Fn6787(m, e)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6787(m, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	Fn7122(m, j, b+56, b+44, b+40)
	a = m.M
	Fn7094(m, j, b+60, b+48, b+52)
	a = m.M
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[48])))
	a7 = Fn7123(m, id, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	if a7 != 0 {
		goto bo
	}
	bo = j
	cl = 223
	goto w
J:
	h5 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h5
	h6 = m.G1
	h7 = m.G10
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+30297, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	d = bX
	e = bY
	goto a
ap:
	bX = 219
	bY = k
	bZ = bQ
	b0 = b + 64
	goto J
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	if a4 == 0 {
		goto L
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dH {
		goto L
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dI
	if dI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dJ {
		aB = bW
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dJ + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = h0
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bV
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a5 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dK {
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dL
	if dL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	h2 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[49])))
	if dM == 0 {
		goto bq
	}
	dN = m.G1
	dO = dM + -1
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[49]))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(dN+948980+dO<<2+2488)))
	m.Env.X_Py_NewReference(m, dP)
	a = m.M
	a6 = dP
br:
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aB
	m.Env.PyObject_GC_Track(m, a6)
	a = m.M
	am = b
	an = a6
	goto f
l:
	db = l2
	av = aW
	bM = aX
	aZ = aY
m:
	switch av {
	case 0:
		goto bs
	case 1:
		goto bt
	case 2:
		goto bu
	default:
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dD {
		goto aq
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dE
	if dE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	av = 0
	goto m
ar:
	hv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hw = m.G43
	if hv == hw {
		goto bv
	}
	at = y
	c0 = b + 20
	U = 0
	c1 = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hx
	n = Fn6824(m, at, c0, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if U == 0 {
		goto N
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto N
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto as
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hy = m.G1
	if n != 0 {
		goto bx
	}
	g = l1
	h = 215
	i = hy + 1506
	goto b
by:
	aW = 2
	aX = cO
	o = cP
	aY = f
	goto l
bz:
	cV = m.G1
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, cV+34428)
	a = m.M
	g = l1
	h = cC
	i = cV + 1506
	goto b
a6:
	hs = m.G1
	if l2 != 0 {
		goto g
	}
	g = l1
	h = 229
	i = hs + 1506
	goto b
a5:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	hl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = gT
	hn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hn
	cR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hp
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	cT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = F
	cU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cU
	hq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hr
	if l2 != 0 {
		bd = l1
		B = cT
		ca = cR
		cb = cS
		aG = cU
		goto ao
	}
	J = l1
	ab = cT
	cc = F
	cd = cR
	ce = cS
	goto E
a4:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = gS
	hi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi
	if l2 != 0 {
		aN = cQ
		goto ad
	}
	ct = 0
	goto r
a3:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	if l2 != 0 {
		goto by
	}
	d = 221
	e = 0
	goto a
a2:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	if l2 != 0 {
		goto bA
	}
	ar = 219
	T = 0
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cL == T {
		d = ar
		e = T
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if as == 0 {
		d = ar
		e = T
		goto a
	}
	hb = m.G63
	cM = *(*int32)(unsafe.Add(a, uint32(hb)))
	if as == cM {
		goto bB
	}
	hc = m.G22
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.G29
	if as == hd {
		d = ar
		e = T
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	if as == hf {
		d = ar
		e = T
		goto a
	}
	hg = Fn6869(m, as, cM)
	a = m.M
	if hg == 0 {
		d = ar
		e = T
		goto a
	}
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	aW = 3
	aX = f
	o = aT
	aY = cK
	goto l
a1:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	if l2 != 0 {
		goto bC
	}
	ap = 218
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cH == 0 {
		d = ap
		e = S
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if aq == 0 {
		d = ap
		e = S
		goto a
	}
	g5 = m.G63
	cI = *(*int32)(unsafe.Add(a, uint32(g5)))
	if aq == cI {
		af = aS
		goto j
	}
	g6 = m.G22
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.G29
	if aq == g7 {
		d = ap
		e = S
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if aq == g9 {
		d = ap
		e = S
		goto a
	}
	ha = Fn6869(m, aq, cI)
	a = m.M
	if ha == 0 {
		d = ap
		e = S
		goto a
	}
	af = aS
	goto j
a0:
	gW = m.G5
	if l2 == gW {
		goto bD
	}
	gX = m.G1
	cC = 207
	if l2 != 0 {
		goto bz
	}
	g = l1
	h = cC
	i = gX + 1506
	goto b
bD:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	cE = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[45])))
	bI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[50])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gY, bI, gZ)
	a = m.M
	if ao == cD {
		goto bE
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	y = ao
	goto ar
bE:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto at
	}
	g0 = m.G11
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cG, g1)
	a = m.M
	if g2 != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	g3 = m.G1
	g = l1
	h = 215
	i = g3 + 1506
	goto b
at:
	bJ = Fn6835(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	g4 = m.G1
	if bJ != 0 {
		y = bJ
		goto ar
	}
	g = l1
	h = 215
	i = g4 + 1506
	goto b
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cJ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cJ + 1
bH:
	aW = 1
	aX = f
	o = aS
	aY = f
	goto l
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cN {
		bU = l2
		bV = aT
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cN + 1
	bU = l2
	bV = aT
	goto K
bv:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cW {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cW + 1
bI:
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cX {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cX + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	at = aU
	c0 = b + 16
	U = bK
	c1 = 2
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	hz = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[51])))
	if aV != hA {
		goto bK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		au = n
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c6 + 1
	au = n
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	if au != 0 {
		goto bL
	}
	d = 218
	e = 0
	goto a
bK:
	c7 = 218
	bL = 0
	c8 = b + 72
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if c9 == bL {
		bX = c7
		bY = bL
		bZ = aV
		b0 = c8
		goto J
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		bX = c7
		bY = bL
		bZ = aV
		b0 = c8
		goto J
	}
	hB = m.T0[da].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	au = hB
	goto av
bL:
	aW = 0
	aX = f
	o = au
	aY = f
	goto l
bM:
	av = 3
	aZ = hZ
	goto m
bN:
	db = hC
	av = 1
	goto m
bO:
	Z = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dF == Z {
		d = Y
		e = Z
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if aA == 0 {
		d = Y
		e = Z
		goto a
	}
	hT = m.G63
	dG = *(*int32)(unsafe.Add(a, uint32(hT)))
	if aA == dG {
		goto bP
	}
	hU = m.G22
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.G29
	if aA == hV {
		d = Y
		e = Z
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if aA == hX {
		d = Y
		e = Z
		goto a
	}
	hY = Fn6869(m, aA, dG)
	a = m.M
	if hY == 0 {
		d = Y
		e = Z
		goto a
	}
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	goto bM
bu:
	Y = 219
	az = Fn7112(m, bM)
	a = m.M
	if az != 0 {
		goto bQ
	}
	d = Y
	e = 0
	goto a
bR:
	hM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hN = m.G43
	if hM == hN {
		goto bS
	}
	z = 0
	a1 = -2147483647
	G = p
	a2 = b + 20
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	hO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hO
	k = Fn6824(m, G, a2, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if z == 0 {
		goto P
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto P
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dq {
		goto aw
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dr
	if dr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	if k == bP {
		d = dh
		e = bP
		goto a
	}
	hP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[51])))
	if bQ != hQ {
		goto bT
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		dt = bR
		goto bU
	}
	ds = bR + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ds
	dt = ds
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bT = dt
	dw = k
bV:
	if 1073741823 < bT {
		goto ax
	}
	dx = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	av = 2
	bM = dw
	goto m
bW:
	W = 0
	di = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if di == W {
		d = V
		e = W
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if ax == 0 {
		d = V
		e = W
		goto a
	}
	hG = m.G63
	dj = *(*int32)(unsafe.Add(a, uint32(hG)))
	if ax == dj {
		af = o
		goto j
	}
	hH = m.G22
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.G29
	if ax == hI {
		d = V
		e = W
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if ax == hK {
		d = V
		e = W
		goto a
	}
	hL = Fn6869(m, ax, dj)
	a = m.M
	if hL != 0 {
		af = o
		goto j
	}
	d = V
	e = W
	goto a
bt:
	hD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = db
	Fn6787(m, hD)
	a = m.M
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[50])))
	p = Fn6822(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	dh = 219
	if p != 0 {
		goto bR
	}
	d = dh
	e = 0
	goto a
bs:
	V = 218
	aw = Fn7112(m, o)
	a = m.M
	if aw == 0 {
		d = V
		e = 0
		goto a
	}
	dc = Fn7091(m, l0, aw, b+76)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dd {
		goto ay
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = de
	if de != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if dc == 1 {
		goto bX
	}
	if dc != 0 {
		goto bW
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bN
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < df {
		goto Q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dg
	if dg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	R = b
	goto d
bS:
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dk {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk + 1
bY:
	dl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dl {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dl + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bN = 2
	bO = b + 16
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		z = ay
		a1 = bN
		G = X
		a2 = bO
		goto O
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		z = ay
		a1 = bN
		G = X
		a2 = bO
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = ay
	a1 = bN
	G = X
	a2 = bO
	goto O
bT:
	du = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	if du == 0 {
		goto ap
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto ap
	}
	bS = m.T0[dv].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	if bS == 0 {
		d = 219
		e = k
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = hR
	dw = bS
	goto bV
bQ:
	dy = Fn7091(m, l0, az, b+76)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dz {
		goto az
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dA
	if dA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if dy == 1 {
		goto b0
	}
	if dy != 0 {
		goto bO
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = hS
	bV = o
	goto K
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dB {
		goto R
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dC
	if dC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	R = b
	goto d
bq:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[52])))
	dQ = m.Env.X_PyObject_GC_New(m, h4)
	a = m.M
	if dQ != 0 {
		a6 = dQ
		goto br
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		am = b
		an = f
		goto f
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		am = b
		an = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	am = b
	an = f
	goto f
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ig = m.G1
	ih = m.G5
	if a7 == ih {
		L = j
		bg = d
		bh = ig + 1506
		goto k
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[53])))
	q = Fn6822(m, ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	if q == b2 {
		C = j
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(q)+4))
	il = m.G43
	if ik == il {
		goto b1
	}
	aC = q
	b3 = b2
	dX = b + 20
	dY = -2147483648
b2:
	im = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	in = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[54])))
	if H == 0 {
		C = j
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dZ + 1
b3:
	I = m.Env.PyObject_Vectorcall(m, aC, dX, dY, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	Fn6787(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto aA
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d1
	if d1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aA:
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	if I == d4 {
		C = j
		goto c
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[55])))
	A = Fn7103(m, I, ip)
	a = m.M
	if A == 0 {
		C = j
		goto c
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[56])))
	r = Fn7103(m, I, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	if r == 0 {
		goto ag
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)+4))
	it = m.G43
	if is == it {
		goto b4
	}
	aD = r
	d9 = b + 20
	b5 = 0
	ea = -2147483648
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	aE = Fn6824(m, aD, d9, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn6787(m, b5)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto aC
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	if aE == ed {
		goto ag
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ee {
		goto aD
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ef
	if ef != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aE
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	Fn7097(m, j, b+36, b+32, b+28)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		s = b7
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ei + 1
	iu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = iu
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	iv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iw = m.G43
	if iv == iw {
		goto b7
	}
	aF = s
	b8 = b6
	en = b + 20
	eo = -2147483648
b8:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8
	aa = Fn6824(m, aF, en, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	Fn6787(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aa != 0 {
		goto b9
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = j
	ab = A
	cc = iy
	cd = d
	ce = ix + 1506
	goto E
b1:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dT {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dT + 1
ca:
	dU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto aG
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dW
	if dW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	aC = a9
	b3 = a8
	dX = b + 16
	dY = 1
	goto b2
b4:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d5 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d5 + 1
cc:
	d6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d6 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = d6 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	d7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d7 {
		goto aH
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d8
	if d8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	aD = ba
	d9 = b + 16
	b5 = b4
	ea = 1
	goto b5
b7:
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ej {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ej + 1
ce:
	ek = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ek {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	el = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < el {
		goto aI
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = em
	if em != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	aF = bc
	b8 = bb
	en = b + 16
	eo = 1
	goto b8
b9:
	es = Fn7091(m, l0, aa, b+76)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < et {
		goto aJ
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eu
	if eu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev
	iz = m.G1
	if es == 1 {
		goto cg
	}
	if es != 0 {
		J = j
		ab = A
		cc = ev
		cd = d
		ce = iz + 1506
		goto E
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ew = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ew {
		goto aK
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ex
	if ex != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = j
	B = A
	ca = d
	cb = iK + 1506
	aG = iL
	goto ao
cg:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iD
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	iE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iE
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	iF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = iG
	iH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iH + 1506
	iI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = iJ
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	R = b
	goto d
bm:
	iU = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	ci = iU
	goto bn
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jk = m.G5
	if bp == jk {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fe = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[53])))
	u = Fn6822(m, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ff = 225
	if u == 0 {
		g = l1
		h = ff
		i = fe + 1506
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jn = m.G43
	if jm == jn {
		goto ch
	}
	aI = u
	fk = b + 20
	cm = 0
	fl = -2147483648
ci:
	jo = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	jp = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[54])))
	if N == 0 {
		goto cj
	}
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fm + 1
ck:
	D = m.Env.PyObject_Vectorcall(m, aI, fk, fl, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	Fn6787(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	fp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if D != 0 {
		goto cl
	}
cj:
	jq = m.G1
	g = l1
	h = ff
	i = jq + 1506
	goto b
ch:
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fg {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fg + 1
cm:
	fh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fh {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fh + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	fi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fi {
		goto aN
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	if fj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	aI = br
	fk = b + 16
	cm = bq
	fl = 1
	goto ci
cl:
	fr = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[55])))
	aJ = Fn7103(m, D, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	if aJ == 0 {
		bB = l1
		bC = D
		bD = 225
		bE = fr + 1506
		goto T
	}
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[56])))
	v = Fn7103(m, D, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	if v == 0 {
		goto V
	}
	ju = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jv = m.G43
	if ju == jv {
		goto co
	}
	aK = v
	fw = -2147483648
	fx = b + 20
	co = 0
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	aL = Fn6824(m, aK, fx, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	Fn6787(m, co)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fy {
		goto aO
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fz
	if fz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	if aL == fA {
		goto V
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fB {
		goto aP
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fC
	if fC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aP:
	fD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fD {
		goto aQ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fE
	if fE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	Fn7097(m, l1, b+56, b+52, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fF {
		w = cq
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fF + 1
	jw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = jw
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	jx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jy = m.G43
	if jx == jy {
		goto cr
	}
	fK = b + 20
	aM = w
	fL = -2147483648
	cr = cp
cs:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	ag = Fn6824(m, aM, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn6787(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fN {
		goto aR
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fO
	if fO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ag != 0 {
		goto ct
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ct = jz
	goto r
co:
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fs {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fs + 1
cu:
	ft = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ft {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ft + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto aS
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	aK = bs
	fw = 1
	fx = b + 16
	co = cn
	goto cp
cr:
	bt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fG {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fG + 1
cw:
	fH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fH {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fH + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fI {
		goto aT
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fJ
	if fJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	fK = b + 16
	aM = bu
	fL = 1
	cr = bt
	goto cs
ct:
	fP = Fn7091(m, l0, ag, b+76)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aU:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fS
	if fP == 1 {
		goto bi
	}
	if fP != 0 {
		ct = fS
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fT {
		goto aV
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = fU
	if fU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = jA
	goto ad
bg:
	jN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	cx = jN
	goto bh
be:
	gi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gi {
		goto aW
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gj
	if gj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto i
a7:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto aX
	}
	j7 = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, gq, j8)
	a = m.M
	if j9 != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ka = m.G1
	g = l1
	h = 229
	i = ka + 1506
	goto b
aX:
	cA = Fn6835(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	kb = m.G1
	if cA != 0 {
		E = cA
		goto a9
	}
	g = l1
	h = 229
	i = kb + 1506
	goto b
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
ba:
	by = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gr {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gr + 1
cz:
	gs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gs {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gs + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	gt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gt {
		goto aY
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gu
	if gu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aY:
	gv = b + 16
	aQ = bz
	ah = by
	gw = 1
	goto bb
bc:
	gC = Fn7091(m, l0, ai, b+76)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gD {
		goto aZ
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gE
	if gE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	kf = m.G1
	if gC == 1 {
		goto cB
	}
	if gC != 0 {
		Q = l0
		aj = l1
		x = b
		ak = 229
		al = kf + 1506
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gH {
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gI
	if gI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto g
cB:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bA == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gF {
		goto S
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gG
	if gG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	R = b
	goto d
}
func Fn11033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, hg, b, ax, bb, bc, cb, bd, cc, be, cd, bf, ce, bg, cf, bh int32
	var cg, bi, ch, hh, hi, ci, hj, cj, hk, ck, W, cl, hl, cm, hm, cn int32
	var X, co, hn, cp, ho, cq, Y, hp, bj, hq, bk, hr, bl, hs, bm, ay int32
	var cr, cs, az, ct, cu, cv, aA, cw, bn, bo, bp, bq, cx, br, cy, bs int32
	var cz, bt, cA, ht, cB, hu, cC, bu, hv, cD, hw, cE, bv, hx, cF, hy int32
	var cG, aj, hz, cH, cI, hA, hB, hC, C, t, u, hD, g, aB, c, bw int32
	var v, hE, hF, hG, cJ, cK, cL, aC, bx, hH, hI, hJ, cM, cN, hK, hL int32
	var i, cO, cP, cQ, cR, cS, hM, hN, cT, ak, cU, by, cV, cW, cX, bz int32
	var cY, cZ, bA, c0, hO, bB, hP, al, c1, c2, hQ, hR, hS, c3, p, hT int32
	var c4, hU, c5, hV, hW, l, aD, c6, c7, hX, hY, aE, aF, c8, c9, da int32
	var db, Z, am, dc, dd, aa, de, df, bC, dg, dh, hZ, di, h0, dj, h1 int32
	var h2, D, bD, h3, h4, h5, dk, dl, dm, dn, an, h6, bE, E, h7, do int32
	var bF, dp, bG, dq, h8, F, h, j, dr, ds, h9, ia, w, dt, du, dv int32
	var ib, dw, ic, dx, id, ie, n, ig, ih, ii, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, bH, dL, dM, G, dN, ij, aG, H, x int32
	var ik, dO, il, im, in, io, ip, bI, dP, bJ, dQ, iq, dR, bK, dS, ir int32
	var is, bL, bM, dT, it, dU, iu, iv, I, dV, iw, ix, iy, iz, q, r int32
	var dW, aH, dX, dY, dZ, d0, ao, d1, d2, d3, d4, aI, d5, d6, d7, aJ int32
	var d8, d9, ea, aK, eb, ec, ed, aL, ee, ef, eg, eh, ei, ej, ek, iA int32
	var el, iB, em, iC, iD, J, en, bN, iE, iF, eo, ep, eq, K, iG, bO int32
	var L, iH, er, bP, es, bQ, et, iI, N, O, P, eu, aM, iJ, iK, ab int32
	var ev, ew, ex, iL, ey, iM, ez, iN, iO, y, iP, iQ, iR, bR, o, ap int32
	var ac, eA, ad, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, aq int32
	var aN, eN, iS, iT, z, iU, eO, iV, eP, iW, iX, ae, eQ, eR, iY, eS int32
	var eT, ar, bS, eU, iZ, eV, i0, i1, Q, eW, eX, i2, i3, i4, i5, eY int32
	var eZ, i6, bT, i7, i8, i9, e0, ja, e1, jb, jc, e2, e3, e4, bU, jd int32
	var je, R, e5, e6, e7, jf, e8, jg, e9, jh, ji, fa, bV, fb, fc, fd int32
	var jj, fe, jk, ff, jl, jm, fg, fh, jn, fi, jo, fj, jp, jq, jr, js int32
	var fk, fl, fm, jt, ju, fn, as, fo, fp, fq, fr, fs, jv, ft, jw, fu int32
	var jx, jy, fv, fw, fx, jz, jA, A, jB, fy, jC, fz, jD, jE, s, bW int32
	var fA, fB, jF, jG, af, at, fC, fD, bX, bY, fE, fF, S, aO, aP, aQ int32
	var fG, jH, jI, fH, fI, ag, jJ, fJ, jK, fK, jL, jM, fL, bZ, fM, fN int32
	var fO, fP, fQ, fR, jN, fS, jO, jP, fT, fU, fV, fW, fX, jQ, fY, jR int32
	var jS, fZ, f0, jT, f1, jU, f2, jV, jW, jX, jY, f3, f4, jZ, f5, j0 int32
	var f6, j1, j2, j3, j4, f7, b0, j5, f8, j6, f9, j7, j8, T, ga, gb int32
	var j9, ka, gc, kb, gd, kc, kd, k, ge, gf, ke, kf, gg, au, gh, b1 int32
	var gi, gj, gk, b2, gl, gm, kg, gn, kh, gp, ki, kj, U, gq, b3, kk int32
	var gr, kl, gs, km, kn, V, b4, ko, gt, gu, gv, gw, gx, gy, gz, b5 int32
	var b6, b7, b8, b9, aR, gA, gB, d, e, f, aS, gC, gD, gE, gF, av int32
	var B, aT, gG, gH, gI, gJ, aU, gK, gL, gM, ah, aV, gN, gO, aW, gP int32
	var gQ, aX, gR, gS, aY, gT, gU, aZ, gV, gW, a0, gX, gY, a1, gZ, g0 int32
	var a2, a3, kp, kq, kr, a4, g1, g2, a5, g3, g4, a6, g5, g6, a7, g7 int32
	var g8, a8, g9, ha, a9, hb, hc, ba, hd, he, hf, aw int32
	var ca, ks, kt, ku, kv int64
	_, _, _ = hz, hC, kr
	ai = 0
	hg = m.G0
	b = hg - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	ax = m.G1
	ks = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kv
	if l3 == ai {
		goto V
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb < 0 {
		goto m
	}
	if bb == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 30434
	hz = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aV
	}
	cH = aj + 6331
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 4 {
		goto aX
	}
	cI = 7
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, aj+123345, b)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g3 {
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g4
	if g4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a6 == 0 {
		goto o
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g5 {
		goto o
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g6
	if g6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a7 == 0 {
		goto p
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g7 {
		goto p
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g8
	if g8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 == 0 {
		goto q
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g9 {
		goto q
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ha
	if ha != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a9 == 0 {
		goto r
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hb {
		goto r
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hc
	if hc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto s
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hd {
		goto s
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = he
	if he != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	hf = m.G1
	Fn10781(m, hf+99254, 778, hf+933)
	a = m.M
	aw = 0
g:
	m.G0 = b + 144
	return aw
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a4 == 0 {
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g1 {
		goto f
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g2
	if g2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 30434
	kp = m.G10
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, a3+123345, b+32)
	a = m.M
	goto m
b:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	if v != 0 {
		goto aZ
	}
	hE = m.G1
	hF = m.G6
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetString(m, hG, hE+54851)
	a = m.M
	d = 779
	e = 0
	f = bw
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto t
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gC {
		goto t
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gD
	if gD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if e == 0 {
		av = d
		B = f
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gE {
		av = d
		B = f
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gF
	if gF != 0 {
		av = d
		B = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = d
	B = f
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto u
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gG {
		goto u
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gH
	if gH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	gI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gI {
		goto v
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gJ
	if gJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto w
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gK {
		goto w
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gL
	if gL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	gM = m.G1
	Fn10781(m, gM+99254, av, gM+933)
	a = m.M
	ah = 0
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gN {
		goto x
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gO
	if gO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto y
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gP {
		goto y
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gQ
	if gQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gR {
		goto z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gS
	if gS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto A
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gT {
		goto A
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gU
	if gU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto B
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gV {
		goto B
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gW
	if gW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto C
	}
	gX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gX {
		goto C
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gY
	if gY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == 0 {
		aw = ah
		goto g
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gZ {
		aw = ah
		goto g
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g0
	if g0 != 0 {
		aw = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aw = ah
	goto g
V:
	bm = 0
	switch l2 + -4 {
	case 0:
		bn = bm
		bo = ai
		bp = bm
		goto ae
	case 1:
		cu = ai
		cv = bm
		goto af
	case 2:
		cs = ai
		goto ag
	case 3:
		goto a0
	default:
		goto aU
	}
W:
	hh = m.G1
	hi = Fn10947(m, l3, l1+l2<<2, b+64, b+96, l2, bb, hh+103078)
	a = m.M
	if hi < 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ci != 0 {
		W = ci
		goto a1
	}
	hj = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < cj {
		goto a2
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = cj + 1
a2:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	W = ck
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl != 0 {
		X = cl
		goto a3
	}
	hl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < cm {
		goto a4
	}
	hm = m.G5
	*(*int32)(unsafe.Add(a, uint32(hm))) = cm + 1
a4:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	X = cn
a3:
	co = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if co != 0 {
		Y = co
		goto a5
	}
	hn = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < cp {
		goto a6
	}
	ho = m.G5
	*(*int32)(unsafe.Add(a, uint32(ho))) = cp + 1
a6:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	Y = cq
a5:
	if 3 < uint32(l2) {
		C = W
		t = Y
		u = X
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if hp != 0 {
		goto a7
	}
	a2 = l2
	goto h
X:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ch {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ch + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	goto W
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cg + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	goto X
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cf + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	goto Y
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ce {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ce + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	goto Z
ab:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cd {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cd + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	goto aa
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cc {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cc + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	goto ab
aT:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cb + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	goto ac
a7:
	bj = l2 + 1
	if bj == 4 {
		C = W
		t = Y
		u = X
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b+96+bj<<2)))
	if hq == 0 {
		a2 = bj
		goto h
	}
	bk = l2 + 2
	if bk == 4 {
		C = W
		t = Y
		u = X
		goto b
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b+96+bk<<2)))
	if hr == 0 {
		a2 = bk
		goto h
	}
	bl = l2 + 3
	if bl == 4 {
		C = W
		t = Y
		u = X
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b+96+bl<<2)))
	if hs == 0 {
		a2 = bl
		goto h
	}
	C = W
	t = Y
	u = X
	goto b
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cy + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cA + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	if bn != 0 {
		bu = bn
		goto bj
	}
	ht = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < cB {
		goto bk
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = cB + 1
bk:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	bu = cC
bj:
	if bp != 0 {
		bv = bp
		goto bl
	}
	hv = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < cD {
		goto bm
	}
	hw = m.G5
	*(*int32)(unsafe.Add(a, uint32(hw))) = cD + 1
bm:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	bv = cE
bl:
	if bo != 0 {
		C = bu
		t = bo
		u = bv
		goto b
	}
	hx = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < cF {
		goto bn
	}
	hy = m.G5
	*(*int32)(unsafe.Add(a, uint32(hy))) = cF + 1
bn:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	C = bu
	t = cG
	u = bv
	goto b
af:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cw {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cw + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	bn = aA
	bo = cu
	bp = cv
	goto ae
ag:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ct {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ct + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	cu = cs
	cv = az
	goto af
a0:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	cs = ay
	goto ag
aV:
	cH = aj + 7301
	goto aW
aX:
	cI = 4
	goto aY
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cK = b + 68
	cL = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[61])))
	bx = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[62])))
	if bx != hH {
		goto bs
	}
	cM = 24
bt:
	cN = *(*int32)(unsafe.Add(a, uint32(aC+cM)))
	if cN == 0 {
		goto ah
	}
	hK = m.T0[cN].(func(*base.Module, int32, int32, int32, int32) int32)(m, aC, cK, -2147483646, 0)
	a = m.M
	i = hK
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = 779
	if i != 0 {
		goto bv
	}
	d = cR
	e = 0
	f = cQ
	goto a
ah:
	hL = m.Env.PyObject_VectorcallDict(m, aC, cK, int32(-2147483646), int32(0))
	a = m.M
	i = hL
	goto bu
bs:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+85)))
	if hI&8 == 0 {
		goto ah
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	cM = hJ
	goto bt
bv:
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cS + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cT = 0
	ak = m.Env.PyObject_VectorcallMethod(m, hN, b+64, int32(-2147483645), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto D
	}
	by = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		cW = by
		goto bx
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV
bx:
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	if ak == bz {
		d = cR
		e = bz
		f = cT
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		goto aj
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bA
	c0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[64])))
	bB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[65])))
	hP = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bB, hP)
	a = m.M
	if al == bA {
		goto by
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c1 {
		p = al
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c1 + 1
	p = al
ak:
	hT = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[66])))
	hU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if c5 == 0 {
		goto bz
	}
	hV = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, p, c4)
	a = m.M
	l = hV
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	aD = 780
	if l != 0 {
		goto bB
	}
	d = aD
	e = p
	f = 0
	goto a
al:
	gB = 0
	d = 780
	e = gB
	f = gB
	goto a
by:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bC
	}
	hQ = m.G11
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, c2, hR)
	a = m.M
	if hS == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	c3 = Fn10802(m, bB)
	a = m.M
	if c3 == 0 {
		goto al
	}
	p = c3
	goto ak
bz:
	hW = m.Env.PyObject_GetAttr(m, p, c4)
	a = m.M
	l = hW
	goto bA
bB:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto am
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	hX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hY = m.G43
	if hX == hY {
		goto bD
	}
	Z = 0
	am = l
	dc = -2147483647
	dd = b + 68
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = Fn10786(m, am, dd, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	if Z == 0 {
		goto E
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = df
	if df != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto an
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aa != 0 {
		goto bF
	}
	d = aD
	e = 0
	f = bC
	goto a
bD:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c8 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c8 + 1
bG:
	c9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c9 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	Z = aE
	am = aF
	dc = 2
	dd = b + 64
	goto bE
bF:
	hZ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[67])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dj == 0 {
		goto bI
	}
	h1 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	D = h1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	if D != 0 {
		goto bK
	}
	d = aD
	e = 0
	f = bC
	goto a
bI:
	h2 = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	D = h2
	goto bJ
bK:
	bD = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[68])))
	h5 = m.Env.PyObject_SetItem(m, D, h4, aa)
	a = m.M
	if h5 < bD {
		d = aD
		e = bD
		f = bD
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bE = h6
bL:
	E = *(*int32)(unsafe.Add(a, uint32(bE)))
	if E == 0 {
		goto bM
	}
	h7 = m.G5
	if E != h7 {
		goto bN
	}
bM:
	do = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if do != 0 {
		bE = do
		goto bL
	}
	bF = 0
	F = bF
	h = bF
	j = bF
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dr + 1
bP:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	w = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), ds)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if w != 0 {
		goto bQ
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
j:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	dN = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ij = m.G67
	aG = 782
	if dN == G {
		q = aG
		r = G
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ij)))
	if H == x {
		goto F
	}
	ik = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if dO&67108864 == 0 {
		goto bR
	}
	il = Fn10800(m, H, x)
	a = m.M
	bL = il
as:
	if bL == 0 {
		q = aG
		r = G
		goto e
	}
F:
	bM = m.G1
	Fn10781(m, bM+99254, 782, bM+933)
	a = m.M
	Fn10782(m, an, b+140, b+132, b+136)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[67])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dU == 0 {
		goto bS
	}
	iu = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, dT)
	a = m.M
	I = iu
bT:
	dV = 784
	if I == 0 {
		q = dV
		r = G
		goto e
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[70])))
	iy = m.G5
	iz = m.Env.PyObject_SetItem(m, I, ix, iy)
	a = m.M
	if 0 <= iz {
		goto bU
	}
	q = dV
	r = I
e:
	dW = *(*int32)(unsafe.Add(a, uint32(an)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = F
	if aH == 0 {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	if h == 0 {
		goto H
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto H
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ao = 0
	if j == ao {
		d = q
		e = r
		f = ao
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		d = q
		e = r
		f = ao
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d2
	if d2 != 0 {
		d = q
		e = r
		f = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = q
	e = r
	f = ao
	goto a
bN:
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dp + 1
bV:
	bG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dq + 1
bW:
	h8 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	h = bG
	j = h8
	goto bO
c:
	iA = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[67])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if em == 0 {
		goto bX
	}
	iC = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	J = iC
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	en = 785
	if J == 0 {
		aR = en
		goto k
	}
	bN = 0
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[71])))
	eo = m.Env.PySequence_Contains(m, J, iF)
	a = m.M
	if eo < bN {
		d = en
		e = bN
		f = bN
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if eo != 0 {
		goto d
	}
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bO = iG
bZ:
	L = *(*int32)(unsafe.Add(a, uint32(bO)))
	if L == 0 {
		goto b0
	}
	iH = m.G5
	if L != iH {
		goto b1
	}
b0:
	er = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if er != 0 {
		bO = er
		goto bZ
	}
	bP = 0
	N = bP
	O = bP
	P = bP
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eu + 1
b3:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, iK, b+64, int32(-2147483647), aM)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ex
	if ab == ex {
		bR = aM
		goto av
	}
	iL = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[67])))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if ez == 0 {
		goto b4
	}
	iN = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	y = iN
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	if y == 0 {
		bR = aM
		goto av
	}
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[71])))
	iR = m.Env.PyObject_SetItem(m, y, iQ, ab)
	a = m.M
	if 0 <= iR {
		goto b6
	}
	bR = y
av:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	Fn10759(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	Fn10759(m, bR)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	if ap == o {
		aq = o
		aN = o
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA + 1
b7:
	ad = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	if ad != 0 {
		goto b8
	}
	aq = ac
	aN = 0
I:
	eN = 788
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[68])))
	z = Fn10785(m, iT)
	a = m.M
	if z == 0 {
		b5 = eN
		b6 = o
		goto aw
	}
	iU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[73])))
	iV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eP == 0 {
		goto b9
	}
	iW = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, z, eO)
	a = m.M
	ae = iW
ca:
	if ae == 0 {
		b7 = eN
		b8 = z
		b9 = o
		goto ax
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto ay
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	iY = Fn10832(m, aq, ae)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eS {
		goto az
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eT
	if eT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
az:
	Fn10827(m, K, aq, ap, aN)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	if iY != 0 {
		goto cb
	}
	b5 = 787
	b6 = ar
aw:
	b7 = b5
	b8 = 0
	b9 = b6
ax:
	Fn10783(m, K, O, N, P)
	a = m.M
	d = b7
	e = b8
	f = b9
	goto a
aA:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
bQ:
	ib = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[67])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if dx == 0 {
		goto cc
	}
	id = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	n = id
cd:
	if n == 0 {
		goto aB
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[70])))
	ii = m.Env.PyObject_SetItem(m, n, ih, w)
	a = m.M
	if ii < 0 {
		goto aB
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dy {
		goto aC
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dz
	if dz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto aD
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dC
	if h == dC {
		goto J
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dE
	if dE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if F == 0 {
		goto K
	}
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if j == 0 {
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto c
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI == 0 {
		goto aA
	}
	goto c
cc:
	ie = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	n = ie
	goto cd
aB:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto aE
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aE:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if n == bH {
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto j
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto j
bU:
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aI == 0 {
		goto L
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d5 {
		goto L
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d6
	if d6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aJ == d7 {
		goto M
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ea
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK == ea {
		goto N
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ec
	if ec != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	ed = *(*int32)(unsafe.Add(a, uint32(an)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = F
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	if aL == ee {
		goto O
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
O:
	if h == 0 {
		goto P
	}
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	if j == 0 {
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto c
	}
	goto aA
bR:
	im = *(*int32)(unsafe.Add(a, uint32(H)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+84))
	if -1 < in {
		goto l
	}
	if -1 < dO {
		goto l
	}
	io = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if io&1073741824 == 0 {
		goto l
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if ip&64 == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bI == 0 {
		goto ce
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if dP < 1 {
		q = aG
		r = G
		goto e
	}
	bJ = bI + 16
	dQ = dP
cf:
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if iq == x {
		goto F
	}
	dR = dQ + -1
	if dR == 0 {
		q = aG
		r = G
		goto e
	}
	bJ = bJ + 4
	dQ = dR
	goto cf
l:
	is = m.Env.PyErr_GivenExceptionMatches(m, H, x)
	a = m.M
	bL = is
	goto as
ce:
	bK = H
cg:
	if bK == 0 {
		goto ch
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if dS != x {
		bK = dS
		goto cg
	}
	goto F
ch:
	ir = m.G14
	bL = base.B2i32(x == ir)
	goto as
bS:
	iv = m.Env.PyObject_GetAttr(m, c, dT)
	a = m.M
	I = iv
	goto bT
bX:
	iD = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	J = iD
	goto bY
k:
	gA = 0
	d = aR
	e = gA
	f = gA
	goto a
d:
	i9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[74])))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ja)+76))
	if e1 == 0 {
		goto ci
	}
	jb = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, c, e0, g)
	a = m.M
	e2 = jb
cj:
	e3 = 0
	if e3 <= e2 {
		goto ck
	}
	d = 790
	e = 0
	f = e3
	goto a
b1:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = es + 1
cl:
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < et {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = et + 1
cm:
	iI = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	O = bQ
	P = iI
	goto b2
b8:
	eM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eM {
		aq = ac
		aN = ad
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM + 1
	aq = ac
	aN = ad
	goto I
b6:
	eB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eB {
		goto aG
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eC
	if eC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto aH
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eF
	if O == eF {
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if N == 0 {
		goto R
	}
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto R
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	if P == 0 {
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eK {
		goto d
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eL
	if eL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b4:
	iO = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	y = iO
	goto b5
b9:
	iX = m.Env.PyObject_GetAttr(m, z, eO)
	a = m.M
	ae = iX
	goto ca
cb:
	bS = m.G1
	Fn10781(m, bS+99254, 787, bS+933)
	a = m.M
	Fn10782(m, K, b+140, b+132, b+136)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eV == 0 {
		goto cn
	}
	i0 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, c, eU)
	a = m.M
	Q = i0
co:
	eW = 789
	if Q == 0 {
		b5 = eW
		b6 = ar
		goto aw
	}
	eX = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[71])))
	i4 = m.G5
	i5 = m.Env.PyObject_SetItem(m, Q, i3, i4)
	a = m.M
	if eX <= i5 {
		goto cp
	}
	b7 = eW
	b8 = eX
	b9 = Q
	goto ax
cn:
	i1 = m.Env.PyObject_GetAttr(m, c, eU)
	a = m.M
	Q = i1
	goto co
cp:
	eY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10759(m, i6)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10759(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10759(m, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	Fn10783(m, K, O, N, P)
	a = m.M
	goto d
ci:
	jc = m.Env.PyObject_SetAttr(m, c, e0, g)
	a = m.M
	e2 = jc
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e4 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e4 + 1
cq:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	R = m.Env.PyObject_VectorcallMethod(m, je, b+64, int32(-2147483647), bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e5 {
		goto aJ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	if e6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e7 = 791
	if R == 0 {
		d = e7
		e = 0
		f = bU
		goto a
	}
	jf = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[76])))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jg)+76))
	if e9 == 0 {
		goto cr
	}
	jh = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, c, e8, R)
	a = m.M
	fa = jh
cs:
	bV = 0
	if fa < bV {
		d = e7
		e = bV
		f = bV
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fb {
		goto aK
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fc
	if fc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fd
	jj = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[77])))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jk)+76))
	if ff == fd {
		goto ct
	}
	jl = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, t)
	a = m.M
	fg = jl
cu:
	fh = 0
	if fh <= fg {
		goto cv
	}
	d = 792
	e = 0
	f = fh
	goto a
cr:
	ji = m.Env.PyObject_SetAttr(m, c, e8, R)
	a = m.M
	fa = ji
	goto cs
ct:
	jm = m.Env.PyObject_SetAttr(m, c, fe, t)
	a = m.M
	fg = jm
	goto cu
cv:
	jn = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[78])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jo)+76))
	if fj == 0 {
		goto cw
	}
	jp = m.G30
	jq = m.T0[fj].(func(*base.Module, int32, int32, int32) int32)(m, c, fi, jp)
	a = m.M
	fk = jq
cx:
	fl = 0
	if fl <= fk {
		goto cy
	}
	d = 793
	e = 0
	f = fl
	goto a
cw:
	jr = m.G30
	js = m.Env.PyObject_SetAttr(m, c, fi, jr)
	a = m.M
	fk = js
	goto cx
cy:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hD
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fn = 0
	as = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483646), fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto aL
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fp
	if fp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if as == 0 {
		d = 794
		e = 0
		f = fn
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fs
	jv = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[80])))
	jw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jw)+76))
	if fu == fs {
		goto cA
	}
	jx = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, c, ft, u)
	a = m.M
	fv = jx
cB:
	fw = 0
	if fw <= fv {
		goto cC
	}
	d = 796
	e = 0
	f = fw
	goto a
cA:
	jy = m.Env.PyObject_SetAttr(m, c, ft, u)
	a = m.M
	fv = jy
	goto cB
cC:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fx
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[81])))
	A = Fn10785(m, jA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	if A == 0 {
		av = 797
		B = fx
		goto i
	}
	jB = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[82])))
	jC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fz == 0 {
		goto cD
	}
	jD = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, A, fy)
	a = m.M
	s = jD
cE:
	bW = 797
	if s == 0 {
		aR = bW
		goto k
	}
	fA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fA {
		goto aN
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fB
	if fB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	jF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jG = m.G43
	if jF == jG {
		goto cF
	}
	S = s
	aO = 0
	aP = -2147483648
	aQ = b + 68
S:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	jH = Fn10786(m, S, aQ, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10759(m, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fH {
		goto aO
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fI
	if fI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ag == 0 {
		aR = bW
		goto k
	}
	jJ = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[83])))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jK)+76))
	if fK == 0 {
		goto cG
	}
	jL = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, c, fJ, ag)
	a = m.M
	fL = jL
cH:
	bZ = 0
	if fL < bZ {
		d = bW
		e = bZ
		f = bZ
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto aP
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fO
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[84])))
	fR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[85])))
	jN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jN)+76))
	if fS == fO {
		goto cI
	}
	jO = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, c, fR, fQ)
	a = m.M
	fT = jO
cJ:
	fU = 0
	if fU <= fT {
		goto cK
	}
	d = 798
	e = 0
	f = fU
	goto a
cD:
	jE = m.Env.PyObject_GetAttr(m, A, fy)
	a = m.M
	s = jE
	goto cE
cF:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fC {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fC + 1
cL:
	fD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fD {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fD + 1
cM:
	bX = 1
	bY = b + 64
	fE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fE {
		S = at
		aO = af
		aP = bX
		aQ = bY
		goto S
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fF
	if fF != 0 {
		S = at
		aO = af
		aP = bX
		aQ = bY
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = at
	aO = af
	aP = bX
	aQ = bY
	goto S
cG:
	jM = m.Env.PyObject_SetAttr(m, c, fJ, ag)
	a = m.M
	fL = jM
	goto cH
cI:
	jP = m.Env.PyObject_SetAttr(m, c, fR, fQ)
	a = m.M
	fT = jP
	goto cJ
cK:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[84])))
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[86])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jQ)+76))
	if fY == 0 {
		goto cN
	}
	jR = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, c, fX, fW)
	a = m.M
	fZ = jR
cO:
	f0 = 0
	if f0 <= fZ {
		goto cP
	}
	d = 799
	e = 0
	f = f0
	goto a
cN:
	jS = m.Env.PyObject_SetAttr(m, c, fX, fW)
	a = m.M
	fZ = jS
	goto cO
cP:
	jT = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[87])))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jU)+76))
	if f2 == 0 {
		goto cQ
	}
	jV = m.G30
	jW = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, c, f1, jV)
	a = m.M
	f3 = jW
cR:
	f4 = 0
	if f4 <= f3 {
		goto cS
	}
	d = 800
	e = 0
	f = f4
	goto a
cQ:
	jX = m.G30
	jY = m.Env.PyObject_SetAttr(m, c, f1, jX)
	a = m.M
	f3 = jY
	goto cR
cS:
	jZ = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[88])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if f6 == 0 {
		goto cT
	}
	j1 = m.G30
	j2 = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, c, f5, j1)
	a = m.M
	f7 = j2
cU:
	b0 = 0
	if b0 <= f7 {
		goto cV
	}
	d = 801
	e = 0
	f = b0
	goto a
cT:
	j3 = m.G30
	j4 = m.Env.PyObject_SetAttr(m, c, f5, j3)
	a = m.M
	f7 = j4
	goto cU
cV:
	j5 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[80])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if f9 == 0 {
		goto cW
	}
	j7 = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, c, f8)
	a = m.M
	T = j7
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	if T != 0 {
		goto cY
	}
	d = 803
	e = 0
	f = b0
	goto a
cW:
	j8 = m.Env.PyObject_GetAttr(m, c, f8)
	a = m.M
	T = j8
	goto cX
cY:
	ga = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ga {
		goto aQ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gb
	if gb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	j9 = m.G5
	if T == j9 {
		goto T
	}
	ka = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[80])))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if gd == 0 {
		goto cZ
	}
	kc = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, c, gc)
	a = m.M
	k = kc
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	ge = 804
	if k == 0 {
		aR = ge
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gf {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gf + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	gg = 0
	au = m.Env.PyObject_VectorcallMethod(m, kf, b+64, int32(-2147483646), gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	gh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gh {
		goto U
	}
	b1 = gh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		gj = b1
		goto c2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi
c2:
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gk
	if gk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	if au == b2 {
		d = ge
		e = b2
		f = gg
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gl {
		goto T
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gm
	if gm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	kg = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[90])))
	kh = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if gp == 0 {
		goto c3
	}
	ki = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, aB, gn)
	a = m.M
	U = ki
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	gq = 0
	b3 = 805
	if U != 0 {
		goto c5
	}
	d = b3
	e = 0
	f = gq
	goto a
cZ:
	kd = m.Env.PyObject_GetAttr(m, c, gc)
	a = m.M
	k = kd
	goto c0
c3:
	kj = m.Env.PyObject_GetAttr(m, aB, gn)
	a = m.M
	U = kj
	goto c4
c5:
	kk = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[76])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if gs == 0 {
		goto c6
	}
	km = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, c, gr)
	a = m.M
	V = km
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V != 0 {
		goto c8
	}
	d = b3
	e = 0
	f = gq
	goto a
c6:
	kn = m.Env.PyObject_GetAttr(m, c, gr)
	a = m.M
	V = kn
	goto c7
c8:
	b4 = 0
	ko = m.Env.PyObject_SetItem(m, U, V, c)
	a = m.M
	if ko < b4 {
		d = b3
		e = b4
		f = b4
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gt {
		goto aR
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gu
	if gu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	gv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	gx = m.G5
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < gy {
		ah = gx
		goto ad
	}
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz))) = gy + 1
	ah = gz
	goto ad
}
func Fn12662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hc, b, cb, hd, aR, cc, bh, cd, bi, ce, bj, he, hf, bk, cf, bl int32
	var cg, aS, hg, hh, hi, bm, hj, hk, ch, bn, bo, ci, hl, cj, ck, bp int32
	var ad, ae, hm, hn, ho, hp, cl, c, j, C, cm, hq, hr, bq, hs, ht int32
	var hu, hv, hw, hx, af, cn, br, hy, hz, co, cp, cq, cr, hA, hB, hC int32
	var bs, cs, ct, e, hD, hE, hF, hG, cu, cv, cw, cx, cy, cz, hH, cA int32
	var hI, cB, hJ, hK, q, cC, cD, hL, hM, hN, hO, cE, cF, cG, cH, cI int32
	var hP, cJ, hQ, cK, hR, hS, r, hT, hU, hV, hW, cL, cM, cN, cO, cP int32
	var cQ, hX, cR, hY, cS, hZ, h0, g, cT, h1, bt, h2, aw, cU, cV, h3 int32
	var h4, h5, bu, bv, cW, h6, cX, h7, cY, h8, h9, s, cZ, ia, ib, ic int32
	var id, c0, c1, c2, c3, c4, bw, u, ie, bx, S, ig, c5, by, c6, bz int32
	var c7, ih, I, J, K, c8, ii, bA, ij, ax, c9, da, ik, il, im, db int32
	var bB, L, in, dc, io, dd, ip, iq, v, de, df, ir, dg, is, dh, it int32
	var iu, T, iv, iw, ag, ay, di, dj, bC, bD, dk, dl, N, U, aT, aU int32
	var dm, ah, dn, do, dp, dq, dr, ds, ix, dt, du, dv, dw, dx, dy, dz int32
	var az, aA, iy, iz, dA, iA, dB, iB, iC, iD, iE, iF, ai, dC, dD, dE int32
	var iG, bE, dF, iH, iI, dG, f, dH, bF, dI, iJ, dJ, iK, iL, iM, iN int32
	var iO, dK, dL, dM, dN, iP, iQ, iR, iS, iT, iU, iV, dO, l, dP, iW int32
	var dQ, iX, dR, iY, iZ, V, bG, i0, i1, W, dS, dT, i2, dU, i3, dV int32
	var i4, i5, dW, dX, dY, dZ, d0, d1, i6, i7, d2, aV, d3, d4, d5, d6 int32
	var bH, bI, bJ, aW, aj, d7, d8, i8, i9, ja, jb, jc, jd, bK, d9, ea int32
	var je, eb, jf, bL, ec, ed, ee, ef, bM, eg, eh, ei, ej, jg, ak, ek int32
	var el, em, en, aX, eo, ep, eq, jh, ji, er, al, es, et, jj, eu, jk int32
	var bN, ev, ew, bO, ex, ey, ez, eA, O, jl, eB, jm, eC, jn, eD, jo int32
	var k, eE, jp, eF, jq, eG, jr, js, X, eH, eI, jt, eJ, ju, eK, jv int32
	var jw, am, jx, jy, aB, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var P, Y, jz, eW, jA, eX, jB, jC, aY, Z, bP, eY, eZ, e0, jD, e1 int32
	var jE, e2, jF, jG, e3, e4, e5, e6, e7, e8, bQ, jH, jI, aC, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, bR, fm, fn, aa, jJ int32
	var fo, jK, fp, jL, jM, d, bS, fq, fr, aD, jN, fs, jO, jP, bT, ft int32
	var jQ, fu, fv, jR, aZ, fw, jS, aE, bU, fx, bV, fy, fz, fA, fB, aF int32
	var fC, bW, bX, bY, jT, jU, bZ, fD, jV, b0, fE, jW, fF, fG, D, jX int32
	var jY, jZ, j0, j1, a0, fH, fI, j2, j3, j4, fJ, j5, j6, fK, j7, j8 int32
	var j9, ka, kb, fL, kc, kd, ke, kf, E, kg, kh, ki, kj, kk, a1, fM int32
	var fN, kl, km, aG, fO, a2, F, kn, ko, kp, kq, kr, a3, fP, fQ, b1 int32
	var b2, Q, fR, h, fS, fT, fU, fV, fW, fX, ks, b3, kt, aH, fY, fZ int32
	var ku, kv, kw, b4, b5, f0, ab, kx, f1, ky, f2, kz, kA, w, f3, f4 int32
	var f5, kB, kC, a4, a5, f6, f7, f8, f9, an, aI, ga, gb, kD, kE, gc int32
	var a6, gd, ge, gf, gg, gh, gi, gj, gk, kF, gl, kG, gm, kH, kI, i int32
	var b6, b7, gn, kJ, kK, ao, b8, gp, gq, gr, kL, kM, kN, kO, kP, kQ int32
	var kR, kS, gs, gt, kT, ac, ap, gu, gv, kU, gw, kV, gx, kW, kX, gy int32
	var gz, gA, gB, gC, gD, gE, a7, a8, b9, gF, gG, n, o, p, x, y int32
	var z, A, B, a9, gH, gI, ca, gJ, gK, aq, ar, as, at, aJ, gL, aK int32
	var gM, gN, ba, gO, gP, gQ, gR, bb, gS, gT, gU, gV, gW, aL, aM, aN int32
	var R, gX, gY, G, H, t, gZ, g0, bc, g1, g2, bd, g3, g4, aO, be int32
	var kY, kZ, k0, bf, g5, g6, bg, g7, g8, g9, aP, aQ int32
	var k1, k2, k3, ha, hb int64
	var k4, k5, au, av, k6 float64
	_, _ = hi, k0
	hc = m.G0
	b = hc - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cb = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hd
	k1 = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k1
	if l3 == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto l
	}
	if aR == 0 {
		goto Q
	}
	cc = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto R
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 30434
	hg = m.G10
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, aS+123345, b)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto v
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g7 {
		goto v
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g8
	if g8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	g9 = m.G1
	Fn12445(m, g9+70482, 718, g9+903)
	a = m.M
	aP = 0
	aQ = b
n:
	m.G0 = aQ + 112
	return aP
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == 0 {
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g5 {
		goto m
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g6
	if g6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 30434
	kY = m.G10
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, be+123345, b+32)
	a = m.M
	goto l
a1:
	aO = ad + 2
	goto g
a2:
	aO = ad + 3
	goto g
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
a3:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[93])))
	if hr == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(bq)+84))
	ht = m.G38
	if bq == ht {
		goto h
	}
	if hs&134217728 != 0 {
		goto h
	}
	hu = m.G38
	hv = m.Env.PyType_IsSubtype(m, bq, hu)
	a = m.M
	if hv != 0 {
		goto h
	}
	hw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hx = m.G82
	if hw == hx {
		goto h
	}
	af = m.Env.PyObject_Repr(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	cn = 719
	if af == 0 {
		gJ = cn
		goto S
	}
	br = 0
	hy = m.G23
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	Fn12435(m, hz, af, br, br)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
T:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	aq = cq
	ar = j
	as = cn
	at = br
i:
	aJ = aq
	gL = ar
	aK = 0
	gM = as
	gN = at
a4:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto w
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gO {
		goto w
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gP
	if gP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gQ {
		goto x
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gR
	if gR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bb == 0 {
		goto y
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gS {
		goto y
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gT
	if gT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gU {
		goto z
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gV
	if gV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	gW = m.G1
	Fn12445(m, gW+70482, gM, gW+903)
	a = m.M
	aL = 0
	aM = b
	aN = gL
	R = gN
p:
	if R == 0 {
		goto A
	}
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gX {
		goto A
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gY
	if gY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	G = aL
	H = aN
	t = aM
j:
	if H == 0 {
		goto B
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gZ {
		goto B
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g0
	if g0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if bc == 0 {
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g1 {
		goto C
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g2
	if g2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if bd == 0 {
		aP = G
		aQ = t
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g3 {
		aP = G
		aQ = t
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g4
	if g4 != 0 {
		aP = G
		aQ = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aP = G
	aQ = t
	goto n
U:
	ch = (2 - l2) & 3
	if ch == 0 {
		bp = l2
		goto a5
	}
	bn = l2
	bo = b + 56 + l2<<2
	ci = ch
a6:
	hl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if hl == 0 {
		aO = bn
		goto g
	}
	cj = bn + 1
	ck = ci + -1
	if ck != 0 {
		bn = cj
		bo = bo + 4
		ci = ck
		goto a6
	}
	bp = cj
a5:
	if uint32(l2+1) < 3 {
		goto o
	}
	ad = bp
	ae = b + 56 + bp<<2
a7:
	hm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hm == 0 {
		aO = ad
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if hn != 0 {
		goto a8
	}
	aO = ad + 1
	goto g
aY:
	bm = 0
	hj = m.G1
	hk = Fn12564(m, l3, cc, b+64, bm, b+56, l2, aR, hj+70611, bm)
	a = m.M
	if hk < bm {
		goto l
	}
	goto U
Q:
	if l2 != 2 {
		goto a0
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cg {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cg + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	goto o
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ce {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ce + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = 0
	he = m.G1
	hf = Fn12564(m, l3, cc, b+64, bj, b+56, l2, aR, he+70611, bj)
	a = m.M
	if hf < bj {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto U
aZ:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cd {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cd + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	goto R
a8:
	ho = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if ho == 0 {
		goto a1
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if hp == 0 {
		goto a2
	}
	cl = ad + 4
	if cl != 2 {
		ad = cl
		ae = ae + 16
		goto a7
	}
	goto o
S:
	gK = 0
	aq = gK
	ar = j
	as = gJ
	at = gK
	goto i
h:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hA = m.G38
	if cr == hA {
		goto V
	}
	hB = m.G38
	hC = m.Env.PyType_IsSubtype(m, cr, hB)
	a = m.M
	if hC != 0 {
		goto V
	}
	e = j
bd:
	hD = m.G31
	if e == hD {
		goto W
	}
	hE = m.G30
	if e == hE {
		goto W
	}
	hF = m.G5
	if e != hF {
		goto be
	}
W:
	hG = m.G31
	cw = base.B2i32(e == hG)
bf:
	if cw != 0 {
		goto bg
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		G = cx
		H = e
		t = b
		goto j
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	G = cz
	H = e
	t = b
	goto j
V:
	bs = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	if bs == 0 {
		gJ = 721
		goto S
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = bs
	goto bd
D:
	aq = 0
	ar = e
	as = ca
	at = cD
	goto i
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 == 0 {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
E:
	aJ = x
	gL = y
	aK = z
	gM = A
	gN = B
	goto a4
b:
	x = n
	y = e
	z = o
	A = p
	B = 0
	goto c
be:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cu <= cv {
		cw = cv
		goto bf
	}
	n = 0
	o = cu
	p = 722
	goto b
bg:
	hH = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[94])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if cB == 0 {
		goto bh
	}
	hJ = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	q = hJ
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	cC = 725
	cD = 0
	if q == cD {
		ca = cC
		goto D
	}
	hL = m.G31
	if q == hL {
		goto Y
	}
	hM = m.G30
	if q == hM {
		goto Y
	}
	hN = m.G5
	if q != hN {
		goto bj
	}
Y:
	hO = m.G31
	cG = base.B2i32(q == hO)
bk:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	if cG != 0 {
		goto bl
	}
	hP = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[95])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if cK == 0 {
		goto bm
	}
	hR = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	r = hR
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	if r == 0 {
		ca = cC
		goto D
	}
	hT = m.G31
	if r == hT {
		goto aa
	}
	hU = m.G30
	if r == hU {
		goto aa
	}
	hV = m.G5
	if r != hV {
		goto bo
	}
aa:
	hW = m.G31
	cN = base.B2i32(r == hW)
bp:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	if cN == cQ {
		goto bq
	}
bl:
	hX = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[94])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if cS == 0 {
		goto br
	}
	hZ = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	g = hZ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto bt
	}
	ca = 726
	goto D
bh:
	hK = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	q = hK
	goto bi
ac:
	n = 0
	o = gG
	p = 725
	goto b
bj:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cF < cE {
		gG = cE
		goto ac
	}
	cG = cF
	goto bk
F:
	gF = 0
	n = gF
	o = gF
	p = b9
	goto b
q:
	n = 0
	o = a7
	p = a8
	goto b
ad:
	jJ = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[96])))
	jK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if fp == 0 {
		goto bu
	}
	jL = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, aa, fo)
	a = m.M
	d = jL
bv:
	bS = 726
	if d == 0 {
		b9 = bS
		goto F
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fq {
		goto ae
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fr
	if fr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jN = m.G35
	if aD != jN {
		goto bw
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = m.G35
	if fs != jO {
		goto bx
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	k5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(k4, k5) == 0 {
		goto d
	}
	h = 1
a:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fS {
		goto af
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	if fT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		goto ag
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if h == 0 {
		goto G
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fW
	fX = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[97])))
	b3 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[98])))
	kt = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ks, b3, kt)
	a = m.M
	if aH == fW {
		goto by
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	ab = aH
bA:
	kx = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[99])))
	ky = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if f2 == 0 {
		goto bB
	}
	kz = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, ab, f1)
	a = m.M
	w = kz
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	f3 = 727
	if w == 0 {
		b9 = f3
		goto F
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f4 {
		goto ah
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	if f5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kC = m.G43
	if kB == kC {
		goto bD
	}
	an = 0
	aI = w
	ga = b + 68
	gb = -2147483647
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kE
	gc = 0
	a6 = Fn12434(m, aI, ga, gb, gc)
	a = m.M
	if an == gc {
		goto H
	}
	gd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gd {
		goto H
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ge
	if ge != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gg {
		goto ai
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gh
	if gh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ai:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gi
	if a6 == gi {
		a7 = gf
		a8 = f3
		goto q
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gj {
		goto G
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gk
	if gk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	kF = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[94])))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(kG)+72))
	if gm == 0 {
		goto bF
	}
	kH = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	i = kH
bG:
	b6 = 0
	b7 = 729
	if i == b6 {
		a7 = b6
		a8 = b7
		goto q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kJ = m.G36
	kK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[101])))
	if gn != kJ {
		goto bH
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b8&1 == 0 {
		goto bI
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gp {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = ao
bK:
	gu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gu {
		goto aj
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gv
	if gv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	kU = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[94])))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(kV)+76))
	if gx == 0 {
		goto bL
	}
	kW = m.T0[gx].(func(*base.Module, int32, int32, int32) int32)(m, c, gw, ap)
	a = m.M
	gy = kW
bM:
	gz = 0
	if gy < gz {
		a7 = gz
		a8 = b7
		goto q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gA {
		goto ak
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gB
	if gB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gC = m.G5
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < gD {
		G = gC
		H = e
		t = b
		goto j
	}
	gE = m.G5
	*(*int32)(unsafe.Add(a, uint32(gE))) = gD + 1
	G = gE
	H = e
	t = b
	goto j
bq:
	h6 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[102])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if cY == 0 {
		goto bN
	}
	h8 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	s = h8
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	cZ = 732
	if s == 0 {
		b9 = cZ
		goto F
	}
	ia = m.G31
	if s == ia {
		goto al
	}
	ib = m.G30
	if s == ib {
		goto al
	}
	ic = m.G5
	if s != ic {
		goto bP
	}
al:
	id = m.G31
	c2 = base.B2i32(s == id)
bQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto am
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	if c2 == bw {
		goto bR
	}
	P = e
	Y = bw
I:
	jz = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[102])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eX == 0 {
		goto bS
	}
	jB = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	aY = jB
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	if aY != 0 {
		goto bU
	}
	e5 = 0
bV:
	fg = e5
	fh = 750
bW:
	x = 0
	y = P
	z = fg
	A = fh
	B = Y
	goto c
bm:
	hS = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	r = hS
	goto bn
bo:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cM < cL {
		gG = cL
		goto ac
	}
	cN = cM
	goto bp
br:
	h0 = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	g = h0
	goto bs
bt:
	cT = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[97])))
	bt = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[103])))
	h2 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, h1, bt, h2)
	a = m.M
	if aw == 0 {
		goto bX
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cU + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	aa = aw
	goto ad
bX:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto an
	}
	h3 = m.G11
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, cV, h4)
	a = m.M
	if h5 != 0 {
		goto bZ
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	n = bu
	o = bu
	p = 726
	goto b
an:
	bv = Fn12448(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	if bv != 0 {
		aa = bv
		goto ad
	}
	cW = 0
	n = cW
	o = cW
	p = 726
	goto b
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bN:
	h9 = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	s = h9
	goto bO
bP:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if c1 < c0 {
		a7 = c0
		a8 = cZ
		goto q
	}
	c2 = c1
	goto bQ
ao:
	Fn12574(m, u, J, I, K)
	a = m.M
	fn = 0
	n = fn
	o = fn
	p = fm
	goto b
ap:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(fj))) = bR
	*(*int32)(unsafe.Add(a, uint32(fk))) = bR
	*(*int32)(unsafe.Add(a, uint32(fi))) = bR
	fm = fl
	goto ao
bR:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(u)+92))
	bx = ie
b0:
	S = *(*int32)(unsafe.Add(a, uint32(bx)))
	if S == 0 {
		goto b1
	}
	ig = m.G5
	if S != ig {
		goto b2
	}
b1:
	c5 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if c5 != 0 {
		bx = c5
		goto b0
	}
	by = 0
	I = by
	J = by
	K = by
b3:
	c8 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[97])))
	bA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[104])))
	ij = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ii, bA, ij)
	a = m.M
	if ax == 0 {
		goto b4
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c9 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = c9 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	L = ax
b6:
	in = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[105])))
	io = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dd == 0 {
		goto b7
	}
	ip = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, L, dc)
	a = m.M
	v = ip
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	if v == 0 {
		az = L
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto aq
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	ir = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[106])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dh == 0 {
		goto b9
	}
	it = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	T = it
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto cb
	}
	az = 0
r:
	Fn12417(m, az)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	iy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12417(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	iz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12417(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	dA = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if dA == aA {
		dB = aA
		goto cc
	}
	iA = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dB = iA
cc:
	iB = m.G79
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.G80
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = Fn12481(m, dB, iE, iC)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if iF == 0 {
		goto cd
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = dC
	if ai == dC {
		goto J
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	iG = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[107])))
	dF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dF {
		dG = bE
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dF + 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[107])))
	dG = iI
ce:
	Fn12574(m, u, J, I, K)
	a = m.M
	f = dG
s:
	dH = 0
	bF = 744
	dI = m.Env.PyObject_Size(m, e)
	a = m.M
	if dI != -1 {
		goto cf
	}
	x = 0
	y = e
	z = dH
	A = bF
	B = f
	goto c
b2:
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
cg:
	bz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c7 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c7 + 1
ch:
	ih = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	I = S
	J = bz
	K = ih
	goto b3
cf:
	ak = m.Env.PyLong_FromSsize_t(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	if ak != 0 {
		goto ci
	}
	x = 0
	y = e
	z = dH
	A = bF
	B = f
	goto c
cd:
	if ai != 0 {
		goto cj
	}
	dJ = 0
ck:
	iK = m.G75
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.G74
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = Fn12481(m, dJ, iN, iL)
	a = m.M
	if iO == 0 {
		goto cl
	}
	dK = m.G1
	Fn12445(m, dK+70482, 735, dK+903)
	a = m.M
	dL = b + 100
	dM = b + 104
	dN = b + 108
	Fn12582(m, u, dL, dM, dN)
	a = m.M
	iP = m.Env.PyThreadState_Get(m)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12473(m, iP, iQ, iR, iS)
	a = m.M
	fi = dN
	fj = dM
	fk = dL
	fl = 739
	goto ap
b4:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto ar
	}
	ik = m.G11
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_GivenExceptionMatches(m, da, il)
	a = m.M
	if im != 0 {
		goto cm
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	az = db
	goto r
ar:
	bB = Fn12448(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	if bB != 0 {
		L = bB
		goto b6
	}
	az = 0
	goto r
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
b7:
	iq = m.Env.PyObject_GetAttr(m, L, dc)
	a = m.M
	v = iq
	goto b8
b9:
	iu = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	T = iu
	goto ca
cb:
	iv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iw = m.G43
	if iv == iw {
		goto cn
	}
	N = 0
	U = v
	aT = b + 68
	aU = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	dm = 0
	ah = Fn12434(m, U, aT, aU, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if N == dm {
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto L
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dp {
		goto as
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dq
	if dq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ah != 0 {
		goto co
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = ix
	goto r
cn:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < di {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = di + 1
cp:
	dj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dj {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	bC = 3
	bD = b + 64
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dk {
		N = ay
		U = ag
		aT = bD
		aU = bC
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dl
	if dl != 0 {
		N = ay
		U = ag
		aT = bD
		aU = bC
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	N = ay
	U = ag
	aT = bD
	aU = bC
	goto K
co:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dt
	if J == dt {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < du {
		goto M
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dv
	if dv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if I == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if K == 0 {
		f = ah
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dy {
		f = ah
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dz
	if dz != 0 {
		f = ah
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = ah
	goto s
cj:
	iJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dJ = iJ
	goto ck
cl:
	iT = m.G70
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = Fn12573(m, u, iU)
	a = m.M
	if iV == 0 {
		fm = 735
		goto ao
	}
	dO = m.G1
	Fn12445(m, dO+70482, 735, dO+903)
	a = m.M
	Fn12582(m, u, b+108, b+104, b+100)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dP + 1
cr:
	iW = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[94])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if dR == 0 {
		goto cs
	}
	iY = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	V = iY
ct:
	bG = 741
	if V != 0 {
		goto cu
	}
	d5 = 0
	d6 = bG
cv:
	bH = 0
	bI = d5
	bJ = d6
au:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	Fn12417(m, bI)
	a = m.M
	Fn12417(m, bH)
	a = m.M
	Fn12583(m, aW, b+84, b+80, b+76)
	a = m.M
	Fn12582(m, aW, b+96, b+92, b+88)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12574(m, aW, i8, i9, ja)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12473(m, aW, jb, jc, jd)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	fi = b + 76
	fj = b + 80
	fk = b + 84
	fl = bJ
	goto ap
cs:
	iZ = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	V = iZ
	goto ct
cw:
	d9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d9 {
		goto aw
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ea
	if ea != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aw:
	je = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < eb {
		goto cx
	}
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(jf))) = eb + 1
cx:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ec = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ec {
		goto ax
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ed
	if ed != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn12574(m, u, J, I, K)
	a = m.M
	jg = m.G5
	G = jg
	H = e
	t = b
	goto j
cu:
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[101])))
	W = Fn12633(m, V, i1, 1)
	a = m.M
	if W == 0 {
		bH = V
		bI = 0
		bJ = bG
		goto au
	}
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aB:
	i2 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[94])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(i3)+76))
	if dV == 0 {
		goto cy
	}
	i4 = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, c, dU, W)
	a = m.M
	dW = i4
cz:
	dX = 0
	if dW < dX {
		bH = dX
		bI = W
		bJ = bG
		goto au
	}
	dY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dY {
		goto aC
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dZ
	if dZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d0 + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	d1 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d2 = 0
	aV = m.Env.PyObject_VectorcallMethod(m, i7, b+64, int32(-2147483645), d2)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto aD
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if aV != 0 {
		goto cw
	}
	d5 = d2
	d6 = 742
	goto cv
cy:
	i5 = m.Env.PyObject_SetAttr(m, c, dU, W)
	a = m.M
	dW = i5
	goto cz
ci:
	ek = 0
	el = Fn12663(m, f, ak)
	a = m.M
	if !(ek <= el) {
		x = 0
		y = e
		z = ek
		A = bF
		B = f
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	if el == aX {
		goto cB
	}
	eo = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ep <= 1073741823 {
		goto cC
	}
	aL = eo
	aM = b
	aN = e
	R = f
	goto p
cB:
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[107])))
	er = Fn12664(m, f, ji)
	a = m.M
	if 0 <= er {
		goto cD
	}
	x = 0
	y = e
	z = aX
	A = 746
	B = f
	goto c
cC:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	aL = eq
	aM = b
	aN = e
	R = f
	goto p
cD:
	if er != 0 {
		goto cE
	}
	O = e
cF:
	jl = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[110])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eC == 0 {
		goto cG
	}
	jn = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	k = jn
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto cI
	}
	aq = 0
	ar = O
	as = 748
	at = f
	goto i
cG:
	jo = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	k = jo
	goto cH
aF:
	eD = 0
	x = eD
	y = e
	z = eD
	A = es
	B = f
	goto c
cE:
	al = m.Env.PyMemoryView_FromObject(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	es = 747
	if al == 0 {
		x = 0
		y = e
		z = aX
		A = es
		B = f
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = et + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	jj = m.G5
	if f != jj {
		goto cK
	}
	bN = 0
aG:
	ev = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ev {
		goto aH
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ew
	if ew != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	bO = m.Env.PySequence_GetSlice(m, al, bN, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if bO == 0 {
		goto aF
	}
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto aI
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ey
	if ey != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto aJ
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eA
	if eA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	O = bO
	goto cF
cK:
	eu = Fn12641(m, f)
	a = m.M
	if eu != -1 {
		bN = eu
		goto aG
	}
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk != 0 {
		goto aF
	}
	bN = -1
	goto aG
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eE + 1
cL:
	jp = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[106])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eG == 0 {
		goto cM
	}
	jr = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, c, eF)
	a = m.M
	X = jr
cN:
	eH = 0
	eI = 748
	if X != 0 {
		goto cO
	}
	x = eH
	y = O
	z = 0
	A = eI
	B = f
	goto c
cM:
	js = m.Env.PyObject_GetAttr(m, c, eF)
	a = m.M
	X = js
	goto cN
cO:
	jt = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[111])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eK == 0 {
		goto cP
	}
	jv = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, c, eJ)
	a = m.M
	am = jv
cQ:
	if am != 0 {
		goto cR
	}
	x = eH
	y = O
	z = X
	A = eI
	B = f
	goto c
cP:
	jw = m.Env.PyObject_GetAttr(m, c, eJ)
	a = m.M
	am = jw
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aB = m.Env.PyObject_VectorcallMethod(m, jy, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aL:
	eP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eP {
		goto aM
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eQ
	if eQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto aN
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aN:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eT
	if aB == 0 {
		aq = eT
		ar = O
		as = 748
		at = f
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eU {
		P = O
		Y = f
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eV
	if eV != 0 {
		P = O
		Y = f
		goto I
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	P = O
	Y = f
	goto I
bS:
	jC = m.Env.PyObject_GetAttr(m, c, eW)
	a = m.M
	aY = jC
	goto bT
cS:
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e6 {
		goto aO
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e7
	if e7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e8 + 1
cT:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, jI, b+64, int32(-2147483647), bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aP
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aC != 0 {
		goto cU
	}
	fg = bQ
	fh = 751
	goto bW
bU:
	Z = Fn12632(m, aY, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	if Z == 0 {
		aq = 0
		ar = P
		as = 750
		at = Y
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eY {
		goto aQ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eZ
	if eZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aQ:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	jD = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[102])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jE)+76))
	if e2 == e0 {
		goto cV
	}
	jF = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, c, e1, Z)
	a = m.M
	e3 = jF
cW:
	e4 = 0
	if e4 <= e3 {
		goto cS
	}
	e5 = e4
	goto bV
cV:
	jG = m.Env.PyObject_SetAttr(m, c, e1, Z)
	a = m.M
	e3 = jG
	goto cW
cU:
	fb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fb {
		goto aR
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fc
	if fc != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < fe {
		aL = fd
		aM = b
		aN = P
		R = Y
		goto p
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = fe + 1
	aL = ff
	aM = b
	aN = P
	R = Y
	goto p
bu:
	jM = m.Env.PyObject_GetAttr(m, aa, fo)
	a = m.M
	d = jM
	goto bv
e:
	fR = 0
	if Q < fR {
		n = d
		o = fR
		p = bS
		goto b
	}
	h = Q
	goto a
O:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	Q = b1
	goto e
cX:
	kn = m.G31
	if F == kn {
		goto aS
	}
	ko = m.G30
	if F == ko {
		goto aS
	}
	kp = m.G5
	if F != kp {
		goto cY
	}
aS:
	kq = m.G31
	a3 = base.B2i32(F == kq)
cZ:
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fP {
		Q = a3
		goto e
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fQ
	if fQ != 0 {
		Q = a3
		goto e
	}
	b1 = a3
	b2 = F
	goto O
t:
	n = d
	o = 0
	p = bS
	goto b
aT:
	F = m.Env.PyObject_RichCompare(m, g, d, int32(5))
	a = m.M
	if F != 0 {
		goto cX
	}
	goto t
u:
	h = int32(uint32(a2^-1) >> 31)
	goto a
P:
	if aG != 0 {
		goto c0
	}
	h = 1
	goto a
d:
	h = 0
	goto a
c1:
	kl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	km = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = kl - km
	goto P
f:
	E = m.Env.PyObject_RichCompare(m, g, d, int32(5))
	a = m.M
	if E == 0 {
		goto t
	}
	kg = m.G31
	if E == kg {
		goto aU
	}
	kh = m.G30
	if E == kh {
		goto aU
	}
	ki = m.G5
	if E != ki {
		goto c2
	}
aU:
	kj = m.G31
	a1 = base.B2i32(E == kj)
c3:
	fM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fM {
		Q = a1
		goto e
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fN
	if fN != 0 {
		Q = a1
		goto e
	}
	b1 = a1
	b2 = E
	goto O
bw:
	jR = m.G36
	if aD != jR {
		goto c4
	}
	aZ = 1
	if g == d {
		h = aZ
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jS = m.G36
	if fw != jS {
		goto c5
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE != bU {
		goto c6
	}
	aF = int32(uint32(aE) >> 3)
c7:
	if aF == 0 {
		h = aZ
		goto a
	}
	if aF == 1 {
		goto c1
	}
	fC = aF<<2 + 8
	bW = g + fC
	bX = aF
	bY = d + fC
c8:
	jT = *(*int32)(unsafe.Add(a, uint32(bW)))
	jU = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = jT - jU
	if uint32(bX) < 2 {
		aG = bZ
		goto P
	}
	fD = -4
	if bZ == 0 {
		bW = bW + fD
		bX = bX + -1
		bY = bY + fD
		goto c8
	}
	aG = bZ
	goto P
bx:
	jP = m.G36
	if fs != jP {
		goto f
	}
	au = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bT) {
		goto c9
	}
	ft = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ge(au, base.F64_convert_i32_s(jQ*(ft-bT&3))) == 0 {
		goto d
	}
	h = ft
	goto a
c9:
	if uint64(base.I64_reinterpret_f64(au)<<1) < 18437736874454810624 {
		goto da
	}
	if base.F64_ge(au, float64(0)) == 0 {
		goto d
	}
	h = 1
	goto a
da:
	fu = bT & 3
	if base.F64_ge(au, float64(0)) == 0 {
		goto db
	}
	fv = 1
	if uint32(fv) < uint32(fu) {
		h = fv
		goto a
	}
	if base.F64_lt(au, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto aT
db:
	if fu == 0 {
		goto d
	}
	if base.F64_gt(au, float64(-1.073741824e+09)) == 0 {
		goto aT
	}
	h = 1
	goto a
c4:
	j2 = m.G17
	if aD != j2 {
		goto dc
	}
	if g != d {
		goto dd
	}
	h = 1
	goto a
c5:
	jV = m.G35
	if fw != jV {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(b0) {
		goto de
	}
	fE = 1
	jW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_le(av, base.F64_convert_i32_s(jW*(fE-b0&3))) != 0 {
		h = fE
		goto a
	}
	goto d
c6:
	fx = 3
	bV = aE & fx
	fy = bU & fx
	if !(uint32(bV) <= uint32(fy)) {
		a2 = -1
		goto u
	}
	if !(uint32(fy) <= uint32(bV)) {
		a2 = 1
		goto u
	}
	fz = 3
	fA = int32(uint32(aE) >> (uint(fz) % 32))
	fB = (fA - int32(uint32(bU)>>(uint(fz)%32))) * (1 - bV)
	if fB != 0 {
		a2 = fB
		goto u
	}
	aF = fA
	goto c7
de:
	if uint64(base.I64_reinterpret_f64(av)<<1) < 18437736874454810624 {
		goto df
	}
	if base.F64_le(av, float64(0)) == 0 {
		goto d
	}
	h = aZ
	goto a
df:
	fF = b0 & 3
	if base.F64_ge(av, float64(0)) == 0 {
		goto dg
	}
	fG = 1
	if uint32(fG) < uint32(fF) {
		goto d
	}
	if base.F64_lt(av, float64(1.073741824e+09)) != 0 {
		h = fG
		goto a
	}
dh:
	D = m.Env.PyObject_RichCompare(m, g, d, int32(5))
	a = m.M
	if D == 0 {
		goto t
	}
	jX = m.G31
	if D == jX {
		goto aV
	}
	jY = m.G30
	if D == jY {
		goto aV
	}
	jZ = m.G5
	if D != jZ {
		goto di
	}
aV:
	j0 = m.G31
	a0 = base.B2i32(D == j0)
dj:
	fH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fH {
		Q = a0
		goto e
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fI
	if fI == 0 {
		b1 = a0
		b2 = D
		goto O
	}
	Q = a0
	goto e
dg:
	if fF == 0 {
		h = aZ
		goto a
	}
	if base.F64_gt(av, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto dh
di:
	j1 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	a0 = j1
	goto dj
dc:
	j6 = m.G37
	if aD != j6 {
		goto dk
	}
	if g != d {
		goto dl
	}
	h = 1
	goto a
dd:
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j4 = m.G17
	if j3 != j4 {
		goto f
	}
	fJ = m.Env.PyUnicode_Compare(m, g, d)
	a = m.M
	if fJ != -1 {
		goto dm
	}
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto t
	}
dm:
	h = int32(uint32(fJ^-1) >> 31)
	goto a
dk:
	kb = m.G38
	if aD != kb {
		goto f
	}
	if g != d {
		goto dn
	}
	h = 1
	goto a
dl:
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j7 = m.G37
	if fK == j7 {
		j8 = Fn12665(m, g, d)
		a = m.M
		h = j8
		goto a
	}
	j9 = m.G38
	if fK != j9 {
		goto f
	}
	ka = Fn12666(m, g, d)
	a = m.M
	h = ka
	goto a
dn:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kc = m.G38
	if fL == kc {
		kd = Fn12667(m, g, d)
		a = m.M
		h = kd
		goto a
	}
	ke = m.G37
	if fL != ke {
		goto f
	}
	kf = Fn12668(m, g, d)
	a = m.M
	h = kf
	goto a
c2:
	kk = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	a1 = kk
	goto c3
c0:
	if aE&2 != 0 {
		goto do
	}
	fO = aG
dp:
	a2 = fO
	goto u
do:
	fO = 0 - aG
	goto dp
cY:
	kr = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	a3 = kr
	goto cZ
by:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto aW
	}
	ku = m.G11
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, fZ, kv)
	a = m.M
	if kw != 0 {
		goto dq
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	n = b4
	o = b4
	p = 727
	goto b
aW:
	b5 = Fn12448(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	if b5 != 0 {
		ab = b5
		goto bA
	}
	f0 = 0
	n = f0
	o = f0
	p = 727
	goto b
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
bB:
	kA = m.Env.PyObject_GetAttr(m, ab, f1)
	a = m.M
	w = kA
	goto bC
bD:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = f6 + 1
dr:
	f7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f7 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7 + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	f8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f8 {
		goto aX
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f9
	if f9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	an = a4
	aI = a5
	ga = b + 64
	gb = 2
	goto bE
bF:
	kI = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	i = kI
	goto bG
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if ac == 0 {
		n = i
		o = b6
		p = b7
		goto b
	}
	ap = ac
	goto bK
dt:
	gs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gq != 0 {
		goto du
	}
	gt = gs
dv:
	kT = m.Env.PyLong_FromLong(m, gt+1)
	a = m.M
	ac = kT
	goto k
bH:
	kQ = m.G35
	if gn != kQ {
		goto dw
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	kR = m.Env.PyFloat_FromDouble(m, base.F64_add(k6, float64(1)))
	a = m.M
	ac = kR
	goto k
bI:
	gq = b8 & 2
	gr = int32(uint32(b8) >> 3)
	if gr == 1 {
		goto dt
	}
	if gr != 2 {
		goto dx
	}
	k2 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	k3 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ha = k2<<30 | k3
	if gq != 0 {
		goto dy
	}
	hb = ha
dz:
	kL = m.Env.PyLong_FromLongLong(m, hb+1)
	a = m.M
	ac = kL
	goto k
dx:
	kM = m.G36
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+48))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	ac = kP
	goto k
dy:
	hb = 0 - ha
	goto dz
dw:
	kS = m.Env.PyNumber_InPlaceAdd(m, i, ao)
	a = m.M
	ac = kS
	goto k
du:
	gt = 0 - gs
	goto dv
bL:
	kX = m.Env.PyObject_SetAttr(m, c, gw, ap)
	a = m.M
	gy = kX
	goto bM
}
func Fn12683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var da, il, b, b0, aY, db, b1, dc, b2, dd, b3, de, b4, df, b5, dg int32
	var b6, im, in, b7, dh, b8, di, b9, dj, ca, dk, cb, dl, aZ, io, ip int32
	var iq, cc, ir, is, dm, cd, dn, ce, it, do, dp, cf, S, T, iu, iv int32
	var iw, ix, dq, U, cg, ch, aw, V, dr, iy, ci, iz, ax, ds, dt, iA int32
	var iB, iC, a0, cj, H, iD, du, iE, dv, iF, iG, j, dw, dx, dy, ck int32
	var dz, dA, iH, iI, a1, cl, dB, dC, dD, dE, W, dF, dG, ay, cm, c int32
	var dH, dI, dJ, dK, X, dL, iJ, iK, dM, az, dN, dO, dP, dQ, dR, aA int32
	var aB, iL, cn, I, iM, dS, co, dT, cp, dU, iN, dV, dW, dX, iO, cq int32
	var iP, aC, dY, dZ, iQ, iR, iS, d0, n, iT, d1, iU, d2, iV, iW, k int32
	var d3, d4, iX, iY, Y, Z, d5, d6, cr, cs, d7, d8, v, J, a2, a3 int32
	var iZ, i0, d9, d, ea, eb, a4, ec, ed, ee, ef, i1, i2, eg, eh, a5 int32
	var ei, i3, ej, a6, ek, el, aD, i4, i5, i6, i7, ct, em, en, i8, i9 int32
	var ja, aE, eo, aF, ep, cu, cv, eq, er, g, es, et, cw, jb, cx, aa int32
	var aG, eu, ev, ew, ex, jc, ey, ez, jd, je, jf, jg, jh, eA, eB, aH int32
	var ab, eC, eD, ji, cy, jj, aI, eE, eF, jk, jl, jm, eG, cz, w, jn int32
	var jo, ac, ad, eH, eI, cA, cB, eJ, eK, x, a7, K, a8, eL, cC, eM int32
	var eN, eO, eP, eQ, cD, eR, a9, eS, eT, eU, ba, eV, eW, eX, bb, eY int32
	var eZ, f, bc, e0, e1, e2, e3, e4, bd, e5, e6, aJ, be, e7, e8, e9 int32
	var fa, jp, L, y, jq, fb, jr, js, jt, ju, jv, cE, fc, cF, fd, jw int32
	var fe, cG, ff, jx, jy, cH, cI, cJ, fg, jz, jA, aK, fh, jB, cK, jC int32
	var aL, fi, fj, jD, jE, jF, fk, o, jG, fl, jH, fm, jI, jJ, p, fn int32
	var fo, fp, jK, jL, aM, aN, fq, fr, cL, cM, fs, ft, z, N, bf, bg int32
	var jM, jN, fu, bh, fv, fw, fx, fy, cN, fz, fA, bi, fB, fC, fD, bj int32
	var fE, fF, fG, bk, fH, fI, fJ, bl, jO, fK, bm, bn, fL, fM, fN, fO int32
	var fP, fQ, fR, e, h, i, fS, fT, jP, cO, jQ, aO, fU, fV, jR, jS int32
	var jT, cP, O, jU, fW, jV, fX, jW, jX, q, fY, fZ, f0, jY, jZ, ae int32
	var aP, f1, f2, cQ, cR, f3, f4, P, bo, bp, bq, f5, j0, br, f6, f7 int32
	var f8, f9, bs, ga, gb, bt, gc, gd, ge, j1, af, j2, j3, gf, cS, aQ int32
	var r, gg, gh, gi, gj, j4, gk, j5, j6, gl, j7, j8, j9, ka, gm, cT int32
	var bu, gn, gp, gq, gr, gs, gt, gu, cU, gv, gw, gx, cV, ag, ah, ai int32
	var aR, A, gy, bv, kb, bw, bx, gz, gA, gB, gC, gD, gE, aj, by, bz int32
	var gF, gG, gH, gI, gJ, bA, gK, gL, gM, bB, gN, gO, gP, s, cW, kc int32
	var gQ, gR, gS, cX, gT, aS, gU, cY, gV, t, cZ, u, gW, kd, c0, ke int32
	var aT, gX, gY, kf, kg, kh, c1, Q, ki, gZ, kj, g0, kk, kl, l, g1 int32
	var g2, km, kn, ak, aU, g3, g4, c2, c3, g5, g6, B, R, bC, bD, g7 int32
	var aV, g8, g9, ha, hb, hc, hd, he, hf, bE, hg, hh, hi, hj, hk, hl int32
	var hm, al, bF, bG, ko, kp, bH, hn, ho, hp, hq, hr, hs, ht, hu, bI int32
	var hv, hw, hx, hy, hz, hA, bJ, hB, hC, hD, bK, hE, hF, hG, bL, hH int32
	var hI, c4, c5, c6, c7, c8, c9, C, D, E, F, G, bM, hJ, hK, am int32
	var an, ao, ap, aq, bN, hL, hM, bO, hN, hO, hP, ar, as, at, au, av int32
	var hQ, hR, hS, hT, hU, hV, hW, hX, bP, hY, hZ, bQ, h0, h1, bR, h2 int32
	var h3, bS, h4, h5, bT, h6, h7, aW, bU, kq, kr, ks, bV, h8, h9, bW int32
	var ia, ib, bX, ic, id, bY, ie, ig, bZ, ih, ii, ij, aX int32
	var ik, kt, ku, kv int64
	_, _, _, _, _, _ = iq, i7, ja, jf, kp, ks
	da = 0
	il = m.G0
	b = il - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	ik = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ik
	b0 = m.G1
	kt = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kv
	if l3 == da {
		goto aw
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto e
	}
	if aY == 0 {
		goto aw
	}
	db = l1 + l2<<2
	switch l2 {
	case 0:
		goto bi
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto bj
	default:
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 13256
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ + 30434
	io = m.G10
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, aZ+123345, b+48)
	a = m.M
f:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW == 0 {
		goto m
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ia {
		goto m
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ib
	if ib != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == 0 {
		goto n
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ic {
		goto n
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = id
	if id != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
n:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		goto o
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ie {
		goto o
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ig
	if ig != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bZ == 0 {
		goto p
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ih {
		goto p
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ii
	if ii != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
p:
	ij = m.G1
	Fn12445(m, ij+13217, 888, ij+903)
	a = m.M
	aX = 0
g:
	m.G0 = b + 192
	return aX
e:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bV == 0 {
		goto f
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h8 {
		goto f
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h9
	if h9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU + 13256
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU + 30434
	kq = m.G10
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, bU+123345, b+80)
	a = m.M
	goto e
bl:
	aW = T + 2
	goto c
bm:
	aW = T + 3
	goto c
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	dr = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[97])))
	ci = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[117])))
	iz = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iy, ci, iz)
	a = m.M
	if ax == V {
		goto bn
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ds {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	H = ax
bp:
	iD = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[118])))
	iE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dv == 0 {
		goto bq
	}
	iF = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, H, du)
	a = m.M
	j = iF
br:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	dw = 889
	if j != 0 {
		goto bs
	}
	dx = 0
	dy = dw
bt:
	ck = 0
	C = dx
	D = ck
	E = ck
	F = dy
	G = ck
b:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bM == 0 {
		goto q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hJ {
		goto q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hK
	if hK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
q:
	am = C
	an = D
	ao = G
	ap = E
	aq = F
d:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bN == 0 {
		goto r
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hL {
		goto r
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hM
	if hM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bO == 0 {
		goto s
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hN {
		goto s
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hO
	if hO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
s:
	hP = m.G1
	Fn12445(m, hP+13217, aq, hP+903)
	a = m.M
	ar = am
	as = an
	at = ao
	au = ap
	av = 0
aB:
	if at == 0 {
		goto t
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hQ {
		goto t
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hR
	if hR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	hS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hS {
		goto u
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hT
	if hT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if au == 0 {
		goto v
	}
	hU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hU {
		goto v
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hV
	if hV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
v:
	if ar == 0 {
		goto w
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hW {
		goto w
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hX
	if hX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP == 0 {
		goto x
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hY {
		goto x
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hZ
	if hZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bQ == 0 {
		goto y
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h0 {
		goto y
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h1
	if h1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
y:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR == 0 {
		goto z
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h2 {
		goto z
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h3
	if h3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
z:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bS == 0 {
		goto A
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h4 {
		goto A
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h5
	if h5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
A:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bT == 0 {
		aX = av
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h6 {
		aX = av
		goto g
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h7
	if h7 != 0 {
		aX = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	aX = av
	goto g
aC:
	dm = (1 - l2) & 3
	if dm == 0 {
		cf = l2
		goto bu
	}
	cd = b + 144 + l2<<2
	dn = dm
	ce = l2
bv:
	it = *(*int32)(unsafe.Add(a, uint32(cd)))
	if it == 0 {
		aW = ce
		goto c
	}
	do = ce + 1
	dp = dn + -1
	if dp != 0 {
		cd = cd + 4
		dn = dp
		ce = do
		goto bv
	}
	cf = do
bu:
	if uint32(l2+-2) < 3 {
		goto h
	}
	S = b + 144 + cf<<2
	T = cf
bw:
	iu = *(*int32)(unsafe.Add(a, uint32(S)))
	if iu == 0 {
		aW = T
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if iv != 0 {
		goto bx
	}
	aW = T + 1
	goto c
bi:
	cc = 0
	ir = m.G1
	is = Fn12564(m, l3, db, b+112, cc, b+144, l2, aY, ir+13256, cc)
	a = m.M
	if is < cc {
		goto e
	}
	goto aC
aw:
	if l2 != 5 {
		goto bk
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dh {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dh + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < di {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = di + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dj {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dj + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dk {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dk + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dl {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dl + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	goto h
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dg {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dg + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = 0
	im = m.G1
	in = Fn12564(m, l3, db, b+112, b6, b+144, l2, aY, im+13256, b6)
	a = m.M
	if in < b6 {
		goto e
	}
	if 4 < uint32(l2) {
		goto h
	}
	goto aC
ay:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < df {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = df + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b4
	goto ax
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	de = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < de {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = de + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	goto ay
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dd {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dd + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	goto az
bj:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dc + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	goto aA
bx:
	iw = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if iw == 0 {
		goto bl
	}
	ix = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if ix == 0 {
		goto bm
	}
	dq = T + 4
	if dq != 5 {
		S = S + 16
		T = dq
		goto bw
	}
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	C = c4
	D = c5
	E = c6
	F = c7
	G = c8
	goto b
bs:
	dz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dz {
		goto aD
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dA
	if dA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iI = m.G43
	if iH == iI {
		goto bI
	}
	W = 0
	dF = -2147483648
	dG = b + 116
	ay = j
bJ:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	c = Fn12434(m, ay, dG, dF, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	if W == cm {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dH {
		goto C
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dI
	if dI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto aE
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	if dK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	if c == X {
		C = X
		D = X
		E = X
		F = dw
		G = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dM = 0
	az = m.Env.PyObject_VectorcallMethod(m, iK, b+112, int32(-2147483646), dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aF
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if az != 0 {
		goto bL
	}
	dP = 0
	C = dM
	D = dP
	E = dP
	F = 890
	G = c
	goto b
bn:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto aG
	}
	iA = m.G11
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dt, iB)
	a = m.M
	if iC != 0 {
		goto bM
	}
	a0 = 0
	c4 = a0
	c5 = a0
	c6 = a0
	c7 = 889
	c8 = a0
	c9 = b + 184
	goto B
aG:
	cj = Fn12448(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	if cj != 0 {
		H = cj
		goto bp
	}
	dx = 0
	dy = 889
	goto bt
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bq:
	iG = m.Env.PyObject_GetAttr(m, H, du)
	a = m.M
	j = iG
	goto br
bI:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dB {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dB + 1
bN:
	dC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dD {
		goto aH
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	W = cl
	dF = 1
	dG = b + 112
	ay = a1
	goto bJ
bL:
	dQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dQ {
		goto aI
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dR
	if dR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	aA = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cn = iL
bP:
	I = *(*int32)(unsafe.Add(a, uint32(cn)))
	if I == 0 {
		goto bQ
	}
	iM = m.G5
	if I != iM {
		goto bR
	}
bQ:
	dS = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if dS != 0 {
		cn = dS
		goto bP
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	dV = co
bS:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	dX = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[97])))
	cq = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[104])))
	iP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cq, iP)
	a = m.M
	if aC == dW {
		goto bT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		n = aC
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dY + 1
	n = aC
aJ:
	iT = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[120])))
	iU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if d2 == 0 {
		goto bU
	}
	iV = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, n, d1)
	a = m.M
	k = iV
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	if k == 0 {
		f = n
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		goto aK
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aK:
	iX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = m.G43
	if iX == iY {
		goto bW
	}
	v = 0
	J = k
	a2 = aA
	a3 = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i0
	d9 = 0
	d = Fn12434(m, J, a2, a3, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if v == d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ec {
		goto aL
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ed
	if ed != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aL:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	if d == ee {
		f = a4
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i1 = m.G21
	if ef == i1 {
		goto bX
	}
	i2 = m.G20
	if ef != i2 {
		goto bY
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eg != 2 {
		aD = eg
		goto aM
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ei {
		ej = eh
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ei + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ej = i3
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ek {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ek + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	cu = a5
	cv = a6
aN:
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		goto aO
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = er
	if er != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aH = cu
	ab = cv
F:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eC
	eD = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[97])))
	cy = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[121])))
	jj = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cy, jj)
	a = m.M
	if aI == eC {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eE + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	w = aI
b3:
	jn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jo = m.G43
	if jn == jo {
		goto b4
	}
	x = 0
	a7 = -2147483647
	K = w
	a8 = aA
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	eL = 0
	cC = Fn12434(m, K, a8, a7, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	if x == eL {
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eM {
		goto H
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eN
	if eN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto aP
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if cC != 0 {
		goto b5
	}
	cD = eO
aQ:
	ag = 0
	ah = aH
	ai = ab
	aR = 902
	A = cD
i:
	gy = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(gy)))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(gy))) = kb
	bw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bv == 0 {
		goto I
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gz {
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gA
	if gA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
I:
	if bx == 0 {
		goto J
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gB {
		goto J
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gC
	if gC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
J:
	if bw == 0 {
		goto K
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gD {
		goto K
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gE
	if gE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bz == by {
		goto L
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gF {
		goto L
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gG
	if gG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gH
	if A == gH {
		goto M
	}
	gI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gI {
		goto M
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gJ
	if gJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bA == 0 {
		goto N
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gK {
		goto N
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gL
	if gL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
N:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gM
	bB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bB == gM {
		goto O
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gN {
		goto O
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gO
	if gO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
O:
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	s = *(*int32)(unsafe.Add(a, uint32(gP)))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(gP))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cW
	if s == cW {
		goto b6
	}
	kc = m.G5
	if s != kc {
		goto b7
	}
b6:
	gQ = 0
	if s == gQ {
		goto P
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gR {
		goto P
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gS
	if gS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	gV = 0
	t = gV
	cZ = gQ
	u = gV
b8:
	Fn12582(m, aj, b+168, b+172, b+176)
	a = m.M
	gW = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[97])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[104])))
	ke = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kd, c0, ke)
	a = m.M
	if aT == 0 {
		goto b9
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gX {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gX + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aT
	Q = aT
cb:
	ki = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[122])))
	kj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if g0 == 0 {
		goto cc
	}
	kk = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, Q, gZ)
	a = m.M
	l = kk
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	if l == 0 {
		goto j
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g1 {
		goto aR
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g2
	if g2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	km = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kn = m.G43
	if km == kn {
		goto ce
	}
	B = 0
	R = l
	bC = -2147483647
	bD = aA
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	g7 = 0
	aV = Fn12434(m, R, bD, bC, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aV
	if B == g7 {
		goto R
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g8 {
		goto R
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g9
	if g9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	ha = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ha {
		goto aS
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hb
	if hb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hc
	if aV == hc {
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hd {
		goto aT
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = he
	if he != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aT:
	hf = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = cZ
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hg
	if bE == hg {
		goto S
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hh {
		goto S
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hi
	if hi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
S:
	if u == 0 {
		goto T
	}
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto T
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if t == 0 {
		goto U
	}
	hl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hl {
		goto U
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hm
	if hm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	al = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bG == 0 {
		goto aU
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if ko == al {
		goto aU
	}
	kp = m.Env.PyException_SetTraceback(m, bG, al)
	a = m.M
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = bG
	if bH == 0 {
		goto V
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hn {
		goto V
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ho
	if ho != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
V:
	if bF == 0 {
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hp {
		goto W
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hq
	if hq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
W:
	if al == 0 {
		goto X
	}
	hr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hr {
		goto X
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hs
	if hs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ht
	c4 = ag
	c5 = ah
	c6 = ai
	c7 = aR
	c8 = c
	c9 = b + 176
	goto B
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dT + 1
cf:
	cp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	dU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dU {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dU + 1
cg:
	iN = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	dV = iN
	goto bS
k:
	cV = 0
	ag = cV
	ah = cV
	ai = aJ
	aR = 892
	A = cV
	goto i
aV:
	gx = 0
	ag = aK
	ah = gx
	ai = aJ
	aR = 897
	A = gx
	goto i
aW:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fS
	fT = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[97])))
	cO = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[104])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jP, cO, jQ)
	a = m.M
	if aO == fS {
		goto ch
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fU {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fU + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	O = aO
cj:
	jU = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[122])))
	jV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if fX == 0 {
		goto ck
	}
	jW = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, O, fW)
	a = m.M
	q = jW
cl:
	fY = 904
	if q != 0 {
		goto cm
	}
	C = e
	D = h
	E = i
	F = fY
	G = c
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bc == 0 {
		goto Y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e0 {
		goto Y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e1
	if e1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Y:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e2
	if f == e2 {
		goto Z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bd == 0 {
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e5 {
		goto aa
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e6
	if e6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	be = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if be == aJ {
		goto ab
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e7 {
		goto ab
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e8
	if e8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	jp = m.G86
	if fa == e9 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	y = *(*int32)(unsafe.Add(a, uint32(jp)))
	if L == y {
		goto ac
	}
	jq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jq)+84))
	if fb&67108864 == 0 {
		goto cn
	}
	jr = Fn12571(m, L, y)
	a = m.M
	cH = jr
aX:
	if cH == 0 {
		goto k
	}
ac:
	cI = m.G1
	Fn12445(m, cI+13217, 892, cI+903)
	a = m.M
	Fn12582(m, aB, b+188, b+184, b+180)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[123])))
	fg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fg {
		aK = cJ
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fg + 1
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[123])))
	aK = jA
co:
	fh = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[97])))
	cK = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[98])))
	jC = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cK, jC)
	a = m.M
	if aL == 0 {
		goto cp
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fi {
		o = aL
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fi + 1
	o = aL
aY:
	jG = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[99])))
	jH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if fm == 0 {
		goto cq
	}
	jI = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, o, fl)
	a = m.M
	p = jI
cr:
	fn = 897
	if p != 0 {
		goto cs
	}
	ag = aK
	ah = 0
	ai = aJ
	aR = fn
	A = o
	goto i
bT:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto aZ
	}
	iQ = m.G11
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, dZ, iR)
	a = m.M
	if iS != 0 {
		goto ct
	}
	f = 0
	goto a
aZ:
	d0 = Fn12448(m, cq)
	a = m.M
	if d0 != 0 {
		n = d0
		goto aJ
	}
	f = 0
	goto a
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
bU:
	iW = m.Env.PyObject_GetAttr(m, n, d1)
	a = m.M
	k = iW
	goto bV
bW:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5 + 1
cu:
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d6 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d6 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Z
	cr = 3
	cs = b + 112
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		v = Y
		J = Z
		a2 = cs
		a3 = cr
		goto D
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d8
	if d8 != 0 {
		v = Y
		J = Z
		a2 = cs
		a3 = cr
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = Y
	J = Z
	a2 = cs
	a3 = cr
	goto D
bY:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g == 0 {
		f = a4
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto a0
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a0:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cw
	jb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(jb)+112))
	aa = m.T0[cx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	if aa == cw {
		eu = cw
		goto cw
	}
	aG = m.T0[cx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	if aG != 0 {
		goto cx
	}
	eu = 1
cw:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto a1
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a1:
	ex = 0
	jc = Fn12603(m)
	a = m.M
	if jc != 0 {
		f = ex
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eu
	ey = m.G1
	if aa != 0 {
		goto cy
	}
	ez = 30434
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey + ez
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, ey+59554, b+32)
	a = m.M
	f = ex
	goto a
cA:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo + 1
cB:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aF
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ep {
		cu = aE
		cv = aF
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep + 1
	cu = aE
	cv = aF
	goto aN
aM:
	if aD < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	i4 = m.G1
	i5 = m.G25
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, i4+123429, b)
	a = m.M
	f = a4
	goto a
bX:
	el = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if el == 2 {
		goto cA
	}
	aD = el
	goto aM
cC:
	ct = 0
	if aD < ct {
		f = ct
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	em = m.G1
	if aD == 1 {
		goto cD
	}
	en = 30434
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = em + en
	i8 = m.G25
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, em+59554, b+16)
	a = m.M
	f = ct
	goto a
cD:
	en = 123923
	goto cE
cx:
	jg = m.T0[cx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	jh = Fn12606(m, jg)
	a = m.M
	if 0 <= jh {
		goto cF
	}
	f = g
	goto a
cy:
	ez = 123923
	goto cz
cF:
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eA {
		aH = aa
		ab = aG
		goto F
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eB
	if eB != 0 {
		aH = aa
		ab = aG
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aH = aa
	ab = aG
	goto F
b5:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eR
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a9 == eR {
		goto ad
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eS {
		goto ad
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eT
	if eT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ad:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eU
	ba = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ba == eU {
		goto ae
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eV {
		goto ae
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eW
	if eW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ae:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eX
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == eX {
		goto af
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e = cC
	h = aH
	i = ab
	goto aW
b1:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto a2
	}
	jk = m.G11
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, eF, jl)
	a = m.M
	if jm != 0 {
		goto cG
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eG
	cD = eG
	goto aQ
a2:
	cz = Fn12448(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cz
	if cz != 0 {
		w = cz
		goto b3
	}
	cD = 0
	goto aQ
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
b4:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eH {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eH + 1
cH:
	eI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eI {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eI + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	cA = 2
	cB = b + 112
	eJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eJ {
		x = ac
		a7 = cA
		K = ad
		a8 = cB
		goto G
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eK
	if eK != 0 {
		x = ac
		a7 = cA
		K = ad
		a8 = cB
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = ac
	a7 = cA
	K = ad
	a8 = cB
	goto G
cn:
	js = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+84))
	if -1 < jt {
		goto l
	}
	if -1 < fb {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if ju&1073741824 == 0 {
		goto l
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if jv&64 == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if cE == 0 {
		goto cJ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if fc < 1 {
		goto k
	}
	cF = cE + 16
	fd = fc
cK:
	jw = *(*int32)(unsafe.Add(a, uint32(cF)))
	if jw == y {
		goto ac
	}
	fe = fd + -1
	if fe == 0 {
		goto k
	}
	cF = cF + 4
	fd = fe
	goto cK
l:
	jy = m.Env.PyErr_GivenExceptionMatches(m, L, y)
	a = m.M
	cH = jy
	goto aX
cJ:
	cG = L
cL:
	if cG == 0 {
		goto cM
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cG)+128))
	if ff != y {
		cG = ff
		goto cL
	}
	goto ac
cM:
	jx = m.G14
	cH = base.B2i32(y == jx)
	goto aX
cp:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cN
	}
	jD = m.G11
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, fj, jE)
	a = m.M
	if jF == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fk = Fn12448(m, cK)
	a = m.M
	if fk == 0 {
		goto aV
	}
	o = fk
	goto aY
cq:
	jJ = m.Env.PyObject_GetAttr(m, o, fl)
	a = m.M
	p = jJ
	goto cr
cs:
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fo {
		goto a3
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fp
	if fp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a3:
	jK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jL = m.G43
	if jK == jL {
		goto cO
	}
	z = 0
	N = p
	bf = aA
	bg = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jN
	fu = 0
	bh = Fn12434(m, N, bf, bg, fu)
	a = m.M
	if z == fu {
		goto ah
	}
	fv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fv {
		goto ah
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	if fw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	fx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fx {
		goto a4
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fy
	if fy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	if bh != 0 {
		goto cP
	}
	cN = 0
	ag = aK
	ah = cN
	ai = cN
	aR = fn
	A = cN
	goto i
cO:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fq {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fq + 1
cQ:
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fr {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr + 1
cR:
	cL = 3
	cM = b + 112
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fs {
		z = aN
		N = aM
		bf = cM
		bg = cL
		goto ag
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ft
	if ft != 0 {
		z = aN
		N = aM
		bf = cM
		bg = cL
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = aN
	N = aM
	bf = cM
	bg = cL
	goto ag
cP:
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto a5
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a5:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bi == 0 {
		goto ai
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		goto ai
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ai:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fD
	bj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bj == fD {
		goto aj
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fE {
		goto aj
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF
	if fF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fG
	bk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bk == fG {
		goto ak
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fH {
		goto ak
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fI
	if fI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ak:
	fJ = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(fJ)))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = jO
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fK
	bm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bl == fK {
		goto al
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
al:
	if bn == 0 {
		goto am
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fN {
		goto am
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fO
	if fO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
am:
	fP = 0
	if bm == fP {
		goto an
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fQ {
		goto an
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fR
	if fR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	e = aK
	h = 0
	i = fP
	goto aW
ch:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto a6
	}
	jR = m.G11
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_GivenExceptionMatches(m, fV, jS)
	a = m.M
	if jT != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
cT:
	am = e
	an = h
	ao = c
	ap = i
	aq = 904
	goto d
a6:
	cP = Fn12448(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cP
	if cP != 0 {
		O = cP
		goto cj
	}
	goto cT
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
ck:
	jX = m.Env.PyObject_GetAttr(m, O, fW)
	a = m.M
	q = jX
	goto cl
cm:
	fZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fZ {
		goto a7
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f0
	if f0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jZ = m.G43
	if jY == jZ {
		goto cU
	}
	P = q
	bo = -2147483647
	bp = aA
	bq = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	f5 = 0
	j0 = Fn12434(m, P, bp, bo, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j0
	br = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if br == f5 {
		goto ap
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a8:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bs != 0 {
		goto cV
	}
	C = e
	D = h
	E = i
	F = fY
	G = c
	goto b
cU:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ae
	aP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = f1 + 1
cW:
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f2 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = f2 + 1
cX:
	cQ = 2
	cR = b + 112
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		P = aP
		bo = cQ
		bp = cR
		bq = ae
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		P = aP
		bo = cQ
		bp = cR
		bq = ae
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	P = aP
	bo = cQ
	bp = cR
	bq = ae
	goto ao
cV:
	ga = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a9:
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bt
	gc = 905
	if bt == 0 {
		C = e
		D = h
		E = i
		F = gc
		G = c
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = aw
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ge {
		af = bt
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ge + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	af = j1
cZ:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = e
	j2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j3 = m.G21
	if j2 != j3 {
		goto c0
	}
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gf {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gf + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	aQ = U
c2:
	r = m.Env.PyNumber_Add(m, af, aQ)
	a = m.M
	if r != 0 {
		goto c3
	}
	C = e
	D = h
	E = i
	F = gc
	G = c
	goto b
c0:
	cS = m.Env.PySequence_Tuple(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cS
	if cS != 0 {
		aQ = cS
		goto c2
	}
	am = e
	an = h
	ao = c
	ap = i
	aq = 905
	goto d
c3:
	gg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gg {
		goto ba
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gh
	if gh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gi {
		goto bb
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gj
	if gj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bb:
	j4 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(j4)+64))
	if gk == 0 {
		goto c4
	}
	j5 = m.G1
	j6 = m.Env.Py_EnterRecursiveCall(m, j5+19374)
	a = m.M
	if j6 != 0 {
		goto bc
	}
	gl = m.T0[gk].(func(*base.Module, int32, int32, int32) int32)(m, cg, r, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gl != 0 {
		bu = gl
		goto bd
	}
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 != 0 {
		goto bc
	}
	j8 = m.G1
	j9 = m.G12
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	m.Env.PyErr_SetString(m, ka, j8+55649)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
c5:
	cU = 905
	gv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gv {
		am = e
		an = h
		ao = c
		ap = i
		aq = cU
		goto d
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gw
	if gw != 0 {
		am = e
		an = h
		ao = c
		ap = i
		aq = cU
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	am = e
	an = h
	ao = c
	ap = i
	aq = cU
	goto d
bd:
	gn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gn {
		goto be
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gp
	if gp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
be:
	gq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gq {
		goto bf
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gr
	if gr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gs = m.G5
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < gt {
		ar = e
		as = h
		at = c
		au = i
		av = gs
		goto aB
	}
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(gu))) = gt + 1
	ar = e
	as = h
	at = c
	au = i
	av = gu
	goto aB
c4:
	gm = 0
	cT = m.Env.PyObject_Call(m, cg, r, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cT
	if cT == gm {
		goto c5
	}
	bu = cT
	goto bd
b7:
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gT {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gT + 1
c6:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aS != 0 {
		goto c7
	}
	cY = 0
bg:
	t = cY
	cZ = s
	u = cX
	goto b8
c7:
	gU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gU {
		cY = aS
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU + 1
	cY = aS
	goto bg
j:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = cZ
	if bI == 0 {
		goto aq
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hv {
		goto aq
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hw
	if hw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aq:
	if u == 0 {
		goto ar
	}
	hx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hx {
		goto ar
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hy
	if hy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	if t == 0 {
		goto as
	}
	hz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hz {
		goto as
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hA
	if hA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ == 0 {
		goto at
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hB {
		goto at
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hC
	if hC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
at:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hD
	bK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bK == hD {
		goto au
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hE {
		goto au
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hF
	if hF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
au:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hG
	bL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bL == hG {
		goto av
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hH {
		goto av
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hI
	if hI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
av:
	c4 = ag
	c5 = ah
	c6 = ai
	c7 = 904
	c8 = c
	c9 = b + 176
	goto B
b9:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto bh
	}
	kf = m.G11
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, gY, kg)
	a = m.M
	if kh != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto j
bh:
	c1 = Fn12448(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c1
	if c1 == 0 {
		goto j
	}
	Q = c1
	goto cb
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
cc:
	kl = m.Env.PyObject_GetAttr(m, Q, gZ)
	a = m.M
	l = kl
	goto cd
ce:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < g3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = g3 + 1
c9:
	g4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g4 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = g4 + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	c2 = 2
	c3 = b + 112
	g5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g5 {
		B = aU
		R = ak
		bC = c2
		bD = c3
		goto Q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g6
	if g6 != 0 {
		B = aU
		R = ak
		bC = c2
		bD = c3
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	B = aU
	R = ak
	bC = c2
	bD = c3
	goto Q
}
