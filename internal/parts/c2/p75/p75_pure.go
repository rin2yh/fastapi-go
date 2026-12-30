//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p74"
	"unsafe"
)

func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, B, al, l, C, u, D, v, E, am, an, w, F, x, G int32
	var n, ao, ap, aq, ar, as, H, y, z, I, at, J, K, A, e, f int32
	var au, av, aw, ax, L, c, N, h, O, ay, az, o, P, Q, R, S int32
	var aA, T, aB, U, aC, aD, d, p, aE, q, V, W, X, Y, Z, i int32
	var aa, g, ab, ac, ad, ae, j, r, aF, aG, aH, s, af, ag, t, ah int32
	var ai, aj, k int32
	var aI int64
	_, _ = aq, aH
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124398, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aj = m.G1
	Fn761(m, aj+102089, 220, aj+3916)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 102132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+124398, b+32)
	a = m.M
	goto b
s:
	j = e + 2
	goto a
t:
	j = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if o != 0 {
		goto v
	}
	i = 221
f:
	aa = m.G1
	Fn761(m, aa+102089, i, aa+3916)
	a = m.M
	g = 0
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
x:
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if at == 0 {
		j = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto x
	}
	A = J
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = A
	f = b + 72 + A<<2
y:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au == 0 {
		j = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if av != 0 {
		goto z
	}
	j = e + 1
	goto a
p:
	ar = m.G1
	as = Fn848(m, l3, C, b+56, b+72, l2, l, ar+102132)
	a = m.M
	if as < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	am = m.G1
	an = Fn848(m, l3, C, b+56, b+72, l2, l, am+102132)
	a = m.M
	if an < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
z:
	aw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aw == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ax == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto y
	}
	goto e
v:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aA = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if U == 0 {
		goto E
	}
	aC = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aC
F:
	p = 222
	if d == 0 {
		i = p
		goto f
	}
	aE = m.Env.PyObject_DelItem(m, d, h)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE < 0 {
		goto G
	}
	if 1073741823 < q {
		goto o
	}
	V = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto k
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
	goto k
E:
	aD = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aD
	goto F
G:
	if 1073741823 < q {
		i = p
		goto f
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = p
	goto f
}
func Fn2425(m *base.Module) int32 {
	a := m.M
	var bp, b, an, c, w, bq, br, bs, bt, bu, bv, ao, x, bw, bx, by int32
	var bz, bA, bB, ap, y, bC, bD, bE, bF, bG, bH, aq, K, bI, bJ, bK int32
	var bL, bM, ar, z, bN, bO, bP, bQ, bR, bS, as, p, bT, bU, bV, bW int32
	var bX, bY, bZ, at, i, b0, b1, b2, b3, b4, b5, b6, b7, au, q, b8 int32
	var b9, ca, cb, cc, cd, ce, av, A, cf, cg, ch, ci, cj, ck, aw, L int32
	var cl, cm, cn, co, cp, ax, r, cq, cr, cs, ct, cu, cv, cw, ay, f int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, az, N, cG, cH, cI, cJ, cK int32
	var aA, s, cL, cM, cN, cO, cP, cQ, aB, O, cR, cS, cT, cU, cV, aC int32
	var P, cW, cX, cY, cZ, c0, aD, Q, c1, c2, c3, c4, c5, aE, j, c6 int32
	var c7, c8, c9, da, db, dc, dd, aF, B, de, df, dg, dh, di, dj, aG int32
	var C, dk, dl, dm, dn, do, dp, aH, R, dq, dr, ds, dt, du, aI, S int32
	var dv, dw, dx, dy, dz, aJ, k, dA, dB, dC, dD, dE, dF, dG, dH, aK int32
	var l, dI, dJ, dK, dL, dM, dN, dO, dP, aL, g, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, aM, n, dZ, d0, d1, d2, d3, d4, d5, d6, aN, D int32
	var d7, aO, d8, d9, ea, eb, aP, d, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, aQ, T, eo, ep, eq, er, es, aR, U, et, eu, ev int32
	var ew, ex, aS, V, ey, ez, eA, eB, eC, aT, W, eD, eE, eF, eG, eH int32
	var aU, e, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aV, X, eT int32
	var eU, eV, eW, eX, aW, Y, eY, eZ, e0, e1, e2, aX, Z, e3, e4, e5 int32
	var e6, e7, aY, aa, e8, e9, fa, fb, fc, aZ, ab, fd, fe, ff, fg, fh int32
	var a0, ac, fi, fj, fk, fl, fm, a1, ad, fn, fo, fp, fq, fr, a2, E int32
	var fs, ft, fu, fv, fw, fx, a3, F, fy, fz, fA, fB, fC, fD, a4, ae int32
	var fE, fF, fG, fH, fI, a5, G, fJ, fK, fL, fM, fN, fO, a6, af, fP int32
	var fQ, fR, fS, fT, a7, ag, fU, fV, fW, fX, fY, a8, H, fZ, f0, f1 int32
	var f2, f3, f4, a9, I, f5, f6, f7, f8, f9, ga, ba, t, gb, gc, gd int32
	var ge, gf, gg, gh, bb, o, gi, gj, gk, gl, gm, gn, gp, gq, bc, u int32
	var gr, gs, gt, gu, gv, gw, gx, bd, J, gy, gz, gA, gB, gC, gD, be int32
	var v, gE, gF, gG, gH, gI, gJ, gK, bf, h, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, bg, ah, gU, gV, gW, gX, gY, bh, ai, gZ, g0, g1, g2 int32
	var g3, bi, aj, g4, g5, g6, g7, g8, bj, bk, bl, al, bm, am, bn, bo int32
	var ak int32
	var g9 int64
	bp = m.G0
	b = bp - 272
	m.G0 = b
	an = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ak = an
		goto b
	}
	w = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	ao = Fn2444(m, b+236, b+240, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))) = ao
	if ao == 0 {
		goto a
	}
	x = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	ap = Fn2444(m, b+232, b+240, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))) = ap
	if ap == 0 {
		goto a
	}
	y = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	aq = Fn2444(m, b+228, b+240, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))) = aq
	if aq == 0 {
		goto a
	}
	K = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	ar = Fn2444(m, b+224, b+240, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24]))) = ar
	if ar == 0 {
		goto a
	}
	z = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	as = Fn2444(m, b+220, b+240, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29]))) = as
	if as == 0 {
		goto a
	}
	p = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	at = Fn2444(m, b+216, b+240, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = at
	if at == 0 {
		goto a
	}
	i = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	au = Fn2444(m, b+212, b+240, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	av = Fn2444(m, b+208, b+240, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44]))) = av
	if av == 0 {
		goto a
	}
	A = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	aw = Fn2444(m, b+204, b+240, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48]))) = aw
	if aw == 0 {
		goto a
	}
	L = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	co = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	cp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[51])))
	ax = Fn2444(m, b+200, b+240, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[52]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	ay = Fn2444(m, b+196, b+240, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58]))) = ay
	if ay == 0 {
		goto a
	}
	f = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	az = Fn2444(m, b+192, b+240, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	aA = Fn2444(m, b+188, b+240, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68]))) = aA
	if aA == 0 {
		goto a
	}
	s = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cL
	g9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = g9
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	aB = Fn2444(m, b+184, b+240, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	cV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	aC = Fn2444(m, b+180, b+240, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79]))) = aC
	if aC == 0 {
		goto a
	}
	P = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[81])))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	aD = Fn2444(m, b+176, b+240, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83]))) = aD
	if aD == 0 {
		goto a
	}
	Q = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[85])))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[86])))
	aE = Fn2444(m, b+172, b+240, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[87]))) = aE
	if aE == 0 {
		goto a
	}
	j = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	aF = Fn2444(m, b+168, b+240, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))) = aF
	if aF == 0 {
		goto a
	}
	B = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	aG = Fn2444(m, b+164, b+240, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97]))) = aG
	if aG == 0 {
		goto a
	}
	C = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	do = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	dp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[100])))
	aH = Fn2444(m, b+160, b+240, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101]))) = aH
	if aH == 0 {
		goto a
	}
	R = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	du = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104])))
	aI = Fn2444(m, b+156, b+240, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105]))) = aI
	if aI == 0 {
		goto a
	}
	S = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	dy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107])))
	dz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[108])))
	aJ = Fn2444(m, b+152, b+240, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109]))) = aJ
	if aJ == 0 {
		goto a
	}
	k = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	aK = Fn2444(m, b+148, b+240, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = aK
	if aK == 0 {
		goto a
	}
	l = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	aL = Fn2444(m, b+144, b+240, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119]))) = aL
	if aL == 0 {
		goto a
	}
	g = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	aM = Fn2444(m, b+140, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124]))) = aM
	if aM == 0 {
		goto a
	}
	n = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	aN = Fn2444(m, b+136, b+240, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = aN
	if aN == 0 {
		goto a
	}
	D = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d7
	aO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	aP = Fn2444(m, b+132, b+240, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[132]))) = aP
	if aP == 0 {
		goto a
	}
	d = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	aQ = Fn2444(m, b+128, b+240, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))) = aQ
	if aQ == 0 {
		goto a
	}
	T = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[77])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[142])))
	aR = Fn2444(m, b+124, b+240, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[143]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	ew = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	ex = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[146])))
	aS = Fn2444(m, b+120, b+240, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	eB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	eC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150])))
	aT = Fn2444(m, b+116, b+240, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[151]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	eG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[153])))
	eH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[154])))
	aU = Fn2444(m, b+112, b+240, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[155]))) = aU
	if aU == 0 {
		goto a
	}
	e = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eS
	aV = Fn2444(m, b+108, b+240, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))) = aV
	if aV == 0 {
		goto a
	}
	X = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	eW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[167])))
	eX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[168])))
	aW = Fn2444(m, b+104, b+240, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[169]))) = aW
	if aW == 0 {
		goto a
	}
	Y = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[156])))
	e2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[171])))
	aX = Fn2444(m, b+100, b+240, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[172]))) = aX
	if aX == 0 {
		goto a
	}
	Z = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[157])))
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	aY = Fn2444(m, b+96, b+240, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[158])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[177])))
	aZ = Fn2444(m, b+92, b+240, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[178]))) = aZ
	if aZ == 0 {
		goto a
	}
	ab = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	fg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[159])))
	fh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
	a0 = Fn2444(m, b+88, b+240, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181]))) = a0
	if a0 == 0 {
		goto a
	}
	ac = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	fl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[160])))
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[180])))
	a1 = Fn2444(m, b+84, b+240, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[183]))) = a1
	if a1 == 0 {
		goto a
	}
	ad = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	fq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[161])))
	fr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[171])))
	a2 = Fn2444(m, b+80, b+240, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[185]))) = a2
	if a2 == 0 {
		goto a
	}
	E = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[188])))
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[189])))
	a3 = Fn2444(m, b+76, b+240, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190]))) = a3
	if a3 == 0 {
		goto a
	}
	F = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	fC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[192])))
	fD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
	a4 = Fn2444(m, b+72, b+240, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[194]))) = a4
	if a4 == 0 {
		goto a
	}
	ae = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[112])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[196])))
	a5 = Fn2444(m, b+68, b+240, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[197]))) = a5
	if a5 == 0 {
		goto a
	}
	G = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	fN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	fO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[199])))
	a6 = Fn2444(m, b+64, b+240, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[200]))) = a6
	if a6 == 0 {
		goto a
	}
	af = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	fS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	fT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[202])))
	a7 = Fn2444(m, b+60, b+240, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[203]))) = a7
	if a7 == 0 {
		goto a
	}
	ag = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[205])))
	a8 = Fn2444(m, b+56, b+240, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[206]))) = a8
	if a8 == 0 {
		goto a
	}
	H = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	f4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[208])))
	a9 = Fn2444(m, b+52, b+240, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[209]))) = a9
	if a9 == 0 {
		goto a
	}
	I = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	ga = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	ba = Fn2444(m, b+48, b+240, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[212]))) = ba
	if ba == 0 {
		goto a
	}
	t = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	gg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	gh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	bb = Fn2444(m, b+44, b+240, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215]))) = bb
	if bb == 0 {
		goto a
	}
	o = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	gp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	gq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	bc = Fn2444(m, b+40, b+240, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218]))) = bc
	if bc == 0 {
		goto a
	}
	u = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	gw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	gx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[220])))
	bd = Fn2444(m, b+36, b+240, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[221]))) = bd
	if bd == 0 {
		goto a
	}
	J = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	gC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	gD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[223])))
	be = Fn2444(m, b+32, b+240, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[224]))) = be
	if be == 0 {
		goto a
	}
	v = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	gK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	bf = Fn2444(m, b+28, b+240, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[227]))) = bf
	if bf == 0 {
		goto a
	}
	h = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	bg = Fn2444(m, b+24, b+240, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230]))) = bg
	if bg == 0 {
		goto a
	}
	ah = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	gX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[112])))
	gY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[232])))
	bh = Fn2444(m, b+20, b+240, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[233]))) = bh
	if bh == 0 {
		goto a
	}
	ai = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[235])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[236])))
	bi = Fn2444(m, b+16, b+240, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[237]))) = bi
	if bi == 0 {
		goto a
	}
	aj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[239])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[240])))
	bj = Fn2444(m, b+12, b+240, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[241]))) = bj
	if bj == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		ak = 0
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	al = 0
	if bl == al {
		bo = al
		goto c
	}
	ak = al
b:
	m.G0 = b + 272
	return ak
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = bo
	goto b
a:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		ak = an
		goto b
	}
	am = -1
	bn = bm + am
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		ak = am
		goto b
	}
	bo = am
	goto c
}
func Fn5634(m *base.Module) int32 {
	a := m.M
	var cP, b, af, cQ, ag, ah, cR, ai, aj, ak, cS, al, am, cT, an, y int32
	var cU, cV, ao, q, cW, cX, cY, ap, aq, cZ, ar, as, c0, at, z, c1 int32
	var c2, au, A, c3, c4, av, k, c5, c6, c7, c8, aw, B, c9, da, ax int32
	var C, db, dc, ay, D, dd, de, az, aA, df, aB, E, dg, dh, aC, aD int32
	var di, aE, F, dj, aF, aG, dk, aH, G, dl, dm, aI, r, dn, do, dp int32
	var aJ, aK, dq, aL, aM, dr, aN, aO, ds, aP, H, dt, du, aQ, s, dv int32
	var dw, dx, aR, aS, dy, aT, aU, dz, aV, d, dA, dB, dC, dD, dE, dF int32
	var dG, aW, l, dH, dI, dJ, dK, aX, f, dL, dM, dN, dO, dP, dQ, aY int32
	var aZ, dR, a0, a1, dS, a2, g, dT, dU, dV, dW, dX, dY, a3, h, dZ int32
	var d0, d1, d2, d3, d4, a4, c, d5, d6, d7, d8, d9, ea, eb, a5, a6 int32
	var ec, a7, I, ed, ee, a8, J, ef, eg, a9, ba, eh, bb, bc, ei, bd int32
	var be, ej, bf, bg, ek, bh, i, el, em, en, eo, ep, eq, bi, bj, er int32
	var bk, bl, es, bm, bn, et, bo, K, eu, ev, bp, n, ew, ex, ey, ez int32
	var bq, br, eA, bs, L, eB, eC, bt, bu, eD, bv, t, eE, eF, eG, bw int32
	var N, eH, eI, bx, u, eJ, eK, eL, by, O, eM, eN, bz, bA, eO, bB int32
	var P, eP, eQ, bC, e, eR, eS, eT, eU, eV, eW, eX, bD, v, eY, eZ int32
	var e0, bE, bF, e1, bG, Q, e2, e3, bH, w, e4, e5, bI, bJ, e6, bK int32
	var bL, e7, bM, bN, e8, bO, o, e9, fa, fb, fc, bP, bQ, fd, bR, p int32
	var fe, ff, fg, fh, bS, fi, bT, fj, bU, x, fk, fl, fm, bV, R, fn int32
	var fo, bW, S, fp, fq, bX, T, fr, bY, U, fs, ft, bZ, b0, fu, b1 int32
	var fv, b2, fw, b3, V, fx, fy, b4, W, fz, fA, b5, b6, b7, b8, fB int32
	var b9, fC, ca, fD, cb, fE, cc, fF, cd, fG, ce, fH, cf, fI, cg, fJ int32
	var ch, fK, ci, fL, cj, fM, ck, fN, cl, fO, cm, fP, cn, fQ, co, fR int32
	var cp, fS, cq, fT, cr, fU, cs, fV, ct, fW, cu, fX, cv, fY, cw, fZ int32
	var cx, j, f0, f1, f2, f3, f4, f5, cy, cz, cA, f6, f7, cB, f8, f9 int32
	var cC, ga, gb, cD, X, gc, gd, cE, Y, ge, gf, cF, Z, gg, gh, cG int32
	var aa, gi, gj, cH, ab, gk, gl, cI, ac, gm, gn, cJ, ad, gp, gq, cK int32
	var ae, gr, gs, cL, cM, gt, cN, cO int32
	var gu, gv, gw, gx, gy, gz int64
	cP = m.G0
	b = cP - 48
	m.G0 = b
	af = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[243]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[244])))
	ai = m.G5
	aj = m.Env.PySlice_New(m, ai, cR, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[245]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[247]))) = al
	if al == 0 {
		goto a
	}
	am = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	an = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[249]))) = an
	if an == 0 {
		goto a
	}
	y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[252]))) = ao
	if ao == 0 {
		goto a
	}
	q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cY
	ap = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[254]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[256]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[257]))) = at
	if at == 0 {
		goto a
	}
	z = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[260]))) = au
	if au == 0 {
		goto a
	}
	A = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[262]))) = av
	if av == 0 {
		goto a
	}
	k = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	aw = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265]))) = aw
	if aw == 0 {
		goto a
	}
	B = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268]))) = ax
	if ax == 0 {
		goto a
	}
	C = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	ay = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270]))) = ay
	if ay == 0 {
		goto a
	}
	D = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[273]))) = az
	if az == 0 {
		goto a
	}
	aA = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[275]))) = aB
	if aB == 0 {
		goto a
	}
	E = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[278]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[280]))) = aE
	if aE == 0 {
		goto a
	}
	F = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	gu = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gu
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[283]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[285]))) = aH
	if aH == 0 {
		goto a
	}
	G = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	aI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[287]))) = aI
	if aI == 0 {
		goto a
	}
	r = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	aJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288]))) = aJ
	if aJ == 0 {
		goto a
	}
	aK = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	aL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[289]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[291]))) = aN
	if aN == 0 {
		goto a
	}
	aO = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[293]))) = aP
	if aP == 0 {
		goto a
	}
	H = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[296]))) = aQ
	if aQ == 0 {
		goto a
	}
	s = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	aR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[300]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[302]))) = aT
	if aT == 0 {
		goto a
	}
	aU = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	aV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[304]))) = aV
	if aV == 0 {
		goto a
	}
	d = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dG
	aW = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310]))) = aW
	if aW == 0 {
		goto a
	}
	l = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dK
	aX = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315]))) = aX
	if aX == 0 {
		goto a
	}
	f = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dQ
	aY = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316]))) = aY
	if aY == 0 {
		goto a
	}
	aZ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dR
	a0 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[318]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	a2 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[320]))) = a2
	if a2 == 0 {
		goto a
	}
	g = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY
	a3 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[325]))) = a3
	if a3 == 0 {
		goto a
	}
	h = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4
	a4 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327]))) = a4
	if a4 == 0 {
		goto a
	}
	c = m.G1
	gv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gv
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	a5 = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ec
	a7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[332]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	a8 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[334]))) = a8
	if a8 == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	a9 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[337]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	bb = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[339]))) = bb
	if bb == 0 {
		goto a
	}
	bc = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ei
	bd = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[341]))) = bd
	if bd == 0 {
		goto a
	}
	be = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	bf = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[342]))) = bf
	if bf == 0 {
		goto a
	}
	bg = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	bh = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[344]))) = bh
	if bh == 0 {
		goto a
	}
	i = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	bi = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[347]))) = bi
	if bi == 0 {
		goto a
	}
	bj = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	bk = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[349]))) = bk
	if bk == 0 {
		goto a
	}
	bl = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	bm = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[351]))) = bm
	if bm == 0 {
		goto a
	}
	bn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	bo = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[352]))) = bo
	if bo == 0 {
		goto a
	}
	K = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	bp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[355]))) = bp
	if bp == 0 {
		goto a
	}
	n = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ez
	bq = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[356]))) = bq
	if bq == 0 {
		goto a
	}
	br = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	bs = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[358]))) = bs
	if bs == 0 {
		goto a
	}
	L = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	bt = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[359]))) = bt
	if bt == 0 {
		goto a
	}
	bu = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	bv = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[361]))) = bv
	if bv == 0 {
		goto a
	}
	t = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	bw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[362]))) = bw
	if bw == 0 {
		goto a
	}
	N = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	bx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[364]))) = bx
	if bx == 0 {
		goto a
	}
	u = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eL
	by = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[365]))) = by
	if by == 0 {
		goto a
	}
	O = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	bz = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[366]))) = bz
	if bz == 0 {
		goto a
	}
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	bB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[368]))) = bB
	if bB == 0 {
		goto a
	}
	P = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	bC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[370]))) = bC
	if bC == 0 {
		goto a
	}
	e = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX
	bD = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[373]))) = bD
	if bD == 0 {
		goto a
	}
	v = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	bE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[377]))) = bE
	if bE == 0 {
		goto a
	}
	bF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	bG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[378]))) = bG
	if bG == 0 {
		goto a
	}
	Q = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[379]))) = bH
	if bH == 0 {
		goto a
	}
	w = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	gw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = gw
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e5
	bI = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[383]))) = bI
	if bI == 0 {
		goto a
	}
	bJ = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e6
	bK = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[384]))) = bK
	if bK == 0 {
		goto a
	}
	bL = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e7
	bM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[385]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	bO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[387]))) = bO
	if bO == 0 {
		goto a
	}
	o = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fc
	bP = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[388]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	bR = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[390]))) = bR
	if bR == 0 {
		goto a
	}
	p = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fh
	bS = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[392]))) = bS
	if bS == 0 {
		goto a
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fi
	bT = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	bU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[393]))) = bU
	if bU == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fm
	bV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[394]))) = bV
	if bV == 0 {
		goto a
	}
	R = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	bW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[396]))) = bW
	if bW == 0 {
		goto a
	}
	S = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	bX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[398]))) = bX
	if bX == 0 {
		goto a
	}
	T = m.G1
	gx = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gx
	fr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	bY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[401]))) = bY
	if bY == 0 {
		goto a
	}
	U = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	bZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[402]))) = bZ
	if bZ == 0 {
		goto a
	}
	b0 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	b1 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[404]))) = b1
	if b1 == 0 {
		goto a
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	b2 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	b3 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[406]))) = b3
	if b3 == 0 {
		goto a
	}
	V = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	b4 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[407]))) = b4
	if b4 == 0 {
		goto a
	}
	W = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	b5 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[410]))) = b5
	if b5 == 0 {
		goto a
	}
	b6 = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gy
	b7 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[411]))) = b7
	if b7 == 0 {
		goto a
	}
	b8 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	b9 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[413]))) = b9
	if b9 == 0 {
		goto a
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	ca = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fD
	cb = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[414]))) = cb
	if cb == 0 {
		goto a
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fE
	cc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fF
	cd = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[415]))) = cd
	if cd == 0 {
		goto a
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	ce = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cf = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[416]))) = cf
	if cf == 0 {
		goto a
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fI
	cg = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	ch = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[417]))) = ch
	if ch == 0 {
		goto a
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fK
	ci = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	cj = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[419]))) = cj
	if cj == 0 {
		goto a
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	ck = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fN
	cl = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[421]))) = cl
	if cl == 0 {
		goto a
	}
	fO = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fO
	cm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	cn = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[423]))) = cn
	if cn == 0 {
		goto a
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	co = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fR
	cp = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[424]))) = cp
	if cp == 0 {
		goto a
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	cq = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	cr = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[425]))) = cr
	if cr == 0 {
		goto a
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	cs = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	ct = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[426]))) = ct
	if ct == 0 {
		goto a
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	cu = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fX
	cv = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[428]))) = cv
	if cv == 0 {
		goto a
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	cw = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fZ
	cx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[429]))) = cx
	if cx == 0 {
		goto a
	}
	j = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f5
	cy = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[436]))) = cy
	if cy == 0 {
		goto a
	}
	cz = m.G1
	gz = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gz
	cA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[438]))) = cA
	if cA == 0 {
		goto a
	}
	f6 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	f7 = m.G1
	cB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[439]))) = cB
	if cB == 0 {
		goto a
	}
	f8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = f8
	f9 = m.G1
	cC = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[440]))) = cC
	if cC == 0 {
		goto a
	}
	ga = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = m.G1
	cD = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[441]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gd
	cE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[444]))) = cE
	if cE == 0 {
		goto a
	}
	Y = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gf
	cF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[446]))) = cF
	if cF == 0 {
		goto a
	}
	Z = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	cG = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[448]))) = cG
	if cG == 0 {
		goto a
	}
	aa = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gj
	cH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[450]))) = cH
	if cH == 0 {
		goto a
	}
	ab = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	cI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[452]))) = cI
	if cI == 0 {
		goto a
	}
	ac = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	cJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[453]))) = cJ
	if cJ == 0 {
		goto a
	}
	ad = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	cK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[454]))) = cK
	if cK == 0 {
		goto a
	}
	ae = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	cL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[455]))) = cL
	if cL == 0 {
		goto a
	}
	cM = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	cN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[457]))) = cN
	if cN != 0 {
		cO = 0
		goto b
	}
a:
	cO = -1
b:
	m.G0 = b + 48
	return cO
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, fs, b, ft, ax, bB, aG, bC, fu, fv, fw, fx, fy, ay, fz, fA int32
	var fB, aH, bD, bE, fC, aI, fD, Y, bF, az, fE, fF, fG, bG, fH, fI int32
	var fJ, bH, i, fK, bI, fL, bJ, fM, fN, c, bK, bL, bM, fO, aJ, fP int32
	var Z, bN, bO, fQ, fR, fS, bP, j, fT, bQ, fU, bR, fV, fW, d, aK int32
	var bS, bT, bU, fX, aL, fY, aa, bV, bW, fZ, f0, f1, bX, k, f2, bY int32
	var f3, bZ, f4, f5, e, aM, b0, b1, b2, f6, aN, f7, ab, b3, b4, f8 int32
	var f9, ga, b5, l, gb, b6, gc, b7, gd, ge, n, aA, b8, b9, gf, gg int32
	var aO, aP, ca, cb, cc, cd, ac, ce, D, cf, cg, y, ch, ci, cj, ck int32
	var E, aQ, cl, gh, aR, gi, ad, cm, cn, gj, gk, gl, co, o, gm, cp int32
	var gn, cq, gp, gq, f, cr, cs, ct, cu, gr, aS, gs, ae, cv, cw, gt int32
	var gu, gv, cx, p, gw, cy, gx, cz, gy, gz, q, cA, cB, cC, gA, cD int32
	var gB, cE, gC, gD, F, aT, cF, cG, gE, gF, aU, aV, cH, cI, cJ, cK int32
	var G, af, cL, cM, aW, cN, cO, cP, cQ, cR, cS, aX, H, aY, cT, gG int32
	var gH, aZ, a0, cU, cV, cW, cX, cY, I, ag, cZ, r, c0, c1, c2, c3 int32
	var c4, c5, aB, a1, c6, gI, a2, gJ, ah, c7, c8, gK, gL, gM, c9, s int32
	var gN, da, gO, db, gP, gQ, g, dc, dd, de, gR, a3, gS, ai, df, dg int32
	var gT, gU, gV, dh, t, gW, di, gX, dj, gY, gZ, u, dk, dl, g0, dm int32
	var g1, dn, g2, g3, J, do, dp, g4, g5, a4, a5, dq, dr, ds, dt, K int32
	var du, dv, aj, L, dw, dx, dy, dz, dA, dB, dC, g6, g7, a6, a7, dD int32
	var dE, dF, dG, dH, dI, N, z, g8, A, dJ, v, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, aC, g9, ha, a8, a9, dU, dV, dW, dX, h, dY int32
	var dZ, w, ba, hb, hc, B, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, C, O, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, bb, bc, eu, ev, ew, bd, ex, ey, ez, eA int32
	var eB, eC, be, bf, bg, bh, bi, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, bj, bk, bl, bm, bn, bo, eR, eS, eT, eU, eV int32
	var eW, eX, eY, P, Q, R, S, T, U, V, W, X, eZ, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, ak, al, am, an, ao, ap, aq, aD int32
	var ar, as, at, au, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, x, fm, av, aE, fn, fo int32
	var aF, fp, fq, fr, aw int32
	var hd int64
	_, _ = fB, fG
	bA = 0
	fs = m.G0
	b = fs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	ft = m.G1
	hd = *(*int64)(unsafe.Add(a, uint32(ft)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hd
	if l3 == bA {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto b
	}
	if ax == 0 {
		goto y
	}
	bB = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 83833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 124857
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, az+124398, b)
	a = m.M
b:
	fr = m.G1
	Fn5680(m, fr+83782, 1955, fr+3791)
	a = m.M
	aw = 0
d:
	m.G0 = b + 80
	return aw
z:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF == 0 {
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fp {
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fq
	if fq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto b
A:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		aw = av
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fn {
		aw = av
		goto d
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fo
	if fo != 0 {
		aw = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aw = av
	goto d
a:
	fm = m.G1
	Fn5680(m, fm+83782, x, fm+3791)
	a = m.M
	av = 0
	goto A
f:
	fK = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[461])))
	fL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if bJ == 0 {
		goto aH
	}
	fM = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, i, bI)
	a = m.M
	c = fM
aI:
	if c != 0 {
		goto aJ
	}
	C = i
	O = 0
e:
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	ee = 1956
	if O == 0 {
		x = ee
		goto a
	}
	eK = ee
	eL = O
aK:
	eM = 0
	eN = eM
	eO = eK
	eP = eL
	eQ = eM
aL:
	bj = eN
	bk = eO
	bl = eP
	bm = 0
	bn = eQ
C:
	bo = 0
	eR = bj
	eS = bo
	eT = bo
	eU = bk
	eV = bl
	eW = bm
	eX = bn
	eY = bo
aM:
	P = eR
	Q = eS
	R = 0
	S = eT
	T = eU
	U = eV
	V = eW
	W = eX
	X = eY
c:
	eZ = 0
	bp = P
	bq = Q
	br = R
	bs = S
	bt = eZ
	bu = eZ
	bv = T
	bw = U
	bx = V
	by = W
	bz = X
D:
	ak = bp
	al = bq
	am = br
	an = bs
	ao = bt
	ap = bu
	aq = bv
	aD = bw
	ar = bx
	as = by
	at = bz
	au = 0
aN:
	e0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e0 {
		goto E
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e1
	if e1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	if as == 0 {
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e2 {
		goto g
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e3
	if e3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
g:
	if ak == 0 {
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e4 {
		goto h
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e5
	if e5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
h:
	if ar == 0 {
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e6 {
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e7
	if e7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	if at == 0 {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e8 {
		goto j
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e9
	if e9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	if al == 0 {
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fa {
		goto k
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fb
	if fb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	if an == 0 {
		goto l
	}
	fc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fc {
		goto l
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fd
	if fd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if am == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if au == 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fg {
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fh
	if fh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	if ao == 0 {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fi {
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fj
	if fj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	if ap == 0 {
		x = aq
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fk {
		x = aq
		goto a
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fl
	if fl != 0 {
		x = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	goto a
aO:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto F
	}
	fH = m.G22
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, bG, fI)
	a = m.M
	if fJ != 0 {
		goto aP
	}
	x = 1956
	goto a
p:
	bE = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[459])))
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[460])))
	fD = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fC, aI, fD)
	a = m.M
	if Y == 0 {
		goto aO
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bF {
		i = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF + 1
	i = Y
	goto f
y:
	if l2 != 1 {
		goto aG
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bD {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto p
aE:
	fw = m.G1
	fx = Fn5882(m, l3, bB, b+64, b+60, l2, ax, fw+83833)
	a = m.M
	if fx < 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fy != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 83833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 124857
	fz = m.G15
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, ay+124398, b+32)
	a = m.M
	goto b
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	fu = m.G1
	fv = Fn5882(m, l3, bB, b+64, b+60, l2, ax, fu+83833)
	a = m.M
	if 0 <= fv {
		goto p
	}
	goto z
F:
	bH = Fn5683(m, aI)
	a = m.M
	if bH != 0 {
		i = bH
		goto f
	}
	x = 1956
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aH:
	fN = m.Env.PyObject_GetAttr(m, i, bI)
	a = m.M
	c = fN
	goto aI
G:
	eK = 1957
	eL = c
	goto aK
H:
	eJ = 0
	bj = eJ
	bk = 1958
	bl = c
	bm = d
	bn = eJ
	goto C
I:
	eI = 0
	P = eE
	Q = eF
	R = eI
	S = eI
	T = 1958
	U = c
	V = d
	W = eG
	X = eH
	goto c
q:
	eD = 0
	eR = be
	eS = eD
	eT = bf
	eU = bg
	eV = c
	eW = bh
	eX = bi
	eY = eD
	goto aM
J:
	eC = 0
	be = eC
	bf = e
	bg = 1959
	bh = d
	bi = eC
	goto q
K:
	P = ey
	Q = ez
	R = 0
	S = e
	T = 1959
	U = c
	V = d
	W = eA
	X = eB
	goto c
r:
	ex = 0
	ey = ex
	ez = y
	eA = bd
	eB = ex
	goto K
L:
	bp = eu
	bq = y
	br = ev
	bs = e
	bt = f
	bu = 0
	bv = 1959
	bw = c
	bx = d
	by = E
	bz = ew
	goto D
M:
	bc = 0
	eu = bc
	ev = bc
	ew = bc
	goto L
N:
	bj = r
	bk = 1961
	bl = c
	bm = d
	bn = aB
	goto C
O:
	bb = 0
	P = r
	Q = bb
	R = bb
	S = bb
	T = 1961
	U = c
	V = d
	W = es
	X = et
	goto c
P:
	er = 0
	ak = ej
	al = ek
	am = el
	an = em
	ao = er
	ap = er
	aq = en
	aD = c
	ar = d
	as = eo
	at = ep
	au = eq
	goto aN
Q:
	ei = 0
	ej = r
	ek = eg
	el = ei
	em = ei
	en = 1961
	eo = aB
	ep = eh
	eq = g
	goto P
R:
	eg = 0
	eh = ef
	goto Q
S:
	ef = 0
	goto R
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	bM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[459])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[460])))
	fP = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fO, aJ, fP)
	a = m.M
	if Z == 0 {
		goto aS
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		j = Z
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN + 1
	j = Z
U:
	fT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[462])))
	fU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if bR == 0 {
		goto aT
	}
	fV = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, bQ)
	a = m.M
	d = fV
aU:
	aK = 1957
	if d != 0 {
		goto aV
	}
	eN = j
	eO = aK
	eP = c
	eQ = 0
	goto aL
aS:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aW
	}
	fQ = m.G22
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, bO, fR)
	a = m.M
	if fS == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bP = Fn5683(m, aJ)
	a = m.M
	if bP == 0 {
		goto G
	}
	j = bP
	goto U
aT:
	fW = m.Env.PyObject_GetAttr(m, j, bQ)
	a = m.M
	d = fW
	goto aU
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	bU = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[459])))
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[460])))
	fY = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fX, aL, fY)
	a = m.M
	if aa == 0 {
		goto aX
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		k = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV + 1
	k = aa
W:
	f2 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[463])))
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if bZ == 0 {
		goto aY
	}
	f4 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, k, bY)
	a = m.M
	e = f4
aZ:
	if e != 0 {
		goto a0
	}
	aM = 0
	eE = aM
	eF = k
	eG = aM
	eH = aM
	goto I
aX:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a1
	}
	fZ = m.G22
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, bW, f0)
	a = m.M
	if f1 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bX = Fn5683(m, aL)
	a = m.M
	if bX == 0 {
		goto H
	}
	k = bX
	goto W
aY:
	f5 = m.Env.PyObject_GetAttr(m, k, bY)
	a = m.M
	e = f5
	goto aZ
a0:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	b2 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[459])))
	aN = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[460])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f6, aN, f7)
	a = m.M
	if ab == 0 {
		goto a2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		l = ab
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3 + 1
	l = ab
Y:
	gb = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[464])))
	gc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if b7 == 0 {
		goto a3
	}
	gd = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	n = gd
a4:
	if n != 0 {
		goto a5
	}
	aA = 0
	P = aA
	Q = aA
	R = l
	S = e
	T = 1959
	U = c
	V = d
	W = aA
	X = aA
	goto c
a2:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a6
	}
	f8 = m.G22
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, b4, f9)
	a = m.M
	if ga == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b5 = Fn5683(m, aN)
	a = m.M
	if b5 == 0 {
		goto J
	}
	l = b5
	goto Y
a3:
	ge = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	n = ge
	goto a4
a5:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	gf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gg = m.G12
	if gf == gg {
		goto a7
	}
	ac = n
	ce = b + 68
	D = 0
	cf = -2147483648
a8:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	y = Fn5667(m, ac, ce, cf)
	a = m.M
	if D == cg {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	E = 0
	if y != 0 {
		goto a9
	}
	aQ = 0
	ey = aQ
	ez = aQ
	eA = E
	eB = aQ
	goto K
a7:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ca {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ca + 1
ba:
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
bb:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto ab
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	ac = aO
	ce = b + 64
	D = aP
	cf = 1
	goto a8
a9:
	cl = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[459])))
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[460])))
	gi = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gh, aR, gi)
	a = m.M
	if ad == 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cm {
		o = ad
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm + 1
	o = ad
ac:
	gm = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[465])))
	gn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cq == 0 {
		goto bd
	}
	gp = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, o, cp)
	a = m.M
	f = gp
be:
	if f != 0 {
		goto bf
	}
	cr = 0
	P = cr
	Q = y
	R = o
	S = e
	T = 1959
	U = c
	V = d
	W = E
	X = cr
	goto c
bc:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bg
	}
	gj = m.G22
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cn, gk)
	a = m.M
	if gl == 0 {
		bd = E
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	co = Fn5683(m, aR)
	a = m.M
	if co == 0 {
		bd = E
		goto r
	}
	o = co
	goto ac
bd:
	gq = m.Env.PyObject_GetAttr(m, o, cp)
	a = m.M
	f = gq
	goto be
bf:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	cu = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[459])))
	aS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[466])))
	gs = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gr, aS, gs)
	a = m.M
	if ae == 0 {
		goto bh
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		p = ae
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	p = ae
ae:
	gw = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[467])))
	gx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cz == 0 {
		goto bi
	}
	gy = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, p, cy)
	a = m.M
	q = gy
bj:
	if q != 0 {
		goto bk
	}
	cA = 0
	eu = cA
	ev = p
	ew = cA
	goto L
bh:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bl
	}
	gt = m.G22
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, cw, gu)
	a = m.M
	if gv == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cx = Fn5683(m, aS)
	a = m.M
	if cx == 0 {
		goto M
	}
	p = cx
	goto ae
bi:
	gz = m.Env.PyObject_GetAttr(m, p, cy)
	a = m.M
	q = gz
	goto bj
bk:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	gA = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[468])))
	gB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cE == 0 {
		goto bm
	}
	gC = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, q, cD)
	a = m.M
	F = gC
bn:
	if F != 0 {
		goto bo
	}
	aT = 0
	bp = aT
	bq = y
	br = aT
	bs = e
	bt = f
	bu = q
	bv = 1959
	bw = c
	bx = d
	by = E
	bz = aT
	goto D
bm:
	gD = m.Env.PyObject_GetAttr(m, q, cD)
	a = m.M
	F = gD
	goto bn
bo:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto ag
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	gE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gF = m.G12
	if gE == gF {
		goto bp
	}
	G = 0
	af = f
	cL = b + 68
	cM = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	aW = Fn5667(m, af, cL, cM)
	a = m.M
	if G == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto t
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	aX = 0
	if aW == aX {
		bd = aX
		goto r
	}
	H = m.Env.PyList_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto br
	}
	aY = 0
	ej = aY
	ek = y
	el = aY
	em = e
	en = 1959
	eo = aX
	ep = aY
	eq = aW
	goto P
bp:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cH {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cH + 1
bs:
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cI {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cI + 1
bt:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	G = aV
	af = aU
	cL = b + 64
	cM = 2
	goto bq
br:
	cT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(cT))) = y
	gG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = m.G12
	if gG == gH {
		goto bu
	}
	cY = b + 68
	I = 0
	ag = e
	cZ = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	r = Fn5667(m, ag, cY, cZ)
	a = m.M
	if I == 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto u
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
al:
	aB = 0
	if r != 0 {
		goto bw
	}
	a1 = 0
	eE = a1
	eF = a1
	eG = aB
	eH = a1
	goto I
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cU + 1
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cV + 1
by:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	cY = b + 64
	I = a0
	ag = aZ
	cZ = 2
	goto bv
bw:
	c6 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[459])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[460])))
	gJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, a2, gJ)
	a = m.M
	if ah == 0 {
		goto bz
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		s = ah
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7 + 1
	s = ah
an:
	gN = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[465])))
	gO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if db == 0 {
		goto bA
	}
	gP = m.T0[db].(func(*base.Module, int32, int32) int32)(m, s, da)
	a = m.M
	g = gP
bB:
	if g == 0 {
		es = aB
		et = s
		goto O
	}
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	de = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[459])))
	a3 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[466])))
	gS = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gR, a3, gS)
	a = m.M
	if ai == 0 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < df {
		t = ai
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = df + 1
	t = ai
ap:
	gW = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[467])))
	gX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dj == 0 {
		goto bD
	}
	gY = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, t, di)
	a = m.M
	u = gY
bE:
	if u == 0 {
		ef = t
		goto R
	}
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	g0 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[468])))
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dn == 0 {
		goto bF
	}
	g2 = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, u, dm)
	a = m.M
	J = g2
bG:
	if J != 0 {
		goto bH
	}
	eg = u
	eh = 0
	goto Q
bz:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bI
	}
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, c8, gL)
	a = m.M
	if gM == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	c9 = Fn5683(m, a2)
	a = m.M
	if c9 == 0 {
		goto N
	}
	s = c9
	goto an
bA:
	gQ = m.Env.PyObject_GetAttr(m, s, da)
	a = m.M
	g = gQ
	goto bB
bC:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bJ
	}
	gT = m.G22
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dg, gU)
	a = m.M
	if gV == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dh = Fn5683(m, a3)
	a = m.M
	if dh == 0 {
		goto S
	}
	t = dh
	goto ap
bD:
	gZ = m.Env.PyObject_GetAttr(m, t, di)
	a = m.M
	u = gZ
	goto bE
bF:
	g3 = m.Env.PyObject_GetAttr(m, u, dm)
	a = m.M
	J = g3
	goto bG
bH:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g5 = m.G12
	if g4 == g5 {
		goto bK
	}
	K = 0
	du = b + 68
	dv = -2147483647
	aj = g
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = Fn5667(m, aj, du, dv)
	a = m.M
	if K == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	dA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dA {
		goto at
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dB
	if dB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
at:
	if L != 0 {
		goto bM
	}
	dC = 0
	es = dC
	et = dC
	goto O
bK:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dq + 1
bN:
	dr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dr {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dr + 1
bO:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	K = a5
	du = b + 64
	dv = 2
	aj = a4
	goto bL
bM:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = m.G12
	if g6 == g7 {
		goto bP
	}
	dH = b + 68
	dI = -2147483648
	N = d
	z = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[260])))
	if A == 0 {
		be = r
		bf = L
		bg = aK
		bh = N
		bi = z
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ + 1
bR:
	v = m.Env.PyObject_Vectorcall(m, N, dH, dI, A)
	a = m.M
	if z == 0 {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto w
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	dM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto aw
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dQ {
		goto ax
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dR
	if dR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dS {
		goto ay
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dT
	if dT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if v != 0 {
		goto bS
	}
	aC = 0
	be = aC
	bf = aC
	bg = aK
	bh = aC
	bi = aC
	goto q
bP:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dD {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dD + 1
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dE + 1
bU:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		goto az
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	dH = b + 64
	dI = 1
	N = a6
	z = a7
	goto bQ
bS:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ha = m.G12
	if g9 == ha {
		goto bV
	}
	h = 0
	dY = b + 64 | 4
	dZ = -2147483648
	w = c
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ba = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hc
	B = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[365])))
	if B == 0 {
		goto bX
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d0 + 1
bY:
	d1 = m.Env.PyObject_Vectorcall(m, w, dY, dZ, B)
	a = m.M
	if h == 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto x
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d4 {
		goto aA
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d5
	if d5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aC
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	if d1 != 0 {
		av = d1
		goto A
	}
	x = 1956
	goto a
bV:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dU + 1
bZ:
	dV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dV + 1
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto aD
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	h = a9
	dY = b + 64
	dZ = 1
	w = a8
	goto bW
bX:
	if h == 0 {
		C = v
		O = w
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ea {
		C = v
		O = w
		goto e
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eb
	if eb != 0 {
		C = v
		O = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	C = v
	O = w
	goto e
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, b, br, et, aw, bs, aS, bt, aT, bu, eu, ev, aU, bv, aV, bw int32
	var ax, ew, ex, ey, ez, eA, bx, aW, aX, by, eB, bz, bA, aY, ab, ac int32
	var eC, eD, eE, eF, bB, j, f, bC, A, eG, aZ, J, eH, bD, a0, bE int32
	var a1, bF, eI, B, g, h, bG, bH, eJ, eK, i, bI, bJ, eL, eM, eN int32
	var eO, eP, eQ, bK, bL, eR, ah, eS, a2, K, C, a3, a4, eT, bM, eU int32
	var eV, eW, eX, eY, a5, eZ, bN, a6, bO, e0, bP, a7, bQ, e1, e2, a8 int32
	var bR, e3, ay, bS, az, bT, bU, bV, aA, bW, bX, bY, bZ, a9, b0, b1 int32
	var b2, b3, b4, b5, e4, b6, e5, b7, e6, e7, ad, e8, b8, e9, fa, b9 int32
	var ca, cb, cc, cd, fb, ce, aB, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, d, fc, ct, fd, cu, fe, ff, c, fg, aC, cv int32
	var ba, cw, cx, fh, fi, fj, fk, cy, cz, fl, bb, cA, cB, cC, cD, fm int32
	var bc, fn, ai, cE, cF, fo, fp, fq, fr, fs, cG, ft, cH, fu, cI, fv int32
	var fw, e, fx, bd, cJ, cK, fy, fz, fA, fB, cL, fC, be, cM, cN, cO int32
	var fD, fE, cP, u, cQ, cR, fF, cS, fG, bf, fH, aj, cT, cU, fI, fJ int32
	var fK, fL, fM, cV, cW, fN, bg, fO, ak, cX, cY, fP, fQ, fR, fS, fT int32
	var cZ, v, fU, c0, fV, c1, fW, fX, w, fY, c2, c3, fZ, f0, al, am int32
	var c4, c5, bh, bi, c6, c7, D, L, aD, aE, c8, c9, da, db, dc, dd int32
	var f1, bj, bk, bl, x, f2, de, f3, df, f4, f5, y, f6, dg, dh, f7 int32
	var f8, bm, bn, di, dj, dk, dl, ae, an, dm, dn, f9, ga, af, do, dp int32
	var dq, dr, gb, gc, gd, ge, ds, dt, du, bo, dv, bp, z, gf, dw, gg int32
	var dx, gh, gi, s, gj, dy, dz, dA, dB, dC, dD, gk, gl, gm, gn, N int32
	var gp, dE, dF, dG, gq, gr, dH, dI, dJ, dK, dL, gs, bq, ao, ap, aq int32
	var ar, gt, dM, dN, gu, dO, dP, O, P, Q, R, dQ, aF, dR, dS, dT int32
	var dU, dV, dW, S, aG, aH, aI, aJ, as, aK, aL, dX, dY, aM, T, ag int32
	var U, V, W, X, Y, Z, aa, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, k, l, n, o, p, q, r, gv, E, F, t, G, H int32
	var I, eb, ec, ed, ee, ef, eg, eh, ei, aN, ej, ek, aO, el, em, at int32
	var aP, gw, gx, gy, aQ, en, eo, aR, ep, eq, er, au, av int32
	var gz int64
	_, _ = ey, gy
	es = m.G0
	b = es - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	br = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = et
	gz = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gz
	if l3 == 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto e
	}
	if aw == 0 {
		goto J
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto K
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 78689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27538
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ax+124398, b)
	a = m.M
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ep {
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq
	if eq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	er = m.G1
	Fn5680(m, er+78638, 2258, er+3791)
	a = m.M
	au = b
	av = 0
g:
	m.G0 = au + 80
	return av
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == 0 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < en {
		goto f
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eo
	if eo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 78689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 27538
	gw = m.G15
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, aP+124398, b+32)
	a = m.M
	goto e
ax:
	at = ab + 2
	goto c
ay:
	at = ab + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bC = b + 60
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aZ = eG
az:
	J = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if J == 0 {
		goto aA
	}
	eH = m.G5
	if J != eH {
		goto aB
	}
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if bD != 0 {
		aZ = bD
		goto az
	}
	a0 = 0
	B = a0
	g = a0
	h = a0
aC:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
aD:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	i = m.Env.PyObject_VectorcallMethod(m, eK, b+56, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto L
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	eL = m.G1
	if i == 0 {
		goto aE
	}
	eM = m.G18
	if i == eM {
		goto M
	}
	eN = m.G17
	if i == eN {
		goto M
	}
	eO = m.G5
	if i != eO {
		goto aF
	}
M:
	eP = m.G18
	b4 = base.B2i32(i == eP)
aG:
	if b4 == 0 {
		goto aH
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aI:
	e4 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[474])))
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if b7 == 0 {
		goto aJ
	}
	e6 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, j, b6)
	a = m.M
	ad = e6
aK:
	e8 = m.G1
	b8 = 2266
	if ad != 0 {
		goto aL
	}
	O = i
	P = f
	Q = e8 + 3791
	R = b8
d:
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = B
	if aF == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dR {
		goto m
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dS
	if dS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto o
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	S = 0
	if P == S {
		k = S
		l = O
		n = b
		o = S
		p = S
		q = Q
		r = R
		goto a
	}
	aG = S
	aH = O
	aI = S
	aJ = S
	as = P
	aK = Q
	aL = R
N:
	dX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	aM = 0
	if aG == aM {
		k = aJ
		l = aH
		n = b
		o = aI
		p = aM
		q = aK
		r = aL
		goto a
	}
	T = aJ
	ag = aG
	U = aH
	V = b
	W = aI
	X = aM
	Y = aM
	Z = aK
	aa = aL
p:
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	if X != 0 {
		goto aM
	}
	k = T
	l = U
	n = V
	o = W
	p = Y
	q = Z
	r = aa
a:
	gv = m.G1
	Fn5680(m, gv+78638, r, q)
	a = m.M
	E = k
	F = l
	t = n
	G = 0
	H = o
	I = p
i:
	if F == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	if I == 0 {
		goto r
	}
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ed {
		goto r
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto s
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if aN == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if aO == 0 {
		au = t
		av = G
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < el {
		au = t
		av = G
		goto g
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = em
	if em != 0 {
		au = t
		av = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	au = t
	av = G
	goto g
Q:
	bx = (2 - l2) & 3
	if bx == 0 {
		aY = l2
		goto aN
	}
	aW = l2
	aX = b + 72 + l2<<2
	by = bx
aO:
	eB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eB == 0 {
		at = aW
		goto c
	}
	bz = aW + 1
	bA = by + -1
	if bA != 0 {
		aW = bz
		aX = aX + 4
		by = bA
		goto aO
	}
	aY = bz
aN:
	if uint32(l2+1) < 3 {
		goto h
	}
	ab = aY
	ac = b + 72 + aY<<2
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eC == 0 {
		at = ab
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if eD != 0 {
		goto aQ
	}
	at = ab + 1
	goto c
au:
	ez = m.G1
	eA = Fn5882(m, l3, bs, b+56, b+72, l2, aw, ez+78689)
	a = m.M
	if eA < 0 {
		goto e
	}
	goto Q
J:
	if l2 != 2 {
		goto aw
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	goto h
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	eu = m.G1
	ev = Fn5882(m, l3, bs, b+56, b+72, l2, aw, eu+78689)
	a = m.M
	if ev < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto Q
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	goto K
aQ:
	eE = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if eE == 0 {
		goto ax
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if eF == 0 {
		goto ay
	}
	bB = ab + 4
	if bB != 2 {
		ab = bB
		ac = ac + 16
		goto aP
	}
	goto h
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bE + 1
aV:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bF + 1
aW:
	eI = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	B = J
	g = a1
	h = eI
	goto aC
R:
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	k = d3
	l = d4
	n = d5
	o = d7
	p = d8
	q = d9
	r = ea
	goto a
j:
	dP = 0
	E = dP
	F = i
	t = b
	G = b9
	H = cj
	I = dP
	goto i
b:
	fc = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[475])))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cu == 0 {
		goto aX
	}
	fe = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, j, ct)
	a = m.M
	c = fe
aY:
	fg = m.G1
	aC = 0
	if c != 0 {
		goto aZ
	}
	cv = 0
	k = cv
	l = d
	n = b
	o = cv
	p = aC
	q = fg + 3791
	r = 2268
	goto a
S:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = cs
	goto b
aE:
	eR = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eS = m.G4
	a2 = 0
	if ah != 0 {
		goto a0
	}
	b3 = eR + 3791
a1:
	O = 0
	P = a2
	Q = b3
	R = 2260
	goto d
aF:
	eQ = m.G1
	bK = 0
	bL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bK <= bL {
		b4 = bL
		goto aG
	}
	O = i
	P = bK
	Q = eQ + 3791
	R = 2265
	goto d
a0:
	K = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	C = *(*int32)(unsafe.Add(a, uint32(eS)))
	if K != C {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	az = ah
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	if bU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = B
	if aA == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a9 = 0
	if h == a9 {
		d = a9
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		d = a9
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	b2 = 0
	if b1 != 0 {
		d = b2
		goto b
	}
	cs = b2
	goto S
a2:
	if i != 0 {
		goto a4
	}
	a3 = 2260
a5:
	if i != 0 {
		goto a6
	}
	a4 = eL + 3791
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eT)+84))
	if bM&67108864 == 0 {
		goto a8
	}
	eU = Fn5989(m, K, C)
	a = m.M
	a8 = eU
T:
	bR = 0
	if a8 == bR {
		O = bR
		P = a2
		Q = a4
		R = a3
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ay = e3
U:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bS
	if ay == bS {
		goto v
	}
	az = ay
	goto a3
a4:
	a3 = 0
	goto a5
a6:
	a4 = 0
	goto a7
a8:
	eV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+84))
	if -1 < eW {
		goto k
	}
	if -1 < bM {
		goto k
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if eX&1073741824 == 0 {
		goto k
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if eY&64 == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if a5 == 0 {
		goto a9
	}
	eZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if 1 <= bN {
		goto ba
	}
	b3 = eZ + 3791
	goto a1
k:
	e2 = m.Env.PyErr_GivenExceptionMatches(m, K, C)
	a = m.M
	a8 = e2
	goto T
a9:
	a7 = K
bb:
	if a7 == 0 {
		goto bc
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if bQ != C {
		a7 = bQ
		goto bb
	}
	ay = ah
	goto U
ba:
	a6 = a5 + 16
	bO = bN
bd:
	e0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e0 == C {
		ay = ah
		goto U
	}
	bP = bO + -1
	if bP != 0 {
		a6 = a6 + 4
		bO = bP
		goto bd
	}
	O = 0
	P = a2
	Q = a4
	R = a3
	goto d
bc:
	e1 = m.G24
	a8 = base.B2i32(C == e1)
	goto T
aH:
	if g == 0 {
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if h == 0 {
		d = i
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		d = i
		goto b
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cr
	if cr != 0 {
		d = i
		goto b
	}
	cs = i
	goto S
aJ:
	e7 = m.Env.PyObject_GetAttr(m, j, b6)
	a = m.M
	ad = e7
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	b9 = m.Env.PyObject_VectorcallMethod(m, fa, b+56, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	fb = m.G1
	if b9 == 0 {
		O = i
		P = 0
		Q = fb + 3791
		R = b8
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = B
	if aB == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cj = 0
	if h == cj {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
aX:
	ff = m.Env.PyObject_GetAttr(m, j, ct)
	a = m.M
	c = ff
	goto aY
aZ:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		cx = ba
		goto be
	}
	cw = ba + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	cx = cw
be:
	fh = m.G18
	if c == fh {
		goto X
	}
	fi = m.G17
	if c == fi {
		goto X
	}
	fj = m.G5
	if c != fj {
		goto bf
	}
X:
	fk = m.G18
	bb = cx
	cA = base.B2i32(c != fk)
bg:
	if 1073741823 < bb {
		goto Y
	}
	cB = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if cA != 0 {
		goto bh
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
bi:
	cD = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[459])))
	bc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[477])))
	fn = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bc, fn)
	a = m.M
	if ai == 0 {
		goto bj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		z = ai
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE + 1
	z = ai
Z:
	gf = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[478])))
	gg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dx == 0 {
		goto bk
	}
	gh = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, z, dw)
	a = m.M
	s = gh
bl:
	gj = m.G1
	if s != 0 {
		goto bm
	}
	aG = f
	aH = d
	aI = 0
	aJ = c
	as = z
	aK = gj + 3791
	aL = 2269
	goto N
C:
	gt = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dM <= 1073741823 {
		goto bn
	}
	k = c
	l = d
	n = b
	o = ap
	p = aq
	q = gt + 3791
	r = ar
	goto a
bf:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if !(cy <= cz) {
		ao = c
		ap = cy
		aq = 0
		ar = 2268
		goto C
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = fl
	cA = base.B2i32(cz == 0)
	goto bg
aa:
	bp = 0
	T = c
	ag = f
	U = d
	V = b
	W = bp
	X = bp
	Y = bp
	Z = dv
	aa = 2269
	goto p
bh:
	ft = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[479])))
	fu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cI == 0 {
		goto bo
	}
	fv = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, j, cH)
	a = m.M
	e = fv
bp:
	fx = m.G1
	if e != 0 {
		goto bq
	}
	k = c
	l = d
	n = b
	o = 0
	p = aC
	q = fx + 3791
	r = 2271
	goto a
bj:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto ab
	}
	fo = m.G1
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cF, fq)
	a = m.M
	if fr != 0 {
		goto br
	}
	dv = fo + 3791
	goto aa
ab:
	fs = m.G1
	cG = Fn5683(m, bc)
	a = m.M
	if cG != 0 {
		z = cG
		goto Z
	}
	dv = fs + 3791
	goto aa
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bo:
	fw = m.Env.PyObject_GetAttr(m, j, cH)
	a = m.M
	e = fw
	goto bp
bq:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		cK = bd
		goto bs
	}
	cJ = bd + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	cK = cJ
bs:
	fy = m.G18
	if e == fy {
		goto ac
	}
	fz = m.G17
	if e == fz {
		goto ac
	}
	fA = m.G5
	if e != fA {
		goto bt
	}
ac:
	fB = m.G18
	be = cK
	cM = base.B2i32(e != fB)
bu:
	if 1073741823 < be {
		goto ad
	}
	cN = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if cM != 0 {
		goto bv
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cO + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	cP = 0
	u = m.Env.PyObject_VectorcallMethod(m, fE, b+56, int32(-2147483646), cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	fF = m.G1
	if u != 0 {
		goto bx
	}
	k = c
	l = d
	n = b
	o = e
	p = cP
	q = fF + 3791
	r = 2272
	goto a
bt:
	cL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if !(0 <= cL) {
		ao = e
		ap = e
		aq = 0
		ar = 2271
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	be = fC
	cM = base.B2i32(cL == 0)
	goto bu
D:
	k = c
	l = d
	n = b
	o = e
	p = u
	q = bo
	r = 2273
	goto a
E:
	f2 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[480])))
	f3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	df = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if df == 0 {
		goto by
	}
	f4 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, x, de)
	a = m.M
	y = f4
bz:
	f6 = m.G1
	if y != 0 {
		goto bA
	}
	T = c
	ag = x
	U = d
	V = b
	W = e
	X = 0
	Y = u
	Z = f6 + 3791
	aa = 2273
	goto p
bv:
	cW = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[459])))
	bg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[460])))
	fO = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bg, fO)
	a = m.M
	if ak == 0 {
		goto bB
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		v = ak
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cX + 1
	v = ak
af:
	fU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[464])))
	fV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if c1 == 0 {
		goto bC
	}
	fW = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, v, c0)
	a = m.M
	w = fW
bD:
	fY = m.G1
	if w != 0 {
		goto bE
	}
	aG = 0
	aH = d
	aI = e
	aJ = c
	as = v
	aK = fY + 3791
	aL = 2276
	goto N
bx:
	cS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[459])))
	bf = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[460])))
	fH = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bf, fH)
	a = m.M
	if aj == 0 {
		goto bF
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		x = aj
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT + 1
	x = aj
	goto E
bF:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto ag
	}
	fI = m.G1
	fJ = m.G22
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cU, fK)
	a = m.M
	if fL != 0 {
		goto bG
	}
	bo = fI + 3791
	goto D
ag:
	fM = m.G1
	cV = Fn5683(m, bf)
	a = m.M
	if cV != 0 {
		x = cV
		goto E
	}
	bo = fM + 3791
	goto D
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
F:
	k = c
	l = d
	n = b
	o = e
	p = bk
	q = bl
	r = 2276
	goto a
bB:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ah
	}
	fP = m.G1
	fQ = m.G22
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cY, fR)
	a = m.M
	if fS != 0 {
		goto bH
	}
	bk = aC
	bl = fP + 3791
	goto F
ah:
	fT = m.G1
	cZ = Fn5683(m, bg)
	a = m.M
	if cZ != 0 {
		v = cZ
		goto af
	}
	bk = aC
	bl = fT + 3791
	goto F
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bC:
	fX = m.Env.PyObject_GetAttr(m, v, c0)
	a = m.M
	w = fX
	goto bD
bE:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto ai
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	fZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f0 = m.G12
	if fZ == f0 {
		goto bI
	}
	D = 0
	L = w
	aD = -2147483648
	aE = bC
G:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	c9 = Fn5667(m, L, aE, aD)
	a = m.M
	if D == c8 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	f1 = m.G1
	bj = 0
	if c9 == bj {
		goto bJ
	}
	E = c
	F = d
	t = b
	G = c9
	H = e
	I = bj
	goto i
bI:
	al = *(*int32)(unsafe.Add(a, uint32(w)+8))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c4 + 1
bK:
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c5 + 1
bL:
	bh = 1
	bi = b + 56
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		D = am
		L = al
		aD = bh
		aE = bi
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		D = am
		L = al
		aD = bh
		aE = bi
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	D = am
	L = al
	aD = bh
	aE = bi
	goto G
bJ:
	bk = bj
	bl = f1 + 3791
	goto F
by:
	f5 = m.Env.PyObject_GetAttr(m, x, de)
	a = m.M
	y = f5
	goto bz
bA:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	f7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f8 = m.G12
	if f7 == f8 {
		goto bM
	}
	ae = 0
	an = y
	dm = -2147483647
	dn = bC
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ga
	af = Fn5667(m, an, dn, dm)
	a = m.M
	if ae == 0 {
		goto I
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		goto I
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp
	if dp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto al
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	gb = m.G1
	if af != 0 {
		goto bO
	}
	bo = gb + 3791
	goto D
bM:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < di {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = di + 1
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dj + 1
bQ:
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	ae = bn
	an = bm
	dm = 2
	dn = b + 56
	goto bN
bO:
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[255])))
	ge = m.Env.PyObject_SetItem(m, u, gd, af)
	a = m.M
	if !(0 <= ge) {
		ao = af
		ap = e
		aq = u
		ar = 2273
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = du + 1
bR:
	E = c
	F = d
	t = b
	G = u
	H = e
	I = u
	goto i
bk:
	gi = m.Env.PyObject_GetAttr(m, z, dw)
	a = m.M
	s = gi
	goto bl
bm:
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dy {
		goto ao
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dz
	if dz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto ap
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto ap
	}
	gk = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, s, c)
	a = m.M
	N = gk
aq:
	gp = m.G1
	if N != 0 {
		goto bS
	}
	dE = 0
	T = c
	ag = f
	U = d
	V = b
	W = dE
	X = s
	Y = dE
	Z = gp + 3791
	aa = 2269
	goto p
ap:
	if dB == 0 {
		goto bT
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if gl != 0 {
		gm = Fn5684(m, s, c)
		a = m.M
		N = gm
		goto aq
	}
bT:
	gn = Fn5685(m, s, c)
	a = m.M
	N = gn
	goto aq
bS:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	dH = m.Env.PyObject_VectorcallMethod(m, gr, b+56, int32(-2147483646), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto at
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	gs = m.G1
	bq = 0
	if dH != bq {
		E = c
		F = d
		t = b
		G = dH
		H = bq
		I = 0
		goto i
	}
	k = c
	l = d
	n = b
	o = bq
	p = 0
	q = gs + 3791
	r = 2269
	goto a
bn:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	gu = m.G1
	dO = gu + 3791
	if dN == 0 {
		d3 = c
		d4 = d
		d5 = b
		d6 = ao
		d7 = ap
		d8 = aq
		d9 = dO
		ea = ar
		goto R
	}
	k = c
	l = d
	n = b
	o = ap
	p = aq
	q = dO
	r = ar
	goto a
aM:
	d1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(d1 <= 1073741823) {
		k = T
		l = U
		n = V
		o = W
		p = Y
		q = Z
		r = aa
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d2
	if d2 != 0 {
		k = T
		l = U
		n = V
		o = W
		p = Y
		q = Z
		r = aa
		goto a
	}
	d3 = T
	d4 = U
	d5 = V
	d6 = X
	d7 = W
	d8 = Y
	d9 = Z
	ea = aa
	goto R
}
func Fn7620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, eE, b, eF, a0, a1, bp, eG, eH, F, aL, eI, eJ, eK, aM, bq int32
	var ah, br, aN, bs, eL, bt, bu, X, eM, aO, eN, eO, eP, bv, bw, eQ int32
	var bx, by, bz, bA, bB, bC, d, bD, bE, eR, a2, eS, ai, bF, bG, eT int32
	var eU, eV, bH, r, eW, eX, a3, a4, bI, bJ, bK, bL, aj, Y, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, eY, a5, eZ, ak, bV, bW, e0, e1, e2 int32
	var bX, s, e3, e4, a6, a7, bY, bZ, b0, b1, al, Z, b2, b3, e5, b4 int32
	var b5, b6, b7, b8, t, b9, ca, e6, e7, e8, am, e9, fa, fb, fc, A int32
	var an, cb, fd, a8, fe, ao, cc, cd, ff, fg, fh, ce, u, fi, cf, fj int32
	var cg, fk, fl, v, ap, ch, ci, fm, fn, a9, ba, cj, ck, cl, cm, aa int32
	var cn, aq, co, fo, k, cp, cq, cr, cs, bb, fp, fq, fr, fs, ct, cu int32
	var cv, cw, cx, ft, bc, fu, ar, cy, cz, fv, fw, fx, cA, cB, cC, cD int32
	var cE, w, fy, fz, bd, be, cF, cG, cH, cI, as, cJ, ab, cK, fA, l int32
	var cL, cM, cN, cO, cP, aP, cQ, fB, cR, cS, G, fC, fD, cT, cU, cV int32
	var cW, n, cX, cY, at, aQ, aR, aS, aT, fE, e, fF, cZ, aU, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, h, dc, dd, de, bf, fG int32
	var fH, df, au, aV, dg, bg, dh, di, ac, c, fI, dj, fJ, dk, fK, fL int32
	var i, fM, fN, fO, fP, dl, fQ, fR, fS, fT, fU, av, bh, aW, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, fV, bi, fW, aw, dv, dw, fX, fY, fZ int32
	var dx, f, dy, f0, bj, f1, ax, dz, dA, f2, f3, f4, dB, g, ay, az int32
	var aA, dC, dD, f5, bk, f6, aB, dE, dF, f7, f8, f9, dG, aX, o, dH int32
	var dI, dJ, dK, ga, gb, gc, gd, B, dL, dM, dN, dO, dP, ge, dQ, gf int32
	var dR, gg, gh, ad, dS, gi, gj, bl, bm, dT, dU, dV, dW, dX, aC, dY int32
	var ae, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aD, d8, bn, H, I, J int32
	var d9, ea, C, K, L, N, O, P, Q, eb, ec, aE, aF, aG, aH, aI int32
	var aJ, ed, ee, R, S, T, U, V, ef, eg, eh, ei, ej, ek, el, em int32
	var en, af, ag, eo, ep, p, q, eq, j, D, W, er, es, et, eu, ev int32
	var ew, x, y, ex, z, E, ey, ez, aY, eA, eB, aK int32
	var gk, eC, aZ, eD int64
	_, _, _, _, _ = eK, eM, eP, fC, fU
	bo = 0
	eE = m.G0
	b = eE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	eF = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(eF)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gk
	if l3 == bo {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto c
	}
	if a0 == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 555
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO + 124857
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aO+124398, b+16)
	a = m.M
c:
	bC = m.G1
	Fn7462(m, bC+524, 460, bC+1676)
	a = m.M
	aK = 0
j:
	m.G0 = b + 96
	return aK
d:
	ey = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ey {
		goto z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ez
	if ez != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY == 0 {
		aK = z
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eA {
		aK = z
		goto j
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eB
	if eB != 0 {
		aK = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aK = z
	goto j
b:
	ex = m.G1
	Fn7462(m, ex+524, x, ex+1676)
	a = m.M
	z = 0
	E = y
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bD {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD + 1
aF:
	bE = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[486])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[487])))
	eS = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a2, eS)
	a = m.M
	if ai == 0 {
		goto aG
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bF {
		r = ai
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF + 1
	r = ai
B:
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eX = m.G12
	if eW == eX {
		goto aH
	}
	aj = r
	Y = 0
	bM = b + 84
	bN = -2147483648
aI:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	bP = Fn7459(m, aj, bM, bN)
	a = m.M
	if Y == bO {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	bS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	if bP != 0 {
		goto aJ
	}
	x = 461
	y = d
	goto b
D:
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+152))
	bx = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, aN, 0)
	a = m.M
	if bx != 0 {
		d = bx
		goto A
	}
	by = 460
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		x = by
		y = bz
		goto b
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	x = by
	y = bB
	goto b
aK:
	if F == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
m:
	br = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[484])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[485])))
	if bs < 1 {
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if eL != 20 {
		goto D
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[485]))) = bu
	X = *(*int32)(unsafe.Add(a, uint32(bt+1014452+bu<<2)+1468))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = eC
	*(*int64)(unsafe.Add(a, uint32(X))) = eC
	eM = m.Env.PyObject_Init(m, X, aN)
	a = m.M
	m.Env.PyObject_GC_Track(m, X)
	a = m.M
	d = X
	goto A
x:
	if l2 != 1 {
		goto aE
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	ah = aM
	goto m
y:
	eG = m.G1
	eH = Fn7553(m, l3, l1+l2<<2, b+80, b+76, l2, a0, eG+555)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eH < 0 {
		goto aK
	}
	if l2 != 0 {
		ah = F
		goto m
	}
	if F != 0 {
		ah = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL + 555
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL + 124857
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aL+124398, b+48)
	a = m.M
	goto c
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bp + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	goto y
aG:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto E
	}
	eT = m.G22
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bG, eU)
	a = m.M
	if eV != 0 {
		goto aN
	}
	x = 461
	y = d
	goto b
E:
	bH = Fn7469(m, a2)
	a = m.M
	if bH != 0 {
		r = bH
		goto B
	}
	x = 461
	y = d
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bI + 1
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bJ + 1
aP:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	aj = a3
	Y = a4
	bM = b + 80
	bN = 1
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bP
	bU = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[486])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[488])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a5, eZ)
	a = m.M
	if ak == 0 {
		goto aQ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bV {
		s = ak
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bV + 1
	s = ak
G:
	e3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e4 = m.G12
	if e3 == e4 {
		goto aR
	}
	al = s
	Z = 0
	b2 = b + 84
	b3 = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e5
	b4 = Fn7459(m, al, b2, b3)
	a = m.M
	if Z == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	if b4 != 0 {
		goto aT
	}
	x = 463
	y = d
	goto b
aQ:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto I
	}
	e0 = m.G22
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bW, e1)
	a = m.M
	if e2 != 0 {
		goto aU
	}
	x = 463
	y = d
	goto b
I:
	bX = Fn7469(m, a5)
	a = m.M
	if bX != 0 {
		s = bX
		goto G
	}
	x = 463
	y = d
	goto b
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aR:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bY + 1
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bZ + 1
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto J
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	al = a6
	Z = a7
	b2 = b + 80
	b3 = 2
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b4
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		x = 465
		y = d
		goto b
	}
	b9 = 465
	ca = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[489])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[490])))
	e8 = m.Env.PyDict_SetItem(m, t, e6, e7)
	a = m.M
	if 0 <= e8 {
		goto aX
	}
	av = t
	bh = b9
	aW = 0
K:
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	do = m.G1
	Fn7462(m, do+524, bh, do+1676)
	a = m.M
	dp = 0
	if aW != 0 {
		j = dp
		D = dp
		W = aW
		goto h
	}
	z = 0
	E = d
	goto d
h:
	er = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < er {
		goto M
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = es
	if es != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	if D == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	if j != 0 {
		goto aY
	}
	z = 0
	E = d
	goto d
a:
	eq = m.G1
	Fn7462(m, eq+524, p, eq+1676)
	a = m.M
	j = 0
	D = q
	W = A
	goto h
N:
	p = ep
	q = 0
	goto a
O:
	ep = 488
	goto N
e:
	eo = m.G1
	Fn7462(m, eo+524, ag, eo+1676)
	a = m.M
	j = 0
	D = af
	W = A
	goto h
P:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	af = em
	ag = en
	goto e
k:
	if V == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if R == 0 {
		af = S
		ag = U
		goto e
	}
	ej = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ej {
		af = S
		ag = U
		goto e
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ek
	if ek != 0 {
		af = S
		ag = U
		goto e
	}
	el = R
	em = S
	en = U
	goto P
r:
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		R = aE
		S = aF
		T = aG
		U = aI
		V = aJ
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		R = aE
		S = aF
		T = aG
		U = aI
		V = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	R = aE
	S = aF
	T = aG
	U = aI
	V = aJ
	goto k
f:
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eb {
		goto Q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ec
	if ec != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	if O == 0 {
		R = K
		S = L
		T = N
		U = P
		V = Q
		goto k
	}
	aE = K
	aF = L
	aG = N
	aH = O
	aI = P
	aJ = Q
	goto r
i:
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		af = I
		ag = J
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		af = I
		ag = J
		goto e
	}
	el = H
	em = I
	en = J
	goto P
R:
	bn = 0
	aE = bn
	aF = c
	aG = bn
	aH = f
	aI = 494
	aJ = bn
	goto r
S:
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d8 {
		j = aD
		D = c
		W = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d8 + 1
	j = aD
	D = c
	W = A
	goto h
aZ:
	du = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[486])))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[496])))
	fW = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bi, fW)
	a = m.M
	if aw == 0 {
		goto a0
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dv {
		f = aw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dv + 1
	f = aw
T:
	dy = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[486])))
	bj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[497])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bj, f1)
	a = m.M
	if ax == 0 {
		goto a1
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		g = ax
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dz + 1
	g = ax
U:
	ay = 494
	az = 0
	aA = m.Env.PyList_New(m, az)
	a = m.M
	if aA != 0 {
		goto a2
	}
	dC = 0
	C = g
	K = az
	L = c
	N = dC
	O = f
	P = ay
	Q = dC
	goto f
V:
	dt = Fn7623(m, A)
	a = m.M
	if dt != 0 {
		aD = dt
		goto S
	}
	p = 496
	q = c
	goto a
W:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto X
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if dq != 0 {
		goto aZ
	}
	goto V
aX:
	am = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[491])))
	fa = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[492])))
	fb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[486])))
	fc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[493])))
	A = Fn7457(m, am+876520, e9, d, fa, fb, fc)
	a = m.M
	if A == 0 {
		av = t
		bh = b9
		aW = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = t
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	if an == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	cb = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[486])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[494])))
	fe = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fd, a8, fe)
	a = m.M
	if ao == 0 {
		goto a3
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cc {
		u = ao
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cc + 1
	u = ao
Y:
	fi = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[495])))
	fj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cg == 0 {
		goto a4
	}
	fk = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, u, cf)
	a = m.M
	v = fk
a5:
	if v != 0 {
		goto a6
	}
	ap = 0
	C = u
	K = ap
	L = ap
	N = ap
	O = ap
	P = 488
	Q = ap
	goto f
a3:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a7
	}
	ff = m.G22
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cd, fg)
	a = m.M
	if fh == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	ce = Fn7469(m, a8)
	a = m.M
	if ce == 0 {
		goto O
	}
	u = ce
	goto Y
a4:
	fl = m.Env.PyObject_GetAttr(m, u, cf)
	a = m.M
	v = fl
	goto a5
a6:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	fm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fn = m.G12
	if fm == fn {
		goto a8
	}
	aa = 0
	cn = b + 84
	aq = v
	co = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	fo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fo
	k = Fn7459(m, aq, cn, co)
	a = m.M
	if aa == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aa:
	bb = 0
	if k != 0 {
		goto ba
	}
	p = 488
	q = bb
	goto a
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bc:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto ab
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	aa = ba
	cn = b + 80
	aq = a9
	co = 2
	goto a9
ba:
	fp = m.G18
	if k == fp {
		goto ac
	}
	fq = m.G17
	if k == fq {
		goto ac
	}
	fr = m.G5
	if k != fr {
		goto bd
	}
ac:
	fs = m.G18
	cu = base.B2i32(k == fs)
be:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if cu == 0 {
		goto bf
	}
	cx = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[486])))
	bc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[498])))
	fu = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bc, fu)
	a = m.M
	if ar == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cy {
		w = ar
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cy + 1
	w = ar
ae:
	fy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fz = m.G12
	if fy == fz {
		goto bh
	}
	as = w
	cJ = b + 84
	ab = 0
	cK = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	fA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA
	l = Fn7459(m, as, cJ, cK)
	a = m.M
	if ab == 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto af
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	if l != 0 {
		goto bj
	}
	ep = 489
	goto N
bd:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto be
	}
	H = k
	I = 0
	J = 488
	goto i
ag:
	av = e
	bh = 489
	aW = A
	goto K
bk:
	fQ = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = m.G1
	fS = m.G15
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+36289, b)
	a = m.M
	goto ag
g:
	if ac == 0 {
		goto V
	}
	fI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[499])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if dk == 0 {
		goto bl
	}
	fK = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	i = fK
bm:
	if i != 0 {
		goto bn
	}
	p = 492
	q = c
	goto a
bf:
	cB = 0
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		ac = cB
		c = cC
		goto g
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	ac = cB
	c = cE
	goto g
bg:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto ah
	}
	fv = m.G22
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cz, fw)
	a = m.M
	if fx != 0 {
		goto bo
	}
	p = 489
	q = bb
	goto a
ah:
	cA = Fn7469(m, bc)
	a = m.M
	if cA != 0 {
		w = cA
		goto ae
	}
	p = 489
	q = bb
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bh:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	be = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cF {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cF + 1
bp:
	cG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cG + 1
bq:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	as = bd
	cJ = b + 80
	ab = be
	cK = 2
	goto bi
bj:
	cP = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[500])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[501])))
	if cQ < 1 {
		goto aj
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if fB != 32 {
		goto aj
	}
	cR = m.G1
	cS = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[501]))) = cS
	G = *(*int32)(unsafe.Add(a, uint32(cR+1014452+cS<<2)+1540))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(G))) = aZ
	fC = m.Env.PyObject_Init(m, G, aP)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	n = G
br:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cY + 1
bt:
	at = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[492])))
	aR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[502])))
	aS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[503])))
	aT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[504])))
	fE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[505])))
	e = m.Env.X_PyObject_GC_New(m, fE)
	a = m.M
	if e == 0 {
		au = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	fF = m.G2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fF + 4037
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ + 1
bu:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aU
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aU)
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eD
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eD
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	if aR == aU {
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aR
	if aS == 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aS
	if aQ == 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c2 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aQ
	if aT == 0 {
		goto an
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aT
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ao
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	if c9 == 0 {
		goto bk
	}
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if da != 0 {
		h = da
		goto bv
	}
	db = Fn7622(m)
	a = m.M
	if db == 0 {
		goto ag
	}
	h = db
bv:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	de = m.G18
	bf = base.B2i32(h == de)
	if h == de {
		ac = bf
		c = h
		goto g
	}
	fG = m.G17
	if h == fG {
		ac = bf
		c = h
		goto g
	}
	fH = m.G5
	if h == fH {
		ac = bf
		c = h
		goto g
	}
	df = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= df {
		ac = df
		c = h
		goto g
	}
	p = 492
	q = h
	goto a
v:
	aV = 489
	dg = m.G1
	Fn7462(m, dg+32252, aV, dg+1676)
	a = m.M
	bg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		H = l
		I = bg
		J = aV
		goto i
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		H = l
		I = bg
		J = aV
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	H = l
	I = bg
	J = aV
	goto i
aj:
	fD = *(*int32)(unsafe.Add(a, uint32(aP)+152))
	cT = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, aP, 0)
	a = m.M
	if cT != 0 {
		n = cT
		goto br
	}
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < cV {
		au = cU
		goto v
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV + 1
	au = cW
	goto v
bl:
	fL = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	i = fL
	goto bm
bn:
	fM = m.G18
	if i == fM {
		goto ar
	}
	fN = m.G17
	if i == fN {
		goto ar
	}
	fO = m.G5
	if i != fO {
		goto bw
	}
ar:
	fP = m.G18
	dq = base.B2i32(i == fP)
	goto W
bw:
	dl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= dl {
		dq = dl
		goto W
	}
	H = i
	I = c
	J = 492
	goto i
a0:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto as
	}
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, dw, fY)
	a = m.M
	if fZ != 0 {
		goto bx
	}
	p = 494
	q = c
	goto a
as:
	dx = Fn7469(m, bi)
	a = m.M
	if dx != 0 {
		f = dx
		goto T
	}
	p = 494
	q = c
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
a1:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto by
	}
	f2 = m.G22
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dA, f3)
	a = m.M
	if f4 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dB = Fn7469(m, bj)
	a = m.M
	if dB == 0 {
		goto R
	}
	g = dB
	goto U
a2:
	dD = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[486])))
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[506])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bk, f6)
	a = m.M
	if aB == 0 {
		goto bz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dE {
		aX = aB
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dE + 1
	aX = aB
at:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		C = g
		K = az
		L = c
		N = aX
		O = f
		P = ay
		Q = aA
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+56))
	if dJ == 0 {
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if dK == 0 {
		goto au
	}
	ga = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	B = ga
av:
	if B != 0 {
		goto bA
	}
	dL = 0
	C = g
	K = o
	L = c
	N = dL
	O = f
	P = ay
	Q = dL
	goto f
bz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto aw
	}
	f7 = m.G22
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dF, f8)
	a = m.M
	if f9 != 0 {
		goto bB
	}
	C = g
	K = az
	L = c
	N = 0
	O = f
	P = ay
	Q = aA
	goto f
aw:
	dG = Fn7469(m, bk)
	a = m.M
	if dG != 0 {
		aX = dG
		goto at
	}
	C = g
	K = az
	L = c
	N = 0
	O = f
	P = ay
	Q = aA
	goto f
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
au:
	if dI == 0 {
		goto bC
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	if gb != 0 {
		gc = Fn7624(m, g, o)
		a = m.M
		B = gc
		goto av
	}
bC:
	gd = Fn7625(m, g, o)
	a = m.M
	B = gd
	goto av
bA:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto ax
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	ge = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[499])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dR == 0 {
		goto bD
	}
	gg = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	ad = gg
bE:
	if ad != 0 {
		goto bF
	}
	dS = 0
	aE = dS
	aF = c
	aG = B
	aH = f
	aI = 494
	aJ = dS
	goto r
bD:
	gh = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	ad = gh
	goto bE
bF:
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G12
	if gi == gj {
		goto bG
	}
	dX = b + 84
	aC = f
	dY = -2147483646
	ae = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dZ = Fn7459(m, aC, dX, dY)
	a = m.M
	if ae == 0 {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d4 {
		goto aA
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d5
	if d5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	if dZ != 0 {
		aD = dZ
		goto S
	}
	p = 494
	q = c
	goto a
bG:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dT {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dT + 1
bI:
	dU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dU + 1
bJ:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dV {
		goto aC
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dW
	if dW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aC:
	dX = b + 80
	aC = bl
	dY = 3
	ae = bm
	goto bH
aY:
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ev {
		z = j
		E = d
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	if ew != 0 {
		z = j
		E = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = j
	E = d
	goto d
}
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eU, b, bD, eV, as, bE, aW, bF, aX, bG, eW, eX, aY, bH, aZ, bI int32
	var at, eY, eZ, e0, e1, e2, bJ, a0, a1, bK, e3, bL, bM, a2, L, N int32
	var e4, e5, e6, e7, bN, c, O, W, bO, e8, e9, bP, fa, fb, fc, l int32
	var bQ, bR, fd, fe, bS, bT, bU, bV, bW, au, bX, ff, bY, fg, a3, av int32
	var aw, ax, bZ, ay, g, X, a4, i, j, e, fh, fi, b0, fj, a5, b1 int32
	var a6, b2, b3, a7, az, a8, b4, fk, fl, fm, b5, b6, b7, b8, fn, fo int32
	var b9, fp, fq, fr, F, ca, fs, ft, cb, cc, cd, ce, cf, cg, h, y int32
	var ch, ci, z, fu, a9, G, fv, cj, ba, ck, bb, cl, fw, H, k, n int32
	var cm, fx, fy, aA, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var A, bc, cz, P, cA, Q, cB, u, d, cC, fz, bd, fA, Y, cD, cE int32
	var fB, fC, fD, cF, f, fE, fF, fG, fH, cG, fI, cH, be, cI, bf, bg int32
	var cJ, cK, bh, cL, fJ, Z, cM, bi, bj, cN, fK, cO, bk, R, fL, fM int32
	var fN, aB, bl, cP, bm, cQ, fO, cR, bn, cS, fP, cT, aa, bo, fQ, aC int32
	var cU, cV, fR, fS, aD, cW, cX, cY, cZ, c0, c1, bp, c2, v, c3, c4 int32
	var fT, bq, fU, ab, c5, c6, fV, fW, fX, c7, t, c8, fY, fZ, c9, f0 int32
	var f1, f2, S, da, f3, f4, br, bs, db, dc, dd, de, ac, df, T, dg int32
	var o, dh, di, dj, dk, dl, dm, ad, dn, do, f5, dp, f6, dq, f7, f8 int32
	var w, aE, bt, dr, f9, ds, ga, dt, gb, gc, aF, I, du, gd, ge, U int32
	var dv, dw, dx, dy, dz, gf, dA, dB, dC, dD, dE, dF, bu, dG, dH, bv int32
	var dI, dJ, dK, aG, dL, dM, dN, aH, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, bw, bx, by, B, C, ae, af, D, E, ag, aI, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, x, bz, gg, d6, d7, bA, d8, ah, d9, bB, ea int32
	var ai, eb, aj, ec, ed, ee, aJ, ef, eg, eh, ei, ej, ek, V, aK, aL int32
	var gh, gi, aM, el, em, en, eo, ep, eq, bC, J, K, er, aN, es, et int32
	var eu, ev, ew, ex, p, q, r, s, aO, ey, ez, eA, eB, ak, al, am int32
	var aP, eC, eD, aQ, eE, eF, eG, an, ao, ap, eH, eI, eJ, eK, aR, eL int32
	var eM, aS, eN, eO, aq, aT, gj, gk, gl, aU, eP, eQ, aV, eR, eS, eT int32
	var ar int32
	var gm int64
	_, _, _, _ = e0, fS, gi, gl
	eU = m.G0
	b = eU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bD = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eV
	gm = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gm
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto Y
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto Z
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 77334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 27538
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, at+124398, b)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		goto o
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eR {
		goto o
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eS
	if eS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
o:
	eT = m.G1
	Fn8736(m, eT+77294, 2293, eT+3760)
	a = m.M
	ar = 0
j:
	m.G0 = b + 112
	return ar
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU == 0 {
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eP {
		goto i
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eQ
	if eQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 77334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 27538
	gj = m.G15
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, aT+124398, b+32)
	a = m.M
	goto h
aI:
	aq = L + 2
	goto c
aJ:
	aq = L + 3
	goto c
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	bO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e8 = m.G16
	e9 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[509])))
	if bO == e8 {
		goto aK
	}
	fa = m.G35
	if bO != fa {
		goto aL
	}
aK:
	fb = Fn8894(m, O, bP)
	a = m.M
	l = fb
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	if l != 0 {
		goto aN
	}
	bQ = 0
	ak = bQ
	al = bQ
	am = 2302
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP == 0 {
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eC {
		goto p
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD
	if eD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aQ == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	eG = m.G1
	Fn8736(m, eG+77294, am, eG+3760)
	a = m.M
	an = 0
	ao = ak
	ap = al
aO:
	if ao == 0 {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		goto r
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI
	if eI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if ap == 0 {
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eJ {
		goto s
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eK
	if eK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eL {
		goto t
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eM
	if eM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		ar = an
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eN {
		ar = an
		goto j
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eO
	if eO != 0 {
		ar = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ar = an
	goto j
aa:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		a2 = l2
		goto aP
	}
	a0 = l2
	a1 = b + 80 + l2<<2
	bK = bJ
aQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if e3 == 0 {
		aq = a0
		goto c
	}
	bL = a0 + 1
	bM = bK + -1
	if bM != 0 {
		a0 = bL
		a1 = a1 + 4
		bK = bM
		goto aQ
	}
	a2 = bL
aP:
	if uint32(l2+1) < 3 {
		goto k
	}
	L = a2
	N = b + 80 + a2<<2
aR:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if e4 == 0 {
		aq = L
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if e5 != 0 {
		goto aS
	}
	aq = L + 1
	goto c
aF:
	e1 = m.G1
	e2 = Fn8873(m, l3, bE, b+64, b+80, l2, as, e1+77334)
	a = m.M
	if e2 < 0 {
		goto h
	}
	goto aa
Y:
	if l2 != 2 {
		goto aH
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bH + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bI + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	goto k
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	eW = m.G1
	eX = Fn8873(m, l3, bE, b+64, b+80, l2, as, eW+77334)
	a = m.M
	if eX < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aa
aG:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto Z
aS:
	e6 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if e6 == 0 {
		goto aI
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if e7 == 0 {
		goto aJ
	}
	bN = L + 4
	if bN != 2 {
		L = bN
		N = N + 16
		goto aR
	}
	goto k
aL:
	fc = m.Env.PyObject_GetItem(m, O, bP)
	a = m.M
	l = fc
	goto aM
aN:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fd = m.G14
	if bR == fd {
		goto aX
	}
	fe = m.G13
	if bR != fe {
		goto aY
	}
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if bS <= 1073741823 {
		goto aZ
	}
	ay = 0
	g = l
	X = 0
u:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	i = a4
	j = ay
	e = a4
b:
	if X != 0 {
		goto a0
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = m.G14
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fh != fi {
		goto a1
	}
	if b0 <= j {
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(fj+j<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b1 < 1073741824 {
		b3 = b1
		a7 = a5
		goto ab
	}
	az = a5
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	h = az
	y = j + 1
a2:
	if i == 0 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(z)+92))
	a9 = fu
a3:
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	if G == 0 {
		goto a4
	}
	fv = m.G5
	if G != fv {
		goto a5
	}
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cj != 0 {
		a9 = cj
		goto a3
	}
	ba = 0
	H = ba
	k = ba
	n = ba
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, fy, b+64, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if aA == cp {
		goto a8
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	if k == cs {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if n == 0 {
		i = h
		j = y
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cx {
		i = h
		j = y
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		i = h
		j = y
		goto b
	}
	dV = e
a9:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	j = y
	e = dV
	goto b
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ey {
		goto y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez
	if ez != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	if q == 0 {
		ak = p
		al = r
		am = s
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		ak = p
		al = r
		am = s
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	if eB != 0 {
		ak = p
		al = r
		am = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ak = p
	al = r
	am = s
	goto l
af:
	if 1073741823 < a3 {
		ay = av
		g = aw
		X = ax
		goto u
	}
	bZ = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		ay = av
		g = aw
		X = ax
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ay = av
	g = aw
	X = ax
	goto u
aY:
	bV = 0
	bW = 2302
	au = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if au != 0 {
		goto ba
	}
	bX = 0
	p = bX
	q = bX
	r = bV
	s = bW
	goto a
aZ:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	bU = 0
	a3 = bT
	av = bU
	aw = l
	ax = bU
	goto af
ba:
	ff = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if bY == 0 {
		p = 0
		q = au
		r = bV
		s = bW
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)))
	a3 = fg
	av = -1
	aw = au
	ax = bY
	goto af
n:
	er = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = H
	if aN == 0 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < es {
		goto z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = et
	if et != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto A
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if n != 0 {
		goto bb
	}
	p = h
	q = g
	r = J
	s = K
	goto a
d:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	if D == aI {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dX {
		goto B
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dY
	if dY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if E == 0 {
		goto C
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		goto D
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto E
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	x = *(*int32)(unsafe.Add(a, uint32(d5)))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(d5))) = bz
	if x == bz {
		goto bc
	}
	gg = m.G5
	if x != gg {
		goto bd
	}
bc:
	if x == 0 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto F
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	ea = 0
	ai = ea
	eb = bz
	aj = ea
be:
	Fn8888(m, ag, b+96, b+92, b+88)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ec {
		goto ag
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	if ed != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eb
	if aJ == 0 {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto G
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eg
	if eg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if ai == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == 0 {
		goto ah
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if gh == V {
		goto ah
	}
	gi = m.Env.PyException_SetTraceback(m, aL, V)
	a = m.M
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = aL
	if aM == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	en = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < en {
		goto K
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eo
	if eo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if V == 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ep {
		goto L
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eq
	if eq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	J = ae
	K = af
	goto n
M:
	by = 0
	B = bw
	C = by
	ae = e
	af = bx
	D = by
	E = by
	goto d
ai:
	bw = 0
	bx = 2306
	goto M
bf:
	B = ad
	C = dW
	ae = o
	af = aE
	D = w
	E = 0
	goto d
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto aj
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
bg:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fn = m.G16
	fo = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[511])))
	if b8 == fn {
		goto bh
	}
	fp = m.G35
	if b8 != fp {
		goto bi
	}
bh:
	fq = Fn8894(m, O, b9)
	a = m.M
	F = fq
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	ca = 2309
	if F != 0 {
		goto bk
	}
	p = i
	q = 0
	r = e
	s = ca
	goto a
a0:
	a8 = m.T0[X].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if a8 != 0 {
		h = a8
		y = j
		goto a2
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto m
	}
	fk = m.G25
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn8760(m, b4, fl)
	a = m.M
	if fm != 0 {
		goto bl
	}
	p = i
	q = g
	r = e
	s = 2302
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(a7))) = b3 + 1
	az = a7
	goto ac
a1:
	if b0 <= j {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+16+j<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b2 {
		az = a6
		goto ac
	}
	b3 = b2
	a7 = a6
	goto ab
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bi:
	fr = m.Env.PyObject_GetItem(m, O, b9)
	a = m.M
	F = fr
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cb = m.Env.PyObject_VectorcallMethod(m, ft, b+64, int32(-2147483646), int32(0))
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto ak
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto al
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	if cb != 0 {
		an = cb
		ao = i
		ap = e
		goto aO
	}
	p = i
	q = cg
	r = e
	s = ca
	goto a
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ck + 1
bm:
	bb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cl {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cl + 1
bn:
	fw = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	k = bb
	n = fw
	goto a6
am:
	goto bf
a8:
	A = *(*int32)(unsafe.Add(a, uint32(z)+88))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A != 0 {
		goto bo
	}
	cz = 0
	u = cz
	d = cz
N:
	cC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[512])))
	bd = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[513])))
	fA = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bd, fA)
	a = m.M
	if Y == 0 {
		goto bp
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		f = Y
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD + 1
	f = Y
an:
	if d == f {
		aC = 1
		goto O
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto P
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fG&64 == 0 {
		goto P
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < cG {
		goto ao
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fI&64 == 0 {
		goto ao
	}
	cH = 1
	if d == f {
		Z = cH
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if be == 0 {
		goto bq
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= cI {
		goto br
	}
	cM = 0
bs:
	aC = cM
O:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto ap
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if A == 0 {
		goto aq
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if fR == u {
		goto aq
	}
	fS = m.Env.PyException_SetTraceback(m, A, u)
	a = m.M
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = A
	if aD == 0 {
		goto Q
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cW {
		goto Q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cX
	if cX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto R
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if u == 0 {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto S
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if aC != 0 {
		goto bt
	}
	J = e
	K = 2304
	goto n
bo:
	P = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cA + 1
bu:
	Q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	if Q == 0 {
		u = 0
		d = P
		goto N
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		u = Q
		d = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB + 1
	u = Q
	d = P
	goto N
bp:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ar
	}
	fB = m.G22
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cE, fC)
	a = m.M
	if fD != 0 {
		goto bv
	}
	J = e
	K = 2305
	goto n
ar:
	cF = Fn8739(m, bd)
	a = m.M
	if cF != 0 {
		f = cF
		goto an
	}
	J = e
	K = 2305
	goto n
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
P:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	aC = fQ
	goto O
ao:
	if cG&67108864 == 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= bi {
		goto bw
	}
	bo = 0
as:
	aC = bo
	goto O
e:
	cM = Z
	goto bs
bq:
	bh = d
bx:
	if bh == 0 {
		goto by
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if cL != f {
		bh = cL
		goto bx
	}
	Z = cH
	goto e
br:
	bf = be + 16
	bg = cI + -1
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	cK = base.B2i32(cJ == f)
	if cJ == f {
		Z = cK
		goto e
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bz
	}
	Z = cK
	goto e
by:
	fJ = m.G24
	Z = base.B2i32(f == fJ)
	goto e
bw:
	bj = f + 16
	cN = bi
bA:
	fK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if d == fK {
		goto bB
	}
	cO = cN + -1
	if cO != 0 {
		bj = bj + 4
		cN = cO
		goto bA
	}
	bk = 0
bC:
	R = *(*int32)(unsafe.Add(a, uint32(f+16+bk<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto f
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if fN&64 == 0 {
		goto f
	}
	aB = 1
	if d == R {
		aa = aB
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bl == 0 {
		goto bD
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if cP < 1 {
		goto f
	}
	bm = bl + 16
	cQ = cP
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fO == R {
		aa = aB
		goto g
	}
	cR = cQ + -1
	if cR == 0 {
		goto f
	}
	bm = bm + 4
	cQ = cR
	goto bE
bB:
	bo = 1
	goto as
g:
	bo = aa
	goto as
bF:
	aa = 0
	goto g
f:
	cT = bk + 1
	if cT != bi {
		bk = cT
		goto bC
	}
	goto bF
bD:
	bn = d
bG:
	if bn == 0 {
		goto bH
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if cS != R {
		bn = cS
		goto bG
	}
	aa = aB
	goto g
bH:
	fP = m.G24
	if R == fP {
		aa = aB
		goto g
	}
	goto f
bt:
	c2 = m.G1
	Fn8736(m, c2+77294, 2304, c2+3760)
	a = m.M
	Fn8888(m, z, b+100, b+104, b+108)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c3 + 1
bI:
	c4 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[512])))
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[514])))
	fU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bq, fU)
	a = m.M
	if ab == 0 {
		goto bJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		t = ab
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c5 + 1
	t = ab
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fY = m.G16
	fZ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[515])))
	if c8 == fY {
		goto bK
	}
	f0 = m.G35
	if c8 != f0 {
		goto bL
	}
bK:
	f1 = Fn8894(m, h, c9)
	a = m.M
	S = f1
bM:
	da = 2306
	if S == 0 {
		bw = t
		bx = da
		goto M
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f4 = m.G12
	if f3 == f4 {
		goto bN
	}
	ac = t
	df = -2147483647
	T = 0
	dg = b + 68
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	o = Fn8729(m, ac, dg, df)
	a = m.M
	if T == 0 {
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto T
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto au
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto av
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	ad = 0
	if o == ad {
		bw = ad
		bx = da
		goto M
	}
	if e == 0 {
		goto U
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto U
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	f5 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[516])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dq == 0 {
		goto bP
	}
	f7 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	w = f7
bQ:
	aE = 2307
	if w != 0 {
		goto bR
	}
	bt = 0
	B = ad
	C = bt
	ae = o
	af = aE
	D = bt
	E = bt
	goto d
bJ:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bS
	}
	fV = m.G22
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, c6, fW)
	a = m.M
	if fX == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	c7 = Fn8739(m, bq)
	a = m.M
	if c7 == 0 {
		goto ai
	}
	t = c7
	goto at
bL:
	f2 = m.Env.PyObject_GetItem(m, h, c9)
	a = m.M
	S = f2
	goto bM
bN:
	br = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = db + 1
bT:
	dc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dc {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dc + 1
bU:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto aw
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ac = br
	df = 2
	T = bs
	dg = b + 64
	goto bO
bP:
	f8 = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	w = f8
	goto bQ
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
bV:
	f9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[517])))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if dt == 0 {
		goto bW
	}
	gb = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	aF = gb
bX:
	if aF == 0 {
		dW = c
		goto am
	}
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I != 0 {
		goto bY
	}
	B = ad
	C = c
	ae = o
	af = aE
	D = w
	E = aF
	goto d
bW:
	gc = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	aF = gc
	goto bX
bY:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483646), int32(0))
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto ax
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		goto ay
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	if U == 0 {
		dW = 0
		goto am
	}
	dz = 0
	gf = m.Env.PyObject_SetItem(m, w, U, v)
	a = m.M
	if !(dz <= gf) {
		B = U
		C = 0
		ae = o
		af = aE
		D = w
		E = dz
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto az
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dC {
		goto aA
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto aB
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dG {
		goto aC
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dH
	if dH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dI {
		goto aD
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dJ
	if dJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aD:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == dK {
		goto V
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
V:
	dN = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = H
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dO
	if aH == dO {
		goto W
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dP {
		goto W
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dQ
	if dQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	if k == 0 {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if n == 0 {
		i = h
		j = y
		e = o
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dT {
		i = h
		j = y
		e = o
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU
	if dU != 0 {
		i = h
		j = y
		e = o
		goto b
	}
	dV = o
	goto a9
bd:
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d8 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d8 + 1
b0:
	ah = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ah != 0 {
		goto b1
	}
	bB = 0
aE:
	ai = bB
	eb = x
	aj = bA
	goto be
b1:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		bB = ah
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9 + 1
	bB = ah
	goto aE
bb:
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ew <= 1073741823) {
		p = h
		q = g
		r = J
		s = K
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ex
	if ex != 0 {
		p = h
		q = g
		r = J
		s = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = h
	q = g
	r = J
	s = K
	goto a
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, ep, b, bH, ap, bI, aL, bJ, aM, bK, aN, bL, eq, er, aO, bM int32
	var aP, bN, aQ, bO, aq, es, et, eu, ev, ew, bP, bQ, aR, aS, ex, aT int32
	var aU, V, W, ey, ez, eA, eB, bR, v, bS, eC, aV, eD, eE, aW, aX int32
	var bT, bU, bV, bW, aa, X, bX, bY, f, bZ, b0, b1, b2, b3, b4, eF int32
	var eG, b5, eH, eI, eJ, k, b6, eK, ab, eL, eM, aY, eN, eO, eP, w int32
	var eQ, eR, eS, eT, eU, aZ, b7, b8, b9, ca, a0, eV, ac, cb, cc, cd int32
	var eW, eX, ce, eY, eZ, e0, a1, ar, cf, d, cg, e1, e2, ch, e3, e4 int32
	var e5, c, ad, a2, e6, ae, e7, e8, a3, e9, fa, fb, fc, ci, x, fd int32
	var fe, ff, fg, fh, a4, cj, ck, cl, cm, fi, af, fj, fk, a5, fl, fm int32
	var fn, cn, y, fo, fp, fq, fr, fs, a6, co, cp, cq, ft, ag, cr, cs int32
	var a7, fu, fv, s, a8, fw, ct, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, as, z, cu, fI, fJ, fK, cv, cw, Y, cx, cy, fL, fM, a9 int32
	var ba, cz, cA, cB, cC, Z, cD, K, cE, cF, fN, L, cG, ah, cH, cI int32
	var cJ, cK, cL, cM, bb, cN, cO, ai, cP, cQ, cR, cS, cT, bc, bd, cU int32
	var cV, cW, fO, cX, fP, cY, fQ, fR, g, fS, cZ, fT, fU, fV, c0, fW int32
	var c1, fX, fY, c2, fZ, c3, c4, c5, c6, N, c7, f0, f1, be, bf, c8 int32
	var c9, f2, at, au, av, bg, bh, e, da, db, dc, dd, de, i, j, f3 int32
	var f4, bi, df, f5, bj, bk, dg, f6, dh, f7, bl, f8, bm, di, f9, bn int32
	var ga, gb, bo, dj, dk, bp, dl, bq, dm, dn, gc, gd, ge, aw, do, dp int32
	var dq, dr, ds, dt, du, gf, gg, gh, h, gi, gj, aj, ak, dv, al, dw int32
	var dx, dy, ax, gk, gl, gm, gn, gp, dz, dA, dB, gq, A, dC, dD, dE int32
	var gr, br, O, am, dF, gs, dG, dH, gt, gu, gv, gw, gx, bs, bt, bu int32
	var dI, dJ, t, u, dK, dL, dM, dN, gy, gz, gA, l, n, o, p, q int32
	var r, dO, dP, bv, bw, dQ, dR, dS, P, G, H, I, dT, dU, dV, dW int32
	var dX, dY, ay, bx, by, bz, bA, bB, bC, bD, dZ, d0, d1, bE, B, C int32
	var D, E, F, d2, gB, az, aA, bF, aB, aC, aD, d3, Q, R, S, T int32
	var U, d4, d5, d6, d7, d8, d9, ea, eb, J, aE, ec, ed, aF, ee, ef int32
	var aG, eg, eh, an, aH, gC, gD, gE, aI, ei, ej, aJ, ek, el, aK, em int32
	var en, eo, ao int32
	var gF, gG int64
	_, _, _, _, _, _ = eu, fV, gq, gv, gA, gE
	bG = 0
	ep = m.G0
	b = ep - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bH = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gG
	if l3 == bG {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto g
	}
	if ap == 0 {
		goto N
	}
	bI = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 27538
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, aq+124398, b+64)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aJ == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aK == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	eo = m.G1
	Fn9125(m, eo+107542, 142, eo+2093)
	a = m.M
	ao = 0
i:
	m.G0 = b + 176
	return ao
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aI == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 27538
	gC = m.G15
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aH+124398, b+96)
	a = m.M
	goto g
ax:
	an = W + 2
	goto e
ay:
	an = W + 3
	goto e
az:
	an = l2 + aS
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bS + 1
aA:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eE = m.G12
	if eD == eE {
		goto aB
	}
	aa = v
	X = 0
	bX = b + 132
	bY = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	f = Fn9118(m, aa, bX, bY)
	a = m.M
	if X == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	if f != 0 {
		goto aD
	}
	b3 = m.G1
	Fn9125(m, b3+107542, 143, b3+2093)
	a = m.M
	J = 0
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		ao = J
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eg {
		ao = J
		goto i
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eh
	if eh != 0 {
		ao = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ao = J
	goto i
R:
	bP = 3
	bQ = l2 & bP
	if bQ == bP {
		aU = l2
		goto aE
	}
	aR = b + 144 + l2<<2
	aS = 0
aF:
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ex == 0 {
		goto az
	}
	aT = aS + 1
	if bQ^aT != 3 {
		aR = aR + 4
		aS = aT
		goto aF
	}
	aU = l2 + aT
aE:
	if uint32(l2) < 3 {
		goto j
	}
	V = b + 144 + aU<<2
	W = aU
aG:
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if ey == 0 {
		an = W
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ez != 0 {
		goto aH
	}
	an = W + 1
	goto e
au:
	ev = m.G1
	ew = Fn9182(m, l3, bI, b+128, b+144, l2, ap, ev+109564)
	a = m.M
	if ew < 0 {
		goto g
	}
	goto R
N:
	if l2 != 3 {
		goto aw
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bN {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bO + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	goto j
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bL {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bL + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	eq = m.G1
	er = Fn9182(m, l3, bI, b+128, b+144, l2, ap, eq+109564)
	a = m.M
	if er < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto R
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	goto O
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bJ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bJ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	goto P
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if eA == 0 {
		goto ax
	}
	eB = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if eB == 0 {
		goto ay
	}
	bR = W + 4
	if bR != 3 {
		V = V + 16
		W = bR
		goto aG
	}
	goto j
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bT + 1
aO:
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	aa = aW
	X = aX
	bX = b + 128
	bY = 2
	goto aC
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G16
	eG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[521])))
	if b4 == eF {
		goto aQ
	}
	eH = m.G35
	if b4 != eH {
		goto aR
	}
aQ:
	eI = Fn9192(m, f, b5)
	a = m.M
	k = eI
aS:
	b6 = 148
	if k != 0 {
		goto aT
	}
	d0 = 0
	d1 = b6
aU:
	bE = 0
	B = d0
	C = bE
	D = bE
	E = d1
	F = bE
c:
	d2 = m.G1
	Fn9125(m, d2+107542, E, d2+2093)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	az = B
	aA = C
	bF = gB
	aB = D
	aC = 0
	aD = F
aV:
	if 1073741823 < bF {
		Q = az
		R = aA
		S = aB
		T = aC
		U = aD
		goto y
	}
	d3 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		Q = az
		R = aA
		S = aB
		T = aC
		U = aD
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Q = az
	R = aA
	S = aB
	T = aC
	U = aD
y:
	if Q == 0 {
		goto z
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		goto z
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if R == 0 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto A
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	if S == 0 {
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	if U == 0 {
		J = T
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ea {
		J = T
		goto k
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eb
	if eb != 0 {
		J = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	J = T
	goto k
aR:
	eJ = m.Env.PyObject_GetItem(m, f, b5)
	a = m.M
	k = eJ
	goto aS
aT:
	eK = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[522])))
	eL = m.G5
	if ab != eL {
		goto aW
	}
	eM = m.G5
	if k != eM {
		goto l
	}
	ac = 1
m:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if ac == 0 {
		goto aX
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eW = m.G16
	eX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[523])))
	if cd == eW {
		goto aY
	}
	eY = m.G35
	if cd != eY {
		goto aZ
	}
aY:
	eZ = Fn9192(m, f, ce)
	a = m.M
	a1 = eZ
a0:
	ar = 0
	if a1 != 0 {
		d = a1
		goto C
	}
	B = ar
	C = ar
	D = ar
	E = b6
	F = ar
	goto c
D:
	dZ = 0
	B = d
	C = dZ
	D = dZ
	E = bD
	F = c
	goto c
E:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	B = bx
	C = by
	D = bz
	E = bB
	F = bC
	goto c
f:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto U
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	if G == 0 {
		goto F
	}
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dV {
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dW
	if dW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if H == 0 {
		bD = I
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dX {
		bD = I
		goto D
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dY
	ay = 0
	if dY != 0 {
		B = d
		C = ay
		D = ay
		E = I
		F = c
		goto c
	}
	bx = d
	by = ay
	bz = ay
	bA = H
	bB = I
	bC = c
	goto E
V:
	dS = 0
	P = dQ
	G = dS
	H = dS
	I = dR
	goto f
G:
	B = d
	C = bv
	D = 0
	E = bw
	F = c
	goto c
a:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if dO <= 1073741823 {
		goto a1
	}
	B = p
	C = l
	D = n
	E = q
	F = r
	goto c
a2:
	eV = m.Env.PyUnicode_Equal(m, k, ab)
	a = m.M
	ac = base.B2i32(eV != 0)
	goto m
l:
	w = m.Env.PyObject_RichCompare(m, k, ab, int32(2))
	a = m.M
	if w != 0 {
		goto a3
	}
	ca = 0
a4:
	a0 = 0
	l = a0
	n = a0
	o = k
	p = ca
	q = 148
	r = a0
	goto a
aW:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eN = m.G10
	if aY == eN {
		goto l
	}
	eO = m.G26
	if aY != eO {
		goto a5
	}
	if k != ab {
		goto l
	}
	ac = 1
	goto m
a5:
	eP = m.G27
	if aY != eP {
		goto l
	}
	if k != ab {
		goto a2
	}
	ac = 1
	goto m
a3:
	eQ = m.G18
	if w == eQ {
		goto W
	}
	eR = m.G17
	if w == eR {
		goto W
	}
	eS = m.G5
	if w != eS {
		goto a6
	}
W:
	eT = m.G18
	aZ = base.B2i32(w == eT)
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	b9 = 0
	if b9 <= aZ {
		ac = aZ
		goto m
	}
	ca = b9
	goto a4
a6:
	eU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aZ = eU
	goto a7
C:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e1 = m.G16
	e2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[521])))
	if cg == e1 {
		goto a8
	}
	e3 = m.G35
	if cg != e3 {
		goto a9
	}
a8:
	e4 = Fn9192(m, d, ch)
	a = m.M
	c = e4
ba:
	if c != 0 {
		goto bb
	}
	d0 = d
	d1 = 149
	goto aU
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		d = f
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
	d = f
	goto C
aZ:
	e0 = m.Env.PyObject_GetItem(m, f, ce)
	a = m.M
	a1 = e0
	goto a0
a9:
	e5 = m.Env.PyObject_GetItem(m, d, ch)
	a = m.M
	c = e5
	goto ba
bb:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	a2 = ad + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if ad == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 2
	if 1073741821 < ad {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	e6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[524])))
	e7 = m.G5
	if ae != e7 {
		goto bc
	}
	e8 = m.G5
	if c != e8 {
		goto o
	}
H:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto I
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	fO = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[525])))
	fP = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cY == cW {
		goto bd
	}
	fQ = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, aV, cX)
	a = m.M
	g = fQ
be:
	if g != 0 {
		goto bf
	}
	bv = 0
	bw = 153
	goto G
J:
	l = bc
	n = 0
	o = c
	p = d
	q = bd
	r = c
	goto a
Y:
	bc = 0
	bd = cT
	goto J
Z:
	if cm == 0 {
		goto H
	}
	fi = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[526])))
	fj = m.G5
	if af != fj {
		goto bg
	}
	fk = m.G5
	if c != fk {
		goto p
	}
	ag = 0
q:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if ag == 0 {
		goto I
	}
	a7 = 150
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[527])))
	s = Fn9114(m, fv)
	a = m.M
	if s == 0 {
		bD = a7
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G27
	if a8 != fw {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		z = c
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct + 1
	z = c
ab:
	cu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	fK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = fK + 36
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Y = Fn9193(m, b+128, 3, cv, cw<<25>>31+int32(uint32(cw)>>2)&7)
	a = m.M
	if Y != 0 {
		goto bi
	}
	P = s
	G = z
	H = 0
	I = 151
	goto f
o:
	ci = 149
	x = m.Env.PyObject_RichCompare(m, c, ae, int32(3))
	a = m.M
	if x == 0 {
		cT = ci
		goto Y
	}
	fd = m.G18
	if x == fd {
		goto ac
	}
	fe = m.G17
	if x == fe {
		goto ac
	}
	ff = m.G5
	if x != ff {
		goto bj
	}
ac:
	fg = m.G18
	a4 = base.B2i32(x == fg)
bk:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	cl = 0
	if a4 < cl {
		bc = cl
		bd = ci
		goto J
	}
	cm = a4
	goto Z
bc:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = m.G10
	if a3 == e9 {
		goto o
	}
	fa = m.G26
	if a3 != fa {
		goto bl
	}
	if c == ae {
		goto H
	}
	goto o
bl:
	fb = m.G27
	if a3 != fb {
		goto o
	}
	if c == ae {
		goto H
	}
	fc = m.Env.PyUnicode_Equal(m, c, ae)
	a = m.M
	cm = base.B2i32(fc == 0)
	goto Z
bj:
	fh = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	a4 = fh
	goto bk
bm:
	ft = m.Env.PyUnicode_Equal(m, c, af)
	a = m.M
	ag = base.B2i32(ft == 0)
	goto q
p:
	cn = 149
	y = m.Env.PyObject_RichCompare(m, c, af, int32(3))
	a = m.M
	if y == 0 {
		cT = cn
		goto Y
	}
	fo = m.G18
	if y == fo {
		goto ae
	}
	fp = m.G17
	if y == fp {
		goto ae
	}
	fq = m.G5
	if y != fq {
		goto bn
	}
ae:
	fr = m.G18
	a6 = base.B2i32(y == fr)
bo:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto af
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cq = 0
	if a6 < cq {
		bc = cq
		bd = cn
		goto J
	}
	ag = a6
	goto q
bg:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G10
	if a5 == fl {
		goto p
	}
	fm = m.G26
	if a5 != fm {
		goto bp
	}
	if c != af {
		goto p
	}
	ag = 0
	goto q
bp:
	fn = m.G27
	if a5 != fn {
		goto p
	}
	if c != af {
		goto bm
	}
	ag = 0
	goto q
bn:
	fs = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	a6 = fs
	goto bo
bh:
	fx = m.G26
	if a8 != fx {
		goto bq
	}
	fy = m.G26
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
	fA = m.T0[fz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	as = fA
ag:
	if as != 0 {
		z = as
		goto ab
	}
	dQ = s
	dR = 151
	goto V
bq:
	fB = m.G10
	if a8 == fB {
		fC = m.G10
		fD = *(*int32)(unsafe.Add(a, uint32(fC)+44))
		fE = m.T0[fD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		as = fE
		goto ag
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[530])))
	fH = m.Env.PyObject_Format(m, c, fG)
	a = m.M
	as = fH
	goto ag
bi:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	fL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fM = m.G12
	if fL == fM {
		goto br
	}
	Z = s
	cD = b + 164
	K = 0
	cE = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	cF = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	L = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[532])))
	if L == 0 {
		goto bt
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cG + 1
bu:
	ah = m.Env.PyObject_Vectorcall(m, Z, cD, cE, L)
	a = m.M
	Fn9103(m, K)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto ak
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM
	if cM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	bb = 0
	if ah == bb {
		bv = bb
		bw = a7
		goto G
	}
	Fn9194(m, ah, 0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		bv = bb
		bw = a7
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	ai = 0
	cP = 150
	if cO == ai {
		bx = d
		by = ai
		bz = ai
		bA = ah
		bB = cP
		bC = c
		goto E
	}
	B = d
	C = ai
	D = ai
	E = cP
	F = c
	goto c
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cz {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cz + 1
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA + 1
bw:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	Z = a9
	cD = b + 160
	K = ba
	cE = 2
	goto bs
bt:
	cQ = 0
	if K == cQ {
		goto K
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	P = Z
	G = cQ
	H = Y
	I = 150
	goto f
bd:
	fR = m.Env.PyObject_GetAttr(m, aV, cX)
	a = m.M
	g = fR
	goto be
bf:
	fS = m.G5
	if g == fS {
		cZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 20011
		fT = m.G4
		fU = *(*int32)(unsafe.Add(a, uint32(fT)))
		fV = m.Env.PyErr_Format(m, fU, cZ+124562, b)
		a = m.M
		c0 = 0
		fW = m.G5
		P = fW
		G = c0
		H = c0
		I = 153
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fX = m.G16
	fY = m.G1
	if c1 == fX {
		goto bx
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[533])))
	fZ = m.G35
	if c1 != fZ {
		goto by
	}
bx:
	c3 = m.Env.PyDict_Size(m, g)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c4 <= 1073741823 {
		goto bz
	}
	av = g
	bg = 1
	bh = c3
am:
	if av != 0 {
		e = av
		da = bg
		db = bh
		goto an
	}
	dQ = g
	dR = 153
	goto V
an:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	de = 0
	i = de
	j = de
bA:
	if da == 0 {
		goto bB
	}
	f3 = m.Env.PyDict_Size(m, e)
	a = m.M
	if db != f3 {
		goto bC
	}
	f4 = m.Env.PyDict_Next(m, e, b+172, b+128, b+160)
	a = m.M
	if f4 == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	df = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < df {
		bj = bi
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = df + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bj = f5
bD:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dg {
		t = bk
		u = bj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dg + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	t = f6
	u = bj
d:
	if j == 0 {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dK {
		goto L
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	if dL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	gy = m.Env.PyObject_SetItem(m, d, u, t)
	a = m.M
	if 0 <= gy {
		i = t
		j = u
		goto bA
	}
	l = u
	n = t
	o = e
	p = d
	q = 154
	r = c
	goto a
ap:
	e = N
	da = 0
	db = 0
	goto an
by:
	if c2 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	c6 = 0
	N = m.Env.PyObject_VectorcallMethod(m, c2, b+128, int32(-2147483647), c6)
	a = m.M
	if N != 0 {
		goto bF
	}
	P = g
	G = c6
	H = 0
	I = 153
	goto f
bz:
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4 + c5
	av = g
	bg = c5
	bh = c3
	goto am
r:
	av = at
	bg = au
	bh = 0
	goto am
bE:
	f2 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	at = f2
	au = 0
	goto r
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f0 = m.G13
	if c7 == f0 {
		goto ap
	}
	f1 = m.G14
	if c7 == f1 {
		goto ap
	}
	be = m.Env.PyObject_GetIter(m, N)
	a = m.M
	bf = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		at = be
		au = bf
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		at = be
		au = bf
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	at = be
	au = bf
	goto r
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gz = m.G1
	gA = m.Env.PyErr_Format(m, dz, gz+124482, b+48)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = ax
	r = c
	goto a
s:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+87)))
	if gj&4 == 0 {
		goto bH
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aj != 2 {
		goto bI
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dv + 1
bJ:
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dw + 1
bK:
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		t = al
		u = ak
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy != 0 {
		t = al
		u = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = al
	u = ak
	goto d
bC:
	gf = m.G1
	gg = m.G6
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	m.Env.PyErr_SetString(m, gh, gf+48484)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
b:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if dt <= 1073741823 {
		goto bL
	}
	Q = d
	R = j
	S = i
	T = f
	U = c
	goto y
bB:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f7 = m.G13
	if dh != f7 {
		goto bM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f8 <= bl {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl + 1
	bm = *(*int32)(unsafe.Add(a, uint32(e+16+bl<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(bm)))
	if di < 1073741824 {
		dk = di
		bp = bm
		goto ar
	}
	h = bm
	goto s
bN:
	dl = m.Env.PyIter_Next(m, e)
	a = m.M
	if dl != 0 {
		h = dl
		goto s
	}
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	if dm == 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn == 0 {
		goto b
	}
	gc = m.G25
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = Fn9188(m, dn, gd)
	a = m.M
	if ge != 0 {
		goto bO
	}
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(bp))) = dk + 1
	h = bp
	goto s
bM:
	f9 = m.G14
	if dh != f9 {
		goto bN
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ga = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ga <= bn {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn + 1
	gb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(gb+bn<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= dj {
		h = bo
		goto s
	}
	dk = dj
	bp = bo
	goto ar
bO:
	aw = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+88)) = do
	if aw == do {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto b
bL:
	du = dt + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	az = d
	aA = j
	bF = du
	aB = i
	aC = f
	aD = c
	goto aV
bH:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A != 0 {
		goto bP
	}
	dC = 0
	bs = dC
	bt = dC
	bu = h
as:
	Fn9103(m, A)
	a = m.M
	Fn9103(m, bt)
	a = m.M
	Fn9103(m, bs)
	a = m.M
	Fn9103(m, bu)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = 153
	r = c
	goto a
bI:
	ax = 153
	if aj < 0 {
		l = j
		n = i
		o = e
		p = d
		q = ax
		r = c
		goto a
	}
	gk = m.G5
	if h == gk {
		gl = m.G1
		gm = m.G15
		gn = *(*int32)(unsafe.Add(a, uint32(gm)))
		m.Env.PyErr_SetString(m, gn, gl+65530)
		a = m.M
		l = j
		n = i
		o = e
		p = d
		q = ax
		r = c
		goto a
	}
	gp = m.G9
	dz = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1 < uint32(aj) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	dA = m.G1
	if aj == 1 {
		goto bQ
	}
	dB = 27538
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dA + dB
	gq = m.Env.PyErr_Format(m, dz, dA+52812, b+32)
	a = m.M
	l = j
	n = i
	o = e
	p = d
	q = ax
	r = c
	goto a
bQ:
	dB = 124857
	goto bR
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		t = am
		u = O
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		t = am
		u = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = am
	u = O
	goto d
bP:
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dD {
		goto at
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dE
	if dE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	gr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gr)+112))
	O = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if O != 0 {
		goto bT
	}
	dF = 0
bU:
	gs = Fn9195(m)
	a = m.M
	if gs != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = m.G1
	if O != 0 {
		goto bW
	}
	dH = 27538
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG + dH
	gt = m.G9
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, dG+52812, b+16)
	a = m.M
bV:
	bs = 0
	bt = O
	bu = 0
	goto as
bY:
	gw = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	gx = Fn9196(m, gw, 2)
	a = m.M
	if gx == 0 {
		goto bS
	}
	bs = am
	bt = O
	bu = 0
	goto as
bT:
	am = m.T0[br].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if am != 0 {
		goto bY
	}
	dF = 1
	goto bU
bW:
	dH = 124857
	goto bX
a1:
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		B = p
		C = l
		D = n
		E = q
		F = r
		goto c
	}
	bx = p
	by = l
	bz = n
	bA = o
	bB = q
	bC = r
	goto E
}
func Fn9755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, e5, b, Q, aO, bs, e6, e7, H, e8, bt, e9, bu, aP, bv, fa int32
	var bw, fb, bx, aQ, by, fc, bz, fd, bA, aR, bB, fe, bC, ff, bD, aS int32
	var bE, fg, bF, fh, bG, aT, bH, fi, bI, fj, bJ, aU, bK, fk, bL, fl int32
	var bM, aV, bN, fm, bO, fn, bP, aW, bQ, fo, bR, fp, bS, fq, c, fr int32
	var bT, fs, bU, ft, bV, fu, bW, fv, bX, fw, bY, fx, bZ, fy, b0, fz int32
	var h, ah, fA, fB, fC, b1, b2, ai, b3, b4, aj, b5, b6, ak, b7, b8 int32
	var al, b9, ca, am, cb, cc, an, cd, ce, ao, cf, cg, ap, ch, ci, cj int32
	var aq, ar, aX, aY, aZ, a0, as, a1, a2, ck, fD, a3, fE, R, cl, cm int32
	var fF, fG, fH, cn, g, co, fI, a4, fJ, S, cp, cq, fK, fL, fM, cr int32
	var d, fN, cs, fO, a5, fP, T, ct, cu, fQ, fR, fS, cv, j, fT, fU int32
	var a6, a7, cw, cx, cy, cz, I, U, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, e, cK, fV, a8, fW, V, cL, cM, fX, fY, fZ, cN, k, f0 int32
	var cO, f1, cP, f2, f3, l, cQ, cR, cS, f4, f5, a9, ba, cT, cU, cV int32
	var cW, cX, t, J, cY, f6, u, cZ, i, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, f7, c9, f8, bb, f9, W, da, db, ga, gb, gc, dc, n, gd int32
	var dd, ge, de, gf, gg, o, df, at, dg, dh, gh, gi, bc, bd, di, dj int32
	var dk, dl, dm, K, X, dn, do, dp, dq, dr, ds, dt, du, dv, s, dw int32
	var gj, be, gk, Y, dx, dy, gl, gm, gn, dz, p, gp, dA, gq, dB, gr int32
	var gs, q, dC, dD, dE, gt, gu, bf, bg, dF, dG, dH, dI, dJ, L, dK int32
	var v, gv, w, dL, au, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, gw int32
	var dW, gx, bh, gy, Z, dX, dY, gz, gA, gB, dZ, r, gC, gD, bi, bj int32
	var d0, d1, d2, d3, d4, aa, N, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var av, ee, f, ef, eg, eh, ei, ej, gE, gF, gG, gH, O, aw, ek, el int32
	var em, en, bk, bl, bm, bn, bo, bp, eo, ep, eq, er, bq, ab, ac, ad int32
	var ae, af, es, ax, ay, az, aA, aB, aC, aD, et, x, y, z, A, B int32
	var C, D, E, F, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, P, eM, G, aE, eN, eO, aF, eP, eQ, aG int32
	var eR, eS, aH, eT, eU, aI, eV, eW, aJ, eX, eY, aK, eZ, e0, aL, e1 int32
	var e2, aM, e3, e4, ag int32
	var aN, gI, gJ, gK, gL, gM int64
	_ = fC
	br = 0
	e5 = m.G0
	b = e5 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Q = m.G1
	gI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gM
	if l3 == br {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO <= -1 {
		goto a
	}
	if aO == 0 {
		goto M
	}
	if l2 != 0 {
		goto N
	}
	bs = 0
	e6 = m.G1
	e7 = Fn9730(m, l3, l1+l2<<2, b+32, b+80, bs, aO, e6+52040)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e7 < bs {
		goto az
	}
	if H != 0 {
		aP = H
		goto aA
	}
	e8 = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bt {
		goto aB
	}
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = bt + 1
aB:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	aP = bu
aA:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bv != 0 {
		aQ = bv
		goto aC
	}
	fa = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < bw {
		goto aD
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = bw + 1
aD:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	aQ = bx
aC:
	by = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if by != 0 {
		aR = by
		goto aE
	}
	fc = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < bz {
		goto aF
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = bz + 1
aF:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	aR = bA
aE:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bB != 0 {
		aS = bB
		goto aG
	}
	fe = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bC {
		goto aH
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = bC + 1
aH:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	aS = bD
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bE != 0 {
		aT = bE
		goto aI
	}
	fg = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bF {
		goto aJ
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bF + 1
aJ:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	aT = bG
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != 0 {
		aU = bH
		goto aK
	}
	fi = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bI {
		goto aL
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = bI + 1
aL:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	aU = bJ
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bK != 0 {
		aV = bK
		goto aM
	}
	fk = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bL {
		goto aN
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = bL + 1
aN:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	aV = bM
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN != 0 {
		aW = bN
		goto aO
	}
	fm = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < bO {
		goto aP
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = bO + 1
aP:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	aW = bP
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bQ != 0 {
		aq = bQ
		ar = aP
		aX = aQ
		aY = aR
		aZ = aS
		a0 = aT
		as = aU
		a1 = aV
		a2 = aW
		goto O
	}
	fo = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bR {
		goto aQ
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = bR + 1
aQ:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	aq = bS
	ar = aP
	aX = aQ
	aY = aR
	aZ = aS
	a0 = aT
	as = aU
	a1 = aV
	a2 = aW
O:
	ck = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[539])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[540])))
	fE = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fD, a3, fE)
	a = m.M
	if R == 0 {
		goto aR
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cl {
		g = R
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cl + 1
	g = R
P:
	co = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[539])))
	a4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[541])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a4, fJ)
	a = m.M
	if S == 0 {
		goto aS
	}
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		d = S
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cp + 1
	d = S
Q:
	fN = m.G5
	if ar == fN {
		goto aT
	}
	cs = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[539])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[542])))
	fP = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fO, a5, fP)
	a = m.M
	if T == 0 {
		goto aU
	}
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		j = T
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ct + 1
	j = T
R:
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fU = m.G12
	if fT == fU {
		goto aV
	}
	I = 0
	U = j
	cA = b + 36
	cB = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	cC = Fn9612(m, U, cA, cB)
	a = m.M
	if I == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cF {
		goto S
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cG
	if cG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	if cC == 0 {
		goto f
	}
	e = cC
T:
	cK = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[539])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[543])))
	fW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fV, a8, fW)
	a = m.M
	if V == 0 {
		goto aX
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		k = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cL + 1
	k = V
U:
	f0 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[544])))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cP == 0 {
		goto aY
	}
	f2 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, k, cO)
	a = m.M
	l = f2
aZ:
	cQ = 1140
	if l != 0 {
		goto a0
	}
	ab = k
	ac = 0
	ad = cQ
	ae = d
	af = e
c:
	es = 0
	ax = ab
	ay = es
	az = ac
	aA = ad
	aB = ae
	aC = es
	aD = af
g:
	et = 0
	x = ax
	y = et
	z = ay
	A = az
	B = et
	C = aA
	D = aB
	E = aC
	F = aD
h:
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if D == 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ew {
		goto i
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ex
	if ex != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if F == 0 {
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ey {
		goto j
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ez
	if ez != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto k
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	eC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eC {
		goto l
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eD
	if eD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eE {
		goto m
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eF
	if eF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eI {
		goto o
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eJ
	if eJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if B == 0 {
		P = C
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eK {
		P = C
		goto b
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eL
	if eL != 0 {
		P = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	P = C
b:
	eM = m.G1
	Fn9626(m, eM+52025, P, eM+2429)
	a = m.M
	G = 0
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto r
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eP {
		goto r
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eQ
	if eQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aI == 0 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto v
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eY
	if eY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2
	if e2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM == 0 {
		ag = G
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e3 {
		ag = G
		goto d
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e4
	if e4 != 0 {
		ag = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ag = G
d:
	m.G0 = b + 128
	return ag
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if al == 0 {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto C
	}
	cb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cb {
		goto C
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cc
	if cc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto D
	}
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cd {
		goto D
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ce
	if ce != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		goto E
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cf {
		goto E
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cg
	if cg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
F:
	cj = m.G1
	Fn9626(m, cj+52025, 1053, cj+2429)
	a = m.M
	ag = 0
	goto d
az:
	if H == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b1 {
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b2
	if b2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 52040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27538
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, ah+124398, b)
	a = m.M
	goto a
M:
	if l2 != 0 {
		goto N
	}
	fq = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(fq)))
	if c < 1073741824 {
		goto a1
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
a2:
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fs
a3:
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
a4:
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fu
a5:
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
a6:
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fw
a7:
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fx
a8:
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
W:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	aq = h
	ar = h
	aX = h
	aY = h
	aZ = h
	a0 = h
	as = h
	a1 = h
	a2 = h
	goto O
a9:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	if 1073741815 < c {
		goto W
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = c + 9
	goto W
ba:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	if c != 1073741817 {
		goto a9
	}
	goto a8
bb:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	if c < 1073741818 {
		goto ba
	}
	goto a7
bc:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	if c != 1073741819 {
		goto bb
	}
	goto a6
bd:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	if c < 1073741820 {
		goto bc
	}
	goto a5
be:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if c != 1073741821 {
		goto bd
	}
	goto a4
bf:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	if c < 1073741822 {
		goto be
	}
	goto a3
a1:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	if c != 1073741823 {
		goto bf
	}
	goto a2
aR:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto X
	}
	fF = m.G22
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cm, fG)
	a = m.M
	if fH != 0 {
		goto bg
	}
	P = 1137
	goto b
X:
	cn = Fn9629(m, a3)
	a = m.M
	if cn != 0 {
		g = cn
		goto P
	}
	P = 1137
	goto b
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Y:
	bq = 0
	ab = bq
	ac = bq
	ad = eq
	ae = er
	af = bq
	goto c
Z:
	eq = 1138
	er = 0
	goto Y
aS:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bh
	}
	fK = m.G22
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cq, fL)
	a = m.M
	if fM == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cr = Fn9629(m, a4)
	a = m.M
	if cr == 0 {
		goto Z
	}
	d = cr
	goto Q
f:
	eq = 1139
	er = d
	goto Y
aT:
	cH = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		e = cH
		goto T
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI + 1
	e = cJ
	goto T
aU:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bi
	}
	fQ = m.G22
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, cu, fR)
	a = m.M
	if fS == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cv = Fn9629(m, a5)
	a = m.M
	if cv == 0 {
		goto f
	}
	j = cv
	goto R
aV:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cw {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cw + 1
bj:
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cx + 1
bk:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	I = a7
	U = a6
	cA = b + 32
	cB = 2
	goto aW
ab:
	ep = 0
	ab = ep
	ac = ep
	ad = 1140
	ae = d
	af = e
	goto c
aX:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bl
	}
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cM, fY)
	a = m.M
	if fZ == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cN = Fn9629(m, a8)
	a = m.M
	if cN == 0 {
		goto ab
	}
	k = cN
	goto U
aY:
	f3 = m.Env.PyObject_GetAttr(m, k, cO)
	a = m.M
	l = f3
	goto aZ
a0:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if cS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f5 = m.G12
	if f4 == f5 {
		goto bm
	}
	cX = b + 32 | 4
	t = 0
	J = l
	cY = -2147483648
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	f6 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[545])))
	if u == 0 {
		c7 = t
		c8 = J
		goto bo
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cZ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ + 1
bp:
	i = m.Env.PyObject_Vectorcall(m, J, cX, cY, u)
	a = m.M
	if t == 0 {
		goto G
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	if i != 0 {
		goto bq
	}
	c6 = 0
	c7 = c6
	c8 = c6
bo:
	bk = c7
	bl = 0
	bm = cQ
	bn = d
	bo = c8
	bp = e
af:
	ax = 0
	ay = bk
	az = bl
	aA = bm
	aB = bn
	aC = bo
	aD = bp
	goto g
bm:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cT + 1
br:
	cU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cU + 1
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	cX = b + 32
	t = ba
	J = a9
	cY = 1
	goto bn
ah:
	ab = 0
	ac = i
	ad = 1141
	ae = d
	af = e
	goto c
ai:
	eo = 0
	ax = eo
	ay = eo
	az = i
	aA = 1142
	aB = d
	aC = s
	aD = e
	goto g
bq:
	f7 = m.G5
	if as == f7 {
		goto bt
	}
	c9 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[539])))
	bb = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[543])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bb, f9)
	a = m.M
	if W == 0 {
		goto bu
	}
	da = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < da {
		n = W
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = da + 1
	n = W
aj:
	gd = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[546])))
	ge = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if de == 0 {
		goto bv
	}
	gf = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	o = gf
bw:
	df = 1141
	if o != 0 {
		goto bx
	}
	at = 0
	x = at
	y = n
	z = at
	A = i
	B = at
	C = df
	D = d
	E = at
	F = e
	goto h
H:
	dw = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[539])))
	be = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[547])))
	gk = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gj, be, gk)
	a = m.M
	if Y == 0 {
		goto by
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dx {
		p = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dx + 1
	p = Y
ak:
	gp = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[548])))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if dB == 0 {
		goto bz
	}
	gr = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, p, dA)
	a = m.M
	q = gr
bA:
	dC = 1142
	if q == 0 {
		bk = p
		bl = i
		bm = dC
		bn = d
		bo = s
		bp = e
		goto af
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto al
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	gt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gu = m.G12
	if gt == gu {
		goto bB
	}
	dJ = b + 36
	L = q
	dK = -2147483648
	v = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	gv = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[549])))
	if w == 0 {
		dT = L
		dU = v
		goto bD
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dL + 1
bE:
	au = m.Env.PyObject_Vectorcall(m, L, dJ, dK, w)
	a = m.M
	if v == 0 {
		goto I
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto am
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	if au != 0 {
		goto bF
	}
	dS = 0
	dT = dS
	dU = dS
bD:
	dV = 0
	x = dV
	y = dT
	z = dV
	A = i
	B = dU
	C = dC
	D = d
	E = s
	F = e
	goto h
bt:
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		s = dt
		goto H
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	s = dv
	goto H
bu:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bG
	}
	ga = m.G22
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, db, gb)
	a = m.M
	if gc == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dc = Fn9629(m, bb)
	a = m.M
	if dc == 0 {
		goto ah
	}
	n = dc
	goto aj
bv:
	gg = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	o = gg
	goto bw
bx:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dh
	if dh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	gh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gi = m.G12
	if gh == gi {
		goto bH
	}
	dm = b + 36
	K = 0
	X = o
	dn = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	do = Fn9612(m, X, dm, dn)
	a = m.M
	if K == 0 {
		goto J
	}
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	if do != 0 {
		s = do
		goto H
	}
	ab = 0
	ac = i
	ad = df
	ae = d
	af = e
	goto c
bH:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < di {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = di + 1
bJ:
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dj {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dj + 1
bK:
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	dm = b + 32
	K = bd
	X = bc
	dn = 2
	goto bI
by:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bL
	}
	gl = m.G22
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, dy, gm)
	a = m.M
	if gn == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dz = Fn9629(m, be)
	a = m.M
	if dz == 0 {
		goto ai
	}
	p = dz
	goto ak
bz:
	gs = m.Env.PyObject_GetAttr(m, p, dA)
	a = m.M
	q = gs
	goto bA
bB:
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dF + 1
bM:
	dG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dG {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dG + 1
bN:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	dJ = b + 32
	L = bf
	dK = 1
	v = bg
	goto bC
bF:
	gw = m.G5
	if aq == gw {
		goto bO
	}
	dW = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[539])))
	bh = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[550])))
	gy = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gx, bh, gy)
	a = m.M
	if Z == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		r = Z
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dX + 1
	r = Z
as:
	gC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gD = m.G12
	if gC == gD {
		goto bQ
	}
	d4 = b + 36
	aa = r
	N = 0
	d5 = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	d6 = Fn9612(m, aa, d4, d5)
	a = m.M
	if N == 0 {
		goto K
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		goto K
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto at
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	if d6 == 0 {
		goto L
	}
	av = d6
au:
	ee = 1137
	f = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if f != 0 {
		goto bS
	}
	ef = 0
	x = au
	y = av
	z = ef
	A = i
	B = ef
	C = ee
	D = d
	E = s
	F = e
	goto h
L:
	ax = au
	ay = 0
	az = i
	aA = 1143
	aB = d
	aC = s
	aD = e
	goto g
bO:
	eb = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		av = eb
		goto au
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec + 1
	av = ed
	goto au
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bT
	}
	gz = m.G22
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, dY, gA)
	a = m.M
	if gB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dZ = Fn9629(m, bh)
	a = m.M
	if dZ == 0 {
		goto L
	}
	r = dZ
	goto as
bQ:
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = d0 + 1
bU:
	d1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d1 + 1
bV:
	d2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	d4 = b + 32
	aa = bi
	N = bj
	d5 = 2
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+52))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+56))
	if ei == 0 {
		goto aw
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ej == 0 {
		goto aw
	}
	gE = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, g, f)
	a = m.M
	O = gE
ax:
	if O != 0 {
		goto bW
	}
	aw = 0
	bk = f
	bl = aw
	bm = ee
	bn = aw
	bo = aw
	bp = aw
	goto af
aw:
	if eh == 0 {
		goto bX
	}
	gF = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if gF != 0 {
		gG = Fn9634(m, g, f)
		a = m.M
		O = gG
		goto ax
	}
bX:
	gH = Fn9635(m, g, f)
	a = m.M
	O = gH
	goto ax
bW:
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ek {
		goto ay
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = el
	if el != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		G = O
		goto p
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		G = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	G = O
	goto p
}
func Fn11669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, ds, c, y, V, dt, W, ap, X, du, dv, aq, dw, ar, dx, as int32
	var L, at, dy, au, dz, av, Y, aw, N, ax, Z, ay, dA, az, dB, aA int32
	var aa, aB, dC, aC, dD, aD, z, aE, dE, aF, dF, aG, h, dG, A, B int32
	var i, ab, ac, dH, dI, dJ, dK, O, dL, dM, dN, dO, aH, b, dP, aI int32
	var dQ, dR, aJ, aK, dS, dT, dU, j, aL, dV, aM, dW, aN, dX, dY, aO int32
	var aP, aQ, dZ, aR, aS, aT, ad, p, d0, aU, d1, aV, d2, d3, aW, aX int32
	var aY, d4, aZ, d5, a0, d6, d7, a1, a2, d8, ae, d9, F, a3, a4, ea int32
	var eb, ec, a5, P, ed, ee, ef, k, eg, eh, af, ag, a6, a7, a8, a9 int32
	var C, ba, G, bb, bc, v, bd, be, bf, bg, ei, bh, ej, bi, ek, el int32
	var bj, bk, bl, em, bm, en, bn, eo, ep, bo, eq, er, es, et, bp, bq int32
	var br, l, H, e, eu, bs, ev, bt, ew, ex, bu, bv, bw, ey, bx, ez int32
	var by, eA, eB, bz, eC, bA, eD, bB, eE, eF, bC, eG, bD, eH, bE, eI int32
	var eJ, bF, eK, bG, eL, bH, eM, eN, bI, eO, bJ, eP, bK, eQ, eR, bL int32
	var eS, eT, eU, eV, bM, bN, bO, bP, eW, eX, q, eY, eZ, ah, ai, bQ int32
	var bR, bS, bT, I, aj, bU, bV, n, bW, bX, J, f, e0, bY, e1, bZ int32
	var e2, e3, b0, b1, b2, e4, b3, e5, b4, e6, e7, o, e8, b5, e9, b6 int32
	var fa, fb, r, b7, b8, fc, b9, fd, ca, fe, ff, cb, cc, cd, fg, ce int32
	var fh, cf, fi, fj, s, fk, cg, fl, ch, fm, fn, ci, cj, ck, fo, cl int32
	var fp, cm, fq, fr, fs, ft, cn, fu, co, fv, cp, fw, fx, fy, fz, cq int32
	var fA, cr, fB, cs, fC, fD, fE, fF, ct, fG, cu, fH, cv, fI, fJ, fK int32
	var fL, cw, fM, cx, fN, cy, fO, fP, fQ, fR, cz, w, fS, cA, fT, cB int32
	var fU, fV, cC, cD, cE, fW, cF, fX, cG, fY, fZ, f0, f1, cH, f2, cI int32
	var f3, cJ, f4, f5, f6, f7, cK, f8, cL, f9, cM, ga, gb, gc, gd, cN int32
	var ge, gf, x, gg, cO, gh, cP, gi, gj, cQ, cR, cS, gk, cT, gl, cU int32
	var gm, gn, g, cV, cW, gp, gq, Q, cX, ak, cY, cZ, c0, c1, c2, c3 int32
	var c4, gr, gs, R, c5, c6, c7, c8, c9, da, db, D, E, dc, dd, t int32
	var u, de, df, dg, dh, d, di, al, am, S, dj, dk, dl, T, dm, gt int32
	var gu, gv, gw, gx, an, U, dn, do, dp, dq, dr int32
	var K, gy, gz, gA, gB, gC, gD int64
	_, _, _, _ = dK, dN, ef, gx
	ao = 0
	ds = m.G0
	c = ds - 192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ao
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = K
	y = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gD
	if l3 == ao {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto c
	}
	if V == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto o
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O + 93776
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O + 124857
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, O+124398, c+16)
	a = m.M
c:
	an = 0
O:
	U = *(*int32)(unsafe.Add(a, uint32(c+144+an)))
	if U == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	dp = an + 4
	if dp != 44 {
		an = dp
		goto O
	}
	dq = m.G1
	Fn11507(m, dq+93382, 393, dq+2541)
	a = m.M
	dr = 0
P:
	m.G0 = c + 192
	return dr
f:
	dm = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(T)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dm + 93776
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gu
	gv = m.G15
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, dm+109593, c+80)
	a = m.M
	goto c
h:
	am = 0
Q:
	S = *(*int32)(unsafe.Add(a, uint32(c+144+am)))
	if S == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	dl = am + 4
	if dl != 44 {
		am = dl
		goto Q
	}
	dr = al
	goto P
a:
	di = m.G1
	Fn11507(m, di+93382, d, di+2541)
	a = m.M
	al = aK
	goto h
p:
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	d = dg
	goto a
b:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		d = t
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = df
	if df != 0 {
		d = t
		goto a
	}
	dg = t
	dh = u
	goto p
j:
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G12
	if eg == eh {
		goto R
	}
	C = 0
	ba = c + 100
	G = k
	bb = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = C
	bc = 0
	v = Fn11494(m, G, ba, bb, bc)
	a = m.M
	if C == bc {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if v != 0 {
		goto T
	}
	d = 411
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P + 93776
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P + 124857
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, P+124398, c+48)
	a = m.M
	goto c
V:
	dO = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[557])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if aI == 0 {
		goto W
	}
	dQ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, b, aH, A)
	a = m.M
	aJ = dQ
X:
	aK = 0
	if aK <= aJ {
		goto Y
	}
	d = 407
	goto a
n:
	if l2 != 1 {
		goto N
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 93776
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dH
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, ac+109593, c)
	a = m.M
	goto c
o:
	X = 0
	du = m.G1
	dv = Fn11625(m, l3, l1+l2<<2, c+96, X, c+144, l2, V, du+93776, X)
	a = m.M
	if dv < X {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if aq != 0 {
		L = aq
		goto Z
	}
	dw = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ar {
		goto aa
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = as
	L = as
Z:
	at = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if at != 0 {
		Y = at
		goto ab
	}
	dy = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < au {
		goto ac
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = au + 1
ac:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = av
	Y = av
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aw != 0 {
		Z = aw
		goto ad
	}
	N = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = N
	Z = N
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ay != 0 {
		aa = ay
		goto af
	}
	dA = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < az {
		goto ag
	}
	dB = m.G17
	*(*int32)(unsafe.Add(a, uint32(dB))) = az + 1
ag:
	aA = m.G17
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aA
	aa = aA
af:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if aB != 0 {
		z = aB
		goto ah
	}
	dC = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aC {
		goto ai
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = aC + 1
ai:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aD
	z = aD
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if aE != 0 {
		h = aE
		goto aj
	}
	dE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < aF {
		goto ak
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = aF + 1
ak:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aG
	h = aG
aj:
	if l2 != 0 {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if dG == 0 {
		goto U
	}
al:
	A = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if A != 0 {
		goto am
	}
	T = c + 96 | 4
	goto f
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = W
	goto o
am:
	B = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if B == 0 {
		T = c + 96 | 8
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if i == 0 {
		T = c + 96 | 12
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if ab != 0 {
		goto V
	}
	T = c + 112
	goto f
W:
	dR = m.Env.PyObject_SetAttr(m, b, aH, A)
	a = m.M
	aJ = dR
	goto X
Y:
	dS = m.G5
	dT = m.G18
	dU = m.G17
	if z == dS {
		goto ao
	}
	j = dT
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
aq:
	dV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[558])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dW)+76))
	if aN == 0 {
		goto ar
	}
	dX = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, b, aM, j)
	a = m.M
	aO = dX
as:
	if 0 <= aO {
		goto at
	}
	t = 408
	u = j
	goto b
ao:
	j = dU
	goto ap
ar:
	dY = m.Env.PyObject_SetAttr(m, b, aM, j)
	a = m.M
	aO = dY
	goto as
at:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	dZ = m.G5
	if z == dZ {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR < 1073741824 {
		aT = aR
		ad = z
		goto s
	}
	p = z
t:
	d0 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[559])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if aV == 0 {
		goto av
	}
	d2 = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, b, aU, p)
	a = m.M
	aW = d2
aw:
	if 0 <= aW {
		goto ax
	}
	t = 409
	u = p
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aT + 1
	p = ad
	goto t
au:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		p = A
		goto t
	}
	aT = aS
	ad = A
	goto s
av:
	d3 = m.Env.PyObject_SetAttr(m, b, aU, p)
	a = m.M
	aW = d3
	goto aw
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	d4 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[560])))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if a0 == 0 {
		goto ay
	}
	d6 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, b, aZ, B)
	a = m.M
	a1 = d6
az:
	if 0 <= a1 {
		goto aA
	}
	d = 410
	goto a
ay:
	d7 = m.Env.PyObject_SetAttr(m, b, aZ, B)
	a = m.M
	a1 = d7
	goto az
aA:
	a2 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[561])))
	ae = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[562])))
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, d8, ae, d9)
	a = m.M
	if F == 0 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		k = F
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	k = F
	goto j
aB:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto v
	}
	ea = m.G22
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, a4, eb)
	a = m.M
	if ec != 0 {
		goto aC
	}
	d = 411
	goto a
v:
	a5 = Fn11510(m, ae)
	a = m.M
	if a5 != 0 {
		k = a5
		goto j
	}
	d = 411
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
R:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + 1
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	C = ag
	ba = c + 96
	G = af
	bb = 2
	goto S
T:
	ei = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[563])))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bi == 0 {
		goto aF
	}
	ek = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, b, bh, v)
	a = m.M
	bj = ek
aG:
	if 0 <= bj {
		goto aH
	}
	t = 411
	u = v
	goto b
aF:
	el = m.Env.PyObject_SetAttr(m, b, bh, v)
	a = m.M
	bj = el
	goto aG
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	em = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[564])))
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(en)+76))
	if bn == 0 {
		goto aI
	}
	eo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, b, bm, B)
	a = m.M
	bo = eo
aJ:
	if 0 <= bo {
		goto aK
	}
	d = 412
	goto a
aI:
	ep = m.Env.PyObject_SetAttr(m, b, bm, B)
	a = m.M
	bo = ep
	goto aJ
aK:
	eq = m.G18
	if i == eq {
		goto y
	}
	er = m.G17
	if i == er {
		goto y
	}
	es = m.G5
	if i != es {
		goto aL
	}
y:
	et = m.G18
	bq = base.B2i32(i == et)
aM:
	if bq == 0 {
		goto aN
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
	e = i
d:
	eu = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[565])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if bt == 0 {
		goto aO
	}
	ew = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, b, bs, e)
	a = m.M
	bu = ew
aP:
	if 0 <= bu {
		goto aQ
	}
	t = 413
	u = e
	goto b
aL:
	bp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto aM
	}
	d = 413
	goto a
aN:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		d = 413
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	if H == 1073741823 {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		e = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = l
	goto d
aO:
	ex = m.Env.PyObject_SetAttr(m, b, bs, e)
	a = m.M
	bu = ex
	goto aP
aQ:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ey = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[566])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if by == 0 {
		goto aR
	}
	eA = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, b, bx, L)
	a = m.M
	bz = eA
aS:
	if 0 <= bz {
		goto aT
	}
	d = 414
	goto a
aR:
	eB = m.Env.PyObject_SetAttr(m, b, bx, L)
	a = m.M
	bz = eB
	goto aS
aT:
	eC = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[567])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if bB == 0 {
		goto aU
	}
	eE = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, b, bA, Y)
	a = m.M
	bC = eE
aV:
	if 0 <= bC {
		goto aW
	}
	d = 415
	goto a
aU:
	eF = m.Env.PyObject_SetAttr(m, b, bA, Y)
	a = m.M
	bC = eF
	goto aV
aW:
	eG = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[568])))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if bE == 0 {
		goto aX
	}
	eI = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, b, bD, Z)
	a = m.M
	bF = eI
aY:
	if 0 <= bF {
		goto aZ
	}
	d = 416
	goto a
aX:
	eJ = m.Env.PyObject_SetAttr(m, b, bD, Z)
	a = m.M
	bF = eJ
	goto aY
aZ:
	eK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[569])))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if bH == 0 {
		goto a0
	}
	eM = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, b, bG, aa)
	a = m.M
	bI = eM
a1:
	if 0 <= bI {
		goto a2
	}
	d = 417
	goto a
a0:
	eN = m.Env.PyObject_SetAttr(m, b, bG, aa)
	a = m.M
	bI = eN
	goto a1
a2:
	eO = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[570])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if bK == 0 {
		goto a3
	}
	eQ = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, b, bJ, ab)
	a = m.M
	bL = eQ
a4:
	if 0 <= bL {
		goto a5
	}
	d = 418
	goto a
a3:
	eR = m.Env.PyObject_SetAttr(m, b, bJ, ab)
	a = m.M
	bL = eR
	goto a4
a5:
	eS = m.G18
	if h == eS {
		goto A
	}
	eT = m.G17
	if h == eT {
		goto A
	}
	eU = m.G5
	if h != eU {
		goto a6
	}
A:
	eV = m.G18
	bN = base.B2i32(h == eV)
a7:
	if bN == 0 {
		goto a8
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		f = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bO + 1
	f = h
e:
	e0 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[571])))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if bZ == 0 {
		goto a9
	}
	e2 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, b, bY, f)
	a = m.M
	b0 = e2
ba:
	if 0 <= b0 {
		goto bb
	}
	t = 419
	u = f
	goto b
a6:
	bM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto a7
	}
	d = 419
	goto a
a8:
	bP = 419
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[572])))
	q = Fn11493(m, eX)
	a = m.M
	if q == 0 {
		d = bP
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eZ = m.G12
	if eY == eZ {
		goto bc
	}
	I = q
	aj = 0
	bU = c + 100
	bV = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aj
	n = Fn11494(m, I, bU, bV, 0)
	a = m.M
	Fn11476(m, aj)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if n == 0 {
		d = bP
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		f = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	if J == 1073741823 {
		f = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		f = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = n
	goto e
bc:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ + 1
be:
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bR {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bR + 1
bf:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	I = ah
	aj = ai
	bU = c + 96
	bV = 2
	goto bd
a9:
	e3 = m.Env.PyObject_SetAttr(m, b, bY, f)
	a = m.M
	b0 = e3
	goto ba
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto D
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	e4 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[571])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if b4 == 0 {
		goto bg
	}
	e6 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, b, b3)
	a = m.M
	o = e6
bh:
	if o != 0 {
		goto bi
	}
	d = 420
	goto a
bg:
	e7 = m.Env.PyObject_GetAttr(m, b, b3)
	a = m.M
	o = e7
	goto bh
bi:
	e8 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[573])))
	e9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b6 == 0 {
		goto bj
	}
	fa = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, o, b5)
	a = m.M
	r = fa
bk:
	if r != 0 {
		goto bl
	}
	t = 420
	u = o
	goto b
bj:
	fb = m.Env.PyObject_GetAttr(m, o, b5)
	a = m.M
	r = fb
	goto bk
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	fc = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[574])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if ca == 0 {
		goto bm
	}
	fe = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b, b9, r)
	a = m.M
	cb = fe
bn:
	if 0 <= cb {
		goto bo
	}
	D = 420
	E = r
l:
	dc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dc {
		d = D
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dd
	if dd != 0 {
		d = D
		goto a
	}
	dg = D
	dh = E
	goto p
bm:
	ff = m.Env.PyObject_SetAttr(m, b, b9, r)
	a = m.M
	cb = ff
	goto bn
bo:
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
	fg = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[574])))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cf == 0 {
		goto bp
	}
	fi = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, b, ce)
	a = m.M
	s = fi
bq:
	if s != 0 {
		goto br
	}
	d = 421
	goto a
bp:
	fj = m.Env.PyObject_GetAttr(m, b, ce)
	a = m.M
	s = fj
	goto bq
br:
	fk = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[575])))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fl)+76))
	if ch == 0 {
		goto bs
	}
	fm = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, s)
	a = m.M
	ci = fm
bt:
	if 0 <= ci {
		goto bu
	}
	D = 421
	E = s
	goto l
bs:
	fn = m.Env.PyObject_SetAttr(m, b, cg, s)
	a = m.M
	ci = fn
	goto bt
bu:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	fo = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[576])))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fp)+76))
	if cm == 0 {
		goto bv
	}
	fq = m.G17
	fr = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, b, cl, fq)
	a = m.M
	cn = fr
bw:
	if 0 <= cn {
		goto bx
	}
	d = 423
	goto a
bv:
	fs = m.G17
	ft = m.Env.PyObject_SetAttr(m, b, cl, fs)
	a = m.M
	cn = ft
	goto bw
bx:
	fu = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[577])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if cp == 0 {
		goto by
	}
	fw = m.G17
	fx = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, b, co, fw)
	a = m.M
	cq = fx
bz:
	if 0 <= cq {
		goto bA
	}
	d = 424
	goto a
by:
	fy = m.G17
	fz = m.Env.PyObject_SetAttr(m, b, co, fy)
	a = m.M
	cq = fz
	goto bz
bA:
	fA = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[578])))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fB)+76))
	if cs == 0 {
		goto bB
	}
	fC = m.G5
	fD = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, b, cr, fC)
	a = m.M
	ct = fD
bC:
	if 0 <= ct {
		goto bD
	}
	d = 425
	goto a
bB:
	fE = m.G5
	fF = m.Env.PyObject_SetAttr(m, b, cr, fE)
	a = m.M
	ct = fF
	goto bC
bD:
	fG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[579])))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if cv == 0 {
		goto bE
	}
	fI = m.G5
	fJ = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, b, cu, fI)
	a = m.M
	cw = fJ
bF:
	if 0 <= cw {
		goto bG
	}
	d = 426
	goto a
bE:
	fK = m.G5
	fL = m.Env.PyObject_SetAttr(m, b, cu, fK)
	a = m.M
	cw = fL
	goto bF
bG:
	fM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[580])))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cy == 0 {
		goto bH
	}
	fO = m.G5
	fP = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, fO)
	a = m.M
	cz = fP
bI:
	if 0 <= cz {
		goto bJ
	}
	d = 427
	goto a
bH:
	fQ = m.G5
	fR = m.Env.PyObject_SetAttr(m, b, cx, fQ)
	a = m.M
	cz = fR
	goto bI
bJ:
	w = m.Env.PyList_New(m, int32(0))
	a = m.M
	if w == 0 {
		d = 428
		goto a
	}
	fS = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[581])))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fT)+76))
	if cB == 0 {
		goto bK
	}
	fU = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, b, cA, w)
	a = m.M
	cC = fU
bL:
	if 0 <= cC {
		goto bM
	}
	D = 428
	E = w
	goto l
bK:
	fV = m.Env.PyObject_SetAttr(m, b, cA, w)
	a = m.M
	cC = fV
	goto bL
bM:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	fW = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[582])))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if cG == 0 {
		goto bN
	}
	fY = m.G5
	fZ = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, b, cF, fY)
	a = m.M
	cH = fZ
bO:
	if 0 <= cH {
		goto bP
	}
	d = 429
	goto a
bN:
	f0 = m.G5
	f1 = m.Env.PyObject_SetAttr(m, b, cF, f0)
	a = m.M
	cH = f1
	goto bO
bP:
	f2 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[583])))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f3)+76))
	if cJ == 0 {
		goto bQ
	}
	f4 = m.G5
	f5 = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, b, cI, f4)
	a = m.M
	cK = f5
bR:
	if 0 <= cK {
		goto bS
	}
	d = 430
	goto a
bQ:
	f6 = m.G5
	f7 = m.Env.PyObject_SetAttr(m, b, cI, f6)
	a = m.M
	cK = f7
	goto bR
bS:
	f8 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[584])))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if cM == 0 {
		goto bT
	}
	ga = m.G17
	gb = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, b, cL, ga)
	a = m.M
	cN = gb
bU:
	if 0 <= cN {
		goto bV
	}
	d = 431
	goto a
bT:
	gc = m.G17
	gd = m.Env.PyObject_SetAttr(m, b, cL, gc)
	a = m.M
	cN = gd
	goto bU
bV:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[585])))
	x = Fn11493(m, gf)
	a = m.M
	if x == 0 {
		d = 432
		goto a
	}
	gg = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[586])))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gh)+76))
	if cP == 0 {
		goto bW
	}
	gi = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, b, cO, x)
	a = m.M
	cQ = gi
bX:
	if 0 <= cQ {
		goto bY
	}
	D = 432
	E = x
	goto l
bW:
	gj = m.Env.PyObject_SetAttr(m, b, cO, x)
	a = m.M
	cQ = gj
	goto bX
bY:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto I
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	gk = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[570])))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if cU == 0 {
		goto bZ
	}
	gm = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	g = gm
b0:
	cV = 433
	if g == 0 {
		d = cV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cW + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	Q = m.Env.PyObject_VectorcallMethod(m, gq, c+96, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto m
	}
	ak = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		cZ = ak
		goto b2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY
b2:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if Q == 0 {
		d = cV
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto J
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c3 + 1
b3:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c4
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b
	R = m.Env.PyObject_VectorcallMethod(m, gs, c+96, int32(-2147483647), c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c5 {
		goto K
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c6
	if c6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	if R != 0 {
		goto b4
	}
	d = 434
	goto a
bZ:
	gn = m.Env.PyObject_GetAttr(m, b, cT)
	a = m.M
	g = gn
	goto b0
b4:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto L
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		al = c9
		goto h
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	al = db
	goto h
}
func Fn11700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, gg, b, gh, bF, bG, cC, bH, gi, gj, O, a7, gk, gl, gm, a8 int32
	var cD, c, gn, gp, gq, cE, gr, cF, gs, a9, gt, gu, gv, cG, cH, gw int32
	var as, cI, cJ, cK, gx, ba, gy, gz, gA, cL, gB, cM, gC, gD, y, gE int32
	var cN, gF, cO, gG, gH, P, bI, cP, cQ, cR, gI, bJ, gJ, aC, cS, cT int32
	var gK, gL, gM, cU, at, cV, cW, cX, cY, cZ, c0, c1, gN, gO, gP, c2 int32
	var gQ, c3, gR, gS, au, c4, c5, c6, gT, bb, gU, gV, f, bK, g, gW int32
	var c7, gX, c8, gY, gZ, q, c9, g0, g1, da, db, dc, dd, de, bc, df int32
	var dg, dh, di, dj, aD, g2, dk, bd, g3, bL, be, bf, bg, dl, h, bh int32
	var aE, dm, aF, k, j, l, z, d, e, g4, g5, dn, g6, bM, do, bN int32
	var dp, dq, bO, bP, dr, ds, g7, g8, g9, dt, du, ha, dv, hb, dw, hc int32
	var hd, dx, dy, he, bQ, hf, aG, dz, dA, hg, hh, hi, dB, t, hj, dC int32
	var hk, dD, hl, hm, av, hn, ho, aH, aI, dE, dF, bR, bS, dG, dH, L int32
	var Q, bi, bj, dI, R, dJ, dK, dL, dM, dN, dO, hp, dP, hq, dQ, hr int32
	var hs, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, o, bk, d2, d3 int32
	var ht, d4, hu, d5, hv, hw, p, bl, d6, d7, d8, hx, d9, hy, ea, hz int32
	var hA, S, eb, hB, bT, hC, aJ, ec, ed, hD, hE, hF, ee, aw, ef, eg int32
	var eh, ei, hG, ej, hH, ek, hI, el, hJ, hK, em, hL, bU, hM, aK, en int32
	var eo, hN, hO, hP, ep, u, hQ, eq, hR, er, hS, hT, ax, T, hU, hV int32
	var bV, bW, es, et, eu, ev, ew, ay, aL, ex, ey, i, ez, eA, eB, eC int32
	var eD, eE, bm, eF, hW, hX, eG, eH, bn, eI, hY, eJ, bX, eK, eL, aM int32
	var hZ, h0, h1, h2, bY, eM, eN, h3, h4, h5, bo, eO, bZ, eP, eQ, b0 int32
	var eR, aN, aO, eS, eT, r, eU, eV, eW, h6, b1, N, aP, h7, h8, eX int32
	var eY, eZ, e0, e1, n, v, e2, e3, e4, e5, h9, e6, ia, ib, e7, e8 int32
	var e9, fa, bp, fb, fc, ic, fd, fe, ff, fg, s, b2, bq, A, U, id int32
	var ie, fh, ig, b3, fi, b4, fj, b5, fk, b6, fl, fm, ih, ii, ij, fn int32
	var fo, br, fp, fq, fr, fs, ik, ft, fu, fv, fw, fx, fy, b7, il, fz int32
	var fA, im, in, io, az, aA, aB, aQ, aR, aS, aT, aU, aV, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, fB, bs, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, w, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var fP, fQ, ah, aW, aX, ai, aY, aZ, a0, a1, a2, a3, a4, fR, fS, fT int32
	var fU, bt, bu, bv, bw, bx, by, bz, bA, bB, fV, fW, bC, cv, cw, fX int32
	var cx, cy, cz, cA, bD, B, C, D, E, F, G, H, I, J, fY, aj int32
	var ak, al, am, an, ao, ap, aq, ar, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, K, x, bE, gd, ge, gf, a5, a6 int32
	var ip int64
	_, _, _, _, _ = gm, gv, h2, h5, io
	cB = 0
	gg = m.G0
	b = gg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gh = m.G1
	ip = *(*int64)(unsafe.Add(a, uint32(gh)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ip
	if l3 == cB {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto b
	}
	if bF == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 26543
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9 + 124857
	gt = m.G15
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, a9+124398, b+48)
	a = m.M
b:
	gf = m.G1
	Fn11507(m, gf+26513, 758, gf+2541)
	a = m.M
	a5 = 0
	a6 = b
f:
	m.G0 = a6 + 128
	return a5
c:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+108))
	if bE == 0 {
		a5 = K
		a6 = x
		goto f
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gd {
		a5 = K
		a6 = x
		goto f
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ge
	if ge != 0 {
		a5 = K
		a6 = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a5 = K
	a6 = x
	goto f
g:
	if ao == 0 {
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fZ {
		goto n
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = f0
	if f0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	if ap == 0 {
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto o
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	if an == 0 {
		goto p
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f3 {
		goto p
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f4
	if f4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if aq == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	if ar == 0 {
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto s
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if am == 0 {
		K = aj
		x = al
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gb {
		K = aj
		x = al
		goto c
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gc
	if gc != 0 {
		K = aj
		x = al
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	K = aj
	x = al
	goto c
a:
	fY = m.G1
	Fn11507(m, fY+26513, F, fY+2541)
	a = m.M
	aj = 0
	ak = B
	al = C
	am = D
	an = E
	ao = G
	ap = H
	aq = I
	ar = J
	goto g
t:
	bD = 0
	B = bD
	C = b
	D = bD
	E = cx
	F = cy
	G = cz
	H = cA
	I = bD
	J = bD
	goto a
u:
	fX = 0
	cx = fX
	cy = cv
	cz = cw
	cA = fX
	goto t
h:
	cv = bC
	cw = 0
	goto u
M:
	gA = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[563])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cM == 0 {
		goto aD
	}
	gC = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	y = gC
aE:
	if y != 0 {
		goto aF
	}
	bC = 765
	goto h
N:
	cI = 763
	if as == 0 {
		bC = cI
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto O
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	gx = m.G5
	if as != gx {
		goto M
	}
	ba = 0
	gy = m.G57
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	Fn11542(m, gz, ba, ba, ba)
	a = m.M
	cv = cI
	cw = ba
	goto u
aG:
	gw = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	as = gw
	goto N
aH:
	if O == 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
v:
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[590])))
	if gp == 0 {
		goto M
	}
	gq = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[574])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cF == 0 {
		goto aG
	}
	gs = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	as = gs
	goto N
K:
	if l2 != 1 {
		goto aC
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cD {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cD + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	c = a8
	goto v
L:
	bH = 0
	gi = m.G1
	gj = Fn11625(m, l3, l1+l2<<2, b+112, bH, b+108, l2, bF, gi+26543, bH)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gj < bH {
		goto aH
	}
	if l2 != 0 {
		c = O
		goto v
	}
	if O != 0 {
		c = O
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 26543
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 124857
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, a7+124398, b+80)
	a = m.M
	goto b
aB:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cC + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	goto L
aD:
	gD = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	y = gD
	goto aE
aF:
	gE = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[591])))
	gF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cO == 0 {
		goto aK
	}
	gG = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, y, cN)
	a = m.M
	P = gG
aL:
	if P != 0 {
		goto aM
	}
	bI = 0
	df = y
	dg = 765
	dh = bI
	di = bI
	dj = bI
aN:
	aD = 0
	b9 = df
	ca = aD
	cb = dg
	cc = dh
	cd = aD
	ce = di
	cf = dj
	cg = aD
	ch = aD
	ci = aD
P:
	fB = 0
	bs = b9
	fC = ca
	fD = cb
	fE = cc
	fF = cd
	fG = ce
	fH = cf
	fI = cg
	fJ = ch
	fK = ci
	fL = fB
	fM = fB
aO:
	fN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fN {
		goto Q
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fO
	if fO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Q:
	cj = 0
	ck = fI
	cl = fC
	cm = fM
	cn = fH
	co = fD
	cp = fE
	cq = fF
	cr = fG
	cs = fJ
	ct = fK
	cu = fL
aP:
	if cq == 0 {
		ah = cj
		aW = ck
		aX = cl
		ai = cm
		aY = cn
		aZ = co
		a0 = cp
		a1 = cr
		a2 = cs
		a3 = ct
		a4 = cu
		goto w
	}
	V = cj
	W = ck
	X = cl
	Y = cm
	Z = cn
	aa = co
	ab = cp
	ac = cq
	ad = cr
	ae = cs
	af = ct
	ag = cu
i:
	fP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fP {
		ah = V
		aW = W
		aX = X
		ai = Y
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto w
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fQ
	if fQ != 0 {
		ah = V
		aW = W
		aX = X
		ai = Y
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ah = V
	aW = W
	aX = X
	ai = Y
	aY = Z
	aZ = aa
	a0 = ab
	a1 = ad
	a2 = ae
	a3 = af
	a4 = ag
w:
	if ah == 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fR {
		goto x
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fS
	if fS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fT {
		goto y
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fU
	if fU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if a4 == 0 {
		B = aW
		C = b
		D = aX
		E = aY
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		goto a
	}
	bt = aW
	bu = aX
	bv = aY
	bw = aZ
	bx = a0
	by = a1
	bz = a2
	bA = a3
	bB = a4
aQ:
	fV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fV {
		B = bt
		C = b
		D = bu
		E = bv
		F = bw
		G = bx
		H = by
		I = bz
		J = bA
		goto a
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fW
	if fW != 0 {
		B = bt
		C = b
		D = bu
		E = bv
		F = bw
		G = bx
		H = by
		I = bz
		J = bA
		goto a
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	B = bt
	C = b
	D = bu
	E = bv
	F = bw
	G = bx
	H = by
	I = bz
	J = bA
	goto a
aK:
	gH = m.Env.PyObject_GetAttr(m, y, cN)
	a = m.M
	P = gH
	goto aL
R:
	w = 0
	V = w
	W = w
	X = w
	Y = w
	Z = w
	aa = 765
	ab = w
	ac = P
	ad = w
	ae = w
	af = w
	ag = w
	goto i
j:
	dm = b + 116
	aF = 0
	k = aF
	j = aF
	l = aF
	z = bh
	d = aF
	e = aF
z:
	if aE != 0 {
		goto aR
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g5 = m.G14
	dn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g4 != g5 {
		goto aS
	}
	if dn <= z {
		goto k
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g6+z<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bM)))
	if do < 1073741824 {
		dq = do
		bO = bM
		goto S
	}
	bP = bM
T:
	o = bP
	bk = z + 1
aT:
	if l == 0 {
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto A
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	ht = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[563])))
	hu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if d5 == 0 {
		goto aU
	}
	hv = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, o, d4)
	a = m.M
	p = hv
aV:
	bl = 0
	if p != 0 {
		goto aW
	}
	d6 = 0
	V = d6
	W = k
	X = j
	Y = d6
	Z = o
	aa = 773
	ab = f
	ac = h
	ad = g
	ae = d
	af = e
	ag = bl
	goto i
U:
	if 1073741823 < bL {
		h = be
		bh = bf
		aE = bg
		goto j
	}
	dl = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	if dl != 0 {
		h = be
		bh = bf
		aE = bg
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = be
	bh = bf
	aE = bg
	goto j
aX:
	g2 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	if dk != 0 {
		goto aY
	}
	bd = 0
	b9 = q
	ca = bd
	cb = dd
	cc = f
	cd = bc
	ce = g
	cf = de
	cg = bd
	ch = bd
	ci = bd
	goto P
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	cR = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[561])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[592])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bJ, gJ)
	a = m.M
	if aC == 0 {
		goto aZ
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cS {
		at = aC
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cS + 1
	at = aC
W:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	if P != at {
		goto a0
	}
	cZ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < c0 {
		K = cZ
		x = b
		goto c
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0 + 1
	K = c1
	x = b
	goto c
aZ:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto a1
	}
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cT, gL)
	a = m.M
	if gM == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cU = Fn11510(m, bJ)
	a = m.M
	if cU == 0 {
		goto R
	}
	at = cU
	goto W
a0:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[590])))
	if gO == 0 {
		goto a2
	}
	gP = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[578])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c3 == 0 {
		goto a3
	}
	gR = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	au = gR
a4:
	c4 = 768
	if au == 0 {
		bC = c4
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c5 {
		goto Z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c6
	if c6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Z:
	gT = m.G5
	if au == gT {
		bb = 0
		gU = m.G57
		gV = *(*int32)(unsafe.Add(a, uint32(gU)))
		Fn11542(m, gV, bb, bb, bb)
		a = m.M
		cv = c4
		cw = bb
		goto u
	}
a2:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto a5
	}
	bC = 769
	goto h
a3:
	gS = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	au = gS
	goto a4
a5:
	bK = 0
	g = m.Env.PySet_New(m, bK)
	a = m.M
	if g == 0 {
		cx = bK
		cy = 770
		cz = f
		cA = 0
		goto t
	}
	gW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[578])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if c8 == 0 {
		goto a6
	}
	gY = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	q = gY
a7:
	if q != 0 {
		goto a8
	}
	cx = bK
	cy = 772
	cz = f
	cA = g
	goto t
a6:
	gZ = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	q = gZ
	goto a7
a8:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g0 = m.G14
	if c9 == g0 {
		goto a9
	}
	g1 = m.G13
	if c9 != g1 {
		goto ba
	}
a9:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if da <= 1073741823 {
		goto bb
	}
	h = q
	bh = 0
	aE = 0
	goto j
ba:
	dd = 772
	de = 0
	bc = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if bc != 0 {
		goto aX
	}
	df = q
	dg = dd
	dh = f
	di = g
	dj = de
	goto aN
bb:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	dc = 0
	bL = db
	be = q
	bf = dc
	bg = dc
	goto U
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(q)))
	bL = g3
	be = bc
	bf = -1
	bg = dk
	goto U
aa:
	b9 = S
	ca = j
	cb = 774
	cc = f
	cd = h
	ce = g
	cf = o
	cg = p
	ch = d
	ci = e
	goto P
B:
	aj = b8
	ak = p
	al = b
	am = j
	an = o
	ao = f
	ap = g
	aq = d
	ar = e
	goto g
e:
	V = aQ
	W = p
	X = j
	Y = aR
	Z = o
	aa = aS
	ab = f
	ac = h
	ad = g
	ae = aT
	af = aU
	ag = aV
	goto i
d:
	aQ = 0
	aR = az
	aS = aA
	aT = d
	aU = e
	aV = aB
	goto e
ab:
	az = 0
	aA = 778
	aB = bl
	goto d
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	b7 = 0
	il = Fn11646(m)
	a = m.M
	if il == b7 {
		goto bc
	}
	az = N
	aA = T
	aB = b7
	goto d
ae:
	cj = s
	ck = p
	cl = ft
	cm = fu
	cn = o
	co = fv
	cp = f
	cq = h
	cr = g
	cs = v
	ct = n
	cu = 0
	goto aP
bd:
	ft = br
	fu = fs
	fv = 781
	goto ae
be:
	dX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dX {
		goto af
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dY
	if dY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		aj = dZ
		ak = k
		al = b
		am = j
		an = l
		ao = f
		ap = g
		aq = d
		ar = e
		goto g
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	aj = d1
	ak = k
	al = b
	am = j
	an = l
	ao = f
	ap = g
	aq = d
	ar = e
	goto g
ag:
	dW = 0
	V = dW
	W = k
	X = j
	Y = dW
	Z = l
	aa = dT
	ab = f
	ac = dU
	ad = g
	ae = d
	af = e
	ag = dV
	goto i
k:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	ha = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[579])))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hb)+76))
	if dw == 0 {
		goto bf
	}
	hc = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, c, dv, f)
	a = m.M
	dx = hc
bg:
	if 0 <= dx {
		goto bh
	}
	B = k
	C = b
	D = j
	E = l
	F = 783
	G = f
	H = g
	I = d
	J = e
	goto a
aR:
	dr = m.T0[aE].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dr != 0 {
		o = dr
		bk = z
		goto aT
	}
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto k
	}
	g7 = m.G25
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = Fn11531(m, ds, g8)
	a = m.M
	if g9 != 0 {
		goto bi
	}
	dT = 772
	dU = h
	dV = 0
	goto ag
S:
	*(*int32)(unsafe.Add(a, uint32(bO))) = dq + 1
	bP = bO
	goto T
aS:
	if dn <= z {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	dp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dp {
		bP = bN
		goto T
	}
	dq = dp
	bO = bN
	goto S
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bf:
	hd = m.Env.PyObject_SetAttr(m, c, dv, f)
	a = m.M
	dx = hd
	goto bg
bh:
	dy = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[561])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[593])))
	hf = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, he, bQ, hf)
	a = m.M
	if aG == 0 {
		goto bj
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		t = aG
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz + 1
	t = aG
ai:
	hj = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[574])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dD == 0 {
		goto bk
	}
	hl = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	av = hl
bl:
	if av != 0 {
		goto bm
	}
	bt = k
	bu = j
	bv = l
	bw = 784
	bx = f
	by = g
	bz = d
	bA = e
	bB = t
	goto aQ
bj:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto aj
	}
	hg = m.G22
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, dA, hh)
	a = m.M
	if hi != 0 {
		goto bn
	}
	B = k
	C = b
	D = j
	E = l
	F = 784
	G = f
	H = g
	I = d
	J = e
	goto a
aj:
	dB = Fn11510(m, bQ)
	a = m.M
	if dB != 0 {
		t = dB
		goto ai
	}
	B = k
	C = b
	D = j
	E = l
	F = 784
	G = f
	H = g
	I = d
	J = e
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bk:
	hm = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	av = hm
	goto bl
bm:
	hn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ho = m.G12
	if hn == ho {
		goto bo
	}
	L = 0
	Q = t
	bi = -2147483646
	bj = dm
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	dI = 0
	R = Fn11494(m, Q, bj, bi, dI)
	a = m.M
	if L == dI {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
al:
	if R != 0 {
		goto bp
	}
	B = k
	C = b
	D = j
	E = l
	F = 784
	G = f
	H = g
	I = d
	J = e
	goto a
bo:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dE + 1
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF + 1
br:
	bR = 3
	bS = b + 112
	dG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dG {
		L = aI
		Q = aH
		bi = bR
		bj = bS
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dH
	if dH != 0 {
		L = aI
		Q = aH
		bi = bR
		bj = bS
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	L = aI
	Q = aH
	bi = bR
	bj = bS
	goto C
bp:
	hp = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[575])))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hq)+76))
	if dQ == 0 {
		goto bs
	}
	hr = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, R)
	a = m.M
	dR = hr
bt:
	dS = 0
	if dS <= dR {
		goto be
	}
	dT = 784
	dU = R
	dV = dS
	goto ag
bs:
	hs = m.Env.PyObject_SetAttr(m, c, dP, R)
	a = m.M
	dR = hs
	goto bt
aU:
	hw = m.Env.PyObject_GetAttr(m, o, d4)
	a = m.M
	p = hw
	goto aV
aW:
	if k == 0 {
		goto E
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		goto E
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d8
	if d8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	hx = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[591])))
	hy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if ea == 0 {
		goto bu
	}
	hz = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, p, d9)
	a = m.M
	S = hz
bv:
	if S != 0 {
		goto bw
	}
	az = 0
	aA = 774
	aB = bl
	goto d
bu:
	hA = m.Env.PyObject_GetAttr(m, p, d9)
	a = m.M
	S = hA
	goto bv
bw:
	eb = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[561])))
	bT = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[594])))
	hC = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bT, hC)
	a = m.M
	if aJ == 0 {
		goto bx
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		aw = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec + 1
	aw = aJ
am:
	ef = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ef {
		goto an
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eg
	if eg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eh {
		goto ao
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ei
	if ei != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	if S != aw {
		goto by
	}
	hG = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < ej {
		goto bz
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = ej + 1
bz:
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	hI = m.G5
	if 1073741823 < ek {
		b8 = hI
		goto B
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = el
	hJ = m.G5
	if el != 0 {
		b8 = hJ
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	hK = m.G5
	b8 = hK
	goto B
bx:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bA
	}
	hD = m.G22
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, ed, hE)
	a = m.M
	if hF == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	ee = Fn11510(m, bT)
	a = m.M
	if ee == 0 {
		goto aa
	}
	aw = ee
	goto am
by:
	em = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[561])))
	bU = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[595])))
	hM = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bU, hM)
	a = m.M
	if aK == 0 {
		goto bB
	}
	en = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < en {
		u = aK
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = en + 1
	u = aK
ap:
	hQ = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[574])))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if er == 0 {
		goto bC
	}
	hS = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	ax = hS
bD:
	T = 778
	if ax == 0 {
		az = u
		aA = T
		aB = bl
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hV = m.G12
	if hU == hV {
		goto bE
	}
	ew = -2147483646
	ay = 0
	aL = u
	ex = dm
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	ey = 0
	i = Fn11494(m, aL, ex, ew, ey)
	a = m.M
	if ay == ey {
		goto F
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ez {
		goto F
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA
	if eA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
F:
	eB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eB {
		goto aq
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	if eC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aq:
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto ar
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ar:
	bm = 0
	if i != 0 {
		goto bG
	}
	az = 0
	aA = T
	aB = bm
	goto d
bB:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bH
	}
	hN = m.G22
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, eo, hO)
	a = m.M
	if hP == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	ep = Fn11510(m, bU)
	a = m.M
	if ep == 0 {
		goto ab
	}
	u = ep
	goto ap
bC:
	hT = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	ax = hT
	goto bD
bE:
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
bI:
	et = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < et {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = et + 1
bJ:
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		goto as
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	ew = 3
	ay = bW
	aL = bV
	ex = b + 112
	goto bF
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hW = m.G13
	if eF == hW {
		goto bK
	}
	hX = m.G14
	if eF != hX {
		goto bL
	}
	eG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eG != 2 {
		aM = eG
		goto at
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eI {
		eJ = eH
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eI + 1
	hY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eJ = hY
bM:
	bX = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if eK <= 1073741823 {
		eQ = eK
		b0 = bX
		eR = bn
		goto au
	}
	aN = bX
	aO = bn
av:
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eS {
		n = aN
		v = aO
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eT
	if eT == 0 {
		eZ = i
		e0 = aN
		e1 = aO
		goto aw
	}
	n = aN
	v = aO
l:
	if d == 0 {
		goto G
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e2 {
		goto G
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e3
	if e3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e4 {
		goto H
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e5
	if e5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	h9 = m.Env.PySet_Add(m, g, v)
	a = m.M
	if h9 != -1 {
		goto bN
	}
	fb = 779
bO:
	fc = 0
	fe = fc
	ff = fc
	fg = fb
bP:
	aQ = fe
	aR = ff
	aS = fg
	aT = v
	aU = n
	aV = bm
	goto e
aw:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	n = e0
	v = e1
	goto l
bQ:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eV {
		goto ax
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(h6)+112))
	N = m.T0[b1].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if N != 0 {
		goto bR
	}
	fw = 0
	goto ac
ay:
	aQ = i
	aR = 0
	aS = T
	aT = d
	aU = e
	aV = eU
	goto e
bL:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r != 0 {
		goto bQ
	}
	eU = bm
	goto ay
au:
	*(*int32)(unsafe.Add(a, uint32(b0))) = eQ + 1
	aN = b0
	aO = eR
	goto av
bS:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eO + 1
bT:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741824 <= eP {
		aN = bZ
		aO = bo
		goto av
	}
	eQ = eP
	b0 = bZ
	eR = bo
	goto au
at:
	if aM < 3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hZ = m.G1
	h0 = m.G9
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, hZ+124482, b)
	a = m.M
	aQ = i
	aR = 0
	aS = T
	aT = d
	aU = e
	aV = bm
	goto e
bK:
	eL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eL == 2 {
		goto bS
	}
	aM = eL
	goto at
bU:
	bY = 0
	if aM < bY {
		eU = bY
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	eM = m.G1
	if aM == 1 {
		goto bV
	}
	eN = 27538
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM + eN
	h3 = m.G9
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_Format(m, h4, eM+52812, b+16)
	a = m.M
	aQ = i
	aR = 0
	aS = T
	aT = d
	aU = e
	aV = bY
	goto e
bV:
	eN = 124857
	goto bW
bR:
	aP = m.T0[b1].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aP == 0 {
		fw = 1
		goto ac
	}
	h7 = m.T0[b1].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	h8 = Fn11644(m, h7)
	a = m.M
	if !(0 <= h8) {
		bs = r
		fC = j
		fD = 778
		fE = f
		fF = h
		fG = g
		fH = o
		fI = p
		fJ = d
		fK = e
		fL = aP
		fM = N
		goto aO
	}
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eX {
		n = aP
		v = N
		goto l
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		n = aP
		v = N
		goto l
	}
	eZ = r
	e0 = aP
	e1 = N
	goto aw
I:
	A = j
	U = b2
bX:
	if bq != 0 {
		goto bY
	}
	id = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ie = m.G14
	fh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if id != ie {
		goto bZ
	}
	if fh <= U {
		goto m
	}
	ig = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ig+U<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(b3)))
	if fi < 1073741824 {
		b5 = b3
		fk = fi
		goto az
	}
	b6 = b3
aA:
	br = b6
	fp = U + 1
b0:
	if A == 0 {
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fq {
		goto J
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fr
	if fr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	fs = 0
	ik = m.Env.PyDict_SetItem(m, f, br, o)
	a = m.M
	if fs <= ik {
		A = br
		U = fp
		goto bX
	}
	goto bd
b1:
	ic = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ic)+112))
	if fd != 0 {
		s = bp
		b2 = -1
		bq = fd
		goto I
	}
	fe = bp
	ff = 0
	fg = fa
	goto bP
bN:
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ia = m.G14
	if e6 == ia {
		goto b2
	}
	ib = m.G13
	if e6 != ib {
		goto b3
	}
b2:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e8 {
		s = n
		b2 = e7
		bq = e7
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e8 + 1
	e9 = 0
	s = n
	b2 = e9
	bq = e9
	goto I
b3:
	fa = 780
	bp = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if bp != 0 {
		goto b1
	}
	fb = fa
	goto bO
m:
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		k = p
		j = A
		l = o
		z = bk
		d = v
		e = n
		goto z
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		k = p
		j = A
		l = o
		z = bk
		d = v
		e = n
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = p
	j = A
	l = o
	z = bk
	d = v
	e = n
	goto z
bY:
	fl = m.T0[bq].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if fl != 0 {
		br = fl
		fp = U
		goto b0
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto m
	}
	ih = m.G25
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = Fn11531(m, fm, ii)
	a = m.M
	if ij != 0 {
		goto b4
	}
	ft = A
	fu = 0
	fv = 780
	goto ae
az:
	*(*int32)(unsafe.Add(a, uint32(b5))) = fk + 1
	b6 = b5
	goto aA
bZ:
	if fh <= U {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s+16+U<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fj {
		b6 = b4
		goto aA
	}
	b5 = b4
	fk = fj
	goto az
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fw
	fz = m.G1
	if N != 0 {
		goto b5
	}
	fA = 27538
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fz + fA
	im = m.G9
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, fz+52812, b+32)
	a = m.M
	az = N
	aA = T
	aB = b7
	goto d
b5:
	fA = 124857
	goto b6
}
