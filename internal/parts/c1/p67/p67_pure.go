//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p66"
	"unsafe"
)

func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aK, b, d, aL, y, z, H, aM, aN, f, t, aO, aP, aQ, u int32
	var I, A, J, aR, B, aS, j, K, v, aT, aU, aV, L, N, O, aW int32
	var aX, aY, P, c, Q, aZ, C, a0, k, R, S, a1, a2, a3, T, e int32
	var a4, a5, D, E, U, V, W, X, g, l, Y, Z, a6, a7, aa, h int32
	var ab, ac, ad, ae, n, a8, a9, F, G, af, ag, ah, ai, o, i, aj int32
	var ak, w, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, p int32
	var ay, az, aA, aB, aC, q, x, aD, aE, aF, aG, aH, aI, aJ, r int32
	var ba int64
	_, _ = aQ, aV
	s = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == s {
		r = s
		goto c
	}
	aL = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 29267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106664
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+106044, b)
	a = m.M
b:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aJ = m.G1
	Fn277(m, aJ+29263, 934, aJ+2009)
	a = m.M
	r = s
c:
	m.G0 = b + 80
	return r
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		r = q
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = q
	goto c
a:
	aC = m.G1
	Fn277(m, aC+29263, 936, aC+2009)
	a = m.M
	q = 0
	goto d
f:
	Q = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, C, a0)
	a = m.M
	if k == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		e = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
	e = k
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G32
	if a4 == a5 {
		goto A
	}
	g = 0
	l = e
	Y = b + 68
	Z = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	aa = 0
	h = Fn261(m, l, Y, Z, aa)
	a = m.M
	if g == aa {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if h == 0 {
		goto h
	}
	n = m.Env.PyDict_Copy(m, d)
	a = m.M
	if n == 0 {
		p = h
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G32
	if a8 == a9 {
		goto C
	}
	o = c
	i = 0
	aj = b + 68
	ak = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	w = m.Env.PyObject_VectorcallDict(m, o, aj, ak, n)
	a = m.M
	if i == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if w == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		q = av
		goto d
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	q = ax
	goto d
E:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, O, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn278(m, B)
	a = m.M
	if P == 0 {
		goto a
	}
	c = P
	goto f
G:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
j:
	J = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if j == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	c = j
	goto f
k:
	if l2 != 1 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	A = u
	goto j
l:
	aM = m.G1
	aN = Fn411(m, l3, l1+l2<<2, b+64, d, b+60, l2, y, aM+29267, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto G
	}
	if l2 != 0 {
		A = f
		goto j
	}
	if f != 0 {
		A = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106664
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+106044, b+32)
	a = m.M
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
p:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if p == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
h:
	p = 0
	goto p
z:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto J
	}
	a1 = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, S, a2)
	a = m.M
	if a3 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	T = Fn278(m, C)
	a = m.M
	if T == 0 {
		goto h
	}
	e = T
	goto n
A:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
K:
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
L:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto v
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	g = E
	l = D
	Y = b + 64
	Z = 3
	goto B
C:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = af + 1
M:
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
N:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto w
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	o = F
	i = G
	aj = b + 64
	ak = 2
	goto D
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e4, b, bn, e5, ad, bo, aF, bp, aG, bq, aH, e6, e7, aI, br, aJ int32
	var bs, ae, e8, e9, fa, aK, fb, fc, bt, aL, aM, bu, fd, bv, bw, aN int32
	var A, B, fe, ff, fg, fh, bx, d, j, k, by, fi, bz, bA, fj, fk int32
	var bB, K, bC, bD, fl, bE, bF, bG, fm, bH, fn, bI, fo, fp, fq, fr int32
	var bJ, bK, fs, bL, bM, aO, bN, bO, ft, aP, fu, L, bP, bQ, fv, fw int32
	var fx, bR, aQ, N, bS, bT, bU, bV, bW, bX, fy, aR, fz, O, bY, bZ int32
	var fA, fB, fC, b0, aS, o, fD, fE, af, ag, b1, b2, b3, b4, C, b5 int32
	var P, b6, aT, b7, b8, b9, ca, cb, aU, cc, cd, ce, cf, cg, c, fF int32
	var ch, fG, ci, fH, fI, cj, ck, cl, fJ, fK, cm, fL, cn, fM, co, fN int32
	var fO, l, fP, cp, fQ, cq, fR, fS, cr, fT, fU, fV, fW, cs, ct, aV int32
	var ah, cu, cv, cw, cx, aW, fX, fY, cy, fZ, cz, f0, cA, f1, f2, n int32
	var aX, p, cB, aY, f3, f4, D, cC, cD, cE, aZ, f5, f6, f7, cF, cG int32
	var f8, cH, f9, cI, ga, gb, a0, gc, gd, ge, gf, cJ, a1, ai, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, a2, gg, gh, E, cS, cT, cU, cV, cW, gi int32
	var gj, Q, cX, cY, cZ, c0, a3, c1, c2, c3, c4, a4, gk, gl, F, c5 int32
	var c6, c7, c8, c9, da, db, dc, a5, dd, gm, de, gn, df, gp, gq, q int32
	var dg, gr, gs, r, dh, di, dj, dk, a6, gt, dl, gu, dm, gv, gw, dn int32
	var do, dp, dq, gx, gy, dr, ds, dt, du, a7, gz, gA, i, dv, dw, dx int32
	var R, dy, gB, gC, G, H, dz, dA, a8, a9, dB, dC, aj, s, S, ak int32
	var al, dD, dE, dF, dG, dH, T, gD, gE, gF, I, gG, gH, gI, ba, dI int32
	var gJ, dJ, gK, gL, e, gM, gN, gO, gP, dK, dL, dM, U, gQ, dN, gR int32
	var dO, gS, gT, t, gU, bb, gV, gW, dP, dQ, dR, dS, dT, am, gX, gY int32
	var gZ, dU, bc, g0, g1, g2, dV, dW, g3, dX, g4, dY, g5, g6, J, dZ int32
	var g7, g8, d0, d1, d2, d3, d4, d5, d6, g9, ha, hb, hc, hd, he, u int32
	var d7, hf, hg, d8, v, d9, ea, eb, hh, ec, hi, ed, hj, hk, ee, ef int32
	var eg, eh, ei, ej, hl, hm, ek, V, el, em, en, eo, an, hn, ho, hp int32
	var hq, hr, hs, bd, be, ep, eq, er, es, bf, bg, ht, hu, hv, w, x int32
	var y, hw, hx, hy, W, X, bh, bi, bj, et, eu, f, g, h, ev, ao int32
	var ap, aq, ar, as, at, ew, ex, Y, ey, ez, eA, eB, au, eC, eD, av int32
	var eE, eF, aw, eG, eH, ax, eI, eJ, ay, eK, eL, eM, eN, eO, eP, bk int32
	var Z, aa, eQ, eR, eS, eT, hz, az, bl, bm, eU, z, aA, eV, eW, aB int32
	var eX, eY, ab, aC, hA, hB, hC, aD, eZ, e0, aE, e1, e2, e3, ac int32
	var hD int64
	_, _ = fa, hC
	e4 = m.G0
	b = e4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5
	hD = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hD
	if l3 == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto e
	}
	if ad == 0 {
		goto C
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto D
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 12536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 29040
	e8 = m.G16
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, ae+106044, b)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e1 {
		goto j
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e2
	if e2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	e3 = m.G1
	Fn2591(m, e3+12514, 363, e3+2886)
	a = m.M
	ac = 0
g:
	m.G0 = b + 128
	return ac
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e0
	if e0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 12536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 29040
	hA = m.G16
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, aC+106044, b+32)
	a = m.M
	goto e
aA:
	ab = A + 2
	goto c
aB:
	ab = A + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
aC:
	fi = m.G5
	if j != fi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aE:
	bA = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bB = 0
	K = m.Env.PyObject_VectorcallMethod(m, fk, b+64, int32(-2147483646), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fl = m.G5
	if K != 0 {
		goto aF
	}
	f = bB
	g = fl
	h = 378
a:
	ev = 0
	ao = f
	ap = g
	aq = h
	ar = ev
	as = ev
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if at == 0 {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ex
	if ex != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	Y = ao
	ey = ap
	ez = ar
	eA = as
	eB = aq
aG:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eC {
		goto m
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eD
	if eD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eE {
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eF
	if eF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == 0 {
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eI {
		goto p
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eJ
	if eJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ay == 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eK {
		goto q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eL
	if eL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eM {
		goto r
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eN
	if eN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	eO = m.G1
	Fn2591(m, eO+12514, eB, eO+2886)
	a = m.M
	eP = 0
	bk = ey
	Z = ez
	aa = eA
aH:
	if Z == 0 {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto s
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto t
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	az = eP
	bl = bk
	bm = hz
aI:
	if 1073741823 < bm {
		z = az
		goto u
	}
	eU = bm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eU
	if eU != 0 {
		z = az
		goto u
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	z = az
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto v
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		ac = z
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eX {
		ac = z
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eY
	if eY != 0 {
		ac = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ac = z
	goto g
F:
	bt = (2 - l2) & 3
	if bt == 0 {
		aN = l2
		goto aJ
	}
	aL = l2
	aM = b + 56 + l2<<2
	bu = bt
aK:
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fd == 0 {
		ab = aL
		goto c
	}
	bv = aL + 1
	bw = bu + -1
	if bw != 0 {
		aL = bv
		aM = aM + 4
		bu = bw
		goto aK
	}
	aN = bv
aJ:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = aN
	B = b + 56 + aN<<2
aL:
	fe = *(*int32)(unsafe.Add(a, uint32(B)))
	if fe == 0 {
		ab = A
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ff != 0 {
		goto aM
	}
	ab = A + 1
	goto c
ax:
	aK = 0
	fb = m.G1
	fc = Fn2694(m, l3, bo, b+64, aK, b+56, l2, ad, fb+12536, aK)
	a = m.M
	if fc < aK {
		goto e
	}
	goto F
C:
	if l2 != 2 {
		goto az
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto h
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = 0
	e6 = m.G1
	e7 = Fn2694(m, l3, bo, b+64, aH, b+56, l2, ad, e6+12536, aH)
	a = m.M
	if e7 < aH {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto D
aM:
	fg = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fg == 0 {
		goto aA
	}
	fh = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if fh == 0 {
		goto aB
	}
	bx = A + 4
	if bx != 2 {
		A = bx
		B = B + 16
		goto aL
	}
	goto h
aD:
	bO = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[9])))
	aP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[10])))
	fu = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ft, aP, fu)
	a = m.M
	if L == 0 {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bP + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	N = L
aT:
	bS = m.Env.PyObject_IsInstance(m, j, N)
	a = m.M
	if bS != -1 {
		goto aU
	}
	cc = 0
	cd = 381
aV:
	ce = 0
	ao = cc
	ap = j
	aq = cd
	ar = ce
	as = ce
	goto k
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	fm = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[11])))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(fn)+76))
	if bI == bG {
		goto aW
	}
	fo = m.G5
	fp = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, d, bH, fo)
	a = m.M
	bJ = fp
aX:
	bK = 0
	fs = m.G5
	if bK <= bJ {
		goto aY
	}
	f = bK
	g = fs
	h = 379
	goto a
aW:
	fq = m.G5
	fr = m.Env.PyObject_SetAttr(m, d, bH, fq)
	a = m.M
	bJ = fr
	goto aX
aY:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		z = bL
		goto u
	}
	aO = m.G5
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN
	az = aO
	bl = aO
	bm = bN
	goto aI
H:
	f = eu
	g = c
	h = 388
	goto a
w:
	et = 0
	Y = et
	ey = bh
	ez = bi
	eA = et
	eB = bj
	goto aG
aR:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto I
	}
	fv = m.G20
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, bQ, fw)
	a = m.M
	if fx != 0 {
		goto aZ
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bh = j
	bi = bR
	bj = 381
	goto w
I:
	aQ = Fn2594(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	if aQ != 0 {
		N = aQ
		goto aT
	}
	bh = j
	bi = 0
	bj = 381
	goto w
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	fF = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[11])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if ci == 0 {
		goto a0
	}
	fH = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, d, ch, c)
	a = m.M
	cj = fH
a1:
	ck = 0
	if ck <= cj {
		goto a2
	}
	f = ck
	g = c
	h = 383
	goto a
a3:
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cf {
		goto K
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cg
	if cg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = aT
	goto J
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	if bS != bV {
		c = j
		goto J
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	bX = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[9])))
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[10])))
	fz = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aR, fz)
	a = m.M
	if O == bW {
		goto a4
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	o = O
a6:
	fD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fE = m.G32
	if fD == fE {
		goto a7
	}
	C = 0
	b5 = b + 68
	P = o
	b6 = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	aT = Fn2583(m, P, b5, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	if C == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aT != 0 {
		goto a3
	}
	aU = b9
N:
	cc = aU
	cd = 382
	goto aV
a4:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	fA = m.G20
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, bZ, fB)
	a = m.M
	if fC != 0 {
		goto a9
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b0
	aU = b0
	goto N
O:
	aS = Fn2594(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	if aS != 0 {
		o = aS
		goto a6
	}
	aU = 0
	goto N
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
a7:
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b1 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b1 + 1
ba:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	C = af
	b5 = b + 64
	P = ag
	b6 = 2
	goto a8
a0:
	fI = m.Env.PyObject_SetAttr(m, d, ch, c)
	a = m.M
	cj = fI
	goto a1
a2:
	cl = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[12])))
	cm = m.Env.PySequence_Contains(m, d, fK)
	a = m.M
	if !(cl <= cm) {
		f = cl
		g = c
		h = 384
		goto a
	}
	if cm != 0 {
		goto Q
	}
	fL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[13])))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if co == 0 {
		goto bc
	}
	fN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, d, cn)
	a = m.M
	l = fN
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto be
	}
	W = 0
	X = 385
i:
	bh = c
	bi = W
	bj = X
	goto w
Q:
	aW = 0
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[14])))
	cy = m.Env.PySequence_Contains(m, d, fY)
	a = m.M
	if aW <= cy {
		goto bf
	}
	f = aW
	g = c
	h = 386
	goto a
bc:
	fO = m.Env.PyObject_GetAttr(m, d, cn)
	a = m.M
	l = fO
	goto bd
be:
	fP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[15])))
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if cq == 0 {
		goto bg
	}
	fR = m.G1
	fS = m.Env.Py_EnterRecursiveCall(m, fR+14034)
	a = m.M
	if fS != 0 {
		goto R
	}
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, l, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		ah = cr
		goto S
	}
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT != 0 {
		goto R
	}
	fU = m.G1
	fV = m.G24
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+52899)
	a = m.M
R:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	f = cs
	g = c
	h = 385
	goto a
S:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto Q
bg:
	ct = 0
	aV = m.Env.PyObject_Call(m, l, cp, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	if aV != 0 {
		ah = aV
		goto S
	}
	f = ct
	g = c
	h = 385
	goto a
bf:
	if cy != 0 {
		goto bh
	}
	fZ = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[13])))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cA == 0 {
		goto bi
	}
	f1 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, d, cz)
	a = m.M
	n = f1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	aX = 387
	if n == 0 {
		f = aW
		g = c
		h = aX
		goto a
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	if p != 0 {
		goto bk
	}
	W = 0
	X = 388
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bl:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483647), a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto V
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	c8 = 391
	if F == c7 {
		f = a4
		g = c
		h = c8
		goto a
	}
	c9 = 0
	da = Fn2746(m, c, F)
	a = m.M
	if da < c9 {
		f = c9
		g = c
		h = c8
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto W
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	if da == a5 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bm:
	gm = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[17])))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if df == 0 {
		goto bn
	}
	gp = m.T0[df].(func(*base.Module, int32, int32) int32)(m, d, de)
	a = m.M
	q = gp
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	dg = 392
	if q != 0 {
		goto bp
	}
	W = 0
	X = dg
	goto i
Y:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
br:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, gh, b+64, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto Z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = 390
	if E == cU {
		f = a2
		g = c
		h = cV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	cW = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, gj, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto aa
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	if Q == a3 {
		f = a3
		g = c
		h = cV
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto d
	}
	c3 = Q
	goto Y
bi:
	f2 = m.Env.PyObject_GetAttr(m, d, cz)
	a = m.M
	n = f2
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bs:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	if D == cE {
		eu = aY
		goto H
	}
	aZ = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[7])))
	f7 = m.Env.PyDict_SetItem(m, p, f6, D)
	a = m.M
	if f7 < aZ {
		eu = aZ
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	f8 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[19])))
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f9)+64))
	if cI == 0 {
		goto bt
	}
	ga = m.G1
	gb = m.Env.Py_EnterRecursiveCall(m, ga+14034)
	a = m.M
	if gb != 0 {
		goto y
	}
	a0 = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, n, cH, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a0 == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	ai = a0
bv:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP == 0 {
		c3 = ai
		goto Y
	}
	goto d
bt:
	a1 = m.Env.PyObject_Call(m, n, cH, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	if a1 == 0 {
		f = aZ
		g = c
		h = aX
		goto a
	}
	ai = a1
	goto bv
y:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	f = cJ
	g = c
	h = aX
	goto a
bu:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc != 0 {
		goto y
	}
	gd = m.G1
	ge = m.G24
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.Env.PyErr_SetString(m, gf, gd+52899)
	a = m.M
	goto y
X:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[20])))
	dr = m.Env.PySequence_Contains(m, d, gy)
	a = m.M
	if 0 <= dr {
		goto bw
	}
	ds = 0
	ao = ds
	ap = c
	aq = 393
	ar = ds
	as = a5
	goto k
bn:
	gq = m.Env.PyObject_GetAttr(m, d, de)
	a = m.M
	q = gq
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, gs, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if r == a6 {
		W = a6
		X = dg
		goto i
	}
	gt = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[17])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gu)+76))
	if dm == 0 {
		goto bx
	}
	gv = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, d, dl, r)
	a = m.M
	dn = gv
by:
	do = 0
	if do <= dn {
		goto bz
	}
	f = do
	g = c
	h = 392
	goto a
bx:
	gw = m.Env.PyObject_SetAttr(m, d, dl, r)
	a = m.M
	dn = gw
	goto by
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto ai
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto X
bw:
	dt = 0
	if dr != 0 {
		bd = dt
		be = dt
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bA:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, gA, b+64, int32(-2147483647), a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if i != 0 {
		goto bB
	}
	W = a7
	X = 394
	goto i
b:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2714(m, R, hw, hx, hy)
	a = m.M
	ao = w
	ap = c
	aq = x
	ar = i
	as = y
	goto k
A:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2714(m, U, ht, hu, hv)
	a = m.M
	w = bf
	x = bg
	y = e
	goto b
z:
	ep = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < eq {
		es = ep
		goto bC
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = eq + 1
	es = er
bC:
	eP = es
	bk = c
	Z = be
	aa = bd
	goto aH
bB:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, R, b+108, b+104, b+100)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dy + 1
bD:
	gB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gC = m.G32
	if gB == gC {
		goto bE
	}
	aj = b + 68
	s = i
	S = dx
	ak = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	al = Fn2583(m, s, aj, ak)
	a = m.M
	Fn2567(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	if al == dF {
		goto bF
	}
	dG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dG {
		goto al
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dH
	if dH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	gD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn2567(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	gE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2567(m, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	gF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2567(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	bd = T
	be = i
	goto z
bE:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	a8 = 2
	a9 = b + 64
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		aj = a9
		s = H
		S = G
		ak = a8
		goto B
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		aj = a9
		s = H
		S = G
		ak = a8
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aj = a9
	s = H
	S = G
	ak = a8
	goto B
bF:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	gG = m.G16
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = Fn2713(m, R, gH)
	a = m.M
	if gI == 0 {
		w = I
		x = 396
		y = 0
		goto b
	}
	ba = m.G1
	Fn2591(m, ba+12514, 396, ba+2886)
	a = m.M
	Fn2705(m, R, b+120, b+116, b+124)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[17])))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dJ == 0 {
		goto bI
	}
	gK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	e = gK
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	if e != 0 {
		goto bK
	}
	w = I
	x = 401
	y = 0
	goto b
bI:
	gL = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	e = gL
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gM = m.G26
	if e == gM {
		goto am
	}
	gN = m.G14
	if e == gN {
		goto am
	}
	gO = m.G5
	if e != gO {
		goto bL
	}
am:
	gP = m.G26
	dM = base.B2i32(e == gP)
bM:
	if dM != 0 {
		goto bN
	}
	u = e
an:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d8 = 0
	v = m.Env.PyObject_VectorcallMethod(m, hg, b+64, int32(-2147483646), d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eb = 407
	if v != 0 {
		goto bP
	}
	w = d8
	x = eb
	y = u
	goto b
bL:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dK <= dL {
		dM = dL
		goto bM
	}
	w = dK
	x = 402
	y = e
	goto b
bN:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, U, b+96, b+92, b+88)
	a = m.M
	gQ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[23])))
	gR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if dO == 0 {
		goto bQ
	}
	gS = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, e, dN)
	a = m.M
	t = gS
bR:
	if t != 0 {
		goto bS
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dU = gU
bT:
	Fn2567(m, dU)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	Fn2567(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	g0 = m.G56
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = Fn2713(m, U, g1)
	a = m.M
	if g2 != 0 {
		goto bU
	}
	bf = bc
	bg = 404
	goto A
bQ:
	gT = m.Env.PyObject_GetAttr(m, e, dN)
	a = m.M
	t = gT
	goto bR
bS:
	bb = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[24])))
	dP = Fn2627(m, t, gW, bb)
	a = m.M
	if dP == bb {
		dU = bb
		goto bT
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto ap
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		goto aq
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	gX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2567(m, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	gY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2567(m, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2567(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	u = dP
	goto an
bU:
	dV = m.G1
	Fn2591(m, dV+12514, 404, dV+2886)
	a = m.M
	Fn2705(m, U, b+84, b+112, b+80)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dW + 1
bV:
	g3 = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[25])))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dY == 0 {
		goto bW
	}
	g5 = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, c, dX)
	a = m.M
	J = g5
bX:
	dZ = 406
	if J != 0 {
		goto bY
	}
	bf = e
	bg = dZ
	goto A
bW:
	g6 = m.Env.PyObject_GetAttr(m, c, dX)
	a = m.M
	J = g6
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d0 = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483646), int32(0))
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	d3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	if d0 == 0 {
		bf = 0
		bg = dZ
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2567(m, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn2567(m, ha)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn2567(m, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	he = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2714(m, U, hc, hd, he)
	a = m.M
	u = d0
	goto an
bP:
	hh = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[17])))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if ed == 0 {
		goto bZ
	}
	hj = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, d, ec, v)
	a = m.M
	ee = hj
b0:
	ef = 0
	if ef <= ee {
		goto b1
	}
	w = ef
	x = eb
	y = u
	goto b
bZ:
	hk = m.Env.PyObject_SetAttr(m, d, ec, v)
	a = m.M
	ee = hk
	goto b0
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ei + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ej = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ek = 0
	V = m.Env.PyObject_VectorcallMethod(m, hm, b+64, int32(-2147483645), ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto av
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if V == 0 {
		w = ek
		x = 408
		y = u
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < en {
		goto aw
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eo
	if eo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	hn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2567(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ho = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2567(m, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	hp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2567(m, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	hq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2714(m, R, hq, hr, hs)
	a = m.M
	bd = u
	be = i
	goto z
}
func Fn2809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hz, b, b5, hA, bG, dj, b6, dk, b7, dl, b8, dm, b9, dn, ca, hB int32
	var hC, cb, do, cc, dp, cd, dq, ce, dr, bH, hD, hE, hF, cf, hG, hH int32
	var ds, dt, cg, du, ch, hI, dv, dw, ci, av, aw, hJ, hK, hL, hM, dx int32
	var dy, c, u, dz, dA, dB, aG, cj, hN, hO, r, dC, dD, hP, aH, hQ int32
	var hR, ck, hS, hT, hU, dE, B, dF, hV, hW, hX, hY, hZ, cl, dG, dH int32
	var dI, h0, aI, dJ, dK, dL, bI, h1, h2, q, dM, dN, S, dO, x, dP int32
	var dQ, dR, dS, dT, dU, h3, ax, dV, h4, h5, dW, E, dX, dY, cm, dZ int32
	var h6, h7, d0, h8, h9, ia, ib, ay, d1, ic, id, aJ, d2, d3, cn, d4 int32
	var d5, d6, y, az, aA, aB, aC, j, k, e, co, cp, cq, cr, cs, ct int32
	var f, ie, d7, ig, d8, ih, ii, s, d9, ij, ik, ea, eb, ec, bJ, il int32
	var ed, ee, cu, im, cv, bK, bL, bM, ef, bN, h, aK, eg, l, v, n int32
	var in, io, eh, ip, cw, ei, cx, ej, cy, ek, cz, el, em, iq, ir, is int32
	var en, eo, it, cA, ep, iu, z, iv, eq, er, iw, ix, T, iy, iz, cB int32
	var cC, es, et, eu, ev, U, ew, aD, ex, iA, V, ey, o, ez, eA, eB int32
	var eC, eD, eE, eF, eG, cD, eH, eI, eJ, iB, eK, iC, eL, iD, iE, eM int32
	var iF, eN, iG, eO, iH, iI, F, iJ, eP, iK, eQ, iL, iM, eR, eS, eT int32
	var eU, G, eV, iN, iO, eW, iP, eX, iQ, iR, eY, eZ, e0, e1, e2, W int32
	var iS, e3, iT, e4, iU, iV, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, C, iW, fg, iX, fh, iY, iZ, fi, i0, i1, aE, fj, i2, i3, i4 int32
	var fk, fl, i5, fm, fn, i6, i7, bO, fo, fp, fq, fr, fs, ft, fu, fv int32
	var cE, cF, cG, cH, X, Y, p, aF, fw, i8, i9, fx, fy, bP, fz, ja int32
	var fA, cI, fB, fC, aL, jb, jc, jd, je, cJ, fD, fE, fF, jf, jg, jh int32
	var bQ, fG, cK, fH, cL, fI, fJ, aM, aN, fK, fL, t, fM, fN, ji, cM int32
	var Z, aO, fO, jj, jk, fP, fQ, fR, fS, fT, i, d, fU, fV, fW, fX int32
	var fY, fZ, jl, jm, A, f0, f1, f2, f3, f4, f5, jn, jo, w, f6, cN int32
	var f7, f8, f9, jp, jq, jr, js, cO, ga, gb, cP, gc, gd, ge, g, gf int32
	var gg, gh, bR, gi, jt, ju, gj, gk, gl, bS, gm, jv, jw, gn, gp, gq int32
	var gr, gs, gt, bT, gu, gv, gw, jx, gx, gy, jy, jz, jA, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, gz, c4, c5, c6, c7 int32
	var c8, gA, gB, gC, gD, gE, gF, gG, gH, bU, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, gI, gJ, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, gK, gL int32
	var H, I, J, K, L, N, O, P, Q, R, c9, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, gM, gN, al, am, an, ao, ap, aq, ar, as int32
	var at, au, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var da, db, dc, dd, de, df, dg, dh, di, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, g2, bw, bx, D, by, bz, bA, bB, bV, bC, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, bW, hh, hi, bX, hj, hk int32
	var bY, hl, hm, bZ, hn, ho, bD, b0, jB, jC, jD, b1, hp, hq, b2, hr int32
	var hs, b3, ht, hu, b4, hv, hw, hx, bE, bF int32
	var hy, jE, jF int64
	_, _, _, _, _, _ = hF, ib, je, jh, jA, jD
	hz = m.G0
	b = hz - 176
	m.G0 = b
	hy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hy
	b5 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hA
	jE = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jF
	if l3 == 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto h
	}
	if bG == 0 {
		goto S
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aQ
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH + 8591
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH + 29040
	hD = m.G16
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, bH+106044, b+64)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b2 == 0 {
		goto t
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hr {
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hs
	if hs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b3 == 0 {
		goto u
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ht {
		goto u
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hu
	if hu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b4 == 0 {
		goto v
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hv {
		goto v
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hw
	if hw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
v:
	hx = m.G1
	Fn2591(m, hx+8568, 1147, hx+2886)
	a = m.M
	bE = b
	bF = 0
j:
	m.G0 = bE + 176
	return bF
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b1 == 0 {
		goto i
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hp {
		goto i
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hq
	if hq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b0 + 8591
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0 + 29040
	jB = m.G16
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, b0+106044, b+96)
	a = m.M
	goto h
aT:
	bD = aw + 2
	goto c
aU:
	bD = aw + 3
	goto c
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	u = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dz + 1
aV:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	r = m.Env.PyObject_VectorcallMethod(m, hO, b+128, int32(-2147483647), cj)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if r != 0 {
		goto aX
	}
	az = cj
	aA = 1148
	aB = u
	aC = 0
d:
	co = 0
	cp = az
	cq = aA
	cr = aB
	cs = aC
X:
	cY = co
	cZ = 0
	c0 = cp
	c1 = cq
	c2 = cr
	c3 = cs
Y:
	gz = 0
	bn = cY
	bo = gz
	bp = b
	bq = cZ
	br = gz
	bs = c0
	bt = c1
	bu = c2
	bv = c3
l:
	g2 = m.G1
	Fn2591(m, g2+8568, bt, g2+2886)
	a = m.M
	bw = bn
	bx = bo
	D = bp
	by = bq
	bz = br
	bA = 0
	bB = bs
	bV = bu
	bC = bv
aY:
	if bB == 0 {
		goto w
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g3 {
		goto w
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g4
	if g4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto x
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if bw == 0 {
		goto y
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g7 {
		goto y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g8
	if g8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
y:
	if by == 0 {
		goto z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g9 {
		goto z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ha
	if ha != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
z:
	if bz == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hb {
		goto A
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hc
	if hc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
A:
	if bx == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
B:
	hf = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hf {
		goto Z
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hg
	if hg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(D)+160))
	if bW == 0 {
		goto C
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hh {
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hi
	if hi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
C:
	bX = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if bX == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	bY = *(*int32)(unsafe.Add(a, uint32(D)+168))
	if bY == 0 {
		goto E
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hl {
		goto E
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hm
	if hm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bZ == 0 {
		bE = D
		bF = bA
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hn {
		bE = D
		bF = bA
		goto j
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ho
	if ho != 0 {
		bE = D
		bF = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bE = D
	bF = bA
	goto j
aa:
	ds = 0
	dt = (ds - l2) & 3
	if dt == ds {
		ci = l2
		goto aZ
	}
	cg = b + 160 + l2<<2
	du = dt
	ch = l2
a0:
	hI = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hI == 0 {
		bD = ch
		goto c
	}
	dv = ch + 1
	dw = du + -1
	if dw != 0 {
		cg = cg + 4
		du = dw
		ch = dv
		goto a0
	}
	ci = dv
aZ:
	if uint32(l2+-1) < 3 {
		goto k
	}
	av = b + 160 + ci<<2
	aw = ci
a1:
	hJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if hJ == 0 {
		bD = aw
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if hK != 0 {
		goto a2
	}
	bD = aw + 1
	goto c
aQ:
	cf = 0
	hG = m.G1
	hH = Fn2694(m, l3, dj, b+128, cf, b+160, l2, bG, hG+8591, cf)
	a = m.M
	if hH < cf {
		goto h
	}
	goto aa
S:
	if l2 != 4 {
		goto aS
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < do {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = do + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dp + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dq + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dr + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	goto k
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dn + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = 0
	hB = m.G1
	hC = Fn2694(m, l3, dj, b+128, ca, b+160, l2, bG, hB+8591, ca)
	a = m.M
	if hC < ca {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto aa
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dm + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	goto T
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b7
	goto U
aR:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dk {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dk + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	goto V
a2:
	hL = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if hL == 0 {
		goto aT
	}
	hM = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if hM == 0 {
		goto aU
	}
	dx = 4
	dy = aw + dx
	if dy != dx {
		av = av + 16
		aw = dy
		goto a1
	}
	goto k
F:
	bn = dh
	bo = di
	bp = db
	bq = da
	br = dc
	bs = dd
	bt = de
	bu = df
	bv = dg
	goto l
ab:
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	da = gS
	db = gT
	dc = gU
	dd = gV
	de = gW
	df = gX
	dg = gY
	dh = g0
	di = g1
	goto F
m:
	if ar == 0 {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gO {
		goto G
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gP
	if gP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if as == 0 {
		da = al
		db = b
		dc = am
		dd = an
		de = ao
		df = ap
		dg = aq
		dh = at
		di = au
		goto F
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gQ {
		da = al
		db = b
		dc = am
		dd = an
		de = ao
		df = ap
		dg = aq
		dh = at
		di = au
		goto F
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gR
	if gR != 0 {
		bn = at
		bo = au
		bp = b
		bq = al
		br = am
		bs = an
		bt = ao
		bu = ap
		bv = aq
		goto l
	}
	gS = al
	gT = b
	gU = am
	gV = an
	gW = ao
	gX = ap
	gY = aq
	gZ = as
	g0 = at
	g1 = au
	goto ab
H:
	gM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gM {
		al = bc
		am = bd
		an = bf
		ao = bg
		ap = bh
		aq = bi
		ar = bj
		as = bk
		at = bl
		au = bm
		goto m
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gN
	if gN != 0 {
		al = bc
		am = bd
		an = bf
		ao = bg
		ap = bh
		aq = bi
		ar = bj
		as = bk
		at = bl
		au = bm
		goto m
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	al = bc
	am = bd
	an = bf
	ao = bg
	ap = bh
	aq = bi
	ar = bj
	as = bk
	at = bl
	au = bm
	goto m
a:
	c9 = 0
	if J == c9 {
		al = H
		am = I
		an = K
		ao = L
		ap = N
		aq = O
		ar = P
		as = Q
		at = R
		au = c9
		goto m
	}
	bc = H
	bd = I
	be = J
	bf = K
	bg = L
	bh = N
	bi = O
	bj = P
	bk = Q
	bl = R
	bm = c9
	goto H
e:
	gK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gK {
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = ag
		O = ah
		P = ai
		Q = aj
		R = ak
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gL
	if gL != 0 {
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = ag
		O = ah
		P = ai
		Q = aj
		R = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = ab
	I = ac
	J = ad
	K = ae
	L = af
	N = ag
	O = ah
	P = ai
	Q = aj
	R = ak
	goto a
n:
	if a1 == 0 {
		H = a2
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a8
		P = a9
		Q = ba
		R = bb
		goto a
	}
	aa = a1
	ab = a2
	ac = a3
	ad = a4
	ae = a5
	af = a6
	ag = a7
	ah = a8
	ai = a9
	aj = ba
	ak = bb
	goto e
I:
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gI {
		a1 = aP
		a2 = aQ
		a3 = aS
		a4 = aT
		a5 = aU
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gJ
	if gJ != 0 {
		a1 = aP
		a2 = aQ
		a3 = aS
		a4 = aT
		a5 = aU
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	a1 = aP
	a2 = aQ
	a3 = aS
	a4 = aT
	a5 = aU
	a6 = aV
	a7 = aW
	a8 = aX
	a9 = aY
	ba = aZ
	bb = a0
	goto n
ac:
	bU = 0
	aP = bU
	aQ = gA
	aR = gB
	aS = gC
	aT = bU
	aU = gD
	aV = gE
	aW = gF
	aX = gG
	aY = bU
	aZ = bU
	a0 = gH
	goto I
J:
	c8 = 0
	gA = c8
	gB = c4
	gC = c8
	gD = c5
	gE = c6
	gF = u
	gG = c7
	gH = c8
	goto ac
bb:
	ct = 0
	f = m.Env.PyList_New(m, ct)
	a = m.M
	if f != 0 {
		goto bc
	}
	cY = 0
	cZ = ct
	c0 = j
	c1 = 1155
	c2 = k
	c3 = e
	goto Y
ad:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto bb
	}
	co = 0
	cp = j
	cq = 1154
	cr = k
	cs = 0
	goto X
aX:
	hP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[30])))
	hQ = m.G5
	if aH != hQ {
		goto bd
	}
	hR = m.G5
	if r != hR {
		goto o
	}
	aI = 1
p:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if aI != 0 {
		goto be
	}
	j = 0
	k = u
	goto ad
bf:
	h0 = m.Env.PyUnicode_Equal(m, r, aH)
	a = m.M
	aI = base.B2i32(h0 != 0)
	goto p
o:
	dE = 1148
	B = m.Env.PyObject_RichCompare(m, r, aH, int32(2))
	a = m.M
	if B != 0 {
		goto bg
	}
	dF = 0
	c4 = r
	c5 = dF
	c6 = dE
	c7 = dF
	goto J
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hS = m.G25
	if ck == hS {
		goto o
	}
	hT = m.G27
	if ck != hT {
		goto bh
	}
	if r != aH {
		goto o
	}
	aI = 1
	goto p
bh:
	hU = m.G33
	if ck != hU {
		goto o
	}
	if r != aH {
		goto bf
	}
	aI = 1
	goto p
bg:
	hV = m.G26
	if B == hV {
		goto af
	}
	hW = m.G14
	if B == hW {
		goto af
	}
	hX = m.G5
	if B != hX {
		goto bi
	}
af:
	hY = m.G26
	cl = base.B2i32(B == hY)
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dI = 0
	if dI <= cl {
		aI = cl
		goto p
	}
	c4 = r
	c5 = 0
	c6 = dE
	c7 = dI
	goto J
bi:
	hZ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cl = hZ
	goto bj
be:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
bk:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	q = m.Env.PyObject_VectorcallMethod(m, h2, b+128, int32(-2147483647), bI)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto ah
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	if dN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if q == 0 {
		az = 0
		aA = 1149
		aB = u
		aC = bI
		goto d
	}
	S = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if S == 0 {
		az = q
		aA = 1150
		aB = u
		aC = bI
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dO {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aG
	x = m.Env.PyNumber_Add(m, u, S)
	a = m.M
	if x == 0 {
		c4 = S
		c5 = q
		c6 = 1150
		c7 = 0
		goto J
	}
	dP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto aj
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	dT = 0
	dU = m.Env.PySequence_Contains(m, x, q)
	a = m.M
	if !(dT <= dU) {
		az = q
		aA = 1151
		aB = x
		aC = dT
		goto d
	}
	if dU != 1 {
		j = q
		k = x
		goto ad
	}
	h3 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[32])))
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	dW = 0
	E = m.Env.PyObject_VectorcallMethod(m, h5, b+128, int32(-2147483645), dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dX {
		goto ak
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY
	if dY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ak:
	cm = 1152
	if E == 0 {
		az = q
		aA = cm
		aB = x
		aC = dW
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h6 = m.G33
	if dZ == h6 {
		goto bn
	}
	h7 = m.G5
	if E != h7 {
		d0 = m.G1
		h8 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d0 + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = h8
		h9 = m.G16
		ia = *(*int32)(unsafe.Add(a, uint32(h9)))
		ib = m.Env.PyErr_Format(m, ia, d0+28805, b+48)
		a = m.M
		ay = 0
		H = ay
		I = ay
		J = E
		K = q
		L = 1152
		N = x
		O = ay
		P = ay
		Q = ay
		R = ay
		goto a
	}
bn:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	ic = m.G34
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aJ = Fn2583(m, id, b+132, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	if aJ == 0 {
		az = q
		aA = cm
		aB = x
		aC = d1
		goto d
	}
	cn = 0
	Fn2626(m, aJ, cn, cn)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(d4 <= 1073741823) {
		co = cn
		cp = q
		cq = cm
		cr = x
		cs = 0
		goto X
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	d6 = 1152
	y = 0
	if d5 != 0 {
		bn = y
		bo = y
		bp = b
		bq = y
		br = y
		bs = q
		bt = d6
		bu = x
		bv = y
		goto l
	}
	gS = y
	gT = b
	gU = y
	gV = q
	gW = d6
	gX = x
	gY = y
	gZ = aJ
	g0 = y
	g1 = y
	goto ab
bc:
	ie = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[34])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if d8 == 0 {
		goto bo
	}
	ih = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	s = ih
bp:
	if s != 0 {
		goto bq
	}
	cY = f
	cZ = ct
	c0 = j
	c1 = 1156
	c2 = k
	c3 = e
	goto Y
bo:
	ii = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	s = ii
	goto bp
bq:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ij = m.G11
	if d9 == ij {
		goto br
	}
	ik = m.G13
	if d9 != ik {
		goto bs
	}
br:
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if ea <= 1073741823 {
		goto bt
	}
	bN = 0
	h = s
	aK = 0
K:
	eg = 0
	l = eg
	v = bN
	n = eg
f:
	if aK != 0 {
		goto bu
	}
	in = *(*int32)(unsafe.Add(a, uint32(h)+4))
	io = m.G11
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if in != io {
		goto bv
	}
	if eh <= v {
		goto q
	}
	ip = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(ip+v<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ei < 1073741824 {
		cy = cw
		ek = ei
		goto am
	}
	cz = cw
an:
	p = cz
	aF = v + 1
bw:
	fw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i8 = m.G13
	if fw == i8 {
		goto bx
	}
	i9 = m.G11
	if fw != i9 {
		goto by
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fx != 2 {
		aL = fx
		goto ao
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fz {
		fA = fy
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fz + 1
	ja = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fA = ja
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if fB <= 1073741823 {
		cL = cI
		fI = bP
		fJ = fB
		goto ap
	}
	aM = cI
	aN = bP
aq:
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		i = aM
		d = aN
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL == 0 {
		fR = p
		fS = aM
		fT = aN
		goto ar
	}
	i = aM
	d = aN
r:
	if l == 0 {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fU {
		goto L
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fV
	if fV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if n == 0 {
		goto M
	}
	fW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fW {
		goto M
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fX
	if fX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
bA:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fZ
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	A = m.Env.PyObject_VectorcallMethod(m, jm, b+128, int32(-2147483647), fZ)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto as
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	f2 = 1157
	f3 = 0
	if A == f3 {
		bT = f2
		goto N
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f4 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = f4 + 1
bB:
	f5 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	w = m.Env.PyObject_VectorcallMethod(m, jo, b+128, int32(-2147483646), int32(0))
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f6 {
		goto O
	}
	cN = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		f8 = cN
		goto bC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f7 {
		goto O
	}
	f8 = f7
bC:
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if w == 0 {
		bT = f2
		goto N
	}
	jp = m.G26
	if w == jp {
		goto at
	}
	jq = m.G14
	if w == jq {
		goto at
	}
	jr = m.G5
	if w != jr {
		goto bD
	}
at:
	js = m.G26
	gc = base.B2i32(w == js)
bE:
	gd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if gc == 0 {
		goto bF
	}
	if g != 0 {
		goto bG
	}
	bT = 1158
N:
	H = d
	I = i
	J = h
	K = j
	L = bT
	N = k
	O = e
	P = f3
	Q = 0
	R = f
	goto a
av:
	if 1073741823 < cv {
		bN = bK
		h = bL
		aK = bM
		goto K
	}
	ef = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		bN = bK
		h = bL
		aK = bM
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bN = bK
	h = bL
	aK = bM
	goto K
bs:
	bJ = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bJ != 0 {
		goto bH
	}
	ee = 0
bI:
	cu = 0
	aa = s
	ab = cu
	ac = cu
	ad = ee
	ae = j
	af = 1156
	ag = k
	ah = e
	ai = 0
	aj = cu
	ak = f
	goto e
bt:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	ec = 0
	cv = eb
	bK = ec
	bL = s
	bM = ec
	goto av
bJ:
	im = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = im
	bK = -1
	bL = bJ
	bM = ed
	goto av
bH:
	il = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if ed != 0 {
		goto bJ
	}
	ee = bJ
	goto bI
P:
	aa = p
	ab = l
	ac = n
	ad = h
	ae = j
	af = cW
	ag = k
	ah = e
	ai = cX
	aj = 0
	ak = f
	goto e
aw:
	cV = 0
	if cR == cV {
		a1 = cQ
		a2 = l
		a3 = n
		a4 = cS
		a5 = j
		a6 = cT
		a7 = k
		a8 = e
		a9 = cU
		ba = cV
		bb = f
		goto n
	}
	aP = cQ
	aQ = l
	aR = cR
	aS = n
	aT = cS
	aU = j
	aV = cT
	aW = k
	aX = e
	aY = cU
	aZ = cV
	a0 = f
	goto I
ax:
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	jx = Fn2729(m)
	a = m.M
	if jx != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gu
	gx = m.G1
	if Z != 0 {
		goto bL
	}
	gy = 29040
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gx + gy
	jy = m.G34
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, gx+55209, b+32)
	a = m.M
bK:
	cQ = 0
	cR = Z
	cS = h
	cT = 1156
	cU = 0
	goto aw
b:
	bn = f
	bo = X
	bp = b
	bq = l
	br = n
	bs = j
	bt = Y
	bu = k
	bv = e
	goto l
Q:
	bc = l
	bd = n
	be = cF
	bf = j
	bg = cG
	bh = k
	bi = e
	bj = 0
	bk = cH
	bl = f
	bm = cE
	goto H
g:
	iW = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[34])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iX)+76))
	if fh == 0 {
		goto bN
	}
	iY = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, e)
	a = m.M
	fi = iY
bO:
	if 0 <= fi {
		goto bP
	}
	X = C
	Y = 1169
	goto b
az:
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
	C = fe
	goto g
bQ:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		C = 0
		goto g
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	fd = 0
	if fc != 0 {
		C = fd
		goto g
	}
	fe = fd
	ff = W
	goto az
aA:
	fa = 0
	bc = l
	bd = n
	be = e7
	bf = j
	bg = e8
	bh = k
	bi = e
	bj = fa
	bk = fa
	bl = f
	bm = e9
	goto H
q:
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		goto aB
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	it = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if it == 0 {
		goto bR
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ep {
		z = cA
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ep + 1
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = iu
bS:
	iv = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[38])))
	er = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if er == 0 {
		goto bT
	}
	iw = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	T = iw
bU:
	if T != 0 {
		goto bV
	}
	gA = l
	gB = z
	gC = n
	gD = j
	gE = 1163
	gF = k
	gG = e
	gH = f
	goto ac
bu:
	el = m.T0[aK].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if el != 0 {
		p = el
		aF = v
		goto bw
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto q
	}
	iq = m.G15
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn2615(m, em, ir)
	a = m.M
	if is != 0 {
		goto bW
	}
	e7 = h
	e8 = 1156
	e9 = 0
	goto aA
am:
	*(*int32)(unsafe.Add(a, uint32(cy))) = ek + 1
	cz = cy
	goto an
bv:
	if eh <= v {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h+16+v<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ej {
		cz = cx
		goto an
	}
	cy = cx
	ek = ej
	goto am
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bR:
	e2 = 0
	W = m.Env.PyList_New(m, e2)
	a = m.M
	if W != 0 {
		goto bX
	}
	X = e2
	Y = 1168
	goto b
bT:
	ix = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	T = ix
	goto bU
bV:
	iy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iz = m.G32
	if iy == iz {
		goto bY
	}
	U = 0
	ew = -2147483648
	aD = z
	ex = b + 132
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	iA = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[39])))
	if V == 0 {
		eH = U
		eI = aD
		eJ = T
		goto b0
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ey + 1
b1:
	o = m.Env.PyObject_Vectorcall(m, aD, ex, ew, V)
	a = m.M
	if U == 0 {
		goto R
	}
	ez = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	eB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto aD
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	eF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aE:
	if o != 0 {
		goto b2
	}
	cD = 0
	eH = cD
	eI = cD
	eJ = cD
b0:
	cQ = eH
	cR = eI
	cS = 0
	cT = 1163
	cU = eJ
	goto aw
bY:
	cB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	es = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < es {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = es + 1
b3:
	et = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < et {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = et + 1
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eu {
		goto aF
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ev
	if ev != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	U = cC
	ew = 1
	aD = cB
	ex = b + 128
	goto bZ
b2:
	iB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[34])))
	iC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iC)+76))
	if eL == 0 {
		goto b5
	}
	iD = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, o, eK, f)
	a = m.M
	eM = iD
b6:
	if 0 <= eM {
		goto b7
	}
	X = o
	Y = 1164
	goto b
b5:
	iE = m.Env.PyObject_SetAttr(m, o, eK, f)
	a = m.M
	eM = iE
	goto b6
b7:
	iF = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[17])))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eO == 0 {
		goto b8
	}
	iH = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	F = iH
b9:
	if F != 0 {
		goto ca
	}
	X = o
	Y = 1165
	goto b
b8:
	iI = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	F = iI
	goto b9
ca:
	iJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[17])))
	iK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iK)+76))
	if eQ == 0 {
		goto cb
	}
	iL = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, o, eP, F)
	a = m.M
	eR = iL
cc:
	eS = 0
	if eS <= eR {
		goto cd
	}
	cE = o
	cF = F
	cG = 1165
	cH = eS
	goto Q
cb:
	iM = m.Env.PyObject_SetAttr(m, o, eP, F)
	a = m.M
	eR = iM
	goto cc
cd:
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eT {
		goto aG
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eU
	if eU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	if G == 0 {
		X = o
		Y = 1166
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eV + 1
ce:
	iN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(iN))) = o
	iO = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[17])))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iP)+76))
	if eX == 0 {
		goto cf
	}
	iQ = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, c, eW, G)
	a = m.M
	eY = iQ
cg:
	eZ = 0
	if eZ <= eY {
		goto ch
	}
	cE = o
	cF = G
	cG = 1166
	cH = eZ
	goto Q
cf:
	iR = m.Env.PyObject_SetAttr(m, c, eW, G)
	a = m.M
	eY = iR
	goto cg
ch:
	e0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e0 {
		C = o
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e1
	if e1 == 0 {
		fe = o
		ff = G
		goto az
	}
	C = o
	goto g
bX:
	iS = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[17])))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(iT)+76))
	if e4 == 0 {
		goto ci
	}
	iU = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, e3, W)
	a = m.M
	e5 = iU
cj:
	e6 = 0
	if e6 <= e5 {
		goto bQ
	}
	e7 = W
	e8 = 1168
	e9 = e6
	goto aA
ci:
	iV = m.Env.PyObject_SetAttr(m, c, e3, W)
	a = m.M
	e5 = iV
	goto cj
bN:
	iZ = m.Env.PyObject_SetAttr(m, c, fg, e)
	a = m.M
	fi = iZ
	goto bO
bP:
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[40])))
	aE = m.Env.PyNumber_Add(m, i1, aG)
	a = m.M
	if aE == 0 {
		X = C
		Y = 1170
		goto b
	}
	fj = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[14])))
	i4 = m.Env.PyObject_SetItem(m, c, i3, aE)
	a = m.M
	if !(fj <= i4) {
		cE = C
		cF = aE
		cG = 1170
		cH = fj
		goto Q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fk {
		goto aH
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fl
	if fl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aH:
	i5 = m.G5
	if dB == i5 {
		goto s
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dB
	fn = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bO = m.Env.PyObject_VectorcallMethod(m, i7, b+128, int32(-2147483645), int32(0))
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if bO != 0 {
		goto cl
	}
	X = C
	Y = 1172
	goto b
s:
	fs = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		fv = fs
		goto cm
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	fv = fu
cm:
	bw = f
	bx = C
	D = b
	by = l
	bz = n
	bA = fv
	bB = j
	bV = k
	bC = e
	goto aY
cl:
	fq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fq {
		goto s
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fr
	if fr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto s
ar:
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	i = fS
	d = fT
	goto r
cn:
	fM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fM {
		goto aJ
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aJ:
	ji = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	Z = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if Z != 0 {
		goto co
	}
	gu = 0
	goto ax
aK:
	cW = 1156
	cX = 0
	goto P
by:
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto cn
	}
	goto aK
ap:
	*(*int32)(unsafe.Add(a, uint32(cL))) = fJ + 1
	aM = cL
	aN = fI
	goto aq
cp:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fG {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fG + 1
cq:
	cK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741824 <= fH {
		aM = cK
		aN = bQ
		goto aq
	}
	cL = cK
	fI = bQ
	fJ = fH
	goto ap
ao:
	if aL < 3 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jb = m.G1
	jc = m.G34
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_Format(m, jd, jb+106128, b)
	a = m.M
	goto aK
bx:
	fC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fC == 2 {
		goto cp
	}
	aL = fC
	goto ao
cr:
	cJ = 0
	fD = 1156
	if aL < cJ {
		cW = fD
		cX = cJ
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	fE = m.G1
	if aL == 1 {
		goto cs
	}
	fF = 29040
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fE + fF
	jf = m.G34
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, fE+55209, b+16)
	a = m.M
	cW = fD
	cX = cJ
	goto P
cs:
	fF = 106664
	goto ct
co:
	aO = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aO == 0 {
		gu = 1
		goto ax
	}
	fO = 0
	jj = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	jk = Fn2728(m, jj, 2)
	a = m.M
	if !(fO <= jk) {
		aP = fO
		aQ = l
		aR = Z
		aS = n
		aT = h
		aU = j
		aV = 1156
		aW = k
		aX = e
		aY = aO
		aZ = t
		a0 = f
		goto I
	}
	fP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fP {
		i = aO
		d = Z
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fQ
	if fQ != 0 {
		i = aO
		d = Z
		goto r
	}
	fR = t
	fS = aO
	fT = Z
	goto ar
bD:
	cO = 0
	ga = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cO <= ga {
		gc = ga
		goto bE
	}
	gb = 1157
	cP = 0
	if w == cP {
		H = d
		I = i
		J = h
		K = j
		L = gb
		N = k
		O = e
		P = cP
		Q = cO
		R = f
		goto a
	}
	aa = w
	ab = d
	ac = i
	ad = h
	ae = j
	af = gb
	ag = k
	ah = e
	ai = cP
	aj = cO
	ak = f
	goto e
aL:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = d
	v = aF
	n = i
	goto f
aM:
	gs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gs {
		l = d
		v = aF
		n = i
		goto f
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gt
	if gt != 0 {
		l = d
		v = aF
		n = i
		goto f
	}
	goto aL
aN:
	gr = 0
	aa = g
	ab = d
	ac = i
	ad = h
	ae = j
	af = gq
	ag = k
	ah = e
	ai = gr
	aj = gr
	ak = f
	goto e
bF:
	if g != 0 {
		goto cu
	}
	bT = 1160
	goto N
bG:
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gf {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gf + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	gg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gg {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gg + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	gh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gh <= bR {
		goto aO
	}
	if bR <= gh>>1 {
		goto aO
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gi {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gi + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bR + 1
	jt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(jt+bR<<2))) = g
	goto aM
aO:
	ju = m.Env.PyList_Append(m, f, g)
	a = m.M
	if ju != -1 {
		goto aM
	}
	gq = 1158
	goto aN
cu:
	gj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gj {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gj + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	gk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gk + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	gl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gl <= bS {
		goto aP
	}
	if bS <= gl>>1 {
		goto aP
	}
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gm + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bS + 1
	jv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jv+bS<<2))) = g
cB:
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gn {
		l = d
		v = aF
		n = i
		goto f
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gp
	if gp != 0 {
		l = d
		v = aF
		n = i
		goto f
	}
	goto aL
aP:
	jw = m.Env.PyList_Append(m, e, g)
	a = m.M
	if jw != -1 {
		goto cB
	}
	gq = 1160
	goto aN
bL:
	gy = 106664
	goto bM
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gN, b, cJ, gO, br, bs, cK, bt, cL, gP, gQ, cM, gR, aD, cN, bu int32
	var gS, aE, gT, gU, gV, aF, cO, cP, aG, cQ, bv, bw, cR, gW, aH, cS int32
	var d, r, bx, cT, cU, gX, gY, cV, cW, aI, cX, gZ, cY, aJ, cZ, c0 int32
	var I, g0, c1, c2, c3, g1, g2, g3, aK, c4, c5, c6, c7, V, c8, g4 int32
	var g5, g6, g7, by, c9, bz, da, g8, g9, ha, aL, db, aM, dc, dd, h int32
	var hb, de, hc, bA, W, aN, hd, df, he, hf, X, dg, dh, hg, aO, aP int32
	var Y, c, f, di, hh, hi, dj, J, dk, dl, hj, dm, dn, hk, hl, hm int32
	var hn, ho, do, dp, dq, bB, dr, Z, hp, bC, y, hq, ds, bD, dt, bE int32
	var du, hr, bF, n, o, dv, dw, hs, ht, z, dx, dy, hu, dz, dA, hv int32
	var bG, dB, hw, hx, A, dC, hy, bH, hz, aa, dD, dE, hA, hB, hC, bI int32
	var hD, dF, ab, hE, dG, hF, bJ, bK, B, s, hG, dH, hH, hI, hJ, hK int32
	var hL, bL, hM, dI, bM, dJ, hN, dK, bN, dL, hO, hP, bO, hQ, hR, hS int32
	var bP, hT, dM, dN, hU, K, dO, hV, e, ac, dP, dQ, dR, hW, hX, ad int32
	var ae, dS, dT, bQ, bR, dU, dV, C, aQ, af, aR, aS, dW, dX, hY, aT int32
	var dY, dZ, ag, i, d0, hZ, h0, d1, L, d2, d3, h1, bS, d4, bT, aU int32
	var h2, h3, h4, h5, d5, p, d6, aV, h6, h7, h8, h9, d7, t, bU, ia int32
	var ib, d8, ic, id, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bV, ej int32
	var ek, el, bW, em, en, bX, eo, ep, eq, er, es, et, eu, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, ev, D, ie, ew, ig, ex, ih, ii, j, ij, bY int32
	var ey, ez, eA, eB, eC, ik, il, N, ah, eD, eE, bZ, b0, eF, eG, a4 int32
	var E, u, a5, k, eH, eI, eJ, eK, eL, im, in, io, ip, iq, ir, eM int32
	var eN, eO, eP, eQ, is, b1, eR, it, iu, a6, eS, eT, g, eU, eV, iv int32
	var b2, iw, ai, eW, eX, ix, iy, iz, iA, iB, eY, eZ, q, iC, e0, iD int32
	var e1, iE, iF, l, iG, e2, e3, e4, iH, iI, a7, a8, e5, e6, e7, e8 int32
	var aj, O, e9, fa, iJ, iK, F, fb, fc, b3, fd, fe, iL, ff, fg, iM int32
	var fh, ak, iN, iO, iP, b4, iQ, G, iR, al, iS, iT, iU, b5, iV, H int32
	var b6, iW, iX, fi, iY, iZ, i0, b7, b8, b9, ca, fj, fk, cb, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, a9, fy, fz, fA, fB int32
	var fC, fD, fE, cc, fF, fG, fH, cd, ce, cf, am, an, ao, ap, aq, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, cg, ch, ci, cj, ck, i1, fQ, fR, fS int32
	var fT, fU, fV, fW, cl, cm, cn, co, cp, cq, cr, cs, ct, fX, ba, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, cu, i2, i3, cv, f7, i4, i5, i6 int32
	var f8, ar, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, f9, ga, cG, cH, cI, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, as, v, at, au, av, aw, ax int32
	var ay, az, w, bm, gp, gq, bn, gr, gs, bo, gt, gu, gv, gw, i7, P int32
	var x, Q, aA, R, S, T, U, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, bp, gJ, gK, bq, gL, gM, aB, aC int32
	var i8 int64
	_, _, _, _, _, _ = gV, g0, g3, g6, ha, i6
	gN = m.G0
	b = gN - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cJ = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gO
	i8 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i8
	if l3 == 0 {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto j
	}
	if br == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 44323
	g0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	c1 = I + 7696
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	if l2 < 1 {
		goto aR
	}
	c2 = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	if l2 < 1 {
		goto aT
	}
	c3 = I + 29040
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, I+106044, b)
	a = m.M
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
k:
	c6 = m.G1
	Fn3061(m, c6+44311, 72, c6+1860)
	a = m.M
	aB = b
	aC = 0
c:
	m.G0 = aB + 160
	return aC
l:
	if T == 0 {
		goto m
	}
	gx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gx {
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gy
	if gy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	if Q == 0 {
		goto n
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto n
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	gB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gB {
		goto o
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gC
	if gC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	gD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gD {
		goto p
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gE
	if gE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if R == 0 {
		goto q
	}
	gF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gF {
		goto q
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gG
	if gG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	gH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gH {
		goto S
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gI
	if gI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
S:
	bp = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if bp == 0 {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gJ {
		goto r
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gK
	if gK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+108))
	if bq == 0 {
		aB = x
		aC = S
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gL {
		aB = x
		aC = S
		goto c
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gM
	if gM != 0 {
		aB = x
		aC = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aB = x
	aC = S
	goto c
a:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if bm == 0 {
		goto s
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gp {
		goto s
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gq
	if gq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(v)+152))
	if bn == 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gr {
		goto t
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gs
	if gs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
t:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+148))
	if bo == 0 {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gt {
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gu
	if gu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gv {
		goto v
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gw
	if gw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	i7 = m.G1
	Fn3061(m, i7+44311, ay, aw)
	a = m.M
	P = as
	x = v
	Q = at
	aA = au
	R = av
	S = 0
	T = ax
	U = az
	goto l
T:
	gn = 0
	as = gh
	v = b
	at = gi
	au = d
	av = gn
	aw = gj
	ax = gk
	ay = gl
	az = gm
	w = gn
	goto a
U:
	gh = gc
	gi = gd
	gj = ge
	gk = gf
	gl = gg
	gm = 0
	goto T
w:
	gb = 0
	gc = gb
	gd = gb
	ge = cG
	gf = cH
	gg = cI
	goto U
V:
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f9 {
		as = bc
		v = bd
		at = be
		au = bf
		av = bg
		aw = bh
		ax = bi
		ay = bj
		az = bk
		w = bl
		goto a
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ga
	if ga != 0 {
		as = bc
		v = bd
		at = be
		au = bf
		av = bg
		aw = bh
		ax = bi
		ay = bj
		az = bk
		w = bl
		goto a
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	as = bc
	v = bd
	at = be
	au = bf
	av = bg
	aw = bh
	ax = bi
	ay = bj
	az = bk
	w = bl
	goto a
W:
	if cw == 0 {
		as = cx
		v = b
		at = cy
		au = cz
		av = cA
		aw = cB
		ax = cC
		ay = cD
		az = cE
		w = cF
		goto a
	}
	bb = cw
	bc = cx
	bd = b
	be = cy
	bf = cz
	bg = cA
	bh = cB
	bi = cC
	bj = cD
	bk = cE
	bl = cF
	goto V
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f5 {
		goto Y
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cu
	i2 = m.G1
	i3 = Fn3163(m)
	a = m.M
	if i3 == cu {
		goto aV
	}
	f8 = i2 + 1860
aW:
	ar = 0
	cw = W
	cx = ar
	cy = ar
	cz = d
	cA = ar
	cB = f8
	cC = ar
	cD = 85
	cE = ar
	cF = cu
	goto W
d:
	di = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dj = 0
	J = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483646), dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	hj = m.G1
	if J != 0 {
		goto aX
	}
	gc = dj
	gd = f
	ge = hj + 1860
	gf = c
	gg = 87
	goto U
x:
	if 1073741823 < aP {
		c = aO
		f = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
	c = aO
	f = Y
	goto d
aY:
	hc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(hc)+112))
	W = m.T0[bA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W != 0 {
		goto aZ
	}
	f4 = 0
	goto X
aa:
	cG = de
	cH = 0
	cI = 85
	goto w
a0:
	h = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	hb = m.G1
	if h != 0 {
		goto aY
	}
	de = hb + 1860
	goto aa
a1:
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	db = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < db {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = db + 1
a2:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dc {
		c = aL
		f = aM
		goto d
	}
	dd = dc + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd
	aO = aL
	aP = dd
	Y = aM
	goto x
ab:
	if V < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c8 = m.G1
	g4 = m.G34
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, c8+106128, b+32)
	a = m.M
	de = c8 + 1860
	goto aa
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c7 == 2 {
		goto a1
	}
	V = c7
	goto ab
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a5:
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gX = m.G13
	if cU == gX {
		goto a4
	}
	gY = m.G11
	if cU != gY {
		goto a0
	}
	cV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cV != 2 {
		V = cV
		goto ab
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cX {
		cY = cW
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cX + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cY = gZ
a6:
	aJ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cZ {
		c = aI
		f = aJ
		goto d
	}
	c0 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c0
	aO = aI
	aP = c0
	Y = aJ
	goto x
P:
	switch l2 + -1 {
	case 0:
		bv = 0
		goto ac
	case 1:
		goto a7
	default:
		goto aO
	}
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cP
	if cP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto b
Q:
	gP = m.G1
	gQ = Fn3150(m, l3, l1+l2<<2, b+112, b+104, l2, br, gP+44323)
	a = m.M
	if gQ < 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cM != 0 {
		bu = cM
		goto a8
	}
	gR = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[46])))
	cN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cN {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	bu = aD
a8:
	if l2 != 0 {
		d = bu
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gS != 0 {
		d = bu
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 44323
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 106664
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aE+106044, b+80)
	a = m.M
	goto j
R:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	goto Q
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cK + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	goto R
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cR + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	if bv != 0 {
		d = bv
		goto e
	}
	gW = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[46])))
	cS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cS + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	d = aH
	goto e
a7:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cQ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	bv = aG
	goto ac
aP:
	c1 = I + 8377
	goto aQ
aR:
	c2 = 1
	goto aS
aT:
	c3 = I + 106664
	goto aU
a3:
	g7 = m.G1
	by = 0
	c9 = 85
	if !(by <= V) {
		cG = g7 + 1860
		cH = by
		cI = c9
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	bz = m.G1
	if V == 1 {
		goto bf
	}
	da = 29040
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + da
	g8 = m.G34
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, bz+55209, b+48)
	a = m.M
	cG = bz + 1860
	cH = by
	cI = c9
	goto w
bf:
	da = 106664
	goto bg
aZ:
	aN = m.T0[bA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	if aN == 0 {
		f4 = 1
		goto X
	}
	hd = m.G1
	df = 0
	he = m.T0[bA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hf = Fn3159(m, he, 2)
	a = m.M
	if !(df <= hf) {
		X = 0
		bb = W
		bc = X
		bd = b
		be = X
		bf = d
		bg = X
		bh = hd + 1860
		bi = df
		bj = 85
		bk = X
		bl = X
		goto V
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = W
	aP = hg
	Y = aN
	goto x
aX:
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		goto ae
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hk = m.G26
	if c == hk {
		goto af
	}
	hl = m.G14
	if c == hl {
		goto af
	}
	hm = m.G5
	if c != hm {
		goto bh
	}
af:
	hn = m.G26
	dq = base.B2i32(c == hn)
bi:
	if dq == 0 {
		goto bj
	}
	bB = b + 116
	if J != 0 {
		goto bk
	}
	dr = 87
bl:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	bC = hp
bm:
	y = *(*int32)(unsafe.Add(a, uint32(bC)))
	if y == 0 {
		goto bn
	}
	hq = m.G5
	if y != hq {
		goto bo
	}
bn:
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if ds != 0 {
		bC = ds
		goto bm
	}
	bD = 0
	bF = bD
	n = bD
	o = bD
bp:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
bq:
	dw = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	z = m.Env.PyObject_VectorcallMethod(m, ht, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ag
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	hu = m.G1
	if z == 0 {
		goto br
	}
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		goto ah
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hv = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[47])))
	dB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dB {
		A = bG
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dB + 1
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[47])))
	A = hx
bs:
	dC = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[48])))
	bH = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[49])))
	hz = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bH, hz)
	a = m.M
	if aa == 0 {
		goto bt
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	D = aa
bv:
	ie = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[50])))
	ig = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if ex == 0 {
		goto bw
	}
	ih = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, D, ew)
	a = m.M
	j = ih
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	ij = m.G1
	bY = 100
	if j != 0 {
		goto by
	}
	ey = ij + 1860
	ez = bY
bz:
	cd = ey
	ce = ez
	cf = 0
ai:
	am = A
	an = cd
	ao = ce
	ap = cf
	aq = 0
f:
	fI = 0
	fJ = fI
	fK = am
	fL = an
	fM = ao
	fN = fI
	fO = ap
	fP = aq
bA:
	cl = fJ
	cm = d
	cn = fK
	co = fL
	cp = c
	cq = fM
	cr = fN
	cs = fO
	ct = fP
aj:
	fX = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bF
	if ba == 0 {
		goto y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fY {
		goto y
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fZ
	if fZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f0 {
		goto z
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f1
	if f1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if o == 0 {
		goto A
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f2 {
		goto A
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f3
	if f3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	cw = ct
	cx = cl
	cy = f
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	goto W
bh:
	ho = m.G1
	do = 0
	dp = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if do <= dp {
		dq = dp
		goto bi
	}
	gh = 0
	gi = f
	gj = ho + 1860
	gk = c
	gl = 88
	gm = do
	goto T
ak:
	fW = 0
	cl = fW
	cm = d
	cn = fQ
	co = fR
	cp = fS
	cq = fT
	cr = fW
	cs = fU
	ct = fV
	goto aj
B:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(cg))) = ck
	i1 = m.G1
	fQ = ch
	fR = i1 + 1860
	fS = ci
	fT = cj
	fU = ck
	fV = ck
	goto ak
al:
	am = g
	an = fF
	ao = fG
	ap = fH
	aq = 0
	goto f
C:
	fQ = g
	fR = cc
	fS = F
	fT = 103
	fU = b3
	fV = 0
	goto ak
am:
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bF
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fy
	if a9 == fy {
		goto D
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fz {
		goto D
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA
	if fA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	if n == 0 {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fC
	if fC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	P = fr
	x = b
	Q = f
	aA = fs
	R = fw
	S = ft
	T = fu
	U = fv
	goto l
by:
	eA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eC
	ik = *(*int32)(unsafe.Add(a, uint32(j)+4))
	il = m.G32
	if ik == il {
		goto bB
	}
	a4 = -2147483647
	E = j
	u = eC
	a5 = bB
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	k = Fn3059(m, E, a5, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	if u == 0 {
		goto H
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto H
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		goto ao
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eL
	im = m.G1
	if k != 0 {
		goto bC
	}
	cd = im + 1860
	ce = bY
	cf = eL
	goto ai
g:
	ev = 0
	am = ev
	an = a1
	ao = a2
	ap = a3
	aq = ev
	goto f
ap:
	a1 = bK
	a2 = bJ
	a3 = ab
	goto g
h:
	cl = ag
	cm = i
	cn = d1
	co = aW
	cp = c
	cq = aX
	cr = aY
	cs = aZ
	ct = a0
	goto aj
aq:
	eu = 0
	aW = et
	aX = bT
	aY = L
	aZ = eu
	a0 = eu
	goto h
ar:
	aW = es
	aX = bT
	aY = L
	aZ = 0
	a0 = p
	goto h
I:
	fr = ag
	fs = i
	ft = ee
	fu = c
	fv = L
	fw = el
	goto am
bj:
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eq + 1
bD:
	er = 0
	P = er
	x = b
	Q = f
	aA = d
	R = 0
	S = f
	T = c
	U = er
	goto l
bk:
	dr = 0
	goto bl
bo:
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dt + 1
bE:
	bE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < du {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = du + 1
bF:
	hr = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	bF = y
	n = bE
	o = hr
	goto bp
br:
	dF = 90
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	hE = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	hF = m.G51
	if dG != 0 {
		goto bG
	}
	a1 = hE + 1860
	a2 = dF
	a3 = ab
	goto g
bt:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto as
	}
	hA = m.G20
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dE, hB)
	a = m.M
	if hC != 0 {
		goto bH
	}
	cg = b + 152
	ch = A
	ci = c
	cj = 100
	goto B
as:
	bI = Fn3064(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
	hD = m.G1
	if bI != 0 {
		D = bI
		goto bv
	}
	ey = hD + 1860
	ez = 100
	goto bz
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bG:
	if z != 0 {
		goto bI
	}
	bJ = 90
bJ:
	if z != 0 {
		goto bK
	}
	bK = hu + 1860
bL:
	B = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	s = *(*int32)(unsafe.Add(a, uint32(hF)))
	if B == s {
		goto J
	}
	hG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if dH&67108864 == 0 {
		goto bM
	}
	hH = Fn3151(m, B, s)
	a = m.M
	bO = hH
at:
	if bO == 0 {
		goto ap
	}
J:
	hQ = m.G1
	Fn3061(m, hQ+44311, bJ, bK)
	a = m.M
	Fn3160(m, Z, b+148, b+152, b+156)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+87)))
	if hS&16 != 0 {
		goto bN
	}
	ag = 0
	i = d
K:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d0 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	d1 = 0
	L = m.Env.PyObject_VectorcallMethod(m, h0, b+112, int32(-2147483646), d1)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d2 {
		goto au
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d3
	if d3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	h1 = m.G1
	if L != 0 {
		goto bP
	}
	bS = 0
	aW = h1 + 1860
	aX = 96
	aY = bS
	aZ = bS
	a0 = bS
	goto h
bI:
	bJ = dr
	goto bJ
bK:
	bK = 0
	goto bL
bM:
	hI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+84))
	if -1 < hJ {
		goto i
	}
	if -1 < dH {
		goto i
	}
	hK = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if hK&1073741824 == 0 {
		goto i
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if hL&64 == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bL == 0 {
		goto bQ
	}
	hM = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if 1 <= dI {
		goto bR
	}
	a1 = hM + 1860
	a2 = dF
	a3 = ab
	goto g
i:
	hP = m.Env.PyErr_GivenExceptionMatches(m, B, s)
	a = m.M
	bO = hP
	goto at
bQ:
	bN = B
bS:
	if bN == 0 {
		goto bT
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if dL != s {
		bN = dL
		goto bS
	}
	goto J
bR:
	bM = bL + 16
	dJ = dI
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if hN == s {
		goto J
	}
	dK = dJ + -1
	if dK != 0 {
		bM = bM + 4
		dJ = dK
		goto bU
	}
	goto ap
bT:
	hO = m.G23
	bO = base.B2i32(s == hO)
	goto at
bN:
	bP = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hT
	dM = 94
	dN = 0
	hU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
	K = Fn3056(m, hU, b+112, 1)
	a = m.M
	if K == 0 {
		a1 = bP + 1860
		a2 = dM
		a3 = dN
		goto g
	}
	dO = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[52])))
	e = Fn3057(m, K, hV)
	a = m.M
	if e == 0 {
		am = 0
		an = dO + 1860
		ao = dM
		ap = dN
		aq = K
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
	if ac == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto av
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dR + 1
bV:
	hW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hX = m.G32
	if hW == hX {
		goto bW
	}
	C = e
	aQ = -2147483647
	af = 0
	aR = bB
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	aS = Fn3059(m, C, aR, aQ)
	a = m.M
	Fn3045(m, af)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dW {
		goto aw
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	hY = m.G1
	if aS != 0 {
		goto bX
	}
	aT = 0
	fJ = e
	fK = aT
	fL = hY + 1860
	fM = 95
	fN = aT
	fO = aT
	fP = aT
	goto bA
bW:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dS {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dS + 1
bY:
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dT {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dT + 1
bZ:
	bQ = 2
	bR = b + 112
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		C = ad
		aQ = bQ
		af = ae
		aR = bR
		goto M
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		C = ad
		aQ = bQ
		af = ae
		aR = bR
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = ad
	aQ = bQ
	af = ae
	aR = bR
	goto M
bX:
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		ag = e
		i = aS
		goto K
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		ag = e
		i = aS
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = e
	i = aS
	goto K
bP:
	d4 = m.G1
	bT = 97
	aU = m.Env.PyObject_Str(m, L)
	a = m.M
	if aU == 0 {
		et = d4 + 1860
		goto aq
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[54])))
	h3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	h4 = m.G33
	if h3 == h4 {
		p = aU
		goto ax
	}
	h5 = m.G1
	d5 = Fn3161(m, aU, h2)
	a = m.M
	if d5 != 0 {
		p = d5
		goto ax
	}
	et = h5 + 1860
	goto aq
ax:
	d6 = m.G1
	aV = m.Env.PyObject_Str(m, f)
	a = m.M
	if aV == 0 {
		es = d6 + 1860
		goto ar
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[54])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	h8 = m.G33
	if h7 == h8 {
		t = aV
		goto ay
	}
	h9 = m.G1
	d7 = Fn3161(m, aV, h6)
	a = m.M
	if d7 != 0 {
		t = d7
		goto ay
	}
	es = h9 + 1860
	goto ar
ay:
	bU = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	ic = *(*int32)(unsafe.Add(a, uint32(p)+8))
	id = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ea = 25
	eb = 31
	ec = 2
	ed = 7
	ee = Fn3162(m, b+112, 4, ic+id+3, d9<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d9)>>(uint(ec)%32))&ed|(d8<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d8)>>(uint(ec)%32))&ed))
	a = m.M
	if ee == 0 {
		aW = bU + 1860
		aX = bT
		aY = L
		aZ = t
		a0 = p
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	eh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eh {
		goto aA
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ei
	if ei != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ej = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ej {
		goto aB
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ek
	if ek != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aB:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = el
	bW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	em = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < em {
		goto aC
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = en
	if en != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eo = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto I
bw:
	ii = m.Env.PyObject_GetAttr(m, D, ew)
	a = m.M
	j = ii
	goto bx
bB:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eE + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	bZ = 2
	b0 = b + 112
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		a4 = bZ
		E = N
		u = ah
		a5 = b0
		goto G
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eG
	if eG != 0 {
		a4 = bZ
		E = N
		u = ah
		a5 = b0
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a4 = bZ
	E = N
	u = ah
	a5 = b0
	goto G
bC:
	in = m.G26
	if k == in {
		goto aD
	}
	io = m.G14
	if k == io {
		goto aD
	}
	ip = m.G5
	if k != ip {
		goto b2
	}
aD:
	iq = m.G26
	eO = base.B2i32(k == iq)
b3:
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if eO != 0 {
		goto b4
	}
	g = A
N:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eU
	eV = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[48])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[57])))
	iw = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, iv, b2, iw)
	a = m.M
	if ai == eU {
		goto b5
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		q = ai
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eW + 1
	q = ai
aF:
	iC = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[58])))
	iD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if e1 == 0 {
		goto b6
	}
	iE = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, q, e0)
	a = m.M
	l = iE
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	iG = m.G1
	e2 = 102
	if l != 0 {
		goto b8
	}
	am = g
	an = iG + 1860
	ao = e2
	ap = 0
	aq = q
	goto f
b2:
	ir = m.G1
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if eM <= eN {
		eO = eN
		goto b3
	}
	cd = ir + 1860
	ce = bY
	cf = eM
	goto ai
b4:
	is = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[59])))
	eR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eR {
		a6 = b1
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eR + 1
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[59])))
	a6 = iu
b9:
	eS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eS {
		g = a6
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eT
	if eT != 0 {
		g = a6
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = a6
	goto N
b5:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aG
	}
	ix = m.G1
	iy = m.G20
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eX, iz)
	a = m.M
	if iA != 0 {
		goto ca
	}
	eZ = ix + 1860
cb:
	fF = eZ
	fG = 102
	fH = 0
	goto al
aG:
	iB = m.G1
	eY = Fn3064(m, b2)
	a = m.M
	if eY != 0 {
		q = eY
		goto aF
	}
	eZ = iB + 1860
	goto cb
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
b6:
	iF = m.Env.PyObject_GetAttr(m, q, e0)
	a = m.M
	l = iF
	goto b7
b8:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	iH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iI = m.G32
	if iH == iI {
		goto cc
	}
	aj = l
	O = 0
	e9 = -2147483646
	fa = bB
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iK
	F = Fn3059(m, aj, fa, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if O == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	fd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	iL = m.G1
	if F != 0 {
		goto ce
	}
	fF = iL + 1860
	fG = e2
	fH = b3
	goto al
cc:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e5 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = e5 + 1
cf:
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	e7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e7 {
		goto aJ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e8
	if e8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	aj = a8
	O = a7
	e9 = 3
	fa = b + 112
	goto cd
ce:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto aK
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	iM = m.G1
	fh = 103
	ak = m.Env.PyObject_Str(m, F)
	a = m.M
	if ak == 0 {
		cg = b + 156
		ch = g
		ci = F
		cj = fh
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[54])))
	iO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	iP = m.G33
	if iO != iP {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	G = ak
ci:
	iR = m.G1
	al = m.Env.PyObject_Str(m, f)
	a = m.M
	if al != 0 {
		goto cj
	}
	cg = b + 152
	ch = g
	ci = F
	cj = fh
	goto B
ch:
	b4 = Fn3161(m, ak, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	iQ = m.G1
	if b4 != 0 {
		G = b4
		goto ci
	}
	cc = iQ + 1860
	goto C
cj:
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[54])))
	iT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	iU = m.G33
	if iT != iU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	H = al
cl:
	b6 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	iX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	fi = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	iY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b7 = 25
	b8 = 31
	b9 = 2
	ca = 7
	fj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cb = Fn3162(m, b+112, 6, iY<<1+iZ+i0+3, fi<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fi)>>(uint(b9)%32))&ca|(fj<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fj)>>(uint(b9)%32))&ca)|(fk<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fk)>>(uint(b9)%32))&ca))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cb
	if cb != 0 {
		goto cm
	}
	cc = b6 + 1860
	goto C
ck:
	b5 = Fn3161(m, al, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	iV = m.G1
	if b5 != 0 {
		H = b5
		goto cl
	}
	cc = iV + 1860
	goto C
cm:
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aL:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fo {
		goto aM
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fp
	if fp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aM:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fq
	fr = fq
	fs = d
	ft = cb
	fu = F
	fv = fn
	fw = g
	goto am
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f4
	cv = m.G1
	if W != 0 {
		goto cn
	}
	f7 = 29040
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv + f7
	i4 = m.G34
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, cv+55209, b+64)
	a = m.M
	f8 = cv + 1860
	goto aW
cn:
	f7 = 106664
	goto co
}
func Fn3194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, gb, b, gc, bj, bk, bY, gd, ge, J, aR, gf, gg, gh, aS, bZ int32
	var c, K, b0, gi, bl, gj, al, b1, aT, gk, gl, gm, b2, b3, b4, gn int32
	var gp, gq, b5, l, gr, gs, aU, bm, b6, b7, b8, b9, ca, cb, am, cc int32
	var gt, aV, cd, ce, cf, cg, ch, i, ci, gu, gv, gw, cj, bn, gx, ck int32
	var d, cl, aW, cm, gy, gz, gA, cn, gB, L, an, gC, bo, N, gD, co int32
	var bp, cp, bq, cq, gE, br, n, o, gF, cr, gG, aX, gH, j, cs, ct int32
	var gI, gJ, gK, cu, bs, cv, cw, gL, gM, gN, cx, bt, O, gO, cy, gP int32
	var cz, gQ, gR, e, X, cA, cB, C, gS, P, cC, bu, p, cD, gT, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, f, q, cQ, cR, cS int32
	var cT, cU, gU, bv, gV, ao, cV, cW, gW, gX, gY, cX, r, gZ, cY, g0 int32
	var cZ, g1, g2, h, bw, c0, c1, c2, g3, bx, g4, ap, c3, c4, g5, g6 int32
	var g7, c5, s, g8, c6, g9, c7, ha, hb, t, c8, c9, da, hc, hd, by int32
	var bz, db, dc, dd, de, df, Q, dg, Y, he, R, dh, aq, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, hf, hg, bA, bB, ds, dt, du, dv, Z int32
	var dw, dx, ar, hh, dy, dz, dA, dB, dC, dD, as, hi, bC, aa, hj, hk int32
	var dE, dF, at, hl, dG, hm, hn, bD, ho, hp, hq, hr, dH, bE, dI, dJ int32
	var dK, dL, dM, dN, dO, bF, au, aY, av, aw, ax, ay, az, S, hs, dP int32
	var ht, dQ, hu, hv, u, D, dR, dS, dT, E, hw, T, dU, bG, v, dV int32
	var dW, hx, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, g, bH int32
	var k, d9, ea, hy, eb, hz, hA, ec, hB, hC, hD, hE, aZ, a0, ed, ee int32
	var bI, ef, a1, eg, eh, bJ, ei, ej, aA, aB, aC, ek, el, em, en, eo int32
	var ep, eq, a2, a3, er, es, a4, et, eu, ev, ew, ex, ey, F, G, aD int32
	var ab, ac, ad, U, ae, af, ag, a5, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, a6, eM, eN, eO, eP, eQ, a7, eR, eS, eT, eU int32
	var hF, V, H, hG, eV, hH, hI, hJ, hK, hL, bK, eW, bL, eX, hM, eY int32
	var bM, eZ, hN, hO, bN, e0, ah, e1, hP, hQ, e2, e3, e4, W, hR, hS int32
	var aE, e5, e6, e7, hT, hU, aF, e8, e9, aG, fa, fb, w, aH, a8, fc int32
	var fd, fe, x, ff, hV, fg, fh, fi, bO, fj, aI, fk, bP, fl, aJ, aK int32
	var fm, fn, fo, fp, a9, fq, fr, fs, ft, fu, fv, ai, ba, bb, hW, hX int32
	var bc, fw, fx, fy, fz, fA, fB, bQ, I, fC, bd, fD, fE, fF, fG, fH int32
	var fI, aL, hY, hZ, aj, h0, fJ, fK, fL, fM, bR, h1, h2, ak, fN, fO int32
	var bS, h3, be, fP, fQ, h4, bT, bU, bV, bW, y, z, A, B, bf, fR int32
	var fS, fT, fU, fV, fW, bg, fX, fY, bh, fZ, f0, f1, aM, aN, aO, aP int32
	var f2, f3, f4, f5, f6, f7, bi, f8, f9, ga, aQ int32
	var h5 int64
	_, _, _, _ = gh, gm, gA, hX
	bX = 0
	gb = m.G0
	b = gb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	gc = m.G1
	h5 = *(*int64)(unsafe.Add(a, uint32(gc)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h5
	if l3 == bX {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 68354
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 106664
	gk = m.G16
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aT+106044, b+16)
	a = m.M
e:
	ga = m.G1
	Fn3061(m, ga+68342, 315, ga+1860)
	a = m.M
	aQ = 0
i:
	m.G0 = b + 112
	return aQ
Z:
	if aM == 0 {
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f2 {
		goto o
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f3
	if f3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	if aN == 0 {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
p:
	if aO == 0 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f6 {
		goto q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f7
	if f7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		aQ = aP
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f8 {
		aQ = aP
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f9
	if f9 != 0 {
		aQ = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aQ = aP
	goto i
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fX {
		goto r
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fY
	if fY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
r:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bh == 0 {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
s:
	f1 = m.G1
	Fn3061(m, f1+68342, fW, f1+1860)
	a = m.M
	aM = fT
	aN = fU
	aO = fV
	aP = 0
	goto Z
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
t:
	fT = A
	fU = y
	fV = z
	fW = B
	goto aa
ab:
	bW = 0
	y = bW
	z = bW
	A = bW
	B = 316
	goto a
u:
	gr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gs = m.G32
	if gr == gs {
		goto aQ
	}
	ca = b + 84
	cb = 0
	am = l
	cc = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	gt = Fn3059(m, am, ca, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gt
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == 0 {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i != 0 {
		goto aS
	}
	bT = cf
	bU = 0
	bV = 316
ad:
	fT = bT
	fU = bU
	fV = 0
	fW = bV
	goto aa
aT:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aU
	}
	gn = m.G20
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, b4, gp)
	a = m.M
	if gq == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b5 = Fn3064(m, bl)
	a = m.M
	if b5 == 0 {
		goto ab
	}
	l = b5
	goto u
aV:
	if J == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
w:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	b0 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[48])))
	bl = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[62])))
	gj = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bl, gj)
	a = m.M
	if al == K {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b1 {
		l = al
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b1 + 1
	l = al
	goto u
X:
	if l2 != 1 {
		goto aP
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	c = aS
	goto w
Y:
	gd = m.G1
	ge = Fn3150(m, l3, l1+l2<<2, b+80, b+76, l2, bj, gd+68354)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ge < 0 {
		goto aV
	}
	if l2 != 0 {
		c = J
		goto w
	}
	if J != 0 {
		c = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 68354
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 106664
	gf = m.G16
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aR+106044, b+48)
	a = m.M
	goto e
aO:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto Y
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b6 + 1
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto ae
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	ca = b + 80
	cb = aU
	am = bm
	cc = 2
	goto aR
aS:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	gu = m.G5
	if i != gu {
		goto a0
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G33
	if gv != gw {
		goto a1
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aL = c
a3:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[63])))
	aj = m.Env.PyUnicode_Format(m, hZ, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	h0 = m.G5
	fJ = 318
	if aj != 0 {
		goto a4
	}
	fK = 0
	y = fK
	z = fK
	A = h0
	B = fJ
	goto a
a0:
	d = m.Env.PySequence_List(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto a5
	}
	bT = i
	bU = ci
	bV = 319
	goto ad
a1:
	bn = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	gx = m.G5
	if bn != 0 {
		aL = bn
		goto a3
	}
	ck = 0
	y = ck
	z = ck
	A = gx
	B = 318
	goto a
a5:
	cl = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(cl < aW) {
		*(*int32)(unsafe.Add(a, uint32(b))) = aW
		cm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm + 29040
		gy = m.G34
		gz = *(*int32)(unsafe.Add(a, uint32(gy)))
		gA = m.Env.PyErr_Format(m, gz, cm+55209, b)
		a = m.M
		y = 0
		z = cl
		A = i
		B = 319
		goto a
	}
	cn = b + 84
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(gB+aW<<2+-4)))
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bo = gC
a6:
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	if N == 0 {
		goto a7
	}
	gD = m.G5
	if N != gD {
		goto a8
	}
a7:
	co = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if co != 0 {
		bo = co
		goto a6
	}
	bp = 0
	br = bp
	n = bp
	o = bp
a9:
	gF = m.G5
	cr = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[48])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[64])))
	gH = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, gG, aX, gH)
	a = m.M
	if L != gF {
		goto ba
	}
	if j == 0 {
		goto bb
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cs + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	S = j
bd:
	hs = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[64])))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dQ == 0 {
		goto be
	}
	hu = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, S, dP)
	a = m.M
	u = hu
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	D = 322
	if u != 0 {
		goto bg
	}
	dR = D
bh:
	F = 0
	G = dR
b:
	aD = 0
	ab = aD
	ac = aD
	ad = F
	U = G
	ae = aD
	af = aD
	ag = aD
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ez {
		goto x
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eA
	if eA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	if ab == eB {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		goto z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ad == 0 {
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eG {
		goto A
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eH
	if eH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto B
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	eK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eK {
		goto C
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eL
	if eL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a6 == 0 {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		goto D
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eN
	if eN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	if ae == eO {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a7 == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
F:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(an)+88))
	hF = m.G40
	if eU == eT {
		I = U
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	H = *(*int32)(unsafe.Add(a, uint32(hF)))
	if V == H {
		goto G
	}
	hG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if eV&67108864 == 0 {
		goto bi
	}
	hH = Fn3151(m, V, H)
	a = m.M
	bN = hH
ag:
	if bN == 0 {
		I = U
		goto j
	}
G:
	e0 = m.G1
	Fn3061(m, e0+68342, U, e0+1860)
	a = m.M
	Fn3160(m, an, b+104, b+100, b+108)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e1 + 1
bj:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = m.G33
	if hP != hQ {
		goto bk
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		W = c
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 + 1
	W = c
ah:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[63])))
	aE = m.Env.PyUnicode_Format(m, hS, W)
	a = m.M
	if aE != 0 {
		goto bl
	}
	w = W
f:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	if w == a8 {
		goto H
	}
	fc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fc {
		goto H
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fd
	if fd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	fe = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	x = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	if x == ff {
		goto bm
	}
	hV = m.G5
	if x != hV {
		goto bn
	}
bm:
	fg = 0
	if x == fg {
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto I
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	fl = 0
	aJ = fl
	aK = fl
	fm = fg
bo:
	Fn3160(m, aH, b+96, b+92, b+88)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fn {
		goto ai
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fo
	if fo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	fp = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fm
	if a9 == 0 {
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fq {
		goto J
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr
	if fr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bb == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if hW == ai {
		goto aj
	}
	hX = m.Env.PyException_SetTraceback(m, bb, ai)
	a = m.M
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bb
	if bc == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto M
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if ba == 0 {
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto N
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
N:
	if ai == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	I = 326
j:
	fC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = br
	if bd == 0 {
		goto P
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fD {
		goto P
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fE
	if fE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
P:
	if n == 0 {
		goto Q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto Q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fG
	if fG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if o == 0 {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fH {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fI
	if fI != 0 {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	y = d
	z = L
	A = i
	B = I
	goto a
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cp + 1
bp:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cq + 1
bq:
	gE = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	br = N
	n = bq
	o = gE
	goto a9
k:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = er
	es = *(*int32)(unsafe.Add(a, uint32(an)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = br
	if a4 == er {
		goto R
	}
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	if n == 0 {
		goto S
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ev {
		goto S
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ew
	if ew != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	if o == 0 {
		goto T
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	aM = i
	aN = d
	aO = L
	aP = a3
	goto Z
ak:
	eq = 0
	ab = eq
	ac = el
	ad = em
	U = en
	ae = eo
	af = ep
	ag = eq
	goto af
g:
	ek = 0
	el = ek
	em = aA
	en = aB
	eo = aC
	ep = ek
	goto ak
al:
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eg {
		goto am
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eh
	if eh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = b + 100
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		a2 = bJ
		a3 = a1
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		a2 = bJ
		a3 = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a2 = bJ
	a3 = a1
	goto k
br:
	ee = 0
	bI = m.Env.PyObject_Call(m, u, k, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	if bI != 0 {
		a1 = bI
		goto al
	}
	ef = 0
	el = ef
	em = ef
	en = D
	eo = k
	ep = ee
	goto ak
l:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	aA = ed
	aB = aZ
	aC = a0
	goto g
bg:
	dS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < E {
		goto bs
	}
	hw = m.Env.PyList_New(m, int32(0))
	a = m.M
	g = hw
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	bH = 0
	if g == bH {
		F = bH
		G = D
		goto b
	}
	k = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if k == 0 {
		F = bH
		G = D
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	hy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hy)+64))
	if eb == 0 {
		goto br
	}
	hz = m.G1
	hA = m.Env.Py_EnterRecursiveCall(m, hz+14034)
	a = m.M
	if hA != 0 {
		aZ = D
		a0 = k
		goto l
	}
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, u, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ec != 0 {
		a1 = ec
		goto al
	}
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		aZ = D
		a0 = k
		goto l
	}
	hC = m.G1
	hD = m.G24
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetString(m, hE, hC+52899)
	a = m.M
	aZ = D
	a0 = k
	goto l
ba:
	if j == 0 {
		goto bt
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	O = j
bv:
	gO = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[64])))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cz == 0 {
		goto bw
	}
	gQ = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, O, cy)
	a = m.M
	e = gQ
bx:
	X = 323
	if e == 0 {
		dR = X
		goto bh
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto ap
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < C {
		goto by
	}
	gS = m.Env.PyList_New(m, int32(0))
	a = m.M
	f = gS
d:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	q = 0
	if f == q {
		aA = q
		aB = X
		aC = e
		goto g
	}
	cQ = m.Env.PySequence_Tuple(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	if cQ == 0 {
		aA = q
		aB = X
		aC = e
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	if cT == 0 {
		au = q
		goto h
	}
	cU = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[48])))
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[64])))
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bv, gV)
	a = m.M
	if ao == 0 {
		goto bz
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		r = ao
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cV + 1
	r = ao
ar:
	gZ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[65])))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if cZ == 0 {
		goto bA
	}
	g1 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, r, cY)
	a = m.M
	h = g1
bB:
	if h != 0 {
		goto bC
	}
	bw = 0
	av = r
	aw = bw
	ax = q
	ay = bw
	az = bw
m:
	ab = av
	ac = aw
	ad = ax
	U = 324
	ae = e
	af = ay
	ag = az
	goto af
bb:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	gI = m.G20
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, ct, gJ)
	a = m.M
	if gK != 0 {
		goto bD
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	F = cu
	G = 322
	goto b
as:
	bs = Fn3064(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	if bs != 0 {
		S = bs
		goto bd
	}
	F = 0
	G = 322
	goto b
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bt:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto at
	}
	gL = m.G20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, cw, gM)
	a = m.M
	if gN != 0 {
		goto bE
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	F = cx
	G = 323
	goto b
at:
	bt = Fn3064(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	if bt != 0 {
		O = bt
		goto bv
	}
	F = 0
	G = 323
	goto b
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bw:
	gR = m.Env.PyObject_GetAttr(m, O, cy)
	a = m.M
	e = gR
	goto bx
by:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = 6
	if C < cC {
		goto bF
	}
	bu = cC
bG:
	p = m.Env.PyList_New(m, bu)
	a = m.M
	if p == 0 {
		aZ = X
		a0 = e
		goto l
	}
	cD = bu << 2
	if cD == 0 {
		goto bH
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, gT, P, cD)
bH:
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF + 1
bI:
	if C == 1 {
		f = p
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH + 1
bJ:
	if C == 2 {
		f = p
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ + 1
bK:
	if C == 3 {
		f = p
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL + 1
bL:
	if C == 4 {
		f = p
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN + 1
bM:
	if C == 5 {
		f = p
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		f = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP + 1
	f = p
	goto d
bF:
	bu = C
	goto bG
h:
	aY = 0
	av = aY
	aw = aY
	ax = au
	ay = aY
	az = aY
	goto m
bz:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	gW = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cW, gX)
	a = m.M
	if gY == 0 {
		au = q
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	cX = Fn3064(m, bv)
	a = m.M
	if cX == 0 {
		au = q
		goto h
	}
	r = cX
	goto ar
bA:
	g2 = m.Env.PyObject_GetAttr(m, r, cY)
	a = m.M
	h = g2
	goto bB
bC:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto au
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	c2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[48])))
	bx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[64])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bx, g4)
	a = m.M
	if ap == 0 {
		goto bO
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		s = ap
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3 + 1
	s = ap
av:
	g8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[66])))
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if c7 == 0 {
		goto bP
	}
	ha = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, s, c6)
	a = m.M
	t = ha
bQ:
	if t != 0 {
		goto bR
	}
	c8 = 0
	av = c8
	aw = s
	ax = q
	ay = c8
	az = h
	goto m
aw:
	bF = 0
	av = bF
	aw = bF
	ax = q
	ay = bF
	az = h
	goto m
bO:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bS
	}
	g5 = m.G20
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, c4, g6)
	a = m.M
	if g7 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	c5 = Fn3064(m, bx)
	a = m.M
	if c5 == 0 {
		goto aw
	}
	s = c5
	goto av
bP:
	hb = m.Env.PyObject_GetAttr(m, s, c6)
	a = m.M
	t = hb
	goto bQ
bR:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto ax
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	hc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hd = m.G32
	if hc == hd {
		goto bT
	}
	df = -2147483648
	Q = 0
	dg = cn
	Y = t
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	he = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[67])))
	if R == 0 {
		dp = Q
		dq = Y
		goto bV
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dh + 1
bW:
	aq = m.Env.PyObject_Vectorcall(m, Y, dg, df, R)
	a = m.M
	if Q == 0 {
		goto U
	}
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto az
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if aq != 0 {
		goto bX
	}
	do = 0
	dp = do
	dq = do
bV:
	dr = 0
	av = dr
	aw = dr
	ax = dp
	ay = dq
	az = h
	goto m
bT:
	by = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < db {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = db + 1
bY:
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
bZ:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto aA
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	df = 1
	Q = bz
	dg = b + 80
	Y = by
	goto bU
bX:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hg = m.G32
	if hf == hg {
		goto b0
	}
	Z = 0
	dw = -2147483647
	dx = cn
	ar = h
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	hh = Fn3059(m, ar, dx, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hh
	if Z == 0 {
		goto V
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dy {
		goto V
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dz
	if dz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto aC
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		goto b2
	}
	au = 0
	goto h
b0:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ds {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ds + 1
b3:
	dt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dt {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dt + 1
b4:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto aD
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	Z = bB
	dw = 2
	dx = b + 80
	ar = bA
	goto b1
b2:
	hi = m.G1
	bC = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[68])))
	hk = m.Env.PyDict_SetItem(m, aa, hj, as)
	a = m.M
	if hk < bC {
		au = bC
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto aE
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hl)+64))
	if dG == 0 {
		goto b5
	}
	hm = m.G1
	hn = m.Env.Py_EnterRecursiveCall(m, hm+14034)
	a = m.M
	if hn != 0 {
		goto W
	}
	bD = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, e, at, aa)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	dI = bD
b7:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto aF
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aF:
	dL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dL {
		goto aG
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dM
	if dM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto aH
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	a2 = b + 104
	a3 = dI
	goto k
b5:
	bE = m.Env.PyObject_Call(m, e, at, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	if bE == 0 {
		aA = bC
		aB = X
		aC = e
		goto g
	}
	dI = bE
	goto b7
W:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dH
	aA = dH
	aB = X
	aC = e
	goto g
b6:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho != 0 {
		goto W
	}
	hp = m.G1
	hq = m.G24
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	m.Env.PyErr_SetString(m, hr, hp+52899)
	a = m.M
	goto W
be:
	hv = m.Env.PyObject_GetAttr(m, S, dP)
	a = m.M
	u = hv
	goto bf
bs:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = 6
	if E < dU {
		goto b8
	}
	bG = dU
b9:
	v = m.Env.PyList_New(m, bG)
	a = m.M
	if v == 0 {
		dV = 0
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = dV
		F = dV
		G = D
		goto b
	}
	dW = bG << 2
	if dW == 0 {
		goto ca
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, hx, T, dW)
ca:
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY + 1
cb:
	if E == 1 {
		g = v
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0 + 1
cc:
	if E == 2 {
		g = v
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < d2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2 + 1
cd:
	if E == 3 {
		g = v
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4 + 1
ce:
	if E == 4 {
		g = v
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 + 1
cf:
	if E == 5 {
		g = v
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < d8 {
		g = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8 + 1
	g = v
	goto c
b8:
	bG = E
	goto b9
bi:
	hI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+84))
	if -1 < hJ {
		goto n
	}
	if -1 < eV {
		goto n
	}
	hK = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if hK&1073741824 == 0 {
		goto n
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if hL&64 == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if bK == 0 {
		goto cg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if eW < 1 {
		I = U
		goto j
	}
	bL = bK + 16
	eX = eW
ch:
	hM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hM == H {
		goto G
	}
	eY = eX + -1
	if eY == 0 {
		I = U
		goto j
	}
	bL = bL + 4
	eX = eY
	goto ch
n:
	hO = m.Env.PyErr_GivenExceptionMatches(m, V, H)
	a = m.M
	bN = hO
	goto ag
cg:
	bM = V
ci:
	if bM == 0 {
		goto cj
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if eZ != H {
		bM = eZ
		goto ci
	}
	goto G
cj:
	hN = m.G23
	bN = base.B2i32(H == hN)
	goto ag
bk:
	e3 = 0
	e4 = m.Env.PyObject_Str(m, c)
	a = m.M
	if e4 == e3 {
		w = e3
		goto f
	}
	W = e4
	goto ah
bl:
	e5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aI:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	hT = m.G34
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	aF = Fn3059(m, hU, b+84, -2147483647)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aJ:
	if aF == 0 {
		w = e7
		goto f
	}
	aG = 0
	Fn3094(m, aF, aG, aG, ah)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fa {
		w = aG
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fb
	if fb != 0 {
		w = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	w = aG
	goto f
bn:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fj {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fj + 1
ck:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aI != 0 {
		goto cl
	}
	bP = 0
aK:
	aJ = bP
	aK = bO
	fm = x
	goto bo
cl:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fk {
		bP = aI
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk + 1
	bP = aI
	goto aK
a4:
	fL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	h1 = m.G34
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ak = Fn3059(m, h2, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	fN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	h3 = m.G5
	if ak == bS {
		y = bS
		z = bR
		A = h3
		B = fJ
		goto a
	}
	be = 0
	Fn3094(m, ak, be, be, be)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h4 = m.G5
	bT = h4
	bU = be
	bV = 318
	goto ad
}
func Fn7793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, fG, b, c, fH, fI, bY, a5, fJ, fK, fL, fM, fN, fO, bZ, a6 int32
	var fP, b0, fQ, fR, F, b1, b2, b3, b4, fS, fT, fU, b5, a7, a8, b6 int32
	var fV, fW, b7, a9, fX, b8, fY, fZ, q, f0, f1, f2, f3, b9, ca, R int32
	var i, S, cb, ah, T, ai, aj, ak, f4, f5, f6, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, f7, co, f8, cp, f9, cq, d, cr, ga int32
	var gb, gc, cs, gd, ge, j, gf, gg, l, gh, gi, r, gj, gk, v, gl int32
	var gm, gn, gp, gq, gr, gs, gt, ct, cu, cv, cw, cx, cy, cz, cA, ba int32
	var gu, gv, w, gw, gx, cB, cC, cD, cE, cF, cG, cH, cI, bb, bc, cJ int32
	var cK, cL, cM, bd, al, cN, cO, gy, n, cP, cQ, gz, gA, gB, gC, cR int32
	var cS, cT, cU, cV, U, cW, be, gD, gE, x, gF, gG, bf, bg, cX, cY int32
	var cZ, c0, am, bh, c1, c2, gH, an, c3, c4, c5, gI, gJ, aF, aG, c6 int32
	var c7, c8, c9, V, da, bi, gK, gL, y, gM, db, gN, dc, gO, gP, W int32
	var dd, de, gQ, gR, df, aH, dg, dh, di, dj, gS, gT, gU, aI, ao, ap int32
	var aJ, aK, aL, aM, aN, aO, aP, aq, ar, as, at, au, av, bj, bk, dk int32
	var dl, G, gV, gW, gX, gY, gZ, g0, g1, X, dm, dn, do, bl, g2, dp int32
	var bm, bn, bo, aw, s, dq, dr, ds, dt, g3, g4, g5, g6, g7, bp, du int32
	var dv, g8, bq, g9, ha, dw, hb, hc, hd, he, Y, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, hf, dI, hg, br, hh, dJ, hi, hj, t, dK int32
	var hk, hl, hm, hn, dL, bs, dM, dN, dO, z, bt, ho, dP, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, Z, H, I, bu, hB, dQ, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, ax, A, hO, hP, dR int32
	var hQ, hR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, d0, d1, d2, hS, hT int32
	var hU, hV, d3, d4, hW, d5, bv, hX, d6, hY, hZ, e, d7, J, bw, h0 int32
	var d8, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, ay, ab, id int32
	var ie, ac, d9, ea, ig, eb, ih, K, ec, ii, ij, u, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, az, aA, ik, en, eo, L, il, ep, eq, im int32
	var in, er, ad, io, es, et, N, eu, ev, ew, aQ, ip, ex, O, iq, aR int32
	var bx, ey, ez, eA, eB, ae, aB, eC, eD, by, bz, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, bA, P, ir, eM, bB, eN, bC, eO, is, it, eP, eQ, eR int32
	var eS, bD, Q, iu, eT, bE, eU, bF, eV, iv, eW, eX, eY, iw, eZ, ix int32
	var aS, e0, e1, iy, iz, iA, bG, bH, e2, e3, bI, e4, aT, aU, B, C int32
	var D, E, aV, e5, e6, aW, aX, aY, aZ, e7, e8, o, p, f, a0, e9 int32
	var fa, fb, fc, a1, fd, fe, iB, ff, fg, iC, g, iD, h, iE, iF, iG int32
	var iH, fh, iI, fi, bJ, fj, bK, bL, fk, fl, bM, fm, iJ, aC, fn, bN int32
	var bO, fo, iK, fp, bP, af, iL, iM, iN, a2, bQ, fq, bR, fr, iO, fs int32
	var bS, ft, iP, fu, aD, bT, iQ, bU, a3, fv, fw, a4, fx, fy, fz, iR int32
	var iS, ag, aE, fA, fB, iT, iU, fC, fD, fE, fF, bV, bW int32
	var bX int64
	k = 0
	fG = m.G0
	b = fG - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fH {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		bW = k
	}
N:
	m.G0 = b + 96
	return bW
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7713(m, l0)
	a = m.M
	bW = bV
	goto N
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a0 == 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto p
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a1 == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	iB = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if iB == 0 {
		goto aO
	}
	ff = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+88))
	if fg != 0 {
		goto aP
	}
	g = 0
aQ:
	iD = m.G15
	h = *(*int32)(unsafe.Add(a, uint32(iD)))
	if g == h {
		goto aR
	}
	iE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+84))
	if -1 < iF {
		goto r
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iG&64 == 0 {
		goto r
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if -1 < fh {
		goto O
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if iI&64 == 0 {
		goto O
	}
	fi = 1
	if g == h {
		aC = fi
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bJ == 0 {
		goto aS
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if 1 <= fj {
		goto aT
	}
	fn = 0
aU:
	bU = fn
P:
	if bU == 0 {
		goto d
	}
aR:
	Fn7795(m, ff, b+16, b+92, b+88)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a3 == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fz + 48983
	iR = m.G6
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	ag = m.Env.PyObject_CallFunction(m, iS, fz+29040, b)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag != 0 {
		goto aV
	}
	if aE == 0 {
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto d
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fB
	if fB == 0 {
		fE = aE
		goto Q
	}
d:
	fF = m.G1
	Fn7703(m, fF+49140, p, fF+2629)
	a = m.M
aO:
	bV = 0
	goto n
R:
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e7 {
		o = aW
		p = aY
		f = aZ
		goto a
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e8
	if e8 != 0 {
		o = aW
		p = aY
		f = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = aW
	p = aY
	f = aZ
	goto a
c:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	if C == 0 {
		o = B
		p = D
		f = E
		goto a
	}
	aW = B
	aX = C
	aY = D
	aZ = E
	goto R
j:
	B = l1
	C = 0
	D = aT
	E = aU
	goto c
v:
	e4 = 0
	B = l1
	C = e4
	D = bI
	E = e4
	goto c
w:
	io = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(u)+4))
	et = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[69])))
	N = m.Env.X_PyType_Lookup(m, es, et)
	a = m.M
	if N == 0 {
		goto aW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+136))
	if ev != 0 {
		goto aX
	}
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ew {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ew + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	ex = eu
	O = N
aZ:
	iq = m.G32
	if ex == iq {
		goto a0
	}
	ae = 0
	aB = O
	eC = b + 20
	eD = -2147483648
a1:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	bz = Fn7697(m, aB, eC, eD, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	if ae == by {
		goto x
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto x
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	if eF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	if bz == eI {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = eL
a2:
	P = *(*int32)(unsafe.Add(a, uint32(bA)))
	if P == 0 {
		goto a3
	}
	ir = m.G5
	if P != ir {
		goto a4
	}
a3:
	eM = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if eM != 0 {
		bA = eM
		goto a2
	}
	bB = 0
	eP = bB
	eQ = eL
	eR = bB
	eS = bB
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bD = eQ
a6:
	Q = *(*int32)(unsafe.Add(a, uint32(bD)))
	if Q == 0 {
		goto a7
	}
	iu = m.G5
	if Q != iu {
		goto a8
	}
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if eT != 0 {
		bD = eT
		goto a6
	}
	bE = 0
	eW = bE
	eX = bE
	eY = bE
a9:
	iw = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < eZ {
		goto ba
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = eZ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eY
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eS
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e0 {
		goto z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e1
	if e1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	iy = m.G5
	bW = iy
	goto N
U:
	bI = 221
	goto v
bb:
	ik = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[70])))
	L = m.Env.X_PyType_Lookup(m, en, eo)
	a = m.M
	if L == 0 {
		goto bc
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(il)+136))
	if ep != 0 {
		goto bd
	}
	eq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eq {
		ad = L
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eq + 1
	ad = L
	goto w
f:
	B = l1
	C = az
	D = aA
	E = 0
	goto c
V:
	hW = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[71])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d6 == 0 {
		goto be
	}
	hY = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, bv, d5)
	a = m.M
	e = hY
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if e != 0 {
		goto bg
	}
	o = l1
	p = 221
	f = a8
	goto a
W:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto X
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH
	hf = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[72])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(br)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dJ == dH {
		goto bh
	}
	hi = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, br, dI)
	a = m.M
	t = hi
bi:
	dK = 0
	if t != 0 {
		goto bj
	}
	az = dK
	aA = 219
	goto f
aN:
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bX
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cb
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bX
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bX
	if l2 != 0 {
		goto bk
	}
	ak = 0
	Fn7687(m, ak)
	a = m.M
	Fn7687(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	Fn7687(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = Fn7794(m, l1, f5)
	a = m.M
	if f6 != 0 {
		goto bl
	}
	X = l1
	dm = 0
	dn = cb
	do = 228
bm:
	Fn7798(m, X, ah, aj, ai)
	a = m.M
	Fn7687(m, dm)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	Fn7687(m, dn)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn7687(m, g2)
	a = m.M
	dp = m.G1
	Fn7703(m, dp+49117, do, dp+2629)
	a = m.M
	Fn7795(m, X, b+84, b+68, b+64)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	aw = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aw == bl {
		goto A
	}
	s = Fn7736(m, i, aw, 0)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Z:
	if s == 0 {
		goto A
	}
	g3 = m.G26
	if s == g3 {
		goto aa
	}
	g4 = m.G14
	if s == g4 {
		goto aa
	}
	g5 = m.G5
	if s != g5 {
		goto bn
	}
aa:
	g6 = m.G26
	bp = base.B2i32(s == g6)
bo:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto ab
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if bp < 0 {
		goto A
	}
	if bp != 0 {
		goto bp
	}
	g8 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7725(m, g8, bm, bn, bo)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
A:
	Fn7798(m, X, R, S, T)
	a = m.M
	B = X
	C = 0
	D = 221
	E = bl
	goto c
aM:
	fI = m.G5
	if l2 == fI {
		goto bq
	}
	bY = 208
	a5 = 0
	if l2 == a5 {
		aT = bY
		aU = a5
		goto j
	}
	fJ = m.G1
	fK = m.G16
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetString(m, fL, fJ+38697)
	a = m.M
	aT = bY
	aU = a5
	goto j
bq:
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[73])))
	if fN == 0 {
		goto ac
	}
	fO = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[71])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fP = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if b0 == 0 {
		goto br
	}
	fQ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, a6, bZ)
	a = m.M
	F = fQ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	b1 = 215
	if F != 0 {
		goto bt
	}
	o = l1
	p = b1
	f = 0
	goto a
ac:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = 0
	if a7 != 0 {
		goto bu
	}
	o = l1
	p = 216
	f = a8
	goto a
br:
	fR = m.Env.PyObject_GetAttr(m, a6, bZ)
	a = m.M
	F = fR
	goto bs
bt:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto ad
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	fS = m.G5
	if F != fS {
		goto ac
	}
	fT = m.G12
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	b5 = 0
	Fn7735(m, fU, b5, b5)
	a = m.M
	o = l1
	p = b1
	f = b4
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fV = m.G5
	if b6 == fV {
		goto V
	}
	fW = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[74])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if b8 == 0 {
		goto bv
	}
	fY = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, a9, b7)
	a = m.M
	q = fY
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q != 0 {
		goto bx
	}
	o = l1
	p = 218
	f = a8
	goto a
bv:
	fZ = m.Env.PyObject_GetAttr(m, a9, b7)
	a = m.M
	q = fZ
	goto bw
bx:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[74])))
	f3 = m.Env.PyObject_GetOptionalAttr(m, f1, f2, b+16)
	a = m.M
	if f3 != 0 {
		goto by
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b9 + 1
bz:
	dE = q
	goto W
by:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ca != 0 {
		dE = ca
		goto W
	}
	bI = 218
	goto v
g:
	dB = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		bV = dB
		goto n
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	bV = dD
	goto n
bp:
	Fn7687(m, bm)
	a = m.M
	Fn7687(m, bn)
	a = m.M
	Fn7687(m, bo)
	a = m.M
	Fn7798(m, X, R, S, T)
	a = m.M
	goto g
B:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if Y == 0 {
		goto U
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dz {
		goto g
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA
	if dA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
bA:
	g9 = m.G1
	ha = m.Env.Py_EnterRecursiveCall(m, g9+14034)
	a = m.M
	if ha != 0 {
		goto af
	}
	dw = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, i, co, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		Y = dw
		goto B
	}
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb != 0 {
		goto af
	}
	hc = m.G1
	hd = m.G24
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	m.Env.PyErr_SetString(m, he, hc+52899)
	a = m.M
af:
	Y = 0
	goto B
bl:
	cq = m.G1
	Fn7703(m, cq+49117, 228, cq+2629)
	a = m.M
	Fn7795(m, l1, b+64, b+68, b+84)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[75])))
	cs = Fn7796(m, gb, gc)
	a = m.M
	if 0 <= cs {
		goto bC
	}
	ao = d
	ap = 230
k:
	aJ = 0
	aK = ao
	aL = ap
C:
	aM = aJ
	aN = aK
	aO = aL
	aP = 0
D:
	aq = aM
	ar = aN
	as = aO
	at = aP
	au = 0
l:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	Fn7687(m, aq)
	a = m.M
	Fn7687(m, bj)
	a = m.M
	Fn7687(m, bj)
	a = m.M
	Fn7687(m, au)
	a = m.M
	Fn7687(m, at)
	a = m.M
	Fn7797(m, av, b+48, b+44, b+40)
	a = m.M
	Fn7795(m, av, b+60, b+56, b+52)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	gV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7798(m, av, gV, gW, gX)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7725(m, av, gY, gZ, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = av
	dm = g1
	dn = ar
	do = as
	goto bm
bk:
	if ah == 0 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if ai == 0 {
		goto G
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		goto G
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	if R == 0 {
		goto H
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto H
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if S == 0 {
		goto I
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto I
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	if T == 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if i == 0 {
		goto g
	}
	f7 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[76])))
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f8)+64))
	if cp != 0 {
		goto bA
	}
	f9 = m.Env.PyObject_Call(m, i, co, int32(0))
	a = m.M
	Y = f9
	goto B
bC:
	if cs != 0 {
		goto ah
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[77])))
	j = Fn7696(m, ge)
	a = m.M
	if j != 0 {
		goto bD
	}
	ao = d
	ap = 234
	goto k
b:
	gS = m.Env.PyThreadState_Get(m)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn7725(m, gS, gT, d, gU)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	ao = aI
	ap = 244
	goto k
ah:
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cW + 1
bE:
	be = 242
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[78])))
	x = Fn7696(m, gE)
	a = m.M
	if x == 0 {
		aJ = U
		aK = d
		aL = be
		goto C
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gG = m.G32
	if gF == gG {
		goto bF
	}
	am = x
	bh = 0
	c1 = b + 20
	c2 = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	gH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH
	an = Fn7697(m, am, c1, c2, 0)
	a = m.M
	Fn7687(m, bh)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		goto ai
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c4
	if c4 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	if an == 0 {
		aJ = U
		aK = d
		aL = be
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	c5 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	aF = 0
	aG = m.Env.PyObject_VectorcallMethod(m, gJ, b+16, int32(-2147483645), aF)
	a = m.M
	Fn7687(m, U)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	if aG != 0 {
		goto bH
	}
	aM = 0
	aN = d
	aO = be
	aP = aF
	goto D
bD:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[81])))
	l = Fn7696(m, gg)
	a = m.M
	if l == 0 {
		aM = 0
		aN = d
		aO = 235
		aP = j
		goto D
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[82])))
	r = Fn7696(m, gi)
	a = m.M
	if r == 0 {
		aq = 0
		ar = d
		as = 236
		at = j
		au = l
		goto l
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[83])))
	v = Fn7696(m, gk)
	a = m.M
	if v == 0 {
		aq = r
		ar = d
		as = 237
		at = j
		au = l
		goto l
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gm = m.Env.PyObject_IsInstance(m, gl, j)
	a = m.M
	if gm != 0 {
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gp = m.Env.PyObject_IsInstance(m, gn, l)
	a = m.M
	if gp != 0 {
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = m.Env.PyObject_IsInstance(m, gq, r)
	a = m.M
	if gr != 0 {
		goto K
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gt = m.Env.PyObject_IsInstance(m, gs, v)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		goto al
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto am
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto an
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	if gt != 0 {
		goto b
	}
	ba = 240
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[84])))
	w = Fn7696(m, gv)
	a = m.M
	if w == 0 {
		ao = d
		ap = ba
		goto k
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G32
	if gw == gx {
		goto bI
	}
	bd = 0
	al = w
	cN = -2147483647
	cO = b + 20
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gy
	n = Fn7697(m, al, cO, cN, 0)
	a = m.M
	Fn7687(m, bd)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto ao
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	if n == 0 {
		ao = d
		ap = ba
		goto k
	}
	gz = m.G26
	if n == gz {
		goto ap
	}
	gA = m.G14
	if n == gA {
		goto ap
	}
	gB = m.G5
	if n != gB {
		goto bK
	}
ap:
	gC = m.G26
	cT = base.B2i32(n == gC)
bL:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto aq
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	if cT != 0 {
		goto b
	}
	goto ah
bI:
	bb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
bM:
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cK {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cK + 1
bN:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	bd = bc
	al = bb
	cN = 2
	cO = b + 16
	goto bJ
K:
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto as
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto at
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto au
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
bK:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cS < cR {
		aM = cR
		aN = d
		aO = ba
		aP = n
		goto D
	}
	cT = cS
	goto bL
bF:
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cX {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cX + 1
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bP:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto av
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	am = bf
	bh = bg
	c1 = b + 16
	c2 = 2
	goto bG
bH:
	c8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c8 {
		goto aw
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c9
	if c9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < da {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = da + 1
bQ:
	bi = 243
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[85])))
	y = Fn7696(m, gL)
	a = m.M
	if y == 0 {
		aq = 0
		ar = d
		as = bi
		at = aF
		au = V
		goto l
	}
	gM = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[86])))
	gN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if dc == 0 {
		goto bR
	}
	gO = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, y, db)
	a = m.M
	W = gO
bS:
	if W == 0 {
		aq = y
		ar = d
		as = bi
		at = aF
		au = V
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dd {
		goto ax
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = de
	if de != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	df = 0
	aH = m.Env.PyObject_VectorcallMethod(m, gR, b+16, int32(-2147483646), df)
	a = m.M
	Fn7687(m, V)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto ay
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if aH == 0 {
		aJ = df
		aK = d
		aL = bi
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < di {
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dj
	if dj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto b
bR:
	gP = m.Env.PyObject_GetAttr(m, y, db)
	a = m.M
	W = gP
	goto bS
bn:
	g7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bp = g7
	goto bo
bh:
	hj = m.Env.PyObject_GetAttr(m, br, dI)
	a = m.M
	t = hj
	goto bi
bj:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[72])))
	hn = m.Env.PyObject_GetOptionalAttr(m, hl, hm, b+16)
	a = m.M
	if hn != 0 {
		goto bT
	}
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dL {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dL + 1
bU:
	dM = t
bV:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dM
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ho = m.G33
	if bt != ho {
		goto bW
	}
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if dP < 1073741824 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	H = z
bY:
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hB = m.G33
	if bu != hB {
		goto bZ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		A = I
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ + 1
	hC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = hC
L:
	if ax != 0 {
		A = ax
		goto aA
	}
	az = dK
	aA = 220
	goto f
bT:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	if bs != 0 {
		dM = bs
		goto bV
	}
	aW = l1
	aX = t
	aY = 219
	aZ = 0
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z != 0 {
		H = Z
		goto bY
	}
	o = l1
	p = 220
	f = 0
	goto a
bW:
	hq = m.G27
	if bt != hq {
		goto b0
	}
	hr = m.G27
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+44))
	ht = m.T0[hs].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	Z = ht
	goto m
bX:
	*(*int32)(unsafe.Add(a, uint32(z))) = dP + 1
	hp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = hp
	goto m
b0:
	hu = m.G25
	if bt == hu {
		hv = m.G25
		hw = *(*int32)(unsafe.Add(a, uint32(hv)+44))
		hx = m.T0[hw].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		Z = hx
		goto m
	}
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[88])))
	hA = m.Env.PyObject_Format(m, z, hz)
	a = m.M
	Z = hA
	goto m
aA:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	dR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	hQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dT = 25
	dU = 31
	dV = 2
	dW = 7
	aa = Fn7788(m, b+72, hQ+hR+1, dS<<(uint(dT)%32)>>(uint(dU)%32)+int32(uint32(dS)>>(uint(dV)%32))&dW|(dR<<(uint(dT)%32)>>(uint(dU)%32)+int32(uint32(dR)>>(uint(dV)%32))&dW))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	dX = 220
	if aa != 0 {
		goto b1
	}
	B = l1
	C = A
	D = dX
	E = 0
	goto c
bZ:
	hD = m.G27
	if bu == hD {
		hE = m.G27
		hF = *(*int32)(unsafe.Add(a, uint32(hE)+44))
		hG = m.T0[hF].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		ax = hG
		goto L
	}
	hH = m.G25
	if bu == hH {
		hI = m.G25
		hJ = *(*int32)(unsafe.Add(a, uint32(hI)+44))
		hK = m.T0[hJ].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		ax = hK
		goto L
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[88])))
	hN = m.Env.PyObject_Format(m, I, hM)
	a = m.M
	ax = hN
	goto L
b1:
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dY {
		goto aB
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dZ
	if dZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto aC
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[90])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, aa)
	a = m.M
	if hV < 0 {
		az = d0
		aA = dX
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d3 {
		goto aD
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d4
	if d4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto V
be:
	hZ = m.Env.PyObject_GetAttr(m, bv, d5)
	a = m.M
	e = hZ
	goto bf
bg:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
b2:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h0 = m.G33
	if bw != h0 {
		goto b3
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		ab = J
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d8 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = h1
M:
	if ay != 0 {
		ab = ay
		goto aE
	}
	az = e
	aA = 222
	goto f
aE:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[91])))
	ac = m.Env.PyUnicode_Concat(m, ie, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if ac != 0 {
		goto b4
	}
	B = l1
	C = e
	D = 222
	E = ab
	goto c
b3:
	h2 = m.G27
	if bw == h2 {
		h3 = m.G27
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		ay = h5
		goto M
	}
	h6 = m.G25
	if bw == h6 {
		h7 = m.G25
		h8 = *(*int32)(unsafe.Add(a, uint32(h7)+44))
		h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		ay = h9
		goto M
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[88])))
	ic = m.Env.PyObject_Format(m, J, ib)
	a = m.M
	ay = ic
	goto M
b4:
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	ig = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ig
	eb = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	ih = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[92])))
	if K == 0 {
		em = e
		goto b5
	}
	ec = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ec {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ec + 1
b6:
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[93])))
	u = m.Env.PyObject_VectorcallMethod(m, ij, b+16, int32(-2147483646), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto aG
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto aI
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	if u != 0 {
		goto bb
	}
	em = el
b5:
	az = em
	aA = 221
	goto f
bd:
	er = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, L, u, en)
	a = m.M
	if er != 0 {
		ad = er
		goto w
	}
	goto U
bc:
	im = m.G4
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	m.Env.PyErr_SetObject(m, in, eo)
	a = m.M
	bI = 221
	goto v
y:
	bG = 221
	bH = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		aT = bG
		aU = bH
		goto j
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		aT = bG
		aU = bH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	B = l1
	C = 0
	D = bG
	E = bH
	goto c
aW:
	iz = m.G4
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetObject(m, iA, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto y
aX:
	aQ = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, N, u, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aQ == 0 {
		goto y
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ex = ip
	O = aQ
	goto aZ
a0:
	aR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ey {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ey + 1
b7:
	ez = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ez {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ez + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	eA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aK:
	ae = bx
	aB = aR
	eC = b + 16
	eD = 1
	goto a1
a4:
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eN + 1
b9:
	bC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eO + 1
ca:
	is = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eP = P
	eQ = it
	eR = bC
	eS = is
	goto a5
a8:
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eU + 1
cb:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eV {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eV + 1
cc:
	iv = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	eW = bF
	eX = Q
	eY = iv
	goto a9
aP:
	iC = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	g = iC
	goto aQ
r:
	iQ = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bU = iQ
	goto P
O:
	if fh&67108864 == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bN {
		goto cd
	}
	bT = 0
aL:
	bU = bT
	goto P
e:
	fn = aC
	goto aU
aS:
	bM = g
ce:
	if bM == 0 {
		goto cf
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if fm != h {
		bM = fm
		goto ce
	}
	aC = fi
	goto e
aT:
	bK = bJ + 16
	bL = fj + -1
cg:
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	fl = base.B2i32(fk == h)
	if fk == h {
		aC = fl
		goto e
	}
	if bL != 0 {
		bK = bK + 4
		bL = bL + -1
		goto cg
	}
	aC = fl
	goto e
cf:
	iJ = m.G23
	aC = base.B2i32(h == iJ)
	goto e
cd:
	bO = h + 16
	fo = bN
ch:
	iK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if g == iK {
		goto ci
	}
	fp = fo + -1
	if fp != 0 {
		bO = bO + 4
		fo = fp
		goto ch
	}
	bP = 0
cj:
	af = *(*int32)(unsafe.Add(a, uint32(h+16+bP<<2)))
	iL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+84))
	if -1 < iM {
		goto h
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if iN&64 == 0 {
		goto h
	}
	a2 = 1
	if g == af {
		aD = a2
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bQ == 0 {
		goto ck
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if fq < 1 {
		goto h
	}
	bR = bQ + 16
	fr = fq
cl:
	iO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if iO == af {
		aD = a2
		goto i
	}
	fs = fr + -1
	if fs == 0 {
		goto h
	}
	bR = bR + 4
	fr = fs
	goto cl
ci:
	bT = 1
	goto aL
i:
	bT = aD
	goto aL
cm:
	aD = 0
	goto i
h:
	fu = bP + 1
	if fu != bN {
		bP = fu
		goto cj
	}
	goto cm
ck:
	bS = g
cn:
	if bS == 0 {
		goto co
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bS)+128))
	if ft != af {
		bS = ft
		goto cn
	}
	aD = a2
	goto i
co:
	iP = m.G23
	if af == iP {
		aD = a2
		goto i
	}
	goto h
Q:
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	goto d
aV:
	m.Env.PyException_SetCause(m, ag, aE)
	a = m.M
	iT = m.G6
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetObject(m, iU, ag)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fC {
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fD
	if fD != 0 {
		goto d
	}
	fE = ag
	goto Q
}
func Fn8744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, fJ, b, bR, bj, bk, bS, bl, bT, bm, bU, fK, fL, bV, fM, bW int32
	var fN, bX, aD, fO, bn, fP, aE, bY, bo, bp, bZ, bq, b0, fQ, b1, fR int32
	var fS, fT, fU, br, ap, fV, b2, b3, fW, fX, fY, aF, fZ, f0, f1, bs int32
	var c, f, b4, b5, b6, b7, f2, bt, f3, aq, b8, f4, aG, b9, ca, f5 int32
	var f6, f7, cb, y, f8, cc, f9, cd, ga, gb, J, aH, ce, cf, cg, ch int32
	var ci, cj, gc, ck, gd, cl, ge, gf, u, cm, gg, cn, co, gh, gi, gj int32
	var gk, K, gl, cp, ar, cq, cr, cs, gm, ct, gn, cu, gp, gq, d, aI int32
	var z, gr, gs, cv, cw, gt, bu, gu, as, cx, cy, gv, gw, gx, cz, A int32
	var gy, cA, gz, cB, gA, gB, v, W, cC, cD, gC, cE, gD, cF, gE, gF int32
	var L, gG, X, cG, cH, gH, cI, gI, cJ, gJ, gK, N, gL, at, cK, cL int32
	var cM, gM, gN, bv, bw, cN, cO, cP, cQ, Y, cR, cS, au, gO, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, gP, c1, gQ, c2, gR, gS, O, c3, c4, gT int32
	var gU, c5, c6, c7, c8, c9, gV, bx, gW, av, da, db, gX, gY, gZ, dc int32
	var B, g0, dd, g1, de, g2, g3, n, by, df, dg, g4, dh, g5, di, g6 int32
	var g7, D, bz, Z, g8, E, dj, dk, dl, dm, g9, dn, ha, do, hb, hc int32
	var F, bA, aa, hd, aw, dp, dq, dr, ds, he, hf, bB, bC, dt, du, dv int32
	var dw, ab, dx, ax, dy, hg, dz, dA, dB, dC, dD, dE, dF, dG, dH, hh int32
	var dI, hi, dJ, hj, hk, x, dK, hl, dL, dM, hm, hn, ho, dN, hp, dO int32
	var aJ, dP, dQ, dR, hq, dS, hr, dT, hs, ht, P, dU, aK, ac, hu, G int32
	var dV, dW, dX, dY, dZ, d0, hv, bD, hw, d1, hx, hy, hz, hA, ad, bE int32
	var d2, d3, d4, hB, hC, ae, d5, d6, bF, d7, d8, bG, d9, hD, bH, hE int32
	var ay, ea, eb, hF, hG, hH, ec, C, hI, ed, hJ, ee, hK, hL, e, H int32
	var ef, eg, eh, ei, ej, hM, ek, hN, el, hO, hP, Q, R, S, em, en int32
	var af, eo, hQ, I, ep, eq, er, es, hR, et, hS, eu, hT, hU, T, U int32
	var ev, ew, ex, ag, hV, az, ey, ez, eA, eB, hW, hX, bI, bJ, eC, eD int32
	var eE, eF, ah, eG, eH, aA, hY, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var hZ, h0, h1, eR, h2, h3, h4, h5, h6, aL, eS, h7, h8, h9, eT, ia int32
	var ib, ic, id, ie, eU, aM, eV, ig, ih, V, ii, ij, ai, ik, aN, aO int32
	var eW, eX, il, aP, eY, aQ, bK, eZ, e0, bL, bM, bN, e1, e2, e3, aB int32
	var e4, aR, aS, bO, e5, aT, aU, e6, aV, aW, aX, aY, e7, aj, ak, al int32
	var am, an, ao, e8, e9, aZ, a0, a1, a2, a3, fa, a4, o, p, q, r int32
	var s, fb, g, t, h, w, i, j, k, a5, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, bP, a6, a7, fp, fq, l, a8, fr, fs int32
	var a9, ft, fu, ba, fv, fw, fx, bb, im, in, io, bc, fy, fz, bd, fA int32
	var fB, be, fC, fD, fE, aC int32
	var ip, iq, bf int64
	var ir, is, it, iu, iv, bg, iw, ix, iy, bh, bQ, fF, fG, fH, fI float64
	_, _, _ = fV, fY, io
	bi = 0
	fJ = m.G0
	b = fJ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bR = m.G1
	ip = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iq
	if l3 == bi {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto l
	}
	if bj == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 80950
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 29040
	fV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	b2 = ap + 7696
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	if l2 < 2 {
		goto aQ
	}
	b3 = 3
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, ap+106044, b)
	a = m.M
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fA {
		goto m
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fB
	if fB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if be == 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fC {
		goto n
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fD
	if fD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
n:
	fE = m.G1
	Fn8548(m, fE+80931, 885, fE+1614)
	a = m.M
	aC = 0
f:
	m.G0 = b + 176
	return aC
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc == 0 {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fy {
		goto e
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fz
	if fz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb + 80950
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb + 29040
	im = m.G16
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, bb+106044, b+64)
	a = m.M
	goto l
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ft {
		goto p
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fu
	if fu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		aC = l
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fv {
		aC = l
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fw
	if fw != 0 {
		aC = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aC = l
	goto f
N:
	fp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fp {
		l = a6
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fq
	if fq != 0 {
		l = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	l = a6
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a5 == 0 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fc {
		goto q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fd
	if fd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	fo = m.G1
	Fn8548(m, fo+80931, w, fo+1614)
	a = m.M
	bP = 0
	if t == bP {
		l = bP
		goto b
	}
	a6 = bP
	a7 = t
	goto N
a:
	fb = 0
	g = o
	t = p
	h = q
	w = r
	i = fb
	j = s
	k = fb
	goto c
w:
	a4 = 0
	o = a4
	p = a4
	q = a4
	r = 895
	s = a4
	goto a
x:
	f8 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[99])))
	f9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cd == 0 {
		goto aS
	}
	ga = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, y, cc)
	a = m.M
	J = ga
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	if J != 0 {
		goto aU
	}
	aH = 0
	aj = y
	ak = aH
	al = aH
	am = aH
	an = 895
	ao = aH
y:
	e8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e8 {
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		goto z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e9
	if e9 != 0 {
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aZ = ak
	a0 = al
	a1 = am
	a2 = an
	a3 = ao
z:
	fa = 0
	g = aZ
	t = a0
	h = a1
	w = a2
	i = a3
	j = fa
	k = fa
	goto c
aV:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aW
	}
	f5 = m.G20
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, ca, f6)
	a = m.M
	if f7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cb = Fn8544(m, bt)
	a = m.M
	if cb == 0 {
		goto w
	}
	y = cb
	goto x
aX:
	f4 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[96])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b9 {
		l = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b9 + 1
	l = aG
	goto b
O:
	b7 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[97])))
	bt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[98])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bt, f3)
	a = m.M
	if aq == 0 {
		goto aV
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b8 {
		y = aq
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b8 + 1
	y = aq
	goto x
g:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f1 = m.G5
	if aF != f1 {
		goto aX
	}
	bs = b + 132
	c = f0
	f = fZ
	b4 = bs
	b5 = bs
	b6 = bs
	goto O
I:
	switch l2 + -2 {
	case 0:
		bo = bi
		goto P
	case 1:
		goto aY
	default:
		goto aN
	}
J:
	fK = m.G1
	fL = Fn8649(m, l3, l1+l2<<2, b+144, b+96, l2, bj, fK+80950)
	a = m.M
	if fL < 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bV != 0 {
		aD = bV
		goto aZ
	}
	fM = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < bW {
		goto a0
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = bW + 1
a0:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	aD = bX
aZ:
	if 1 < uint32(l2) {
		aF = aD
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fO == 0 {
		fx = l2
		goto M
	}
	bn = l2 + 1
	if bn == 2 {
		aF = aD
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+96+bn<<2)))
	if fP == 0 {
		fx = bn
		goto M
	}
	aF = aD
	goto g
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bU {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bU + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	goto J
L:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bT + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	goto K
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	goto L
P:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bZ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bo != 0 {
		aF = bo
		goto g
	}
	fQ = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < b1 {
		goto a6
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = b1 + 1
a6:
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	br = b + 132
	c = fT
	f = fU
	b4 = br
	b5 = br
	b6 = br
	goto O
aY:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	bo = aE
	goto P
aO:
	b2 = ap + 8377
	goto aP
aQ:
	b3 = 2
	goto aR
aS:
	gb = m.Env.PyObject_GetAttr(m, y, cc)
	a = m.M
	J = gb
	goto aT
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	cg = 0
	ch = m.Env.PyObject_IsInstance(m, f, J)
	a = m.M
	if ch == -1 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if ch == 0 {
		goto a8
	}
	gc = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[100])))
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cl == 0 {
		goto a9
	}
	ge = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, f, ck)
	a = m.M
	u = ge
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	cm = 896
	if u == 0 {
		aR = cg
		aS = cm
		goto h
	}
	gg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[101])))
	if u != cn {
		goto bb
	}
	ar = 1
i:
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	if ar == cs {
		goto bc
	}
	gm = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[102])))
	gn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cu == 0 {
		goto bd
	}
	gp = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, f, ct)
	a = m.M
	d = gp
be:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if d != 0 {
		goto bf
	}
	aI = 0
	o = aI
	p = aI
	q = aI
	r = 897
	s = aI
	goto a
j:
	e7 = 0
	g = aV
	t = d
	h = e7
	w = aW
	i = aX
	j = aY
	k = e7
	goto c
k:
	e6 = 0
	aV = e6
	aW = aT
	aX = aU
	aY = e6
	goto j
T:
	aT = 899
	aU = z
	goto k
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a6 = e5
	a7 = d
	goto N
h:
	bO = 0
	o = bO
	p = aR
	q = bO
	r = aS
	s = bO
	goto a
d:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e4 != 0 {
		e5 = e4
		goto U
	}
	aR = d
	aS = aB
	goto h
V:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	aB = e2
	goto d
A:
	e1 = 0
	o = bM
	p = d
	q = e1
	r = bN
	s = e1
	goto a
B:
	bL = 0
	o = bL
	p = d
	q = bL
	r = 902
	s = bL
	goto a
W:
	o = eZ
	p = d
	q = n
	r = e0
	s = 0
	goto a
X:
	bK = 0
	o = bK
	p = d
	q = bK
	r = 908
	s = bK
	goto a
C:
	aQ = 0
	o = aQ
	p = aQ
	q = aQ
	r = 913
	s = aQ
	goto a
a8:
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h7 = m.G25
	if eS == h7 {
		goto D
	}
	h8 = m.G25
	h9 = m.Env.PyType_IsSubtype(m, eS, h8)
	a = m.M
	if h9 != 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ia = m.G75
	if eT == ia {
		goto D
	}
	ib = m.G75
	ic = m.Env.PyType_IsSubtype(m, eT, ib)
	a = m.M
	if ic == 0 {
		goto bg
	}
D:
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = m.G25
	if id != ie {
		goto bh
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	ai = c
Y:
	ik = m.G5
	aN = m.Env.PyNumber_Power(m, ai, f, ik)
	a = m.M
	if aN != 0 {
		goto bj
	}
	aO = 0
	o = aO
	p = aO
	q = aO
	r = 915
	s = aO
	goto a
a9:
	gf = m.Env.PyObject_GetAttr(m, f, ck)
	a = m.M
	u = gf
	goto ba
bb:
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gh = m.G27
	if co != gh {
		goto bk
	}
	gi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gi&-6 == 8 {
		goto bl
	}
	ar = 0
	goto i
bk:
	gk = m.G25
	if co != gk {
		goto bm
	}
	ir = *(*float64)(unsafe.Add(a, uint32(u)+8))
	ar = base.F64_eq(ir, float64(1))
	goto i
bl:
	gj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ar = base.B2i32(gj == 1)
	goto i
bm:
	K = 0
	gl = m.Env.PyObject_RichCompare(m, u, cn, int32(2))
	a = m.M
	cp = Fn8656(m, gl)
	a = m.M
	if cp < K {
		g = K
		t = K
		h = K
		w = cm
		i = K
		j = K
		k = K
		goto c
	}
	ar = cp
	goto i
bc:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hZ = m.G25
	if eQ != hZ {
		goto bn
	}
	it = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bg = it
Z:
	if base.F64_ne(bg, float64(-1)) != 0 {
		goto bo
	}
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 != 0 {
		goto C
	}
bo:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = m.G25
	if eR != h2 {
		goto bp
	}
	iw = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bh = iw
aa:
	if base.F64_ne(bh, float64(-1)) != 0 {
		goto bq
	}
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 != 0 {
		goto C
	}
bq:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	bQ = float64(0)
	fF = base.F64_add(bg, bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = fF
	fG = base.F64_add(bh, bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = fG
	m.Env.Cpow(m, b+144, b+48, b+32)
	a = m.M
	fH = *(*float64)(unsafe.Add(a, uint32(b)+144))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+152))
	if base.F64_eq(fI, bQ) != 0 {
		goto br
	}
	h5 = m.Env.PyComplex_FromDoubles(m, fH, fI)
	a = m.M
	aL = h5
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	if aL == 0 {
		goto C
	}
	l = aL
	goto b
bd:
	gq = m.Env.PyObject_GetAttr(m, f, ct)
	a = m.M
	d = gq
	goto be
bf:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[103])))
	cv = Fn8655(m, d, gs)
	a = m.M
	if !(z <= cv) {
		aT = 898
		aU = z
		goto k
	}
	if cv == 0 {
		goto bt
	}
	cw = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[97])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[104])))
	gu = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bu, gu)
	a = m.M
	if as == 0 {
		goto bu
	}
	cx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cx {
		A = as
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cx + 1
	A = as
ab:
	gy = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[105])))
	gz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cB == 0 {
		goto bv
	}
	gA = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, A, cA)
	a = m.M
	v = gA
bw:
	W = 899
	if v != 0 {
		goto bx
	}
	aV = A
	aW = W
	aX = z
	aY = 0
	goto j
bt:
	gP = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[106])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c2 == 0 {
		goto by
	}
	gR = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	O = gR
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	c3 = 901
	if O == 0 {
		aT = c3
		aU = z
		goto k
	}
	c4 = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[103])))
	c5 = Fn8710(m, O, gU)
	a = m.M
	if c5 < c4 {
		bM = c4
		bN = c3
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c7
	if c7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	if c5 == c8 {
		goto bA
	}
	c9 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[97])))
	bx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[104])))
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bx, gW)
	a = m.M
	if av == 0 {
		goto bB
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		B = av
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = da + 1
	B = av
ad:
	g0 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[105])))
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if de == 0 {
		goto bC
	}
	g2 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, B, dd)
	a = m.M
	n = g2
bD:
	by = 902
	if n == 0 {
		aT = by
		aU = B
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	g4 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[107])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if di == 0 {
		goto bE
	}
	g6 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	D = g6
bF:
	bz = 0
	if D == bz {
		eZ = bz
		e0 = by
		goto W
	}
	Z = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if Z == 0 {
		aZ = bz
		a0 = d
		a1 = n
		a2 = by
		a3 = D
		goto z
	}
	g8 = m.G5
	E = m.Env.PyNumber_Power(m, D, Z, g8)
	a = m.M
	if E != 0 {
		goto bG
	}
	aj = Z
	ak = 0
	al = d
	am = n
	an = 902
	ao = D
	goto y
bu:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bH
	}
	gv = m.G20
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, cy, gw)
	a = m.M
	if gx == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	cz = Fn8544(m, bu)
	a = m.M
	if cz == 0 {
		goto T
	}
	A = cz
	goto ab
bv:
	gB = m.Env.PyObject_GetAttr(m, A, cA)
	a = m.M
	v = gB
	goto bw
bx:
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	gC = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[106])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if cF == 0 {
		goto bI
	}
	gE = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	L = gE
bJ:
	if L != 0 {
		goto bK
	}
	aV = 0
	aW = W
	aX = z
	aY = v
	goto j
bI:
	gF = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	L = gF
	goto bJ
bK:
	gG = m.G5
	X = m.Env.PyNumber_Power(m, L, d, gG)
	a = m.M
	if X == 0 {
		aV = L
		aW = W
		aX = z
		aY = v
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	gH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[107])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cJ == 0 {
		goto bL
	}
	gJ = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, c, cI)
	a = m.M
	N = gJ
bM:
	if N != 0 {
		goto bN
	}
	cK = 0
bO:
	g = cK
	t = d
	h = X
	w = 900
	i = z
	j = v
	k = 0
	goto c
bL:
	gK = m.Env.PyObject_GetAttr(m, c, cI)
	a = m.M
	N = gK
	goto bM
bP:
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	gM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gN = m.G32
	if gM == gN {
		goto bQ
	}
	Y = 0
	cR = -2147483646
	cS = b4
	au = v
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	gO = Fn8534(m, au, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	if Y == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cZ {
		aB = W
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c0
	if c0 != 0 {
		aB = W
		goto d
	}
	e2 = W
	e3 = au
	goto V
bN:
	gL = m.G5
	at = m.Env.PyNumber_Power(m, N, d, gL)
	a = m.M
	if at != 0 {
		goto bP
	}
	cK = N
	goto bO
bQ:
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cN {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cN + 1
bS:
	cO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cO {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cO + 1
bT:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	Y = bw
	cR = 3
	cS = b + 128
	au = bv
	goto bR
by:
	gS = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	O = gS
	goto bz
bA:
	hh = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[106])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if dJ == 0 {
		goto bU
	}
	hj = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	x = hj
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	dK = 904
	if x == 0 {
		aR = d
		aS = dK
		goto h
	}
	hl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[103])))
	if x != dL {
		goto bW
	}
	aJ = 1
F:
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	if aJ == dR {
		goto bX
	}
	hq = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[107])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dT == 0 {
		goto bY
	}
	hs = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	P = hs
bZ:
	dU = 906
	aK = 0
	if P == aK {
		ef = aK
		eg = dU
		goto am
	}
	ac = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if ac != 0 {
		goto b0
	}
	dV = 0
b1:
	dW = 0
	g = dV
	t = d
	h = aK
	w = dU
	i = dW
	j = dW
	k = P
	goto c
bB:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto b2
	}
	gX = m.G20
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, db, gY)
	a = m.M
	if gZ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dc = Fn8544(m, bx)
	a = m.M
	if dc == 0 {
		goto B
	}
	B = dc
	goto ad
bC:
	g3 = m.Env.PyObject_GetAttr(m, B, dd)
	a = m.M
	n = g3
	goto bD
bE:
	g7 = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	D = g7
	goto bF
bG:
	dj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dj {
		goto an
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dk
	if dk != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	g9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[106])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if do == 0 {
		goto b3
	}
	hb = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	F = hb
b4:
	bA = 903
	if F == 0 {
		eZ = E
		e0 = bA
		goto W
	}
	aa = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if aa != 0 {
		goto b5
	}
	aj = F
	ak = E
	al = d
	am = n
	an = bA
	ao = 0
	goto y
b3:
	hc = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	F = hc
	goto b4
b5:
	hd = m.G5
	aw = m.Env.PyNumber_Power(m, F, aa, hd)
	a = m.M
	if aw == 0 {
		aj = F
		ak = E
		al = d
		am = n
		an = bA
		ao = aa
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ap:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	he = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hf = m.G32
	if he == hf {
		goto b6
	}
	ab = 0
	dx = -2147483646
	ax = n
	dy = b5
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	hg = Fn8534(m, ax, dy, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hg
	if ab == 0 {
		goto G
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto G
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	dB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dH == 0 {
		goto B
	}
	e5 = dH
	goto U
b6:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dt {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dt + 1
b8:
	du = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < du {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = du + 1
b9:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	ab = bC
	dx = 3
	ax = bB
	dy = b + 128
	goto b7
bU:
	hk = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	x = hk
	goto bV
bW:
	dM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hm = m.G27
	if dM == hm {
		hn = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aJ = hn & 1
		goto F
	}
	ho = m.G25
	if dM == ho {
		is = *(*float64)(unsafe.Add(a, uint32(x)+8))
		aJ = base.F64_eq(is, float64(0))
		goto F
	}
	dN = 0
	hp = m.Env.PyObject_RichCompare(m, x, dL, int32(2))
	a = m.M
	dO = Fn8656(m, hp)
	a = m.M
	if dO < dN {
		bM = dN
		bN = dK
		goto A
	}
	aJ = dO
	goto F
ca:
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ei {
		goto av
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ej
	if ej != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	hM = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[107])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if el == 0 {
		goto cb
	}
	hO = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	Q = hO
cc:
	R = 0
	if Q != 0 {
		goto cd
	}
	o = R
	p = d
	q = 0
	r = H
	s = e
	goto a
am:
	eh = 0
	o = eh
	p = d
	q = ef
	r = eg
	s = eh
	goto a
bX:
	d9 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[97])))
	bH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[104])))
	hE = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bH, hE)
	a = m.M
	if ay == 0 {
		goto ce
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		C = ay
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea + 1
	C = ay
aw:
	hI = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[105])))
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if ee == 0 {
		goto cf
	}
	hK = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, C, ed)
	a = m.M
	e = hK
cg:
	H = 908
	if e != 0 {
		goto ca
	}
	ef = C
	eg = H
	goto am
bY:
	ht = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	P = ht
	goto bZ
ch:
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto ay
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	hv = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[108])))
	hw = m.G5
	if bD == hw {
		goto ci
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	hy = m.G33
	if d1 == hy {
		goto az
	}
	if hx&268435456 == 0 {
		goto az
	}
ci:
	hz = m.Env.PyNumber_Remainder(m, bD, G)
	a = m.M
	ad = hz
cj:
	bE = 905
	if ad != 0 {
		goto ck
	}
	o = 0
	p = d
	q = aK
	r = bE
	s = G
	goto a
b0:
	hu = m.G5
	G = m.Env.PyNumber_Power(m, P, ac, hu)
	a = m.M
	if G != 0 {
		goto ch
	}
	dV = ac
	goto b1
az:
	hA = m.Env.PyUnicode_Format(m, bD, G)
	a = m.M
	ad = hA
	goto cj
ck:
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto aA
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	hB = m.G74
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	ae = Fn8534(m, hC, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	if ae == 0 {
		bM = d4
		bN = bE
		goto A
	}
	bF = 0
	Fn8580(m, ae, bF, bF)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d7 {
		goto aC
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	o = bF
	p = d
	q = bG
	r = bE
	s = bG
	goto a
ce:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto cl
	}
	hF = m.G20
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eb, hG)
	a = m.M
	if hH == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	ec = Fn8544(m, bH)
	a = m.M
	if ec == 0 {
		goto X
	}
	C = ec
	goto aw
cf:
	hL = m.Env.PyObject_GetAttr(m, C, ed)
	a = m.M
	e = hL
	goto cg
cb:
	hP = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	Q = hP
	goto cc
cd:
	S = m.Env.PyNumber_Negative(m, Q)
	a = m.M
	if S == 0 {
		o = R
		p = d
		q = Q
		r = H
		s = e
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	af = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if af == 0 {
		eo = 0
		g = R
		t = d
		h = eo
		w = H
		i = eo
		j = e
		k = S
		goto c
	}
	hQ = m.G5
	I = m.Env.PyNumber_Power(m, S, af, hQ)
	a = m.M
	if I == 0 {
		g = R
		t = d
		h = af
		w = H
		i = 0
		j = e
		k = S
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	er = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < er {
		goto aF
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = es
	if es != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	hR = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[106])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if eu == 0 {
		goto cm
	}
	hT = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	T = hT
cn:
	if T != 0 {
		goto co
	}
	ev = 0
cp:
	g = R
	t = d
	h = ev
	w = 909
	i = I
	j = e
	k = 0
	goto c
cm:
	hU = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	T = hU
	goto cn
cq:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aG
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	ag = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if ag != 0 {
		goto cr
	}
	g = R
	t = d
	h = 0
	w = 909
	i = I
	j = e
	k = U
	goto c
co:
	U = m.Env.PyNumber_Negative(m, T)
	a = m.M
	if U != 0 {
		goto cq
	}
	ev = T
	goto cp
cr:
	hV = m.G5
	az = m.Env.PyNumber_Power(m, U, ag, hV)
	a = m.M
	if az == 0 {
		g = R
		t = d
		h = ag
		w = 909
		i = I
		j = e
		k = U
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ey {
		goto aH
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ez
	if ez != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aI:
	hW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hX = m.G32
	if hW == hX {
		goto cs
	}
	ah = 0
	eG = -2147483646
	eH = b6
	aA = e
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	hY = Fn8534(m, aA, eH, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hY
	if ah == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto aJ
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	eM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eM {
		goto aK
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eN
	if eN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	eO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eO {
		aB = H
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eP
	if eP == 0 {
		e2 = H
		e3 = aA
		goto V
	}
	aB = H
	goto d
cs:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eC + 1
cu:
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eD + 1
cv:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto aL
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	ah = bJ
	eG = 3
	eH = b + 128
	aA = bI
	goto ct
bn:
	h0 = m.G27
	if eQ == h0 {
		iu = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		bg = iu
		goto Z
	}
	iv = Fn8745(m, c)
	a = m.M
	bg = iv
	goto Z
bp:
	h3 = m.G27
	if eR == h3 {
		ix = m.Env.PyLong_AsDouble(m, f)
		a = m.M
		bh = ix
		goto aa
	}
	iy = Fn8745(m, f)
	a = m.M
	bh = iy
	goto aa
br:
	h6 = m.Env.PyFloat_FromDouble(m, fH)
	a = m.M
	aL = h6
	goto bs
bg:
	il = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[96])))
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		l = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY + 1
	l = aP
	goto b
bh:
	aM = Fn8735(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	eV = 915
	if aM == 0 {
		aR = cg
		aS = eV
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ih = m.G25
	if ig == ih {
		ai = aM
		goto Y
	}
	V = 0
	ii = Fn8736(m, b+172)
	a = m.M
	if ii < V {
		g = V
		t = V
		h = V
		w = eV
		i = V
		j = V
		k = V
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ai = ij
	goto Y
bj:
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		l = aN
		goto b
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eX
	if eX != 0 {
		l = aN
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = aN
	goto b
}
func Fn10222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, fw, b, b2, a5, a6, b3, a7, b4, a8, b5, a9, fx, fy, b6, fz int32
	var b7, fA, b8, ba, b9, fB, ca, fC, cb, bb, fD, ar, fE, fF, fG, as int32
	var cc, cd, at, ce, cf, au, cg, bc, bd, be, ch, fH, ci, fI, cj, bf int32
	var fJ, ck, fK, cl, H, s, n, x, fL, cm, fM, cn, fN, R, fO, co int32
	var cp, cq, fP, fQ, fR, av, cr, cs, aw, ct, cu, cv, fS, t, cw, cx int32
	var cy, fT, fU, cz, cA, bg, cB, cC, cD, fV, X, Y, cE, cF, cG, fW int32
	var cH, fX, cI, fY, fZ, ax, cJ, f0, f1, v, bh, cK, cL, cM, f2, cN int32
	var f3, cO, f4, f5, B, bi, bj, cP, cQ, cR, f6, f7, f8, f9, ga, bk int32
	var gb, gc, gd, cS, cT, cU, bl, ge, gf, Z, ay, cV, cW, cX, cY, bm int32
	var gg, aa, gh, gi, gj, cZ, bn, gk, gl, bo, az, c0, c1, ab, gm, bp int32
	var I, gn, c2, bq, c3, br, c4, gp, J, K, L, aA, gq, bs, gr, gs int32
	var gt, c5, c6, N, c7, c8, c9, da, db, dc, dd, de, df, aB, dg, gu int32
	var gv, gw, bt, bu, gx, bv, dh, gy, gz, gA, gB, S, di, gC, gD, ac int32
	var dj, dk, aC, bw, dl, dm, T, gE, gF, gG, bx, aD, aE, gH, ad, gI int32
	var gJ, gK, gL, gM, o, dn, gN, gO, do, dp, dq, aF, dr, gP, ds, by int32
	var bz, bA, gQ, gR, gS, dt, y, g, c, du, p, O, e, f, dv, dw int32
	var dx, gT, gU, gV, gW, gX, dy, gY, bB, dz, bC, dA, dB, bD, aG, bE int32
	var dC, gZ, g0, g1, dD, dE, dF, dG, g2, dH, g3, dI, g4, g5, u, dJ int32
	var g6, dK, dL, g7, g8, g9, ha, dM, hb, ae, dN, dO, dP, dQ, dR, hc int32
	var hd, dS, af, he, dT, dU, d, dV, dW, dX, hf, hg, hh, hi, dY, dZ int32
	var hj, d0, hk, d1, hl, hm, aH, hn, ho, d2, bF, d3, d4, d5, bG, d6 int32
	var hp, hq, ag, d7, d8, d9, ea, hr, eb, hs, ec, ht, hu, q, hv, ed int32
	var ee, hw, hx, hy, hz, hA, ef, hB, P, ah, eg, eh, ei, bH, bI, bJ int32
	var bK, aI, ej, hC, ek, el, em, en, bL, eo, ai, hD, ep, z, bM, eq int32
	var aJ, U, aK, er, es, hE, aL, et, aM, hF, bN, bO, bP, bQ, eu, hG int32
	var ev, ew, bR, w, hH, A, aN, ex, aO, ey, aP, ez, hI, hJ, hK, hL int32
	var hM, hN, hO, bS, hP, hQ, eA, eB, eC, hR, hS, eD, hT, bT, eE, hU int32
	var hV, aQ, aR, bU, bV, eF, eG, eH, eI, bW, eJ, eK, hW, V, bX, eL int32
	var eM, hX, hY, eN, eO, eP, hZ, eQ, eR, Q, eS, h0, h1, bY, eT, eU int32
	var h2, W, eV, eW, eX, eY, aj, eZ, h3, aS, aT, aU, aV, e0, e1, e2 int32
	var e3, bZ, b0, b1, e4, e5, e6, i, h, j, k, l, aW, e7, e8, C int32
	var D, r, E, F, aX, e9, fa, aY, fb, fc, aZ, fd, fe, a0, ff, fg int32
	var a1, fh, fi, fj, ak, al, am, G, an, fk, fl, fm, fn, fo, fp, a2 int32
	var fq, fr, a3, fs, ft, a4, fu, fv, ao, ap int32
	var h4, h5 int64
	var h6, h7 float64
	_, _, _, _ = fG, fO, fR, ga
	aq = 0
	fw = m.G0
	b = fw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	b2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h5
	if l3 == aq {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto n
	}
	if a5 == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 7386
	fO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	co = R + 7696
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	if l2 < 1 {
		goto aE
	}
	cp = 3
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	if l2 < 1 {
		goto aG
	}
	cq = R + 29040
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	fP = m.G16
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, R+106044, b)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	cv = m.G1
	Fn9992(m, cv+7359, 1144, cv+1036)
	a = m.M
	ao = 0
	ap = b
h:
	m.G0 = ap + 144
	return ao
M:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	cw = 1150
	if t != 0 {
		goto aI
	}
	e4 = 0
	e5 = cw
aJ:
	e6 = 0
	i = e4
	h = b
	j = e5
	k = e6
	l = e6
a:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+140))
	if aW == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
q:
	C = k
	D = i
	r = h
	E = j
	F = l
c:
	aX = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if aX == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
r:
	aY = *(*int32)(unsafe.Add(a, uint32(r)+132))
	if aY == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fc
	if fc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if aZ == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if a0 == 0 {
		goto u
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ff {
		goto u
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fg
	if fg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+108))
	if a1 == 0 {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fh {
		goto v
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fi
	if fi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	fj = m.G1
	Fn9992(m, fj+7359, E, fj+1036)
	a = m.M
	ak = C
	al = D
	am = 0
	G = r
	an = F
aK:
	if an == 0 {
		goto w
	}
	fk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fk {
		goto w
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fl
	if fl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if ak == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	if al == 0 {
		goto y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+96))
	if a2 == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if a3 == 0 {
		goto A
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if a4 == 0 {
		ao = am
		ap = G
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fu {
		ao = am
		ap = G
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fv
	if fv != 0 {
		ao = am
		ap = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ao = am
	ap = G
	goto h
aL:
	fS = m.Env.PyObject_GetAttr(m, n, cm)
	a = m.M
	t = fS
	goto M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	fL = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[111])))
	fM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cn == x {
		goto aL
	}
	fN = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, n, cm)
	a = m.M
	t = fN
	goto M
I:
	switch l2 + -1 {
	case 0:
		bc = aq
		bd = 0
		goto N
	case 1:
		cf = aq
		goto O
	case 2:
		goto aM
	default:
		goto aB
	}
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto g
J:
	a9 = 0
	fx = m.G1
	fy = Fn10093(m, l3, l1+l2<<2, b+80, a9, b+96, l2, a5, fx+7386, a9)
	a = m.M
	if fy < a9 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b6 != 0 {
		ba = b6
		goto aN
	}
	fz = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b7 {
		goto aO
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b7 + 1
aO:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	ba = b8
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b9 != 0 {
		bb = b9
		goto aP
	}
	fB = m.G14
	ca = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < ca {
		goto aQ
	}
	fC = m.G14
	*(*int32)(unsafe.Add(a, uint32(fC))) = ca + 1
aQ:
	cb = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	bb = cb
aP:
	if l2 != 0 {
		H = bb
		s = ba
		goto i
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fD != 0 {
		H = bb
		s = ba
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 7386
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 106664
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, ar+106044, b+48)
	a = m.M
	goto n
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	goto J
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a7
	goto K
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	goto L
N:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ch {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ch + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	if bd != 0 {
		bf = bd
		goto aV
	}
	fH = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ci {
		goto aW
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = ci + 1
aW:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	bf = cj
aV:
	if bc != 0 {
		H = bc
		s = bf
		goto i
	}
	fJ = m.G14
	ck = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ck {
		goto aX
	}
	fK = m.G14
	*(*int32)(unsafe.Add(a, uint32(fK))) = ck + 1
aX:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	H = cl
	s = bf
	goto i
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	bc = cf
	bd = au
	goto N
aM:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ce + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	cf = at
	goto O
aC:
	co = R + 8377
	goto aD
aE:
	cp = 1
	goto aF
aG:
	cq = R + 106664
	goto aH
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cx + 1
a0:
	cy = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cz = m.Env.PyObject_VectorcallMethod(m, fU, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if cA < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	X = cz
a2:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if X == Y {
		i = Y
		h = b
		j = cw
		k = Y
		l = Y
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cG
	fW = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[111])))
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cI == cG {
		goto a3
	}
	fY = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, n, cH)
	a = m.M
	ax = fY
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	if ax != 0 {
		goto a5
	}
	cJ = 0
	bZ = cJ
	b0 = 1151
	b1 = cJ
Q:
	C = bZ
	D = 0
	r = b
	E = b0
	F = b1
	goto c
a1:
	bg = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cC = bg
a7:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	X = fV
	goto a2
a6:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cB {
		goto R
	}
	cC = cB
	goto a7
a3:
	fZ = m.Env.PyObject_GetAttr(m, n, cH)
	a = m.M
	ax = fZ
	goto a4
a5:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[114])))
	v = m.Env.PyBytes_Join(m, f1, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	if v == 0 {
		e4 = 0
		e5 = 1151
		goto aJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
S:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	f2 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[111])))
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cO == cM {
		goto a8
	}
	f4 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, n, cN)
	a = m.M
	B = f4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	bi = 0
	bj = 1152
	if B == bi {
		aD = bi
		aE = bj
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+56))
	if cQ == 0 {
		goto ba
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if cR != 0 {
		goto bb
	}
ba:
	f6 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f6
	f7 = m.G1
	f8 = m.G16
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, f7+48093, b+32)
	a = m.M
	aD = bi
	aE = bj
B:
	i = aD
	h = b
	j = aE
	k = 0
	l = v
	goto a
a8:
	f5 = m.Env.PyObject_GetAttr(m, n, cN)
	a = m.M
	B = f5
	goto a9
C:
	C = e
	D = d
	r = c
	E = 1190
	F = f
	goto c
j:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		e3 = e0
		goto bc
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	e3 = e2
bc:
	ak = aU
	al = aT
	am = e3
	G = aS
	an = aV
	goto aK
d:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gN = m.G11
	if dn == gN {
		goto bd
	}
	gO = m.G13
	if dn != gO {
		goto be
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	do = 0
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		by = o
		bz = do
		bA = do
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dp + 1
	dq = 0
	by = o
	bz = dq
	bA = dq
T:
	gQ = m.G5
	gR = m.G14
	gS = m.G26
	dt = base.B2i32(H == gS)
	y = by
	g = n
	c = b
	du = H
	p = 0
	O = bz
	e = o
	f = v
	dv = bA
	dw = dt
	dx = dt | (base.B2i32(H == gR) | base.B2i32(H == gQ))
	gT = b + 94
	gU = b + 95
	gV = b + 84
bf:
	if dv != 0 {
		goto bg
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gX = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if gW != gX {
		goto bh
	}
	if dy <= O {
		goto k
	}
	gY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(gY+O<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dz < 1073741824 {
		dB = dz
		bD = bB
		goto U
	}
	aG = bB
V:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aG
	d = aG
	dV = O + 1
bi:
	if p == 0 {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		goto D
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	hf = m.G26
	if d == hf {
		goto W
	}
	hg = m.G14
	if d == hg {
		goto W
	}
	hh = m.G5
	if d != hh {
		goto bj
	}
W:
	hi = m.G26
	dZ = base.B2i32(d == hi)
bk:
	if dZ != 0 {
		goto bl
	}
	hj = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[115])))
	hk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if d1 == 0 {
		goto bm
	}
	hl = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, g, d0)
	a = m.M
	aH = hl
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aH
	if aH != 0 {
		goto bo
	}
	C = e
	D = d
	r = c
	E = 1184
	F = f
	goto c
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn9959(m, gH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	gI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9959(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9959(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	gK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn9959(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9959(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	gM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9959(m, gM)
	a = m.M
	Fn9991(m, ab, J, K, L)
	a = m.M
	o = dg
	goto d
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	o = bo
	goto d
bb:
	bk = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[116])))
	gd = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, B, gc, bk)
	a = m.M
	if gd < bk {
		aD = bk
		aE = bj
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cU + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	bl = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[117])))
	Z = m.Env.PyObject_VectorcallMethod(m, gf, b+80, int32(-2147483646), bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay == bl {
		goto E
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cV {
		goto E
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cW
	if cW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if Z == 0 {
		bZ = bl
		b0 = 1153
		b1 = v
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	gg = m.G5
	if s == gg {
		aS = b
		aT = bm
		aU = bm
		aV = v
		goto j
	}
	aa = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[118])))
	gj = m.Env.PyObject_HasAttrWithError(m, s, gi)
	a = m.M
	switch gj + 1 {
	case 0:
		i = aa
		h = b
		j = 1158
		k = aa
		l = v
		goto a
	case 1:
		goto bs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	bn = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[119])))
	bo = m.Env.PyObject_VectorcallMethod(m, gl, b+80, int32(-2147483646), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az == bn {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if bo != 0 {
		goto bq
	}
	bZ = bn
	b0 = 1162
	b1 = v
	goto Q
bs:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bp = gm
bu:
	I = *(*int32)(unsafe.Add(a, uint32(bp)))
	if I == 0 {
		goto bv
	}
	gn = m.G5
	if I != gn {
		goto bw
	}
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if c2 != 0 {
		bp = c2
		goto bu
	}
	bq = 0
	J = bq
	K = bq
	L = bq
bx:
	aA = m.Env.PyMemoryView_FromObject(m, s)
	a = m.M
	if aA != 0 {
		goto by
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9959(m, gq)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gr = m.G16
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Fn9990(m, ab, gs)
	a = m.M
	if gt != 0 {
		goto bz
	}
	bx = 1169
Z:
	Fn9991(m, ab, J, K, L)
	a = m.M
	aD = aa
	aE = bx
	goto B
bw:
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c3 + 1
bA:
	br = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
bB:
	gp = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = br
	K = I
	L = gp
	goto bx
bz:
	df = m.G1
	Fn9992(m, df+7359, 1169, df+1036)
	a = m.M
	Fn10094(m, ab, b+132, b+140, b+136)
	a = m.M
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9987(m, aB, b+128, b+124, b+120)
	a = m.M
	dg = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if dg != 0 {
		goto bp
	}
	gu = m.G16
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = Fn9990(m, aB, gv)
	a = m.M
	if gw != 0 {
		goto bC
	}
	T = 1172
e:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9991(m, aB, gE, gF, gG)
	a = m.M
	bx = T
	goto Z
by:
	c5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	N = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	if N == 0 {
		bx = 1180
		goto Z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c7 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = s
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c8
	if J == c8 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if L == 0 {
		o = N
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		o = N
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		o = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = N
	goto d
bC:
	bt = m.G1
	Fn9992(m, bt+7359, 1172, bt+1036)
	a = m.M
	Fn10094(m, aB, b+116, b+112, b+108)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[120])))
	gx = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bu == gx {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	gz = m.G33
	if dh == gz {
		goto ab
	}
	if gy&268435456 == 0 {
		goto ab
	}
bE:
	gA = m.Env.PyNumber_Remainder(m, bu, bv)
	a = m.M
	S = gA
bF:
	if S != 0 {
		goto bG
	}
	T = 1176
	goto e
ab:
	gB = m.Env.PyUnicode_Format(m, bu, bv)
	a = m.M
	S = gB
	goto bF
bG:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	ac = Fn9976(m, gD, b+84, -2147483647, di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto ac
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	aC = 1174
	if ac == 0 {
		T = aC
		goto e
	}
	bw = 0
	Fn10029(m, ac, bw, bw, bw)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		T = aC
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		T = aC
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	T = aC
	goto e
be:
	aF = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	dr = 1182
	if aF == 0 {
		i = aa
		h = b
		j = dr
		k = o
		l = v
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gP)+112))
	if ds == 0 {
		i = aa
		h = b
		j = dr
		k = o
		l = v
		goto a
	}
	by = aF
	bz = -1
	bA = ds
	goto T
k:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto ad
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	if dx != 0 {
		dG = dw
		goto ae
	}
	dF = m.Env.PyObject_IsTrue(m, du)
	a = m.M
	if 0 <= dF {
		dG = dF
		goto ae
	}
	i = p
	h = c
	j = 1194
	k = e
	l = f
	goto a
bg:
	bE = m.T0[dv].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bE
	if bE != 0 {
		d = bE
		dV = O
		goto bi
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto k
	}
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = Fn10020(m, dC, g0)
	a = m.M
	if g1 != 0 {
		goto bH
	}
	i = p
	h = c
	j = 1182
	k = e
	l = f
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dB + 1
	aG = bD
	goto V
bh:
	if dy <= O {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y+O<<2+16)))
	dA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dA {
		aG = bC
		goto V
	}
	dB = dA
	bD = bC
	goto U
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ae:
	if dG == 0 {
		aS = c
		aT = p
		aU = e
		aV = f
		goto j
	}
	g2 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[121])))
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dI == 0 {
		goto bI
	}
	g4 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, g, dH)
	a = m.M
	u = g4
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = u
	dJ = 1194
	if u != 0 {
		goto bK
	}
	i = p
	h = c
	j = dJ
	k = e
	l = f
	goto a
bI:
	g5 = m.Env.PyObject_GetAttr(m, g, dH)
	a = m.M
	u = g5
	goto bJ
bK:
	g6 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[122])))
	if u != dK {
		goto bL
	}
	ae = 1
l:
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		goto af
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dO
	if dO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dP
	if ae == dP {
		aS = c
		aT = p
		aU = e
		aV = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	dR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[117])))
	dS = 0
	af = m.Env.PyObject_VectorcallMethod(m, hd, c+80, int32(-2147483646), dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = af
	he = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn9959(m, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dS
	if af != 0 {
		goto bN
	}
	C = e
	D = p
	r = c
	E = 1196
	F = f
	goto c
bL:
	dL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g7 = m.G27
	if dL != g7 {
		goto bO
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if g8&-6 != 8 {
		ae = 0
		goto l
	}
	hb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ae = base.B2i32(hb == 11)
	goto l
bO:
	g9 = m.G25
	if dL == g9 {
		h6 = *(*float64)(unsafe.Add(a, uint32(u)+8))
		ae = base.F64_eq(h6, float64(11))
		goto l
	}
	ha = m.Env.PyObject_RichCompare(m, u, dK, int32(2))
	a = m.M
	dM = Fn10112(m, ha)
	a = m.M
	if 0 <= dM {
		ae = dM
		goto l
	}
	i = p
	h = c
	j = dJ
	k = e
	l = f
	goto a
bN:
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto ag
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	aS = c
	aT = p
	aU = e
	aV = f
	goto j
bj:
	dY = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dY {
		dZ = dY
		goto bk
	}
	i = d
	h = c
	j = 1183
	k = e
	l = f
	goto a
ah:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	y = h3
	p = eZ
	O = dV
	goto bf
f:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	eZ = aj
	goto ah
ai:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	aj = eY
	goto f
bl:
	if dx != 0 {
		ea = dw
		goto aj
	}
	d9 = m.Env.PyObject_IsTrue(m, du)
	a = m.M
	if 0 <= d9 {
		ea = d9
		goto aj
	}
	i = d
	h = c
	j = 1188
	k = e
	l = f
	goto a
bm:
	hm = m.Env.PyObject_GetAttr(m, g, d0)
	a = m.M
	aH = hm
	goto bn
bo:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[124])))
	d2 = Fn10122(m, aH, ho)
	a = m.M
	if !(0 <= d2) {
		i = d
		h = c
		j = 1184
		k = e
		l = f
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto ak
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = d4
	if d4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ak:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d5
	if d2 == d5 {
		eZ = d
		goto ah
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bG
	d6 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[126])))
	ag = Fn9976(m, hq, gV, -2147483647, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ag
	if ag == 0 {
		C = e
		D = d
		r = c
		E = 1185
		F = f
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d7 {
		aj = d
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d8
	if d8 == 0 {
		eX = ag
		eY = d
		goto ai
	}
	aj = d
	goto f
aj:
	if ea != 0 {
		goto bP
	}
	Q = d
al:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eS {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eS + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	bY = m.Env.PyObject_VectorcallMethod(m, h1, c+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bY
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		W = bY
		goto am
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		W = bY
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	W = h2
am:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	if W != 0 {
		goto bR
	}
	i = Q
	h = c
	j = 1192
	k = e
	l = f
	goto a
bP:
	hr = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[121])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if ec == 0 {
		goto bS
	}
	ht = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, g, eb)
	a = m.M
	q = ht
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = q
	if q != 0 {
		goto bU
	}
	C = e
	D = d
	r = c
	E = 1188
	F = f
	goto c
bS:
	hu = m.Env.PyObject_GetAttr(m, g, eb)
	a = m.M
	q = hu
	goto bT
bU:
	hv = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[122])))
	if q != ed {
		goto bV
	}
	P = q
	ah = 0
m:
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ei
	if ah == ei {
		goto bW
	}
	Q = d
	goto al
bV:
	ee = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hw = m.G27
	if ee != hw {
		goto bX
	}
	hx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hx&-6 == 8 {
		goto bY
	}
	P = q
	ah = 1
	goto m
bX:
	hz = m.G25
	if ee != hz {
		goto bZ
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(q)+8))
	P = q
	ah = base.F64_ne(h7, float64(11))
	goto m
bY:
	hy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	P = q
	ah = base.B2i32(hy != 11)
	goto m
bZ:
	hA = m.Env.PyObject_RichCompare(m, q, ed, int32(2))
	a = m.M
	ef = Fn10112(m, hA)
	a = m.M
	if !(0 <= ef) {
		i = d
		h = c
		j = 1188
		k = e
		l = f
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	P = hB
	ah = base.B2i32(ef == 0)
	goto m
bW:
	bH = 1190
	bI = m.Env.PyObject_Size(m, d)
	a = m.M
	if bI == -1 {
		i = d
		h = c
		j = bH
		k = e
		l = f
		goto a
	}
	bJ = 0
	bK = gT
	aI = bI
	ej = gU
b0:
	hC = m.G1
	ek = base.I32_div_s(aI, int32(16))
	el = aI - ek<<4
	em = el >> 31
	en = int32(*(*int8)(unsafe.Add(a, uint32(hC+579904+(el^em-em))+16)))
	*(*uint8)(unsafe.Add(a, uint32(c+80+bJ+13))) = uint8(en)
	bL = -1
	eo = ej + bL
	ai = bJ + bL
	if 30 < uint32(aI+15) {
		bJ = ai
		bK = bK + bL
		aI = ek
		ej = eo
		goto b0
	}
	if -1 < bI {
		goto b1
	}
	hD = 45
	*(*uint8)(unsafe.Add(a, uint32(c+80+ai+13))) = uint8(hD)
	z = 1 - ai
	bM = -2
b2:
	eq = 0
	if eq < z {
		goto b3
	}
	aJ = eq
b4:
	U = m.Env.PyUnicode_New(m, aJ, int32(127))
	a = m.M
	if U != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	goto C
ao:
	hH = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[127])))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aN != 0 {
		goto b6
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if ex < 1073741824 {
		aP = A
		ez = ex
		goto ap
	}
	aR = A
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aR
	bU = aR
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eF {
		goto as
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eG
	if eG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
as:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eH
	eI = m.Env.PyUnicode_AsASCIIString(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eI
	if eI == eH {
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eJ {
		goto at
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eK
	if eK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	V = m.Env.PyNumber_Add(m, hW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = V
	if V != 0 {
		goto b7
	}
	i = d
	h = c
	j = 1190
	k = e
	l = f
	goto a
b8:
	bR = m.Env.PyUnicode_FromOrdinal(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bR
	if bR == 0 {
		goto C
	}
	w = bR
	goto ao
b1:
	ep = -1
	if ai == ep {
		goto b8
	}
	z = 0 - ai
	bM = ep
	goto b2
b5:
	aK = aJ - z
	er = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if er&32 == 0 {
		goto b9
	}
	if er&64 != 0 {
		goto ca
	}
	es = 28
cb:
	aL = U + es
cc:
	if aK < 1 {
		goto au
	}
	if aK == 0 {
		goto au
	}
	base.MemoryFill(m, aL, int32(32), aK)
au:
	if z < 1 {
		goto av
	}
	et = z & 3
	if uint32(z) < 4 {
		bO = 0
		goto cd
	}
	aM = 0
ce:
	hF = *(*int32)(unsafe.Add(a, uint32(eo+bM+aM)))
	*(*int32)(unsafe.Add(a, uint32(aL+aK+aM))) = hF
	bN = aM + 4
	if z&2147483644 != bN {
		aM = bN
		goto ce
	}
	if et == 0 {
		goto av
	}
	bO = bN
cd:
	bP = bK + (bO + bM)
	bQ = aL + (bO + aJ - z)
	eu = et
cf:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(hG)
	ev = 1
	ew = eu + -1
	if ew != 0 {
		bP = bP + ev
		bQ = bQ + ev
		eu = ew
		goto cf
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = U
	w = U
	goto ao
b3:
	aJ = z
	goto b4
b9:
	hE = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aL = hE
	goto cc
ca:
	es = 20
	goto cb
cg:
	if aN <= aO^2147483647 {
		goto ch
	}
	hI = m.G1
	hJ = m.G40
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	m.Env.PyErr_SetString(m, hK, hI+14551)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	i = d
	h = c
	j = bH
	k = e
	l = f
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez + 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aP
	bU = aP
	goto ar
b6:
	aO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aO != 0 {
		goto cg
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= ey {
		aR = w
		goto aq
	}
	aP = w
	ez = ey
	goto ap
ch:
	if w == A {
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	if hL != 1 {
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if hM != -1 {
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hO = m.G33
	if hN != hO {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bS&3 != 0 {
		goto b
	}
	hP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hQ = m.G33
	if hP != hQ {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eB = 2
	eC = 7
	if uint32(int32(uint32(bS)>>(uint(eB)%32))&eC) < uint32(int32(uint32(eA)>>(uint(eB)%32))&eC) {
		goto b
	}
	if bS&64 == 0 {
		goto ci
	}
	if eA&64 == 0 {
		goto b
	}
ci:
	hR = m.Env.PyUnicode_Resize(m, c+140, aO+aN)
	a = m.M
	if hR != 0 {
		goto aw
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eD = 0
	hT = m.Env.PyUnicode_CopyCharacters(m, hS, aN, A, eD, aO)
	a = m.M
	if hT < eD {
		goto aw
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eE {
		aR = bT
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eE + 1
	hU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aQ = hU
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aQ
	if aQ == 0 {
		i = d
		h = c
		j = bH
		k = e
		l = f
		goto a
	}
	bU = aQ
	goto ar
b:
	hV = m.Env.PyUnicode_Concat(m, w, A)
	a = m.M
	aQ = hV
	goto cj
b7:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[114])))
	eN = m.Env.PyNumber_Add(m, V, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eN
	if eN == 0 {
		C = e
		D = d
		r = c
		E = 1191
		F = f
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		goto ay
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto az
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	Q = hZ
	goto al
bR:
	eV = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(eV <= 1073741823) {
		aj = Q
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eW
	if eW != 0 {
		aj = Q
		goto f
	}
	eX = W
	eY = Q
	goto ai
}
func Fn11053(m *base.Module, l0 int32) int32 {
	a := m.M
	var f6, d, f7, cc, f8, f9, ga, cd, ce, bb, bI, cf, cg, ch, ci, cj int32
	var ck, bJ, gb, gc, gd, ge, bK, cl, bL, cm, gf, cn, bM, gg, co, gh int32
	var cp, cq, cr, cs, ct, cu, cv, bN, t, aD, cw, cx, bO, gi, gj, al int32
	var bc, V, gk, gl, cy, cz, gm, cA, cB, bP, aE, gn, gp, bQ, bd, bR int32
	var bS, be, bf, bT, bU, bg, bV, gq, gr, cC, cD, bh, gs, bi, cE, cF int32
	var gt, cG, cH, bW, bj, cI, gu, cJ, cK, bX, bY, cL, cM, cN, cO, cP int32
	var bZ, gv, gw, gx, cQ, gy, cR, aF, cS, cT, cU, cV, gz, gA, cW, gB int32
	var gC, gD, gE, gF, b0, gG, gH, gI, gJ, b1, gK, gL, cX, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, aG, am, cY, cZ, gV, gW, gX, c0, c1, b2 int32
	var aH, gY, gZ, an, c2, g0, g1, g2, c3, c4, aI, g3, g4, ao, c5, g5 int32
	var g6, g7, c6, c7, ap, g8, g9, aq, c8, ha, hb, hc, c9, da, b3, hd int32
	var bk, he, hf, W, db, hg, dc, ar, dd, hh, hi, hj, de, df, dg, dh int32
	var hk, hl, J, hm, di, hn, dj, ho, hp, C, dk, dl, hq, dm, hr, dn int32
	var hs, ht, X, do, dp, dq, dr, i, ds, dt, du, dv, s, dw, dx, v int32
	var dy, dz, dA, dB, bl, dC, dD, dE, hu, u, dF, dG, hv, hw, dH, dI int32
	var b4, aJ, hx, hy, hz, hA, K, hB, hC, hD, hE, dJ, hF, hG, dK, dL int32
	var dM, dN, hH, hI, Y, hJ, dO, dP, hK, hL, hM, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, hN, hO, L, hP, dY, hQ, dZ, hR, hS, D, d0, d1, hT int32
	var d2, hU, d3, hV, hW, Z, d4, d5, j, d6, d7, d8, bm, c, d9, ea int32
	var eb, ec, e, b5, b6, ed, hX, hY, b, ee, ef, hZ, h0, eg, eh, ei int32
	var f, ej, ek, el, em, en, eo, ep, h1, h2, as, aa, h3, h4, h5, h6 int32
	var aK, h7, h8, at, eq, er, es, et, eu, ev, ab, ew, ex, h9, ia, ib int32
	var ey, ic, id, ez, eA, eB, eC, bn, E, eD, eE, ie, ig, ih, eF, aL int32
	var ii, ij, ik, il, F, im, in, aM, eG, io, ip, iq, eH, eI, eJ, bo int32
	var aN, ir, is, it, iu, N, iv, iw, ix, iy, eK, iz, iA, eL, eM, eN int32
	var eO, eP, bp, aO, iB, iC, iD, iE, G, iF, iG, iH, iI, iJ, eQ, iK int32
	var iL, eR, eS, eT, eU, eV, bq, aP, iM, iN, iO, iP, H, iQ, iR, iS int32
	var iT, iU, eW, iV, iW, eX, eY, eZ, e0, e1, br, aQ, iX, iY, iZ, i0 int32
	var O, i1, i2, i3, i4, e2, i5, i6, e3, e4, e5, e6, e7, bs, aR, i7 int32
	var i8, i9, ja, I, jb, jc, jd, je, jf, e8, jg, jh, e9, fa, fb, fc int32
	var b7, bt, aS, ji, jj, jk, jl, au, jm, fd, jn, jo, ac, fe, ff, jp int32
	var jq, jr, fg, js, jt, fh, fi, fj, fk, ju, jv, P, jw, fl, fm, fn int32
	var fo, jx, jy, jz, fp, fq, fr, fs, ft, fu, fv, fw, av, fx, fy, jA int32
	var jB, jC, fz, fA, fB, fC, bu, fD, fE, fF, w, x, y, z, A, B int32
	var ad, ae, af, fG, Q, R, S, T, U, fH, k, l, n, o, p, q int32
	var r, aw, ag, ax, ay, az, aA, aB, aC, fI, fJ, aT, aU, aV, aW, aX int32
	var aY, aZ, fK, fL, a0, a1, a2, a3, a4, a5, bv, bw, bx, by, bz, bA int32
	var fM, fN, a6, a7, a8, a9, ba, bB, bC, bD, bE, bF, fO, fP, ah, ai int32
	var aj, ak, fQ, fR, fS, fT, bG, fU, fV, fW, jD, jE, jF, b8, b9, fX int32
	var fY, fZ, f0, g, h, jG, f1, jH, jI, ca, f2, bH, jJ, f3, f4, jK int32
	var jL, jM, jN, jO, jP, f5, cb int32
	var jQ, jR, jS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gf, hB, hJ, im, in, iv, iF, iG, iQ, iR, i1, jb, jc, jm, jw
	f6 = m.G0
	d = f6 - 256
	m.G0 = d
	f7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[128])))
	if cc == 0 {
		goto al
	}
	if cc != l0 {
		goto am
	}
	cb = 0
p:
	m.G0 = d + 256
	return cb
al:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
an:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[128]))) = l0
	bb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[129]))) = bb
	bI = 0
	if bb != 0 {
		goto ao
	}
	g = bI
	h = 1
a:
	jG = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[128])))
	if f1 == 0 {
		goto ap
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[129])))
	if g^1|base.B2i32(jI == 0) != 0 {
		bH = f1
		goto aq
	}
	ca = m.G1
	Fn11072(m, ca+19009, h, ca+1381)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[128])))
	if f2 == 0 {
		goto e
	}
	bH = f2
aq:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[128]))) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
e:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[128])))
	if jP != 0 {
		goto ar
	}
	f5 = -1
as:
	cb = f5
	goto p
am:
	f8 = m.G1
	f9 = m.G6
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	m.Env.PyErr_SetString(m, ga, f8+100779)
	a = m.M
	cb = -1
	goto p
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
at:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[130]))) = ch
	if ch == 0 {
		g = bI
		h = 1
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[131]))) = cj
	if cj == 0 {
		g = bI
		h = 1
		goto a
	}
	ck = 0
	bJ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[128])))
	gc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[130])))
	gd = m.Env.PyObject_SetAttrString(m, gb, bJ+87812, gc)
	a = m.M
	if !(ck <= gd) {
		g = ck
		h = 1
		goto a
	}
	ge = m.G7
	bK = *(*int32)(unsafe.Add(a, uint32(ge)))
	if bK&-65536 == 51314688 {
		goto au
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bK) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bK)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bL + 19014
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bL + 57452
	cm = d + 48
	gf = m.Env.PyOS_snprintf(m, cm, int32(200), bL+78831, d+cl)
	a = m.M
	cn = 1
	bM = 0
	gg = m.Env.PyErr_WarnEx(m, bM, cm, cn)
	a = m.M
	if gg < bM {
		g = bM
		h = cn
		goto a
	}
au:
	co = 0
	gh = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[132]))) = cp
	if cp == 0 {
		g = co
		h = 1
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+106664, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[133]))) = cs
	if cs == 0 {
		g = cq
		h = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+106664, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[134]))) = cv
	if cv == 0 {
		g = ct
		h = 1
		goto a
	}
	bN = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bN, int32(2555))
	a = m.M
	if t == bN {
		g = bN
		h = 1
		goto a
	}
	aD = t + 16
	cw = 0
	cx = cw
	bO = cw
av:
	gi = m.G1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi+624208+bO))))
	al = cx
	bc = gj | 65280
	V = bO + 1
aw:
	if bc&1 == 0 {
		goto ax
	}
	gk = m.G1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+624208+V))))
	*(*uint8)(unsafe.Add(a, uint32(aD+al))) = uint8(gl)
	cy = 1
	be = al + cy
	bf = V + cy
ay:
	if 2555 <= uint32(be) {
		goto az
	}
	if bc&512 == 0 {
		cx = be
		bO = bf
		goto av
	}
	al = be
	bc = int32(uint32(bc) >> 1)
	V = bf
	goto aw
az:
	if bf != 1653 {
		goto aA
	}
	bT = 0
	bU = bT
	bg = bT
	bV = bT
aB:
	gq = m.G1
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(gq+623680+bg))))
	cC = gr & 1023
	cD = 0
	bh = m.Env.PyUnicode_DecodeUTF8(m, aD+bU, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bh
	if bh == cD {
		bi = bh
		goto q
	}
	if uint32(bV) < 23 {
		bi = bh
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = gs
q:
	if bi != 0 {
		goto aC
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto i
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	g = 0
	h = 1
	goto a
ax:
	cz = V + 2
	gm = m.G1
	cA = gm + 624208 + V
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bP = cB & 255
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aD
	}
	bQ = cz
	bd = aE
	bR = bP
r:
	bS = bd + 3
	if bS == 0 {
		goto aE
	}
	base.MemoryCopy(m, aD+al, aD+(al-(bR+bd))+-3, bS)
aE:
	be = bS + al
	bf = bQ
	goto ay
aD:
	if !(base.I32_extend8_s(aE) < 0) {
		bQ = cz
		bd = aE & 31
		bR = aE<<2&384 + bP
		goto r
	}
	gn = m.G1
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn+624208+V+2))))
	bQ = V + 3
	bd = gp
	bR = aE<<7&16256 + bP
	goto r
s:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = fZ
	h = f0
	goto a
aA:
	jD = m.G1
	jE = m.G6
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	m.Env.PyErr_SetString(m, jF, jD+77335)
	a = m.M
	b8 = 1
	b9 = 0
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		g = b9
		h = b8
		goto a
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fY
	if fY != 0 {
		g = b9
		h = b8
		goto a
	}
	fZ = b9
	f0 = b8
	goto s
aF:
	bW = cG
	bj = -44
aG:
	cI = m.G1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(cI+624160+bj+44))))
	cJ = gu & 127
	cK = m.Env.PyBytes_FromStringAndSize(m, aD+bW, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI+1018564+bj+672))) = cK
	if cK != 0 {
		goto aH
	}
	bX = 1
	bY = 0
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		g = bY
		h = bX
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM == 0 {
		fZ = bY
		f0 = bX
		goto s
	}
	g = bY
	h = bX
	goto a
aC:
	gt = m.G1
	*(*int32)(unsafe.Add(a, uint32(gt+1018564+bg+148))) = bi
	cG = bU + cC
	cH = bV + 1
	if cH != 120 {
		bU = cG
		bg = bg + 4
		bV = cH
		goto aB
	}
	goto aF
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto t
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bZ = 148
aJ:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv+1018564+bZ)))
	gx = m.Env.PyObject_Hash(m, gw)
	a = m.M
	if gx == -1 {
		goto i
	}
	cQ = bZ + 4
	if cQ != 672 {
		bZ = cQ
		goto aJ
	}
	gy = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gy
	cR = 1
	aF = m.Env.PyTuple_Pack(m, cR, d)
	a = m.M
	if aF == 0 {
		goto aK
	}
	cS = m.G1
	cT = Fn11054(m, 0, cS+881712, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[135]))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cU {
		cW = cT
		goto aL
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	if cV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aM:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[135])))
	cW = gA
aL:
	if cW != 0 {
		goto u
	}
aK:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto u
	}
	g = cR
	h = 1
	goto a
aH:
	cN = bj + 4
	if cN != 0 {
		bW = bW + cJ
		bj = cN
		goto aG
	}
	goto aI
u:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC != 0 {
		goto c
	}
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD != 0 {
		goto c
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[136])))
	if gF == 0 {
		goto aN
	}
	b0 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	gH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[137])))
	gI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[138])))
	gJ = m.Env.PyObject_SetAttr(m, gG, gH, gI)
	a = m.M
	if gJ < 0 {
		goto c
	}
aN:
	b1 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b1 == 0 {
		goto c
	}
	gK = m.G1
	gL = m.Env.PyDict_GetItemString(m, b1, gK+19014)
	a = m.M
	if gL != 0 {
		goto aO
	}
	cX = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[128])))
	gN = m.Env.PyDict_SetItemString(m, b1, cX+19014, gM)
	a = m.M
	if gN < 0 {
		goto c
	}
aO:
	gO = Fn11055(m)
	a = m.M
	if gO < 0 {
		goto c
	}
	gP = Fn11056(m)
	a = m.M
	if gP < 0 {
		goto c
	}
	gQ = Fn11057(m)
	a = m.M
	if gQ < 0 {
		goto c
	}
	gR = Fn11058(m)
	a = m.M
	if gR < 0 {
		goto c
	}
	gS = Fn11059(m)
	a = m.M
	if gS < 0 {
		goto c
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[139])))
	aG = 0
	am = Fn11060(m, gU, aG, aG, aG, aG)
	a = m.M
	if am == aG {
		goto c
	}
	cY = 0
	cZ = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[129])))
	gW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[140])))
	gX = m.Env.PyDict_SetItem(m, gV, gW, am)
	a = m.M
	if cY <= gX {
		goto aP
	}
	ad = am
	ae = 1
	af = cY
g:
	fG = 0
	Q = fG
	R = ad
	S = ae
	T = af
	U = fG
f:
	fH = 0
	k = Q
	l = R
	n = S
	o = T
	p = U
	q = fH
	r = fH
b:
	aw = k
	ag = l
	ax = n
	ay = o
	az = 0
	aA = p
	aB = q
	aC = r
h:
	fI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fI {
		goto v
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fJ
	if fJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ay == 0 {
		a0 = aw
		a1 = ax
		a2 = az
		a3 = aA
		a4 = aB
		a5 = aC
		goto j
	}
	aT = aw
	aU = ax
	aV = ay
	aW = az
	aX = aA
	aY = aB
	aZ = aC
w:
	fK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fK {
		a0 = aT
		a1 = aU
		a2 = aW
		a3 = aX
		a4 = aY
		a5 = aZ
		goto j
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fL
	if fL != 0 {
		a0 = aT
		a1 = aU
		a2 = aW
		a3 = aX
		a4 = aY
		a5 = aZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	a0 = aT
	a1 = aU
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
j:
	if a3 == 0 {
		a6 = a0
		a7 = a1
		a8 = a2
		a9 = a4
		ba = a5
		goto k
	}
	bv = a0
	bw = a1
	bx = a2
	by = a3
	bz = a4
	bA = a5
aQ:
	fM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fM {
		a6 = bv
		a7 = bw
		a8 = bx
		a9 = bz
		ba = bA
		goto k
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fN
	if fN != 0 {
		a6 = bv
		a7 = bw
		a8 = bx
		a9 = bz
		ba = bA
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a6 = bv
	a7 = bw
	a8 = bx
	a9 = bz
	ba = bA
k:
	if a6 == 0 {
		ah = a7
		ai = a8
		aj = a9
		ak = ba
		goto l
	}
	bB = a6
	bC = a7
	bD = a8
	bE = a9
	bF = ba
aR:
	fO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fO {
		ah = bC
		ai = bD
		aj = bE
		ak = bF
		goto l
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fP
	if fP != 0 {
		ah = bC
		ai = bD
		aj = bE
		ak = bF
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	ah = bC
	ai = bD
	aj = bE
	ak = bF
l:
	if aj == 0 {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fQ {
		goto m
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fR
	if fR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	if ak == 0 {
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	bG = 1
	if ai == 0 {
		g = bG
		h = ah
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fU {
		g = bG
		h = ah
		goto a
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fV
	if fV != 0 {
		g = bG
		h = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	g = bG
	h = ah
	goto a
c:
	fW = 1
	g = fW
	h = fW
	goto a
aP:
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	b2 = 1
	aH = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[141])))
	an = Fn11060(m, gZ, aH, aH, aH, aH)
	a = m.M
	if an == 0 {
		g = b2
		h = 2
		goto a
	}
	c2 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[129])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[140])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, an)
	a = m.M
	if !(0 <= g2) {
		ad = an
		ae = 2
		af = aH
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	aI = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[142])))
	ao = Fn11060(m, g4, aI, aI, aI, aI)
	a = m.M
	if ao == 0 {
		g = b2
		h = 3
		goto a
	}
	c5 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[129])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[142])))
	g7 = m.Env.PyDict_SetItem(m, g5, g6, ao)
	a = m.M
	if !(0 <= g7) {
		ad = ao
		ae = 3
		af = aI
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	ap = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[143])))
	aq = Fn11060(m, g9, ap, ap, ap, ap)
	a = m.M
	if aq == 0 {
		g = b2
		h = 4
		goto a
	}
	c8 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[129])))
	hb = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[143])))
	hc = m.Env.PyDict_SetItem(m, ha, hb, aq)
	a = m.M
	if !(0 <= hc) {
		ad = aq
		ae = 4
		af = ap
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	b3 = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hd
	bk = 1
	he = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[145])))
	hf = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[146])))
	W = Fn11060(m, he, d+48, bk, hf, bk)
	a = m.M
	if W == 0 {
		g = bk
		h = 6
		goto a
	}
	db = 6
	hg = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[144])))
	ar = Fn11061(m, W, dc)
	a = m.M
	if ar == 0 {
		ad = W
		ae = db
		af = ap
		goto g
	}
	dd = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[129])))
	hj = m.Env.PyDict_SetItem(m, hi, dc, ar)
	a = m.M
	if !(dd <= hj) {
		Q = 0
		R = W
		S = db
		T = ar
		U = dd
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto B
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
B:
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[140])))
	J = Fn11062(m, hl)
	a = m.M
	if J == 0 {
		g = bk
		h = 9
		goto a
	}
	hm = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[147])))
	hn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dj == 0 {
		goto aS
	}
	ho = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, J, di)
	a = m.M
	C = ho
aT:
	if C != 0 {
		goto aU
	}
	ad = J
	ae = 9
	af = 0
	goto g
aS:
	hp = m.Env.PyObject_GetAttr(m, J, di)
	a = m.M
	C = hp
	goto aT
aU:
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dk {
		goto D
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dl
	if dl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	hq = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[148])))
	hr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dn == 0 {
		goto aV
	}
	hs = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, C, dm)
	a = m.M
	X = hs
aW:
	if X != 0 {
		goto aX
	}
	dy = 9
	dz = C
	dA = 0
aY:
	dB = 0
	ej = dB
	ek = dy
	el = dz
	em = dA
	en = dB
aZ:
	eo = 0
	aT = ej
	aU = ek
	aV = el
	aW = eo
	aX = em
	aY = en
	aZ = eo
	goto w
aV:
	ht = m.Env.PyObject_GetAttr(m, C, dm)
	a = m.M
	X = ht
	goto aW
d:
	k = w
	l = x
	n = y
	o = z
	p = A
	q = B
	r = 0
	goto b
E:
	fF = 0
	aw = u
	ag = v
	ax = 10
	ay = fD
	az = fF
	aA = s
	aB = fE
	aC = fF
	goto h
F:
	bu = 0
	bv = bu
	bw = 20
	bx = bu
	by = fC
	bz = bu
	bA = bu
	goto aQ
a0:
	ep = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[144])))
	as = Fn11062(m, h2)
	a = m.M
	if as != 0 {
		goto a1
	}
	k = c
	l = f
	n = 59
	o = b
	p = e
	q = ep
	r = 0
	goto b
a2:
	bl = 9
	dC = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[149])))
	hu = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[150])))
	u = Fn11065(m, v, s, dE, dE, hu, dC)
	a = m.M
	if u != 0 {
		goto a3
	}
	dF = 0
	k = dF
	l = v
	n = bl
	o = i
	p = s
	q = dC
	r = dF
	goto b
aX:
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		goto G
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	dq = 9
	dr = 0
	i = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if i == 0 {
		ds = 0
		Q = dr
		R = X
		S = dq
		T = ds
		U = ds
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dv + 1
a4:
	s = Fn11063(m, i)
	a = m.M
	if s == 0 {
		Q = dr
		R = i
		S = dq
		T = i
		U = 0
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	v = Fn11064(m, s)
	a = m.M
	if v != 0 {
		goto a2
	}
	dy = 9
	dz = i
	dA = s
	goto aY
a3:
	if s == i {
		goto a5
	}
	dG = 0
	hv = m.G1
	hw = m.Env.PyDict_SetItemString(m, u, hv+88144, i)
	a = m.M
	if hw < dG {
		w = u
		x = v
		y = bl
		z = i
		A = s
		B = dG
		goto d
	}
a5:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto J
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	b4 = 0
	aJ = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[151])))
	hy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[150])))
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[129])))
	hA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[152])))
	K = Fn11066(m, aJ+881584, b4, hx, b4, hy, hz, hA)
	a = m.M
	if K == 0 {
		fD = b4
		fE = 0
		goto E
	}
	hB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hD = m.G9
	hE = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[153])))
	if hC != hD {
		goto a6
	}
	hF = m.Env.PyDict_SetItem(m, u, dJ, K)
	a = m.M
	dK = hF
a7:
	dL = 0
	if dL <= dK {
		goto a8
	}
	fD = K
	fE = dL
	goto E
a6:
	hG = m.Env.PyObject_SetItem(m, u, dJ, K)
	a = m.M
	dK = hG
	goto a7
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dM {
		goto K
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dN
	if dN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[149])))
	Y = Fn11067(m, v, hI, s, u)
	a = m.M
	if Y == 0 {
		Q = u
		R = v
		S = bl
		T = 0
		U = s
		goto f
	}
	hJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	dO = 0
	dP = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[129])))
	hL = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[149])))
	hM = m.Env.PyDict_SetItem(m, hK, hL, Y)
	a = m.M
	if hM < dO {
		w = u
		x = v
		y = bl
		z = Y
		A = s
		B = dO
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dQ {
		goto L
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dR
	if dR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dU {
		goto N
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dV
	if dV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	dW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dW {
		goto O
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	if dX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[140])))
	L = Fn11062(m, hO)
	a = m.M
	if L == 0 {
		g = 1
		h = 20
		goto a
	}
	hP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[154])))
	hQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dZ == 0 {
		goto a9
	}
	hR = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, L, dY)
	a = m.M
	D = hR
ba:
	if D == 0 {
		fC = L
		goto F
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	hT = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[155])))
	hU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if d3 == 0 {
		goto bb
	}
	hV = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, D, d2)
	a = m.M
	Z = hV
bc:
	if Z != 0 {
		goto bd
	}
	ad = D
	ae = 20
	af = 0
	goto g
a9:
	hS = m.Env.PyObject_GetAttr(m, L, dY)
	a = m.M
	D = hS
	goto ba
bb:
	hW = m.Env.PyObject_GetAttr(m, D, d2)
	a = m.M
	Z = hW
	goto bc
bd:
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto Q
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	j = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if j == 0 {
		fC = Z
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d6 {
		goto R
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d7
	if d7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d8 + 1
be:
	bm = 20
	c = Fn11063(m, j)
	a = m.M
	if c == 0 {
		d9 = 0
		Q = d9
		R = j
		S = bm
		T = d9
		U = j
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	ec = 0
	e = Fn11064(m, c)
	a = m.M
	if e == 0 {
		b5 = 0
		k = c
		l = j
		n = bm
		o = b5
		p = b5
		q = ec
		r = b5
		goto b
	}
	b6 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[155])))
	hX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[150])))
	hY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[156])))
	b = Fn11065(m, e, c, ed, ed, hX, hY)
	a = m.M
	if b == 0 {
		ee = 0
		k = c
		l = j
		n = bm
		o = ee
		p = e
		q = ec
		r = ee
		goto b
	}
	if c == j {
		goto bf
	}
	ef = 0
	hZ = m.G1
	h0 = m.Env.PyDict_SetItemString(m, b, hZ+88144, j)
	a = m.M
	if h0 < ef {
		w = c
		x = j
		y = bm
		z = b
		A = e
		B = ef
		goto d
	}
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	ei = 0
	f = m.Env.PyList_New(m, ei)
	a = m.M
	if f != 0 {
		goto a0
	}
	ej = c
	ek = 20
	el = b
	em = e
	en = ei
	goto aZ
a1:
	aa = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = h5
	jQ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = jS
	h6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = h6
	aK = Fn11068(m, d+48, 10)
	a = m.M
	if aK == 0 {
		k = c
		l = f
		n = 60
		o = b
		p = e
		q = ep
		r = as
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = as
	at = Fn11069(m, h8, d+52, -2147483646)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eq {
		goto U
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = er
	if er != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	eu = 0
	if at == 0 {
		k = c
		l = f
		n = 58
		o = b
		p = e
		q = 0
		r = eu
		goto b
	}
	ev = 57
	ab = m.Env.PySet_New(m, at)
	a = m.M
	if ab == 0 {
		k = c
		l = f
		n = ev
		o = b
		p = e
		q = at
		r = eu
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = m.G9
	ib = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[165])))
	if h9 != ia {
		goto bg
	}
	ic = m.Env.PyDict_SetItem(m, b, ey, ab)
	a = m.M
	ez = ic
bh:
	eA = 0
	if eA <= ez {
		goto bi
	}
	aw = c
	ag = f
	ax = ev
	ay = b
	az = ab
	aA = e
	aB = eA
	aC = 0
	goto h
bg:
	id = m.Env.PyObject_SetItem(m, b, ey, ab)
	a = m.M
	ez = id
	goto bh
bi:
	eB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eB {
		goto X
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eC
	if eC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	bn = 78
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		Q = c
		R = f
		S = bn
		T = b
		U = e
		goto f
	}
	eD = 0
	eE = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[166])))
	ig = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[167])))
	ih = m.Env.PyDict_SetItem(m, E, ie, ig)
	a = m.M
	if !(eD <= ih) {
		aw = c
		ag = f
		ax = bn
		ay = b
		az = E
		aA = e
		aB = eD
		aC = 0
		goto h
	}
	eF = 0
	aL = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[168])))
	ij = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[150])))
	ik = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[129])))
	il = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[169])))
	F = Fn11066(m, aL+881600, 1, ii, eF, ij, ik, il)
	a = m.M
	if F == 0 {
		aw = c
		ag = f
		ax = bn
		ay = b
		az = E
		aA = e
		aB = eF
		aC = 0
		goto h
	}
	im = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	in = m.Env.PyList_Append(m, f, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = E
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aM + 1
	if aM == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	eG = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[170])))
	iq = Fn11070(m, b, ip, F)
	a = m.M
	if !(eG <= iq) {
		k = c
		l = f
		n = bn
		o = b
		p = e
		q = F
		r = eG
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eH {
		goto Y
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eI
	if eI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	eJ = 83
	bo = 0
	aN = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
	is = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[150])))
	it = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[129])))
	iu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[172])))
	N = Fn11066(m, aN+881616, bo, ir, bo, is, it, iu)
	a = m.M
	if N == bo {
		w = c
		x = f
		y = eJ
		z = b
		A = e
		B = bo
		goto d
	}
	iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ix = m.G9
	iy = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[173])))
	if iw != ix {
		goto bj
	}
	iz = m.Env.PyDict_SetItem(m, b, eK, N)
	a = m.M
	eL = iz
bk:
	eM = 0
	if eM <= eL {
		goto bl
	}
	k = c
	l = f
	n = eJ
	o = b
	p = e
	q = N
	r = eM
	goto b
bj:
	iA = m.Env.PyObject_SetItem(m, b, eK, N)
	a = m.M
	eL = iA
	goto bk
bl:
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	eP = 87
	bp = 0
	aO = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[174])))
	iC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[150])))
	iD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[129])))
	iE = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
	G = Fn11066(m, aO+881632, bp, iB, bp, iC, iD, iE)
	a = m.M
	if G == bp {
		w = c
		x = f
		y = eP
		z = b
		A = e
		B = bp
		goto d
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iG = m.Env.PyList_Append(m, f, G)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iI = m.G9
	iJ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[176])))
	if iH != iI {
		goto bm
	}
	iK = m.Env.PyDict_SetItem(m, b, eQ, G)
	a = m.M
	eR = iK
bn:
	eS = 0
	if eS <= eR {
		goto bo
	}
	k = c
	l = f
	n = eP
	o = b
	p = e
	q = G
	r = eS
	goto b
bm:
	iL = m.Env.PyObject_SetItem(m, b, eQ, G)
	a = m.M
	eR = iL
	goto bn
bo:
	eT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eT {
		goto aa
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eU
	if eU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	eV = 90
	bq = 0
	aP = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[177])))
	iN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[150])))
	iO = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[129])))
	iP = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[178])))
	H = Fn11066(m, aP+881648, bq, iM, bq, iN, iO, iP)
	a = m.M
	if H == bq {
		w = c
		x = f
		y = eV
		z = b
		A = e
		B = bq
		goto d
	}
	iQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	iR = m.Env.PyList_Append(m, f, H)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iT = m.G9
	iU = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[179])))
	if iS != iT {
		goto bp
	}
	iV = m.Env.PyDict_SetItem(m, b, eW, H)
	a = m.M
	eX = iV
bq:
	eY = 0
	if eY <= eX {
		goto br
	}
	k = c
	l = f
	n = eV
	o = b
	p = e
	q = H
	r = eY
	goto b
bp:
	iW = m.Env.PyObject_SetItem(m, b, eW, H)
	a = m.M
	eX = iW
	goto bq
br:
	eZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eZ {
		goto ab
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e0
	if e0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	e1 = 105
	br = 0
	aQ = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[180])))
	iY = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[150])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[181])))
	O = Fn11066(m, aQ+881664, br, iX, br, iY, iZ, i0)
	a = m.M
	if O == br {
		w = c
		x = f
		y = e1
		z = b
		A = e
		B = br
		goto d
	}
	i1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i3 = m.G9
	i4 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[182])))
	if i2 != i3 {
		goto bs
	}
	i5 = m.Env.PyDict_SetItem(m, b, e2, O)
	a = m.M
	e3 = i5
bt:
	e4 = 0
	if e4 <= e3 {
		goto bu
	}
	k = c
	l = f
	n = e1
	o = b
	p = e
	q = O
	r = e4
	goto b
bs:
	i6 = m.Env.PyObject_SetItem(m, b, e2, O)
	a = m.M
	e3 = i6
	goto bt
bu:
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e5 {
		goto ac
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e6
	if e6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	e7 = 119
	bs = 0
	aR = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[183])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[150])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[129])))
	ja = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[184])))
	I = Fn11066(m, aR+881680, bs, i7, bs, i8, i9, ja)
	a = m.M
	if I == bs {
		w = c
		x = f
		y = e7
		z = b
		A = e
		B = bs
		goto d
	}
	jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	jc = m.Env.PyList_Append(m, f, I)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	je = m.G9
	jf = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[185])))
	if jd != je {
		goto bv
	}
	jg = m.Env.PyDict_SetItem(m, b, e8, I)
	a = m.M
	e9 = jg
bw:
	fa = 0
	if fa <= e9 {
		goto bx
	}
	k = c
	l = f
	n = e7
	o = b
	p = e
	q = I
	r = fa
	goto b
bv:
	jh = m.Env.PyObject_SetItem(m, b, e8, I)
	a = m.M
	e9 = jh
	goto bw
bx:
	fb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fb {
		goto ad
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fc
	if fc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	b7 = 122
	bt = 0
	aS = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[186])))
	jj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[150])))
	jk = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[129])))
	jl = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[187])))
	au = Fn11066(m, aS+881696, bt, ji, bt, jj, jk, jl)
	a = m.M
	if au == bt {
		w = c
		x = f
		y = b7
		z = b
		A = e
		B = bt
		goto d
	}
	jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fd
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[188])))
	ac = Fn11069(m, jo, d+52, -2147483647)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fe {
		goto ae
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ff
	if ff != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	if ac == 0 {
		w = c
		x = f
		y = b7
		z = b
		A = e
		B = fd
		goto d
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G9
	jr = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[189])))
	if jp != jq {
		goto by
	}
	js = m.Env.PyDict_SetItem(m, b, fg, ac)
	a = m.M
	fh = js
bz:
	fi = 0
	if fi <= fh {
		goto bA
	}
	k = c
	l = f
	n = b7
	o = b
	p = e
	q = ac
	r = fi
	goto b
by:
	jt = m.Env.PyObject_SetItem(m, b, fg, ac)
	a = m.M
	fh = jt
	goto bz
bA:
	fj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fj {
		goto af
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fk
	if fk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[155])))
	P = Fn11067(m, e, jv, c, b)
	a = m.M
	if P == 0 {
		Q = c
		R = f
		S = 20
		T = b
		U = e
		goto f
	}
	jw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	Fn11071(m, f, P)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		goto ag
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	fn = 0
	fo = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[129])))
	jy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[155])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, P)
	a = m.M
	if !(fn <= jz) {
		aT = c
		aU = 20
		aV = b
		aW = 0
		aX = e
		aY = P
		aZ = fn
		goto w
	}
	fp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fp {
		goto ah
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fq
	if fq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	fr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fr {
		goto ai
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	if fs != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ai:
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto aj
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fu
	if fu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto ak
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		goto c
	}
	fx = 0
	fy = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[129])))
	jB = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[190])))
	jC = m.Env.PyDict_SetItem(m, jA, jB, av)
	a = m.M
	if !(fx <= jC) {
		fz = 0
		bB = av
		bC = 1
		bD = fz
		bE = fx
		bF = fz
		goto aR
	}
	fA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fA {
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	if fB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
ap:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK != 0 {
		goto e
	}
	jL = m.G1
	jM = m.G3
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	m.Env.PyErr_SetString(m, jN, jL+19009)
	a = m.M
	goto e
ar:
	f5 = 0
	goto as
}
