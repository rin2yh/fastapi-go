//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p71"
	"unsafe"
)

func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a9, b, ba, L, N, ac, O, bb, bc, n, y, bd, be, bf, z int32
	var ad, c, s, A, bg, bh, bi, ae, af, bj, P, ag, bk, bl, ah, bm int32
	var B, o, g, ai, bn, bo, aj, ak, al, C, bp, am, Q, d, D, j int32
	var e, bq, br, an, bs, R, ao, S, ap, T, aq, U, ar, as, bt, bu int32
	var bv, at, au, av, aw, ax, E, V, bw, W, ay, bx, by, az, bz, p int32
	var X, u, aA, aB, F, Y, bA, bB, bC, aC, aD, bD, bE, k, aE, aF int32
	var aG, aH, aI, bF, bG, G, H, aJ, aK, aL, Z, t, aM, aN, aO, bH int32
	var bI, q, aP, aQ, bJ, aa, bK, bL, aR, aS, v, w, aT, aU, f, h int32
	var i, aV, aW, aX, aY, aZ, a0, I, J, a1, a2, a3, a4, l, a5, r int32
	var K, a6, a7, a8, x int32
	var bM int64
	_, _ = bf, bi
	ab = 0
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ba = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == ab {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107542
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+106922, b)
	a = m.M
c:
	a8 = m.G1
	Fn780(m, a8+89352, 289, a8+2244)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = r
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		x = r
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		x = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = r
	goto d
a:
	a5 = m.G1
	Fn780(m, a5+89352, l, a5+2244)
	a = m.M
	r = 0
	goto e
C:
	bj = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		ah = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	ah = bl
D:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah
	B = 0
	o = 292
	g = m.Env.PyList_New(m, B)
	a = m.M
	if g != 0 {
		goto E
	}
	f = 0
	h = B
	i = o
b:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		l = i
		goto a
	}
	I = h
	J = i
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		l = J
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		l = J
		goto a
	}
	a3 = I
	a4 = J
G:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	l = a4
	goto a
H:
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	s = m.Env.PyList_New(m, int32(1))
	a = m.M
	if s != 0 {
		goto C
	}
	l = 291
	goto a
l:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto i
m:
	O = 0
	bb = m.G1
	bc = Fn927(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bb+90088, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc < O {
		goto H
	}
	if l2 != 0 {
		c = n
		goto i
	}
	if n != 0 {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107542
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+106922, b+32)
	a = m.M
	goto c
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G11
	if ai == bn {
		goto K
	}
	bo = m.G13
	if ai != bo {
		goto L
	}
K:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		Q = aj
		d = c
		D = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	al = 0
	Q = al
	d = c
	D = al
o:
	j = Q
	e = 0
p:
	if D != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq != br {
		goto N
	}
	if an <= j {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(bs+j<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if ao < 1073741824 {
		T = R
		aq = ao
		goto q
	}
	U = R
r:
	Z = j + 1
	t = U
O:
	if e == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if q != 0 {
		goto Q
	}
	v = t
	w = 0
t:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		f = d
		h = w
		i = o
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		f = d
		h = w
		i = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = d
	h = w
	i = o
	goto b
L:
	C = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if C == 0 {
		f = 0
		h = B
		i = o
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	if am == 0 {
		f = C
		h = B
		i = o
		goto b
	}
	Q = -1
	d = C
	D = am
	goto o
u:
	v = t
	w = q
	goto t
R:
	bw = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[3])))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		az = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	az = by
S:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(bz))) = az
	p = m.Env.PyList_New(m, int32(3))
	a = m.M
	if p != 0 {
		goto T
	}
	f = E
	h = ax
	i = 290
	goto b
U:
	V = 0
	if e == V {
		f = d
		h = V
		i = o
		goto b
	}
	v = e
	w = V
	goto t
f:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = 0
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto R
	}
	f = 0
	h = ax
	i = 293
	goto b
M:
	ar = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ar != 0 {
		Z = j
		t = ar
		goto O
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto f
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn804(m, as, bu)
	a = m.M
	if bv == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
	U = T
	goto r
N:
	if an <= j {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		U = S
		goto r
	}
	T = S
	aq = ap
	goto q
T:
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		I = p
		J = 294
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = b + 68
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	Y = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	if Y != bA {
		goto V
	}
	aC = 24
W:
	aD = *(*int32)(unsafe.Add(a, uint32(F+aC)))
	if aD == 0 {
		goto w
	}
	bD = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, aA, -2147483646, 0)
	a = m.M
	k = bD
X:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aI = 290
	if k == 0 {
		l = aI
		goto a
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[6])))
	G = m.Env.PyUnicode_Join(m, bG, k)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == 0 {
		goto Y
	}
	if 1073741823 < H {
		r = G
		goto e
	}
	aJ = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		r = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = G
	goto e
w:
	bE = m.Env.PyObject_VectorcallDict(m, F, aA, int32(-2147483646), int32(0))
	a = m.M
	k = bE
	goto X
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bB&8 == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aC = bC
	goto W
Y:
	if 1073741823 < H {
		l = aI
		goto a
	}
	aK = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	aL = 290
	if aK != 0 {
		l = aL
		goto a
	}
	a3 = k
	a4 = aL
	goto G
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(bJ <= aa) {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa + 1
		bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(bK+aa<<2))) = q
		j = Z
		e = t
		goto p
	}
	bL = m.Env.PyList_Append(m, g, q)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if bL == 0 {
		j = Z
		e = t
		goto p
	}
	goto u
	goto u
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fy, b, fz, bn, bo, bZ, bp, fA, fB, x, aJ, fC, fD, fE, aK int32
	var b0, i, b1, b2, fF, bq, fG, Y, b3, aL, fH, fI, fJ, b4, b5, b6 int32
	var fK, fL, fM, b7, q, fN, fO, br, bs, b8, b9, ca, cb, Z, cc, H int32
	var cd, ce, c, cf, cg, ch, ci, cj, fP, bt, fQ, aa, ck, cl, fR, fS int32
	var fT, cm, r, fU, fV, bu, bv, cn, co, cp, cq, ab, cr, I, cs, g int32
	var ct, cu, cv, cw, cx, fW, fX, cy, cz, aM, cA, fY, cB, bw, cC, cD int32
	var ac, fZ, f0, f1, f2, bx, cE, cF, cG, f3, f4, f5, aN, cH, by, cI int32
	var bz, cJ, cK, ad, ae, cL, cM, k, cN, cO, f6, bA, w, af, cP, f7 int32
	var f8, cQ, cR, cS, cT, cU, d, e, cV, cW, f9, ga, cX, aO, cY, gb int32
	var gc, gd, ge, cZ, aP, c0, c1, gf, gg, gh, gi, c2, c3, c4, ag, f int32
	var gj, c5, gk, gl, gm, gn, ah, bB, c6, c7, gp, c8, gq, gr, gs, gt int32
	var gu, c9, gv, da, gw, ai, db, gx, dc, aQ, dd, de, gy, df, gz, dg int32
	var gA, gB, j, dh, gC, bC, gD, aj, di, dj, gE, gF, gG, dk, s, gH int32
	var dl, gI, dm, gJ, gK, t, bD, dn, do, gL, gM, bE, bF, dp, dq, dr int32
	var ds, ak, J, dt, du, gN, gO, n, dv, dw, dx, dy, gP, gQ, dz, aR int32
	var dA, gR, dB, gS, gT, gU, dC, aS, dD, dE, dF, dG, dH, dI, dJ, aT int32
	var dK, dL, dM, gV, bG, gW, al, dN, dO, gX, gY, gZ, dP, u, g0, dQ int32
	var g1, dR, bH, g2, g3, bI, dS, g4, g5, g6, g7, dT, dU, o, dV, dW int32
	var g8, g9, dX, aU, dY, ha, dZ, hb, hc, hd, bJ, aV, d0, d1, d2, d3 int32
	var d4, he, bK, hf, am, d5, d6, hg, hh, hi, d7, p, d8, d9, ea, hj int32
	var hk, hl, hm, hn, ho, hp, an, hq, hr, bL, bM, eb, ec, ed, ee, K int32
	var ef, eg, ao, h, eh, ei, ej, ek, el, em, en, hs, ht, eo, ep, aW int32
	var eq, hu, er, bN, es, et, ap, hv, hw, hx, hy, bO, eu, ev, ew, hz int32
	var hA, hB, aX, ex, bP, ey, ez, eA, bQ, aq, ar, eB, eC, l, eD, eE int32
	var hC, bR, y, as, eF, hD, hE, eG, eH, eI, eJ, eK, z, v, eL, eM int32
	var eN, eO, hF, aY, eP, eQ, eR, eS, eT, eU, hG, eV, eW, hH, hI, hJ int32
	var bS, bT, eX, aZ, a0, bU, bV, a1, a2, a3, L, eY, eZ, e0, hK, e1 int32
	var e2, hL, hM, hN, N, e3, at, au, av, aw, ax, ay, az, e4, e5, bW int32
	var bX, e6, aA, aB, aC, aD, aE, aF, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, O, P, Q, R, S, T, a4, a5, a6, a7, a8, a9, fh, fi int32
	var A, B, C, D, E, fj, fk, U, V, W, X, ba, bb, bc, bd, fl int32
	var fm, be, bf, bg, fn, bh, bi, bj, fo, aG, aH, F, fp, fq, fr, fs int32
	var bk, bl, ft, fu, G, bm, fv, fw, fx, aI int32
	var hO int64
	_, _, _, _, _, _, _, _, _ = fE, fJ, f2, f5, hn, hy, hB, hJ, hN
	bY = 0
	fy = m.G0
	b = fy - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	fz = m.G1
	hO = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hO
	if l3 == bY {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto a
	}
	if bn == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL + 80075
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 107542
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aL+106922, b+112)
	a = m.M
a:
	fx = m.G1
	Fn780(m, fx+80048, 1686, fx+2244)
	a = m.M
	aI = 0
f:
	m.G0 = b + 176
	return aI
g:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bm == 0 {
		aI = G
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fv {
		aI = G
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fw
	if fw != 0 {
		aI = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aI = G
	goto f
L:
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		G = bl
		goto g
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		G = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	G = bl
	goto g
h:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto M
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if F == 0 {
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto s
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if aG == 0 {
		G = aH
		goto g
	}
	bk = aG
	bl = aH
	goto L
i:
	fo = m.G1
	Fn780(m, fo+80048, bj, fo+2244)
	a = m.M
	aG = bh
	aH = 0
	F = bi
	goto h
t:
	bh = i
	bi = 0
	bj = 1691
	goto i
j:
	fn = m.G1
	Fn780(m, fn+80048, bg, fn+2244)
	a = m.M
	aG = be
	aH = 0
	F = bf
	goto h
N:
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fl {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fm
	if fm != 0 {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	be = ba
	bf = bb
	bg = bd
	goto j
c:
	if W == 0 {
		be = U
		bf = V
		bg = X
		goto j
	}
	ba = U
	bb = V
	bc = W
	bd = X
	goto N
k:
	if B == 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fj {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fk
	if fk != 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = A
	V = C
	W = D
	X = E
	goto c
O:
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = a5
	B = a6
	C = a7
	D = a8
	E = a9
	goto k
d:
	if O == 0 {
		A = P
		B = Q
		C = R
		D = S
		E = T
		goto k
	}
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
	a9 = T
	goto O
P:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	O = fa
	P = fb
	Q = fc
	R = fe
	S = ff
	T = fg
	goto d
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e7 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = 0
		T = aF
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8
	e9 = 0
	if e8 != 0 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = e9
		T = aF
		goto d
	}
	fa = aA
	fb = aB
	fc = aC
	fd = aD
	fe = aE
	ff = e9
	fg = aF
	goto P
v:
	e6 = 0
	aA = e6
	aB = i
	aC = e6
	aD = g
	aE = bW
	aF = bX
	goto u
w:
	e4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e4 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e5
	if e5 != 0 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	fa = at
	fb = au
	fc = av
	fd = aw
	fe = ax
	ff = ay
	fg = az
	goto P
Q:
	eZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	hK = Fn1035(m)
	a = m.M
	if hK != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eY
	e1 = m.G1
	if w != 0 {
		goto aS
	}
	e2 = 29282
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1 + e2
	hL = m.G34
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, e1+55781, b+96)
	a = m.M
aR:
	N = 0
	e3 = 1691
	if w == N {
		bh = i
		bi = N
		bj = e3
		goto i
	}
	at = N
	au = i
	av = N
	aw = w
	ax = N
	ay = N
	az = e3
	goto w
b:
	bh = d
	bi = e
	bj = L
	goto i
S:
	L = 1692
	goto b
l:
	aA = 0
	aB = d
	aC = a1
	aD = a2
	aE = e
	aF = a3
	goto u
x:
	a1 = bU
	a2 = j
	a3 = bV
	goto l
T:
	bU = 0
	bV = 1694
	goto x
aU:
	dM = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[8])))
	bG = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[10])))
	gW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bG, gW)
	a = m.M
	if al == 0 {
		goto aV
	}
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dN {
		u = al
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dN + 1
	u = al
U:
	g0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[11])))
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if dR == 0 {
		goto aW
	}
	bH = 1697
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+14230)
	a = m.M
	if g3 == 0 {
		goto aX
	}
	aZ = 0
	a0 = bH
y:
	a4 = u
	a5 = d
	a6 = aZ
	a7 = e
	a8 = 0
	a9 = a0
	goto O
V:
	gy = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[12])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dg == 0 {
		goto aY
	}
	gA = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	j = gA
aZ:
	if j != 0 {
		goto a0
	}
	L = 1694
	goto b
m:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if aQ == 0 {
		goto aU
	}
	goto V
a1:
	db = 0
	gx = m.Env.PyObject_RichCompare(m, f, c5, int32(3))
	a = m.M
	dc = Fn963(m, gx)
	a = m.M
	if db <= dc {
		aQ = dc
		goto m
	}
	a1 = db
	a2 = f
	a3 = 1693
	goto l
z:
	aQ = 1
	goto m
e:
	if ai == 64 {
		aQ = ag
		goto m
	}
	goto z
a2:
	if bB == 0 {
		goto a3
	}
	if ah&64 != 0 {
		goto a4
	}
	c9 = 28
a5:
	da = f + c9
a6:
	gw = *(*int32)(unsafe.Add(a, uint32(da)))
	ai = gw
	goto e
a7:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(gt))))
	ai = gu
	goto e
a8:
	if bB == 0 {
		goto a9
	}
	if ah&64 != 0 {
		goto ba
	}
	c8 = 28
bb:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(f+c8))))
	ai = gq
	goto e
X:
	L = 1693
	goto b
Y:
	if c4 == 0 {
		goto V
	}
	ag = 0
	f = Fn948(m, d, ag, ag)
	a = m.M
	if f == ag {
		goto X
	}
	gj = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[13])))
	if f == c5 {
		aQ = ag
		goto m
	}
	gk = m.G5
	if f == gk {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G33
	if gl != gm {
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gn != 1 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bB = ah & 32
	c6 = int32(uint32(ah)>>2) & 7
	if c6 == 1 {
		goto a8
	}
	if c6 != 2 {
		goto a2
	}
	if bB == 0 {
		goto a7
	}
	if ah&64 != 0 {
		goto bc
	}
	c7 = 28
bd:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(f+c7))))
	ai = gp
	goto e
A:
	c3 = m.G1
	Fn780(m, c3+80048, 1690, c3+2244)
	a = m.M
	bk = i
	bl = 0
	goto L
B:
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fO = m.G32
	if fN == fO {
		goto be
	}
	Z = q
	cc = b + 172
	H = 0
	cd = -2147483648
bf:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	c = Fn772(m, Z, cc, cd)
	a = m.M
	if H == ce {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	if c == 0 {
		goto A
	}
	cj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[8])))
	bt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[14])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bt, fQ)
	a = m.M
	if aa == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		r = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	r = aa
aa:
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fV = m.G32
	if fU == fV {
		goto bh
	}
	ab = r
	cr = b + 172
	I = 0
	cs = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	g = Fn772(m, ab, cr, cs)
	a = m.M
	if I == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if g == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fW = m.G13
	if cx == fW {
		goto bj
	}
	fX = m.G11
	if cx != fX {
		goto bk
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		ac = cy
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		cB = cz
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
	fY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fY
bl:
	bw = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cC <= 1073741823 {
		bz = bw
		cJ = cC
		cK = aM
		goto ad
	}
	ad = bw
	ae = aM
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		d = ad
		e = ae
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cS = ad
		cT = g
		cU = ae
		goto af
	}
	d = ad
	e = ae
n:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G11
	if f9 != ga {
		goto bm
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX <= aO {
		goto ah
	}
	if aO <= cX>>1 {
		goto ah
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aO<<2))) = e
o:
	gf = m.G26
	if d == gf {
		goto ai
	}
	gg = m.G14
	if d == gg {
		goto ai
	}
	gh = m.G5
	if d != gh {
		goto bo
	}
ai:
	gi = m.G26
	c4 = base.B2i32(d == gi)
	goto Y
bp:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bq
	}
	fK = m.G20
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, b6, fL)
	a = m.M
	if fM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	b7 = Fn783(m, bq)
	a = m.M
	if b7 == 0 {
		goto A
	}
	q = b7
	goto B
br:
	if x == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
bs:
	b2 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[8])))
	bq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[9])))
	fG = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bq, fG)
	a = m.M
	if Y == 0 {
		goto bp
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		q = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3 + 1
	q = Y
	goto B
J:
	if l2 != 1 {
		goto aQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	i = aK
	goto E
K:
	bp = 0
	fA = m.G1
	fB = Fn927(m, l3, l1+l2<<2, b+168, bp, b+164, l2, bn, fA+80075, bp)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fB < bp {
		goto br
	}
	if l2 != 0 {
		i = x
		goto E
	}
	if x != 0 {
		i = x
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ + 80075
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ + 107542
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aJ+106922, b+144)
	a = m.M
	goto a
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bZ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	goto K
be:
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b8 + 1
bv:
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
bw:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto aj
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	Z = br
	cc = b + 168
	H = bs
	cd = 1
	goto bf
bg:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bx
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cl, fS)
	a = m.M
	if fT == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cm = Fn783(m, bt)
	a = m.M
	if cm == 0 {
		goto t
	}
	r = cm
	goto aa
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
by:
	co = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < co {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = co + 1
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto ak
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	ab = bu
	cr = b + 168
	I = bv
	cs = 2
	goto bi
af:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	d = cS
	e = cU
	goto n
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f6)+112))
	w = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if w != 0 {
		goto bB
	}
	eY = 0
	goto Q
am:
	bW = 0
	bX = 1691
	goto v
bk:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bA
	}
	goto am
ad:
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
	ad = bz
	ae = cK
	goto ae
bC:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cH {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cH + 1
bD:
	by = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741824 <= cI {
		ad = by
		ae = aN
		goto ae
	}
	bz = by
	cJ = cI
	cK = aN
	goto ad
ac:
	if ac < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	fZ = m.G1
	f0 = m.G34
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, fZ+107006, b+64)
	a = m.M
	goto am
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto bC
	}
	ac = cD
	goto ac
bE:
	bx = 0
	cE = 1691
	if ac < bx {
		bW = bx
		bX = cE
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cF = m.G1
	if ac == 1 {
		goto bF
	}
	cG = 29282
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF + cG
	f3 = m.G34
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, cF+55781, b+80)
	a = m.M
	bW = bx
	bX = cE
	goto v
bF:
	cG = 107542
	goto bG
bB:
	af = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if af == 0 {
		eY = 1
		goto Q
	}
	cP = 0
	f7 = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f8 = Fn1038(m, f7, 2)
	a = m.M
	if !(cP <= f8) {
		at = af
		au = i
		av = k
		aw = w
		ax = cP
		ay = 0
		az = 1691
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		d = af
		e = w
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		d = af
		e = w
		goto n
	}
	cS = af
	cT = k
	cU = w
	goto af
bm:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cZ = 0
	aP = m.Env.PyObject_VectorcallMethod(m, ge, b+168, int32(-2147483646), cZ)
	a = m.M
	if aP == cZ {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c0 {
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c1
	if c1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ah:
	gc = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= gc {
		goto o
	}
	goto S
bo:
	c2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c2 {
		c4 = c2
		goto Y
	}
	goto X
bc:
	c7 = 20
	goto bd
a9:
	gr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	ai = gs
	goto e
ba:
	c8 = 20
	goto bb
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	da = gv
	goto a6
a4:
	c9 = 20
	goto a5
aY:
	gB = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	j = gB
	goto aZ
a0:
	dh = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[8])))
	bC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[16])))
	gD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bC, gD)
	a = m.M
	if aj == 0 {
		goto bH
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		s = aj
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = di + 1
	s = aj
an:
	gH = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[17])))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dm == 0 {
		goto bI
	}
	gJ = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, s, dl)
	a = m.M
	t = gJ
bJ:
	bD = 1694
	if t == 0 {
		bU = s
		bV = bD
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gM = m.G32
	if gL == gM {
		goto bK
	}
	ak = t
	J = 0
	dt = b + 172
	du = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	n = Fn772(m, ak, dt, du)
	a = m.M
	if J == 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	if n != 0 {
		goto bM
	}
	bU = 0
	bV = bD
	goto x
bH:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bN
	}
	gE = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dj, gF)
	a = m.M
	if gG == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dk = Fn783(m, bC)
	a = m.M
	if dk == 0 {
		goto T
	}
	s = dk
	goto an
bI:
	gK = m.Env.PyObject_GetAttr(m, s, dl)
	a = m.M
	t = gK
	goto bJ
bK:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
bO:
	dq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dq {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dq + 1
bP:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	ak = bE
	J = bF
	dt = b + 168
	du = 2
	goto bL
bM:
	gP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gQ = m.G11
	if gP != gQ {
		goto bQ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dz <= aR {
		goto ar
	}
	if aR <= dz>>1 {
		goto ar
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dA + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	gR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gR+aR<<2))) = n
p:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aT != 0 {
		goto bS
	}
	L = 1696
	goto b
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto p
au:
	aA = n
	aB = d
	aC = dD
	aD = j
	aE = e
	aF = bD
	goto u
bQ:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	dC = 0
	aS = m.Env.PyObject_VectorcallMethod(m, gU, b+168, int32(-2147483646), dC)
	a = m.M
	if aS != 0 {
		goto bT
	}
	dD = dC
	goto au
ar:
	dB = 0
	gS = m.Env.PyList_Append(m, j, n)
	a = m.M
	if gS < dB {
		dD = dB
		goto au
	}
	goto p
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dK + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = c
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d
	aG = d
	aH = aT
	F = e
	goto h
av:
	L = 1697
	goto b
aV:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bW
	}
	gX = m.G20
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dO, gY)
	a = m.M
	if gZ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dP = Fn783(m, bG)
	a = m.M
	if dP == 0 {
		goto av
	}
	u = dP
	goto U
aw:
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G11
	if g8 != g9 {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dX <= aU {
		goto ay
	}
	if aU <= dX>>1 {
		goto ay
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+aU<<2))) = o
q:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	d4 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[8])))
	bK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[19])))
	hf = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, he, bK, hf)
	a = m.M
	if am == 0 {
		goto bZ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		p = am
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = d5 + 1
	p = am
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	if d9 == 0 {
		goto b0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea != 0 {
		goto b1
	}
b0:
	hj = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	hk = m.G1
	hl = m.G16
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+71878, b)
	a = m.M
b2:
	ba = d
	bb = e
	bc = p
	bd = 1698
	goto N
aW:
	dT = 0
	dU = m.Env.PyObject_Call(m, u, dQ, dT)
	a = m.M
	if dU != 0 {
		o = dU
		goto aw
	}
	aZ = dT
	a0 = 1697
	goto y
aX:
	bI = 0
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, u, dQ, bI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dS != 0 {
		o = dS
		goto aw
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		aZ = bI
		a0 = bH
		goto y
	}
	g5 = m.G1
	g6 = m.G24
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+53211)
	a = m.M
	aZ = bI
	a0 = bH
	goto y
aB:
	a1 = eX
	a2 = o
	a3 = 1697
	goto l
bX:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bJ = 0
	aV = m.Env.PyObject_VectorcallMethod(m, hd, b+168, int32(-2147483646), bJ)
	a = m.M
	if aV == bJ {
		eX = bJ
		goto aB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d0 {
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d1
	if d1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto q
ay:
	dZ = 0
	hb = m.Env.PyList_Append(m, c, o)
	a = m.M
	if dZ <= hb {
		goto q
	}
	eX = dZ
	goto aB
G:
	L = 1698
	goto b
bZ:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto b3
	}
	hg = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, d6, hh)
	a = m.M
	if hi == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	d7 = Fn783(m, bK)
	a = m.M
	if d7 == 0 {
		goto G
	}
	p = d7
	goto aA
b4:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hr = m.G32
	if hq == hr {
		goto b5
	}
	K = 0
	ef = b + 172
	eg = -2147483647
	ao = p
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	h = Fn772(m, ao, ef, eg)
	a = m.M
	if K == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < el {
		goto aD
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = em
	if em != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	if h == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G13
	if en == hs {
		goto b7
	}
	ht = m.G11
	if en != ht {
		goto b8
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eo != 2 {
		ap = eo
		goto aE
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eq {
		er = ep
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eq + 1
	hu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	er = hu
b9:
	bN = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bN)))
	if es <= 1073741823 {
		ez = es
		eA = aW
		bQ = bN
		goto aF
	}
	aq = aW
	ar = bN
aG:
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		z = aq
		v = ar
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC == 0 {
		eI = h
		eJ = aq
		eK = ar
		goto aH
	}
	z = aq
	v = ar
r:
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	hF = Fn1026(m, c, z)
	a = m.M
	if hF != -1 {
		goto ca
	}
	eR = 1699
cb:
	bh = v
	bi = z
	bj = eR
	goto i
b1:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[20])))
	an = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, hp)
	a = m.M
	if an != 0 {
		goto b4
	}
	goto b2
b5:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eb + 1
cc:
	ec = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ec {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ec + 1
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto aK
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	K = bM
	ef = b + 168
	eg = 2
	ao = bL
	goto b6
I:
	a1 = bS
	a2 = h
	a3 = bT
	goto l
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	hG = Fn1035(m)
	a = m.M
	if hG != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	eV = m.G1
	if y != 0 {
		goto cf
	}
	eW = 29282
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	hH = m.G34
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eV+55781, b+48)
	a = m.M
ce:
	U = d
	V = e
	W = y
	X = 1698
	goto c
aH:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	z = eJ
	v = eK
	goto r
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(hC)+112))
	y = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if y != 0 {
		goto ci
	}
	eS = 0
	goto aL
aO:
	bS = 0
	bT = 1698
	goto I
b8:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l != 0 {
		goto ch
	}
	goto aO
aF:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ez + 1
	aq = eA
	ar = bQ
	goto aG
cj:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
ck:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741824 <= ey {
		aq = aX
		ar = bP
		goto aG
	}
	ez = ey
	eA = aX
	bQ = bP
	goto aF
aE:
	if ap < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	hv = m.G1
	hw = m.G34
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, hv+107006, b+16)
	a = m.M
	goto aO
b7:
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if et == 2 {
		goto cj
	}
	ap = et
	goto aE
cl:
	bO = 0
	eu = 1698
	if ap < bO {
		bS = bO
		bT = eu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	ev = m.G1
	if ap == 1 {
		goto cm
	}
	ew = 29282
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ev + ew
	hz = m.G34
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, ev+55781, b+32)
	a = m.M
	bS = bO
	bT = eu
	goto I
cm:
	ew = 107542
	goto cn
ci:
	as = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if as == 0 {
		eS = 1
		goto aL
	}
	eF = 0
	hD = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hE = Fn1038(m, hD, 2)
	a = m.M
	if !(eF <= hE) {
		at = l
		au = d
		av = eF
		aw = as
		ax = e
		ay = y
		az = 1698
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eG {
		z = y
		v = as
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		z = y
		v = as
		goto r
	}
	eI = l
	eJ = y
	eK = as
	goto aH
ca:
	aY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aY == 0 {
		eR = 1700
		goto cb
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
co:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = c
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = v
	aG = v
	aH = aY
	F = z
	goto h
cf:
	eW = 107542
	goto cg
aS:
	e2 = 107542
	goto aT
}
func Fn1753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, A, fs, ag, aX, aY, bL, aZ, bM, a0, bN, a1, bO, a2, bP int32
	var a3, bQ, a4, bR, a5, bS, a6, bT, a7, bU, a8, ft, fu, fv, fw, a9 int32
	var bV, bW, fx, ah, bX, ai, bY, fy, bZ, fz, b0, aj, b1, fA, b2, fB int32
	var b3, ak, b4, fC, b5, fD, b6, al, b7, fE, b8, fF, b9, am, ca, fG int32
	var cb, fH, cc, an, cd, fI, ce, fJ, cf, ao, fK, ba, fL, bb, cg, bc int32
	var ch, bd, ci, be, cj, bf, ck, bg, cl, bh, cm, bi, cn, bj, co, bk int32
	var cp, fM, fN, bl, cq, cr, fO, ap, cs, bm, ct, fP, cu, fQ, cv, bn int32
	var cw, fR, cx, fS, cy, bo, cz, fT, cA, fU, cB, bp, cC, fV, cD, fW int32
	var cE, bq, cF, fX, cG, fY, cH, br, cI, fZ, cJ, f0, cK, J, f1, cL int32
	var cM, f2, f3, f4, g, c, K, L, N, O, P, f5, f6, d, cN, cO int32
	var cP, f7, bs, f8, Q, cQ, cR, f9, ga, gb, cS, o, gc, gd, bt, bu int32
	var cT, cU, cV, cW, R, B, cX, cY, ge, gf, aq, cZ, c0, c1, c2, c3 int32
	var c4, c5, gg, bv, gh, S, c6, c7, gi, gj, gk, c8, p, gl, c9, gm int32
	var da, gn, gp, l, ar, db, dc, dd, gq, gr, h, de, bw, df, dg, dh int32
	var gs, di, gt, dj, gu, gv, f, dk, dl, dm, gw, bx, gx, T, dn, do int32
	var gy, gz, gA, dp, n, gB, dq, gC, dr, gD, gE, C, ds, gF, gG, by int32
	var bz, dt, du, dv, dw, dx, U, D, dy, e, dz, dA, dB, dC, dD, dE int32
	var dF, gH, gI, dG, dH, as, dI, gJ, dJ, bA, dK, dL, V, gK, gL, gM int32
	var gN, dM, dN, gO, gP, gQ, at, dO, bB, dP, dQ, bC, dR, W, X, dS int32
	var dT, i, dU, dV, gR, bD, r, Y, dW, gS, gT, dX, dY, dZ, d0, d1 int32
	var j, k, d2, d3, d4, gU, gV, au, d5, d6, d7, d8, d9, gW, ea, gX int32
	var x, eb, gY, gZ, av, ec, ed, ee, ef, eg, eh, ei, g0, g1, g2, ej int32
	var g3, bE, g4, Z, ek, el, g5, g6, g7, em, q, g8, g9, bF, bG, en int32
	var eo, ep, eq, aa, E, er, es, aw, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ax, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, bH, eV, ha, eW, eX, hb, hc, hd, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, eY, eZ, ab, ac, ad int32
	var aM, ae, y, e0, e1, e2, bI, e3, e4, e5, e6, F, G, H, I, e7 int32
	var s, t, u, v, w, e8, e9, aN, aO, z, aP, fa, fb, aQ, fc, aR int32
	var aS, fd, fe, ff, fg, fh, bJ, aT, fi, fj, fk, fl, aU, he, hf, hg int32
	var aV, bK, aW, fm, fn, fo, fp, fq int32
	var af, hh, hi, hj, hk, hl int64
	_, _, _, _, _, _ = f1, f4, gN, gQ, hd, hg
	fr = m.G0
	b = fr - 208
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	A = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fs
	hh = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	if l3 == 0 {
		goto t
	}
	ag = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < ag {
		aV = ag
		goto g
	}
	if aX == 0 {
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
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 9833
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29282
	f1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	cL = J + 7868
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	if l2 < 2 {
		goto aB
	}
	cM = 10
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	f2 = m.G16
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, J+106922, b)
	a = m.M
	aV = 0
g:
	bK = aV
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(b+160+bK)))
	if aW == 0 {
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		goto h
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
h:
	fo = bK + 4
	if fo != 40 {
		bK = fo
		goto aD
	}
	fp = m.G1
	Fn1659(m, fp+9812, 172, fp+2352)
	a = m.M
	fq = 0
aE:
	m.G0 = b + 208
	return fq
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU + 9833
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU + 29282
	he = m.G16
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, aU+106922, b+80)
	a = m.M
	aV = ag
	goto g
b:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cN + 1
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + 1
aG:
	cP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[29])))
	bs = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bs, f8)
	a = m.M
	if Q == 0 {
		goto aH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		o = Q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cQ + 1
	o = Q
F:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gd = m.G32
	if gc == gd {
		goto aI
	}
	R = o
	B = 0
	cX = b + 112 | 4
	cY = -2147483644
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f5
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	aq = Fn1658(m, R, cX, cY)
	a = m.M
	if B == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if aq == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto H
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	c5 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[29])))
	bv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[32])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bv, gh)
	a = m.M
	if S == 0 {
		goto aK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		p = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
	p = S
I:
	gl = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[33])))
	gm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if da == 0 {
		goto aL
	}
	gn = m.T0[da].(func(*base.Module, int32, int32) int32)(m, p, c9)
	a = m.M
	l = gn
aM:
	if l != 0 {
		goto aN
	}
	ar = 0
	eJ = g
	eK = c
	ax = p
	eL = ar
	eM = 177
	eN = ar
	eO = ar
	eP = ar
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR
	if eR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	ay = eK
	az = eN
	aA = eL
	aB = eO
	aC = eM
	aD = eJ
	aE = eP
K:
	if az == 0 {
		ab = ay
		ac = aA
		ad = aB
		aM = aC
		ae = aD
		y = aE
		goto k
	}
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	aK = aD
	aL = aE
aP:
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = aF
	ac = aH
	ad = aI
	aM = aJ
	ae = aK
	y = aL
k:
	if y == 0 {
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto l
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	e2 = m.G1
	Fn1659(m, e2+9812, aM, e2+2352)
	a = m.M
	bI = 0
	if ac == bI {
		aN = ab
		aO = bI
		z = ad
		aP = ae
		goto m
	}
	s = ab
	t = bI
	u = ac
	v = ad
	w = ae
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aN = s
	aO = t
	z = v
	aP = w
m:
	if z == 0 {
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto n
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aR = aP
	aS = aN
	fd = aO
aQ:
	fe = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fe {
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ff
	if ff != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto M
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	bJ = 0
aR:
	aT = *(*int32)(unsafe.Add(a, uint32(b+160+bJ)))
	if aT == 0 {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fi {
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fj
	if fj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	fk = bJ + 4
	if fk != 40 {
		bJ = fk
		goto aR
	}
	fq = fd
	goto aE
t:
	switch l2 + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto aS
	default:
		goto ay
	}
u:
	a8 = 0
	ft = m.G1
	fu = Fn1705(m, l3, l1+l2<<2, b+112, a8, b+160, l2, aX, ft+9833, a8)
	a = m.M
	if fu < a8 {
		aV = ag
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fv != 0 {
		goto aT
	}
	fw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[27])))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bW != 0 {
		ai = bW
		goto aV
	}
	fx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[28])))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bY != 0 {
		aj = bY
		goto aX
	}
	fy = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bZ {
		goto aY
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bZ + 1
aY:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	aj = b0
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b1 != 0 {
		ak = b1
		goto aZ
	}
	fA = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < b2 {
		goto a0
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = b2 + 1
a0:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b3
	ak = b3
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b4 != 0 {
		al = b4
		goto a1
	}
	fC = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b5 {
		goto a2
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = b5 + 1
a2:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	al = b6
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b7 != 0 {
		am = b7
		goto a3
	}
	fE = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < b8 {
		goto a4
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = b8 + 1
a4:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	am = b9
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ca != 0 {
		an = ca
		goto a5
	}
	fG = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cb {
		goto a6
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cb + 1
a6:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cc
	an = cc
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cd != 0 {
		ao = cd
		goto a7
	}
	fI = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ce {
		goto a8
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ce + 1
a8:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	ao = cf
a7:
	if 1 < uint32(l2) {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if fK == 0 {
		fl = l2
		goto E
	}
	ba = l2 + 1
	if ba == 2 {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+160+ba<<2)))
	if fL == 0 {
		fl = ba
		goto E
	}
	g = ai
	c = aj
	K = ao
	L = ak
	N = al
	O = am
	P = an
	goto b
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto u
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto v
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto w
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto x
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bQ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto y
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bP + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	goto z
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bO + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	goto A
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a0
	goto B
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bM {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bM + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	goto C
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bL + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	goto D
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < co {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	fM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fM != 0 {
		goto bl
	}
	fN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[27])))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cq + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cr != 0 {
		bm = cr
		goto bn
	}
	fO = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[28])))
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cs {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cs + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	bm = ap
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct != 0 {
		bn = ct
		goto bp
	}
	fP = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cu {
		goto bq
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cu + 1
bq:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	bn = cv
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cw != 0 {
		bo = cw
		goto br
	}
	fR = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < cx {
		goto bs
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = cx + 1
bs:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	bo = cy
br:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cz != 0 {
		bp = cz
		goto bt
	}
	fT = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < cA {
		goto bu
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = cA + 1
bu:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cB
	bp = cB
bt:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cC != 0 {
		bq = cC
		goto bv
	}
	fV = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < cD {
		goto bw
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = cD + 1
bw:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	bq = cE
bv:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cF != 0 {
		br = cF
		goto bx
	}
	fX = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < cG {
		goto by
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = cG + 1
by:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	br = cH
bx:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cI != 0 {
		g = bm
		c = bn
		K = cI
		L = bo
		N = bp
		O = bq
		P = br
		goto b
	}
	fZ = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cJ {
		goto bz
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = cJ + 1
bz:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cK
	g = bm
	c = bn
	K = cK
	L = bo
	N = bp
	O = bq
	P = br
	goto b
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cn + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	goto N
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cm + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bh
	goto O
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cl {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	goto P
R:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ck {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	goto Q
S:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cj {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cj + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	goto R
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ci {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ci + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	goto S
U:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ch {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ch + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	goto T
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	goto U
az:
	cL = J + 8549
	goto aA
aB:
	cM = 2
	goto aC
d:
	fc = m.G1
	Fn1659(m, fc+9812, aQ, fc+2352)
	a = m.M
	aR = g
	aS = c
	fd = 0
	goto aQ
j:
	aQ = 175
	goto d
aH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bI
	}
	f9 = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cR, ga)
	a = m.M
	if gb == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cS = Fn1665(m, bs)
	a = m.M
	if cS == 0 {
		goto j
	}
	o = cS
	goto F
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cT + 1
bJ:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cU + 1
bK:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	R = bt
	B = bu
	cX = b + 112
	cY = 5
	goto aJ
aK:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto W
	}
	gi = m.G20
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, c7, gj)
	a = m.M
	if gk != 0 {
		goto bL
	}
	aQ = 177
	goto d
W:
	c8 = Fn1665(m, bv)
	a = m.M
	if c8 != 0 {
		p = c8
		goto I
	}
	aQ = 177
	goto d
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aL:
	gp = m.Env.PyObject_GetAttr(m, p, c9)
	a = m.M
	l = gp
	goto aM
a:
	e7 = m.G1
	Fn1659(m, e7+9812, F, e7+2352)
	a = m.M
	s = G
	t = 0
	u = h
	v = H
	w = I
	goto c
X:
	F = 179
	G = c
	H = 0
	I = f
	goto a
e:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	e5 = m.G1
	Fn1659(m, e5+9812, 179, e5+2352)
	a = m.M
	e6 = 0
	s = c
	t = e6
	u = h
	v = e6
	w = f
	goto c
Z:
	eT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eT {
		goto aa
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eU
	if eU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	bH = 0
	eV = 179
	ha = Fn1738(m)
	a = m.M
	if ha == bH {
		goto bM
	}
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
p:
	F = 183
	G = j
	H = k
	I = f
	goto a
aN:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dd + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	h = m.Env.PyObject_VectorcallMethod(m, gr, b+112, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto q
	}
	bw = de + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dg = bw
		goto bO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto q
	}
	dg = df
bO:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if h == 0 {
		aQ = 177
		goto d
	}
	gs = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[35])))
	gt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dj == 0 {
		goto bP
	}
	gu = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, h, di)
	a = m.M
	f = gu
bQ:
	if f != 0 {
		goto bR
	}
	F = 178
	G = c
	H = 0
	I = g
	goto a
bP:
	gv = m.Env.PyObject_GetAttr(m, h, di)
	a = m.M
	f = gv
	goto bQ
bR:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto ac
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	dm = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[29])))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[36])))
	gx = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bx, gx)
	a = m.M
	if T == 0 {
		goto bS
	}
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		n = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dn + 1
	n = T
ad:
	gB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[37])))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dr == 0 {
		goto bT
	}
	gD = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, d, dq)
	a = m.M
	C = gD
bU:
	if C != 0 {
		goto bV
	}
	ds = 0
	aF = c
	aG = n
	aH = h
	aI = ds
	aJ = 179
	aK = f
	aL = ds
	goto aP
bS:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bW
	}
	gy = m.G20
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, do, gz)
	a = m.M
	if gA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dp = Fn1665(m, bx)
	a = m.M
	if dp == 0 {
		goto X
	}
	n = dp
	goto ad
bT:
	gE = m.Env.PyObject_GetAttr(m, d, dq)
	a = m.M
	C = gE
	goto bU
bV:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gG = m.G32
	if gF == gG {
		goto bX
	}
	dx = b + 112 | 4
	U = n
	D = 0
	dy = -2147483644
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	e = Fn1658(m, U, dx, dy)
	a = m.M
	if D == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dD {
		goto af
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	if dE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if e != 0 {
		goto bZ
	}
	F = 179
	G = c
	H = 0
	I = f
	goto a
bX:
	by = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dt {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt + 1
b0:
	du = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < du {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = du + 1
b1:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	dx = b + 112
	U = by
	D = bz
	dy = 5
	goto bY
bZ:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = m.G13
	if dF == gH {
		goto b2
	}
	gI = m.G11
	if dF != gI {
		goto b3
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dG != 2 {
		V = dG
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		dJ = dH
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dJ = gJ
b4:
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dK <= 1073741823 {
		dQ = as
		bC = bA
		dR = dK
		goto ai
	}
	W = as
	X = bA
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		j = W
		k = X
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT == 0 {
		dZ = e
		d0 = W
		d1 = X
		goto ak
	}
	j = W
	k = X
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	au = m.Env.PyObject_VectorcallMethod(m, gV, b+112, int32(-2147483646), int32(0))
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto am
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	if au != 0 {
		goto b6
	}
	F = 180
	G = j
	H = k
	I = f
	goto a
an:
	eJ = f
	eK = eD
	ax = eE
	eL = h
	eM = eF
	eN = eG
	eO = eH
	eP = eI
	goto aO
ak:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	j = d0
	k = d1
	goto f
b3:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	r = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if r != 0 {
		goto b7
	}
	eS = 0
	goto Z
ai:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dR + 1
	W = dQ
	X = bC
	goto aj
b8:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dO + 1
b9:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dP {
		W = at
		X = bB
		goto aj
	}
	dQ = at
	bC = bB
	dR = dP
	goto ai
ah:
	if V < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gK = m.G1
	gL = m.G34
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, gK+107006, b+32)
	a = m.M
	goto e
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dL == 2 {
		goto b8
	}
	V = dL
	goto ah
ca:
	if V < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	dM = m.G1
	if V == 1 {
		goto cb
	}
	dN = 29282
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM + dN
	gO = m.G34
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, dM+55781, b+48)
	a = m.M
	goto e
cb:
	dN = 107542
	goto cc
b7:
	Y = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y == 0 {
		eS = 1
		goto Z
	}
	dW = 0
	gS = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gT = Fn1741(m, gS)
	a = m.M
	if !(dW <= gT) {
		eD = c
		eE = Y
		eF = 179
		eG = r
		eH = dW
		eI = i
		goto an
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		j = r
		k = Y
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		j = r
		k = Y
		goto f
	}
	dZ = i
	d0 = r
	d1 = Y
	goto ak
b6:
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	gW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	ea = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gX
	x = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[39])))
	if x == 0 {
		goto ce
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eb + 1
cf:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[40])))
	av = m.Env.PyObject_VectorcallMethod(m, gZ, b+112, int32(-2147483645), x)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	if av != 0 {
		goto cg
	}
	eg = m.G1
	Fn1659(m, eg+9812, 181, eg+2352)
	a = m.M
	s = j
	t = 0
	u = h
	v = k
	w = f
	goto c
ce:
	eC = 0
	eD = j
	eE = d
	eF = 181
	eG = eC
	eH = k
	eI = eC
	goto an
cg:
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[41])))
	g2 = m.Env.PyObject_SetItem(m, d, g1, j)
	a = m.M
	if !(0 <= g2) {
		F = 182
		G = j
		H = k
		I = f
		goto a
	}
	ej = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[29])))
	bE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[42])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bE, g4)
	a = m.M
	if Z == 0 {
		goto ch
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		q = Z
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ek + 1
	q = Z
at:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G32
	if g8 == g9 {
		goto ci
	}
	aa = q
	E = 0
	er = -2147483643
	es = b + 112 | 4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aw = Fn1658(m, aa, es, er)
	a = m.M
	if E == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto s
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	if aw == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ex {
		goto av
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA <= 1073741823 {
		goto ck
	}
	s = j
	t = ez
	u = h
	v = k
	w = f
	goto c
ch:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cl
	}
	g5 = m.G20
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, el, g6)
	a = m.M
	if g7 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	em = Fn1665(m, bE)
	a = m.M
	if em == 0 {
		goto p
	}
	q = em
	goto at
ci:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < en {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = en + 1
cm:
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eo {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eo + 1
cn:
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	aa = bF
	E = bG
	er = 6
	es = b + 112
	goto cj
ck:
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	s = j
	t = eB
	u = h
	v = k
	w = f
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eW = m.G1
	if r != 0 {
		goto co
	}
	eX = 29282
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW + eX
	hb = m.G34
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, eW+55781, b+64)
	a = m.M
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
co:
	eX = 107542
	goto cp
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fO, b, bT, bf, fP, fQ, fR, bU, fS, bV, fT, bW, bX, O, bY int32
	var bZ, b0, fU, fV, fW, fX, fY, ak, b1, b2, bg, fZ, f0, f1, f2, b3 int32
	var f3, f4, ad, f5, f6, v, b4, al, b5, b6, c, b7, f7, f8, b8, aU int32
	var f9, b9, ca, cb, cc, cd, am, aV, ga, gb, gc, ce, d, bh, cf, an int32
	var bi, t, E, s, w, gd, ge, cg, gf, bj, ch, bk, ci, bl, cj, bm int32
	var ck, cl, gg, gh, gi, bn, cm, cn, co, gj, bo, gk, ao, cp, cq, gl int32
	var gm, gn, cr, x, cs, z, ct, cu, gp, gq, gr, cv, bp, gs, gt, gu int32
	var gv, gw, gx, cw, cx, cy, cz, cA, gy, gz, bq, br, cB, cC, cD, cE int32
	var cF, ae, ap, cG, aW, cH, cI, cJ, cK, cL, cM, cN, e, aX, cO, cP int32
	var gA, cQ, gB, cR, gC, gD, g, L, cS, cT, cU, gE, cV, gF, cW, gG int32
	var gH, f, cX, cY, cZ, gI, c0, gJ, c1, gK, gL, P, c2, c3, c4, c5 int32
	var c6, c7, gM, bs, gN, aq, c8, c9, gO, gP, gQ, da, F, gR, db, gS int32
	var dc, gT, gU, G, bt, dd, de, gV, gW, bu, bv, df, dg, dh, di, af int32
	var ar, dj, dk, dl, A, dm, dn, do, dp, as, dq, gX, gY, gZ, g0, dr int32
	var ds, dt, du, dv, dw, g1, bw, g2, at, dx, dy, g3, g4, g5, dz, H int32
	var g6, dA, g7, dB, g8, g9, I, bx, dC, dD, ha, hb, by, bz, dE, dF int32
	var dG, dH, ag, au, dI, dJ, dK, B, dL, dM, dN, dO, bA, hc, hd, he int32
	var hf, dP, dQ, dR, dS, dT, dU, hg, bB, hh, av, dV, dW, hi, hj, hk int32
	var dX, J, hl, hm, bC, bD, dY, dZ, d0, d1, aw, ah, d2, d3, d4, r int32
	var d5, d6, d7, d8, aY, d9, ea, eb, hn, bE, ho, ax, ec, ed, hp, hq int32
	var hr, ee, C, ef, hs, bF, ht, ay, eg, eh, hu, hv, hw, ei, Q, hx int32
	var hy, bG, bH, ej, ek, el, em, R, en, ai, eo, hz, S, ep, bI, eq int32
	var er, es, et, eu, ev, ew, ex, bJ, ey, ez, eA, eB, y, aZ, hA, hB int32
	var eC, hC, eD, hD, hE, T, eE, eF, eG, hF, eH, eI, hG, eJ, hH, eK int32
	var hI, hJ, eL, eM, bK, bL, bM, bN, eN, eO, u, bO, K, eP, eQ, eR int32
	var hK, eS, hL, eT, hM, hN, U, eU, hO, eV, eW, eX, eY, eZ, bP, e0 int32
	var e1, e2, h, i, j, k, l, n, o, p, q, e3, a0, a1, aj, a2 int32
	var az, a3, a4, a5, a6, a7, a8, e4, e5, e6, e7, bQ, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, e8, e9, aK, V, W, aL, a9, aM, aN, X int32
	var Y, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, bR, fl, fm, fn int32
	var fo, fp, aO, aP, aQ, aR, aS, fq, fr, Z, aa, ab, D, ac, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, N, ba, fD, fE, bb, fF, fG int32
	var bc, fH, fI, bd, fJ, fK, be, fL, fM, fN, aT int32
	var hP, hQ int64
	_, _, _ = fY, f2, gc
	bS = 0
	fO = m.G0
	b = fO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bT = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hQ
	if l3 == bS {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto b
	}
	if bf == 0 {
		goto L
	}
	if l2 != 0 {
		goto M
	}
	fP = m.G1
	fQ = Fn3650(m, l3, l1+l2<<2, b+64, b+80, 0, bf, fP+53445)
	a = m.M
	if -1 < fQ {
		goto aF
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = fR
aG:
	if ak == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == 0 {
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fJ {
		goto i
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK
	if fK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fL {
		goto j
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fM
	if fM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j:
	fN = m.G1
	Fn3552(m, fN+53426, 433, fN+3459)
	a = m.M
	aT = 0
d:
	m.G0 = b + 96
	return aT
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba == 0 {
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fD {
		goto k
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fE
	if fE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == 0 {
		goto l
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fF {
		goto l
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	if fG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		aT = N
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fH {
		aT = N
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fI
	if fI != 0 {
		aT = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aT = N
	goto d
aH:
	fC = m.G1
	Fn3552(m, fC+53426, 436, fC+3459)
	a = m.M
	N = 0
	goto c
e:
	if ab == 0 {
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fs {
		goto m
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ft
	if ft != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	if Z == 0 {
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto o
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if ac == 0 {
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto p
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if D != 0 {
		goto aI
	}
	N = 0
	goto c
q:
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fq {
		Z = aO
		aa = aP
		ab = aQ
		D = aR
		ac = aS
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fr
	if fr != 0 {
		Z = aO
		aa = aP
		ab = aQ
		D = aR
		ac = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	Z = aO
	aa = aP
	ab = aQ
	D = aR
	ac = aS
	goto e
N:
	fp = m.G1
	Fn3552(m, fp+53426, fm, fp+3459)
	a = m.M
	aO = fl
	aP = fn
	aQ = c
	aR = 0
	aS = fo
	goto q
O:
	bR = 0
	fl = bR
	fm = fk
	fn = bR
	fo = bR
	goto N
f:
	if V == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if Y == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	fi = m.G1
	Fn3552(m, fi+53426, a9, fi+3459)
	a = m.M
	fj = 0
	if v != 0 {
		aO = aK
		aP = aL
		aQ = aM
		aR = fj
		aS = aN
		goto q
	}
	Z = aK
	aa = aL
	ab = aM
	D = fj
	ac = aN
	goto e
v:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		aK = aA
		V = aB
		W = aC
		aL = aD
		a9 = aE
		aM = aF
		aN = aG
		X = aI
		Y = aJ
		goto f
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9
	if e9 != 0 {
		aK = aA
		V = aB
		W = aC
		aL = aD
		a9 = aE
		aM = aF
		aN = aG
		X = aI
		Y = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aK = aA
	V = aB
	W = aC
	aL = aD
	a9 = aE
	aM = aF
	aN = aG
	X = aI
	Y = aJ
	goto f
w:
	e4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	if aj == 0 {
		goto x
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto x
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	bQ = 0
	if a6 == bQ {
		aK = a0
		V = a1
		W = bQ
		aL = a2
		a9 = a3
		aM = a4
		aN = a5
		X = a7
		Y = a8
		goto f
	}
	aA = a0
	aB = a1
	aC = bQ
	aD = a2
	aE = a3
	aF = a4
	aG = a5
	aH = a6
	aI = a7
	aJ = a8
	goto v
a:
	e3 = 0
	a0 = h
	a1 = i
	aj = j
	a2 = k
	az = l
	a3 = n
	a4 = o
	a5 = p
	a6 = q
	a7 = e3
	a8 = e3
	goto w
Q:
	an = b + 68
	bi = 0
	t = bi
	E = cf
	s = bi
	w = bi
y:
	if bh != 0 {
		goto aJ
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ge = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gd != ge {
		goto aK
	}
	if cg <= E {
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(gf+E<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ch < 1073741824 {
		bl = bj
		cj = ch
		goto R
	}
	bm = bj
S:
	e = bm
	aX = E + 1
aL:
	if w == 0 {
		goto z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	gA = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[45])))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cR == 0 {
		goto aM
	}
	gC = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, e, cQ)
	a = m.M
	g = gC
aN:
	L = 0
	if g != 0 {
		goto aO
	}
	cS = 0
	h = e
	i = cS
	j = cS
	k = t
	l = d
	n = 440
	o = c
	p = s
	q = L
	goto a
T:
	d = O
	bh = ce
	cf = 0
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV + 53445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV + 29282
	ga = m.G16
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aV+106922, b+16)
	a = m.M
	goto b
aP:
	b3 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[47])))
	ad = Fn3540(m, f4, b+64, 1)
	a = m.M
	if ad == 0 {
		goto aH
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[46])))
	v = Fn3541(m, ad, f6)
	a = m.M
	if v != 0 {
		goto aQ
	}
	b4 = 0
	ca = b4
	cb = ad
	cc = 436
	cd = b4
aR:
	am = 0
	h = ca
	i = am
	j = am
	k = am
	l = cb
	n = cc
	o = cd
	p = am
	q = am
	goto a
L:
	if l2 != 0 {
		goto M
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 53445
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, bg+97034, b)
	a = m.M
	goto b
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		bX = bU
		goto aS
	}
	fS = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < bV {
		goto aT
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = bV + 1
aT:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = bW
aS:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O != 0 {
		goto aU
	}
	bZ = b + 64
aV:
	b0 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0 + 53445
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fV
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, b0+97034, b+48)
	a = m.M
	ak = O
	goto aG
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bY != 0 {
		goto aP
	}
	bZ = b + 64 | 4
	goto aV
aQ:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
	if al == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		fk = 438
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f7 = m.G11
	if b7 == f7 {
		goto aW
	}
	f8 = m.G13
	if b7 != f8 {
		goto aX
	}
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		ce = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b8 + 1
	ce = 0
	goto T
aX:
	aU = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if aU == 0 {
		fk = 439
		goto O
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(f9)+112))
	if b9 != 0 {
		d = aU
		bh = b9
		cf = -1
		goto Q
	}
	ca = 0
	cb = aU
	cc = 439
	cd = c
	goto aR
V:
	e2 = 0
	h = e
	i = e2
	j = e2
	k = g
	l = d
	n = 443
	o = c
	p = f
	q = L
	goto a
W:
	e1 = 0
	h = e
	i = e1
	j = as
	k = g
	l = d
	n = 444
	o = c
	p = f
	q = e1
	goto a
B:
	e0 = 0
	h = e
	i = e0
	j = bP
	k = g
	l = d
	n = 446
	o = c
	p = f
	q = e0
	goto a
X:
	eZ = 0
	h = e
	i = eZ
	j = aY
	k = r
	l = d
	n = 448
	o = c
	p = f
	q = eZ
	goto a
aY:
	h = e
	i = 0
	j = aY
	k = r
	l = d
	n = 448
	o = c
	p = f
	q = C
	goto a
g:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	co = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[49])))
	bo = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[50])))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bo, gk)
	a = m.M
	if ao == 0 {
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cp {
		x = ao
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cp + 1
	x = ao
Z:
	cs = 453
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto a0
	}
	ct = 0
	cy = ct
	cz = ct
a1:
	cA = 0
	aA = w
	aB = cy
	aC = cA
	aD = t
	aE = cs
	aF = c
	aG = s
	aH = x
	aI = cA
	aJ = cz
	goto v
aJ:
	ck = m.T0[bh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ck != 0 {
		e = ck
		aX = E
		goto aL
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto g
	}
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = Fn3576(m, cl, gh)
	a = m.M
	if gi != 0 {
		goto a2
	}
	bn = 0
	h = w
	i = bn
	j = bn
	k = t
	l = d
	n = 439
	o = c
	p = s
	q = bn
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
	bm = bl
	goto S
aK:
	if cg <= E {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		bm = bk
		goto S
	}
	bl = bk
	cj = ci
	goto R
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
C:
	fl = w
	fm = 452
	fn = t
	fo = s
	goto N
aZ:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a3
	}
	gl = m.G20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cq, gm)
	a = m.M
	if gn == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cr = Fn3555(m, bo)
	a = m.M
	if cr == 0 {
		goto C
	}
	x = cr
	goto Z
a4:
	gy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gz = m.G32
	if gy == gz {
		goto a5
	}
	cF = -2147483647
	ae = 0
	ap = x
	cG = an
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aW = m.Env.PyObject_VectorcallDict(m, ap, cG, cF, z)
	a = m.M
	if ae == 0 {
		goto D
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	if aW == 0 {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cN + 1
a7:
	aO = w
	aP = t
	aQ = c
	aR = aW
	aS = s
	goto q
a0:
	cu = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[51])))
	gr = m.Env.PyDict_SetItem(m, z, gq, bX)
	a = m.M
	if !(cu <= gr) {
		cv = 0
		aA = w
		aB = cu
		aC = z
		aD = t
		aE = cs
		aF = c
		aG = s
		aH = x
		aI = cv
		aJ = cv
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	gt = m.G10
	if bp == gt {
		goto ac
	}
	if gs&536870912 != 0 {
		goto ac
	}
	gu = m.G10
	gv = m.Env.PyType_IsSubtype(m, bp, gu)
	a = m.M
	if gv == 0 {
		goto a8
	}
ac:
	gw = Fn3695(m, z, c)
	a = m.M
	cw = gw
a9:
	cx = 0
	if cx <= cw {
		goto a4
	}
	cy = cx
	cz = z
	goto a1
a8:
	gx = Fn3696(m, z, c)
	a = m.M
	cw = gx
	goto a9
a5:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	br = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cB {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cB + 1
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cC + 1
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	cF = 2
	ae = br
	ap = bq
	cG = b + 64
	goto a6
aM:
	gD = m.Env.PyObject_GetAttr(m, e, cQ)
	a = m.M
	g = gD
	goto aN
aO:
	if t == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	gE = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[52])))
	gF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cW == 0 {
		goto bc
	}
	gG = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, g, cV)
	a = m.M
	f = gG
bd:
	if f != 0 {
		goto be
	}
	cX = 0
	h = e
	i = cX
	j = cX
	k = g
	l = d
	n = 441
	o = c
	p = s
	q = L
	goto a
bc:
	gH = m.Env.PyObject_GetAttr(m, g, cV)
	a = m.M
	f = gH
	goto bd
be:
	if s == 0 {
		goto F
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	gI = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[53])))
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if c1 == 0 {
		goto bf
	}
	gK = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, v, c0)
	a = m.M
	P = gK
bg:
	c2 = 442
	if P != 0 {
		goto bh
	}
	c3 = 0
	h = e
	i = c3
	j = c3
	k = g
	l = d
	n = c2
	o = c
	p = f
	q = L
	goto a
bf:
	gL = m.Env.PyObject_GetAttr(m, v, c0)
	a = m.M
	P = gL
	goto bg
bh:
	c4 = m.Env.PyObject_IsInstance(m, g, P)
	a = m.M
	if c4 == -1 {
		h = e
		i = 0
		j = P
		k = g
		l = d
		n = c2
		o = c
		p = f
		q = L
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if c4 != 0 {
		goto bi
	}
	u = g
h:
	bO = 451
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto bj
	}
	eP = 0
	h = e
	i = eP
	j = eP
	k = u
	l = d
	n = bO
	o = c
	p = f
	q = L
	goto a
af:
	goto aY
bi:
	c7 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[49])))
	bs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[54])))
	gN = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bs, gN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		F = aq
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = c8 + 1
	F = aq
ag:
	gR = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[55])))
	gS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dc == 0 {
		goto bl
	}
	gT = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, F, db)
	a = m.M
	G = gT
bm:
	bt = 443
	if G != 0 {
		goto bn
	}
	h = e
	i = F
	j = 0
	k = g
	l = d
	n = bt
	o = c
	p = f
	q = L
	goto a
bk:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bo
	}
	gO = m.G20
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, c9, gP)
	a = m.M
	if gQ == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	da = Fn3555(m, bs)
	a = m.M
	if da == 0 {
		goto V
	}
	F = da
	goto ag
bl:
	gU = m.Env.PyObject_GetAttr(m, F, db)
	a = m.M
	G = gU
	goto bm
bn:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	gV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gW = m.G32
	if gV == gW {
		goto bp
	}
	af = 0
	ar = G
	dj = -2147483647
	dk = an
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	dl = 0
	A = Fn3548(m, ar, dk, dj, dl)
	a = m.M
	if af == dl {
		goto G
	}
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	as = 0
	if A != 0 {
		goto br
	}
	dq = 0
	h = e
	i = dq
	j = as
	k = g
	l = d
	n = bt
	o = c
	p = f
	q = dq
	goto a
bp:
	bu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < df {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = df + 1
bs:
	dg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dg {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dg + 1
bt:
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	af = bv
	ar = bu
	dj = 2
	dk = b + 64
	goto bq
br:
	gX = m.G26
	if A == gX {
		goto ak
	}
	gY = m.G14
	if A == gY {
		goto ak
	}
	gZ = m.G5
	if A != gZ {
		goto bu
	}
ak:
	g0 = m.G26
	dt = base.B2i32(A == g0)
bv:
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if dt != 0 {
		goto am
	}
	dw = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[49])))
	bw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[54])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bw, g2)
	a = m.M
	if at == 0 {
		goto bw
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		H = at
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dx + 1
	H = at
an:
	g6 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[56])))
	g7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dB == 0 {
		goto bx
	}
	g8 = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, H, dA)
	a = m.M
	I = g8
by:
	bx = 444
	if I != 0 {
		goto bz
	}
	h = e
	i = 0
	j = as
	k = g
	l = d
	n = bx
	o = c
	p = f
	q = H
	goto a
bA:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		u = r
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		u = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = r
	goto h
H:
	h = e
	i = bK
	j = bL
	k = bM
	l = d
	n = bN
	o = c
	p = f
	q = 0
	goto a
bu:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bv
	}
	bK = dr
	bL = A
	bM = g
	bN = bt
	goto H
am:
	dU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[49])))
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[57])))
	hh = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bB, hh)
	a = m.M
	if av == 0 {
		goto bB
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		J = av
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dV + 1
	J = av
ao:
	hl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hm = m.G32
	if hl == hm {
		goto bC
	}
	aw = J
	ah = 0
	d2 = -2147483647
	d3 = an
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	d4 = 0
	r = Fn3548(m, aw, d3, d2, d4)
	a = m.M
	if ah == d4 {
		goto I
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d5 {
		goto I
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d6
	if d6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	aY = 0
	if r == aY {
		bP = aY
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	eb = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[49])))
	bE = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[58])))
	ho = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bE, ho)
	a = m.M
	if ax == 0 {
		goto bE
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ec {
		C = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ec + 1
	C = ax
ar:
	ef = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[49])))
	bF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[59])))
	ht = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hs, bF, ht)
	a = m.M
	if ay == 0 {
		goto bF
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		Q = ay
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg + 1
	Q = ay
as:
	hx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hy = m.G32
	if hx == hy {
		goto bG
	}
	R = 0
	en = -2147483648
	ai = C
	eo = an
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	hz = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[60])))
	if S != 0 {
		goto bI
	}
	ey = R
	ez = ai
	eA = Q
bJ:
	eB = 0
	a0 = e
	a1 = ey
	aj = eB
	a2 = r
	az = d
	a3 = 448
	a4 = c
	a5 = f
	a6 = ez
	a7 = eA
	a8 = eB
	goto w
bw:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bK
	}
	g3 = m.G20
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, dy, g4)
	a = m.M
	if g5 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dz = Fn3555(m, bw)
	a = m.M
	if dz == 0 {
		goto W
	}
	H = dz
	goto an
bx:
	g9 = m.Env.PyObject_GetAttr(m, H, dA)
	a = m.M
	I = g9
	goto by
bz:
	dC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	ha = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hb = m.G32
	if ha == hb {
		goto bL
	}
	ag = 0
	au = I
	dI = -2147483647
	dJ = an
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	dK = 0
	B = Fn3548(m, au, dJ, dI, dK)
	a = m.M
	if ag == dK {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
J:
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	if B != 0 {
		goto bN
	}
	bA = 0
	h = e
	i = bA
	j = bA
	k = g
	l = d
	n = bx
	o = c
	p = f
	q = bA
	goto a
bL:
	by = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dE {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dE + 1
bO:
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dF + 1
bP:
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	ag = bz
	au = by
	dI = 2
	dJ = b + 64
	goto bM
bN:
	hc = m.G26
	if B == hc {
		goto aw
	}
	hd = m.G14
	if B == hd {
		goto aw
	}
	he = m.G5
	if B != he {
		goto bQ
	}
aw:
	hf = m.G26
	dR = base.B2i32(B == hf)
bR:
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dS {
		goto ax
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dT
	if dT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	if dR != 0 {
		goto am
	}
	u = g
	goto h
bQ:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bR
	}
	bK = dP
	bL = B
	bM = g
	bN = bx
	goto H
bB:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bS
	}
	hi = m.G20
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, dW, hj)
	a = m.M
	if hk == 0 {
		bP = as
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dX = Fn3555(m, bB)
	a = m.M
	if dX == 0 {
		bP = as
		goto B
	}
	J = dX
	goto ao
bC:
	bC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dY + 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dZ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dZ + 1
bU:
	d0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d0 {
		goto ay
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d1
	if d1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	aw = bC
	ah = bD
	d2 = 2
	d3 = b + 64
	goto bD
bE:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bV
	}
	hp = m.G20
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, ed, hq)
	a = m.M
	if hr == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ee = Fn3555(m, bE)
	a = m.M
	if ee == 0 {
		goto X
	}
	C = ee
	goto ar
bF:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bW
	}
	hu = m.G20
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, eh, hv)
	a = m.M
	if hw == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ei = Fn3555(m, bF)
	a = m.M
	if ei == 0 {
		goto af
	}
	Q = ei
	goto as
bG:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
bX:
	ek = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ek {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ek + 1
bY:
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto az
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	R = bH
	en = 1
	ai = bG
	eo = b + 64
	goto bH
bZ:
	y = m.Env.PyList_New(m, int32(1))
	a = m.M
	if y != 0 {
		goto b0
	}
	aZ = 0
	a0 = e
	a1 = aZ
	aj = aZ
	a2 = r
	az = d
	a3 = 448
	a4 = c
	a5 = f
	a6 = aZ
	a7 = aZ
	a8 = bI
	goto w
bI:
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ep + 1
b1:
	bI = m.Env.PyObject_Vectorcall(m, ai, eo, en, S)
	a = m.M
	if R == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	es = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < es {
		goto aA
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = et
	if et != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	eu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eu {
		goto aB
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ev
	if ev != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	ew = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ew {
		goto aC
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ex
	if ex != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	if bI != 0 {
		goto bZ
	}
	bJ = 0
	ey = bJ
	ez = bJ
	eA = bJ
	goto bJ
b0:
	hA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(hA))) = bI
	hB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[61])))
	hC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if eD == 0 {
		goto b2
	}
	hD = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, r, eC)
	a = m.M
	T = hD
b3:
	eE = 449
	if T != 0 {
		goto b4
	}
	eF = 0
	h = e
	i = eF
	j = y
	k = r
	l = d
	n = eE
	o = c
	p = f
	q = eF
	goto a
b2:
	hE = m.Env.PyObject_GetAttr(m, r, eC)
	a = m.M
	T = hE
	goto b3
b4:
	eG = 0
	hF = m.Env.PyList_Extend(m, y, T)
	a = m.M
	if !(eG <= hF) {
		h = e
		i = eG
		j = y
		k = r
		l = d
		n = eE
		o = c
		p = f
		q = T
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	hG = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[61])))
	hH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hH)+76))
	if eK == 0 {
		goto b5
	}
	hI = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, r, eJ, y)
	a = m.M
	eL = hI
b6:
	eM = 0
	if eM <= eL {
		goto bA
	}
	bK = eM
	bL = y
	bM = r
	bN = 447
	goto H
b5:
	hJ = m.Env.PyObject_SetAttr(m, r, eJ, y)
	a = m.M
	eL = hJ
	goto b6
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = f
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eR + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = u
	hK = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[62])))
	hL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eT == 0 {
		goto b9
	}
	hM = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, eS)
	a = m.M
	U = hM
ca:
	if U != 0 {
		goto cb
	}
	h = e
	i = 0
	j = K
	k = u
	l = d
	n = bO
	o = c
	p = f
	q = L
	goto a
b9:
	hN = m.Env.PyObject_GetAttr(m, e, eS)
	a = m.M
	U = hN
	goto ca
cb:
	eU = 0
	hO = m.Env.PyDict_SetItem(m, c, U, K)
	a = m.M
	if !(eU <= hO) {
		h = e
		i = eU
		j = K
		k = u
		l = d
		n = bO
		o = c
		p = f
		q = U
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eX {
		t = u
		E = aX
		s = f
		w = e
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eY
	if eY != 0 {
		t = u
		E = aX
		s = f
		w = e
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = u
	E = aX
	s = f
	w = e
	goto y
aI:
	fA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fA {
		N = D
		goto c
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fB
	if fB != 0 {
		N = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	N = D
	goto c
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gZ, b, cW, g0, bR, cX, g1, g2, c, cY, cZ, c0, g3, g4, g5, g6 int32
	var g7, c1, c2, bS, g8, g9, ha, hb, c3, c4, hc, bT, hd, aC, c5, c6 int32
	var he, hf, hg, c7, x, hh, c8, hi, c9, hj, hk, V, a9, da, db, dc int32
	var y, dd, de, df, dg, dh, hl, bU, hm, aD, di, dj, hn, ho, hp, dk int32
	var z, hq, hr, bV, bW, dl, dm, dn, do, au, dp, aE, dq, dr, w, ds int32
	var dt, du, dv, bX, hs, ht, hu, hv, dw, dx, T, ba, hw, hx, hy, dy int32
	var dz, dA, hz, dB, hA, dC, dD, dE, dF, e, dG, hB, bY, hC, aF, dH int32
	var dI, hD, hE, hF, dJ, A, hG, hH, bZ, b0, dK, dL, dM, dN, dO, aG int32
	var av, dP, dQ, f, dR, dS, dT, dU, b1, dV, dW, hI, hJ, dX, dY, bb int32
	var dZ, hK, d0, b2, d1, d2, aH, hL, hM, hN, hO, b3, d3, d4, d5, hP int32
	var hQ, hR, bc, d6, b4, d7, d8, b5, d9, aI, aJ, ea, eb, n, ec, ed int32
	var hS, b6, W, aK, ee, hT, hU, b7, ef, eg, eh, ei, ej, h, g, ek int32
	var hV, b8, hW, aL, el, em, hX, hY, hZ, en, B, h0, eo, h1, ep, h2 int32
	var h3, X, aw, eq, er, es, et, eu, bd, h4, h5, be, h6, h7, aM, ax int32
	var ev, ew, ex, h8, b9, h9, aN, ey, ez, ia, ib, ic, eA, C, id, ie int32
	var ca, cb, eB, eC, eD, eE, aO, ay, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, d, j, k, l, ig, ih, ii, eP, ij, eQ, ik, il, az, eR int32
	var im, in, eS, eT, io, ip, cc, iq, ir, eU, i, eV, is, cd, it, aP int32
	var eW, eX, iu, iv, iw, eY, D, ix, eZ, iy, e0, iz, iA, Y, ce, cf int32
	var cg, ch, ci, cj, ck, cl, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var cm, fb, fc, fd, fe, ff, iB, fg, iC, fh, iD, iE, p, iF, iG, iH int32
	var iI, fi, fj, fk, fl, fm, iJ, fn, iK, fo, iL, iM, Z, iN, fp, fq int32
	var fr, iO, cn, iP, aQ, fs, ft, iQ, iR, iS, fu, o, iT, fv, iU, fw int32
	var iV, iW, E, co, bf, iX, fx, iY, fy, iZ, i0, F, i1, fz, i2, fA int32
	var i3, i4, U, fB, fC, fD, i5, fE, i6, fF, i7, i8, aa, i9, ja, cp int32
	var cq, fG, fH, fI, fJ, ab, fK, aA, fL, jb, ac, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aB, f2, f3, f4, f5 int32
	var f6, f7, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, f8, f9, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ga, gb, gc, cE, cF, gd int32
	var ge, gf, jc, gg, gh, jd, je, jf, cG, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, cH, cI, ad, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, gs, gt, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ae, gu, gv int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, gw, gx, af, ag, ah, ai, aj, ak, al, am, an, gy int32
	var gz, gA, gB, gC, gD, ao, ap, aq, ar, as, at, gE, gF, cT, cU, cV int32
	var gG, q, r, s, t, u, v, gH, a3, bN, a4, a5, a6, a7, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, bO, gS, gT, bP, gU, gV, bQ, gW int32
	var gX, gY, a8 int32
	var jg int64
	_, _, _, _, _, _ = g7, hb, hy, hO, hR, jf
	gZ = m.G0
	b = gZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	jg = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jg
	if l3 == 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto d
	}
	if bR == 0 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	cX = 0
	g1 = m.G1
	g2 = Fn4926(m, l3, l1+l2<<2, b+112, b+104, cX, bR, g1+11126)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 < cX {
		goto aN
	}
	if c != 0 {
		goto aO
	}
	cZ = b + 112
aP:
	c0 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0 + 11126
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, c0+97034, b+48)
	a = m.M
aN:
	if c == 0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ == 0 {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gW {
		goto k
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gX
	if gX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
k:
	gY = m.G1
	Fn4659(m, gY+11099, 171, gY+1823)
	a = m.M
	a8 = 0
f:
	m.G0 = b + 144
	return a8
H:
	if a6 == 0 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gI {
		goto l
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gJ
	if gJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	if a3 == 0 {
		goto m
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gK {
		goto m
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gL
	if gL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	if a4 == 0 {
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gM {
		goto n
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gN
	if gN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if a7 == 0 {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gO {
		goto o
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gP
	if gP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	gQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gQ {
		goto I
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gR
	if gR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bO == 0 {
		goto p
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gS {
		goto p
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gT
	if gT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
p:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP == 0 {
		a8 = a5
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gU {
		a8 = a5
		goto f
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gV
	if gV != 0 {
		a8 = a5
		goto f
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a8 = a5
	goto f
a:
	gH = m.G1
	Fn4659(m, gH+11099, t, gH+1823)
	a = m.M
	a3 = q
	bN = r
	a4 = s
	a5 = 0
	a6 = u
	a7 = v
	goto H
q:
	gG = 0
	q = cT
	r = c
	s = gG
	t = cU
	u = cV
	v = gG
	goto a
J:
	gF = 0
	cT = gF
	cU = gE
	cV = gF
	goto q
K:
	gE = 174
	goto J
L:
	gE = 175
	goto J
r:
	cT = bX
	cU = 175
	cV = 0
	goto q
M:
	cT = bX
	cU = 176
	cV = e
	goto q
b:
	q = ar
	r = ao
	s = as
	t = ap
	u = aq
	v = at
	goto a
g:
	if al == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if an == 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gC {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gD
	if gD != 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
	goto b
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gw {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gx
	if gx != 0 {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	af = bE
	ag = bF
	ah = bG
	ai = bH
	aj = bI
	ak = bJ
	al = bK
	am = bL
	an = bM
	goto g
O:
	if cJ == 0 {
		af = cK
		ag = cL
		ah = cM
		ai = cN
		aj = cO
		ak = cP
		al = cQ
		am = cR
		an = cS
		goto g
	}
	bD = cJ
	bE = cK
	bF = cL
	bG = cM
	bH = cN
	bI = cO
	bJ = cP
	bK = cQ
	bL = cR
	bM = cS
	goto N
h:
	if ae == 0 {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gu {
		goto u
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gv
	if gv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	cJ = bC
	cK = bt
	cL = bu
	cM = bv
	cN = bw
	cO = bx
	cP = by
	cQ = bz
	cR = bA
	cS = bB
	goto O
c:
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bt = G
	bu = H
	bv = J
	bw = K
	bx = L
	by = N
	bz = O
	bA = P
	bB = Q
	bC = R
	ae = S
	goto h
v:
	ad = 0
	G = c
	H = cH
	I = f
	J = e
	K = ad
	L = ad
	N = ad
	O = cI
	P = ad
	Q = ad
	R = ad
	S = ad
	goto c
P:
	gr = 0
	cJ = gi
	cK = gj
	cL = gk
	cM = gl
	cN = gm
	cO = gn
	cP = gp
	cQ = gr
	cR = gr
	cS = gq
	goto O
Q:
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto R
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	jc = Fn4931(m)
	a = m.M
	if jc != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gd
	gg = m.G1
	if W != 0 {
		goto aR
	}
	gh = 29282
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+55781, b+96)
	a = m.M
aQ:
	cG = 0
	gi = W
	gj = c
	gk = 176
	gl = e
	gm = 0
	gn = cG
	gp = cG
	gq = cG
	goto P
w:
	q = h
	r = c
	s = g
	t = 181
	u = e
	v = 0
	goto a
x:
	q = k
	r = d
	s = l
	t = cE
	u = j
	v = cF
	goto a
y:
	ao = d
	ap = 186
	aq = j
	ar = k
	as = l
	at = i
	goto b
S:
	gc = 0
	bD = ga
	bE = d
	bF = gb
	bG = j
	bH = k
	bI = l
	bJ = i
	bK = 0
	bL = gc
	bM = gc
	goto N
T:
	ao = d
	ap = 188
	aq = j
	ar = k
	as = l
	at = i
	goto b
aT:
	a3 = k
	bN = d
	a4 = l
	a5 = fN
	a6 = j
	a7 = i
	goto H
i:
	if aT == 0 {
		bt = aR
		bu = aS
		bv = aU
		bw = aV
		bx = aW
		by = aX
		bz = aY
		bA = aZ
		bB = a0
		bC = a1
		ae = a2
		goto h
	}
	G = aR
	H = aS
	I = aT
	J = aU
	K = aV
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	S = a2
	goto c
U:
	f8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f8 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f9
	if f9 != 0 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aR = bg
	aS = bi
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	aX = bn
	aY = bo
	aZ = bp
	a0 = bq
	a1 = br
	a2 = bs
	goto i
V:
	cD = 0
	if cs == cD {
		aR = cr
		aS = ct
		aT = cu
		aU = cv
		aV = cw
		aW = cx
		aX = cy
		aY = cz
		aZ = cA
		a0 = cB
		a1 = cD
		a2 = cC
		goto i
	}
	bg = cr
	bh = cs
	bi = ct
	bj = cu
	bk = cv
	bl = cw
	bm = cx
	bn = cy
	bo = cz
	bp = cA
	bq = cB
	br = cD
	bs = cC
	goto U
aU:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto W
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	fd = m.Env.PyObject_IsInstance(m, d, Y)
	a = m.M
	if fd != -1 {
		goto aV
	}
	ga = Y
	gb = 186
	goto S
X:
	cm = 0
	bg = e1
	bh = e2
	bi = e3
	bj = e4
	bk = e5
	bl = e6
	bm = e7
	bn = e8
	bo = cm
	bp = cm
	bq = cm
	br = e9
	bs = fa
	goto U
z:
	cl = 0
	e1 = ce
	e2 = cf
	e3 = cg
	e4 = cl
	e5 = ch
	e6 = ci
	e7 = cj
	e8 = ck
	e9 = cl
	fa = cl
	goto X
Y:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[66])))
	if ih == 0 {
		goto Z
	}
	ii = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[67])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eQ == 0 {
		goto aW
	}
	ik = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, d, eP)
	a = m.M
	az = ik
aX:
	eR = 182
	if az != 0 {
		goto aY
	}
	cE = eR
	cF = 0
	goto x
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto ab
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	if dy == 0 {
		goto aZ
	}
	hz = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[68])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dC == 0 {
		goto a0
	}
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	if dD == 0 {
		goto r
	}
	e = dD
A:
	dG = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[69])))
	bY = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[70])))
	hC = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bY, hC)
	a = m.M
	if aF == 0 {
		goto a1
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		A = aF
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	A = aF
ac:
	hG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hH = m.G32
	if hG == hH {
		goto a2
	}
	dO = b + 116
	aG = A
	av = 0
	dP = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	dQ = 0
	f = Fn4655(m, aG, dO, dP, dQ)
	a = m.M
	if av == dQ {
		goto B
	}
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	dT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dT {
		goto ad
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dU
	if dU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	b1 = 0
	if f != 0 {
		goto a4
	}
	dV = 0
	q = dV
	r = c
	s = dV
	t = 176
	u = e
	v = b1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 11126
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 29282
	hw = m.G16
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, ba+106922, b+16)
	a = m.M
	goto d
a5:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
a6:
	c4 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[69])))
	bT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[71])))
	hd = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bT, hd)
	a = m.M
	if aC == 0 {
		goto a7
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		x = aC
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5 + 1
	x = aC
ae:
	hh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[72])))
	hi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if c9 == 0 {
		goto a8
	}
	hj = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, x, c8)
	a = m.M
	V = hj
a9:
	if V != 0 {
		goto ba
	}
	a9 = 0
	ce = c
	cf = x
	cg = 174
	ch = a9
	ci = a9
	cj = a9
	ck = a9
	goto z
F:
	if l2 != 0 {
		goto G
	}
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS + 11126
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bS+97034, b)
	a = m.M
	goto d
aO:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cY != 0 {
		goto a5
	}
	cZ = b + 112 | 4
	goto aP
a7:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bb
	}
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, c6, hf)
	a = m.M
	if hg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	c7 = Fn4666(m, bT)
	a = m.M
	if c7 == 0 {
		goto K
	}
	x = c7
	goto ae
a8:
	hk = m.Env.PyObject_GetAttr(m, x, c8)
	a = m.M
	V = hk
	goto a9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dc = m.Env.PyObject_IsInstance(m, c, V)
	a = m.M
	if dc == -1 {
		y = 0
		G = c
		H = 174
		I = V
		J = y
		K = y
		L = y
		N = y
		O = y
		P = y
		Q = y
		R = y
		S = y
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	df = 0
	if dc != df {
		dg = 0
		d = c
		j = dg
		k = dg
		l = df
		goto Y
	}
	dh = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[69])))
	bU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[73])))
	hm = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bU, hm)
	a = m.M
	if aD == 0 {
		goto bc
	}
	di = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < di {
		z = aD
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = di + 1
	z = aD
ah:
	hq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hr = m.G32
	if hq == hr {
		goto bd
	}
	au = 0
	dp = b + 116
	aE = z
	dq = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	dr = 0
	w = Fn4655(m, aE, dp, dq, dr)
	a = m.M
	if au == dr {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	du = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	bX = 0
	if w == bX {
		goto r
	}
	hs = m.G26
	if w == hs {
		goto aj
	}
	ht = m.G14
	if w == ht {
		goto aj
	}
	hu = m.G5
	if w != hu {
		goto bf
	}
aj:
	hv = m.G26
	dy = base.B2i32(w == hv)
	goto aa
bc:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bg
	}
	hn = m.G20
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dj, ho)
	a = m.M
	if hp == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dk = Fn4666(m, bU)
	a = m.M
	if dk == 0 {
		goto L
	}
	z = dk
	goto ah
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dl {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dl + 1
bh:
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dm {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dm + 1
bi:
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	au = bW
	dp = b + 112
	aE = bV
	dq = 2
	goto be
bf:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dw <= dx {
		dy = dx
		goto aa
	}
	T = 0
	cr = c
	cs = w
	ct = 175
	cu = T
	cv = T
	cw = T
	cx = T
	cy = T
	cz = dw
	cA = T
	cB = T
	cC = T
	goto V
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		e = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
	e = c
	goto A
a0:
	dE = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	if dE == 0 {
		goto r
	}
	e = dE
	goto A
a1:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bj
	}
	hD = m.G20
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, dI, hE)
	a = m.M
	if hF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	dJ = Fn4666(m, bY)
	a = m.M
	if dJ == 0 {
		goto M
	}
	A = dJ
	goto ac
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dK + 1
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dL {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dL + 1
bl:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dO = b + 112
	aG = bZ
	av = b0
	dP = 2
	goto a3
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G13
	if dW == hI {
		goto bm
	}
	hJ = m.G11
	if dW != hJ {
		goto bn
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dX != 2 {
		aH = dX
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dZ {
		d0 = dY
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dZ + 1
	hK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = hK
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if d1 <= 1073741823 {
		d8 = bb
		b5 = b2
		d9 = d1
		goto an
	}
	aI = bb
	aJ = b2
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		h = aI
		g = aJ
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb == 0 {
		eh = aI
		ei = aJ
		ej = f
		goto ap
	}
	h = aI
	g = aJ
j:
	ek = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[69])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[71])))
	hW = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b8, hW)
	a = m.M
	if aL == 0 {
		goto bp
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		B = aL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = el + 1
	B = aL
aq:
	h0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[72])))
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if ep == 0 {
		goto bq
	}
	h2 = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, B, eo)
	a = m.M
	X = h2
br:
	if X != 0 {
		goto bs
	}
	aw = 0
	G = c
	H = 177
	I = B
	J = e
	K = h
	L = g
	N = aw
	O = aw
	P = aw
	Q = aw
	R = aw
	S = aw
	goto c
ap:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	h = eh
	g = ei
	goto j
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	hS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	W = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if W != 0 {
		goto bu
	}
	gd = 0
	goto Q
as:
	cH = 176
	cI = 0
	goto v
bn:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bt
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + 1
	aI = d8
	aJ = b5
	goto ao
bv:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = d6 + 1
bw:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= d7 {
		aI = bc
		aJ = b4
		goto ao
	}
	d8 = bc
	b5 = b4
	d9 = d7
	goto an
am:
	if aH < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hL = m.G1
	hM = m.G34
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+107006, b+64)
	a = m.M
	goto as
bm:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d2 == 2 {
		goto bv
	}
	aH = d2
	goto am
bx:
	b3 = 0
	d3 = 176
	if aH < b3 {
		cH = d3
		cI = b3
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	d4 = m.G1
	if aH == 1 {
		goto by
	}
	d5 = 29282
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + d5
	hP = m.G34
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, d4+55781, b+80)
	a = m.M
	cH = d3
	cI = b3
	goto v
by:
	d5 = 107542
	goto bz
bu:
	aK = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aK == 0 {
		gd = 1
		goto Q
	}
	ee = 0
	hT = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hU = Fn4934(m, hT, 2)
	a = m.M
	if !(ee <= hU) {
		b7 = 0
		e1 = c
		e2 = aK
		e3 = 176
		e4 = b7
		e5 = e
		e6 = ee
		e7 = b7
		e8 = b7
		e9 = W
		fa = n
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		h = W
		g = aK
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eg
	if eg != 0 {
		h = W
		g = aK
		goto j
	}
	eh = W
	ei = aK
	ej = n
	goto ap
bp:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto at
	}
	hX = m.G20
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, em, hY)
	a = m.M
	if hZ != 0 {
		goto bA
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
at:
	en = Fn4666(m, b8)
	a = m.M
	if en != 0 {
		B = en
		goto aq
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bq:
	h3 = m.Env.PyObject_GetAttr(m, B, eo)
	a = m.M
	X = h3
	goto br
bs:
	eq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	es = m.Env.PyObject_IsInstance(m, g, X)
	a = m.M
	if es == -1 {
		ce = c
		cf = X
		cg = 177
		ch = e
		ci = h
		cj = g
		ck = 0
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	if es != 0 {
		goto bB
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h5
	be = 178
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aM = Fn4655(m, h7, b+116, -2147483647, bd)
	a = m.M
	if aM == bd {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = bd
		goto a
	}
	ax = 0
	Fn4693(m, aM, ax, ax, ax)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	q = h
	r = c
	s = g
	t = be
	u = e
	v = ax
	goto a
bB:
	ex = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[69])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[75])))
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, h8, b9, h9)
	a = m.M
	if aN == 0 {
		goto bC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ey {
		C = aN
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey + 1
	C = aN
aw:
	id = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ie = m.G32
	if id == ie {
		goto bD
	}
	aO = C
	ay = 0
	eF = b + 116
	eG = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	eH = 0
	eI = Fn4655(m, aO, eF, eG, eH)
	a = m.M
	if ay == eH {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ax:
	if eI == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d = eI
	j = e
	k = h
	l = g
	goto Y
bC:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bF
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ez, ib)
	a = m.M
	if ic == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	eA = Fn4666(m, b9)
	a = m.M
	if eA == 0 {
		goto w
	}
	C = eA
	goto aw
bD:
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eB + 1
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eC + 1
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	aO = ca
	ay = cb
	eF = b + 112
	eG = 3
	goto bE
Z:
	eU = 0
	i = m.Env.PyList_New(m, eU)
	a = m.M
	if i != 0 {
		goto bI
	}
	cE = 185
	cF = eU
	goto x
aW:
	il = m.Env.PyObject_GetAttr(m, d, eP)
	a = m.M
	az = il
	goto aX
aY:
	im = *(*int32)(unsafe.Add(a, uint32(az)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+64))
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto aA
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	if in != 0 {
		goto Z
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[76])))
	cc = 0
	iq = m.G12
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	Fn4693(m, ir, ip, cc, cc)
	a = m.M
	cE = eR
	cF = cc
	goto x
bI:
	eV = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[69])))
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[71])))
	it = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, is, cd, it)
	a = m.M
	if aP == 0 {
		goto bJ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eW {
		D = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW + 1
	D = aP
aB:
	ix = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[77])))
	iy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if e0 == 0 {
		goto bK
	}
	iz = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	Y = iz
bL:
	if Y != 0 {
		goto aU
	}
	ce = d
	cf = D
	cg = 186
	ch = j
	ci = k
	cj = l
	ck = i
	goto z
bJ:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto bM
	}
	iu = m.G20
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, eX, iv)
	a = m.M
	if iw == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eY = Fn4666(m, cd)
	a = m.M
	if eY == 0 {
		goto y
	}
	D = eY
	goto aB
bK:
	iA = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	Y = iA
	goto bL
aV:
	fe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fe {
		goto aC
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ff
	if ff != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	if fd == 0 {
		goto e
	}
	iB = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[78])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if fh == 0 {
		goto bN
	}
	iD = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, d, fg)
	a = m.M
	p = iD
bO:
	if p == 0 {
		goto y
	}
	iF = m.G26
	if p == iF {
		goto aD
	}
	iG = m.G14
	if p == iG {
		goto aD
	}
	iH = m.G5
	if p != iH {
		goto bP
	}
aD:
	iI = m.G26
	fk = base.B2i32(p == iI)
bQ:
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	if fk == 0 {
		goto e
	}
	iJ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[78])))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fo == 0 {
		goto bR
	}
	iL = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, d, fn)
	a = m.M
	Z = iL
bS:
	if Z != 0 {
		goto bT
	}
	ao = d
	ap = 187
	aq = j
	ar = k
	as = l
	at = i
	goto b
e:
	fr = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[69])))
	cn = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[79])))
	iP = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cn, iP)
	a = m.M
	if aQ == 0 {
		goto bU
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fs {
		o = aQ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fs + 1
	o = aQ
aF:
	iT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[67])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if fw == 0 {
		goto bV
	}
	iV = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, d, fv)
	a = m.M
	E = iV
bW:
	co = 0
	if E != 0 {
		goto bX
	}
	bf = 0
	G = d
	H = 190
	I = o
	J = j
	K = k
	L = l
	N = i
	O = bf
	P = bf
	Q = co
	R = bf
	S = bf
	goto c
bN:
	iE = m.Env.PyObject_GetAttr(m, d, fg)
	a = m.M
	p = iE
	goto bO
bP:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fi <= fj {
		fk = fj
		goto bQ
	}
	gi = p
	gj = d
	gk = 186
	gl = j
	gm = k
	gn = l
	gp = i
	gq = fi
	goto P
bR:
	iM = m.Env.PyObject_GetAttr(m, d, fn)
	a = m.M
	Z = iM
	goto bS
bT:
	iN = m.Env.PyList_Extend(m, i, Z)
	a = m.M
	if iN == -1 {
		ga = Z
		gb = 187
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto e
bU:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bY
	}
	iQ = m.G20
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ft, iR)
	a = m.M
	if iS == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	fu = Fn4666(m, cn)
	a = m.M
	if fu == 0 {
		goto T
	}
	o = fu
	goto aF
bV:
	iW = m.Env.PyObject_GetAttr(m, d, fv)
	a = m.M
	E = iW
	goto bW
bX:
	iX = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[80])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if fy == 0 {
		goto bZ
	}
	iZ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, fx)
	a = m.M
	F = iZ
b0:
	if F != 0 {
		goto b1
	}
	fB = 191
	fC = 0
b2:
	fD = 0
	G = d
	H = fB
	I = o
	J = j
	K = k
	L = l
	N = i
	O = fC
	P = fD
	Q = co
	R = fD
	S = E
	goto c
bZ:
	i0 = m.Env.PyObject_GetAttr(m, d, fx)
	a = m.M
	F = i0
	goto b0
b3:
	i5 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[81])))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fF == 0 {
		goto b4
	}
	i7 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, d, fE)
	a = m.M
	aa = i7
b5:
	if aa != 0 {
		goto b6
	}
	G = d
	H = 193
	I = o
	J = j
	K = k
	L = l
	N = i
	O = F
	P = U
	Q = co
	R = 0
	S = E
	goto c
b1:
	i1 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[82])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fA == 0 {
		goto b7
	}
	i3 = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, d, fz)
	a = m.M
	U = i3
b8:
	if U != 0 {
		goto b3
	}
	fB = 192
	fC = F
	goto b2
b7:
	i4 = m.Env.PyObject_GetAttr(m, d, fz)
	a = m.M
	U = i4
	goto b8
b4:
	i8 = m.Env.PyObject_GetAttr(m, d, fE)
	a = m.M
	aa = i8
	goto b5
b6:
	i9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ja = m.G32
	if i9 == ja {
		goto b9
	}
	ab = 0
	fK = b + 112 | 4
	aA = o
	fL = -2147483648
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	jb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[83])))
	if ac != 0 {
		goto cb
	}
	f2 = ab
	f3 = aA
	f4 = F
	f5 = U
	f6 = aa
	f7 = E
cc:
	cr = d
	cs = f2
	ct = 188
	cu = f3
	cv = j
	cw = k
	cx = l
	cy = i
	cz = f4
	cA = f5
	cB = f6
	cC = f7
	goto V
b9:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fG + 1
cd:
	fH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fH + 1
ce:
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fI {
		goto aG
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	if fJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	ab = cq
	fK = b + 112
	aA = cp
	fL = 1
	goto ca
cb:
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fM + 1
cf:
	fN = m.Env.PyObject_Vectorcall(m, aA, fK, fL, ac)
	a = m.M
	if ab == 0 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fO {
		goto E
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fP
	if fP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fQ {
		goto aH
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fR
	if fR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	fS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fU {
		goto aJ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fV
	if fV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fY {
		goto aL
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fZ
	if fZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f0 {
		goto aM
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f1
	if f1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if fN != 0 {
		goto aT
	}
	aB = 0
	f2 = aB
	f3 = aB
	f4 = aB
	f5 = aB
	f6 = aB
	f7 = aB
	goto cc
aR:
	gh = 107542
	goto aS
}
func Fn7278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, eP, b, c, eQ, eR, a2, bP, eS, eT, eU, eV, bQ, a3, eW, bR int32
	var eX, eY, k, bS, bT, bU, eZ, e0, a4, bV, a5, bW, bX, bY, a6, a7 int32
	var bZ, e1, a8, e2, aa, b0, b1, e3, e4, e5, b2, a9, b3, C, e6, e7 int32
	var aB, aC, b4, b5, b6, b7, b8, ab, P, b9, e8, i, ca, cb, aD, cc int32
	var cd, ce, D, cf, e9, fa, cg, ch, aE, ci, fb, cj, aF, ck, cl, ac int32
	var fc, fd, fe, ff, ba, cm, cn, fg, fh, fi, ad, co, ae, cp, bb, bc int32
	var cq, cr, l, cs, ct, bd, fj, be, Q, af, cu, cv, cw, cx, fk, cy int32
	var cz, fl, fm, fn, cA, fo, fp, cB, cC, aG, aH, cD, ag, fq, fr, fs int32
	var ft, cE, cF, cG, L, cH, aI, fu, fv, p, cI, cJ, cK, bf, fw, ah int32
	var fx, fy, bg, fz, fA, fB, w, fC, fD, fE, fF, fG, bh, cL, cM, cN int32
	var fH, ai, cO, cP, cQ, fI, cR, bi, fJ, cS, fK, fL, q, cT, fM, fN int32
	var fO, fP, cU, cV, cW, fQ, bj, N, fR, cX, bk, cY, bl, cZ, fS, bm int32
	var bn, bo, c0, fT, bp, fU, aj, c1, c2, fV, fW, fX, c3, x, fY, fZ int32
	var bq, br, c4, c5, c6, c7, ak, R, c8, c9, f0, f1, da, db, dc, dd int32
	var E, f2, f3, de, df, f4, bs, f5, bt, dg, dh, di, aJ, dj, dk, f6 int32
	var bu, f7, h, dl, f8, f9, dm, dn, al, do, ga, bv, am, dp, gb, dq int32
	var bw, dr, ds, an, gc, gd, ge, gf, dt, bx, du, dv, dw, gg, gh, gi int32
	var ao, dx, ap, dy, by, dz, dA, dB, bz, dC, bA, bB, bC, dD, dE, aK int32
	var j, dF, dG, dH, gj, aL, aq, gk, ar, gl, gm, as, gn, gp, dI, dJ int32
	var y, aM, aN, dK, gq, gr, gs, gt, dL, dM, dN, aO, dO, bD, gu, gv int32
	var S, aP, T, dP, dQ, gw, gx, z, dR, gy, gz, aQ, bE, dS, dT, dU int32
	var dV, dW, at, aR, dX, gA, gB, gC, F, dY, bF, dZ, d0, d1, d2, d3 int32
	var d4, bG, bH, d5, d6, d7, gD, gE, gF, gG, gH, d8, bI, bJ, A, U int32
	var V, d9, W, ea, G, au, eb, gI, gJ, H, gK, ec, gL, ed, gM, gN int32
	var B, ee, ef, gO, gP, gQ, gR, gS, gT, gU, eg, eh, aS, ei, ej, ek int32
	var bK, el, aT, em, bL, gV, gW, av, en, gX, eo, ep, aw, eq, bM, er int32
	var es, I, gY, gZ, g0, g1, g2, g3, ax, aU, aV, et, eu, ev, aW, ew int32
	var aX, g4, g5, X, aY, Y, ex, ey, Z, O, ez, eA, eB, bN, eC, n int32
	var o, d, e, f, g, aZ, eD, eE, r, s, t, u, a0, eF, eG, ay int32
	var J, az, K, a1, eH, eI, eJ, eK, eL, eM, bO, g6, eN, aA, eO int32
	_, _, _, _, _, _ = ff, fi, fn, gf, gi, gH
	v = 0
	eP = m.G0
	b = eP - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if eQ != 0 {
		eO = v
		goto ag
	}
	eR = m.G5
	if l2 == eR {
		goto ah
	}
	a2 = 0
	bP = 204
	if l2 == a2 {
		n = a2
		o = bP
		goto b
	}
	eS = m.G1
	eT = m.G16
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+68508)
	a = m.M
	n = a2
	o = bP
b:
	d = l1
	e = n
	f = o
	g = 0
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ == 0 {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	r = d
	s = e
	t = f
	u = g
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 == 0 {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eF {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eG
	if eG != 0 {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ay = r
	J = s
	az = t
	K = u
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a1 == 0 {
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto i
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
i:
	if K == 0 {
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eJ {
		goto j
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eK
	if eK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eL {
		goto k
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eM
	if eM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bO = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if g6 == bO {
		aA = bO
		goto f
	}
	eN = m.G1
	Fn7273(m)
	a = m.M
	Fn7155(m, eN+95030, az, eN+2472)
	a = m.M
	aA = bO
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7167(m, l0)
	a = m.M
	eO = aA
ag:
	m.G0 = b + 144
	return eO
ah:
	eV = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[84])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bR == 0 {
		goto ai
	}
	eX = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, a3, bQ)
	a = m.M
	k = eX
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	bS = 207
	if k == 0 {
		bN = bS
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bT + 1
ak:
	bU = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	a4 = m.Env.PyObject_VectorcallMethod(m, e0, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if bV < 1073741824 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
m:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	if a4 == a6 {
		n = a6
		o = bS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	bZ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[87])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[88])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a8, e2)
	a = m.M
	if aa == a7 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b0 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	C = aa
ao:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e7 = m.G32
	if e6 == e7 {
		goto ap
	}
	b8 = b + 100
	ab = C
	P = 0
	b9 = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e8
	i = Fn7159(m, ab, b8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if P == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto v
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	D = 208
	if i == ce {
		n = aD
		o = D
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e9 = m.G13
	if cf == e9 {
		goto ar
	}
	fa = m.G11
	if cf != fa {
		goto as
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cg != 2 {
		ac = cg
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ci {
		cj = ch
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci + 1
	fb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cj = fb
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ck {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ck + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	bb = aE
	bc = aF
x:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aG = bb
	aH = bc
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fq = m.G26
	if ag == fq {
		goto z
	}
	fr = m.G14
	if ag == fr {
		goto z
	}
	fs = m.G5
	if ag != fs {
		goto av
	}
z:
	ft = m.G26
	cG = base.B2i32(ag == ft)
aw:
	if cG == 0 {
		goto ax
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cH {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cH + 1
ay:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	p = m.Env.PyObject_VectorcallMethod(m, fv, b+96, int32(-2147483647), aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	bf = 209
	if p == cK {
		n = aI
		o = bf
		goto b
	}
	fw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[90])))
	fx = m.G5
	if ah != fx {
		goto az
	}
	fy = m.G5
	if p != fy {
		goto g
	}
	ai = 0
h:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto B
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	if ai == cQ {
		goto aA
	}
ax:
	fI = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[91])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cS == 0 {
		goto aB
	}
	fK = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bi, cR)
	a = m.M
	q = fK
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	if q != 0 {
		goto aD
	}
	cT = 0
	r = l1
	s = cT
	t = 210
	u = cT
	goto c
ai:
	eY = m.Env.PyObject_GetAttr(m, a3, bQ)
	a = m.M
	k = eY
	goto aj
l:
	eC = 0
	d = l1
	e = eC
	f = bN
	g = eC
	goto a
al:
	a5 = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bX = a5
aF:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto m
aE:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW
	goto aF
am:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto C
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b1, e4)
	a = m.M
	if e5 != 0 {
		goto aG
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = b2
aH:
	d = l1
	e = b3
	f = 208
	g = 0
	goto a
C:
	a9 = Fn7158(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if a9 != 0 {
		C = a9
		goto ao
	}
	b3 = 0
	goto aH
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b4 + 1
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto D
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	b8 = b + 96
	ab = aC
	P = aB
	b9 = 2
	goto aq
as:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l == 0 {
		n = aD
		o = D
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	fj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	be = *(*int32)(unsafe.Add(a, uint32(fj)+112))
	Q = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q == bd {
		cu = bd
		goto aK
	}
	af = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	if af != 0 {
		goto aL
	}
	cu = 1
aK:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto F
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	cx = 0
	fk = Fn7272(m)
	a = m.M
	if fk != 0 {
		n = cx
		o = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	cy = m.G1
	if Q != 0 {
		goto aM
	}
	cz = 29282
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy + cz
	fl = m.G34
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, cy+55781, b+80)
	a = m.M
	d = l1
	e = cx
	f = D
	g = 0
	goto a
aO:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = co + 1
aP:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		bb = ad
		bc = ae
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp + 1
	bb = ad
	bc = ae
	goto x
w:
	if ac < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fc = m.G1
	fd = m.G34
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, fc+107006, b+48)
	a = m.M
	d = l1
	e = aD
	f = D
	g = 0
	goto a
ar:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cl == 2 {
		goto aO
	}
	ac = cl
	goto w
aQ:
	ba = 0
	if ac < ba {
		n = ba
		o = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	cm = m.G1
	if ac == 1 {
		goto aR
	}
	cn = 29282
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + cn
	fg = m.G34
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, cm+55781, b+64)
	a = m.M
	d = l1
	e = ba
	f = D
	g = 0
	goto a
aR:
	cn = 107542
	goto aS
aL:
	cA = 0
	fo = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	fp = Fn7271(m, fo, 2)
	a = m.M
	if fp < cA {
		d = l1
		e = cA
		f = D
		g = l
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		aG = Q
		aH = af
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		aG = Q
		aH = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aG = Q
	aH = af
	goto o
aM:
	cz = 107542
	goto aN
av:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if cE <= cF {
		cG = cF
		goto aw
	}
	d = l1
	e = cE
	f = 209
	g = 0
	goto a
aT:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < eA {
		aA = ez
		goto f
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	aA = eB
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	r = l1
	s = 0
	t = Z
	u = O
	goto c
G:
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto H
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if et == 0 {
		goto aT
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ew {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ew + 1
aU:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[92])))
	X = m.Env.PyObject_VectorcallMethod(m, g5, b+96, int32(-2147483647), aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	Fn7137(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = 211
	if X != 0 {
		goto aV
	}
	r = l1
	s = aX
	t = aY
	u = 0
	goto c
aA:
	cW = b + 100
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bj = fQ
aW:
	N = *(*int32)(unsafe.Add(a, uint32(bj)))
	if N == 0 {
		goto aX
	}
	fR = m.G5
	if N != fR {
		goto aY
	}
aX:
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cX != 0 {
		bj = cX
		goto aW
	}
	bk = 0
	bm = bk
	bn = bk
	bo = bk
aZ:
	c0 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[87])))
	bp = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[93])))
	fU = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bp, fU)
	a = m.M
	if aj == 0 {
		goto a0
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		x = aj
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1 + 1
	x = aj
I:
	fY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fZ = m.G32
	if fY == fZ {
		goto a1
	}
	ak = x
	R = 0
	c8 = cW
	c9 = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f0
	f1 = Fn7159(m, ak, c8, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f1
	if R == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto J
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E != 0 {
		goto a3
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bI = f3
	bJ = f2
K:
	Fn7137(m, bI)
	a = m.M
	A = 0
	Fn7137(m, A)
	a = m.M
	Fn7137(m, A)
	a = m.M
	Fn7137(m, bJ)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if U == A {
		G = A
		au = A
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	d9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d9 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d9 + 1
a4:
	W = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	if W != 0 {
		goto a5
	}
	G = V
	au = 0
q:
	eb = 216
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[94])))
	H = Fn7149(m, gJ)
	a = m.M
	if H == 0 {
		ax = l1
		aU = A
		aV = eb
		goto r
	}
	gK = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[95])))
	gL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if ed == 0 {
		goto a6
	}
	gM = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, H, ec)
	a = m.M
	B = gM
a7:
	if B != 0 {
		goto a8
	}
	ax = l1
	aU = H
	aV = eb
r:
	Fn7280(m, ax, bn, bm, bo)
	a = m.M
	d = ax
	e = aU
	f = aV
	g = 0
	goto a
a9:
	fH = m.Env.PyUnicode_Equal(m, p, ah)
	a = m.M
	ai = base.B2i32(fH == 0)
	goto h
g:
	w = m.Env.PyObject_RichCompare(m, p, ah, int32(3))
	a = m.M
	if w == 0 {
		n = aI
		o = bf
		goto b
	}
	fC = m.G26
	if w == fC {
		goto L
	}
	fD = m.G14
	if w == fD {
		goto L
	}
	fE = m.G5
	if w != fE {
		goto ba
	}
L:
	fF = m.G26
	bh = base.B2i32(w == fF)
bb:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto M
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	cN = 0
	if bh < cN {
		n = cN
		o = bf
		goto b
	}
	ai = bh
	goto h
az:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fz = m.G25
	if bg == fz {
		goto g
	}
	fA = m.G27
	if bg != fA {
		goto bc
	}
	if p != ah {
		goto g
	}
	ai = 0
	goto h
bc:
	fB = m.G33
	if bg != fB {
		goto g
	}
	if p != ah {
		goto a9
	}
	ai = 0
	goto h
ba:
	fG = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bh = fG
	goto bb
aB:
	fL = m.Env.PyObject_GetAttr(m, bi, cR)
	a = m.M
	q = fL
	goto aC
aD:
	fM = m.G26
	if q == fM {
		goto N
	}
	fN = m.G14
	if q == fN {
		goto N
	}
	fO = m.G5
	if q != fO {
		goto bd
	}
N:
	fP = m.G26
	et = base.B2i32(q == fP)
	goto G
bd:
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cU <= cV {
		et = cV
		goto G
	}
	d = l1
	e = cU
	f = 210
	g = 0
	goto a
aY:
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cY + 1
be:
	bl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cZ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cZ + 1
bf:
	fS = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	bm = N
	bn = bl
	bo = fS
	goto aZ
O:
	d8 = 0
	bI = d8
	bJ = d8
	goto K
a0:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bg
	}
	fV = m.G20
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, c2, fW)
	a = m.M
	if fX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	c3 = Fn7158(m, bp)
	a = m.M
	if c3 == 0 {
		goto O
	}
	x = c3
	goto I
a1:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	br = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
bh:
	c5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c5 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c5 + 1
bi:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto P
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	ak = bq
	R = br
	c8 = b + 96
	c9 = 2
	goto a2
a3:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = de + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	df = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f4
	bs = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[97])))
	bt = m.Env.PyObject_VectorcallMethod(m, f5, b+96, int32(-2147483646), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	Fn7137(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	di = 0
	if bt == di {
		bI = di
		bJ = bs
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	Fn7137(m, bn)
	a = m.M
	Fn7137(m, bm)
	a = m.M
	Fn7137(m, bo)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	dk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f6
	bu = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[99])))
	h = m.Env.PyObject_VectorcallMethod(m, f7, b+96, int32(-2147483646), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	Fn7137(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	if h == 0 {
		ay = l1
		J = bu
		az = 218
		K = 0
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = m.G13
	if dl == f8 {
		goto bl
	}
	f9 = m.G11
	if dl != f9 {
		goto bm
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dm != 3 {
		an = dm
		goto R
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		bv = dn
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = do + 1
	ga = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = ga
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dp {
		dq = bv
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dp + 1
	gb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dq = gb
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	bw = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dr <= 1073741823 {
		dA = am
		dB = dr
		bz = bw
		dC = al
		goto S
	}
	bA = am
	bB = bw
	bC = al
T:
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dD {
		goto U
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dE
	if dE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	y = bA
	aM = bB
	aN = bC
s:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	gq = m.G26
	if y == gq {
		goto V
	}
	gr = m.G14
	if y == gr {
		goto V
	}
	gs = m.G5
	if y != gs {
		goto bp
	}
V:
	gt = m.G26
	dN = base.B2i32(y == gt)
bq:
	if dN != 0 {
		goto br
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dO {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dO + 1
bs:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[92])))
	S = m.Env.PyObject_VectorcallMethod(m, gv, b+96, int32(-2147483647), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	Fn7137(m, aO)
	a = m.M
	aP = 220
	if S != 0 {
		goto bt
	}
	r = l1
	s = 0
	t = aP
	u = bD
	goto c
t:
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		goto W
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	d7 = 0
	gD = Fn7272(m)
	a = m.M
	if gD != 0 {
		n = d7
		o = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	gE = m.G1
	gF = m.G34
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, gE+55781, b+32)
	a = m.M
	d = l1
	e = d7
	f = aK
	g = 0
	goto a
bm:
	aK = 218
	j = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if j == 0 {
		bN = aK
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto X
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dH
	gj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	aq = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	gk = m.G1
	if aq != 0 {
		goto bu
	}
	bG = dH
	bH = gk + 29282
	goto t
S:
	*(*int32)(unsafe.Add(a, uint32(bz))) = dB + 1
	bA = dA
	bB = bz
	bC = dC
	goto T
bv:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	dx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dx {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx + 1
bw:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy + 1
bx:
	by = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741824 <= dz {
		bA = ap
		bB = by
		bC = ao
		goto T
	}
	dA = ap
	dB = dz
	bz = by
	dC = ao
	goto S
R:
	if an < 4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gc = m.G1
	gd = m.G34
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+107006, b)
	a = m.M
	dt = 0
	d = l1
	e = dt
	f = 218
	g = dt
	goto a
bl:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ds == 3 {
		goto bv
	}
	an = ds
	goto R
by:
	bx = 0
	du = 218
	if an < bx {
		n = bx
		o = du
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	dv = m.G1
	if an == 1 {
		goto bz
	}
	dw = 29282
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv + dw
	gg = m.G34
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, dv+55781, b+16)
	a = m.M
	d = l1
	e = bx
	f = du
	g = 0
	goto a
bz:
	dw = 107542
	goto bA
bu:
	ar = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	gl = m.G1
	if ar == 0 {
		bG = 1
		bH = gl + 107542
		goto t
	}
	gm = m.G1
	as = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if as == 0 {
		bG = 2
		bH = gm + 29282
		goto t
	}
	gn = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gp = Fn7271(m, gn, 3)
	a = m.M
	if gp < 0 {
		d = l1
		e = j
		f = aK
		g = as
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		y = ar
		aM = as
		aN = aq
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		y = ar
		aM = as
		aN = aq
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = ar
	aM = as
	aN = aq
	goto s
bp:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bq
	}
	d = l1
	e = dL
	f = 219
	g = 0
	goto a
br:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[100])))
	z = Fn7149(m, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	dR = 221
	if z == 0 {
		bN = dR
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gz = m.G32
	if gy == gz {
		goto bB
	}
	dW = -2147483648
	at = z
	aR = 0
	dX = cW
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	gA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	if F == 0 {
		d4 = aR
		goto bD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dY + 1
bE:
	bF = m.Env.PyObject_Vectorcall(m, at, dX, dW, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	Fn7137(m, aR)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto Y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bF != 0 {
		aA = bF
		goto f
	}
	d4 = d1
bD:
	d = l1
	e = 0
	f = dR
	g = d4
	goto a
bt:
	T = 0
	Fn7187(m, S, T, T, T)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dP {
		Z = aP
		O = T
		goto d
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	if dQ != 0 {
		Z = aP
		O = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	Z = aP
	O = T
	goto d
bB:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
bF:
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dU {
		goto aa
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dV
	if dV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	dW = 1
	at = aQ
	aR = bE
	dX = b + 96
	goto bC
a5:
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		G = V
		au = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ea + 1
	G = V
	au = W
	goto q
a6:
	gN = m.Env.PyObject_GetAttr(m, H, ec)
	a = m.M
	B = gN
	goto a7
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto ab
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	gO = m.G34
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn7188(m, G, gP)
	a = m.M
	if gQ != 0 {
		goto ac
	}
	gR = m.G50
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = Fn7188(m, G, gS)
	a = m.M
	if gT != 0 {
		goto ac
	}
	gU = Fn7188(m, G, B)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eg {
		goto ad
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eh
	if eh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	Fn7183(m, l1, G, U, au)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	if gU == 0 {
		ax = l1
		aU = aS
		aV = 215
		goto r
	}
bH:
	ek = m.G1
	Fn7155(m, ek+94920, 215, ek+2472)
	a = m.M
	Fn7274(m, l1, b+132, b+136, b+140)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	el = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < el {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = el + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bK
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < em {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = em + 1
bJ:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[92])))
	av = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483647), bL)
	a = m.M
	Fn7137(m, aT)
	a = m.M
	if av == bL {
		goto u
	}
	en = 0
	gX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn7187(m, av, en, en, gX)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eq
	Fn7137(m, eq)
	a = m.M
	Fn7279(m, aw, b+116, b+112, b+108)
	a = m.M
	Fn7274(m, aw, b+128, b+124, b+120)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto ae
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = es
	if es != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ae:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	gY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn7280(m, aw, gY, gZ, g0)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7183(m, aw, g1, g2, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	ax = aw
	aU = I
	aV = 217
	goto r
ac:
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto af
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	Fn7183(m, l1, G, U, au)
	a = m.M
	goto bH
aV:
	Y = 0
	Fn7187(m, X, Y, Y, Y)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		Z = aY
		O = Y
		goto d
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		Z = aY
		O = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	Z = aY
	O = Y
	goto d
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fv, b, bM, fw, bh, bN, fx, fy, g, aN, bO, aO, bP, fz, bQ, bR int32
	var at, fA, bi, fB, fC, fD, fE, bj, fF, bS, bT, bU, bV, bW, aP, fG int32
	var fH, fI, e, bX, bY, fJ, fK, bZ, fL, fM, fN, o, aQ, aR, fO, au int32
	var fP, fQ, bk, fR, fS, fT, b0, F, bl, fU, fV, fW, fX, fY, bm, b1 int32
	var b2, b3, b4, fZ, av, b5, b6, b7, f0, bn, f1, aw, b8, b9, f2, f3 int32
	var f4, ca, G, f5, f6, bo, bp, cb, cc, cd, ce, ax, cf, ai, cg, f7 int32
	var s, ch, ci, cj, ck, f8, f9, ga, gb, cl, cm, R, cn, co, cp, cq int32
	var cr, cs, ct, cu, gc, gd, bq, c, cv, cw, cx, ge, br, gf, ay, cy int32
	var cz, gg, gh, gi, cA, S, cB, cC, cD, cE, cF, gj, cG, gk, cH, gl int32
	var gm, d, aS, cI, aT, cJ, gn, cK, cL, aj, gp, gq, cM, cN, cO, cP int32
	var K, cQ, cR, gr, az, gs, gt, gu, gv, gw, t, cS, cT, gx, gy, bs int32
	var cU, gz, gA, gB, gC, cV, aA, aU, cW, cX, cY, bt, gD, gE, p, cZ int32
	var c0, c1, gF, gG, gH, gI, aV, c2, c3, c4, c5, gJ, gK, aB, c6, aW int32
	var c7, gL, c8, gM, gN, gO, c9, aX, da, db, gP, dc, gQ, dd, gR, gS int32
	var ak, de, df, gT, aC, bu, dg, bv, gU, dh, bw, aD, bx, di, dj, by int32
	var bz, dk, dl, bA, dm, gV, al, dn, gW, do, gX, dp, gY, gZ, q, dq int32
	var g0, g1, g2, g3, dr, ds, aE, bB, dt, du, dv, dw, dx, T, g4, dy int32
	var g5, dz, g6, g7, U, dA, dB, g8, g9, ha, aF, dC, dD, dE, dF, dG int32
	var n, hb, dH, hc, dI, hd, he, f, dJ, dK, hf, hg, dL, hh, hi, hj int32
	var V, aY, dM, hk, hl, dN, dO, dP, dQ, dR, dS, dT, dU, dV, bC, dW int32
	var dX, bD, dY, dZ, d0, d1, hm, r, hn, ho, L, hp, hq, bE, bF, d2 int32
	var d3, d4, d5, aG, d6, d7, bG, H, d8, d9, bH, ea, bI, hr, hs, N int32
	var ht, eb, hu, ec, hv, hw, I, ed, ee, ef, eg, hx, hy, eh, hz, hA int32
	var hB, W, ei, ej, hC, hD, ek, el, em, en, bJ, eo, ep, bK, eq, er int32
	var es, et, hE, X, hF, eu, hG, Y, ev, hH, hI, aZ, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, am, eK, eL, eM, eN, eO int32
	var eP, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, bL, eQ, eR, O, P int32
	var eS, eT, eU, aH, aI, aJ, aK, aL, an, u, v, w, x, y, z, A int32
	var B, C, D, E, eV, eW, ba, bb, Z, bc, bd, aa, ab, ac, ad, ae int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, af, ag, ah, e9 int32
	var h, i, j, k, l, fa, ao, ap, aq, ar, as, fb, fc, fd, fe, ff int32
	var fg, J, Q, fh, fi, be, fj, fk, bf, fl, fm, fn, fo, hJ, hK, hL int32
	var hM, hN, fp, fq, bg, fr, fs, ft, aM int32
	var hO, fu int64
	_, _, _, _, _, _ = fA, fE, fI, gp, gE, hN
	fv = m.G0
	b = fv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bM = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fw
	hO = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	if l3 == 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto e
	}
	if bh == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	bN = 0
	fx = m.G1
	fy = Fn7962(m, l3, l1+l2<<2, b+64, b+56, bN, bh, fx+48015)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fy < bN {
		goto at
	}
	if g != 0 {
		goto au
	}
	fn = b + 64
av:
	fo = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fo + 48015
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	hL = m.G16
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, fo+97034, b+48)
	a = m.M
at:
	if g == 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	ft = m.G1
	Fn7830(m, ft+47991, 100, ft+2662)
	a = m.M
	aM = 0
j:
	m.G0 = b + 96
	return aM
f:
	fh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fh {
		goto E
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fi
	if fi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto p
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf == 0 {
		aM = J
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		aM = J
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		aM = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aM = J
	goto j
q:
	if ao == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if as == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fd {
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fe
	if fe != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	if ar == 0 {
		J = ap
		Q = aq
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ff {
		J = ap
		Q = aq
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fg
	if fg != 0 {
		J = ap
		Q = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	J = ap
	Q = aq
	goto f
a:
	fa = m.G1
	Fn7830(m, fa+47991, k, fa+2662)
	a = m.M
	ao = h
	ap = 0
	aq = i
	ar = j
	as = l
	goto q
c:
	e9 = 0
	h = e9
	i = af
	j = ag
	k = ah
	l = e9
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	bX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bX + 1
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fJ = m.G9
	fK = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[104])))
	if bY == fJ {
		goto ax
	}
	fL = m.G10
	if bY != fL {
		goto ay
	}
ax:
	fM = Fn7973(m, g, bZ)
	a = m.M
	o = fM
az:
	aQ = 0
	aR = 101
	if o == aQ {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	fO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[105])))
	fP = m.G5
	if au != fP {
		goto aA
	}
	fQ = m.G5
	if o != fQ {
		goto k
	}
	av = 1
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if av == 0 {
		goto H
	}
	b7 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[106])))
	bn = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[107])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bn, f1)
	a = m.M
	if aw == 0 {
		goto aB
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b8 {
		G = aw
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b8 + 1
	G = aw
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f6 = m.G32
	if f5 == f6 {
		goto aC
	}
	ax = G
	cf = b + 68
	ai = 0
	cg = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	s = Fn7829(m, ax, cf, cg)
	a = m.M
	if ai == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	if s != 0 {
		goto aE
	}
	af = e
	ag = 0
	ah = aR
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 48015
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 29282
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aP+106922, b+16)
	a = m.M
	goto e
K:
	bj = 0
	fF = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	bS = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, aO, bj)
	a = m.M
	if bS != 0 {
		e = bS
		goto F
	}
	bT = 100
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		af = bU
		ag = bj
		ah = bT
		goto c
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	af = bW
	ag = bj
	ah = bT
	goto c
C:
	if l2 != 0 {
		goto D
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 48015
	fB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, bi+97034, b)
	a = m.M
	goto e
au:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		fn = b + 64 | 4
		goto av
	}
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[109])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[110])))
	if bP < 1 {
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if fz != 12 {
		goto K
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110]))) = bR
	at = *(*int32)(unsafe.Add(a, uint32(bQ+977364+bR<<2)+1768))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
	fA = m.Env.PyObject_Init(m, at, aO)
	a = m.M
	m.Env.PyObject_GC_Track(m, at)
	a = m.M
	e = at
	goto F
ay:
	fN = m.Env.PyObject_GetItem(m, g, bZ)
	a = m.M
	o = fN
	goto az
L:
	h = c
	i = e
	j = bq
	k = 104
	l = 0
	goto a
m:
	if aa == 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eX {
		goto u
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eY
	if eY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eZ {
		goto v
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e0
	if e0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e1 {
		goto w
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e2
	if e2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e3 {
		goto x
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e4
	if e4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ad == 0 {
		goto y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e7 {
		goto z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e8
	if e8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	h = ba
	i = e
	j = bb
	k = bd
	l = bc
	goto a
b:
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		ba = u
		bb = w
		Z = x
		bc = y
		bd = z
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eW
	if eW != 0 {
		ba = u
		bb = w
		Z = x
		bc = y
		bd = z
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ba = u
	bb = w
	Z = x
	bc = y
	bd = z
	aa = A
	ab = B
	ac = C
	ad = D
	ae = E
	goto m
g:
	an = 0
	u = aH
	v = aI
	w = aJ
	x = an
	y = aK
	z = aL
	A = an
	B = an
	C = an
	D = an
	E = an
	goto b
aF:
	fZ = m.Env.PyUnicode_Equal(m, o, au)
	a = m.M
	av = base.B2i32(fZ != 0)
	goto l
k:
	b0 = 101
	F = m.Env.PyObject_RichCompare(m, o, au, int32(2))
	a = m.M
	if F != 0 {
		goto aG
	}
	bl = 0
	aH = bl
	aI = o
	aJ = bl
	aK = bl
	aL = b0
	goto g
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fR = m.G25
	if bk == fR {
		goto k
	}
	fS = m.G27
	if bk != fS {
		goto aH
	}
	if o != au {
		goto k
	}
	av = 1
	goto l
aH:
	fT = m.G33
	if bk != fT {
		goto k
	}
	if o != au {
		goto aF
	}
	av = 1
	goto l
aG:
	fU = m.G26
	if F == fU {
		goto M
	}
	fV = m.G14
	if F == fV {
		goto M
	}
	fW = m.G5
	if F != fW {
		goto aI
	}
M:
	fX = m.G26
	bm = base.B2i32(F == fX)
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	b3 = 0
	if b3 <= bm {
		av = bm
		goto l
	}
	b4 = 0
	aH = b3
	aI = o
	aJ = b4
	aK = b4
	aL = b0
	goto g
aI:
	fY = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bm = fY
	goto aJ
d:
	eS = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		ao = c
		ap = eS
		aq = e
		ar = O
		as = P
		goto q
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = eT + 1
	ao = c
	ap = eU
	aq = e
	ar = O
	as = P
	goto q
aK:
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eQ {
		O = n
		P = d
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eR
	if eR != 0 {
		O = n
		P = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	O = n
	P = d
	goto d
A:
	bL = 0
	if a1 == bL {
		ba = a0
		bb = a2
		Z = a3
		bc = a4
		bd = a5
		aa = a6
		ab = a7
		ac = a8
		ad = a9
		ae = bL
		goto m
	}
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = bL
	goto b
H:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
aL:
	cu = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bq = 0
	c = m.Env.PyObject_VectorcallMethod(m, gd, b+64, int32(-2147483646), bq)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if c != 0 {
		goto aM
	}
	af = e
	ag = bq
	ah = 103
	goto c
aB:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto aN
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, b9, f3)
	a = m.M
	if f4 == 0 {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	ca = Fn7833(m, bn)
	a = m.M
	if ca == 0 {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	G = ca
	goto I
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cc + 1
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	ax = bo
	cf = b + 64
	ai = bp
	cg = 2
	goto aD
aE:
	f8 = m.G26
	if s == f8 {
		goto Q
	}
	f9 = m.G14
	if s == f9 {
		goto Q
	}
	ga = m.G5
	if s != ga {
		goto aQ
	}
Q:
	gb = m.G26
	cn = base.B2i32(s == gb)
aR:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if cn == 0 {
		goto H
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		J = cq
		Q = e
		goto f
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	J = cs
	Q = e
	goto f
aQ:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aR
	}
	R = 0
	a0 = R
	a1 = s
	a2 = R
	a3 = R
	a4 = R
	a5 = 101
	a6 = cl
	a7 = R
	a8 = R
	a9 = R
	goto A
aM:
	cx = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[106])))
	br = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[113])))
	gf = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, ge, br, gf)
	a = m.M
	if ay == 0 {
		goto aS
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cy {
		S = ay
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cy + 1
	S = ay
S:
	cB = m.Env.PyObject_IsInstance(m, c, S)
	a = m.M
	if cB != -1 {
		goto aT
	}
	cC = 0
	aH = c
	aI = S
	aJ = cC
	aK = cC
	aL = 104
	goto g
aS:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto aU
	}
	gg = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cz, gh)
	a = m.M
	if gi == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cA = Fn7833(m, br)
	a = m.M
	if cA == 0 {
		goto L
	}
	S = cA
	goto S
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	if cB == 0 {
		cF = 0
		O = cF
		P = cF
		goto d
	}
	gj = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[114])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cH == 0 {
		goto aV
	}
	gl = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	d = gl
aW:
	aS = 0
	if d != 0 {
		goto aX
	}
	h = c
	i = e
	j = aS
	k = 105
	l = 0
	goto a
aV:
	gm = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	d = gm
	goto aW
aX:
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[115])))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[116])))
	if cJ < 1 {
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if gn != 20 {
		goto U
	}
	cK = m.G1
	cL = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[116]))) = cL
	aj = *(*int32)(unsafe.Add(a, uint32(cK+977364+cL<<2)+1804))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 0
	fu = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = fu
	*(*int64)(unsafe.Add(a, uint32(aj))) = fu
	gp = m.Env.PyObject_Init(m, aj, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	K = aj
aY:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = e
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
a0:
	gr = m.G2
	az = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[117])))
	gt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[118])))
	gu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[119])))
	gv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	gw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	t = Fn7975(m, gs, gr+4484, gt, K, gu, gv, gw)
	a = m.M
	if t == 0 {
		aA = K
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto V
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(gy)
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	if gx == bs {
		goto a1
	}
	cU = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[122])))
	gA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gB = m.G34
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if gA == gz {
		goto a2
	}
	cV = 58378
a3:
	m.Env.PyErr_SetString(m, gC, cU+cV)
	a = m.M
	cZ = bs
a4:
	aH = c
	aI = t
	aJ = cZ
	aK = d
	aL = 106
	goto g
a5:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	gF = m.G26
	if p == gF {
		goto X
	}
	gG = m.G14
	if p == gG {
		goto X
	}
	gH = m.G5
	if p != gH {
		goto a6
	}
X:
	gI = m.G26
	c3 = base.B2i32(p == gI)
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if c3 == 0 {
		goto a8
	}
	O = 0
	P = d
	goto d
a1:
	bt = 0
	gD = m.G5
	gE = Fn7851(m, t, gD, b+64, bt)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(bt)
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p != 0 {
		goto a5
	}
	cZ = bt
	goto a4
B:
	aU = 106
	cW = m.G1
	Fn7830(m, cW+35567, aU, cW+2662)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		h = c
		i = e
		j = aS
		k = aU
		l = d
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		h = c
		i = e
		j = aS
		k = aU
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	h = c
	i = e
	j = aS
	k = aU
	l = d
	goto a
U:
	gq = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	cM = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if cM != 0 {
		K = cM
		goto aY
	}
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		aA = cN
		goto B
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	aA = cP
	goto B
a2:
	cV = 58406
	goto a3
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	if dv == 0 {
		goto a9
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto ba
	}
	h = c
	i = e
	j = dq
	k = 110
	l = d
	goto a
bb:
	bB = 106
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		h = c
		i = e
		j = aV
		k = bB
		l = d
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		h = c
		i = e
		j = aV
		k = bB
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = c
	i = e
	j = aV
	k = bB
	l = d
	goto a
a6:
	aV = 0
	c2 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c2 < aV {
		goto bb
	}
	c3 = c2
	goto a7
a8:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gK = m.G11
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gJ != gK {
		goto bc
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c6 <= aW {
		goto ab
	}
	if aW <= c6>>1 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + 1
	gL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+aW<<2))) = aB
n:
	gP = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[123])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dd == 0 {
		goto be
	}
	gR = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	ak = gR
bf:
	if ak != 0 {
		goto bg
	}
	h = c
	i = e
	j = 0
	k = 108
	l = d
	goto a
bc:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c9 = 0
	aX = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483646), c9)
	a = m.M
	if aX != 0 {
		goto bh
	}
	h = c
	i = e
	j = c9
	k = 107
	l = d
	goto a
ab:
	c8 = 0
	gM = m.Env.PyList_Append(m, d, aB)
	a = m.M
	if c8 <= gM {
		goto n
	}
	h = c
	i = e
	j = c8
	k = 107
	l = d
	goto a
bh:
	da = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto n
be:
	gS = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	ak = gS
	goto bf
bg:
	de = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < de {
		goto ac
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	gT = m.G5
	if ak == gT {
		O = 0
		P = d
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bu {
		bv = bu
		goto bi
	}
	dg = bu + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dg
	bv = dg
bi:
	gU = m.G20
	dh = 0
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(gU)))
	if bw == aD {
		al = dh
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+172))
	if bx == 0 {
		goto bj
	}
	di = 1
	dj = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dj < di {
		al = di
		goto h
	}
	by = bx + 16
	bz = dj + -1
bk:
	dk = *(*int32)(unsafe.Add(a, uint32(by)))
	dl = base.B2i32(dk != aD)
	if dk == aD {
		al = dl
		goto h
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bk
	}
	al = dl
h:
	if 1073741823 < bv {
		goto ad
	}
	dn = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	if al == 0 {
		goto bl
	}
	O = 0
	P = d
	goto d
bj:
	bA = bw
bm:
	if bA == 0 {
		goto bn
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dm != aD {
		bA = dm
		goto bm
	}
	al = dh
	goto h
bn:
	gV = m.G23
	al = base.B2i32(aD != gV)
	goto h
bl:
	gW = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[125])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dp == 0 {
		goto bo
	}
	gY = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	q = gY
bp:
	dq = 0
	if q != 0 {
		goto bq
	}
	h = c
	i = e
	j = dq
	k = 111
	l = d
	goto a
bo:
	gZ = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	q = gZ
	goto bp
bq:
	g0 = m.G26
	if q == g0 {
		goto ae
	}
	g1 = m.G14
	if q == g1 {
		goto ae
	}
	g2 = m.G5
	if q != g2 {
		goto br
	}
ae:
	g3 = m.G26
	dv = base.B2i32(q == g3)
	goto Z
br:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dr <= ds {
		dv = ds
		goto Z
	}
	aE = 0
	a0 = c
	a1 = q
	a2 = aE
	a3 = aE
	a4 = d
	a5 = 111
	a6 = dr
	a7 = aE
	a8 = aE
	a9 = aE
	goto A
i:
	hb = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[123])))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dI == 0 {
		goto bs
	}
	hd = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	f = hd
bt:
	if f != 0 {
		goto bu
	}
	h = c
	i = e
	j = n
	k = 114
	l = d
	goto a
a9:
	dE = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < dF {
		n = dE
		goto i
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = dF + 1
	n = dG
	goto i
ba:
	g4 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[125])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if dz == 0 {
		goto bv
	}
	g6 = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	U = g6
bw:
	dA = 110
	if U != 0 {
		goto bx
	}
	aH = c
	aI = T
	aJ = 0
	aK = d
	aL = dA
	goto g
bv:
	g7 = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	U = g7
	goto bw
bx:
	dB = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[126])))
	ha = m.Env.PyDict_SetItem(m, T, g9, U)
	a = m.M
	if !(dB <= ha) {
		aF = 0
		u = c
		v = T
		w = dB
		x = aF
		y = d
		z = dA
		A = U
		B = aF
		C = aF
		D = aF
		E = aF
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(dC <= 1073741823) {
		n = T
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		n = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = T
	goto i
bs:
	he = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	f = he
	goto bt
bu:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ + 1
by:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hf = m.G9
	hg = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[104])))
	if dK == hf {
		goto bz
	}
	hh = m.G10
	if dK != hh {
		goto bA
	}
bz:
	hi = Fn7973(m, g, dL)
	a = m.M
	V = hi
bB:
	if V != 0 {
		goto bC
	}
	aY = 0
	dP = aY
	dQ = aY
	dR = aY
	dS = aY
bD:
	u = c
	v = f
	w = n
	x = dP
	y = d
	z = 117
	A = f
	B = 0
	C = dQ
	D = dR
	E = dS
	goto b
bA:
	hj = m.Env.PyObject_GetItem(m, g, dL)
	a = m.M
	V = hj
	goto bB
bE:
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	if dN == 0 {
		goto bF
	}
	dV = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[127])))
	dW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= dW {
		r = bC
		goto ag
	}
	dZ = dW
	d0 = dV + 977788
	d1 = bC
bG:
	*(*int32)(unsafe.Add(a, uint32(d1))) = dZ + 1
	hm = *(*int32)(unsafe.Add(a, uint32(d0)))
	r = hm
ag:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[128])))
	L = Fn7822(m, ho)
	a = m.M
	if L != 0 {
		goto bH
	}
	ea = 0
bI:
	bI = 0
	u = c
	v = f
	w = n
	x = bI
	y = d
	z = 119
	A = f
	B = r
	C = bI
	D = bI
	E = ea
	goto b
bC:
	dM = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[105])))
	dN = Fn7967(m, V, hl)
	a = m.M
	if dM <= dN {
		goto bE
	}
	dO = 0
	dP = V
	dQ = dO
	dR = dO
	dS = dM
	goto bD
bF:
	dX = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[129])))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dY {
		r = bD
		goto ag
	}
	dZ = dY
	d0 = dX + 977840
	d1 = bD
	goto bG
bJ:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[130])))
	N = Fn7822(m, hs)
	a = m.M
	if N != 0 {
		goto bK
	}
	ed = 0
bL:
	u = c
	v = f
	w = n
	x = H
	y = d
	z = 120
	A = f
	B = r
	C = 0
	D = ed
	E = bH
	goto b
bH:
	hp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hq = m.G32
	if hp == hq {
		goto bM
	}
	aG = L
	d6 = b + 68
	d7 = -2147483648
	bG = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	H = Fn7829(m, aG, d6, d7)
	a = m.M
	Fn7806(m, bG)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		goto ah
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d9
	if d9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ah:
	bH = 0
	if H != 0 {
		goto bJ
	}
	ea = bH
	goto bI
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d2 + 1
bO:
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d3 + 1
bP:
	d4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	aG = bE
	d6 = b + 64
	d7 = 1
	bG = bF
	goto bN
bQ:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hx = m.G9
	hy = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[104])))
	if eg == hx {
		goto bR
	}
	hz = m.G10
	if eg != hz {
		goto bS
	}
bR:
	hA = Fn7973(m, g, eh)
	a = m.M
	W = hA
bT:
	ei = 123
	if W != 0 {
		goto bU
	}
	u = c
	v = f
	w = n
	x = H
	y = d
	z = ei
	A = f
	B = r
	C = I
	D = 0
	E = bH
	goto b
bK:
	ht = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[131])))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ec == 0 {
		goto bV
	}
	hv = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, N, eb)
	a = m.M
	I = hv
bW:
	if I != 0 {
		goto bQ
	}
	ed = N
	goto bL
bV:
	hw = m.Env.PyObject_GetAttr(m, N, eb)
	a = m.M
	I = hw
	goto bW
bS:
	hB = m.Env.PyObject_GetItem(m, g, eh)
	a = m.M
	W = hB
	goto bT
bU:
	ej = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[105])))
	ek = Fn7967(m, W, hD)
	a = m.M
	if !(ej <= ek) {
		u = c
		v = f
		w = n
		x = H
		y = d
		z = ei
		A = f
		B = r
		C = I
		D = ej
		E = W
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto ak
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if ek == 0 {
		goto bX
	}
	en = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[132])))
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741824 <= eo {
		X = bJ
		goto al
	}
	er = en + 977740
	es = eo
	et = bJ
bY:
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	hE = *(*int32)(unsafe.Add(a, uint32(er)))
	X = hE
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	hF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hF
	eu = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hG
	Y = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[133])))
	if Y != 0 {
		goto bZ
	}
	eK = f
	eL = H
	eM = f
	eN = r
	eO = I
	eP = X
b0:
	a0 = c
	a1 = eK
	a2 = n
	a3 = eL
	a4 = d
	a5 = 114
	a6 = eM
	a7 = eN
	a8 = eO
	a9 = eP
	goto A
bX:
	ep = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[134])))
	eq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eq {
		X = bK
		goto al
	}
	er = ep + 977744
	es = eq
	et = bK
	goto bY
bZ:
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ev {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev + 1
b1:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[135])))
	aZ = m.Env.PyObject_VectorcallMethod(m, hI, b+64, int32(-2147483647), Y)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	ey = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		goto ap
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eD
	if eD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	eE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eE {
		goto aq
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eF
	if eF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eG {
		goto ar
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eH
	if eH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		goto as
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ
	if eJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	if aZ != 0 {
		goto aK
	}
	am = 0
	eK = am
	eL = am
	eM = am
	eN = am
	eO = am
	eP = am
	goto b0
}
func Fn8594(m *base.Module) int32 {
	a := m.M
	var bf, b, ai, c, L, bg, bh, bi, bj, aj, N, bk, bl, bm, bn, ak int32
	var z, bo, bp, bq, br, bs, al, A, bt, bu, bv, bw, bx, am, p, by int32
	var bz, bA, bB, bC, bD, bE, bF, an, l, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, ao, k, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ap int32
	var g, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aq, B int32
	var cd, ce, cf, cg, ch, ar, C, ci, cj, ck, cl, cm, as, u, cn, co int32
	var cp, cq, cr, cs, at, s, ct, cu, cv, cw, cx, cy, cz, au, O, cA int32
	var cB, cC, cD, av, P, cE, cF, cG, cH, aw, f, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, ax, Q, cW, cX, cY, cZ, ay int32
	var R, c0, c1, c2, c3, az, S, c4, c5, c6, c7, aA, T, c8, c9, da int32
	var db, aB, e, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, aC, d, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, af, d1, d2, d3, aD, v, d4, d5 int32
	var d6, d7, d8, d9, aE, q, ea, eb, ec, aF, aG, ed, ee, ef, aH, h int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, aI, i, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aJ, n, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, aK, j, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, aL, D, e0, e1, e2, e3, e4, aM, r, e5, e6, e7 int32
	var e8, e9, fa, fb, aN, w, fc, fd, fe, ff, fg, aO, t, fh, fi, fj int32
	var fk, fl, fm, fn, aP, x, fo, fp, fq, fr, fs, ft, aQ, U, fu, fv int32
	var fw, fx, aR, V, fy, fz, fA, fB, aS, W, fC, fD, fE, fF, aT, E int32
	var fG, fH, fI, fJ, fK, aU, X, fL, fM, fN, fO, aV, Y, fP, fQ, fR int32
	var fS, aW, Z, fT, fU, fV, fW, aX, o, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, aY, aa, f6, f7, f8, f9, aZ, F, ga, gb, gc, gd, ge, a0 int32
	var y, gf, gg, gh, gi, gj, gk, a1, G, gl, gm, gn, gp, gq, a2, H int32
	var gr, gs, gt, gu, gv, a3, I, gw, gx, gy, gz, gA, a4, J, gB, gC int32
	var gD, gE, gF, a5, ab, gG, gH, gI, gJ, a6, ac, gK, gL, gM, gN, a7 int32
	var ad, gO, gP, gQ, gR, a8, K, gS, gT, gU, gV, gW, a9, ba, bb, ag int32
	var bc, ah, bd, be, ae int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ int64
	bf = m.G0
	b = bf - 576
	m.G0 = b
	ai = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ae = ai
		goto b
	}
	L = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bg
	gX = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gX
	bh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[138])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[139])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	aj = Fn8619(m, b+408, b+416, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141]))) = aj
	if aj == 0 {
		goto a
	}
	N = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bk
	gY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gY
	bl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[138])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[139])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
	ak = Fn8619(m, b+400, b+416, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bp
	gZ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gZ
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	br = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	al = Fn8619(m, b+392, b+416, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[150]))) = al
	if al == 0 {
		goto a
	}
	A = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bu
	g0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g0
	bv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[138])))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	am = Fn8619(m, b+384, b+416, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bC
	g1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g1
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	an = Fn8619(m, b+376, b+416, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163]))) = an
	if an == 0 {
		goto a
	}
	l = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	g2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g2
	ao = Fn8619(m, b+368, b+416, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174]))) = ao
	if ao == 0 {
		goto a
	}
	k = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bW
	g3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = g3
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	g4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g4
	ap = Fn8619(m, b+360, b+416, bZ, bY, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = b9
	g5 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g5
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	aq = Fn8619(m, b+352, b+416, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193]))) = aq
	if aq == 0 {
		goto a
	}
	B = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ce
	g6 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g6
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[196])))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	ar = Fn8619(m, b+344, b+416, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cj
	g7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g7
	ck = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	as = Fn8619(m, b+336, b+416, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cp
	g8 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g8
	cq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[207])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	at = Fn8619(m, b+328, b+416, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209]))) = at
	if at == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cw
	g9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g9
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	au = Fn8619(m, b+320, b+416, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cA
	ha = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ha
	cB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[216])))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[217])))
	av = Fn8619(m, b+312, b+416, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[218]))) = av
	if av == 0 {
		goto a
	}
	P = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cE
	hb = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hb
	cF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[138])))
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[220])))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[221])))
	aw = Fn8619(m, b+304, b+416, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[222]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cS
	hc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hc
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	ax = Fn8619(m, b+296, b+416, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))) = ax
	if ax == 0 {
		goto a
	}
	Q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cW
	hd = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hd
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138])))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[235])))
	ay = Fn8619(m, b+288, b+416, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[236]))) = ay
	if ay == 0 {
		goto a
	}
	R = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c0
	he = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = he
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[138])))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[235])))
	az = Fn8619(m, b+280, b+416, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[238]))) = az
	if az == 0 {
		goto a
	}
	S = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c4
	hf = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hf
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[138])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[240])))
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[241])))
	aA = Fn8619(m, b+272, b+416, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[242]))) = aA
	if aA == 0 {
		goto a
	}
	T = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c8
	hg = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hg
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[138])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[244])))
	db = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[245])))
	aB = Fn8619(m, b+264, b+416, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[246]))) = aB
	if aB == 0 {
		goto a
	}
	e = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dp
	hh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hh
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	aC = Fn8619(m, b+256, b+416, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260]))) = aC
	if aC == 0 {
		goto a
	}
	d = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d0
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = af
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	hi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hi
	aD = Fn8619(m, b+248, b+416, d3, d2, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283]))) = aD
	if aD == 0 {
		goto a
	}
	v = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = d6
	hj = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hj
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[286])))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	aE = Fn8619(m, b+240, b+416, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[288]))) = aE
	if aE == 0 {
		goto a
	}
	q = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ec
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aG
	hk = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hk
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	aH = Fn8619(m, b+232, b+416, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[295]))) = aH
	if aH == 0 {
		goto a
	}
	h = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = el
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ep
	hl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hl
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	aI = Fn8619(m, b+224, b+416, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306]))) = aI
	if aI == 0 {
		goto a
	}
	i = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eC
	hm = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hm
	eD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	eE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305])))
	aJ = Fn8619(m, b+216, b+416, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309]))) = aJ
	if aJ == 0 {
		goto a
	}
	n = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eL
	hn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hn
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[311])))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[312])))
	ho = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ho
	aK = Fn8619(m, b+208, b+416, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[314]))) = aK
	if aK == 0 {
		goto a
	}
	j = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eU
	hp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hp
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eW
	hq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hq
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	aL = Fn8619(m, b+200, b+416, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318]))) = aL
	if aL == 0 {
		goto a
	}
	D = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e1
	hr = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hr
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[320])))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[321])))
	aM = Fn8619(m, b+192, b+416, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[322]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e6
	hs = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hs
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e8
	ht = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	fa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	fb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[327])))
	aN = Fn8619(m, b+184, b+416, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[328]))) = aN
	if aN == 0 {
		goto a
	}
	w = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fd
	hu = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[330])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[331])))
	aO = Fn8619(m, b+176, b+416, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[332]))) = aO
	if aO == 0 {
		goto a
	}
	t = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fk
	hw = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[336])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[337])))
	aP = Fn8619(m, b+168, b+416, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[338]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fq
	hx = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hx
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[138])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	aQ = Fn8619(m, b+160, b+416, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[342]))) = aQ
	if aQ == 0 {
		goto a
	}
	U = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fu
	hy = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hy
	fv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	fw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[344])))
	fx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[345])))
	aR = Fn8619(m, b+152, b+416, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[346]))) = aR
	if aR == 0 {
		goto a
	}
	V = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fy
	hz = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hz
	fz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	fA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[348])))
	fB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[349])))
	aS = Fn8619(m, b+144, b+416, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[350]))) = aS
	if aS == 0 {
		goto a
	}
	W = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	hA = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hA
	fD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[138])))
	fE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[352])))
	fF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[353])))
	aT = Fn8619(m, b+136, b+416, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[354]))) = aT
	if aT == 0 {
		goto a
	}
	E = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fH
	hB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hB
	fI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[138])))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[357])))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[358])))
	aU = Fn8619(m, b+128, b+416, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[359]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fL
	hC = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hC
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[361])))
	fO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[362])))
	aV = Fn8619(m, b+120, b+416, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[363]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fP
	hD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hD
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[365])))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[366])))
	aW = Fn8619(m, b+112, b+416, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[367]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fT
	hE = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hE
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138])))
	fV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[369])))
	fW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[370])))
	aX = Fn8619(m, b+104, b+416, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[371]))) = aX
	if aX == 0 {
		goto a
	}
	o = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = f2
	hF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[377])))
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[378])))
	aY = Fn8619(m, b+96, b+416, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[379]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f6
	hG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hG
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[138])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[381])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[382])))
	aZ = Fn8619(m, b+88, b+416, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[383]))) = aZ
	if aZ == 0 {
		goto a
	}
	F = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gb
	hH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hH
	gc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	gd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[385])))
	ge = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[386])))
	a0 = Fn8619(m, b+80, b+416, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[387]))) = a0
	if a0 == 0 {
		goto a
	}
	y = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gh
	hI = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hI
	gi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[391])))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[392])))
	a1 = Fn8619(m, b+72, b+416, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[393]))) = a1
	if a1 == 0 {
		goto a
	}
	G = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gm
	hJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hJ
	gn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	gp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[395])))
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[396])))
	a2 = Fn8619(m, b+64, b+416, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[397]))) = a2
	if a2 == 0 {
		goto a
	}
	H = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gs
	hK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hK
	gt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[399])))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[396])))
	a3 = Fn8619(m, b+56, b+416, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[400]))) = a3
	if a3 == 0 {
		goto a
	}
	I = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gx
	hL = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hL
	gy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138])))
	gz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[402])))
	gA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[396])))
	a4 = Fn8619(m, b+48, b+416, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[403]))) = a4
	if a4 == 0 {
		goto a
	}
	J = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gC
	hM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	gD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[138])))
	gE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[405])))
	gF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[396])))
	a5 = Fn8619(m, b+40, b+416, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[406]))) = a5
	if a5 == 0 {
		goto a
	}
	ab = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gG
	hN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hN
	gH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138])))
	gI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[408])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[409])))
	a6 = Fn8619(m, b+32, b+416, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[410]))) = a6
	if a6 == 0 {
		goto a
	}
	ac = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gK
	hO = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[412])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[413])))
	a7 = Fn8619(m, b+24, b+416, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[414]))) = a7
	if a7 == 0 {
		goto a
	}
	ad = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gO
	hP = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hP
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[138])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[416])))
	gR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[417])))
	a8 = Fn8619(m, b+16, b+416, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[418]))) = a8
	if a8 == 0 {
		goto a
	}
	K = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gT
	hQ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hQ
	gU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[421])))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[417])))
	a9 = Fn8619(m, b+8, b+416, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[422]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		ae = 0
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	ag = 0
	if bb == ag {
		be = ag
		goto c
	}
	ae = ag
b:
	m.G0 = b + 576
	return ae
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = be
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		ae = ai
		goto b
	}
	ah = -1
	bd = bc + ah
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		ae = ah
		goto b
	}
	be = ah
	goto c
}
func Fn10214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, b, aU, d1, ar, as, aV, at, aW, au, d2, d3, aX, d4, aY, d5 int32
	var aZ, av, d6, ad, d7, d8, d9, ae, a0, a1, af, a2, aw, ax, a3, ea int32
	var a4, eb, a5, d, c, a6, a7, ec, a8, ed, a9, ee, E, ef, ba, bb int32
	var bc, eg, eh, ei, ag, bd, be, bf, ej, x, bg, bh, ek, el, ay, bi int32
	var em, en, eo, bj, ep, bk, eq, er, n, bl, es, O, et, eu, az, ev int32
	var ew, ex, bm, u, ey, ez, eA, eB, eC, aA, bn, bo, eD, P, bp, bq int32
	var br, aB, eE, eF, Q, bs, bt, bu, bv, eG, aC, bw, eH, eI, eJ, bx int32
	var eK, by, eL, eM, r, eN, eO, eP, eQ, bz, bA, bB, bC, bD, bE, bF int32
	var eR, eS, bG, aD, bH, bI, eT, bJ, eU, eV, bK, eW, bL, eX, bM, eY int32
	var eZ, y, bN, bO, bP, e0, e1, bQ, e2, bR, e3, e4, v, aE, bS, bT int32
	var bU, e5, bV, e6, bW, e7, e8, ah, bX, bY, f, e9, bZ, fa, b0, fb int32
	var fc, o, b1, fd, fe, e, b2, aF, b3, b4, b5, b6, ff, fg, fh, fi int32
	var b7, fj, b8, fk, b9, fl, fm, z, ca, cb, fn, fo, cc, fp, cd, fq int32
	var fr, p, ce, cf, cg, fs, ft, aG, ch, aH, ci, cj, ck, F, fu, aI int32
	var A, fv, cl, aJ, cm, aK, cn, fw, G, H, I, co, fx, cp, fy, cq int32
	var fz, fA, J, fB, fC, aL, cr, cs, ct, cu, aM, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, fD, cF, fE, cG, R, aN, cH, K, cI, L, cJ int32
	var S, ai, fF, fG, T, fH, cK, cL, aO, cM, cN, cO, fI, fJ, aj, cP int32
	var cQ, cR, cS, fK, fL, fM, fN, aP, ak, aQ, fO, cT, B, cU, cV, fP int32
	var fQ, U, cW, cX, cY, cZ, c0, c1, c2, fR, fS, fT, fU, c3, c4, c5 int32
	var c6, fV, fW, V, c7, c8, c9, da, db, fX, dc, fY, dd, fZ, f0, C int32
	var de, df, f1, f2, dg, f3, dh, f4, f5, w, di, N, aR, D, dj, dk int32
	var dl, dm, dn, f6, do, f7, dp, f8, f9, dq, dr, ds, ga, dt, gb, du int32
	var gc, gd, s, dv, ge, gf, gg, gh, dw, dx, dy, dz, dA, dB, gi, gj int32
	var W, dC, dD, dE, dF, dG, dH, dI, X, dJ, dK, g, h, i, dL, Y int32
	var Z, aa, ab, dM, dN, k, j, l, al, dO, dP, am, dQ, dR, dS, gk int32
	var aS, an, ao, aT, dT, q, t, dU, dV, ap, dW, dX, aq, dY, dZ, ac int32
	var gl int64
	_, _, _ = d9, ef, ei
	d0 = m.G0
	b = d0 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	gl = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gl
	if l3 == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto j
	}
	if ar == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 79606
	ef = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	ba = E + 7868
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 1 {
		goto ay
	}
	bb = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if l2 < 1 {
		goto aA
	}
	bc = E + 29282
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, E+106922, b)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	bf = m.G1
	Fn10062(m, bf+79508, 487, bf+1036)
	a = m.M
	ac = 0
f:
	m.G0 = b + 96
	return ac
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if x != 0 {
		goto aC
	}
	k = d
	j = 0
	l = 489
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	dS = m.G1
	Fn10062(m, dS+79508, l, dS+1036)
	a = m.M
	if j != 0 {
		goto aD
	}
	q = 0
	t = k
c:
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dU {
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dW {
		goto n
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX
	if dX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ac = q
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		ac = q
		goto f
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		ac = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ac = q
	goto f
aE:
	ej = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	x = ej
	goto B
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aF:
	ec = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[425])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if a9 == 0 {
		goto aE
	}
	ee = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	x = ee
	goto B
y:
	switch l2 + -1 {
	case 0:
		aw = 0
		goto D
	case 1:
		goto aG
	default:
		goto av
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
z:
	au = 0
	d2 = m.G1
	d3 = Fn10163(m, l3, l1+l2<<2, b+56, au, b+72, l2, ar, d2+79606, au)
	a = m.M
	if d3 < au {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aX != 0 {
		av = aX
		goto aH
	}
	d4 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < aY {
		goto aI
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = aY + 1
aI:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	av = aZ
aH:
	if l2 != 0 {
		d = av
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d6 != 0 {
		d = av
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 79606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 107542
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ad+106922, b+32)
	a = m.M
	goto j
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	goto z
au:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto A
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if aw != 0 {
		d = aw
		goto g
	}
	ea = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < a4 {
		goto aM
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = a4 + 1
aM:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	d = a5
	goto g
aG:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	aw = af
	goto D
aw:
	ba = E + 8549
	goto ax
ay:
	bb = 1
	goto az
aA:
	bc = E + 107542
	goto aB
o:
	if 1073741823 < an {
		goto E
	}
	dT = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	q = aS
	t = aT
	goto c
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ek = m.G5
	if x != ek {
		goto aO
	}
	el = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[426])))
	bi = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bi {
		q = ay
		t = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi + 1
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[426])))
	q = en
	t = d
	goto c
aO:
	eo = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[427])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bk == 0 {
		goto aP
	}
	eq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	n = eq
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bl = 0
	if n != 0 {
		goto aR
	}
	k = d
	j = bl
	l = 492
	goto b
aP:
	er = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	n = er
	goto aQ
aR:
	es = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[428])))
	et = m.G5
	if O != et {
		goto aS
	}
	eu = m.G5
	if n != eu {
		goto h
	}
	P = 1
i:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if P == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aU:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483647), aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if Q != 0 {
		goto aV
	}
	g = d
	h = aB
	i = 493
a:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dL == 0 {
		k = g
		j = h
		l = i
		goto b
	}
	Y = dL
	Z = g
	aa = h
	ab = i
I:
	dM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dM {
		k = Z
		j = aa
		l = ab
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dN
	if dN != 0 {
		k = Z
		j = aa
		l = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	k = Z
	j = aa
	l = ab
	goto b
J:
	g = f
	h = 0
	i = 503
	goto a
K:
	g = f
	h = e
	i = 504
	goto a
L:
	if c2 != 0 {
		goto M
	}
	fR = m.G26
	if f == fR {
		goto N
	}
	fS = m.G14
	if f == fS {
		goto N
	}
	fT = m.G5
	if f != fT {
		goto aW
	}
N:
	fU = m.G26
	c4 = base.B2i32(f == fU)
aX:
	if c4 == 0 {
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 + 1
aY:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, fW, b+56, int32(-2147483647), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto O
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if V != 0 {
		goto aZ
	}
	k = f
	j = e
	l = 507
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
a0:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fQ, b+56, int32(-2147483647), cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto Q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if U != 0 {
		goto a1
	}
	g = d
	h = B
	i = 524
	goto a
R:
	if 0 <= cT {
		B = aL
		goto P
	}
	g = d
	h = aL
	i = 523
	goto a
a2:
	fO = m.Env.PyObject_SetAttr(m, c, cE, cD)
	a = m.M
	cT = fO
	goto R
p:
	g = d
	h = 0
	i = aQ
	goto a
a3:
	eD = m.Env.PyUnicode_Equal(m, n, O)
	a = m.M
	P = base.B2i32(eD != 0)
	goto i
h:
	bm = 492
	u = m.Env.PyObject_RichCompare(m, n, O, int32(2))
	a = m.M
	if u == 0 {
		aQ = bm
		goto p
	}
	ey = m.G26
	if u == ey {
		goto S
	}
	ez = m.G14
	if u == ez {
		goto S
	}
	eA = m.G5
	if u != eA {
		goto a4
	}
S:
	eB = m.G26
	aA = base.B2i32(u == eB)
a5:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto T
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if 0 <= aA {
		P = aA
		goto i
	}
	aQ = bm
	goto p
aS:
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = m.G25
	if az == ev {
		goto h
	}
	ew = m.G27
	if az != ew {
		goto a6
	}
	if n != O {
		goto h
	}
	P = 1
	goto i
a6:
	ex = m.G33
	if az != ex {
		goto h
	}
	if n != O {
		goto a3
	}
	P = 1
	goto i
a4:
	eC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aA = eC
	goto a5
aT:
	eJ = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[430])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if by == 0 {
		goto a7
	}
	eL = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	r = eL
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if r != 0 {
		goto a9
	}
	k = d
	j = bl
	l = 496
	goto b
aV:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eG = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[426])))
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		q = aC
		t = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[426])))
	q = eI
	t = d
	goto c
a7:
	eM = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	r = eM
	goto a8
a9:
	eN = m.G26
	if r == eN {
		goto V
	}
	eO = m.G14
	if r == eO {
		goto V
	}
	eP = m.G5
	if r != eP {
		goto ba
	}
V:
	eQ = m.G26
	bB = base.B2i32(r == eQ)
bb:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	if bB == bE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bG = 0
	aD = m.Env.PyObject_VectorcallMethod(m, eS, b+56, int32(-2147483646), bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aD != 0 {
		goto be
	}
	g = d
	h = bG
	i = 497
	goto a
ba:
	bz = 0
	bA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bz <= bA {
		bB = bA
		goto bb
	}
	g = d
	h = bz
	i = 496
	goto a
bc:
	eT = m.G5
	if d == eT {
		goto Y
	}
	bJ = 0
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[432])))
	bK = Fn10215(m, d, eV)
	a = m.M
	if bJ <= bK {
		goto bf
	}
	g = d
	h = bJ
	i = 499
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	q = aD
	t = d
	goto c
Y:
	fj = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[433])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b9 == 0 {
		goto bg
	}
	fl = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	z = fl
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z != 0 {
		goto bi
	}
	g = d
	h = 0
	i = 515
	goto a
bf:
	if bK == 0 {
		goto Y
	}
	eW = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[433])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bM == 0 {
		goto bj
	}
	eY = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	y = eY
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	bN = 500
	if y != 0 {
		goto bl
	}
	k = d
	j = 0
	l = bN
	goto b
bj:
	eZ = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	y = eZ
	goto bk
bl:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto Z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e0 = m.G5
	if y != e0 {
		goto bm
	}
	f = d
aa:
	e9 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[425])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b0 == 0 {
		goto bn
	}
	fb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	o = fb
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b1 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	e = m.Env.PyObject_VectorcallMethod(m, fe, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b2 < 1073741824 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
q:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if e == b6 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ff = m.G26
	if e == ff {
		goto ab
	}
	fg = m.G14
	if e == fg {
		goto ab
	}
	fh = m.G5
	if e != fh {
		goto br
	}
ab:
	fi = m.G26
	c2 = base.B2i32(e == fi)
	goto L
bm:
	e1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[433])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bR == 0 {
		goto bs
	}
	e3 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	v = e3
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	aE = 0
	if v == aE {
		k = d
		j = aE
		l = bN
		goto b
	}
	bS = Fn10216(m, d, v)
	a = m.M
	if 0 <= bS {
		goto bu
	}
	Y = v
	Z = d
	aa = aE
	ab = 500
	goto I
bs:
	e4 = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	v = e4
	goto bt
bu:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto ac
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if bS == 0 {
		f = d
		goto aa
	}
	e5 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[433])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if bW == 0 {
		goto bv
	}
	e7 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	ah = e7
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if ah != 0 {
		goto bx
	}
	k = d
	j = 0
	l = 502
	goto b
bv:
	e8 = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	ah = e8
	goto bw
bx:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto ad
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f = ah
	goto aa
bn:
	fc = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	o = fc
	goto bo
bq:
	aF = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b4 = aF
bz:
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto q
by:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto q
	}
	b4 = b3
	goto bz
br:
	b7 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= b7 {
		c2 = b7
		goto L
	}
	goto K
bg:
	fm = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	z = fm
	goto bh
bi:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto ae
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fn = m.G5
	if z != fn {
		goto bA
	}
	fo = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[425])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cd == 0 {
		goto bB
	}
	fq = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	p = fq
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	ce = 516
	if p != 0 {
		goto bD
	}
	k = d
	j = 0
	l = ce
	goto b
bA:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aI = fu
bE:
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	if A == 0 {
		goto bF
	}
	fv = m.G5
	if A != fv {
		goto bG
	}
bF:
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if cl != 0 {
		aI = cl
		goto bE
	}
	aJ = 0
	G = aJ
	H = aJ
	I = aJ
bH:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
bI:
	fx = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[433])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cq == 0 {
		goto bJ
	}
	fz = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	J = fz
bK:
	if J == 0 {
		cG = c
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, fC, b+56, int32(-2147483646), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto ah
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	if aL == aM {
		cG = aM
		goto af
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	if H == cv {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[432])))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[433])))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fD)+76))
	if cF == 0 {
		goto a2
	}
	fE = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, cD)
	a = m.M
	cT = fE
	goto R
bB:
	fr = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	p = fr
	goto bC
bD:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
bL:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aG = m.Env.PyObject_VectorcallMethod(m, ft, b+56, int32(-2147483647), cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if ch < 1073741824 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if aG != 0 {
		B = aG
		goto P
	}
	k = d
	j = 0
	l = ce
	goto b
bM:
	aH = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cj = aH
bO:
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto u
bN:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto u
	}
	cj = ci
	goto bO
bG:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cm + 1
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cn {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cn + 1
bQ:
	fw = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	G = A
	H = aK
	I = fw
	goto bH
bJ:
	fA = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	J = fA
	goto bK
af:
	Fn10029(m, cG)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(F)+88))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R != 0 {
		goto bR
	}
	cH = 0
	S = cH
	ai = cH
v:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[436])))
	T = Fn10043(m, fG)
	a = m.M
	if T != 0 {
		goto bS
	}
	ak = 520
w:
	Fn10061(m, F, H, G, I)
	a = m.M
	aQ = ak
	goto p
bR:
	K = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	cI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cI + 1
bT:
	L = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if L == 0 {
		S = K
		ai = 0
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cJ {
		S = K
		ai = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ + 1
	S = K
	ai = L
	goto v
bS:
	fH = Fn10090(m, S, T)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	Fn10075(m, F, S, R, ai)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	if fH == 0 {
		ak = 519
		goto w
	}
	cM = m.G1
	Fn10062(m, cM+79508, 519, cM+1036)
	a = m.M
	Fn10164(m, F, b+92, b+84, b+88)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bU:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, fJ, b+56, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if aj == 0 {
		ak = 521
		goto w
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	fK = m.Env.PyThreadState_Get(m)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10075(m, fK, fL, fM, fN)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	ak = 522
	goto w
a1:
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto al
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(c0 <= 1073741823) {
		q = B
		t = d
		goto c
	}
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	aS = B
	an = c1
	ao = B
	aT = d
	goto o
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dJ <= 1073741823 {
		goto bV
	}
	q = e
	t = f
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	goto x
am:
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	X = dH
	goto d
M:
	fX = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[433])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dd == 0 {
		goto bW
	}
	fZ = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	C = fZ
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if C != 0 {
		goto bY
	}
	k = f
	j = e
	l = 508
	goto b
aW:
	c3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if c3 < 0 {
		goto K
	}
	c4 = c3
	goto aX
aZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if !(c9 <= 1073741823) {
		X = b + 92
		goto d
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	db = b + 92
	if da == 0 {
		dH = db
		dI = V
		goto am
	}
	X = db
	goto d
bW:
	f0 = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	C = f0
	goto bX
bY:
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f1 = m.G5
	if C == f1 {
		goto x
	}
	f2 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[433])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if dh == 0 {
		goto bZ
	}
	f4 = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	w = f4
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if w != 0 {
		goto b1
	}
	k = f
	j = e
	l = 509
	goto b
bZ:
	f5 = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	w = f5
	goto b0
b1:
	di = m.Env.PyObject_Size(m, e)
	a = m.M
	if di == -1 {
		Y = w
		Z = f
		aa = e
		ab = 509
		goto I
	}
	N = m.Env.PyLong_FromSsize_t(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	aR = 509
	if N == 0 {
		g = f
		h = e
		i = aR
		goto a
	}
	D = Fn10217(m, w, N, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	if D == 0 {
		g = f
		h = e
		i = aR
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto ap
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	f6 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[433])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if dp == dn {
		goto b2
	}
	f8 = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, D)
	a = m.M
	dq = f8
b3:
	if 0 <= dq {
		goto b4
	}
	g = f
	h = e
	i = aR
	goto a
b2:
	f9 = m.Env.PyObject_SetAttr(m, c, do, D)
	a = m.M
	dq = f9
	goto b3
b4:
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	ga = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[433])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if du == 0 {
		goto b5
	}
	gc = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	s = gc
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	dv = 510
	if s != 0 {
		goto b7
	}
	g = f
	h = e
	i = dv
	goto a
b5:
	gd = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	s = gd
	goto b6
b7:
	ge = m.G26
	if s == ge {
		goto ar
	}
	gf = m.G14
	if s == gf {
		goto ar
	}
	gg = m.G5
	if s != gg {
		goto b8
	}
ar:
	gh = m.G26
	dx = base.B2i32(s == gh)
b9:
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if dx != 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
ca:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, gj, b+56, int32(-2147483647), dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if W != 0 {
		goto cb
	}
	g = f
	h = e
	i = 511
	goto a
b8:
	dw = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= dw {
		dx = dw
		goto b9
	}
	g = f
	h = e
	i = dv
	goto a
cb:
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(dE <= 1073741823) {
		X = b + 88
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	dG = b + 88
	if dF != 0 {
		X = dG
		goto d
	}
	dH = dG
	dI = W
	goto am
bV:
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	aS = e
	an = dK
	ao = e
	aT = f
	goto o
aD:
	gk = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = 0
	an = gk
	ao = j
	aT = k
	goto o
}
func Fn10298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, f6, b, cc, cd, g, ce, f7, bw, bx, cf, by, cg, ch, ci, f8 int32
	var cj, f9, ck, bz, bA, cl, ga, cm, cn, bB, aa, ab, gb, gc, gd, ge int32
	var co, bC, cp, bD, cq, a3, gf, gg, gh, h, cr, w, cs, gi, ct, gj int32
	var cu, gk, gl, T, cv, gm, bE, gn, aA, cw, cx, gp, gq, gr, cy, U int32
	var cz, cA, cB, cC, cD, cE, cF, gs, gt, C, gu, gv, bF, bG, cG, cH int32
	var cI, cJ, aB, cK, bH, cL, cM, aC, cN, cO, a4, cP, cQ, ac, cR, aD int32
	var gw, gx, gy, cS, cT, gz, gA, cU, cV, cW, cX, cY, cZ, e, c0, gB int32
	var bI, gC, aE, c1, c2, gD, gE, gF, c3, x, gG, gH, bJ, bK, c4, c5 int32
	var c6, c7, aF, c8, ad, c9, da, s, db, dc, dd, de, aG, gI, gJ, gK int32
	var gL, df, dg, dh, di, dj, gM, dk, a5, gN, gO, gP, dl, ae, gQ, gR int32
	var aH, af, dm, dn, bL, gS, gT, aI, do, dp, dq, a6, dr, ds, V, dt int32
	var d, du, dv, gU, bM, dw, gV, gW, a7, dx, gX, gY, dy, dz, dA, dB int32
	var dC, a8, dD, dE, dF, dG, dH, gZ, dI, bN, i, a9, dJ, j, bO, k int32
	var bP, c, bQ, W, bR, g0, g1, dK, g2, bS, dL, bT, dM, dN, bU, bV int32
	var dO, dP, g3, g4, g5, dQ, dR, dS, dT, g6, g7, ag, g8, g9, ah, ba int32
	var bb, dU, dV, dW, dX, dY, ha, hb, bc, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, f, d7, d8, d9, ea, eb, ec, ed, hc, hd, ai, bW, ee, ef, eg int32
	var he, hf, hg, hh, hi, hj, hk, hl, eh, ei, hm, aj, bd, t, ej, ek int32
	var D, hn, ho, hp, el, em, hq, hr, ak, en, eo, hs, ep, eq, er, ht int32
	var hu, es, et, X, al, eu, ev, ew, hv, ex, ey, ez, eA, eB, hw, bX int32
	var hx, aJ, eC, eD, hy, hz, hA, eE, u, eF, eG, eH, eI, hB, hC, hD int32
	var hE, Y, bY, hF, hG, bZ, b0, eJ, eK, eL, eM, eN, aK, am, eO, eP int32
	var v, eQ, eR, eS, eT, eU, eV, aL, hH, hI, hJ, hK, eW, eX, eY, eZ int32
	var e0, e1, b1, Z, hL, be, hM, hN, hO, e2, an, e3, e4, hP, hQ, aM int32
	var e5, e6, b2, hR, hS, aN, e7, e8, bf, ao, e9, fa, aO, aP, E, F int32
	var G, fb, b3, y, z, A, fc, fd, fe, ff, fg, fh, fi, fj, fk, ap int32
	var bg, bh, bi, bj, bk, bl, bm, fl, fm, aQ, aR, aS, aT, aU, aV, aW int32
	var H, I, J, K, L, B, N, O, P, Q, R, S, fn, fo, bn, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aq, ar, as, at, au, av int32
	var aw, ax, ay, fA, fB, fC, fD, fE, fF, b4, b5, b6, b7, b8, b9, ca int32
	var l, n, o, p, q, r, fG, az, bo, aX, aY, aZ, bp, bq, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, br, fR, fS, bs, fT, fU, fV, fW int32
	var a0, bt, hT, hU, hV, bu, fX, fY, bv, fZ, f0, f1, f2, f3, a1, a2 int32
	var hW, hX, hY, f4, f5 int64
	var hZ float64
	_, _ = gh, hV
	cb = 0
	f6 = m.G0
	b = f6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cc = 2
	if cc < l2 {
		goto aH
	}
	cd = cc
aI:
	g = m.Env.PyTuple_FromArray(m, l1+8, cd+-2)
	a = m.M
	if g == 0 {
		a1 = b
		a2 = cb
		goto h
	}
	ce = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	hW = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hW
	if l3 == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto F
	}
	if bw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cf + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
aK:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cg + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
aJ:
	ch = 2
	if l2 < ch {
		goto aN
	}
	ci = ch
aO:
	f8 = m.G1
	cj = 0
	f9 = Fn10163(m, l3, l1+l2<<2, b+56, 0, b+72, ci, bw, f8+43823, cj)
	a = m.M
	if f9 < cj {
		goto F
	}
	if 1 < l2 {
		goto i
	}
	ck = (2 - l2) & 3
	if ck == 0 {
		bB = l2
		goto aP
	}
	bz = b + 72 + l2<<2
	bA = l2
	cl = ck
aQ:
	ga = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ga == 0 {
		a0 = bA
		goto j
	}
	cm = bA + 1
	cn = cl + -1
	if cn != 0 {
		bz = bz + 4
		bA = cm
		cl = cn
		goto aQ
	}
	bB = cm
aP:
	if uint32(l2+1) < 3 {
		goto i
	}
	aa = b + 72 + bB<<2
	ab = bB
aR:
	gb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gb == 0 {
		a0 = ab
		goto j
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if gc != 0 {
		goto aS
	}
	a0 = ab + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 43823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 29282
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bt+106922, b+32)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bu == 0 {
		goto k
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fX {
		goto k
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fY
	if fY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f2
	if f2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	f3 = m.G1
	Fn10062(m, f3+43796, 1354, f3+1036)
	a = m.M
	a1 = b
	a2 = cb
h:
	m.G0 = a1 + 80
	return a2
aH:
	cd = l2
	goto aI
aT:
	a0 = ab + 2
	goto j
aU:
	a0 = ab + 3
	goto j
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cr + 1
aV:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs + 1
aW:
	gi = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[439])))
	gj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cu == 0 {
		goto aX
	}
	gk = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, w, ct)
	a = m.M
	T = gk
aY:
	if T != 0 {
		goto aZ
	}
	y = 0
	z = h
	A = 1359
b:
	fc = 0
	fd = y
	fe = z
	ff = A
a0:
	l = fc
	n = 0
	o = fd
	p = fe
	q = ff
	r = g
a:
	fG = m.G1
	Fn10062(m, fG+43796, q, fG+1036)
	a = m.M
	az = b
	bo = 0
	aX = l
	aY = n
	aZ = o
	bp = p
	bq = r
a1:
	fH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	if aY == 0 {
		goto p
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fJ {
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fK
	if fK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
p:
	if aX == 0 {
		goto q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fL {
		goto q
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fM
	if fM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	if aZ == 0 {
		goto r
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fN {
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fO
	if fO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	fP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fP {
		goto I
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fQ
	if fQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
I:
	br = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if br == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if bs == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= fV {
		a1 = az
		a2 = bo
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		a1 = az
		a2 = bo
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a1 = az
	a2 = bo
	goto h
E:
	if l2 < 2 {
		goto a2
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto i
aN:
	ci = l2
	goto aO
aS:
	gd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if gd == 0 {
		goto aT
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if ge == 0 {
		goto aU
	}
	co = ab + 4
	if co != 2 {
		aa = aa + 16
		ab = co
		goto aR
	}
	goto i
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 43823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3 + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 29282
	gf = m.G16
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, a3+106922, b)
	a = m.M
	goto k
aX:
	gl = m.Env.PyObject_GetAttr(m, w, ct)
	a = m.M
	T = gl
	goto aY
u:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	l = b4
	n = b5
	o = b6
	p = b7
	q = b8
	r = ca
	goto a
v:
	if aw == 0 {
		goto w
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fA {
		goto w
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fB
	if fB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if aq == 0 {
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto x
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	if ax == 0 {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fE {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	if fF != 0 {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	b4 = ar
	b5 = as
	b6 = at
	b7 = au
	b8 = av
	b9 = ax
	ca = ay
	goto u
J:
	fy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fy {
		goto K
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fz
	if fz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
K:
	aq = fp
	ar = fr
	as = fq
	at = fw
	au = fs
	av = ft
	aw = fu
	ax = fx
	ay = fv
	goto v
c:
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fn {
		goto L
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fo
	if fo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if I == 0 {
		aq = J
		ar = L
		as = K
		at = R
		au = N
		av = O
		aw = P
		ax = S
		ay = Q
		goto v
	}
	bn = I
	fp = J
	fq = K
	fr = L
	fs = N
	ft = O
	fu = P
	fv = Q
	fw = R
	fx = S
	goto J
l:
	H = 0
	if aR == H {
		aq = H
		ar = aQ
		as = aS
		at = H
		au = aT
		av = aU
		aw = aV
		ax = H
		ay = aW
		goto v
	}
	I = H
	J = H
	K = aS
	L = aQ
	B = aR
	N = aT
	O = aU
	P = aV
	Q = aW
	R = H
	S = H
	goto c
m:
	fl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fl {
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fm
	if fm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	aQ = bh
	aR = bi
	aS = bg
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	goto l
N:
	fk = 0
	ap = T
	bg = fk
	bh = fk
	bi = fh
	bj = h
	bk = fi
	bl = fj
	bm = g
	goto m
O:
	fg = 0
	fh = fg
	fi = 1359
	fj = fg
	goto N
aZ:
	cv = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[440])))
	bE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[441])))
	gn = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bE, gn)
	a = m.M
	if aA == 0 {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cw {
		U = aA
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cw + 1
	U = aA
P:
	cz = 0
	cA = Fn10199(m, T, U)
	a = m.M
	if cz <= cA {
		goto a6
	}
	fh = U
	fi = 1359
	fj = cz
	goto N
a5:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto a7
	}
	gp = m.G20
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cx, gq)
	a = m.M
	if gr == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cy = Fn10065(m, bE)
	a = m.M
	if cy == 0 {
		goto O
	}
	U = cy
	goto P
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if cA == 0 {
		goto a8
	}
	cF = 1360
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[442])))
	C = Fn10043(m, gt)
	a = m.M
	if C == 0 {
		goto S
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gv = m.G32
	if gu == gv {
		goto a9
	}
	aB = C
	cK = b + 60
	bH = 0
	cL = -2147483648
ba:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	aC = Fn10046(m, aB, cK, cL, cM)
	a = m.M
	Fn10029(m, bH)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cN {
		goto T
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO
	if cO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	if aC == 0 {
		goto S
	}
	a4 = 0
	Fn10099(m, aC, a4, a4, a4)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cP {
		y = a4
		z = h
		A = cF
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cQ
	ac = 0
	cR = 1360
	if cQ != 0 {
		l = ac
		n = ac
		o = ac
		p = h
		q = cR
		r = g
		goto a
	}
	b4 = ac
	b5 = ac
	b6 = ac
	b7 = h
	b8 = cR
	b9 = aC
	ca = g
	goto u
S:
	y = 0
	z = h
	A = cF
	goto b
a8:
	aD = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[443])))
	gy = m.Env.PyObject_HasAttrWithError(m, h, gx)
	a = m.M
	switch gy + 1 {
	case 0:
		l = aD
		n = aD
		o = aD
		p = h
		q = 1362
		r = g
		goto a
	case 1:
		e = h
		goto U
	default:
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cS + 1
bb:
	cT = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	cU = 0
	cV = m.Env.PyObject_VectorcallMethod(m, gA, b+56, int32(-2147483646), cU)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if cV != 0 {
		goto bc
	}
	fc = cU
	fd = 0
	fe = h
	ff = 1363
	goto a0
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cG + 1
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cH {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cH + 1
be:
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	aB = bF
	cK = b + 56
	bH = bG
	cL = 1
	goto ba
U:
	c0 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[440])))
	bI = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[445])))
	gC = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bI, gC)
	a = m.M
	if aE == 0 {
		goto bf
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		x = aE
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c1 + 1
	x = aE
X:
	gG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gH = m.G32
	if gG == gH {
		goto bg
	}
	aF = x
	c8 = b + 60
	ad = 0
	c9 = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	da = 0
	s = Fn10046(m, aF, c8, c9, da)
	a = m.M
	if ad == da {
		goto y
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	dd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	aG = 0
	if s == aG {
		b3 = aG
		goto z
	}
	gI = m.G26
	if s == gI {
		goto Z
	}
	gJ = m.G14
	if s == gJ {
		goto Z
	}
	gK = m.G5
	if s != gK {
		goto bi
	}
Z:
	gL = m.G26
	dh = base.B2i32(s == gL)
bj:
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < di {
		goto aa
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dj
	if dj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if dh != 0 {
		goto bk
	}
	gM = m.G1
	dk = 1366
	a5 = m.Env.PyObject_Repr(m, e)
	a = m.M
	if a5 == 0 {
		y = aG
		z = e
		A = dk
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[446])))
	gO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gP = m.G33
	if gO == gP {
		ae = a5
		goto bl
	}
	dl = Fn10165(m, a5, gN)
	a = m.M
	if dl == 0 {
		y = aG
		z = e
		A = dk
		goto b
	}
	ae = dl
bl:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[447])))
	aH = m.Env.PyUnicode_Concat(m, gR, ae)
	a = m.M
	if aH != 0 {
		goto bm
	}
	af = 0
	bn = ae
	fp = af
	fq = af
	fr = af
	fs = e
	ft = 1366
	fu = af
	fv = g
	fw = af
	fx = af
	goto J
bc:
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	e = cV
	goto U
z:
	y = b3
	z = e
	A = 1365
	goto b
bf:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bn
	}
	gD = m.G20
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c2, gE)
	a = m.M
	if gF == 0 {
		b3 = aD
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c3 = Fn10065(m, bI)
	a = m.M
	if c3 == 0 {
		b3 = aD
		goto z
	}
	x = c3
	goto X
bg:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c4 + 1
bo:
	c5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c5 + 1
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	aF = bJ
	c8 = b + 56
	ad = bK
	c9 = 2
	goto bh
A:
	dJ = 0
	bO = dJ
	bP = dJ
	bQ = a7
	bR = bN
	j = bO
	k = bP
	c = bQ
	W = bR
bq:
	if a9 != 0 {
		goto br
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g1 = m.G11
	dK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g0 != g1 {
		goto bs
	}
	if dK <= W {
		goto n
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g2+W<<2)))
	dL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dL < 1073741824 {
		dN = dL
		bU = bS
		goto ad
	}
	bV = bS
ae:
	f = bV
	d7 = W + 1
bt:
	if k == 0 {
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bu:
	if j == 0 {
		goto C
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto C
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G27
	hd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[448])))
	if ed != hc {
		goto bv
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW&1 == 0 {
		goto bw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		t = ai
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ee + 1
	t = ai
af:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	D = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[443])))
	hp = m.Env.PyObject_HasAttrWithError(m, f, ho)
	a = m.M
	switch hp + 1 {
	case 0:
		I = D
		J = D
		K = c
		L = f
		B = t
		N = e
		O = 1370
		P = i
		Q = d
		R = D
		S = D
		goto c
	case 1:
		goto bx
	default:
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = el + 1
by:
	em = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ak = m.Env.PyObject_VectorcallMethod(m, hr, b+56, int32(-2147483646), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	if ak != 0 {
		goto bz
	}
	E = 0
	F = 1371
	G = D
d:
	fb = 0
	I = fb
	J = E
	K = c
	L = f
	B = t
	N = e
	O = F
	P = i
	Q = d
	R = fb
	S = G
	goto c
bA:
	gZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gZ)+112))
	if dI != 0 {
		bN = -1
		i = a8
		a9 = dI
		goto A
	}
	aQ = 0
	aR = a7
	aS = dC
	aT = e
	aU = dB
	aV = a8
	aW = d
	goto l
ai:
	dH = 0
	aQ = dH
	aR = dD
	aS = dE
	aT = e
	aU = dF
	aV = dH
	aW = dG
	goto l
bi:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if df <= dg {
		dh = dg
		goto bj
	}
	dD = s
	dE = df
	dF = 1365
	dG = g
	goto ai
bk:
	d = m.Env.PySequence_List(m, g)
	a = m.M
	if d != 0 {
		goto bB
	}
	y = aG
	z = e
	A = 1368
	goto b
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto aj
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	gS = m.G34
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aI = Fn10046(m, gT, b+60, -2147483647, bL)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	dq = 1366
	if aI == 0 {
		y = bL
		z = e
		A = dq
		goto b
	}
	a6 = 0
	Fn10099(m, aI, a6, a6, a6)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dr {
		y = a6
		z = e
		A = dq
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ds
	V = 0
	dt = 1366
	if ds == V {
		b4 = V
		b5 = V
		b6 = V
		b7 = e
		b8 = dt
		b9 = aI
		ca = g
		goto u
	}
	l = V
	n = V
	o = V
	p = e
	q = dt
	r = g
	goto a
bB:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	gU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[432])))
	dw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dw {
		a7 = bM
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dw + 1
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[432])))
	a7 = gW
bC:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G11
	if dx == gX {
		goto bD
	}
	gY = m.G13
	if dx != gY {
		goto bE
	}
bD:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		bN = dy
		i = d
		a9 = dy
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
	dA = 0
	bN = dA
	i = d
	a9 = dA
	goto A
bE:
	dB = 1369
	dC = 0
	a8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if a8 != 0 {
		goto bA
	}
	dD = a7
	dE = dC
	dF = dB
	dG = d
	goto ai
am:
	E = 0
	F = 1375
	G = D
	goto d
f:
	E = aO
	F = aP
	G = 0
	goto d
bF:
	b1 = 1376
	Z = Fn10301(m, d, c)
	a = m.M
	if Z == 0 {
		aO = aL
		aP = b1
		goto f
	}
	hL = m.G1
	be = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if be == 0 {
		E = aL
		F = b1
		G = Z
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[446])))
	hN = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hO = m.G33
	if hN == hO {
		an = be
		goto bG
	}
	e2 = Fn10165(m, be, hM)
	a = m.M
	if e2 == 0 {
		E = aL
		F = b1
		G = Z
		goto d
	}
	an = e2
bG:
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e4
	if e4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[450])))
	aM = m.Env.PyUnicode_Concat(m, hQ, an)
	a = m.M
	if aM != 0 {
		goto bH
	}
	ap = an
	bg = c
	bh = f
	bi = t
	bj = e
	bk = 1376
	bl = i
	bm = d
	goto m
n:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto ao
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[451])))
	ag = m.Env.PyBytes_Join(m, g7, d)
	a = m.M
	if ag != 0 {
		goto bI
	}
	l = k
	n = j
	o = 0
	p = e
	q = 1378
	r = d
	goto a
br:
	dO = m.T0[a9].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dO != 0 {
		f = dO
		d7 = W
		goto bt
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto n
	}
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = Fn10090(m, dP, g4)
	a = m.M
	if g5 != 0 {
		goto bJ
	}
	aQ = k
	aR = c
	aS = j
	aT = e
	aU = 1369
	aV = i
	aW = d
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dN + 1
	bV = bU
	goto ae
bs:
	if dK <= W {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i+16+W<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dM {
		bV = bT
		goto ae
	}
	dN = dM
	bU = bT
	goto ad
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bI:
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[452])))
	ah = m.Env.PyNumber_Add(m, e, g9)
	a = m.M
	if ah == 0 {
		l = k
		n = j
		o = ag
		p = e
		q = 1379
		r = d
		goto a
	}
	ba = m.Env.PyNumber_Add(m, ah, ag)
	a = m.M
	if ba == 0 {
		bb = 0
		I = bb
		J = bb
		K = j
		L = k
		B = ah
		N = e
		O = 1379
		P = bb
		Q = d
		R = ag
		S = bb
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	bc = m.Env.PyObject_VectorcallMethod(m, hb, b+56, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	if bc == 0 {
		l = k
		n = j
		o = ag
		p = ba
		q = 1380
		r = d
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d1 {
		goto at
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d2
	if d2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	d3 = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		d6 = d3
		goto bL
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4 + 1
	d6 = d5
bL:
	az = b
	bo = d6
	aX = k
	aY = j
	aZ = ag
	bp = ba
	bq = d
	goto a1
g:
	if aj != 0 {
		t = aj
		goto af
	}
	bd = 0
	I = bd
	J = bd
	K = c
	L = f
	B = c
	N = e
	O = 1369
	P = i
	Q = d
	R = bd
	S = bd
	goto c
bM:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ef != 0 {
		goto bN
	}
	ei = eh
bO:
	hm = m.Env.PyLong_FromLong(m, ei+1)
	a = m.M
	aj = hm
	goto g
bv:
	hj = m.G25
	if ed != hj {
		goto bP
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_add(hZ, float64(1)))
	a = m.M
	aj = hk
	goto g
bw:
	ef = bW & 2
	eg = int32(uint32(bW) >> 3)
	if eg == 1 {
		goto bM
	}
	if eg != 2 {
		goto bQ
	}
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	f4 = hX<<30 | hY
	if ef != 0 {
		goto bR
	}
	f5 = f4
bS:
	he = m.Env.PyLong_FromLongLong(m, f5+1)
	a = m.M
	aj = he
	goto g
bQ:
	hf = m.G27
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	aj = hi
	goto g
bR:
	f5 = 0 - f4
	goto bS
bP:
	hl = m.Env.PyNumber_Add(m, c, ai)
	a = m.M
	aj = hl
	goto g
bN:
	ei = 0 - eh
	goto bO
e:
	eB = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[440])))
	bX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[454])))
	hx = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hw, bX, hx)
	a = m.M
	if aJ == 0 {
		goto bT
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		u = aJ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eC + 1
	u = aJ
au:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+52))
	eH = *(*int32)(unsafe.Add(a, uint32(eF)+56))
	if eH == 0 {
		goto av
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto av
	}
	hB = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	Y = hB
aw:
	bY = 1375
	if Y == 0 {
		E = u
		F = bY
		G = D
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hG = m.G32
	if hF == hG {
		goto bU
	}
	eN = -2147483647
	aK = u
	am = 0
	eO = b + 60
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	eP = 0
	v = Fn10046(m, aK, eO, eN, eP)
	a = m.M
	if am == eP {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		goto ax
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	aL = 0
	if v == aL {
		aO = aL
		aP = bY
		goto f
	}
	hH = m.G26
	if v == hH {
		goto az
	}
	hI = m.G14
	if v == hI {
		goto az
	}
	hJ = m.G5
	if v != hJ {
		goto bW
	}
az:
	hK = m.G26
	eZ = base.B2i32(v == hK)
bX:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aA
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	if eZ == 0 {
		bO = c
		bP = f
		bQ = t
		bR = d7
		j = bO
		k = bP
		c = bQ
		W = bR
		goto bq
	}
	goto bF
aB:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto e
bx:
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(er)+87)))
	if ht&1 == 0 {
		goto e
	}
	hu = m.G33
	if er != hu {
		goto bY
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		X = f
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = es + 1
	X = f
aC:
	al = m.Env.PyUnicode_AsASCIIString(m, X)
	a = m.M
	if al != 0 {
		goto bZ
	}
	ap = X
	bg = c
	bh = f
	bi = t
	bj = e
	bk = 1373
	bl = i
	bm = d
	goto m
bz:
	hs = m.Env.PyObject_SetItem(m, d, c, ak)
	a = m.M
	if !(0 <= hs) {
		ap = ak
		bg = c
		bh = f
		bi = t
		bj = e
		bk = 1371
		bl = i
		bm = d
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq == 0 {
		eA = ak
		goto aB
	}
	goto e
bY:
	et = m.Env.PyObject_Str(m, f)
	a = m.M
	if et != 0 {
		X = et
		goto aC
	}
	E = 0
	F = 1373
	G = D
	goto d
bZ:
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	ew = 0
	hv = m.Env.PyObject_SetItem(m, d, c, al)
	a = m.M
	if !(ew <= hv) {
		ex = 0
		I = al
		J = ew
		K = c
		L = f
		B = t
		N = e
		O = 1373
		P = i
		Q = d
		R = ex
		S = ex
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ez
	if ez != 0 {
		goto e
	}
	eA = al
	goto aB
bT:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b0
	}
	hy = m.G20
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_GivenExceptionMatches(m, eD, hz)
	a = m.M
	if hA == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eE = Fn10065(m, bX)
	a = m.M
	if eE == 0 {
		goto am
	}
	u = eE
	goto au
av:
	if eG == 0 {
		goto b1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if hC != 0 {
		hD = Fn10299(m, d, c)
		a = m.M
		Y = hD
		goto aw
	}
b1:
	hE = Fn10300(m, d, c)
	a = m.M
	Y = hE
	goto aw
bU:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eJ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eJ + 1
b2:
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eK {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eK + 1
b3:
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eN = 2
	aK = bZ
	am = b0
	eO = b + 56
	goto bV
bW:
	eW = 0
	eX = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if eW <= eX {
		eZ = eX
		goto bX
	}
	eY = 0
	I = v
	J = eY
	K = c
	L = f
	B = t
	N = e
	O = bY
	P = i
	Q = d
	R = eY
	S = eW
	goto c
bH:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aF
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	hR = m.G34
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	aN = Fn10046(m, hS, b+60, -2147483647, b2)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	bf = 1376
	if aN == 0 {
		aO = b2
		aP = bf
		goto f
	}
	ao = 0
	Fn10099(m, aN, ao, ao, ao)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e9 {
		aO = ao
		aP = bf
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa
	if fa != 0 {
		aO = ao
		aP = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	E = ao
	F = bf
	G = 0
	goto d
}
