//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p59"
	"unsafe"
)

func Fn4618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, aF, A, B, N, aG, O, aH, h, s, aI, aJ, aK, t int32
	var P, C, Q, D, aL, E, aM, p, R, u, aN, aO, aP, S, T, U int32
	var aQ, aR, aS, V, f, d, W, aT, X, Y, Z, c, aa, ab, ac, ad int32
	var ae, aU, F, aV, q, af, ag, aW, aX, aY, ah, e, aZ, ai, a0, aj int32
	var a1, a2, i, ak, al, am, an, ao, ap, aq, ar, as, at, v, au, a3 int32
	var G, av, aw, ax, ay, a4, a5, a6, w, j, k, l, n, o, az, H int32
	var x, I, a7, J, K, y, aA, g, z, aB, aC, aD, r int32
	var a8 int64
	_, _, _ = aK, aP, a6
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	aF = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	if l3 == L {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 102944
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+102398, b+16)
	a = m.M
a:
	aD = m.G1
	Fn4423(m, aD+33877, 435, aD+2220)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if z == 0 {
		r = g
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		r = g
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		r = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = g
	goto d
j:
	if 1073741823 < K {
		g = y
		goto c
	}
	aA = K + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	if aA != 0 {
		g = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = y
	goto c
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	J = x
	K = a7
	y = I
	goto j
b:
	Fn4405(m, k)
	a = m.M
	Fn4405(m, l)
	a = m.M
	Fn4405(m, n)
	a = m.M
	az = m.G1
	Fn4423(m, az+33877, o, az+2220)
	a = m.M
	H = 0
	if j == H {
		g = H
		goto c
	}
	x = j
	I = H
	goto e
k:
	w = 0
	j = w
	k = w
	l = w
	n = w
	o = 436
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if d != 0 {
		goto t
	}
	av = 0
	aw = f
	ax = 436
u:
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 34678
	a4 = m.G18
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, ay+55644, b)
	a = m.M
	j = av
	k = aw
	l = 0
	n = 0
	o = ax
	goto b
v:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto w
	}
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, U, aR)
	a = m.M
	if aS == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	V = Fn4447(m, E)
	a = m.M
	if V == 0 {
		goto k
	}
	f = V
	goto f
x:
	if h == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
g:
	Q = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aL, E, aM)
	a = m.M
	if p == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		f = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	f = p
	goto f
h:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	C = t
	goto g
i:
	aG = m.G1
	O = 0
	aH = Fn4566(m, l3, l1+l2<<2, b+80, b+92, l2, A, aG+33893, O)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH < O {
		goto x
	}
	if l2 != 0 {
		C = h
		goto g
	}
	if h != 0 {
		C = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 102944
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+102398, b+48)
	a = m.M
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	goto i
t:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
A:
	aT = m.Env.PyObject_GetOptionalAttr(m, f, C, b+80)
	a = m.M
	if aT != 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
C:
	c = d
D:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ae = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	F = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if q == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		e = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = af + 1
	e = q
n:
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto F
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	i = a1
G:
	ak = 437
	if i != 0 {
		goto H
	}
	al = 0
	j = c
	k = al
	l = al
	n = e
	o = ak
	goto b
B:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y != 0 {
		c = Y
		goto D
	}
	Z = 0
	j = Z
	k = f
	l = d
	n = Z
	o = 436
	goto b
o:
	G = 0
	j = c
	k = G
	l = G
	n = G
	o = 437
	goto b
E:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto I
	}
	aW = m.G17
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, ag, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ah = Fn4447(m, F)
	a = m.M
	if ah == 0 {
		goto o
	}
	e = ah
	goto n
F:
	a2 = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	i = a2
	goto G
H:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = 0
	ap = m.Env.PySequence_Contains(m, i, c)
	a = m.M
	if !(ao <= ap) {
		j = c
		k = ao
		l = i
		n = 0
		o = ak
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ap != 1 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= 1073741823 {
		goto K
	}
	g = c
	goto c
J:
	v = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if v != 0 {
		goto L
	}
	av = c
	aw = 0
	ax = 439
	goto u
K:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	J = c
	K = at
	y = c
	goto j
L:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		x = c
		I = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	x = c
	I = a3
	goto e
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, hq, hr, hs, ht, hu, cL, cM int64
	var hv, b, aV, hw, bR, bS, cN, bT, cO, bU, cP, hx, hy, cQ, hz, aW int32
	var cR, bV, cS, hA, cT, hB, cU, bW, cV, hC, cW, hD, cX, bX, cY, hE int32
	var cZ, hF, c0, bY, c1, hG, c2, hH, c3, bZ, hI, aX, hJ, hK, hL, aY int32
	var c4, c5, b0, aZ, c6, c7, a0, c8, b1, b2, b3, c9, hM, a1, da, db int32
	var hN, dc, hO, dd, de, hP, ag, hQ, df, hR, dg, hS, a2, v, q, d int32
	var b4, b5, W, dh, di, ah, ai, hT, dj, dk, dl, hU, hV, hW, a3, dm int32
	var dn, a4, do, dp, a5, dq, dr, a6, ds, dt, a7, du, dv, dw, dx, w int32
	var dy, hX, hY, hZ, dz, h0, h1, h2, b6, h3, h4, h5, x, h6, h7, h8 int32
	var h9, ia, b7, dA, dB, dC, dD, dE, dF, dG, ib, dH, a8, ic, id, ie int32
	var dI, G, dJ, ig, ih, ii, dK, ax, a9, dL, dM, ij, ik, ay, dN, dO int32
	var ba, dP, dQ, il, im, H, in, io, t, dR, dS, ip, iq, dT, az, b8 int32
	var dU, ir, is, bb, dV, dW, b9, c, it, iu, iv, iw, ix, dX, dY, dZ int32
	var d0, iy, iz, d1, aj, iA, iB, bc, iC, iD, g, d2, iE, ca, d3, iF int32
	var iG, d4, iH, iI, d5, iJ, d6, d7, d8, d9, iK, iL, ea, cb, eb, ec int32
	var iM, iN, ed, cc, ee, ef, eg, iO, cd, iP, aA, eh, ei, iQ, iR, iS int32
	var ej, y, iT, iU, ce, cf, ek, el, em, en, ak, aB, eo, ep, iV, e int32
	var eq, er, es, et, cg, iW, eu, iX, ev, iY, iZ, r, ew, i0, i1, al int32
	var ch, ex, ey, ez, i2, i3, i4, i5, i6, i7, i8, i9, eA, eB, ja, am int32
	var I, eC, eD, jb, eE, jc, eF, jd, je, eG, eH, eI, eJ, jf, jg, ci int32
	var eK, jh, ji, bd, jj, eL, jk, eM, jl, u, X, jm, jn, eN, eO, jo int32
	var cj, jp, aC, eP, eQ, jq, jr, js, eR, z, jt, eS, ju, eT, jv, jw int32
	var ck, eU, eV, eW, eX, f, jx, eY, eZ, jy, jz, jA, e0, jB, e1, cl int32
	var cm, jC, jD, jE, jF, aD, jG, be, e2, jH, e3, jI, jJ, bf, bg, e4 int32
	var jK, jL, e5, e6, jM, jN, jO, jP, J, jQ, e7, jR, e8, jS, jT, A int32
	var e9, fa, jU, jV, cn, co, fb, fc, fd, fe, cp, ff, fg, aE, fh, fi int32
	var fj, fk, fl, fm, fn, jW, jX, K, jY, fo, jZ, fp, j0, j1, B, fq int32
	var fr, j2, j3, cq, cr, fs, ft, fu, fv, aF, fw, fx, cs, fy, fz, fA int32
	var j4, j5, ct, j6, j7, j8, j9, L, ka, fB, kb, fC, kc, kd, C, fD int32
	var fE, ke, kf, cu, cv, fF, fG, fH, fI, cw, fJ, fK, aG, fL, fM, fN int32
	var s, fO, kg, kh, fP, ki, kj, kk, N, kl, fQ, km, fR, kn, ko, D int32
	var fS, fT, kp, kq, cx, cy, fU, fV, fW, fX, cz, aH, fY, fZ, an, f0 int32
	var f1, kr, f2, f3, f4, ks, kt, ku, O, kv, f5, kw, f6, kx, ky, E int32
	var kz, f7, f8, kA, kB, cA, cB, f9, ga, gb, gc, aI, cC, gd, ge, F int32
	var gf, gg, kC, kD, gh, kE, gi, kF, kG, gj, kH, gk, kI, kJ, gl, gm int32
	var gn, gp, bh, gq, gr, gs, gt, gu, gv, gw, gx, cD, cE, cF, cG, cH int32
	var cI, cJ, gy, gz, gA, cK, h, i, j, k, l, n, o, p, gB, P int32
	var gC, bi, bj, bk, bl, bm, bn, bo, bp, gD, gE, gF, aJ, gG, gH, bq int32
	var br, bs, bt, bu, bv, aK, bw, bx, by, bz, gI, gJ, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var Y, Z, aa, ab, ao, ac, ad, ae, gV, aL, ap, aq, ar, as, at, au int32
	var Q, av, aw, gW, gX, aM, aN, aO, aP, aQ, aR, aS, aT, gY, gZ, g0 int32
	var g1, R, S, T, af, U, V, bJ, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, bK, he, hf, bL, hg, hh, bM, hi, hj, bN, hk, hl int32
	var bO, hm, hn, bP, ho, hp, aU int32
	var kK, kL float64
	_, _, _ = hL, hT, hW
	bQ = 0
	hv = m.G0
	b = hv - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	aV = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hw
	hq = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hs
	if l3 == 0 {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto l
	}
	if bR == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 58435
	hT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aY
	}
	dj = ai + 4913
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	if l2 < 1 {
		goto a0
	}
	dk = 3
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	if l2 < 1 {
		goto a2
	}
	dl = ai + 21592
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	hU = m.G15
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, ai+102398, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	dw = m.G1
	Fn4841(m, dw+58421, 308, dw+890)
	a = m.M
	aU = 0
i:
	m.G0 = b + 144
	return aU
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bJ == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if R == 0 {
		goto t
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g6 {
		goto t
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g7
	if g7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g8 {
		goto u
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g9
	if g9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	ha = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ha {
		goto v
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hb
	if hb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	hc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
w:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bL == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
x:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bM == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hk {
		goto z
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hl
	if hl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bO == 0 {
		goto A
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
A:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bP == 0 {
		aU = S
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ho {
		aU = S
		goto i
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hp
	if hp != 0 {
		aU = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aU = S
	goto i
P:
	if aP == 0 {
		goto B
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto B
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
B:
	if aT == 0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g1
	if g1 != 0 {
		R = aM
		S = aN
		T = aO
		af = aQ
		U = aR
		V = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	R = aM
	S = aN
	T = aO
	af = aQ
	U = aR
	V = aS
	goto e
c:
	gW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gW {
		goto Q
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX
	if gX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	aM = ap
	aN = aw
	aO = aq
	aP = ar
	aQ = as
	aR = at
	aS = au
	aT = av
	goto P
d:
	gV = m.G1
	Fn4841(m, gV+58421, ao, gV+890)
	a = m.M
	aL = 0
	if ad == aL {
		aM = Y
		aN = aL
		aO = Z
		aP = aa
		aQ = ab
		aR = aL
		aS = ac
		aT = ae
		goto P
	}
	ap = Y
	aq = Z
	ar = aa
	as = ab
	at = aL
	au = ac
	Q = ad
	av = ae
	aw = aL
	goto c
R:
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
	Y = gN
	Z = gO
	aa = gP
	ab = gQ
	ao = gR
	ac = gS
	ad = gT
	ae = gU
	goto d
S:
	gK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gK {
		Y = bB
		Z = bC
		aa = bD
		ab = bE
		ao = bF
		ac = bG
		ad = bH
		ae = bI
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gL
	if gL != 0 {
		Y = bB
		Z = bC
		aa = bD
		ab = bE
		ao = bF
		ac = bG
		ad = bH
		ae = bI
		goto d
	}
	gM = bA
	gN = bB
	gO = bC
	gP = bD
	gQ = bE
	gR = bF
	gS = bG
	gT = bH
	gU = bI
	goto R
C:
	gI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gI {
		goto T
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gJ
	if gJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if br == 0 {
		Y = bs
		Z = bt
		aa = bu
		ab = bv
		ao = bw
		ac = bx
		ad = by
		ae = bz
		goto d
	}
	bA = br
	bB = bs
	bC = bt
	bD = bu
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bz
	goto S
U:
	bq = 0
	br = gG
	bs = gH
	bt = q
	bu = bq
	bv = d
	aK = ah
	bw = 317
	bx = bq
	by = bq
	bz = bq
	goto C
f:
	gG = w
	gH = aJ
	goto U
V:
	gD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gD {
		Y = 0
		Z = bk
		aa = bl
		ab = d
		ao = bm
		ac = bn
		ad = bo
		ae = bp
		goto d
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gE
	gF = 0
	if gE != 0 {
		Y = gF
		Z = bk
		aa = bl
		ab = d
		ao = bm
		ac = bn
		ad = bo
		ae = bp
		goto d
	}
	gM = bj
	gN = gF
	gO = bk
	gP = bl
	gQ = d
	gR = bm
	gS = bn
	gT = bo
	gU = bp
	goto R
b:
	gC = m.G1
	Fn4841(m, gC+58421, P, gC+890)
	a = m.M
	bi = 0
	R = bi
	S = bi
	T = q
	af = d
	U = bi
	V = bi
	goto e
a4:
	dx = 0
	w = m.Env.PySet_New(m, dx)
	a = m.M
	if w != 0 {
		goto a5
	}
	gG = dx
	gH = 0
	goto U
D:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + 1
a6:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
a7:
	ah = m.Env.PySet_New(m, v)
	a = m.M
	if ah != 0 {
		goto a4
	}
	P = 317
	goto b
K:
	b0 = 0
	switch l2 + -1 {
	case 0:
		b1 = b0
		b2 = b0
		goto W
	case 1:
		c7 = b0
		goto X
	case 2:
		goto a8
	default:
		goto aX
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c4 {
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c5
	if c5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto h
L:
	hx = m.G1
	hy = Fn4920(m, l3, l1+l2<<2, b+64, b+96, l2, bR, hx+58435)
	a = m.M
	if hy < 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cQ != 0 {
		bV = cQ
		goto a9
	}
	hz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[8])))
	cR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cR + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	bV = aW
a9:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cS != 0 {
		bW = cS
		goto bb
	}
	hA = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < cT {
		goto bc
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = cT + 1
bc:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	bW = cU
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cV != 0 {
		bX = cV
		goto bd
	}
	hC = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < cW {
		goto be
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = cW + 1
be:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	bX = cX
bd:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cY != 0 {
		bY = cY
		goto bf
	}
	hE = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cZ {
		goto bg
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cZ + 1
bg:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	bY = c0
bf:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c1 != 0 {
		bZ = c1
		goto bh
	}
	hG = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < c2 {
		goto bi
	}
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(hH))) = c2 + 1
bi:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	bZ = c3
bh:
	if l2 != 0 {
		v = bV
		q = bW
		d = bX
		b4 = bY
		b5 = bZ
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hI != 0 {
		v = bV
		q = bW
		d = bX
		b4 = bY
		b5 = bZ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 58435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 102944
	hJ = m.G15
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, aX+102398, b+32)
	a = m.M
	goto l
M:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	goto L
N:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	goto M
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	goto N
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c9 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	if b1 != 0 {
		db = b1
		goto bn
	}
	hM = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[8])))
	da = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = da + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	db = a1
bn:
	if b2 != 0 {
		de = b2
		goto bp
	}
	hN = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < dc {
		goto bq
	}
	hO = m.G5
	*(*int32)(unsafe.Add(a, uint32(hO))) = dc + 1
bq:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = dd
bp:
	hP = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(hP)))
	if ag < 1073741824 {
		goto br
	}
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hQ
bs:
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hR
Y:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	v = db
	q = de
	d = a2
	b4 = a2
	b5 = a2
	goto D
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c8 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c8 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	b1 = a0
	b2 = c7
	goto W
a8:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c6 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	c7 = aZ
	goto X
bv:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = ag + 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	if 1073741821 < ag {
		goto Y
	}
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(hS))) = ag + 3
	goto Y
br:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df
	if ag != 1073741823 {
		goto bv
	}
	goto bs
aY:
	dj = ai + 5666
	goto aZ
a0:
	dk = 1
	goto a1
a2:
	dl = ai + 102944
	goto a3
a5:
	dy = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[8])))
	hZ = m.Env.PySet_Add(m, w, hY)
	a = m.M
	if hZ < dy {
		aJ = dy
		goto f
	}
	dz = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[9])))
	h2 = m.Env.PySet_Add(m, w, h1)
	a = m.M
	if h2 < dz {
		aJ = dz
		goto f
	}
	b6 = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[10])))
	h5 = m.Env.PySet_Add(m, w, h4)
	a = m.M
	if h5 < b6 {
		aJ = b6
		goto f
	}
	x = m.Env.PyObject_RichCompare(m, ah, w, int32(1))
	a = m.M
	if x == 0 {
		aJ = b6
		goto f
	}
	h6 = m.G23
	if x == h6 {
		goto Z
	}
	h7 = m.G24
	if x == h7 {
		goto Z
	}
	h8 = m.G5
	if x != h8 {
		goto bw
	}
Z:
	h9 = m.G23
	b7 = base.B2i32(x == h9)
bx:
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto aa
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	dC = 0
	if b7 < dC {
		aJ = dC
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dD {
		goto ab
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dE
	if dE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto ac
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if b7 != 0 {
		goto by
	}
	ib = m.G1
	dH = 318
	a8 = m.Env.PyObject_Repr(m, v)
	a = m.M
	if a8 == 0 {
		P = dH
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[11])))
	id = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ie = m.G11
	if id == ie {
		G = a8
		goto bz
	}
	dI = Fn4938(m, a8, ic)
	a = m.M
	if dI == 0 {
		P = dH
		goto b
	}
	G = dI
bz:
	dJ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ii = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ax = Fn4939(m, b+64, 3, ii+36, dK<<25>>31+int32(uint32(dK)>>2)&7)
	a = m.M
	if ax != 0 {
		goto bA
	}
	a9 = 0
	bj = G
	bk = q
	bl = a9
	bm = 318
	bn = a9
	bo = a9
	bp = a9
	goto V
bw:
	ia = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	b7 = ia
	goto bx
by:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[9])))
	H = m.Env.PySequence_Contains(m, v, im)
	a = m.M
	if 0 <= H {
		goto bB
	}
	P = 319
	goto b
bA:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	ij = m.G35
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	ay = Fn4847(m, ik, b+136, -2147483647)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto ae
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	ba = 318
	if ay == 0 {
		P = ba
		goto b
	}
	Fn4940(m, ay, 0)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dP {
		P = ba
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		P = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	P = ba
	goto b
bB:
	in = m.G24
	io = m.G23
	if H == 1 {
		goto bC
	}
	t = in
bD:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dR + 1
bE:
	dS = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[8])))
	dT = m.Env.PySequence_Contains(m, v, iq)
	a = m.M
	if dS <= dT {
		goto bF
	}
	az = 0
	h = az
	i = 320
	j = q
	k = az
	l = d
	n = az
	o = az
	p = az
a:
	gB = m.G1
	Fn4841(m, gB+58421, i, gB+890)
	a = m.M
	ap = h
	aq = j
	ar = k
	as = l
	at = n
	au = o
	Q = t
	av = p
	aw = dS
	goto c
bC:
	t = io
	goto bD
bF:
	if dT != 1 {
		goto bG
	}
	b8 = m.G23
	dU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dU < 1073741824 {
		dW = dU
		b9 = b8
		goto af
	}
	c = b8
ag:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[14])))
	if iu == 0 {
		goto E
	}
	iv = m.G23
	if c == iv {
		goto bH
	}
	iw = m.G24
	if c != iw {
		goto bI
	}
bH:
	ix = m.G23
	dZ = base.B2i32(c == ix)
bJ:
	if H == 1 {
		goto E
	}
	if dZ != 0 {
		goto E
	}
	d0 = 0
	iy = m.G44
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	Fn4940(m, iz, d0)
	a = m.M
	d1 = d0
bK:
	gz = 321
	gA = d1
bL:
	cK = 0
	h = cK
	i = gz
	j = q
	k = c
	l = d
	n = gA
	o = cK
	p = cK
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dW + 1
	c = b9
	goto ag
bG:
	ir = m.G23
	is = m.G24
	if H == 1 {
		goto bM
	}
	bb = ir
bN:
	dV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dV {
		c = bb
		goto ag
	}
	dW = dV
	b9 = bb
	goto af
bM:
	bb = is
	goto bN
E:
	aj = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[10])))
	bc = m.Env.PySequence_Contains(m, v, iB)
	a = m.M
	if aj <= bc {
		goto bO
	}
	gz = 322
	gA = aj
	goto bL
bI:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dY < dX {
		d1 = dX
		goto bK
	}
	dZ = dY
	goto bJ
bO:
	iC = m.G24
	iD = m.G23
	if bc == 1 {
		goto bP
	}
	g = iC
bQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d2 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d2 + 1
bR:
	iE = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d3 {
		d4 = ca
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3 + 1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[15])))
	d4 = iG
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	iH = m.G24
	iI = m.G23
	d5 = base.B2i32(c == iI) | base.B2i32(c == iH)
	if d5 != 1 {
		goto bT
	}
	iJ = m.G23
	d9 = base.B2i32(c == iJ)
bU:
	if d9 == 0 {
		goto j
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[8])))
	ea = Fn4935(m, b+140, iL)
	a = m.M
	if ea != 0 {
		goto bV
	}
	cI = 325
	cJ = aj
ah:
	gy = 0
	h = gy
	i = cI
	j = q
	k = c
	l = d
	n = cJ
	o = gy
	p = g
	goto a
bP:
	g = iD
	goto bQ
bT:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d6 <= d7 {
		d9 = d7
		goto bU
	}
	d8 = 0
	h = d6
	i = 324
	j = q
	k = c
	l = d
	n = d8
	o = d8
	p = g
	goto a
j:
	if H != 1 {
		goto k
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[9])))
	ed = Fn4935(m, b+140, iN)
	a = m.M
	if ed != 0 {
		goto bW
	}
	cI = 327
	cJ = aj
	goto ah
bV:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto j
k:
	eg = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[16])))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[17])))
	iP = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cd, iP)
	a = m.M
	if aA == 0 {
		goto bX
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		y = aA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh + 1
	y = aA
ai:
	iT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iU = m.G28
	if iT == iU {
		goto bY
	}
	ak = 0
	aB = y
	eo = b + 68
	ep = -2147483646
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	iV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iV
	e = Fn4847(m, aB, eo, ep)
	a = m.M
	if ak == 0 {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < es {
		goto aj
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = et
	if et != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	cg = 0
	if e == cg {
		cH = cg
		goto G
	}
	iW = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[18])))
	iX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ev == 0 {
		goto b0
	}
	iY = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, W, eu)
	a = m.M
	r = iY
b1:
	if r != 0 {
		goto b2
	}
	h = 0
	i = 329
	j = q
	k = c
	l = d
	n = cg
	o = e
	p = g
	goto a
bW:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ee {
		goto k
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ef
	if ef != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto k
G:
	cI = 328
	cJ = cH
	goto ah
bX:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto b3
	}
	iQ = m.G17
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ei, iR)
	a = m.M
	if iS == 0 {
		cH = aj
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	ej = Fn4865(m, cd)
	a = m.M
	if ej == 0 {
		cH = aj
		goto G
	}
	y = ej
	goto ai
bY:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
b4:
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < el {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = el + 1
b5:
	em = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	ak = cf
	aB = ce
	eo = b + 64
	ep = 3
	goto bZ
b0:
	iZ = m.Env.PyObject_GetAttr(m, W, eu)
	a = m.M
	r = iZ
	goto b1
b2:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i0 = m.G25
	i1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[19])))
	if ew != i0 {
		goto b6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ch&1 == 0 {
		goto b7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		I = al
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
	I = al
al:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	jb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[18])))
	jc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if eF == 0 {
		goto b8
	}
	jd = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, W, eE, I)
	a = m.M
	eG = jd
b9:
	eH = 0
	if eH <= eG {
		goto ca
	}
	cD = eH
	cE = q
	cF = I
	cG = 329
an:
	br = cD
	bs = 0
	bt = cE
	bu = c
	bv = d
	aK = cF
	bw = cG
	bx = e
	by = t
	bz = g
	goto C
g:
	if am != 0 {
		I = am
		goto al
	}
	bA = r
	bB = 0
	bC = q
	bD = c
	bE = d
	bF = 329
	bG = e
	bH = t
	bI = g
	goto S
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ey != 0 {
		goto cc
	}
	eB = eA
cd:
	ja = m.Env.PyLong_FromLong(m, eB+1)
	a = m.M
	am = ja
	goto g
b6:
	i7 = m.G22
	if ew != i7 {
		goto ce
	}
	kK = *(*float64)(unsafe.Add(a, uint32(r)+8))
	i8 = m.Env.PyFloat_FromDouble(m, base.F64_add(kK, float64(1)))
	a = m.M
	am = i8
	goto g
b7:
	ey = ch & 2
	ez = int32(uint32(ch) >> 3)
	if ez == 1 {
		goto cb
	}
	if ez != 2 {
		goto cf
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	cL = ht<<30 | hu
	if ey != 0 {
		goto cg
	}
	cM = cL
ch:
	i2 = m.Env.PyLong_FromLongLong(m, cM+1)
	a = m.M
	am = i2
	goto g
cf:
	i3 = m.G25
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+48))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, r, al)
	a = m.M
	am = i6
	goto g
cg:
	cM = 0 - cL
	goto ch
ce:
	i9 = m.Env.PyNumber_InPlaceAdd(m, r, al)
	a = m.M
	am = i9
	goto g
cc:
	eB = 0 - eA
	goto cd
b8:
	je = m.Env.PyObject_SetAttr(m, W, eE, I)
	a = m.M
	eG = je
	goto b9
ca:
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	jf = m.G5
	if q != jf {
		u = q
		goto H
	}
	jg = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[20])))
	eK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eK {
		bd = ci
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eK + 1
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[20])))
	bd = ji
ci:
	jj = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < eL {
		u = bd
		goto H
	}
	jk = m.G5
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = eM
	if eM != 0 {
		u = bd
		goto H
	}
	jl = m.G5
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
	u = bd
H:
	X = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[21])))
	eN = Fn4946(m, u, jn)
	a = m.M
	if !(X <= eN) {
		h = 0
		i = 332
		j = u
		k = c
		l = d
		n = X
		o = e
		p = g
		goto a
	}
	if eN == 0 {
		f = u
		goto ap
	}
	eO = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[16])))
	cj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[22])))
	jp = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cj, jp)
	a = m.M
	if aC == 0 {
		goto cj
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eP {
		z = aC
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eP + 1
	z = aC
aq:
	jt = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[23])))
	ju = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eT == 0 {
		goto ck
	}
	jv = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, z, eS)
	a = m.M
	ck = jv
cl:
	if ck != 0 {
		goto cm
	}
	cD = 0
	cE = u
	cF = z
	cG = 333
	goto an
ar:
	h = 0
	i = 333
	j = u
	k = c
	l = d
	n = X
	o = e
	p = g
	goto a
ap:
	jx = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[21])))
	if f == eY {
		goto cn
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jy = m.G25
	if eZ != jy {
		goto co
	}
	jz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = jz & 1
as:
	if cl == 0 {
		goto cp
	}
cn:
	if bc == 1 {
		goto cq
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jD
	jE = m.G35
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	aD = Fn4847(m, jF, b+68, -2147483647)
	a = m.M
	jG = m.G24
	if aD == cm {
		bf = cm
		bg = jG
		goto I
	}
	be = 0
	Fn4940(m, aD, be)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	jH = m.G24
	if 1073741823 < e2 {
		bf = be
		bg = jH
		goto I
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e3
	jI = m.G24
	if e3 != 0 {
		bf = be
		bg = jI
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	jJ = m.G24
	bf = be
	bg = jJ
I:
	h = 0
	i = 336
	j = f
	k = c
	l = d
	n = bf
	o = e
	p = bg
	goto a
cj:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto cr
	}
	jq = m.G17
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eQ, jr)
	a = m.M
	if js == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	eR = Fn4865(m, cj)
	a = m.M
	if eR == 0 {
		goto ar
	}
	z = eR
	goto aq
ck:
	jw = m.Env.PyObject_GetAttr(m, z, eS)
	a = m.M
	ck = jw
	goto cl
cm:
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eU {
		goto at
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto au
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	f = ck
	goto ap
av:
	ap = 0
	aq = f
	ar = c
	as = d
	at = 0
	au = e
	Q = t
	av = gx
	aw = e
	goto c
cp:
	if d5 != 0 {
		goto cs
	}
	e5 = 0
	e6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if e5 <= e6 {
		goto ct
	}
	h = e5
	i = 338
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
co:
	jA = m.G22
	if eZ == jA {
		kL = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cl = base.F64_eq(kL, float64(0))
		goto as
	}
	e0 = 0
	jB = m.Env.PyObject_RichCompare(m, f, eY, int32(2))
	a = m.M
	e1 = Fn4930(m, jB)
	a = m.M
	if e0 <= e1 {
		cl = e1
		goto as
	}
	h = e0
	i = 334
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
cq:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	jK = m.G23
	if 1073741823 < e4 {
		gx = jK
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e4 + 1
	jL = m.G23
	gx = jL
	goto av
aw:
	h = 0
	i = 341
	j = f
	k = c
	l = d
	n = gw
	o = e
	p = g
	goto a
ax:
	gs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ay:
	gu = m.G1
	Fn4841(m, gu+58421, gr, gu+890)
	a = m.M
	gv = 0
	ap = gq
	aq = f
	ar = c
	as = d
	at = gv
	au = e
	Q = t
	av = g
	aw = gv
	goto c
az:
	h = 0
	i = 344
	j = f
	k = c
	l = d
	n = gp
	o = e
	p = g
	goto a
J:
	if bc != 1 {
		goto cu
	}
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	kg = m.G23
	if 1073741823 < fO {
		fP = kg
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fO + 1
	kh = m.G23
	fP = kh
cv:
	ap = s
	aq = f
	ar = c
	as = d
	at = 0
	au = e
	Q = t
	av = fP
	aw = s
	goto c
aA:
	if fn == 0 {
		goto cw
	}
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[22])))
	K = Fn4844(m, jX)
	a = m.M
	if K == 0 {
		gw = X
		goto aw
	}
	jY = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[25])))
	jZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fp == 0 {
		goto cx
	}
	j0 = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, K, fo)
	a = m.M
	B = j0
cy:
	if B != 0 {
		goto cz
	}
	cD = 0
	cE = f
	cF = K
	cG = 341
	goto an
aB:
	h = 0
	i = 339
	j = f
	k = c
	l = d
	n = fm
	o = e
	p = g
	goto a
aC:
	fk = 0
	fl = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fk <= fl {
		fn = fl
		goto aA
	}
	h = fk
	i = 340
	j = f
	k = c
	l = d
	n = 0
	o = e
	p = g
	goto a
aD:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[22])))
	J = Fn4844(m, jP)
	a = m.M
	if J == 0 {
		fm = X
		goto aB
	}
	jQ = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[26])))
	jR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if e8 == 0 {
		goto cA
	}
	jS = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, J, e7)
	a = m.M
	A = jS
cB:
	if A != 0 {
		goto cC
	}
	bh = J
	gq = 0
	gr = 339
	goto ax
ct:
	if H != 1 {
		goto aC
	}
	if e6 == 0 {
		goto aC
	}
	goto aD
cs:
	if H != 1 {
		goto cD
	}
	jM = m.G23
	if c == jM {
		goto aD
	}
cD:
	jN = m.G23
	fn = base.B2i32(c == jN)
	goto aA
cA:
	jT = m.Env.PyObject_GetAttr(m, J, e7)
	a = m.M
	A = jT
	goto cB
cC:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	jU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jV = m.G28
	if jU == jV {
		goto cE
	}
	cp = 0
	ff = b + 64 | 4
	fg = -2147483645
	aE = A
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	fh = Fn4847(m, aE, ff, fg)
	a = m.M
	Fn4827(m, cp)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	if fh != 0 {
		s = fh
		goto J
	}
	fm = 0
	goto aB
cE:
	cn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	co = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fb {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fb + 1
cG:
	fc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fd {
		goto aG
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	cp = co
	ff = b + 64
	fg = 4
	aE = cn
	goto cF
cw:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[14])))
	if j5 == 0 {
		goto aH
	}
	if H == 1 {
		goto aH
	}
	ct = 0
	j6 = m.G44
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	Fn4940(m, j7, ct)
	a = m.M
	h = ct
	i = 343
	j = f
	k = c
	l = d
	n = ct
	o = e
	p = g
	goto a
cx:
	j1 = m.Env.PyObject_GetAttr(m, K, fo)
	a = m.M
	B = j1
	goto cy
cz:
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	j2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j3 = m.G28
	if j2 == j3 {
		goto cI
	}
	aF = B
	fw = b + 68
	fx = -2147483646
	cs = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	fy = Fn4847(m, aF, fw, fx)
	a = m.M
	Fn4827(m, cs)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	if fy != 0 {
		s = fy
		goto J
	}
	gw = 0
	goto aw
cI:
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fs + 1
cK:
	ft = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ft {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ft + 1
cL:
	fu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	aF = cq
	fw = b + 64
	fx = 3
	cs = cr
	goto cJ
aH:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[22])))
	L = Fn4844(m, j9)
	a = m.M
	if L == 0 {
		gp = X
		goto az
	}
	ka = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[27])))
	kb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if fC == 0 {
		goto cM
	}
	kc = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, L, fB)
	a = m.M
	C = kc
cN:
	if C != 0 {
		goto cO
	}
	bj = L
	bk = f
	bl = c
	bm = 344
	bn = e
	bo = t
	bp = g
	goto V
cM:
	kd = m.Env.PyObject_GetAttr(m, L, fB)
	a = m.M
	C = kd
	goto cN
cO:
	fD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fD {
		goto aL
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fE
	if fE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ke = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kf = m.G28
	if ke == kf {
		goto cP
	}
	cw = 0
	fJ = b + 68
	fK = -2147483646
	aG = C
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
	fL = Fn4847(m, aG, fJ, fK)
	a = m.M
	Fn4827(m, cw)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	if fL != 0 {
		s = fL
		goto J
	}
	gp = 0
	goto az
cP:
	cu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fF {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fF + 1
cR:
	fG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fG + 1
cS:
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	cw = cv
	fJ = b + 64
	fK = 3
	aG = cu
	goto cQ
cu:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[22])))
	kk = m.G24
	N = Fn4844(m, kj)
	a = m.M
	if N == 0 {
		h = s
		i = 347
		j = f
		k = c
		l = d
		n = X
		o = e
		p = kk
		goto a
	}
	kl = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[28])))
	km = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if fR == 0 {
		goto cT
	}
	kn = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, N, fQ)
	a = m.M
	D = kn
cU:
	if D != 0 {
		goto cV
	}
	bh = N
	gq = s
	gr = 347
	goto ax
cT:
	ko = m.Env.PyObject_GetAttr(m, N, fQ)
	a = m.M
	D = ko
	goto cU
cV:
	fS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fS {
		goto aO
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fT
	if fT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aO:
	kp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kq = m.G28
	if kp == kq {
		goto cW
	}
	cz = 0
	aH = D
	fY = b + 68
	fZ = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	an = Fn4847(m, aH, fY, fZ)
	a = m.M
	Fn4827(m, cz)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f0 {
		goto aP
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f1
	if f1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	kr = m.G24
	f2 = 0
	if an != 0 {
		goto cY
	}
	h = s
	i = 347
	j = f
	k = c
	l = d
	n = f2
	o = e
	p = kr
	goto a
cW:
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fU {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fU + 1
cZ:
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fV + 1
c0:
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	cz = cy
	aH = cx
	fY = b + 64
	fZ = 2
	goto cX
cY:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f3 {
		goto aR
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f4
	if f4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aR:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[22])))
	ku = m.G24
	O = Fn4844(m, kt)
	a = m.M
	if O == 0 {
		gm = f2
		gn = ku
		goto aS
	}
	kv = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[29])))
	kw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if f6 == 0 {
		goto c1
	}
	kx = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, O, f5)
	a = m.M
	E = kx
c2:
	kz = m.G24
	if E != 0 {
		goto c3
	}
	br = 0
	bs = s
	bt = f
	bu = c
	bv = an
	aK = O
	bw = 348
	bx = e
	by = t
	bz = kz
	goto C
aS:
	h = s
	i = 348
	j = f
	k = c
	l = an
	n = gm
	o = e
	p = gn
	goto a
c1:
	ky = m.Env.PyObject_GetAttr(m, O, f5)
	a = m.M
	E = ky
	goto c2
c3:
	f7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f7 {
		goto aT
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	kA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kB = m.G28
	if kA == kB {
		goto c4
	}
	aI = E
	cC = 0
	gd = b + 64 | 4
	ge = -2147483644
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	F = Fn4847(m, aI, gd, ge)
	a = m.M
	Fn4827(m, cC)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	kC = m.G24
	if F != 0 {
		goto c6
	}
	gm = 0
	gn = kC
	goto aS
c4:
	cA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f9 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f9 + 1
c7:
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga + 1
c8:
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gb {
		goto aV
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gc
	if gc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	aI = cA
	cC = cB
	gd = b + 64
	ge = 5
	goto c5
c6:
	kD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[30])))
	kE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kE)+76))
	if gi == 0 {
		goto c9
	}
	kF = m.T0[gi].(func(*base.Module, int32, int32, int32) int32)(m, F, gh, v)
	a = m.M
	gj = kF
da:
	kH = m.G24
	if 0 <= gj {
		goto db
	}
	h = s
	i = 349
	j = f
	k = c
	l = an
	n = F
	o = e
	p = kH
	goto a
c9:
	kG = m.Env.PyObject_SetAttr(m, F, gh, v)
	a = m.M
	gj = kG
	goto da
db:
	gk = *(*int32)(unsafe.Add(a, uint32(F)))
	kI = m.G24
	if 1073741823 < gk {
		gl = kI
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gk + 1
	kJ = m.G24
	gl = kJ
dc:
	ap = s
	aq = f
	ar = c
	as = an
	at = F
	au = e
	Q = t
	av = gl
	aw = F
	goto c
}
func Fn6548(m *base.Module, l0 int32) int32 {
	a := m.M
	var fD, j, fE, bw, fF, fG, fH, bx, by, aK, aY, bz, bA, bB, bC, bD int32
	var bE, aZ, fI, fJ, fK, fL, a0, bF, a1, bG, fM, bH, a2, fN, bI, fO int32
	var bJ, bK, bL, bM, bN, bO, bP, a3, x, ao, bQ, bR, a4, fP, fQ, aa int32
	var aL, Q, fR, fS, bS, bT, fT, bU, bV, a5, ap, fU, fV, a6, aM, a7 int32
	var a8, aN, aO, a9, aP, ba, bb, fW, fX, bW, bX, aQ, fY, aR, bY, bZ int32
	var fZ, b0, b1, f0, R, b2, f1, b3, f2, b4, f3, b5, f4, b6, f5, b7 int32
	var f6, b8, b9, ca, bc, aS, aT, f7, f8, f9, cb, ga, cc, gb, cd, gc int32
	var ce, gd, ge, cf, aq, cg, ch, ci, cj, gf, gg, bd, gh, gi, gj, ck int32
	var cl, cm, cn, co, cp, cq, gk, gl, gm, gn, gp, be, gq, gr, gs, gt int32
	var bf, gu, gv, cr, gw, gx, gy, gz, gA, gB, gC, gD, S, gE, gF, gG int32
	var cs, ab, ct, cu, gH, gI, gJ, cv, cw, aU, gK, gL, ac, cx, gM, gN int32
	var gO, cy, cz, cA, gP, gQ, T, cB, gR, cC, ad, cD, gS, gT, gU, cE int32
	var cF, cG, cH, bg, gV, gW, gX, F, cI, cJ, aV, cK, ae, cL, gY, gZ int32
	var g0, cM, cN, af, cO, g1, g2, g3, cP, cQ, cR, cS, bh, g4, g5, g6 int32
	var G, cT, cU, aW, cV, ag, cW, g7, g8, g9, cX, cY, ah, cZ, ha, hb int32
	var hc, c0, c1, c2, c3, ar, hd, he, hf, hg, q, as, c4, c5, c6, c7 int32
	var H, c8, ai, c9, hh, hi, hj, da, db, aj, dc, hk, hl, hm, dd, de int32
	var ak, df, hn, ho, hp, dg, dh, al, di, hq, hr, hs, dj, dk, am, dl int32
	var ht, hu, hv, dm, dn, do, dp, bi, hw, hx, hy, hz, w, dq, at, hA int32
	var hB, hC, dr, hD, hE, hF, ds, hG, hH, hI, dt, hJ, hK, hL, bj, du int32
	var hM, hN, hO, dv, dw, dx, hP, hQ, b, y, k, dy, dz, hR, hS, hT int32
	var dA, dB, hU, hV, hW, dC, dD, hX, hY, hZ, dE, dF, h0, h1, h2, dG int32
	var dH, h3, h4, h5, dI, dJ, h6, h7, h8, dK, dL, h9, ia, ib, dM, dN int32
	var ic, id, ie, dO, dP, ig, ih, ii, dQ, dR, ij, ik, il, dS, au, im int32
	var in, io, ip, I, iq, ir, bk, dT, av, is, it, iu, dU, iv, iw, dV int32
	var dW, dX, dY, U, u, dZ, d0, ix, iy, iz, d1, d2, iA, iB, iC, d3 int32
	var d4, iD, iE, iF, bl, d5, iG, iH, iI, aw, iJ, iK, iL, iM, J, iN int32
	var ax, iO, iP, iQ, d6, iR, iS, d7, d8, d9, ea, ay, D, eb, ec, iT int32
	var iU, iV, ed, ee, iW, iX, iY, ef, az, iZ, i0, i1, i2, K, i3, aA int32
	var i4, i5, i6, eg, i7, i8, eh, ei, ej, ek, aB, E, el, em, i9, ja int32
	var jb, en, eo, jc, jd, je, bm, aC, jf, jg, jh, ji, L, jj, aD, jk int32
	var jl, jm, ep, jn, jo, eq, er, es, et, P, r, eu, ev, jp, jq, jr int32
	var ew, ex, js, jt, ju, ey, ez, jv, jw, jx, eA, eB, jy, jz, jA, bn int32
	var eC, jB, jC, jD, aE, jE, jF, jG, jH, N, jI, aF, jJ, jK, jL, eD int32
	var jM, jN, eE, eF, eG, eH, V, v, eI, eJ, jO, jP, jQ, eK, eL, jR int32
	var jS, jT, eM, eN, jU, jV, jW, bo, eO, jX, jY, jZ, aG, j0, j1, j2 int32
	var j3, O, j4, aH, j5, j6, j7, eP, j8, j9, eQ, eR, eS, eT, W, z int32
	var eU, eV, ka, kb, kc, eW, eX, kd, ke, kf, bp, eY, kg, kh, ki, aI int32
	var kj, kk, kl, km, X, kn, aJ, eZ, ko, kp, Y, e0, e1, kq, kr, ks int32
	var e2, kt, ku, e3, e4, e5, e6, e7, e8, kv, kw, Z, kx, e9, fa, ky int32
	var kz, kA, fb, fc, fd, fe, an, ff, fg, kB, kC, kD, fh, fi, s, t int32
	var A, B, C, l, n, o, p, g, c, d, e, f, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, bq, br, fs, ft, kE, kF, kG, bs, bt, fu, fv int32
	var fw, fx, h, i, kH, fy, kI, kJ, bu, fz, aX, kK, fA, fB, kL, kM int32
	var kN, kO, kP, kQ, fC, bv int32
	var kR int64
	_, _, _, _, _, _, _, _, _ = fM, iq, iN, i3, jj, jI, j4, kn, kx
	fD = m.G0
	j = fD - 256
	m.G0 = j
	fE = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[31])))
	if bw == 0 {
		goto aa
	}
	if bw != l0 {
		goto ab
	}
	bv = 0
r:
	m.G0 = j + 256
	return bv
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx + 1
ac:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[31]))) = l0
	aK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[32]))) = aK
	aY = 0
	if aK != 0 {
		goto ad
	}
	h = aY
	i = 1
b:
	kH = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[31])))
	if fy == 0 {
		goto ae
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[32])))
	if h^1|base.B2i32(kJ == 0) != 0 {
		aX = fy
		goto af
	}
	bu = m.G1
	Fn6563(m, bu+14396, i, bu+1239)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[31])))
	if fz == 0 {
		goto g
	}
	aX = fz
af:
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[31]))) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fA {
		goto g
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fB
	if fB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
g:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[31])))
	if kQ != 0 {
		goto ag
	}
	fC = -1
ah:
	bv = fC
	goto r
ab:
	fF = m.G1
	fG = m.G6
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	m.Env.PyErr_SetString(m, fH, fF+98120)
	a = m.M
	bv = -1
	goto r
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bz {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bz + 1
ai:
	bA = m.G1
	bB = m.Env.PyImport_AddModuleRef(m, bA+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[33]))) = bB
	if bB == 0 {
		h = aY
		i = 1
		goto b
	}
	bC = m.G1
	bD = m.Env.PyImport_AddModuleRef(m, bC+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[34]))) = bD
	if bD == 0 {
		h = aY
		i = 1
		goto b
	}
	bE = 0
	aZ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[33])))
	fK = m.Env.PyObject_SetAttrString(m, fI, aZ+82552, fJ)
	a = m.M
	if !(bE <= fK) {
		h = bE
		i = 1
		goto b
	}
	fL = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if a0&-65536 == 51314688 {
		goto aj
	}
	bF = 16
	*(*int32)(unsafe.Add(a, uint32(j+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(j+36))) = int32(uint32(a0)>>(uint(bF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a1 + 14401
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = a1 + 45249
	bG = j + 48
	fM = m.Env.PyOS_snprintf(m, bG, int32(200), a1+66868, j+bF)
	a = m.M
	bH = 1
	a2 = 0
	fN = m.Env.PyErr_WarnEx(m, a2, bG, bH)
	a = m.M
	if fN < a2 {
		h = a2
		i = bH
		goto b
	}
aj:
	bI = 0
	fO = m.G1
	bJ = m.Env.PyTuple_New(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[35]))) = bJ
	if bJ == 0 {
		h = bI
		i = 1
		goto b
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, bL+102944, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[36]))) = bM
	if bM == 0 {
		h = bK
		i = 1
		goto b
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyUnicode_FromStringAndSize(m, bO+102944, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[37]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto b
	}
	a3 = 0
	x = m.Env.PyBytes_FromStringAndSize(m, a3, int32(2757))
	a = m.M
	if x == a3 {
		h = a3
		i = 1
		goto b
	}
	ao = x + 16
	bQ = 0
	bR = bQ
	a4 = bQ
ak:
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+444592+a4))))
	aa = bR
	aL = fQ | 65280
	Q = a4 + 1
al:
	if aL&1 == 0 {
		goto am
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+444592+Q))))
	*(*uint8)(unsafe.Add(a, uint32(ao+aa))) = uint8(fS)
	bS = 1
	aN = aa + bS
	aO = Q + bS
an:
	if 2757 <= uint32(aN) {
		goto ao
	}
	if aL&512 == 0 {
		bR = aN
		a4 = aO
		goto ak
	}
	aa = aN
	aL = int32(uint32(aL) >> 1)
	Q = aO
	goto al
ao:
	if aO != 1835 {
		goto ap
	}
	a9 = 0
	aP = a9
	ba = a9
	bb = a9
aq:
	fW = m.G1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+443984+aP))))
	bW = fX & 127
	bX = 0
	aQ = m.Env.PyUnicode_DecodeUTF8(m, ao+ba, bW, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aQ
	if aQ == bX {
		aR = aQ
		goto s
	}
	if uint32(bb) < 29 {
		aR = aQ
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, j+48)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aR = fY
s:
	if aR != 0 {
		goto ar
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	h = 0
	i = 1
	goto b
am:
	bT = Q + 2
	fT = m.G1
	bU = fT + 444592 + Q
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	a5 = bV & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bU+1))))
	if bV <= -1 {
		goto as
	}
	a6 = bT
	aM = ap
	a7 = a5
u:
	a8 = aM + 3
	if a8 == 0 {
		goto at
	}
	base.MemoryCopy(m, ao+aa, ao+(aa-(a7+aM))+-3, a8)
at:
	aN = a8 + aa
	aO = a6
	goto an
as:
	if !(base.I32_extend8_s(ap) < 0) {
		a6 = bT
		aM = ap & 31
		a7 = ap<<2&384 + a5
		goto u
	}
	fU = m.G1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+444592+Q+2))))
	a6 = Q + 3
	aM = fV
	a7 = ap<<7&16256 + a5
	goto u
v:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = fw
	i = fx
	goto b
ap:
	kE = m.G1
	kF = m.G6
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	m.Env.PyErr_SetString(m, kG, kE+66037)
	a = m.M
	bs = 0
	bt = 1
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		h = bs
		i = bt
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		h = bs
		i = bt
		goto b
	}
	fw = bs
	fx = bt
	goto v
au:
	f0 = m.G1
	R = ao + b0
	b2 = m.Env.PyBytes_FromStringAndSize(m, R, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[38]))) = b2
	if b2 == 0 {
		goto h
	}
	f1 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, R+44, int32(393))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[39]))) = b3
	if b3 == 0 {
		goto h
	}
	f2 = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, R+437, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[40]))) = b4
	if b4 == 0 {
		goto h
	}
	f3 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, R+499, int32(310))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[41]))) = b5
	if b5 == 0 {
		goto h
	}
	f4 = m.G1
	b6 = m.Env.PyBytes_FromStringAndSize(m, R+809, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[42]))) = b6
	if b6 == 0 {
		goto h
	}
	f5 = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, R+822, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[43]))) = b7
	if b7 == 0 {
		goto h
	}
	f6 = m.G1
	b8 = m.Env.PyBytes_FromStringAndSize(m, R+834, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[44]))) = b8
	if b8 == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	bc = 188
av:
	aS = 0
	aT = 1
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+919108+bc)))
	f9 = m.Env.PyObject_Hash(m, f8)
	a = m.M
	if f9 == -1 {
		h = aS
		i = aT
		goto b
	}
	cb = bc + 4
	if cb != 812 {
		bc = cb
		goto av
	}
	ga = m.G1
	cc = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[45]))) = cc
	if cc == 0 {
		h = aS
		i = aT
		goto b
	}
	gb = m.G1
	cd = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[46]))) = cd
	if cd == 0 {
		h = aS
		i = aT
		goto b
	}
	gc = m.G1
	ce = m.Env.PyLong_FromLong(m, int32(600))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[47]))) = ce
	if ce == 0 {
		h = aS
		i = aT
		goto b
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		goto e
	}
	ge = m.G8
	*(*int32)(unsafe.Add(a, uint32(j))) = ge
	cf = 1
	aq = m.Env.PyTuple_Pack(m, cf, j)
	a = m.M
	if aq == 0 {
		goto aw
	}
	cg = m.G1
	ch = Fn6549(m, 0, cg+767872, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[48]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		bd = ch
		goto ax
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cj
	if cj != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[48])))
	bd = gg
ax:
	if bd != 0 {
		ck = bd
		goto x
	}
aw:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto az
	}
	h = 1
	i = cf
	goto b
ar:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ+919108+aP+188))) = aR
	b0 = ba + bW
	b1 = bb + 1
	if b1 != 149 {
		aP = aP + 4
		ba = b0
		bb = b1
		goto aq
	}
	goto au
h:
	bq = 0
	br = 1
	fs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fs {
		h = bq
		i = br
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ft
	if ft == 0 {
		fw = bq
		fx = br
		goto v
	}
	h = bq
	i = br
	goto b
e:
	fr = 1
	h = fr
	i = fr
	goto b
x:
	cl = m.G1
	cm = 0
	cn = Fn6549(m, ck, cl+767960, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[49]))) = cn
	if cn == cm {
		goto aA
	}
	co = m.G1
	cp = 0
	cq = Fn6549(m, cp, co+767980, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[50]))) = cq
	if cq != 0 {
		goto aB
	}
aA:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		goto e
	}
aB:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl != 0 {
		goto e
	}
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm != 0 {
		goto e
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[51])))
	if gp == 0 {
		goto aC
	}
	be = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[31])))
	gr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52])))
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[53])))
	gt = m.Env.PyObject_SetAttr(m, gq, gr, gs)
	a = m.M
	if gt < 0 {
		goto e
	}
aC:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto e
	}
	gu = m.G1
	gv = m.Env.PyDict_GetItemString(m, bf, gu+14401)
	a = m.M
	if gv != 0 {
		goto aD
	}
	cr = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[31])))
	gx = m.Env.PyDict_SetItemString(m, bf, cr+14401, gw)
	a = m.M
	if gx < 0 {
		goto e
	}
aD:
	gy = Fn6550(m)
	a = m.M
	if gy < 0 {
		goto e
	}
	gz = Fn6551(m)
	a = m.M
	if gz < 0 {
		goto e
	}
	gA = Fn6552(m)
	a = m.M
	if gA < 0 {
		goto e
	}
	gB = Fn6553(m)
	a = m.M
	if gB < 0 {
		goto e
	}
	gC = Fn6554(m)
	a = m.M
	if gC < 0 {
		goto e
	}
	gD = Fn6555(m)
	a = m.M
	if gD < 0 {
		goto e
	}
	S = 1
	gE = Fn6556(m)
	a = m.M
	if 0 <= gE {
		goto aE
	}
	h = S
	i = 1
	goto b
az:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[48])))
	ck = gj
	goto x
aE:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[54])))
	cs = 0
	ab = Fn6557(m, gG, cs, cs)
	a = m.M
	if ab == 0 {
		h = S
		i = 3
		goto b
	}
	ct = 0
	cu = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[32])))
	gI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[54])))
	gJ = m.Env.PyDict_SetItem(m, gH, gI, ab)
	a = m.M
	if ct <= gJ {
		goto aF
	}
	A = ab
	B = 3
	C = ct
f:
	l = A
	n = B
	o = C
	p = 0
c:
	g = l
	c = n
	d = 0
	e = o
	f = p
a:
	fj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fj {
		goto y
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fk
	if fk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if d == 0 {
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fl {
		goto i
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fm
	if fm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fn {
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fo
	if fo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		h = S
		i = c
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fp {
		h = S
		i = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	if fq != 0 {
		h = S
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = S
	i = c
	goto b
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	aU = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[55])))
	ac = Fn6557(m, gL, aU, aU)
	a = m.M
	if ac == 0 {
		h = S
		i = 4
		goto b
	}
	cx = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[32])))
	gN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[55])))
	gO = m.Env.PyDict_SetItem(m, gM, gN, ac)
	a = m.M
	if !(0 <= gO) {
		A = ac
		B = 4
		C = aU
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	cA = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[57])))
	T = Fn6557(m, gQ, j+48, 1)
	a = m.M
	if T == 0 {
		h = 1
		i = 5
		goto b
	}
	cB = 5
	gR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[56])))
	ad = Fn6558(m, T, cC)
	a = m.M
	if ad == 0 {
		A = T
		B = cB
		C = aU
		goto f
	}
	cD = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[32])))
	gU = m.Env.PyDict_SetItem(m, gT, cC, ad)
	a = m.M
	if !(cD <= gU) {
		g = T
		c = cB
		d = ad
		e = cD
		f = 0
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	bg = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[60])))
	F = Fn6557(m, gX, j+48, 2)
	a = m.M
	if F == 0 {
		h = 1
		i = 7
		goto b
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[59])))
	aV = 7
	cK = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[58])))
	ae = Fn6558(m, F, cK)
	a = m.M
	if ae == 0 {
		s = F
		t = aV
		goto d
	}
	cL = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[32])))
	g0 = m.Env.PyDict_SetItem(m, gZ, cK, ae)
	a = m.M
	if cL <= g0 {
		goto aG
	}
	g = F
	c = aV
	d = ae
	e = cL
	f = 0
	goto a
d:
	A = s
	B = t
	C = 0
	goto f
aG:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	af = Fn6558(m, F, cJ)
	a = m.M
	if af == 0 {
		s = F
		t = aV
		goto d
	}
	cO = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[32])))
	g3 = m.Env.PyDict_SetItem(m, g2, cJ, af)
	a = m.M
	if !(cO <= g3) {
		g = F
		c = aV
		d = af
		e = cO
		f = 0
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	bh = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[63])))
	G = Fn6557(m, g6, j+48, 2)
	a = m.M
	if G == 0 {
		h = 1
		i = 8
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[62])))
	aW = 8
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[61])))
	ag = Fn6558(m, G, cV)
	a = m.M
	if ag == 0 {
		s = G
		t = aW
		goto d
	}
	cW = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[32])))
	g9 = m.Env.PyDict_SetItem(m, g8, cV, ag)
	a = m.M
	if !(cW <= g9) {
		g = G
		c = aW
		d = ag
		e = cW
		f = 0
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto G
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	ah = Fn6558(m, G, cU)
	a = m.M
	if ah == 0 {
		s = G
		t = aW
		goto d
	}
	cZ = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[32])))
	hc = m.Env.PyDict_SetItem(m, hb, cU, ah)
	a = m.M
	if !(cZ <= hc) {
		g = G
		c = aW
		d = ah
		e = cZ
		f = 0
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	ar = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = hf
	kR = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = kR
	hg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[68])))
	q = Fn6557(m, hg, j+48, 5)
	a = m.M
	if q == 0 {
		h = 1
		i = 9
		goto b
	}
	as = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[69])))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[67])))
	c6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65])))
	H = 9
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	ai = Fn6558(m, q, c8)
	a = m.M
	if ai == 0 {
		s = q
		t = H
		goto d
	}
	c9 = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[32])))
	hj = m.Env.PyDict_SetItem(m, hi, c8, ai)
	a = m.M
	if !(c9 <= hj) {
		g = q
		c = H
		d = ai
		e = c9
		f = 0
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto J
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	aj = Fn6558(m, q, c7)
	a = m.M
	if aj == 0 {
		s = q
		t = H
		goto d
	}
	dc = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[32])))
	hm = m.Env.PyDict_SetItem(m, hl, c7, aj)
	a = m.M
	if !(dc <= hm) {
		g = q
		c = H
		d = aj
		e = dc
		f = 0
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto K
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	ak = Fn6558(m, q, c6)
	a = m.M
	if ak == 0 {
		s = q
		t = H
		goto d
	}
	df = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[32])))
	hp = m.Env.PyDict_SetItem(m, ho, c6, ak)
	a = m.M
	if !(df <= hp) {
		g = q
		c = H
		d = ak
		e = df
		f = 0
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto L
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	al = Fn6558(m, q, c5)
	a = m.M
	if al == 0 {
		s = q
		t = H
		goto d
	}
	di = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[32])))
	hs = m.Env.PyDict_SetItem(m, hr, c5, al)
	a = m.M
	if !(di <= hs) {
		g = q
		c = H
		d = al
		e = di
		f = 0
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	am = Fn6558(m, q, c4)
	a = m.M
	if am == 0 {
		s = q
		t = H
		goto d
	}
	dl = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[32])))
	hv = m.Env.PyDict_SetItem(m, hu, c4, am)
	a = m.M
	if !(dl <= hv) {
		g = q
		c = H
		d = am
		e = dl
		f = 0
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bi = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[32])))
	hx = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[70])))
	hy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[71])))
	hz = m.Env.PyDict_SetItem(m, hw, hx, hy)
	a = m.M
	if !(0 <= hz) {
		h = 1
		i = 11
		goto b
	}
	w = m.Env.PySet_New(m, int32(0))
	a = m.M
	if w == 0 {
		h = 1
		i = 12
		goto b
	}
	dq = 0
	at = 12
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[72])))
	hC = m.Env.PySet_Add(m, w, hB)
	a = m.M
	if hC < dq {
		A = w
		B = at
		C = dq
		goto f
	}
	dr = 0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[73])))
	hF = m.Env.PySet_Add(m, w, hE)
	a = m.M
	if hF < dr {
		A = w
		B = at
		C = dr
		goto f
	}
	ds = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[74])))
	hI = m.Env.PySet_Add(m, w, hH)
	a = m.M
	if hI < ds {
		A = w
		B = at
		C = ds
		goto f
	}
	dt = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[75])))
	hL = m.Env.PySet_Add(m, w, hK)
	a = m.M
	if hL < dt {
		A = w
		B = at
		C = dt
		goto f
	}
	bj = 0
	du = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[32])))
	hN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[76])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, w)
	a = m.M
	if hO < bj {
		A = w
		B = at
		C = bj
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	dx = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[77])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[78])))
	b = Fn6559(m, hP, hQ)
	a = m.M
	if b == 0 {
		h = 1
		i = 15
		goto b
	}
	y = 16
	k = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if k == 0 {
		A = b
		B = y
		C = bj
		goto f
	}
	dy = 0
	dz = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[79])))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[64])))
	hT = m.Env.PyDict_SetItem(m, k, hR, hS)
	a = m.M
	if !(dy <= hT) {
		g = b
		c = y
		d = k
		e = dy
		f = 0
		goto a
	}
	dA = 0
	dB = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[80])))
	hV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[81])))
	hW = m.Env.PyDict_SetItem(m, k, hU, hV)
	a = m.M
	if !(dA <= hW) {
		g = b
		c = y
		d = k
		e = dA
		f = 0
		goto a
	}
	dC = 0
	dD = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[82])))
	hY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[81])))
	hZ = m.Env.PyDict_SetItem(m, k, hX, hY)
	a = m.M
	if !(dC <= hZ) {
		g = b
		c = y
		d = k
		e = dC
		f = 0
		goto a
	}
	dE = 0
	dF = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[83])))
	h1 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[81])))
	h2 = m.Env.PyDict_SetItem(m, k, h0, h1)
	a = m.M
	if !(dE <= h2) {
		g = b
		c = y
		d = k
		e = dE
		f = 0
		goto a
	}
	dG = 0
	dH = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[84])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[85])))
	h5 = m.Env.PyDict_SetItem(m, k, h3, h4)
	a = m.M
	if !(dG <= h5) {
		g = b
		c = y
		d = k
		e = dG
		f = 0
		goto a
	}
	dI = 0
	dJ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[86])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[87])))
	h8 = m.Env.PyDict_SetItem(m, k, h6, h7)
	a = m.M
	if !(dI <= h8) {
		g = b
		c = y
		d = k
		e = dI
		f = 0
		goto a
	}
	dK = 0
	dL = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[88])))
	ia = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[85])))
	ib = m.Env.PyDict_SetItem(m, k, h9, ia)
	a = m.M
	if !(dK <= ib) {
		g = b
		c = y
		d = k
		e = dK
		f = 0
		goto a
	}
	dM = 0
	dN = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[89])))
	id = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[81])))
	ie = m.Env.PyDict_SetItem(m, k, ic, id)
	a = m.M
	if !(dM <= ie) {
		g = b
		c = y
		d = k
		e = dM
		f = 0
		goto a
	}
	dO = 0
	dP = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[90])))
	ih = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[91])))
	ii = m.Env.PyDict_SetItem(m, k, ig, ih)
	a = m.M
	if !(dO <= ii) {
		g = b
		c = y
		d = k
		e = dO
		f = 0
		goto a
	}
	dQ = 0
	dR = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[92])))
	ik = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[93])))
	il = m.Env.PyDict_SetItem(m, k, ij, ik)
	a = m.M
	if !(dQ <= il) {
		g = b
		c = y
		d = k
		e = dQ
		f = 0
		goto a
	}
	dS = 0
	au = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[78])))
	io = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	ip = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[95])))
	I = Fn6560(m, au+767760, dS, im, in, io, ip)
	a = m.M
	if I == 0 {
		g = b
		c = y
		d = k
		e = dS
		f = 0
		goto a
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	ir = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = bk
	dT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = k
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	if av == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	is = *(*int32)(unsafe.Add(a, uint32(b)+4))
	it = m.G9
	iu = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[97])))
	if is != it {
		goto aI
	}
	iv = m.Env.PyDict_SetItem(m, b, dU, I)
	a = m.M
	dV = iv
aJ:
	dW = 0
	if dV < dW {
		l = b
		n = y
		o = dW
		p = I
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dX {
		goto Q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dY
	if dY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	U = 77
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		s = b
		t = U
		goto d
	}
	dZ = 0
	d0 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[98])))
	iy = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[67])))
	iz = m.Env.PyDict_SetItem(m, u, ix, iy)
	a = m.M
	if iz < dZ {
		l = b
		n = U
		o = dZ
		p = u
		goto c
	}
	d1 = 0
	d2 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[99])))
	iB = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[66])))
	iC = m.Env.PyDict_SetItem(m, u, iA, iB)
	a = m.M
	if iC < d1 {
		l = b
		n = U
		o = d1
		p = u
		goto c
	}
	d3 = 0
	d4 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[100])))
	iE = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[69])))
	iF = m.Env.PyDict_SetItem(m, u, iD, iE)
	a = m.M
	if iF < d3 {
		l = b
		n = U
		o = d3
		p = u
		goto c
	}
	bl = 0
	d5 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[92])))
	iH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[93])))
	iI = m.Env.PyDict_SetItem(m, u, iG, iH)
	a = m.M
	if iI < bl {
		l = b
		n = U
		o = bl
		p = u
		goto c
	}
	aw = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[101])))
	iK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
	iM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102])))
	J = Fn6560(m, aw+767776, 8, iJ, iK, iL, iM)
	a = m.M
	if J == 0 {
		l = b
		n = U
		o = bl
		p = u
		goto c
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	if ax == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = m.G9
	iQ = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[103])))
	if iO != iP {
		goto aK
	}
	iR = m.Env.PyDict_SetItem(m, b, d6, J)
	a = m.M
	d7 = iR
aL:
	d8 = 0
	if d8 <= d7 {
		goto aM
	}
	g = b
	c = U
	d = J
	e = d8
	f = 0
	goto a
aI:
	iw = m.Env.PyObject_SetItem(m, b, dU, I)
	a = m.M
	dV = iw
	goto aJ
aK:
	iS = m.Env.PyObject_SetItem(m, b, d6, J)
	a = m.M
	d7 = iS
	goto aL
aM:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	ay = 93
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		s = b
		t = ay
		goto d
	}
	eb = 0
	ec = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[104])))
	iU = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[105])))
	iV = m.Env.PyDict_SetItem(m, D, iT, iU)
	a = m.M
	if !(eb <= iV) {
		g = b
		c = ay
		d = D
		e = eb
		f = 0
		goto a
	}
	ed = 0
	ee = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[92])))
	iX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[85])))
	iY = m.Env.PyDict_SetItem(m, D, iW, iX)
	a = m.M
	if !(ed <= iY) {
		g = b
		c = ay
		d = D
		e = ed
		f = 0
		goto a
	}
	ef = 0
	az = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[106])))
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[78])))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[107])))
	K = Fn6560(m, az+767792, ef, iZ, i0, i1, i2)
	a = m.M
	if K == 0 {
		g = b
		c = ay
		d = D
		e = ef
		f = 0
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = D
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G9
	i6 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[108])))
	if i4 != i5 {
		goto aN
	}
	i7 = m.Env.PyDict_SetItem(m, b, eg, K)
	a = m.M
	eh = i7
aO:
	ei = 0
	if eh < ei {
		l = b
		n = ay
		o = ei
		p = K
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	aB = 102
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		s = b
		t = aB
		goto d
	}
	el = 0
	em = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[109])))
	ja = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[58])))
	jb = m.Env.PyDict_SetItem(m, E, i9, ja)
	a = m.M
	if jb < el {
		l = b
		n = aB
		o = el
		p = E
		goto c
	}
	en = 0
	eo = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[92])))
	jd = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[62])))
	je = m.Env.PyDict_SetItem(m, E, jc, jd)
	a = m.M
	if je < en {
		l = b
		n = aB
		o = en
		p = E
		goto c
	}
	bm = 0
	aC = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[110])))
	jg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[78])))
	jh = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[32])))
	ji = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[111])))
	L = Fn6560(m, aC+767808, bm, jf, jg, jh, ji)
	a = m.M
	if L == bm {
		l = b
		n = aB
		o = bm
		p = E
		goto c
	}
	jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = m.G9
	jm = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[112])))
	if jk != jl {
		goto aP
	}
	jn = m.Env.PyDict_SetItem(m, b, ep, L)
	a = m.M
	eq = jn
aQ:
	er = 0
	if er <= eq {
		goto aR
	}
	g = b
	c = aB
	d = L
	e = er
	f = 0
	goto a
aN:
	i8 = m.Env.PyObject_SetItem(m, b, eg, K)
	a = m.M
	eh = i8
	goto aO
aP:
	jo = m.Env.PyObject_SetItem(m, b, ep, L)
	a = m.M
	eq = jo
	goto aQ
aR:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	P = 147
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		s = b
		t = P
		goto d
	}
	eu = 0
	ev = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[98])))
	jq = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[67])))
	jr = m.Env.PyDict_SetItem(m, r, jp, jq)
	a = m.M
	if !(eu <= jr) {
		g = b
		c = P
		d = r
		e = eu
		f = 0
		goto a
	}
	ew = 0
	ex = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[99])))
	jt = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[66])))
	ju = m.Env.PyDict_SetItem(m, r, js, jt)
	a = m.M
	if !(ew <= ju) {
		g = b
		c = P
		d = r
		e = ew
		f = 0
		goto a
	}
	ey = 0
	ez = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[100])))
	jw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[69])))
	jx = m.Env.PyDict_SetItem(m, r, jv, jw)
	a = m.M
	if !(ey <= jx) {
		g = b
		c = P
		d = r
		e = ey
		f = 0
		goto a
	}
	eA = 0
	eB = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[109])))
	jz = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[58])))
	jA = m.Env.PyDict_SetItem(m, r, jy, jz)
	a = m.M
	if !(eA <= jA) {
		g = b
		c = P
		d = r
		e = eA
		f = 0
		goto a
	}
	bn = 0
	eC = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[92])))
	jC = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[93])))
	jD = m.Env.PyDict_SetItem(m, r, jB, jC)
	a = m.M
	if !(bn <= jD) {
		g = b
		c = P
		d = r
		e = bn
		f = 0
		goto a
	}
	aE = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[113])))
	jF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[78])))
	jG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	jH = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[114])))
	N = Fn6560(m, aE+767824, 8, jE, jF, jG, jH)
	a = m.M
	if N == 0 {
		g = b
		c = P
		d = r
		e = bn
		f = 0
		goto a
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = r
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
	if aF == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = m.G9
	jL = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[115])))
	if jJ != jK {
		goto aS
	}
	jM = m.Env.PyDict_SetItem(m, b, eD, N)
	a = m.M
	eE = jM
aT:
	eF = 0
	if eE < eF {
		l = b
		n = P
		o = eF
		p = N
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	V = 151
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		s = b
		t = V
		goto d
	}
	eI = 0
	eJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[116])))
	jP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[65])))
	jQ = m.Env.PyDict_SetItem(m, v, jO, jP)
	a = m.M
	if jQ < eI {
		l = b
		n = V
		o = eI
		p = v
		goto c
	}
	eK = 0
	eL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[100])))
	jS = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[69])))
	jT = m.Env.PyDict_SetItem(m, v, jR, jS)
	a = m.M
	if jT < eK {
		l = b
		n = V
		o = eK
		p = v
		goto c
	}
	eM = 0
	eN = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[109])))
	jV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[58])))
	jW = m.Env.PyDict_SetItem(m, v, jU, jV)
	a = m.M
	if jW < eM {
		l = b
		n = V
		o = eM
		p = v
		goto c
	}
	bo = 0
	eO = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[92])))
	jY = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[93])))
	jZ = m.Env.PyDict_SetItem(m, v, jX, jY)
	a = m.M
	if jZ < bo {
		l = b
		n = V
		o = bo
		p = v
		goto c
	}
	aG = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[78])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	O = Fn6560(m, aG+767840, 8, j0, j1, j2, j3)
	a = m.M
	if O == 0 {
		l = b
		n = V
		o = bo
		p = v
		goto c
	}
	j4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = v
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	if aH == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j6 = m.G9
	j7 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[100])))
	if j5 != j6 {
		goto aU
	}
	j8 = m.Env.PyDict_SetItem(m, b, eP, O)
	a = m.M
	eQ = j8
aV:
	eR = 0
	if eR <= eQ {
		goto aW
	}
	g = b
	c = V
	d = O
	e = eR
	f = 0
	goto a
aS:
	jN = m.Env.PyObject_SetItem(m, b, eD, N)
	a = m.M
	eE = jN
	goto aT
aU:
	j9 = m.Env.PyObject_SetItem(m, b, eP, O)
	a = m.M
	eQ = j9
	goto aV
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto V
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	W = 174
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		s = b
		t = W
		goto d
	}
	eU = 0
	eV = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[119])))
	kb = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[59])))
	kc = m.Env.PyDict_SetItem(m, z, ka, kb)
	a = m.M
	if kc < eU {
		l = b
		n = W
		o = z
		p = eU
		goto c
	}
	eW = 0
	eX = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[104])))
	ke = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[105])))
	kf = m.Env.PyDict_SetItem(m, z, kd, ke)
	a = m.M
	if kf < eW {
		l = b
		n = W
		o = z
		p = eW
		goto c
	}
	bp = 0
	eY = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[92])))
	kh = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[93])))
	ki = m.Env.PyDict_SetItem(m, z, kg, kh)
	a = m.M
	if ki < bp {
		l = b
		n = W
		o = z
		p = bp
		goto c
	}
	aI = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[120])))
	kk = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[78])))
	kl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[32])))
	km = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	X = Fn6560(m, aI+767856, 1, kj, kk, kl, km)
	a = m.M
	if X == 0 {
		l = b
		n = W
		o = z
		p = bp
		goto c
	}
	kn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = z
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	if aJ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = eZ
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = X
	Y = Fn6561(m, kp, j+52, -2147483647)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if Y == 0 {
		A = b
		B = W
		C = eZ
		goto f
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G9
	ks = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[123])))
	if kq != kr {
		goto aX
	}
	kt = m.Env.PyDict_SetItem(m, b, e2, Y)
	a = m.M
	e3 = kt
aY:
	e4 = 0
	if e4 <= e3 {
		goto aZ
	}
	g = b
	c = W
	d = Y
	e = e4
	f = 0
	goto a
aX:
	ku = m.Env.PyObject_SetItem(m, b, e2, Y)
	a = m.M
	e3 = ku
	goto aY
aZ:
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e6
	if e6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	e7 = 15
	e8 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[77])))
	kw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[35])))
	Z = Fn6562(m, kv, kw, b)
	a = m.M
	if Z == 0 {
		s = b
		t = e7
		goto d
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	e9 = 0
	fa = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[32])))
	kz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[77])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, Z)
	a = m.M
	if !(e9 <= kA) {
		g = b
		c = e7
		d = Z
		e = e9
		f = 0
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fb {
		goto Y
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fc
	if fc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto Z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Z:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto e
	}
	ff = 0
	fg = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[32])))
	kC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[124])))
	kD = m.Env.PyDict_SetItem(m, kB, kC, an)
	a = m.M
	if !(ff <= kD) {
		A = an
		B = 1
		C = ff
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fh {
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fi
	if fi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
ae:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL != 0 {
		goto g
	}
	kM = m.G1
	kN = m.G3
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	m.Env.PyErr_SetString(m, kO, kM+14396)
	a = m.M
	goto g
ag:
	fC = 0
	goto ah
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, fY, b, R, aH, aI, bF, aJ, bG, aK, bH, aL, bI, aM, bJ, aN int32
	var bK, aO, bL, aP, bM, aQ, bN, aR, bO, aS, bP, fZ, f0, f1, f2, aT int32
	var bQ, f3, f4, bR, f5, f6, f7, f8, bS, f9, ga, gb, gc, aU, bT, gd int32
	var ge, bU, gf, gg, gh, gi, bV, gj, gk, gl, gm, bW, gn, gp, bX, gq int32
	var aq, bY, ar, bZ, gr, b0, gs, b1, as, gt, aV, gu, aW, b2, aX, b3 int32
	var aY, b4, aZ, b5, a0, b6, a1, b7, a2, b8, a3, b9, a4, ca, a5, cb int32
	var a6, cc, gv, gw, a7, cd, gx, gy, ce, gz, gA, gB, gC, cf, gD, gE int32
	var gF, gG, a8, cg, gH, gI, ch, gJ, gK, gL, gM, ci, gN, gO, gP, gQ int32
	var cj, gR, gS, ck, gT, at, cl, a9, cm, gU, cn, gV, co, ab, gW, cp int32
	var cq, gX, gY, gZ, o, r, cr, ac, ad, cs, ct, au, cu, g0, d, ba int32
	var g1, bb, g2, ae, cv, cw, g3, g4, g5, cx, s, g6, cy, g7, cz, g8 int32
	var g9, p, bc, cA, cB, cC, cD, ha, hb, c, cE, bd, cF, cG, cH, cI int32
	var hc, hd, cJ, cK, cL, cM, he, hf, hg, hh, x, cN, hi, hj, hk, cO int32
	var cP, hl, cQ, hm, be, hn, af, cR, cS, ho, hp, hq, cT, H, cU, cV int32
	var cW, cX, hr, bf, hs, ag, cY, cZ, ht, hu, hv, c0, t, hw, hx, bg int32
	var bh, c1, c2, c3, c4, c5, S, c6, I, hy, hz, J, c7, K, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, hA, hB, hC, hD, y int32
	var dl, dm, hE, hF, hG, dn, do, dp, dq, dr, ds, dt, du, hH, hI, hJ int32
	var hK, z, dv, hL, hM, hN, dw, dx, dy, hO, dz, dA, dB, dC, hP, hQ int32
	var hR, hS, A, dD, hT, hU, hV, dE, dF, hW, dG, dH, dI, dJ, hX, hY int32
	var hZ, h0, B, dK, h1, h2, h3, dL, dM, h4, h5, h6, h7, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, h8, h9, ia, ib, C, dV, ic, id, ie, ig, dW int32
	var dX, ih, ii, ij, ik, dY, dZ, d0, d1, d2, d3, d4, il, im, in, io int32
	var D, d5, ip, iq, ir, is, d6, d7, it, iu, iv, d8, bi, iw, ix, i int32
	var d9, ea, eb, bj, iy, iz, ec, ed, iA, iB, ee, ef, iC, iD, eg, eh int32
	var ei, iE, iF, ej, iG, iH, ek, el, em, en, eo, ep, eq, iI, iJ, iK int32
	var iL, E, er, iM, iN, iO, es, et, iP, iQ, iR, iS, eu, ev, ew, ex int32
	var iT, bk, iU, ah, ey, ez, iV, iW, iX, eA, u, iY, eB, iZ, eC, i0 int32
	var i1, F, eD, eE, eF, bl, i2, i3, v, i4, i5, i6, i7, i8, bm, eG int32
	var eH, eI, eJ, eK, bn, i9, ja, av, jb, jc, ai, aj, eL, eM, eN, eO int32
	var eP, eQ, jd, je, jf, jg, G, eR, jh, ji, jj, jk, eS, eT, eU, eV int32
	var jl, L, eW, jm, jn, q, eX, eY, eZ, e0, e1, e2, bo, jo, jp, h int32
	var e3, bp, e4, e5, e6, jq, e7, jr, e8, js, jt, g, e9, fa, ju, jv int32
	var bq, br, fb, fc, fd, j, jw, bs, fe, jx, jy, ff, jz, jA, fg, aw int32
	var fh, jB, jC, jD, jE, ax, fi, fj, fk, fl, fm, fn, fo, fp, fq, bt int32
	var bu, bv, fr, e, f, fs, k, l, n, T, U, V, W, bw, ft, fu int32
	var ak, al, am, an, fv, fw, fx, fy, fz, fA, fB, fC, fD, ay, bx, by int32
	var bz, bA, fE, fF, az, aA, aB, aC, aD, fG, fH, N, O, X, w, fI int32
	var fJ, fK, bB, Y, Z, aa, fL, fM, P, Q, fN, fO, ao, bC, aE, fP int32
	var fQ, fR, fS, aF, jF, jG, jH, bD, aG, fT, fU, fV, fW, fX int32
	var ap, jI, jJ, jK, jL, jM, jN int64
	_, _, _ = gW, gZ, jH
	bE = 0
	fY = m.G0
	b = fY - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	R = m.G1
	jI = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jN
	if l3 == bE {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto r
	}
	if aH == 0 {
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
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	case 10:
		goto N
	case 11:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 60295
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 21592
	gW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a1
	}
	cp = ab + 4913
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	if l2 < 2 {
		goto a3
	}
	cq = 11
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ab+102398, b)
	a = m.M
r:
	bD = 0
a5:
	aG = *(*int32)(unsafe.Add(a, uint32(b+112+bD)))
	if aG == 0 {
		goto s
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fT {
		goto s
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	if fU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	fV = bD + 4
	if fV != 44 {
		bD = fV
		goto a5
	}
	fW = m.G1
	Fn7741(m, fW+60266, 92, fW+1683)
	a = m.M
	fX = 0
a6:
	m.G0 = b + 160
	return fX
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 60295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 21592
	jF = m.G15
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, aF+102398, b+32)
	a = m.M
	goto r
d:
	cr = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+132))
	au = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[134])))
	bb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[135])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bb, g2)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		s = ae
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	s = ae
P:
	g6 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[136])))
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if cz == 0 {
		goto a8
	}
	g8 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, s, cy)
	a = m.M
	p = g8
a9:
	if p != 0 {
		goto ba
	}
	bc = 0
	az = s
	aA = bc
	aB = bc
	aC = 105
	aD = bc
bb:
	fG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fG {
		N = aA
		O = aB
		X = aC
		w = aD
		goto e
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fH
	if fH != 0 {
		N = aA
		O = aB
		X = aC
		w = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	N = aA
	O = aB
	X = aC
	w = aD
e:
	if w == 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fI {
		goto t
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fJ
	if fJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	fK = m.G1
	Fn7741(m, fK+60266, X, fK+1683)
	a = m.M
	bB = 0
	if N == bB {
		P = O
		Q = bB
		goto u
	}
	Y = N
	Z = O
	aa = bB
v:
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fL {
		P = Z
		Q = aa
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fM
	if fM != 0 {
		P = Z
		Q = aa
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = Z
	Q = aa
u:
	if P == 0 {
		ao = Q
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fN {
		ao = Q
		goto g
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fO
	if fO != 0 {
		ao = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ao = Q
g:
	bC = 0
bc:
	aE = *(*int32)(unsafe.Add(a, uint32(b+112+bC)))
	if aE == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		goto w
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	fR = bC + 4
	if fR != 44 {
		bC = fR
		goto bc
	}
	fX = ao
	goto a6
C:
	switch l2 + -2 {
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
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto bd
	default:
		goto a0
	}
D:
	fZ = m.G1
	f0 = Fn7951(m, l3, l1+l2<<2, b+64, b+112, l2, aH, fZ+60295)
	a = m.M
	if f0 < 0 {
		goto r
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f1 != 0 {
		goto be
	}
	f2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[131])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
be:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if f3 != 0 {
		goto bg
	}
	f4 = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < bR {
		goto bh
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = bR + 1
bh:
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f6
bg:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if f7 != 0 {
		goto bi
	}
	f8 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < bS {
		goto bj
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = bS + 1
bj:
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ga
bi:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gb != 0 {
		goto bk
	}
	gc = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[132])))
	bT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bT {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bT + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
bk:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gd != 0 {
		goto bm
	}
	ge = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bU {
		goto bn
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = bU + 1
bn:
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gg
bm:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gh != 0 {
		goto bo
	}
	gi = m.G24
	bV = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < bV {
		goto bp
	}
	gj = m.G24
	*(*int32)(unsafe.Add(a, uint32(gj))) = bV + 1
bp:
	gk = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gk
bo:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gl != 0 {
		goto bq
	}
	gm = m.G24
	bW = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < bW {
		goto br
	}
	gn = m.G24
	*(*int32)(unsafe.Add(a, uint32(gn))) = bW + 1
br:
	gp = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gp
bq:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bX != 0 {
		ar = bX
		goto bs
	}
	gq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[133])))
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ar = aq
bs:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bZ != 0 {
		as = bZ
		goto bu
	}
	gr = m.G24
	b0 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < b0 {
		goto bv
	}
	gs = m.G24
	*(*int32)(unsafe.Add(a, uint32(gs))) = b0 + 1
bv:
	b1 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	as = b1
bu:
	if 1 < uint32(l2) {
		o = ar
		r = as
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gt == 0 {
		fS = l2
		goto O
	}
	aV = l2 + 1
	if aV == 2 {
		o = ar
		r = as
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b+112+aV<<2)))
	if gu == 0 {
		fS = aV
		goto O
	}
	o = ar
	r = as
	goto d
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	goto D
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	goto E
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bN {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bN + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	goto F
H:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	goto G
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	goto H
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bK {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bK + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	goto I
K:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bJ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bJ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	goto J
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	goto K
M:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bH {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	goto L
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bG {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bG + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	goto M
aZ:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bF + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	goto N
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cb {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cb + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cc {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cc + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	gv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gv != 0 {
		goto bJ
	}
	gw = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[131])))
	cd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cd {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cd + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
bJ:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gx != 0 {
		goto bL
	}
	gy = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ce {
		goto bM
	}
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz))) = ce + 1
bM:
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gA
bL:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gB != 0 {
		goto bN
	}
	gC = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cf {
		goto bO
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = cf + 1
bO:
	gE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gE
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gF != 0 {
		goto bP
	}
	gG = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[132])))
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cg {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
bP:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gH != 0 {
		goto bR
	}
	gI = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < ch {
		goto bS
	}
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gJ))) = ch + 1
bS:
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gK
bR:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gL != 0 {
		goto bT
	}
	gM = m.G24
	ci = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < ci {
		goto bU
	}
	gN = m.G24
	*(*int32)(unsafe.Add(a, uint32(gN))) = ci + 1
bU:
	gO = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gO
bT:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gP != 0 {
		goto bV
	}
	gQ = m.G24
	cj = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < cj {
		goto bW
	}
	gR = m.G24
	*(*int32)(unsafe.Add(a, uint32(gR))) = cj + 1
bW:
	gS = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gS
bV:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck != 0 {
		a9 = ck
		goto bX
	}
	gT = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[133])))
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cl + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	a9 = at
bX:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm != 0 {
		o = a9
		r = cm
		goto d
	}
	gU = m.G24
	cn = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < cn {
		goto bZ
	}
	gV = m.G24
	*(*int32)(unsafe.Add(a, uint32(gV))) = cn + 1
bZ:
	co = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	o = a9
	r = co
	goto d
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ca {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ca + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	goto Q
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	goto R
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b8 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b8 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	goto S
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b7 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b7 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a1
	goto T
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b6 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b6 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	goto U
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b5 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	goto V
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b4 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b4 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	goto W
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b3 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b3 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	goto X
bd:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b2 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	goto Y
a1:
	cp = ab + 5666
	goto a2
a3:
	cq = 2
	goto a4
Z:
	fE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fE {
		goto aa
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF
	if fF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aa:
	if bx == 0 {
		N = c
		O = by
		X = bz
		w = bA
		goto e
	}
	az = bx
	aA = c
	aB = by
	aC = bz
	aD = bA
	goto bb
ab:
	ay = fz
	bx = fA
	by = fB
	bz = fC
	bA = fD
	goto Z
ac:
	fz = fv
	fA = 0
	fB = fw
	fC = fx
	fD = fy
	goto ab
h:
	if ak != 0 {
		fv = ak
		fw = al
		fx = am
		fy = an
		goto ac
	}
	N = c
	O = al
	X = am
	w = an
	goto e
i:
	bw = 0
	ft = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ft {
		ak = U
		al = V
		am = W
		an = bw
		goto h
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fu
	if fu != 0 {
		ak = U
		al = V
		am = W
		an = bw
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ak = U
	al = V
	am = W
	an = bw
	goto h
b:
	T = k
	U = l
	V = 0
	W = n
	goto i
a:
	fs = m.G1
	Fn7741(m, fs+60266, e, fs+1683)
	a = m.M
	Y = c
	Z = f
	aa = cI
	goto v
ad:
	e = 110
	f = 0
	goto a
ae:
	e = 111
	f = 0
	goto a
af:
	if dQ == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+52))
	dT = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	if dT == 0 {
		goto ag
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU == 0 {
		goto ag
	}
	h8 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	C = h8
ah:
	if C != 0 {
		goto b9
	}
	e = 119
	f = 0
	goto a
x:
	dP = m.G1
	Fn7741(m, dP+60266, 105, dP+1683)
	a = m.M
	ao = 0
	goto g
a7:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto ca
	}
	g3 = m.G17
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, cw, g4)
	a = m.M
	if g5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	cx = Fn7748(m, bb)
	a = m.M
	if cx == 0 {
		goto x
	}
	s = cx
	goto P
a8:
	g9 = m.Env.PyObject_GetAttr(m, s, cy)
	a = m.M
	p = g9
	goto a9
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto ai
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cC + 1
cb:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = m.Env.PyObject_VectorcallMethod(m, hb, b+64, int32(-2147483647), cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cE {
		goto y
	}
	bd = cE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		cG = bd
		goto cc
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF
cc:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if c == 0 {
		goto x
	}
	cI = 0
	hc = m.Env.PyObject_SetItem(m, c, d, g0)
	a = m.M
	if !(cI <= hc) {
		e = 106
		f = 0
		goto a
	}
	hd = m.G5
	if cu == hd {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)+56))
	if cL == 0 {
		goto aj
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if cM == 0 {
		goto aj
	}
	he = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	x = he
ak:
	if x != 0 {
		goto cd
	}
	e = 108
	f = 0
	goto a
k:
	hl = m.G5
	if au == hl {
		goto c
	}
	cQ = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	be = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[138])))
	hn = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hm, be, hn)
	a = m.M
	if af == 0 {
		goto ce
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		H = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cR + 1
	H = af
al:
	cU = m.Env.PyObject_IsInstance(m, au, H)
	a = m.M
	if cU != -1 {
		goto cf
	}
	k = H
	l = 0
	n = 110
	goto b
aj:
	if cK == 0 {
		goto cg
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if hf != 0 {
		hg = Fn7749(m, c, d)
		a = m.M
		x = hg
		goto ak
	}
cg:
	hh = Fn7750(m, c, d)
	a = m.M
	x = hh
	goto ak
cd:
	cN = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[139])))
	hk = m.Env.PyObject_SetItem(m, x, hj, cu)
	a = m.M
	if !(cN <= hk) {
		k = x
		l = cN
		n = 108
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto k
c:
	hO = m.G5
	if ct == hO {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+52))
	dB = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dB == 0 {
		goto am
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if dC == 0 {
		goto am
	}
	hP = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	A = hP
an:
	if A != 0 {
		goto ch
	}
	e = 115
	f = 0
	goto a
ce:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ci
	}
	ho = m.G17
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cS, hp)
	a = m.M
	if hq == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cT = Fn7748(m, be)
	a = m.M
	if cT == 0 {
		goto ad
	}
	H = cT
	goto al
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	if cU == 0 {
		goto cj
	}
	cX = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[134])))
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[140])))
	hs = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bf, hs)
	a = m.M
	if ag == 0 {
		goto ck
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		t = ag
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY + 1
	t = ag
ap:
	hw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hx = m.G28
	if hw == hx {
		goto cl
	}
	c5 = b + 68
	S = t
	c6 = -2147483647
	I = 0
cm:
	hy = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	hz = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[141])))
	if J == 0 {
		df = S
		dg = I
		goto cn
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c7 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c7 + 1
co:
	K = m.Env.PyObject_Vectorcall(m, S, c5, c6, J)
	a = m.M
	if I == 0 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c8 {
		goto z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c9
	if c9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto ar
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	if K != 0 {
		goto cp
	}
	de = 0
	df = de
	dg = de
cn:
	ak = df
	al = 0
	am = 111
	an = dg
	goto h
as:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto c
cj:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+56))
	if dt == 0 {
		goto at
	}
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du == 0 {
		goto at
	}
	hH = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	z = hH
au:
	if z != 0 {
		goto cq
	}
	e = 113
	f = 0
	goto a
ck:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto cr
	}
	ht = m.G17
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cZ, hu)
	a = m.M
	if hv == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	c0 = Fn7748(m, bf)
	a = m.M
	if c0 == 0 {
		goto ae
	}
	t = c0
	goto ap
cl:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c1 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c1 + 1
cs:
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
ct:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto av
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	c5 = b + 64
	S = bg
	c6 = 2
	I = bh
	goto cm
cp:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if dj == 0 {
		goto aw
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if dk == 0 {
		goto aw
	}
	hA = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	y = hA
ax:
	dl = 111
	if y != 0 {
		goto cu
	}
	k = K
	l = 0
	n = dl
	goto b
aw:
	if di == 0 {
		goto cv
	}
	hB = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if hB != 0 {
		hC = Fn7749(m, c, d)
		a = m.M
		y = hC
		goto ax
	}
cv:
	hD = Fn7750(m, c, d)
	a = m.M
	y = hD
	goto ax
cu:
	dm = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[142])))
	hG = m.Env.PyObject_SetItem(m, y, hF, K)
	a = m.M
	if hG < dm {
		T = K
		U = y
		V = dm
		W = dl
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto ay
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq == 0 {
		dy = K
		goto as
	}
	goto c
at:
	if ds == 0 {
		goto cw
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if hI != 0 {
		hJ = Fn7749(m, c, d)
		a = m.M
		z = hJ
		goto au
	}
cw:
	hK = Fn7750(m, c, d)
	a = m.M
	z = hK
	goto au
cq:
	dv = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[142])))
	hN = m.Env.PyObject_SetItem(m, z, hM, au)
	a = m.M
	if !(dv <= hN) {
		k = z
		l = dv
		n = 113
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto c
	}
	dy = z
	goto as
l:
	hW = m.G5
	if cs == hW {
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto az
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto az
	}
	hX = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	B = hX
aA:
	if B != 0 {
		goto cx
	}
	e = 117
	f = 0
	goto a
am:
	if dA == 0 {
		goto cy
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if hQ != 0 {
		hR = Fn7749(m, c, d)
		a = m.M
		A = hR
		goto an
	}
cy:
	hS = Fn7750(m, c, d)
	a = m.M
	A = hS
	goto an
ch:
	dD = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[143])))
	hV = m.Env.PyObject_SetItem(m, A, hU, ct)
	a = m.M
	if !(dD <= hV) {
		k = A
		l = dD
		n = 115
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto l
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto l
m:
	h4 = m.G23
	if ad == h4 {
		goto aB
	}
	h5 = m.G24
	if ad == h5 {
		goto aB
	}
	h6 = m.G5
	if ad != h6 {
		goto cz
	}
aB:
	h7 = m.G23
	dQ = base.B2i32(ad == h7)
	goto af
az:
	if dH == 0 {
		goto cA
	}
	hY = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if hY != 0 {
		hZ = Fn7749(m, c, d)
		a = m.M
		B = hZ
		goto aA
	}
cA:
	h0 = Fn7750(m, c, d)
	a = m.M
	B = h0
	goto aA
cx:
	dK = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[144])))
	h3 = m.Env.PyObject_SetItem(m, B, h2, cs)
	a = m.M
	if !(dK <= h3) {
		k = B
		l = dK
		n = 117
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto m
cz:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if dN <= dO {
		dQ = dO
		goto af
	}
	e = 118
	f = dN
	goto a
j:
	ih = m.G23
	if ac == ih {
		goto aC
	}
	ii = m.G24
	if ac == ii {
		goto aC
	}
	ij = m.G5
	if ac != ij {
		goto cB
	}
aC:
	ik = m.G23
	d0 = base.B2i32(ac == ik)
cC:
	if d0 == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if d3 == 0 {
		goto aD
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto aD
	}
	il = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	D = il
aE:
	if D != 0 {
		goto cD
	}
	e = 121
	f = 0
	goto a
ag:
	if dS == 0 {
		goto cE
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	if h9 != 0 {
		ia = Fn7749(m, c, d)
		a = m.M
		C = ia
		goto ah
	}
cE:
	ib = Fn7750(m, c, d)
	a = m.M
	C = ib
	goto ah
b9:
	dV = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[145])))
	ie = m.G23
	ig = m.Env.PyObject_SetItem(m, C, id, ie)
	a = m.M
	if !(dV <= ig) {
		k = C
		l = dV
		n = 119
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto j
cB:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto cC
	}
	e = 120
	f = dY
	goto a
n:
	it = m.G5
	if o == it {
		goto o
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[146])))
	if iv == 0 {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d8 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d8 + 1
cF:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	i = m.Env.PyObject_VectorcallMethod(m, ix, b+64, int32(-2147483647), bi)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	if i == 0 {
		ek = bi
		goto cG
	}
	eb = 0
	bj = 123
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[148])))
	ec = Fn7973(m, i, iz)
	a = m.M
	if ec < eb {
		k = i
		l = eb
		n = bj
		goto b
	}
	if ec != 0 {
		goto aG
	}
	ed = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[133])))
	ee = Fn7973(m, i, iB)
	a = m.M
	if ee < ed {
		k = i
		l = ed
		n = bj
		goto b
	}
	if ee != 0 {
		goto aG
	}
	ef = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[149])))
	eg = Fn7973(m, i, iD)
	a = m.M
	if eg < ef {
		k = i
		l = ef
		n = bj
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto aH
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if eg != 0 {
		goto f
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[150])))
	ej = 0
	iG = m.G44
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	Fn7777(m, iH, iF, ej)
	a = m.M
	ek = ej
cG:
	e = 123
	f = ek
	goto a
aD:
	if d2 == 0 {
		goto cH
	}
	im = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if im != 0 {
		in = Fn7749(m, c, d)
		a = m.M
		D = in
		goto aE
	}
cH:
	io = Fn7750(m, c, d)
	a = m.M
	D = io
	goto aE
cD:
	d5 = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[151])))
	ir = m.G23
	is = m.Env.PyObject_SetItem(m, D, iq, ir)
	a = m.M
	if !(d5 <= is) {
		k = D
		l = d5
		n = 121
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto n
o:
	iP = m.G23
	if r == iP {
		goto aI
	}
	iQ = m.G24
	if r == iQ {
		goto aI
	}
	iR = m.G5
	if r != iR {
		goto cI
	}
aI:
	iS = m.G23
	ew = base.B2i32(r == iS)
cJ:
	if ew == 0 {
		goto p
	}
	ex = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[134])))
	bk = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[152])))
	iU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, iT, bk, iU)
	a = m.M
	if ah == 0 {
		goto cK
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ey {
		u = ah
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ey + 1
	u = ah
aJ:
	iY = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[153])))
	iZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eC == 0 {
		goto cL
	}
	i0 = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, u, eB)
	a = m.M
	F = i0
cM:
	if F != 0 {
		goto cN
	}
	k = u
	l = 0
	n = 130
	goto b
f:
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+52))
	ep = *(*int32)(unsafe.Add(a, uint32(en)+56))
	if ep == 0 {
		goto aK
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if eq == 0 {
		goto aK
	}
	iI = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	E = iI
aL:
	if E != 0 {
		goto cO
	}
	e = 128
	f = 0
	goto a
aG:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
aK:
	if eo == 0 {
		goto cP
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if iJ != 0 {
		iK = Fn7749(m, c, d)
		a = m.M
		E = iK
		goto aL
	}
cP:
	iL = Fn7750(m, c, d)
	a = m.M
	E = iL
	goto aL
cO:
	er = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[154])))
	iO = m.Env.PyObject_SetItem(m, E, iN, o)
	a = m.M
	if !(er <= iO) {
		k = E
		l = er
		n = 128
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto o
cI:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eu <= ev {
		ew = ev
		goto cJ
	}
	e = 129
	f = eu
	goto a
aM:
	e = 130
	f = 0
	goto a
A:
	fr = 0
	ay = bt
	bx = bu
	by = fr
	bz = bv
	bA = fr
	goto Z
p:
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eV = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jl
	L = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[155])))
	if L == 0 {
		e1 = c
		goto cR
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eW + 1
cS:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[156])))
	q = m.Env.PyObject_VectorcallMethod(m, jn, b+64, int32(-2147483647), L)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aN
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto aO
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	if q != 0 {
		goto cT
	}
	e1 = 0
cR:
	N = c
	O = 0
	X = 134
	w = e1
	goto e
cK:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto cU
	}
	iV = m.G17
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, ez, iW)
	a = m.M
	if iX == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eA = Fn7748(m, bk)
	a = m.M
	if eA == 0 {
		goto aM
	}
	u = eA
	goto aJ
cL:
	i1 = m.Env.PyObject_GetAttr(m, u, eB)
	a = m.M
	F = i1
	goto cM
cN:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto aP
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	eF = 130
	bl = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[157])))
	v = m.Env.PyObject_RichCompare(m, F, i3, bl)
	a = m.M
	if v == bl {
		bt = F
		bu = bl
		bv = eF
		goto A
	}
	i4 = m.G23
	if v == i4 {
		goto aQ
	}
	i5 = m.G24
	if v == i5 {
		goto aQ
	}
	i6 = m.G5
	if v != i6 {
		goto cV
	}
aQ:
	i7 = m.G23
	bm = base.B2i32(v == i7)
cW:
	eG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eG {
		goto aR
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eH
	if eH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aR:
	eI = 0
	if bm < eI {
		bt = F
		bu = eI
		bv = eF
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto aS
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	if bm == 0 {
		goto cX
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ja
	av = 131
	jb = m.G35
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	ai = Fn7732(m, jc, b+68, -2147483647)
	a = m.M
	if ai == bn {
		e = av
		f = bn
		goto a
	}
	aj = 0
	Fn7777(m, ai, aj, aj)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eL {
		e = av
		f = aj
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM
	if eM != 0 {
		e = av
		f = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = av
	f = aj
	goto a
cV:
	i8 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bm = i8
	goto cW
cX:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+56))
	if eP == 0 {
		goto aT
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if eQ == 0 {
		goto aT
	}
	jd = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	G = jd
aU:
	if G != 0 {
		goto cY
	}
	e = 132
	f = 0
	goto a
aT:
	if eO == 0 {
		goto cZ
	}
	je = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	if je != 0 {
		jf = Fn7749(m, c, d)
		a = m.M
		G = jf
		goto aU
	}
cZ:
	jg = Fn7750(m, c, d)
	a = m.M
	G = jg
	goto aU
cY:
	eR = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[159])))
	jj = m.G23
	jk = m.Env.PyObject_SetItem(m, G, ji, jj)
	a = m.M
	if !(eR <= jk) {
		bt = G
		bu = eR
		bv = 132
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto p
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eT
	if eT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto p
cT:
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e2 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e2 + 1
c0:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	h = m.Env.PyObject_VectorcallMethod(m, jp, b+64, int32(-2147483647), bo)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto B
	}
	bp = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		e5 = bp
		goto c1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e4 {
		goto B
	}
	e5 = e4
c1:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e6
	if e6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if h == 0 {
		e = 134
		f = bo
		goto a
	}
	jq = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[161])))
	jr = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if e8 == 0 {
		goto c2
	}
	js = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, ba, e7)
	a = m.M
	g = js
c3:
	if g != 0 {
		goto c4
	}
	e = 135
	f = h
	goto a
c2:
	jt = m.Env.PyObject_GetAttr(m, ba, e7)
	a = m.M
	g = jt
	goto c3
c4:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e9 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e9 + 1
c5:
	fa = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bq = 0
	br = m.Env.PyObject_VectorcallMethod(m, jv, b+64, int32(-2147483646), bq)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto aV
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	fd = 135
	if br == 0 {
		fv = g
		fw = h
		fx = fd
		fy = bq
		goto ac
	}
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j == 0 {
		fz = g
		fA = br
		fB = h
		fC = fd
		fD = bq
		goto ab
	}
	jw = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[164])))
	fe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fe {
		ff = bs
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fe + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[164])))
	ff = jy
c6:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ff
	jz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jA = m.G12
	if jz != jA {
		goto c7
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fg <= aw {
		goto aW
	}
	if aw <= fg>>1 {
		goto aW
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fh {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fh + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw + 1
	jB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(jB+aw<<2))) = j
q:
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fk {
		goto aX
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fl
	if fl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	fm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fm {
		goto aY
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fn
	if fn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if fp <= 1073741823 {
		goto c9
	}
	Y = c
	Z = h
	aa = fo
	goto v
c7:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, jE, b+64, int32(-2147483646), int32(0))
	a = m.M
	if ax != 0 {
		goto da
	}
	T = j
	U = g
	V = h
	W = 135
	goto i
aW:
	jC = m.Env.PyList_Append(m, g, j)
	a = m.M
	if 0 <= jC {
		goto q
	}
	T = j
	U = g
	V = h
	W = 135
	goto i
da:
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto q
c9:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	Y = c
	Z = h
	aa = fq
	goto v
}
func Fn8066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, hd, b, cT, bi, cU, bS, cV, bT, cW, bU, cX, he, hf, bV, cY int32
	var bW, cZ, bX, c0, bj, hg, hh, hi, hj, hk, c1, c2, bY, bZ, hl, b0 int32
	var b1, ay, az, hm, hn, ho, hp, c3, k, aA, bk, d, c4, c5, hq, hr int32
	var c6, Q, c7, c8, c9, hs, ht, da, db, dc, dd, de, bl, aB, hu, df int32
	var aL, hv, b2, bm, bn, bo, dg, bp, g, aM, aC, n, p, i, j, f int32
	var e, hw, hx, dh, hy, b3, di, b4, dj, dk, b5, b6, b7, dl, hz, hA int32
	var hB, dm, dn, do, dp, S, V, dq, dr, ds, dt, hC, hD, c, du, dv int32
	var dw, dx, dy, hE, hF, hG, hH, b8, dz, dA, dB, dC, hI, aN, hJ, hK int32
	var hL, hM, aO, b9, dD, dE, hN, dF, hO, hP, hQ, hR, hS, dG, hT, dH int32
	var hU, aP, ca, hV, dI, dJ, dK, hW, hX, bq, aQ, dL, dM, dN, hY, dO int32
	var hZ, dP, h0, h1, Z, aD, h2, dQ, h3, dR, h4, h5, dS, cb, h6, h7 int32
	var h8, h9, dT, cc, dU, dV, A, dW, dX, dY, ia, ib, dZ, d0, br, d1 int32
	var ic, d2, cd, d3, d4, aR, id, ie, ig, ih, ce, d5, d6, d7, ii, ij int32
	var ik, aS, d8, cf, d9, cg, ea, eb, R, ec, ed, ch, il, ci, ac, ee int32
	var ef, eg, eh, ei, ej, im, ek, el, in, io, ip, iq, ir, em, en, eo int32
	var B, ep, eq, er, D, es, et, eu, ev, is, it, l, ew, ex, cj, ey int32
	var ez, eA, eB, eC, eD, iu, iv, h, eE, eF, ck, eG, eH, eI, eJ, aT int32
	var iw, cl, an, ix, eK, cm, eL, cn, eM, iy, ao, ap, aq, iz, iA, iB int32
	var eN, iC, eO, eP, eQ, iD, iE, eR, co, iF, iG, eS, cp, o, eT, iH int32
	var iI, eU, iJ, eV, eW, iK, iL, iM, iN, eX, eY, iO, iP, eZ, iQ, e0 int32
	var iR, e1, iS, iT, iU, iV, iW, e2, e3, iX, e4, e5, iY, e6, iZ, e7 int32
	var e8, i0, i1, e9, fa, i2, fb, i3, fc, i4, fd, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, fe, je, jf, jg, ad, cq, C, ff, fg, bs, cr, T int32
	var jh, cs, fh, ji, aU, ct, fi, cu, fj, fk, fl, fm, aV, fn, fo, cv int32
	var cw, cx, jj, jk, cy, fp, jl, jm, jn, jo, cz, jp, jq, aW, fq, bt int32
	var aX, fr, fs, cA, ft, fu, aY, fv, fw, fx, ar, fy, fz, cB, bu, U int32
	var fA, fB, fC, fD, jr, fE, fF, fG, js, jt, ju, jv, fH, fI, fJ, jw int32
	var jx, fK, cC, W, jy, cD, fL, jz, aZ, cE, fM, cF, fN, fO, fP, fQ int32
	var a0, fR, cG, cH, cI, jA, jB, cJ, fS, jC, jD, jE, jF, cK, fT, jG int32
	var jH, a1, fU, fV, as, fW, fX, fY, jI, jJ, fZ, jK, jL, ae, f0, jM int32
	var jN, f1, aa, aE, cL, f2, f3, f4, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var f5, f6, jW, a2, at, bv, cM, f7, f8, f9, ga, ab, gb, gc, X, gd int32
	var ge, gf, gg, bw, gh, jX, jY, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var bx, au, av, aw, aF, jZ, by, j0, j1, j2, j3, j4, gs, cN, gt, gu int32
	var cO, gv, gw, gx, j5, bz, bA, bB, gy, E, F, G, H, I, J, K int32
	var L, N, O, P, gz, gA, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var q, r, s, t, u, v, w, x, y, z, gB, gC, gD, gE, bd, aG int32
	var af, ag, aH, aI, ax, be, aJ, aK, bC, gF, gG, bD, gH, gI, gJ, gK int32
	var gL, j6, bE, cP, bF, bG, bH, bI, cQ, bJ, bK, gM, ah, ai, Y, aj int32
	var ak, al, am, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bL, gX, gY int32
	var bM, gZ, g0, bN, g1, g2, bf, bO, j7, j8, j9, bP, g3, g4, bQ, g5 int32
	var g6, bR, g7, g8, g9, bg, bh int32
	var ka, kb, kc, kd, ha, hb int64
	var hc, cR, ke, kf float64
	_, _, _, _, _, _ = hi, ih, ik, ip, jd, j9
	cS = 0
	hd = m.G0
	b = hd - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cT = m.G1
	ka = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kb
	if l3 == cS {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto i
	}
	if bi == 0 {
		goto ad
	}
	cU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj + 20321
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj + 21592
	hg = m.G15
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, bj+102398, b+64)
	a = m.M
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bQ == 0 {
		goto u
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g5 {
		goto u
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g6
	if g6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
u:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bR == 0 {
		goto v
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < g7 {
		goto v
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g8
	if g8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
v:
	g9 = m.G1
	Fn7741(m, g9+20288, 583, g9+1683)
	a = m.M
	bg = 0
	bh = b
k:
	m.G0 = bh + 176
	return bg
i:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bP == 0 {
		goto j
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g3 {
		goto j
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g4
	if g4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO + 20321
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO + 21592
	j7 = m.G15
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, bO+102398, b+96)
	a = m.M
	goto i
aY:
	bf = az + 2
	goto g
aZ:
	bf = az + 3
	goto g
a0:
	bf = l2 + bZ
	goto g
l:
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	d = m.Env.PyList_New(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if d != 0 {
		goto a1
	}
	gD = bk
	gE = 585
a2:
	bd = 0
	aG = bd
	af = gD
	ag = b
	aH = bd
	aI = bd
	ax = d
	be = gE
	aJ = bd
	aK = bd
m:
	bC = *(*int32)(unsafe.Add(a, uint32(ag)+168))
	if bC == 0 {
		goto w
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gF {
		goto w
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gG
	if gG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
w:
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+164))
	if bD == 0 {
		goto x
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gH {
		goto x
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gI
	if gI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	if af == 0 {
		goto y
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gJ {
		goto y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gK
	if gK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	gL = m.G1
	Fn7741(m, gL+20288, be, gL+1683)
	a = m.M
	if ax != 0 {
		goto a3
	}
	ah = aG
	ai = 0
	Y = ag
	aj = aH
	ak = aI
	al = aJ
	am = aK
n:
	if ah == 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	if aj == 0 {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto A
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	if ak == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gR {
		goto B
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gS
	if gS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	if al == 0 {
		goto C
	}
	gT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gT {
		goto C
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gU
	if gU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if am == 0 {
		goto D
	}
	gV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gV {
		goto D
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gW
	if gW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+152))
	if bL == 0 {
		goto E
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gX {
		goto E
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gY
	if gY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
E:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)+156))
	if bM == 0 {
		goto F
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gZ {
		goto F
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g0
	if g0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
F:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)+160))
	if bN == 0 {
		bg = ai
		bh = Y
		goto k
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g1 {
		bg = ai
		bh = Y
		goto k
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g2
	if g2 != 0 {
		bg = ai
		bh = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	bg = ai
	bh = Y
	goto k
ag:
	c1 = 3
	c2 = l2 & c1
	if c2 == c1 {
		b1 = l2
		goto a4
	}
	bY = b + 152 + l2<<2
	bZ = 0
a5:
	hl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hl == 0 {
		goto a0
	}
	b0 = bZ + 1
	if c2^b0 != 3 {
		bY = bY + 4
		bZ = b0
		goto a5
	}
	b1 = l2 + b0
a4:
	if uint32(l2) < 3 {
		goto l
	}
	ay = b + 152 + b1<<2
	az = b1
a6:
	hm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if hm == 0 {
		bf = az
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if hn != 0 {
		goto a7
	}
	bf = az + 1
	goto g
aV:
	hj = m.G1
	hk = Fn7951(m, l3, cU, b+128, b+152, l2, bi, hj+20321)
	a = m.M
	if hk < 0 {
		goto i
	}
	goto ag
ad:
	if l2 != 3 {
		goto aX
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cY + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cZ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cZ + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	goto l
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cX {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cX + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	he = m.G1
	hf = Fn7951(m, l3, cU, b+128, b+152, l2, bi, he+20321)
	a = m.M
	if hf < 0 {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto ag
af:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cW + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	goto ae
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cV {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cV + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	goto af
a7:
	ho = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if ho == 0 {
		goto aY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if hp == 0 {
		goto aZ
	}
	c3 = az + 4
	if c3 != 3 {
		ay = ay + 16
		az = c3
		goto a6
	}
	goto l
ah:
	if 1073741823 < cP {
		ah = bE
		ai = bF
		Y = bG
		aj = bH
		ak = bI
		al = bJ
		am = bK
		goto n
	}
	gM = cP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gM
	if gM != 0 {
		ah = bE
		ai = bF
		Y = bG
		aj = bH
		ak = bI
		al = bJ
		am = bK
		goto n
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	ah = bE
	ai = bF
	Y = bG
	aj = bH
	ak = bI
	al = bJ
	am = bK
	goto n
a1:
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c4 + 1
be:
	c5 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aA
	c6 = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hr, b+128, int32(-2147483646), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	if Q == 0 {
		gD = c6
		gE = 587
		goto a2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hs = m.G12
	if c9 == hs {
		goto bf
	}
	ht = m.G29
	if c9 != ht {
		goto bg
	}
bf:
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if da <= 1073741823 {
		goto bh
	}
	bp = 0
	g = Q
	aM = 0
G:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	n = aC
	p = bp
	i = aC
	j = aC
	f = aC
	e = aC
c:
	if aM != 0 {
		goto bi
	}
	hw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hx = m.G12
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hw != hx {
		goto bj
	}
	if dh <= p {
		goto o
	}
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(hy+p<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(b3)))
	if di < 1073741824 {
		dk = di
		b5 = b3
		goto aj
	}
	b6 = b3
ak:
	S = b6
	V = p + 1
bk:
	if n == 0 {
		goto H
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	ds = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ds {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ds + 1
bl:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	c = m.Env.PyObject_VectorcallMethod(m, hD, b+128, int32(-2147483647), dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	if c != 0 {
		goto bm
	}
	bz = S
	bA = dw
	bB = 588
am:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gy == 0 {
		q = bz
		r = bA
		s = b
		t = g
		u = i
		v = j
		w = d
		x = bB
		y = f
		z = e
		goto a
	}
	E = bz
	F = bA
	G = gy
	H = b
	I = g
	J = i
	K = j
	L = d
	N = bB
	O = f
	P = e
b:
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		a3 = E
		a4 = F
		a5 = H
		a6 = I
		a7 = J
		a8 = K
		a9 = L
		ba = N
		bb = O
		bc = P
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		a3 = E
		a4 = F
		a5 = H
		a6 = I
		a7 = J
		a8 = K
		a9 = L
		ba = N
		bb = O
		bc = P
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	a3 = E
	a4 = F
	a5 = H
	a6 = I
	a7 = J
	a8 = K
	a9 = L
	ba = N
	bb = O
	bc = P
I:
	if a6 == 0 {
		aG = a3
		af = a4
		ag = a5
		aH = a7
		aI = a8
		ax = a9
		be = ba
		aJ = bb
		aK = bc
		goto m
	}
	q = a3
	r = a4
	s = a5
	t = a6
	u = a7
	v = a8
	w = a9
	x = ba
	y = bb
	z = bc
a:
	gB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gB {
		aG = q
		af = r
		ag = s
		aH = u
		aI = v
		ax = w
		be = x
		aJ = y
		aK = z
		goto m
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gC
	if gC != 0 {
		aG = q
		af = r
		ag = s
		aH = u
		aI = v
		ax = w
		be = x
		aJ = y
		aK = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aG = q
	af = r
	ag = s
	aH = u
	aI = v
	ax = w
	be = x
	aJ = y
	aK = z
	goto m
an:
	if 1073741823 < b2 {
		bp = bm
		g = bn
		aM = bo
		goto G
	}
	dg = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		bp = bm
		g = bn
		aM = bo
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bp = bm
	g = bn
	aM = bo
	goto G
bg:
	dd = 587
	de = 0
	bl = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if bl != 0 {
		goto bn
	}
	aB = 0
	E = de
	F = aB
	G = Q
	H = b
	I = aB
	J = aB
	K = aB
	L = d
	N = dd
	O = aB
	P = aB
	goto b
bh:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	dc = 0
	b2 = db
	bm = dc
	bn = Q
	bo = dc
	goto an
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	df = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	if df == 0 {
		aL = 0
		E = de
		F = aL
		G = Q
		H = b
		I = bl
		J = aL
		K = aL
		L = d
		N = dd
		O = aL
		P = aL
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(Q)))
	b2 = hv
	bm = -1
	bn = bl
	bo = df
	goto an
bo:
	Fn7999(m, aT, ap, ao, aq)
	a = m.M
	a3 = c
	a4 = 0
	a5 = b
	a6 = g
	a7 = l
	a8 = h
	a9 = d
	ba = au
	bb = av
	bc = aw
	goto I
o:
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if do <= 1073741823 {
		goto bp
	}
	ah = n
	ai = d
	Y = b
	aj = i
	ak = j
	al = f
	am = e
	goto n
bi:
	b7 = m.T0[aM].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	if b7 != 0 {
		S = b7
		V = p
		goto bk
	}
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto o
	}
	hz = m.G30
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = Fn7778(m, dl, hA)
	a = m.M
	if hB != 0 {
		goto bq
	}
	q = n
	r = 0
	s = b
	t = g
	u = i
	v = j
	w = d
	x = 587
	y = f
	z = e
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dk + 1
	b6 = b5
	goto ak
bj:
	if dh <= p {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+16+p<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dj {
		b6 = b4
		goto ak
	}
	dk = dj
	b5 = b4
	goto aj
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bp:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	bE = n
	cP = dp
	bF = d
	bG = b
	bH = i
	bI = j
	cQ = d
	bJ = f
	bK = e
	goto ah
bm:
	dx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hE = m.G23
	if c == hE {
		goto aq
	}
	hF = m.G24
	if c == hF {
		goto aq
	}
	hG = m.G5
	if c != hG {
		goto br
	}
aq:
	hH = m.G23
	dC = base.B2i32(c == hH)
bs:
	if dC == 0 {
		n = c
		p = V
		goto c
	}
	hI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[170])))
	if c == aN {
		n = c
		p = V
		goto c
	}
	hJ = m.G5
	if c == hJ {
		bq = aN
		goto J
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G11
	if hK != hL {
		goto bt
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hM != 1 {
		bq = aN
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = aO & 32
	dD = int32(uint32(aO)>>2) & 7
	if dD == 1 {
		goto bu
	}
	if dD != 2 {
		goto bv
	}
	if b9 == 0 {
		goto bw
	}
	if aO&64 != 0 {
		goto bx
	}
	dE = 28
by:
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(c+dE))))
	aP = hN
p:
	if aP == 45 {
		n = c
		p = V
		goto c
	}
	bq = aN
J:
	aQ = 0
	dL = m.Env.PySequence_Contains(m, c, bq)
	a = m.M
	if aQ <= dL {
		goto bz
	}
	dM = 595
	dN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dN != 0 {
		E = c
		F = aQ
		G = dN
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dM
		O = f
		P = e
		goto b
	}
	q = c
	r = aQ
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dM
	y = f
	z = e
	goto a
br:
	b8 = 0
	dz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if b8 <= dz {
		dC = dz
		goto bs
	}
	dA = 591
	dB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dB != 0 {
		E = c
		F = b8
		G = dB
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dA
		O = f
		P = e
		goto b
	}
	q = c
	r = b8
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dA
	y = f
	z = e
	goto a
bt:
	ca = 0
	hV = m.Env.PyObject_RichCompare(m, c, aN, int32(2))
	a = m.M
	dI = Fn7963(m, hV)
	a = m.M
	if ca <= dI {
		goto bA
	}
	dJ = 591
	dK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dK != 0 {
		E = c
		F = ca
		G = dK
		H = b
		I = g
		J = i
		K = j
		L = d
		N = dJ
		O = f
		P = e
		goto b
	}
	q = c
	r = ca
	s = b
	t = g
	u = i
	v = j
	w = d
	x = dJ
	y = f
	z = e
	goto a
bv:
	if b9 == 0 {
		goto bB
	}
	if aO&64 != 0 {
		goto bC
	}
	dG = 28
bD:
	dH = c + dG
bE:
	hU = *(*int32)(unsafe.Add(a, uint32(dH)))
	aP = hU
	goto p
bw:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(hR))))
	aP = hS
	goto p
bu:
	if b9 == 0 {
		goto bF
	}
	if aO&64 != 0 {
		goto bG
	}
	dF = 28
bH:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c+dF))))
	aP = hO
	goto p
bx:
	dE = 20
	goto by
bF:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	aP = hQ
	goto p
bG:
	dF = 20
	goto bH
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = hT
	goto bE
bC:
	dG = 20
	goto bD
bA:
	if dI != 0 {
		n = c
		p = V
		goto c
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[170])))
	bq = hX
	goto J
bz:
	if dL == 0 {
		n = c
		p = V
		goto c
	}
	hY = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[169])))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dP == 0 {
		goto bI
	}
	h0 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	Z = h0
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	aD = 598
	if Z == 0 {
		bz = c
		bA = aQ
		bB = aD
		goto am
	}
	h2 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[171])))
	h3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(h3)+64))
	if dR == 0 {
		goto bK
	}
	h4 = m.G1
	h5 = m.Env.Py_EnterRecursiveCall(m, h4+10679)
	a = m.M
	if h5 != 0 {
		goto K
	}
	dS = 0
	cb = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, Z, dQ, dS)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb == dS {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cb
	A = cb
bM:
	dW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ia = m.G29
	if dY == ia {
		goto bN
	}
	ib = m.G12
	if dY != ib {
		goto bO
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dZ != 2 {
		aR = dZ
		goto as
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		d2 = d0
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
	ic = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d2 = ic
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = br
	cd = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = d3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	cg = br
at:
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	B = cg
L:
	if i == 0 {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	D = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j == er {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = eu + 1
bR:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	l = m.Env.PyObject_VectorcallMethod(m, it, b+128, int32(-2147483647), ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	if l != 0 {
		goto bS
	}
	ey = 599
	ez = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ez != 0 {
		E = c
		F = cj
		G = ez
		H = b
		I = g
		J = B
		K = D
		L = d
		N = ey
		O = f
		P = e
		goto b
	}
	q = c
	r = cj
	s = b
	t = g
	u = B
	v = D
	w = d
	x = ey
	y = f
	z = e
	goto a
bI:
	h1 = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	Z = h1
	goto bJ
bK:
	cc = m.Env.PyObject_Call(m, Z, dQ, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	if cc != 0 {
		A = cc
		goto bM
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dV != 0 {
		E = c
		F = dU
		G = dV
		H = b
		I = g
		J = i
		K = j
		L = d
		N = aD
		O = f
		P = e
		goto b
	}
	q = c
	r = dU
	s = b
	t = g
	u = i
	v = j
	w = d
	x = aD
	y = f
	z = e
	goto a
K:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dT
	E = c
	F = dT
	G = Z
	H = b
	I = g
	J = i
	K = j
	L = d
	N = 598
	O = f
	P = e
	goto b
bL:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 != 0 {
		goto K
	}
	h7 = m.G1
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.Env.PyErr_SetString(m, h9, h7+42561)
	a = m.M
	goto K
bO:
	R = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if R == 0 {
		bz = c
		bA = aQ
		bB = aD
		goto am
	}
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	il = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(il)+112))
	ac = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ac
	if ac == ch {
		ef = ch
		goto bT
	}
	ee = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ee
	if ee != 0 {
		goto bU
	}
	ef = 1
bT:
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto ax
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	ei = 0
	ej = 598
	im = Fn7958(m)
	a = m.M
	if im != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ef
	ek = m.G1
	if ac != 0 {
		goto bW
	}
	el = 21592
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek + el
	in = m.G35
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, ek+44210, b+48)
	a = m.M
bV:
	if ac != 0 {
		E = c
		F = ei
		G = ac
		H = b
		I = g
		J = i
		K = j
		L = d
		N = ej
		O = f
		P = e
		goto b
	}
	q = c
	r = ei
	s = b
	t = g
	u = i
	v = j
	w = d
	x = ej
	y = f
	z = e
	goto a
bY:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d8 + 1
bZ:
	cf = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		cg = aS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
	cg = aS
	goto at
as:
	if aR < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	id = m.G1
	ie = m.G35
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+102482, b+16)
	a = m.M
	q = c
	r = 0
	s = b
	t = g
	u = i
	v = j
	w = d
	x = 598
	y = f
	z = e
	goto a
bN:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if d4 == 2 {
		goto bY
	}
	aR = d4
	goto as
b0:
	ce = 0
	d5 = 598
	if aR < ce {
		q = c
		r = ce
		s = b
		t = g
		u = i
		v = j
		w = d
		x = d5
		y = f
		z = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	d6 = m.G1
	if aR == 1 {
		goto b1
	}
	d7 = 21592
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6 + d7
	ii = m.G35
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, d6+44210, b+32)
	a = m.M
	q = c
	r = ce
	s = b
	t = g
	u = i
	v = j
	w = d
	x = d5
	y = f
	z = e
	goto a
b1:
	d7 = 102944
	goto b2
bU:
	iq = m.T0[ci].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	ir = Fn7969(m, iq)
	a = m.M
	if 0 <= ir {
		goto b3
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if em != 0 {
		E = c
		F = R
		G = em
		H = b
		I = g
		J = i
		K = j
		L = d
		N = aD
		O = f
		P = e
		goto b
	}
	q = c
	r = R
	s = b
	t = g
	u = i
	v = j
	w = d
	x = aD
	y = f
	z = e
	goto a
bW:
	el = 102944
	goto bX
b3:
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		B = ac
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eo
	if eo != 0 {
		B = ac
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = ac
	goto L
bS:
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eC + 1
b4:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	h = m.Env.PyObject_VectorcallMethod(m, iv, b+128, int32(-2147483647), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	if h != 0 {
		goto b5
	}
	eG = 600
	eH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eH != 0 {
		E = c
		F = ck
		G = eH
		H = b
		I = g
		J = l
		K = D
		L = d
		N = eG
		O = f
		P = e
		goto b
	}
	q = c
	r = ck
	s = b
	t = g
	u = l
	v = D
	w = d
	x = eG
	y = f
	z = e
	goto a
b5:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto aA
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	cl = iw
b6:
	an = *(*int32)(unsafe.Add(a, uint32(cl)))
	if an == 0 {
		goto b7
	}
	ix = m.G5
	if an != ix {
		goto b8
	}
b7:
	eK = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if eK != 0 {
		cl = eK
		goto b6
	}
	cm = 0
	ao = cm
	ap = cm
	aq = cm
b9:
	iz = m.G5
	iA = m.G24
	iB = m.G23
	eN = base.B2i32(l == iB) | (base.B2i32(l == iA) | base.B2i32(l == iz))
	if eN != 1 {
		goto ca
	}
	iC = m.G23
	eQ = base.B2i32(l == iC)
cb:
	if eQ == 0 {
		goto cc
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iE = m.G25
	if iD != iE {
		goto cd
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		bu = l
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eR + 1
	bu = l
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	U = bu
O:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	if f == fA {
		goto P
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fB {
		goto P
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fC
	if fC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	if eN == fD {
		goto ce
	}
	jr = m.G23
	fG = base.B2i32(l == jr)
cf:
	if fG == 0 {
		goto Q
	}
	js = m.G23
	if h == js {
		goto aC
	}
	jt = m.G24
	if h == jt {
		goto aC
	}
	ju = m.G5
	if h != ju {
		goto cg
	}
aC:
	jv = m.G23
	fJ = base.B2i32(h == jv)
ch:
	if fJ == 0 {
		goto Q
	}
	jw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jx = m.G25
	if jw != jx {
		goto ci
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fK + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	W = h
ck:
	jy = m.G5
	if W == jy {
		goto aD
	}
	cD = 0
	if W == k {
		as = cD
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jz = m.G25
	if fL != jz {
		goto cl
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aZ != cE {
		goto cm
	}
	a0 = int32(uint32(aZ) >> 3)
cn:
	if a0 == 0 {
		as = cD
		goto d
	}
	if a0 == 1 {
		goto co
	}
	fR = a0 << 2
	cG = a0
	cH = W + fR + 8
	cI = k + 8 + fR
cp:
	jA = *(*int32)(unsafe.Add(a, uint32(cH)))
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = jA - jB
	if uint32(cG) < 2 {
		a1 = cJ
		goto aE
	}
	fS = -4
	if cJ == 0 {
		cG = cG + -1
		cH = cH + fS
		cI = cI + fS
		goto cp
	}
	a1 = cJ
aE:
	if a1 == 0 {
		as = cD
		goto d
	}
	if aZ&2 != 0 {
		goto cq
	}
	fU = a1
cr:
	fV = fU
cs:
	as = int32(uint32(fV) >> 31)
d:
	fW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fW {
		goto aF
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fX
	if fX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	if as == fY {
		goto Q
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = m.G25
	if jI != jJ {
		goto ct
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fZ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[172])))
	aa = h
	aE = jL
cv:
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cL&1 == 0 {
		goto cw
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = f2 + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aE
	bv = aa
	cM = aE
cy:
	f7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f7 {
		goto aG
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f8
	if f8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f9
	ab = cM
cz:
	if e == 0 {
		goto R
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gb {
		goto R
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gc
	if gc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	X = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	gd = 0
	if X == gd {
		goto aH
	}
	ge = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ge {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ge + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = U
	gf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gf {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gf + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = ab
	gg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gg <= bw {
		goto aI
	}
	if bw <= gg>>1 {
		goto aI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gh + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw + 1
	jX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jX+bw<<2))) = X
cD:
	gi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gi {
		goto aJ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gj
	if gj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	if ap == gk {
		goto S
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gl {
		goto S
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gm
	if gm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	if ao == 0 {
		goto T
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gn {
		goto T
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp
	if gp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	if aq == 0 {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gq {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gr
	if gr != 0 {
		n = c
		p = V
		i = l
		j = h
		f = U
		e = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	n = c
	p = V
	i = l
	j = h
	f = U
	e = ab
	goto c
b8:
	eL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eL + 1
cE:
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eM {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eM + 1
cF:
	iy = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	ap = cn
	aq = iy
	goto b9
e:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn7703(m, jZ)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn7703(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	Fn7703(m, aF)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn7703(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	j2 = m.G35
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = Fn7998(m, aT, j3)
	a = m.M
	if j4 == by {
		goto bo
	}
	gs = m.G1
	Fn7741(m, gs+20288, au, gs+1683)
	a = m.M
	Fn7983(m, aT, b+168, b+172, b+164)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gt = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gt {
		goto aK
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gu
	if gu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aL:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gx
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn7703(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gx
	Fn7999(m, aT, ap, ao, aq)
	a = m.M
	n = c
	p = V
	i = l
	j = h
	f = av
	e = aw
	goto c
U:
	au = 603
	av = f
	aw = e
	aF = cB
	goto e
ca:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if eP < eO {
		cB = eO
		goto U
	}
	eQ = eP
	goto cb
V:
	cB = 0
	goto U
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iG = m.G25
	if iF != iG {
		goto cG
	}
	eS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eS {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eS + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	o = h
cI:
	eT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iH = m.G22
	if eT != iH {
		goto cJ
	}
	iI = m.G5
	if o == iI {
		goto cK
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(eU) {
		goto cL
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eV = iJ * (1 - eU&3)
	if eV != 0 {
		goto cM
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if eW < 1073741824 {
		cq = eW
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	C = k
cN:
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto aM
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fg
	if fg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	cr = 603
	T = m.Env.PyLong_FromLong(m, bs)
	a = m.M
	if T == bs {
		au = cr
		av = f
		aw = e
		aF = bs
		goto e
	}
	jh = m.G5
	if T == jh {
		goto aN
	}
	cs = 0
	if T == C {
		aX = cs
		goto q
	}
	fh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ji = m.G25
	if fh != ji {
		goto cO
	}
	aU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aU != ct {
		goto cP
	}
	aV = int32(uint32(aU) >> 3)
cQ:
	if aV == 0 {
		aX = cs
		goto q
	}
	if aV == 1 {
		goto cR
	}
	fn = aV << 2
	fo = 8
	cv = aV
	cw = T + fn + fo
	cx = C + fn + fo
cS:
	jj = *(*int32)(unsafe.Add(a, uint32(cw)))
	jk = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = jj - jk
	if uint32(cv) < 2 {
		aW = cy
		goto aO
	}
	fp = -4
	if cy == 0 {
		cv = cv + -1
		cw = cw + fp
		cx = cx + fp
		goto cS
	}
	aW = cy
aO:
	if aW == 0 {
		aX = cs
		goto q
	}
	if aU&2 != 0 {
		goto cT
	}
	fq = aW
cU:
	bt = fq
Y:
	aX = base.B2i32(0 < bt)
q:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto aP
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aP:
	if aX == 0 {
		goto cV
	}
	cA = 0
	ft = m.Env.PyLong_FromLong(m, cA)
	a = m.M
	if ft == cA {
		au = cr
		av = f
		aw = e
		aF = cA
		goto e
	}
	aY = ft
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	fv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fv {
		goto aR
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fw
	if fw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fx {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx + 1
cW:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	fy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fy {
		U = ar
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fz
	if fz != 0 {
		U = ar
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	U = ar
	goto O
cd:
	co = m.Env.PyNumber_Long(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	if co != 0 {
		bu = co
		goto aB
	}
	goto V
cG:
	cp = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	if cp == 0 {
		goto V
	}
	o = cp
	goto cI
W:
	*(*int32)(unsafe.Add(a, uint32(k))) = cq + 1
	goto X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ad
	if ad == 0 {
		goto V
	}
	C = ad
	goto cN
cX:
	jf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jg = m.Env.PyLong_FromSsize_t(m, jf*(1-e2&3)-e4)
	a = m.M
	ad = jg
	goto f
cY:
	je = m.Env.PyNumber_Subtract(m, k, o)
	a = m.M
	ad = je
	goto f
Z:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fe
	cB = fe
	goto U
cJ:
	iV = m.G25
	if eT != iV {
		goto cY
	}
	iW = m.G5
	if o == iW {
		goto aa
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(e2) {
		goto cZ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(e3) {
		goto aS
	}
	iX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e4 = iX * (1 - e3&3)
	if e4 != 0 {
		goto cX
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= e5 {
		goto X
	}
	cq = e5
	goto W
cK:
	iM = m.G5
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iN)+48))
	if eX == 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if eY == 0 {
		goto r
	}
	iO = m.G42
	iP = m.G5
	eZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, k, iP)
	a = m.M
	if iO != eZ {
		ad = eZ
		goto f
	}
	iQ = m.G42
	e0 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < e0 {
		goto r
	}
	iR = m.G42
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = e1
	if e1 != 0 {
		goto r
	}
	iS = m.G42
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
r:
	iT = m.G1
	iU = m.G5
	Fn7970(m, k, iU, iT+102310, 0)
	a = m.M
	goto Z
ab:
	ke = *(*float64)(unsafe.Add(a, uint32(k)+8))
	iL = m.Env.PyFloat_FromDouble(m, base.F64_sub(ke, cR))
	a = m.M
	ad = iL
	goto f
cL:
	hc = m.Env.PyLong_AsDouble(m, o)
	a = m.M
	if base.F64_ne(hc, float64(-1)) != 0 {
		cR = hc
		goto ab
	}
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK != 0 {
		goto Z
	}
	cR = float64(-1)
	goto ab
cM:
	cR = base.F64_convert_i32_s(eV)
	goto ab
aa:
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	if e9 == 0 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	if fa == 0 {
		goto s
	}
	i2 = m.G42
	fb = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, k, o)
	a = m.M
	if i2 != fb {
		ad = fb
		goto f
	}
	i3 = m.G42
	fc = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < fc {
		goto s
	}
	i4 = m.G42
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = fd
	if fd != 0 {
		goto s
	}
	i5 = m.G42
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i7
	ja = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	jb = m.G15
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, ja+102789, b)
	a = m.M
	goto Z
aS:
	iZ = m.G25
	e7 = *(*int32)(unsafe.Add(a, uint32(iZ)+48))
	if e7 == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if e8 == 0 {
		goto aa
	}
	i0 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, k, o)
	a = m.M
	ad = i0
	goto f
cZ:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if iY&1 == 0 {
		goto aS
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e6 < 1073741824 {
		cq = e6
		goto W
	}
	goto X
cR:
	jp = *(*int32)(unsafe.Add(a, uint32(T)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aW = jp - jq
	goto aO
aT:
	if 0 <= cz {
		aX = cz
		goto q
	}
	au = cr
	av = f
	aw = e
	aF = T
	goto e
aN:
	jn = m.Env.PyObject_RichCompare(m, T, C, int32(4))
	a = m.M
	jo = Fn7963(m, jn)
	a = m.M
	cz = jo
	goto aT
cO:
	jl = m.G22
	if fh != jl {
		goto aN
	}
	jm = Fn8061(m, T, C)
	a = m.M
	cz = jm
	goto aT
cP:
	fi = 3
	cu = aU & fi
	fj = ct & fi
	if !(uint32(cu) <= uint32(fj)) {
		bt = -1
		goto Y
	}
	if !(uint32(fj) <= uint32(cu)) {
		bt = 1
		goto Y
	}
	fk = 3
	fl = int32(uint32(aU) >> (uint(fk) % 32))
	fm = (fl - int32(uint32(ct)>>(uint(fk)%32))) * (1 - cu)
	if fm != 0 {
		bt = fm
		goto Y
	}
	aV = fl
	goto cQ
cT:
	fq = 0 - aW
	goto cU
cV:
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fu {
		aY = C
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fu + 1
	aY = C
	goto aQ
t:
	au = 604
	av = U
	aw = e
	aF = bx
	goto e
ce:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fF < fE {
		bx = fE
		goto t
	}
	fG = fF
	goto cf
ac:
	bx = 0
	goto t
Q:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ga + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	ab = k
	goto cz
cg:
	fH = 0
	fI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fI < fH {
		bx = fH
		goto t
	}
	fJ = fI
	goto ch
ci:
	cC = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	if cC == 0 {
		goto ac
	}
	W = cC
	goto ck
co:
	jG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = jG - jH
	goto aE
aU:
	fT = 0
	if cK < fT {
		bx = fT
		goto t
	}
	as = cK
	goto d
aD:
	jE = m.Env.PyObject_RichCompare(m, W, k, int32(0))
	a = m.M
	jF = Fn7963(m, jE)
	a = m.M
	cK = jF
	goto aU
cl:
	jC = m.G22
	if fL != jC {
		goto aD
	}
	jD = Fn8037(m, W, k)
	a = m.M
	cK = jD
	goto aU
cm:
	fM = 3
	cF = aZ & fM
	fN = cE & fM
	if !(uint32(cF) <= uint32(fN)) {
		as = 1
		goto d
	}
	if !(uint32(fN) <= uint32(cF)) {
		as = 0
		goto d
	}
	fO = 3
	fP = int32(uint32(aZ) >> (uint(fO) % 32))
	fQ = (fP - int32(uint32(cE)>>(uint(fO)%32))) * (1 - cF)
	if fQ != 0 {
		fV = fQ
		goto cs
	}
	a0 = fP
	goto cn
cq:
	fU = 0 - a1
	goto cr
h:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	if at == 0 {
		goto ac
	}
	bv = a2
	cM = at
	goto cy
c1:
	f5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if f3 != 0 {
		goto c2
	}
	f6 = f5
c3:
	jW = m.Env.PyLong_FromLong(m, f6+1)
	a = m.M
	a2 = aa
	at = jW
	goto h
c4:
	jT = m.G22
	if f0 != jT {
		goto c5
	}
	kf = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	jU = m.Env.PyFloat_FromDouble(m, base.F64_add(kf, float64(1)))
	a = m.M
	a2 = ae
	at = jU
	goto h
ct:
	ae = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ae
	if ae == 0 {
		goto ac
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jM = m.G25
	jN = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[172])))
	if f0 != jM {
		goto c4
	}
	aa = ae
	aE = f1
	goto cv
cw:
	f3 = cL & 2
	f4 = int32(uint32(cL) >> 3)
	if f4 == 1 {
		goto c1
	}
	if f4 != 2 {
		goto c6
	}
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(aa)+16)))
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(aa)+12)))
	ha = kc<<30 | kd
	if f3 != 0 {
		goto c7
	}
	hb = ha
c8:
	jO = m.Env.PyLong_FromLongLong(m, hb+1)
	a = m.M
	a2 = aa
	at = jO
	goto h
c6:
	jP = m.G25
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, aa, aE)
	a = m.M
	a2 = aa
	at = jS
	goto h
c7:
	hb = 0 - ha
	goto c8
c5:
	jV = m.Env.PyNumber_Add(m, ae, f1)
	a = m.M
	a2 = ae
	at = jV
	goto h
c2:
	f6 = 0 - f5
	goto c3
aH:
	au = 605
	av = U
	aw = ab
	aF = gd
	goto e
aI:
	jY = m.Env.PyList_Append(m, d, X)
	a = m.M
	if jY == -1 {
		goto aH
	}
	goto cD
a3:
	j6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bE = aG
	cP = j6
	bF = 0
	bG = ag
	bH = aH
	bI = aI
	cQ = ax
	bJ = aJ
	bK = aK
	goto ah
}
func Fn8611(m *base.Module, l0 int32) int32 {
	a := m.M
	var dz, d, dA, bM, dB, dC, dD, bN, bO, J, U, bP, bQ, bR, bS, bT int32
	var bU, V, dE, dF, dG, dH, W, bV, X, bW, dI, bX, Y, dJ, bY, dK int32
	var bZ, b0, b1, b2, b3, b4, b5, Z, j, C, b6, b7, aa, dL, dM, u int32
	var K, q, dN, dO, b8, b9, dP, ca, cb, ab, D, dQ, dR, ac, L, ad int32
	var ae, N, O, af, P, ag, ah, dS, dT, cc, cd, Q, dU, R, ce, cf int32
	var dV, cg, ch, dW, ci, cj, dX, ck, cl, cm, ai, r, s, dY, dZ, d0 int32
	var cn, d1, co, d2, cp, d3, cq, d4, cr, d5, cs, d6, aj, ak, d7, d8 int32
	var ct, cu, d9, ea, cv, E, cw, cx, cy, cz, eb, ec, cA, ed, ee, ef int32
	var eg, al, eh, ei, ej, ek, am, el, em, cB, en, eo, l, an, ep, eq int32
	var v, er, es, et, cC, w, ao, cD, eu, ev, ew, cE, cF, cG, ex, ey int32
	var t, cH, ez, cI, x, eA, eB, eC, cJ, cK, cL, cM, e, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, y, cN, cO, ff, fg, fh, cP, cQ, ap, fi, fj, fk, fl int32
	var aq, fm, fn, fo, fp, ar, fq, fr, fs, ft, as, fu, fv, fw, fx, at int32
	var fy, fz, fA, fB, au, fC, fD, fE, fF, av, fG, fH, fI, fJ, aw, fK int32
	var fL, fM, fN, ax, fO, fP, fQ, fR, ay, fS, fT, fU, fV, az, fW, fX int32
	var fY, fZ, aA, f0, f1, f2, f3, aB, f4, f5, f6, f7, aC, f8, f9, ga int32
	var gb, aD, gc, gd, ge, gf, aE, gg, gh, gi, gj, aF, gk, gl, gm, gn int32
	var aG, gp, gq, gr, gs, aH, gt, gu, gv, gw, aI, gx, gy, gz, gA, aJ int32
	var gB, gC, gD, gE, aK, gF, gG, gH, gI, aL, gJ, gK, gL, gM, aM, gN int32
	var gO, gP, gQ, aN, gR, gS, gT, gU, aO, gV, gW, gX, gY, aP, gZ, g0 int32
	var g1, g2, aQ, g3, g4, g5, g6, aR, g7, g8, g9, ha, aS, hb, hc, hd int32
	var he, aT, hf, hg, hh, hi, aU, hj, hk, hl, hm, aV, hn, ho, hp, hq int32
	var aW, hr, hs, ht, hu, aX, hv, hw, hx, hy, aY, hz, hA, hB, hC, aZ int32
	var hD, hE, hF, hG, a0, hH, hI, hJ, hK, a1, hL, hM, hN, hO, a2, hP int32
	var hQ, hR, hS, a3, hT, hU, hV, hW, a4, hX, hY, hZ, h0, a5, h1, h2 int32
	var h3, h4, a6, h5, h6, h7, h8, a7, h9, ia, ib, ic, a8, id, ie, ig int32
	var ih, a9, ii, ij, ik, il, ba, im, in, io, ip, bb, iq, ir, is, it int32
	var bc, iu, iv, iw, ix, bd, iy, iz, iA, iB, be, iC, iD, iE, iF, bf int32
	var iG, iH, iI, iJ, bg, iK, iL, iM, iN, bh, iO, iP, iQ, iR, bi, iS int32
	var iT, iU, iV, bj, iW, iX, iY, iZ, bk, i0, i1, i2, i3, bl, i4, i5 int32
	var i6, i7, bm, i8, i9, ja, jb, bn, jc, jd, je, jf, bo, jg, jh, ji int32
	var jj, bp, jk, jl, jm, jn, bq, jo, jp, jq, jr, br, js, jt, ju, jv int32
	var bs, jw, jx, jy, jz, bt, jA, jB, jC, jD, bu, jE, jF, jG, jH, bv int32
	var jI, jJ, jK, jL, bw, jM, jN, jO, jP, bx, jQ, jR, jS, jT, by, jU int32
	var jV, jW, jX, bz, jY, jZ, j0, j1, bA, j2, j3, j4, j5, bB, j6, j7 int32
	var j8, j9, bC, ka, kb, kc, kd, bD, ke, kf, kg, kh, bE, ki, kj, kk int32
	var kl, i, cR, S, cS, km, kn, ko, cT, cU, kp, kq, kr, cV, cW, ks int32
	var kt, ku, cX, cY, kv, kw, kx, cZ, c0, ky, kz, kA, c1, c2, k, c3 int32
	var bF, c4, kB, kC, kD, c5, kE, kF, kG, F, kH, kI, kJ, kK, o, kL int32
	var G, c6, kM, kN, kO, c7, c8, n, c9, da, kP, kQ, kR, H, kS, kT int32
	var kU, kV, p, kW, I, db, dc, kX, kY, kZ, dd, de, z, df, dg, k0 int32
	var k1, k2, dh, di, f, g, h, dj, dk, A, B, dl, dm, dn, bG, bH int32
	var do, dp, k3, k4, k5, bI, bJ, dq, dr, ds, dt, b, c, k6, du, k7 int32
	var k8, bK, dv, T, k9, dw, dx, la, lb, lc, ld, le, lf, dy, bL int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var lw, lx, ly, lz int64
	_, _, _ = dI, kL, kW
	dz = m.G0
	d = dz - 368
	m.G0 = d
	dA = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[173])))
	if bM == 0 {
		goto x
	}
	if bM != l0 {
		goto y
	}
	bL = 0
h:
	m.G0 = d + 368
	return bL
x:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN + 1
z:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[173]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[174]))) = J
	U = 0
	if J != 0 {
		goto A
	}
	b = U
	c = 1
a:
	k6 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[173])))
	if du == 0 {
		goto B
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[174])))
	if b^1|base.B2i32(k8 == 0) != 0 {
		T = du
		goto C
	}
	bK = m.G1
	Fn8620(m, bK+11758, c, bK+969)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[173])))
	if dv == 0 {
		goto c
	}
	T = dv
C:
	k9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[173]))) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dx
	if dx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[173])))
	if lf != 0 {
		goto D
	}
	dy = -1
E:
	bL = dy
	goto h
y:
	dB = m.G1
	dC = m.G6
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+97383)
	a = m.M
	bL = -1
	goto h
A:
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bP + 1
F:
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[175]))) = bR
	if bR == 0 {
		b = U
		c = 1
		goto a
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[176]))) = bT
	if bT == 0 {
		b = U
		c = 1
		goto a
	}
	bU = 0
	V = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[173])))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[175])))
	dG = m.Env.PyObject_SetAttrString(m, dE, V+82552, dF)
	a = m.M
	if !(bU <= dG) {
		b = bU
		c = 1
		goto a
	}
	dH = m.G7
	W = *(*int32)(unsafe.Add(a, uint32(dH)))
	if W&-65536 == 51314688 {
		goto G
	}
	bV = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(W) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(W)>>(uint(bV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X + 11763
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X + 45249
	bW = d + 48
	dI = m.Env.PyOS_snprintf(m, bW, int32(200), X+66868, d+bV)
	a = m.M
	bX = 1
	Y = 0
	dJ = m.Env.PyErr_WarnEx(m, Y, bW, bX)
	a = m.M
	if dJ < Y {
		b = Y
		c = bX
		goto a
	}
G:
	bY = 0
	dK = m.G1
	bZ = m.Env.PyTuple_New(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[177]))) = bZ
	if bZ == 0 {
		b = bY
		c = 1
		goto a
	}
	b0 = 0
	b1 = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, b1+102944, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[178]))) = b2
	if b2 == 0 {
		b = b0
		c = 1
		goto a
	}
	b3 = 0
	b4 = m.G1
	b5 = m.Env.PyUnicode_FromStringAndSize(m, b4+102944, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[179]))) = b5
	if b5 == 0 {
		b = b3
		c = 1
		goto a
	}
	Z = 0
	j = m.Env.PyBytes_FromStringAndSize(m, Z, int32(2577))
	a = m.M
	if j == Z {
		b = Z
		c = 1
		goto a
	}
	C = j + 16
	b6 = 0
	b7 = b6
	aa = b6
H:
	dL = m.G1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+483520+aa))))
	u = b7
	K = dM | 65280
	q = aa + 1
I:
	if K&1 == 0 {
		goto J
	}
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+483520+q))))
	*(*uint8)(unsafe.Add(a, uint32(C+u))) = uint8(dO)
	b8 = 1
	N = u + b8
	O = q + b8
K:
	if 2577 <= uint32(N) {
		goto L
	}
	if K&512 == 0 {
		b7 = N
		aa = O
		goto H
	}
	u = N
	K = int32(uint32(K) >> 1)
	q = O
	goto I
L:
	if O != 1767 {
		goto M
	}
	af = 0
	P = af
	ag = af
	ah = af
N:
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+483024+P))))
	cc = dT & 63
	cd = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, C+ah, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Q
	if Q == cd {
		R = Q
		goto i
	}
	if uint32(ag) < 8 {
		R = Q
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = dU
i:
	if R != 0 {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	b = 0
	c = 1
	goto a
J:
	b9 = q + 2
	dP = m.G1
	ca = dP + 483520 + q
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	ab = cb & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ca+1))))
	if cb <= -1 {
		goto P
	}
	ac = b9
	L = D
	ad = ab
k:
	ae = L + 3
	if ae == 0 {
		goto Q
	}
	base.MemoryCopy(m, C+u, C+(u-(ad+L))+-3, ae)
Q:
	N = ae + u
	O = ac
	goto K
P:
	if !(base.I32_extend8_s(D) < 0) {
		ac = b9
		L = D & 31
		ad = D<<2&384 + ab
		goto k
	}
	dQ = m.G1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+483520+q+2))))
	ac = q + 3
	L = dR
	ad = D<<7&16256 + ab
	goto k
l:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = ds
	c = dt
	goto a
M:
	k3 = m.G1
	k4 = m.G6
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	m.Env.PyErr_SetString(m, k5, k3+66037)
	a = m.M
	bI = 0
	bJ = 1
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		b = bI
		c = bJ
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		b = bI
		c = bJ
		goto a
	}
	ds = bI
	dt = bJ
	goto l
R:
	dW = m.G1
	ci = C + cg
	cj = m.Env.PyBytes_FromStringAndSize(m, ci, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[180]))) = cj
	if cj == 0 {
		goto m
	}
	dX = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, ci+28, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[181]))) = ck
	if ck == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ai = 96
S:
	r = 0
	s = 1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+935252+ai)))
	d0 = m.Env.PyObject_Hash(m, dZ)
	a = m.M
	if d0 == -1 {
		b = r
		c = s
		goto a
	}
	cn = ai + 4
	if cn != 600 {
		ai = cn
		goto S
	}
	d1 = m.G1
	co = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[182]))) = co
	if co == 0 {
		b = r
		c = s
		goto a
	}
	d2 = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[183]))) = cp
	if cp == 0 {
		b = r
		c = s
		goto a
	}
	d3 = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[184]))) = cq
	if cq == 0 {
		b = r
		c = s
		goto a
	}
	d4 = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[185]))) = cr
	if cr == 0 {
		b = r
		c = s
		goto a
	}
	d5 = m.G1
	cs = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[186]))) = cs
	if cs == 0 {
		b = r
		c = s
		goto a
	}
	d6 = m.G1
	aj = d6 + 935872
	ak = -148
T:
	d7 = m.G1
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(d7+485296+ak+148))))
	ct = m.Env.PyLong_FromLong(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct == 0 {
		b = r
		c = s
		goto a
	}
	cu = ak + 2
	if cu != 0 {
		aj = aj + 4
		ak = cu
		goto T
	}
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 != 0 {
		goto d
	}
	ea = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	cv = 1
	E = m.Env.PyTuple_Pack(m, cv, d)
	a = m.M
	if E == 0 {
		goto U
	}
	cw = m.G1
	cx = Fn8612(m, 0, cw+804752, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[187]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		cA = cx
		goto V
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[187])))
	cA = ec
V:
	if cA != 0 {
		goto o
	}
U:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto o
	}
	b = 1
	c = cv
	goto a
O:
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dV+935252+P+96))) = R
	cg = ah + cc
	ch = ag + 1
	if ch != 124 {
		P = P + 4
		ag = ch
		ah = cg
		goto N
	}
	goto R
m:
	bG = 0
	bH = 1
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		b = bG
		c = bH
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp == 0 {
		ds = bG
		dt = bH
		goto l
	}
	b = bG
	c = bH
	goto a
d:
	dn = 1
	b = dn
	c = dn
	goto a
o:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto d
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[188])))
	if eg == 0 {
		goto X
	}
	al = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[173])))
	ei = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[189])))
	ej = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[190])))
	ek = m.Env.PyObject_SetAttr(m, eh, ei, ej)
	a = m.M
	if ek < 0 {
		goto d
	}
X:
	am = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if am == 0 {
		goto d
	}
	el = m.G1
	em = m.Env.PyDict_GetItemString(m, am, el+11763)
	a = m.M
	if em != 0 {
		goto Y
	}
	cB = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[173])))
	eo = m.Env.PyDict_SetItemString(m, am, cB+11763, en)
	a = m.M
	if eo < 0 {
		goto d
	}
Y:
	l = m.G1
	an = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[193]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194]))) = l + 935832
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195]))) = l + 935804
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196]))) = l + 935792
	ep = Fn8613(m)
	a = m.M
	if ep < 0 {
		goto d
	}
	eq = Fn8614(m)
	a = m.M
	if eq < 0 {
		goto d
	}
	v = 1
	er = Fn8615(m)
	a = m.M
	if !(0 <= er) {
		b = v
		c = 1
		goto a
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[197])))
	cC = 0
	w = Fn8616(m, et, cC, cC)
	a = m.M
	if w == 0 {
		b = v
		c = 11
		goto a
	}
	ao = 0
	cD = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[174])))
	ev = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[197])))
	ew = m.Env.PyDict_SetItem(m, eu, ev, w)
	a = m.M
	if ao <= ew {
		goto Z
	}
	f = w
	g = ao
	h = 11
b:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto p
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		b = v
		c = h
		goto a
	}
	A = g
	B = h
e:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		b = v
		c = B
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		b = v
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = v
	c = B
	goto a
Z:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	cG = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[199])))
	t = Fn8616(m, ey, d+48, 1)
	a = m.M
	if t == 0 {
		b = 1
		c = 13
		goto a
	}
	cH = 13
	ez = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[198])))
	x = Fn8617(m, t, cI)
	a = m.M
	if x == 0 {
		f = t
		g = ao
		h = cH
		goto b
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[174])))
	eC = m.Env.PyDict_SetItem(m, eB, cI, x)
	a = m.M
	if !(0 <= eC) {
		f = t
		g = x
		h = cH
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	e = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eD
	lg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = lm
	eE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eF
	ln = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(d)+164)) = lt
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = eH
	lu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = lv
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = eI
	lw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = lz
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = fe
	y = Fn8618(m, d+48, 78)
	a = m.M
	if y == 0 {
		b = 1
		c = 15
		goto a
	}
	cN = 0
	cO = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[174])))
	fg = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[258])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, y)
	a = m.M
	if !(cN <= fh) {
		f = y
		g = cN
		h = 15
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ap = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[174])))
	fj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[200])))
	fk = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[183])))
	fl = m.Env.PyDict_SetItem(m, fi, fj, fk)
	a = m.M
	if !(0 <= fl) {
		b = 1
		c = 96
		goto a
	}
	aq = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[174])))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[201])))
	fo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[184])))
	fp = m.Env.PyDict_SetItem(m, fm, fn, fo)
	a = m.M
	if !(0 <= fp) {
		b = 1
		c = 97
		goto a
	}
	ar = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[174])))
	fr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[259])))
	fs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[185])))
	ft = m.Env.PyDict_SetItem(m, fq, fr, fs)
	a = m.M
	if !(0 <= ft) {
		b = 1
		c = 98
		goto a
	}
	as = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[174])))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[202])))
	fw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[186])))
	fx = m.Env.PyDict_SetItem(m, fu, fv, fw)
	a = m.M
	if !(0 <= fx) {
		b = 1
		c = 99
		goto a
	}
	at = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[174])))
	fz = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[260])))
	fA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[261])))
	fB = m.Env.PyDict_SetItem(m, fy, fz, fA)
	a = m.M
	if !(0 <= fB) {
		b = 1
		c = 100
		goto a
	}
	au = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[174])))
	fD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[203])))
	fE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[262])))
	fF = m.Env.PyDict_SetItem(m, fC, fD, fE)
	a = m.M
	if !(0 <= fF) {
		b = 1
		c = 101
		goto a
	}
	av = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[174])))
	fH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[263])))
	fI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[264])))
	fJ = m.Env.PyDict_SetItem(m, fG, fH, fI)
	a = m.M
	if !(0 <= fJ) {
		b = 1
		c = 102
		goto a
	}
	aw = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[174])))
	fL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[204])))
	fM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[265])))
	fN = m.Env.PyDict_SetItem(m, fK, fL, fM)
	a = m.M
	if !(0 <= fN) {
		b = 1
		c = 103
		goto a
	}
	ax = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[174])))
	fP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[266])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[267])))
	fR = m.Env.PyDict_SetItem(m, fO, fP, fQ)
	a = m.M
	if !(0 <= fR) {
		b = 1
		c = 104
		goto a
	}
	ay = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[174])))
	fT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[205])))
	fU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[268])))
	fV = m.Env.PyDict_SetItem(m, fS, fT, fU)
	a = m.M
	if !(0 <= fV) {
		b = 1
		c = 105
		goto a
	}
	az = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[174])))
	fX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[269])))
	fY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[270])))
	fZ = m.Env.PyDict_SetItem(m, fW, fX, fY)
	a = m.M
	if !(0 <= fZ) {
		b = 1
		c = 106
		goto a
	}
	aA = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[174])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[206])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[271])))
	f3 = m.Env.PyDict_SetItem(m, f0, f1, f2)
	a = m.M
	if !(0 <= f3) {
		b = 1
		c = 107
		goto a
	}
	aB = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[174])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[272])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[273])))
	f7 = m.Env.PyDict_SetItem(m, f4, f5, f6)
	a = m.M
	if !(0 <= f7) {
		b = 1
		c = 108
		goto a
	}
	aC = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[174])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[207])))
	ga = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[274])))
	gb = m.Env.PyDict_SetItem(m, f8, f9, ga)
	a = m.M
	if !(0 <= gb) {
		b = 1
		c = 109
		goto a
	}
	aD = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[174])))
	gd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[275])))
	ge = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[276])))
	gf = m.Env.PyDict_SetItem(m, gc, gd, ge)
	a = m.M
	if !(0 <= gf) {
		b = 1
		c = 110
		goto a
	}
	aE = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[174])))
	gh = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[208])))
	gi = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[277])))
	gj = m.Env.PyDict_SetItem(m, gg, gh, gi)
	a = m.M
	if !(0 <= gj) {
		b = 1
		c = 111
		goto a
	}
	aF = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[174])))
	gl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[209])))
	gm = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[278])))
	gn = m.Env.PyDict_SetItem(m, gk, gl, gm)
	a = m.M
	if !(0 <= gn) {
		b = 1
		c = 112
		goto a
	}
	aG = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[174])))
	gq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[210])))
	gr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[279])))
	gs = m.Env.PyDict_SetItem(m, gp, gq, gr)
	a = m.M
	if !(0 <= gs) {
		b = 1
		c = 113
		goto a
	}
	aH = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[174])))
	gu = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[280])))
	gv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[281])))
	gw = m.Env.PyDict_SetItem(m, gt, gu, gv)
	a = m.M
	if !(0 <= gw) {
		b = 1
		c = 114
		goto a
	}
	aI = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[174])))
	gy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[211])))
	gz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[282])))
	gA = m.Env.PyDict_SetItem(m, gx, gy, gz)
	a = m.M
	if !(0 <= gA) {
		b = 1
		c = 115
		goto a
	}
	aJ = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[174])))
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[283])))
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[284])))
	gE = m.Env.PyDict_SetItem(m, gB, gC, gD)
	a = m.M
	if !(0 <= gE) {
		b = 1
		c = 116
		goto a
	}
	aK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[174])))
	gG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[212])))
	gH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[285])))
	gI = m.Env.PyDict_SetItem(m, gF, gG, gH)
	a = m.M
	if !(0 <= gI) {
		b = 1
		c = 117
		goto a
	}
	aL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[174])))
	gK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[286])))
	gL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[287])))
	gM = m.Env.PyDict_SetItem(m, gJ, gK, gL)
	a = m.M
	if !(0 <= gM) {
		b = 1
		c = 118
		goto a
	}
	aM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[174])))
	gO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[213])))
	gP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[288])))
	gQ = m.Env.PyDict_SetItem(m, gN, gO, gP)
	a = m.M
	if !(0 <= gQ) {
		b = 1
		c = 119
		goto a
	}
	aN = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[174])))
	gS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[289])))
	gT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[290])))
	gU = m.Env.PyDict_SetItem(m, gR, gS, gT)
	a = m.M
	if !(0 <= gU) {
		b = 1
		c = 120
		goto a
	}
	aO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[174])))
	gW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[214])))
	gX = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[291])))
	gY = m.Env.PyDict_SetItem(m, gV, gW, gX)
	a = m.M
	if !(0 <= gY) {
		b = 1
		c = 121
		goto a
	}
	aP = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[174])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[292])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[293])))
	g2 = m.Env.PyDict_SetItem(m, gZ, g0, g1)
	a = m.M
	if !(0 <= g2) {
		b = 1
		c = 122
		goto a
	}
	aQ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[174])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[215])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[294])))
	g6 = m.Env.PyDict_SetItem(m, g3, g4, g5)
	a = m.M
	if !(0 <= g6) {
		b = 1
		c = 123
		goto a
	}
	aR = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[174])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[295])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[296])))
	ha = m.Env.PyDict_SetItem(m, g7, g8, g9)
	a = m.M
	if !(0 <= ha) {
		b = 1
		c = 124
		goto a
	}
	aS = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[174])))
	hc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[216])))
	hd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[297])))
	he = m.Env.PyDict_SetItem(m, hb, hc, hd)
	a = m.M
	if !(0 <= he) {
		b = 1
		c = 125
		goto a
	}
	aT = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[174])))
	hg = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[298])))
	hh = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[299])))
	hi = m.Env.PyDict_SetItem(m, hf, hg, hh)
	a = m.M
	if !(0 <= hi) {
		b = 1
		c = 126
		goto a
	}
	aU = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[174])))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[217])))
	hl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[300])))
	hm = m.Env.PyDict_SetItem(m, hj, hk, hl)
	a = m.M
	if !(0 <= hm) {
		b = 1
		c = 127
		goto a
	}
	aV = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[174])))
	ho = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[218])))
	hp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[301])))
	hq = m.Env.PyDict_SetItem(m, hn, ho, hp)
	a = m.M
	if !(0 <= hq) {
		b = 1
		c = 128
		goto a
	}
	aW = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[174])))
	hs = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[219])))
	ht = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[302])))
	hu = m.Env.PyDict_SetItem(m, hr, hs, ht)
	a = m.M
	if !(0 <= hu) {
		b = 1
		c = 129
		goto a
	}
	aX = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[174])))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[303])))
	hx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[304])))
	hy = m.Env.PyDict_SetItem(m, hv, hw, hx)
	a = m.M
	if !(0 <= hy) {
		b = 1
		c = 130
		goto a
	}
	aY = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[174])))
	hA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[220])))
	hB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[305])))
	hC = m.Env.PyDict_SetItem(m, hz, hA, hB)
	a = m.M
	if !(0 <= hC) {
		b = 1
		c = 131
		goto a
	}
	aZ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[174])))
	hE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[306])))
	hF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[307])))
	hG = m.Env.PyDict_SetItem(m, hD, hE, hF)
	a = m.M
	if !(0 <= hG) {
		b = 1
		c = 132
		goto a
	}
	a0 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[174])))
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[221])))
	hJ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[308])))
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if !(0 <= hK) {
		b = 1
		c = 133
		goto a
	}
	a1 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[174])))
	hM = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[222])))
	hN = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[309])))
	hO = m.Env.PyDict_SetItem(m, hL, hM, hN)
	a = m.M
	if !(0 <= hO) {
		b = 1
		c = 134
		goto a
	}
	a2 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[174])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[310])))
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[311])))
	hS = m.Env.PyDict_SetItem(m, hP, hQ, hR)
	a = m.M
	if !(0 <= hS) {
		b = 1
		c = 135
		goto a
	}
	a3 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[174])))
	hU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[223])))
	hV = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[312])))
	hW = m.Env.PyDict_SetItem(m, hT, hU, hV)
	a = m.M
	if !(0 <= hW) {
		b = 1
		c = 136
		goto a
	}
	a4 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[174])))
	hY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[313])))
	hZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[314])))
	h0 = m.Env.PyDict_SetItem(m, hX, hY, hZ)
	a = m.M
	if !(0 <= h0) {
		b = 1
		c = 137
		goto a
	}
	a5 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[174])))
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[224])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[315])))
	h4 = m.Env.PyDict_SetItem(m, h1, h2, h3)
	a = m.M
	if !(0 <= h4) {
		b = 1
		c = 138
		goto a
	}
	a6 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[174])))
	h6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[316])))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[317])))
	h8 = m.Env.PyDict_SetItem(m, h5, h6, h7)
	a = m.M
	if !(0 <= h8) {
		b = 1
		c = 139
		goto a
	}
	a7 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[174])))
	ia = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[225])))
	ib = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[318])))
	ic = m.Env.PyDict_SetItem(m, h9, ia, ib)
	a = m.M
	if !(0 <= ic) {
		b = 1
		c = 140
		goto a
	}
	a8 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[174])))
	ie = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[319])))
	ig = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[320])))
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if !(0 <= ih) {
		b = 1
		c = 141
		goto a
	}
	a9 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[174])))
	ij = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[226])))
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[321])))
	il = m.Env.PyDict_SetItem(m, ii, ij, ik)
	a = m.M
	if !(0 <= il) {
		b = 1
		c = 142
		goto a
	}
	ba = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[174])))
	in = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[227])))
	io = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[322])))
	ip = m.Env.PyDict_SetItem(m, im, in, io)
	a = m.M
	if !(0 <= ip) {
		b = 1
		c = 143
		goto a
	}
	bb = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	ir = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[228])))
	is = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[323])))
	it = m.Env.PyDict_SetItem(m, iq, ir, is)
	a = m.M
	if !(0 <= it) {
		b = 1
		c = 144
		goto a
	}
	bc = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[174])))
	iv = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[229])))
	iw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[324])))
	ix = m.Env.PyDict_SetItem(m, iu, iv, iw)
	a = m.M
	if !(0 <= ix) {
		b = 1
		c = 145
		goto a
	}
	bd = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[174])))
	iz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[230])))
	iA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[325])))
	iB = m.Env.PyDict_SetItem(m, iy, iz, iA)
	a = m.M
	if !(0 <= iB) {
		b = 1
		c = 146
		goto a
	}
	be = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[174])))
	iD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[231])))
	iE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[326])))
	iF = m.Env.PyDict_SetItem(m, iC, iD, iE)
	a = m.M
	if !(0 <= iF) {
		b = 1
		c = 147
		goto a
	}
	bf = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[174])))
	iH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[232])))
	iI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[327])))
	iJ = m.Env.PyDict_SetItem(m, iG, iH, iI)
	a = m.M
	if !(0 <= iJ) {
		b = 1
		c = 148
		goto a
	}
	bg = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[174])))
	iL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[233])))
	iM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[328])))
	iN = m.Env.PyDict_SetItem(m, iK, iL, iM)
	a = m.M
	if !(0 <= iN) {
		b = 1
		c = 149
		goto a
	}
	bh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[174])))
	iP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[234])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[329])))
	iR = m.Env.PyDict_SetItem(m, iO, iP, iQ)
	a = m.M
	if !(0 <= iR) {
		b = 1
		c = 150
		goto a
	}
	bi = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[174])))
	iT = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[235])))
	iU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[330])))
	iV = m.Env.PyDict_SetItem(m, iS, iT, iU)
	a = m.M
	if !(0 <= iV) {
		b = 1
		c = 151
		goto a
	}
	bj = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[174])))
	iX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[236])))
	iY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[331])))
	iZ = m.Env.PyDict_SetItem(m, iW, iX, iY)
	a = m.M
	if !(0 <= iZ) {
		b = 1
		c = 152
		goto a
	}
	bk = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[174])))
	i1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[237])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[332])))
	i3 = m.Env.PyDict_SetItem(m, i0, i1, i2)
	a = m.M
	if !(0 <= i3) {
		b = 1
		c = 153
		goto a
	}
	bl = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[174])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[238])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[333])))
	i7 = m.Env.PyDict_SetItem(m, i4, i5, i6)
	a = m.M
	if !(0 <= i7) {
		b = 1
		c = 154
		goto a
	}
	bm = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[174])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[239])))
	ja = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[334])))
	jb = m.Env.PyDict_SetItem(m, i8, i9, ja)
	a = m.M
	if !(0 <= jb) {
		b = 1
		c = 155
		goto a
	}
	bn = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[174])))
	jd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[240])))
	je = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[335])))
	jf = m.Env.PyDict_SetItem(m, jc, jd, je)
	a = m.M
	if !(0 <= jf) {
		b = 1
		c = 156
		goto a
	}
	bo = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[174])))
	jh = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[241])))
	ji = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[336])))
	jj = m.Env.PyDict_SetItem(m, jg, jh, ji)
	a = m.M
	if !(0 <= jj) {
		b = 1
		c = 157
		goto a
	}
	bp = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[174])))
	jl = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[242])))
	jm = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[337])))
	jn = m.Env.PyDict_SetItem(m, jk, jl, jm)
	a = m.M
	if !(0 <= jn) {
		b = 1
		c = 158
		goto a
	}
	bq = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[174])))
	jp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[243])))
	jq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[338])))
	jr = m.Env.PyDict_SetItem(m, jo, jp, jq)
	a = m.M
	if !(0 <= jr) {
		b = 1
		c = 166
		goto a
	}
	br = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[174])))
	jt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[244])))
	ju = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[339])))
	jv = m.Env.PyDict_SetItem(m, js, jt, ju)
	a = m.M
	if !(0 <= jv) {
		b = 1
		c = 167
		goto a
	}
	bs = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[174])))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[245])))
	jy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[340])))
	jz = m.Env.PyDict_SetItem(m, jw, jx, jy)
	a = m.M
	if !(0 <= jz) {
		b = 1
		c = 168
		goto a
	}
	bt = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[174])))
	jB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[246])))
	jC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[341])))
	jD = m.Env.PyDict_SetItem(m, jA, jB, jC)
	a = m.M
	if !(0 <= jD) {
		b = 1
		c = 169
		goto a
	}
	bu = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[174])))
	jF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[247])))
	jG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[342])))
	jH = m.Env.PyDict_SetItem(m, jE, jF, jG)
	a = m.M
	if !(0 <= jH) {
		b = 1
		c = 170
		goto a
	}
	bv = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[174])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[248])))
	jK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[343])))
	jL = m.Env.PyDict_SetItem(m, jI, jJ, jK)
	a = m.M
	if !(0 <= jL) {
		b = 1
		c = 171
		goto a
	}
	bw = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[174])))
	jN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[249])))
	jO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[344])))
	jP = m.Env.PyDict_SetItem(m, jM, jN, jO)
	a = m.M
	if !(0 <= jP) {
		b = 1
		c = 172
		goto a
	}
	bx = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[174])))
	jR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[250])))
	jS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[345])))
	jT = m.Env.PyDict_SetItem(m, jQ, jR, jS)
	a = m.M
	if !(0 <= jT) {
		b = 1
		c = 173
		goto a
	}
	by = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[174])))
	jV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[251])))
	jW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[346])))
	jX = m.Env.PyDict_SetItem(m, jU, jV, jW)
	a = m.M
	if !(0 <= jX) {
		b = 1
		c = 174
		goto a
	}
	bz = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[174])))
	jZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[252])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[347])))
	j1 = m.Env.PyDict_SetItem(m, jY, jZ, j0)
	a = m.M
	if !(0 <= j1) {
		b = 1
		c = 175
		goto a
	}
	bA = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[174])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[253])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[348])))
	j5 = m.Env.PyDict_SetItem(m, j2, j3, j4)
	a = m.M
	if !(0 <= j5) {
		b = 1
		c = 176
		goto a
	}
	bB = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[174])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[254])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[349])))
	j9 = m.Env.PyDict_SetItem(m, j6, j7, j8)
	a = m.M
	if !(0 <= j9) {
		b = 1
		c = 177
		goto a
	}
	bC = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[174])))
	kb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[255])))
	kc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[350])))
	kd = m.Env.PyDict_SetItem(m, ka, kb, kc)
	a = m.M
	if !(0 <= kd) {
		b = 1
		c = 178
		goto a
	}
	bD = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[174])))
	kf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[256])))
	kg = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[351])))
	kh = m.Env.PyDict_SetItem(m, ke, kf, kg)
	a = m.M
	if !(0 <= kh) {
		b = 1
		c = 179
		goto a
	}
	bE = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[174])))
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[257])))
	kk = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[352])))
	kl = m.Env.PyDict_SetItem(m, ki, kj, kk)
	a = m.M
	if !(0 <= kl) {
		b = 1
		c = 180
		goto a
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		b = 1
		c = 183
		goto a
	}
	cR = 0
	S = 183
	cS = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[353])))
	kn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[307])))
	ko = m.Env.PyDict_SetItem(m, i, km, kn)
	a = m.M
	if ko < cR {
		f = i
		g = cR
		h = S
		goto b
	}
	cT = 0
	cU = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[354])))
	kq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[308])))
	kr = m.Env.PyDict_SetItem(m, i, kp, kq)
	a = m.M
	if kr < cT {
		f = i
		g = cT
		h = S
		goto b
	}
	cV = 0
	cW = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[355])))
	kt = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[311])))
	ku = m.Env.PyDict_SetItem(m, i, ks, kt)
	a = m.M
	if ku < cV {
		f = i
		g = cV
		h = S
		goto b
	}
	cX = 0
	cY = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[356])))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[317])))
	kx = m.Env.PyDict_SetItem(m, i, kv, kw)
	a = m.M
	if kx < cX {
		f = i
		g = cX
		h = S
		goto b
	}
	cZ = 0
	c0 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[174])))
	kz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[357])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, i)
	a = m.M
	if !(cZ <= kA) {
		f = i
		g = cZ
		h = 182
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		b = 1
		c = 190
		goto a
	}
	c3 = 0
	bF = 190
	c4 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[358])))
	kC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[359])))
	kD = m.Env.PyDict_SetItem(m, k, kB, kC)
	a = m.M
	if kD < c3 {
		f = k
		g = c3
		h = bF
		goto b
	}
	c5 = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[360])))
	kF = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[361])))
	kG = m.Env.PyDict_SetItem(m, k, kE, kF)
	a = m.M
	if !(0 <= kG) {
		f = k
		g = 0
		h = bF
		goto b
	}
	F = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[362])))
	kI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[363])))
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	kK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[364])))
	o = Fn8619(m, F+804720, kH, kI, kJ, kK)
	a = m.M
	if o == 0 {
		f = k
		g = 0
		h = bF
		goto b
	}
	kL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	if G == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	c6 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[174])))
	kN = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[362])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, o)
	a = m.M
	if !(0 <= kO) {
		A = o
		B = 190
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 210
		goto a
	}
	c9 = 210
	da = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[360])))
	kQ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[365])))
	kR = m.Env.PyDict_SetItem(m, n, kP, kQ)
	a = m.M
	if kR < 0 {
		A = n
		B = c9
		goto e
	}
	H = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[366])))
	kT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[363])))
	kU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[174])))
	kV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[367])))
	p = Fn8619(m, H+804736, kS, kT, kU, kV)
	a = m.M
	if p == 0 {
		A = n
		B = c9
		goto e
	}
	kW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = n
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	if I == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	db = 0
	dc = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[174])))
	kY = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[366])))
	kZ = m.Env.PyDict_SetItem(m, kX, kY, p)
	a = m.M
	if !(db <= kZ) {
		f = p
		g = db
		h = 210
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto d
	}
	df = 0
	dg = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[174])))
	k1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[368])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, z)
	a = m.M
	if !(df <= k2) {
		f = z
		g = df
		h = 1
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
B:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto c
	}
	lb = m.G1
	lc = m.G3
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	m.Env.PyErr_SetString(m, ld, lb+11758)
	a = m.M
	goto c
D:
	dy = 0
	goto E
}
func Fn11541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f8, b, an, f9, aP, aQ, bp, aR, bq, aS, br, aT, bs, aU, bt, aV int32
	var bu, ga, gb, bv, gc, bw, gd, bx, N, by, ge, bz, gf, bA, O, gg int32
	var aW, gh, aX, gi, aY, gj, aZ, ao, bB, bC, ap, bD, a0, a1, a2, bE int32
	var a3, bF, a4, bG, a5, bH, gk, bI, gl, bJ, a6, gm, bK, gn, bL, ac int32
	var gp, bM, bN, gq, gr, gs, s, i, d, bO, h, c, aq, gt, bP, gu int32
	var bQ, gv, gw, bR, bS, gx, bT, gy, bU, gz, gA, bV, bW, gB, bX, gC int32
	var bY, gD, gE, bZ, a7, gF, b0, gG, b1, gH, gI, t, gJ, b2, gK, b3 int32
	var gL, gM, b4, b5, b6, b7, gN, b8, gO, b9, gP, gQ, u, gR, ca, gS int32
	var cb, gT, gU, cc, cd, ce, cf, gV, cg, gW, ch, gX, gY, v, gZ, ci int32
	var g0, cj, g1, g2, ck, cl, cm, cn, co, g3, a8, g4, ad, cp, cq, g5 int32
	var g6, g7, cr, l, g8, cs, g9, ct, ha, hb, P, hc, hd, a9, ba, cu int32
	var cv, cw, cx, Q, cy, cz, ae, E, cA, cB, cC, cD, cE, cF, he, cG int32
	var hf, cH, hg, hh, cI, cJ, cK, cL, hi, cM, hj, cN, hk, hl, hm, hn int32
	var cO, cP, cQ, cR, cS, ho, cT, hp, hq, cU, cV, cW, cX, cY, hr, cZ int32
	var hs, ht, c0, c1, hu, c2, hv, c3, hw, hx, hy, hz, c4, c5, hA, c6 int32
	var hB, c7, hC, hD, c8, bb, hE, c9, hF, da, hG, hH, w, hI, db, hJ int32
	var dc, hK, hL, dd, de, df, dg, bc, hM, hN, hO, hP, dh, hQ, di, hR int32
	var hS, x, hT, dj, hU, dk, hV, hW, dl, dm, dn, do, dp, hX, hY, y int32
	var hZ, h0, bd, be, dq, dr, ds, dt, af, bf, du, dv, h1, h2, F, dw int32
	var dx, h3, dy, h4, dz, h5, h6, dA, dB, dC, dD, h7, dE, h8, dF, h9 int32
	var ia, ib, ic, dG, dH, id, dI, ie, dJ, ig, ih, ii, ij, dK, dL, R int32
	var dM, bg, ik, il, n, dN, dO, dP, im, in, io, ip, dQ, dR, dS, dT int32
	var dU, bh, iq, ir, G, dV, dW, dX, is, dY, it, dZ, iu, iv, d0, d1 int32
	var d2, iw, d3, ix, d4, iy, iz, z, d5, iA, d6, iB, d7, iC, iD, d8 int32
	var d9, ea, iE, eb, iF, ec, iG, iH, A, ed, iI, ee, iJ, ef, iK, iL int32
	var eg, eh, ei, iM, ej, iN, ek, iO, iP, B, el, iQ, em, iR, en, iS int32
	var iT, eo, ep, eq, iU, er, iV, es, iW, iX, C, et, iY, eu, iZ, ev int32
	var i0, i1, ew, ex, ey, i2, ez, i3, eA, i4, i5, i6, i7, eB, eC, j int32
	var k, i8, i9, ja, ar, eD, eE, eF, jb, jc, jd, je, jf, jg, jh, bi int32
	var ji, jj, jk, eG, jl, eH, jm, jn, jo, jp, eI, eJ, jq, jr, js, jt int32
	var eK, eL, eM, eN, ju, eO, jv, eP, jw, jx, D, eQ, eR, jy, jz, S int32
	var eS, o, eT, eU, eV, eW, jA, jB, jC, jD, eX, eY, eZ, e0, jE, as int32
	var jF, e1, jG, jH, H, jI, jJ, T, e2, e3, jK, jL, at, e4, e5, jM int32
	var e6, jN, jO, I, jP, jQ, U, e7, e8, jR, jS, au, e9, fa, fb, fc int32
	var q, fd, bj, jT, jU, ag, fe, ff, fg, jV, fh, jW, fi, jX, jY, r int32
	var jZ, bk, j0, fj, j1, j2, j3, j4, V, fk, fl, j5, j6, ah, fm, fn int32
	var av, bl, fo, fp, W, fq, fr, fs, bm, bn, ft, fu, fv, aw, X, fw int32
	var fx, p, fy, J, K, L, fz, ai, aj, Y, ak, al, fA, fB, ax, ay int32
	var az, aA, fC, fD, e, f, g, fE, Z, aa, ab, fF, fG, fH, fI, aB int32
	var fJ, fK, aC, fL, fM, aD, fN, fO, aE, fP, fQ, aF, fR, fS, aG, fT int32
	var fU, aH, aI, j7, j8, j9, aJ, fV, fW, aK, fX, fY, aL, fZ, f0, aM int32
	var f1, f2, aN, f3, f4, aO, f5, f6, f7, am int32
	var bo, ka, kb, kc int64
	_, _, _ = gp, gs, j9
	f8 = m.G0
	b = f8 - 144
	m.G0 = b
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	an = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f9
	ka = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kc
	if l3 == 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto m
	}
	if aP == 0 {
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
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 21592
	gp = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aB
	}
	bM = ac + 4913
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 4 {
		goto aD
	}
	bN = 6
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, ac+102398, b)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	f7 = m.G1
	Fn11252(m, f7+77585, 978, f7+2891)
	a = m.M
	am = 0
i:
	m.G0 = b + 144
	return am
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ == 0 {
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fV {
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fW
	if fW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 21592
	j7 = m.G15
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, aI+102398, b+32)
	a = m.M
	goto m
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	gt = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[373])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gu)+76))
	if bQ == aq {
		goto aF
	}
	gv = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, h)
	a = m.M
	bR = gv
aG:
	bS = 0
	if bS <= bR {
		goto aH
	}
	p = 980
c:
	fy = 0
	e = fy
	f = fy
	g = p
a:
	fE = m.G1
	Fn11252(m, fE+77585, g, fE+2891)
	a = m.M
	Z = e
	aa = f
	ab = bS
K:
	if Z == 0 {
		goto s
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fF {
		goto s
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fG
	if fG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fH {
		goto t
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fI
	if fI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto u
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fJ {
		goto u
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fK
	if fK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto v
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fL {
		goto v
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fM
	if fM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto w
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fN {
		goto w
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fO
	if fO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto x
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		goto x
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fR {
		goto y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fS
	if fS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		am = ab
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fT {
		am = ab
		goto i
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	if fU != 0 {
		am = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	am = ab
	goto i
D:
	aZ = 0
	switch l2 + -4 {
	case 0:
		a0 = aZ
		a1 = aZ
		goto L
	case 1:
		bC = aZ
		goto M
	case 2:
		goto aI
	default:
		goto aA
	}
E:
	ga = m.G1
	gb = Fn11405(m, l3, l1+l2<<2, b+64, b+96, l2, aP, ga+78734)
	a = m.M
	if gb < 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bv != 0 {
		N = bv
		goto aJ
	}
	gc = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < bw {
		goto aK
	}
	gd = m.G5
	*(*int32)(unsafe.Add(a, uint32(gd))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	N = bx
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by != 0 {
		O = by
		goto aL
	}
	ge = m.G24
	bz = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bz {
		goto aM
	}
	gf = m.G24
	*(*int32)(unsafe.Add(a, uint32(gf))) = bz + 1
aM:
	bA = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	O = bA
aL:
	if 3 < uint32(l2) {
		s = O
		i = N
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gg != 0 {
		goto aN
	}
	aH = l2
	goto j
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bu {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bu + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	goto E
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bt + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	goto F
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	goto G
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < br {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = br + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	goto H
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	goto I
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	goto J
aN:
	aW = l2 + 1
	if aW == 4 {
		s = O
		i = N
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b+96+aW<<2)))
	if gh == 0 {
		aH = aW
		goto j
	}
	aX = l2 + 2
	if aX == 4 {
		s = O
		i = N
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+96+aX<<2)))
	if gi == 0 {
		aH = aX
		goto j
	}
	aY = l2 + 3
	if aY == 4 {
		s = O
		i = N
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+96+aY<<2)))
	if gj == 0 {
		aH = aY
		goto j
	}
	s = O
	i = N
	goto d
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bG + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bH + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	if a1 != 0 {
		a6 = a1
		goto aY
	}
	gk = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < bI {
		goto aZ
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = bI + 1
aZ:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	a6 = bJ
aY:
	if a0 != 0 {
		s = a0
		i = a6
		goto d
	}
	gm = m.G24
	bK = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < bK {
		goto a0
	}
	gn = m.G24
	*(*int32)(unsafe.Add(a, uint32(gn))) = bK + 1
a0:
	bL = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	s = bL
	i = a6
	goto d
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	a0 = bC
	a1 = ap
	goto L
aI:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	bC = ao
	goto M
aB:
	bM = ac + 5666
	goto aC
aD:
	bN = 4
	goto aE
aF:
	gw = m.Env.PyObject_SetAttr(m, c, bP, h)
	a = m.M
	bR = gw
	goto aG
N:
	fC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fC {
		e = ax
		f = ay
		g = az
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fD
	if fD != 0 {
		e = ax
		f = ay
		g = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = ax
	f = ay
	g = az
	goto a
k:
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	if al == 0 {
		e = ai
		f = aj
		g = ak
		goto a
	}
	ax = ai
	ay = aj
	az = ak
	aA = al
	goto N
e:
	fz = 0
	ai = fz
	aj = fz
	Y = J
	ak = K
	al = L
	goto k
aH:
	gx = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[374])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(gy)+76))
	if bU == 0 {
		goto a3
	}
	gz = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, i)
	a = m.M
	bV = gz
a4:
	bW = 0
	if bW <= bV {
		goto a5
	}
	e = bW
	f = 0
	g = 981
	goto a
a3:
	gA = m.Env.PyObject_SetAttr(m, c, bT, i)
	a = m.M
	bV = gA
	goto a4
a5:
	gB = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[375])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gC)+76))
	if bY == 0 {
		goto a6
	}
	gD = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, c, bX, s)
	a = m.M
	bZ = gD
a7:
	a7 = 0
	if a7 <= bZ {
		goto a8
	}
	e = a7
	f = 0
	g = 982
	goto a
a6:
	gE = m.Env.PyObject_SetAttr(m, c, bX, s)
	a = m.M
	bZ = gE
	goto a7
a8:
	gF = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[376])))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if b1 == 0 {
		goto a9
	}
	gH = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	t = gH
ba:
	if t != 0 {
		goto bb
	}
	e = a7
	f = 0
	g = 984
	goto a
a9:
	gI = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	t = gI
	goto ba
bb:
	gJ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[377])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(gK)+76))
	if b3 == 0 {
		goto bc
	}
	gL = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, t)
	a = m.M
	b4 = gL
bd:
	b5 = 0
	if b5 <= b4 {
		goto be
	}
	J = t
	K = 984
	L = b5
	goto e
bc:
	gM = m.Env.PyObject_SetAttr(m, c, b2, t)
	a = m.M
	b4 = gM
	goto bd
be:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	gN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[378])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if b9 == 0 {
		goto bf
	}
	gP = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	u = gP
bg:
	if u != 0 {
		goto bh
	}
	p = 985
	goto c
bf:
	gQ = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	u = gQ
	goto bg
bh:
	gR = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[379])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cb == 0 {
		goto bi
	}
	gT = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, u)
	a = m.M
	cc = gT
bj:
	cd = 0
	if cd <= cc {
		goto bk
	}
	J = u
	K = 985
	L = cd
	goto e
bi:
	gU = m.Env.PyObject_SetAttr(m, c, ca, u)
	a = m.M
	cc = gU
	goto bj
bk:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	gV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[380])))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if ch == 0 {
		goto bl
	}
	gX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, cg)
	a = m.M
	v = gX
bm:
	if v != 0 {
		goto bn
	}
	p = 986
	goto c
bl:
	gY = m.Env.PyObject_GetAttr(m, d, cg)
	a = m.M
	v = gY
	goto bm
bn:
	gZ = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[381])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if cj == 0 {
		goto bo
	}
	g1 = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, c, ci, v)
	a = m.M
	ck = g1
bp:
	cl = 0
	if cl <= ck {
		goto bq
	}
	J = v
	K = 986
	L = cl
	goto e
bo:
	g2 = m.Env.PyObject_SetAttr(m, c, ci, v)
	a = m.M
	ck = g2
	goto bp
bq:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	co = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[382])))
	a8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[383])))
	g4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, g3, a8, g4)
	a = m.M
	if ad == 0 {
		goto br
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		l = ad
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp + 1
	l = ad
S:
	g8 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[377])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if ct == 0 {
		goto bs
	}
	ha = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	P = ha
bt:
	if P != 0 {
		goto bu
	}
	aw = 988
	X = l
z:
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto T
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	e = 0
	f = 0
	g = aw
	goto a
A:
	p = 988
	goto c
br:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bv
	}
	g5 = m.G17
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, cq, g6)
	a = m.M
	if g7 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cr = Fn11271(m, a8)
	a = m.M
	if cr == 0 {
		goto A
	}
	l = cr
	goto S
bs:
	hb = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	P = hb
	goto bt
bu:
	hc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hd = m.G28
	if hc == hd {
		goto bw
	}
	Q = 0
	cy = b + 68
	cz = -2147483647
	ae = l
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	E = Fn11261(m, ae, cy, cz)
	a = m.M
	if Q == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	if E == 0 {
		goto A
	}
	he = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[384])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(hf)+76))
	if cH == 0 {
		goto by
	}
	hg = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, cG, E)
	a = m.M
	cI = hg
bz:
	cJ = 0
	if cJ <= cI {
		goto bA
	}
	J = E
	K = 988
	L = cJ
	goto e
bw:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu + 1
bB:
	cv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cv {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cv + 1
bC:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	Q = ba
	cy = b + 64
	cz = 2
	ae = a9
	goto bx
by:
	hh = m.Env.PyObject_SetAttr(m, c, cG, E)
	a = m.M
	cI = hh
	goto bz
bA:
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	hi = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[385])))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hj)+76))
	if cN == 0 {
		goto bD
	}
	hk = m.G24
	hl = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c, cM, hk)
	a = m.M
	cO = hl
bE:
	cP = 0
	if cP <= cO {
		goto bF
	}
	e = cP
	f = 0
	g = 990
	goto a
bD:
	hm = m.G24
	hn = m.Env.PyObject_SetAttr(m, c, cM, hm)
	a = m.M
	cO = hn
	goto bE
bF:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[386])))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[387])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if cT == 0 {
		goto bG
	}
	hp = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, cR)
	a = m.M
	cU = hp
bH:
	cV = 0
	if cV <= cU {
		goto bI
	}
	e = cV
	f = 0
	g = 991
	goto a
bG:
	hq = m.Env.PyObject_SetAttr(m, c, cS, cR)
	a = m.M
	cU = hq
	goto bH
bI:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[388])))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[389])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if cZ == 0 {
		goto bJ
	}
	hs = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, c, cY, cX)
	a = m.M
	c0 = hs
bK:
	c1 = 0
	if c1 <= c0 {
		goto bL
	}
	e = c1
	f = 0
	g = 992
	goto a
bJ:
	ht = m.Env.PyObject_SetAttr(m, c, cY, cX)
	a = m.M
	c0 = ht
	goto bK
bL:
	hu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[390])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if c3 == 0 {
		goto bM
	}
	hw = m.G5
	hx = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, hw)
	a = m.M
	c4 = hx
bN:
	c5 = 0
	if c5 <= c4 {
		goto bO
	}
	e = c5
	f = 0
	g = 994
	goto a
bM:
	hy = m.G5
	hz = m.Env.PyObject_SetAttr(m, c, c2, hy)
	a = m.M
	c4 = hz
	goto bN
bO:
	hA = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[391])))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hB)+76))
	if c7 == 0 {
		goto bP
	}
	hC = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c, c6, bO)
	a = m.M
	c8 = hC
bQ:
	bb = 0
	if bb <= c8 {
		goto bR
	}
	e = bb
	f = 0
	g = 996
	goto a
bP:
	hD = m.Env.PyObject_SetAttr(m, c, c6, bO)
	a = m.M
	c8 = hD
	goto bQ
bR:
	hE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[392])))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if da == 0 {
		goto bS
	}
	hG = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c9)
	a = m.M
	w = hG
bT:
	if w != 0 {
		goto bU
	}
	e = bb
	f = 0
	g = 997
	goto a
bS:
	hH = m.Env.PyObject_GetAttr(m, d, c9)
	a = m.M
	w = hH
	goto bT
bU:
	hI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[393])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+76))
	if dc == 0 {
		goto bV
	}
	hK = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, w)
	a = m.M
	dd = hK
bW:
	de = 0
	if de <= dd {
		goto bX
	}
	J = w
	K = 997
	L = de
	goto e
bV:
	hL = m.Env.PyObject_SetAttr(m, c, db, w)
	a = m.M
	dd = hL
	goto bW
bX:
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto Y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	bc = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[394])))
	hO = m.Env.PyObject_HasAttrWithError(m, d, hN)
	a = m.M
	switch hO + 1 {
	case 0:
		e = bc
		f = bc
		g = 999
		goto a
	case 1:
		goto bY
	default:
	}
	hP = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[394])))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if di == 0 {
		goto bZ
	}
	hR = m.T0[di].(func(*base.Module, int32, int32) int32)(m, d, dh)
	a = m.M
	x = hR
b0:
	if x != 0 {
		goto b1
	}
	e = bc
	f = 0
	g = 1000
	goto a
l:
	id = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[395])))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ie)+76))
	if dJ == 0 {
		goto b2
	}
	ig = m.G24
	ih = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, c, dI, ig)
	a = m.M
	dK = ih
b3:
	dL = 0
	if dL <= dK {
		goto b4
	}
	e = dL
	f = 0
	g = 1005
	goto a
bY:
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[396])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h8)+76))
	if dF == 0 {
		goto b5
	}
	h9 = m.G5
	ia = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, h9)
	a = m.M
	dG = ia
b6:
	dH = 0
	if dH <= dG {
		goto l
	}
	e = dH
	f = 0
	g = 1003
	goto a
bZ:
	hS = m.Env.PyObject_GetAttr(m, d, dh)
	a = m.M
	x = hS
	goto b0
b1:
	hT = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[396])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if dk == 0 {
		goto b7
	}
	hV = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, x)
	a = m.M
	dl = hV
b8:
	dm = 0
	if dm <= dl {
		goto b9
	}
	J = x
	K = 1000
	L = dm
	goto e
b7:
	hW = m.Env.PyObject_SetAttr(m, c, dj, x)
	a = m.M
	dl = hW
	goto b8
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto Z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	dp = 1001
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[397])))
	y = Fn11250(m, hY)
	a = m.M
	if y == 0 {
		p = dp
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h0 = m.G28
	if hZ == h0 {
		goto ca
	}
	af = y
	bf = 0
	du = b + 68
	dv = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	F = Fn11261(m, af, du, dv)
	a = m.M
	Fn11230(m, bf)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	if F == 0 {
		p = dp
		goto c
	}
	h3 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[398])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(h4)+76))
	if dz == 0 {
		goto cc
	}
	h5 = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, F)
	a = m.M
	dA = h5
cd:
	dB = 0
	if dB <= dA {
		goto ce
	}
	J = F
	K = 1001
	L = dB
	goto e
ca:
	bd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	be = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dq {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dq + 1
cf:
	dr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dr + 1
cg:
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	af = bd
	bf = be
	du = b + 64
	dv = 2
	goto cb
cc:
	h6 = m.Env.PyObject_SetAttr(m, c, dy, F)
	a = m.M
	dA = h6
	goto cd
ce:
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dC {
		goto l
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dD
	if dD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto l
b5:
	ib = m.G5
	ic = m.Env.PyObject_SetAttr(m, c, dE, ib)
	a = m.M
	dG = ic
	goto b6
b2:
	ii = m.G24
	ij = m.Env.PyObject_SetAttr(m, c, dI, ii)
	a = m.M
	dK = ij
	goto b3
b4:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, R, b+140, b+136, b+132)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dM + 1
ch:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = m.Env.PyObject_VectorcallMethod(m, il, b+64, int32(-2147483647), bg)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	dP = 1007
	if n == 0 {
		j = bg
		k = dP
		goto b
	}
	im = m.G23
	if n == im {
		goto ad
	}
	in = m.G24
	if n == in {
		goto ad
	}
	io = m.G5
	if n != io {
		goto ci
	}
ad:
	ip = m.G23
	dR = base.B2i32(n == ip)
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto ae
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	if dR == 0 {
		goto af
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dU + 1
ck:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	G = m.Env.PyObject_VectorcallMethod(m, ir, b+64, int32(-2147483647), bh)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	dX = 1008
	if G == 0 {
		j = bh
		k = dX
		goto b
	}
	is = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[401])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(it)+76))
	if dZ == 0 {
		goto cl
	}
	iu = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, G)
	a = m.M
	d0 = iu
cm:
	if 0 <= d0 {
		goto cn
	}
	j = G
	k = dX
b:
	Fn11230(m, j)
	a = m.M
	i8 = m.G4
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = Fn11251(m, R, i9)
	a = m.M
	if ja == 0 {
		goto co
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+88))
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = eD
	if ar == eD {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11254(m, R, jb, jc, jd)
	a = m.M
cp:
	jk = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[402])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jl)+76))
	if eH == 0 {
		goto cq
	}
	jm = m.G5
	jn = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, jm)
	a = m.M
	eI = jn
cr:
	eJ = 0
	if eJ <= eI {
		goto cs
	}
	e = eJ
	f = 0
	g = 1017
	goto a
af:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11230(m, jh)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	ji = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11230(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	jj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11230(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	goto cp
ci:
	dQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dQ {
		dR = dQ
		goto cj
	}
	j = n
	k = dP
	goto b
cl:
	iv = m.Env.PyObject_SetAttr(m, c, dY, G)
	a = m.M
	d0 = iv
	goto cm
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	iw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[378])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if d4 == 0 {
		goto ct
	}
	iy = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, d, d3)
	a = m.M
	z = iy
cu:
	d5 = 1009
	if z != 0 {
		goto cv
	}
	j = 0
	k = d5
	goto b
ct:
	iz = m.Env.PyObject_GetAttr(m, d, d3)
	a = m.M
	z = iz
	goto cu
cv:
	iA = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[403])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if d7 == 0 {
		goto cw
	}
	iC = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, c, d6, z)
	a = m.M
	d8 = iC
cx:
	if d8 < 0 {
		j = z
		k = d5
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d9 {
		goto ai
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	if ea != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	iE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[380])))
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if ec == 0 {
		goto cy
	}
	iG = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, d, eb)
	a = m.M
	A = iG
cz:
	ed = 1010
	if A != 0 {
		goto cA
	}
	j = 0
	k = ed
	goto b
cw:
	iD = m.Env.PyObject_SetAttr(m, c, d6, z)
	a = m.M
	d8 = iD
	goto cx
cy:
	iH = m.Env.PyObject_GetAttr(m, d, eb)
	a = m.M
	A = iH
	goto cz
cA:
	iI = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[404])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if ef == 0 {
		goto cB
	}
	iK = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, A)
	a = m.M
	eg = iK
cC:
	if eg < 0 {
		j = A
		k = ed
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aj
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	iM = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[398])))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if ek == 0 {
		goto cD
	}
	iO = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, c, ej)
	a = m.M
	B = iO
cE:
	el = 1011
	if B != 0 {
		goto cF
	}
	j = 0
	k = el
	goto b
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ee, A)
	a = m.M
	eg = iL
	goto cC
cD:
	iP = m.Env.PyObject_GetAttr(m, c, ej)
	a = m.M
	B = iP
	goto cE
cF:
	iQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[405])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if en == 0 {
		goto cG
	}
	iS = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, c, em, B)
	a = m.M
	eo = iS
cH:
	if eo < 0 {
		j = B
		k = el
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto ak
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	iU = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[396])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if es == 0 {
		goto cI
	}
	iW = m.T0[es].(func(*base.Module, int32, int32) int32)(m, c, er)
	a = m.M
	C = iW
cJ:
	et = 1012
	if C != 0 {
		goto cK
	}
	j = 0
	k = et
	goto b
cG:
	iT = m.Env.PyObject_SetAttr(m, c, em, B)
	a = m.M
	eo = iT
	goto cH
cI:
	iX = m.Env.PyObject_GetAttr(m, c, er)
	a = m.M
	C = iX
	goto cJ
cK:
	iY = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[406])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+76))
	if ev == 0 {
		goto cL
	}
	i0 = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, c, eu, C)
	a = m.M
	ew = i0
cM:
	if ew < 0 {
		j = C
		k = et
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ex {
		goto al
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ey
	if ey != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	i2 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[395])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(i3)+76))
	if eA == 0 {
		goto cN
	}
	i4 = m.G23
	i5 = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, c, ez, i4)
	a = m.M
	eB = i5
cO:
	eC = 0
	if eC <= eB {
		goto af
	}
	j = eC
	k = 1013
	goto b
cL:
	i1 = m.Env.PyObject_SetAttr(m, c, eu, C)
	a = m.M
	ew = i1
	goto cM
cN:
	i6 = m.G23
	i7 = m.Env.PyObject_SetAttr(m, c, ez, i6)
	a = m.M
	eB = i7
	goto cO
co:
	je = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11254(m, R, je, jf, jg)
	a = m.M
	p = k
	goto c
cq:
	jo = m.G5
	jp = m.Env.PyObject_SetAttr(m, c, eG, jo)
	a = m.M
	eI = jp
	goto cr
cs:
	jq = m.G23
	if i == jq {
		goto am
	}
	jr = m.G24
	if i == jr {
		goto am
	}
	js = m.G5
	if i != js {
		goto cP
	}
am:
	jt = m.G23
	eM = base.B2i32(i == jt)
cQ:
	if eM != 0 {
		goto cR
	}
	eN = 0
	bm = eN
	bn = eN
cS:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		Z = bm
		aa = bn
		ab = ft
		goto K
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	Z = bm
	aa = bn
	ab = fv
	goto K
cP:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if eK <= eL {
		eM = eL
		goto cQ
	}
	e = eK
	f = 0
	g = 1018
	goto a
cR:
	ju = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[407])))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if eP == 0 {
		goto cT
	}
	jw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, d, eO)
	a = m.M
	D = jw
cU:
	if D != 0 {
		goto cV
	}
	p = 1019
	goto c
cT:
	jx = m.Env.PyObject_GetAttr(m, d, eO)
	a = m.M
	D = jx
	goto cU
cV:
	eQ = 1019
	eR = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[408])))
	S = Fn11250(m, jz)
	a = m.M
	if S == 0 {
		eS = 0
		ai = eS
		aj = eR
		Y = D
		ak = eQ
		al = eS
		goto k
	}
	o = Fn11495(m, D, S)
	a = m.M
	if o == 0 {
		ai = 0
		aj = eR
		Y = D
		ak = eQ
		al = S
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eT {
		goto an
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eU
	if eU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eV {
		goto ao
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eW
	if eW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	jA = m.G23
	if o == jA {
		goto ap
	}
	jB = m.G24
	if o == jB {
		goto ap
	}
	jC = m.G5
	if o != jC {
		goto cW
	}
ap:
	jD = m.G23
	eY = base.B2i32(o == jD)
cX:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto aq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	jE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eY == 0 {
		goto cY
	}
	jF = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[409])))
	if as == 0 {
		goto cZ
	}
	jG = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, e1)
	a = m.M
	H = jG
c0:
	if H != 0 {
		goto c1
	}
	p = 1021
	goto c
cW:
	eX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= eX {
		eY = eX
		goto cX
	}
	aw = 1019
	X = o
	goto z
ar:
	fs = 0
	ax = fs
	ay = fs
	az = fq
	aA = fr
	goto N
f:
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
c2:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483647), bj)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto as
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if ag != 0 {
		goto c3
	}
	e = q
	f = bj
	g = 1025
	goto a
at:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	q = fb
	goto f
cY:
	jM = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[394])))
	if as == 0 {
		goto c4
	}
	jN = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, e6)
	a = m.M
	I = jN
c5:
	if I != 0 {
		goto c6
	}
	p = 1024
	goto c
cZ:
	jH = m.Env.PyObject_GetAttr(m, d, e1)
	a = m.M
	H = jH
	goto c0
c1:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[411])))
	T = Fn11489(m, H, jJ, 8, 0)
	a = m.M
	if T == 0 {
		aw = 1021
		X = H
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		goto au
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[412])))
	at = Fn11490(m, T, jL, 255)
	a = m.M
	if at == 0 {
		fq = 1021
		fr = T
		goto ar
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e4 {
		q = at
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e5
	if e5 == 0 {
		fb = at
		fc = T
		goto at
	}
	q = at
	goto f
c4:
	jO = m.Env.PyObject_GetAttr(m, d, e6)
	a = m.M
	I = jO
	goto c5
c6:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[413])))
	U = Fn11489(m, I, jQ, 24, 0)
	a = m.M
	if U == 0 {
		aw = 1024
		X = I
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto av
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[412])))
	au = Fn11490(m, U, jS, 255)
	a = m.M
	if au == 0 {
		fq = 1024
		fr = U
		goto ar
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		q = au
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		q = au
		goto f
	}
	fb = au
	fc = U
	goto at
c3:
	fg = Fn11460(m, ag, q)
	a = m.M
	if 0 <= fg {
		goto c7
	}
	W = 1026
g:
	e = q
	f = ag
	g = W
	goto a
c7:
	if fg == 0 {
		bm = q
		bn = ag
		goto cS
	}
	jV = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[414])))
	jW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if fi == 0 {
		goto c8
	}
	jX = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, d, fh)
	a = m.M
	r = jX
c9:
	if r != 0 {
		goto da
	}
	W = 1027
	goto g
c8:
	jY = m.Env.PyObject_GetAttr(m, d, fh)
	a = m.M
	r = jY
	goto c9
da:
	jZ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[415])))
	j0 = m.G5
	if bk == j0 {
		goto db
	}
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	j2 = m.G11
	if fj == j2 {
		goto aw
	}
	if j1&268435456 == 0 {
		goto aw
	}
db:
	j3 = m.Env.PyNumber_Remainder(m, bk, r)
	a = m.M
	V = j3
dc:
	if V != 0 {
		goto dd
	}
	ai = q
	aj = ag
	Y = r
	ak = 1027
	al = 0
	goto k
aw:
	j4 = m.Env.PyUnicode_Format(m, bk, r)
	a = m.M
	V = j4
	goto dc
dd:
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto ax
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	ah = Fn11261(m, j6, b+68, -2147483647)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fm {
		goto ay
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fn
	if fn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	av = 1027
	if ah == 0 {
		W = av
		goto g
	}
	bl = 0
	Fn11302(m, ah, bl, bl, bl)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		W = av
		goto g
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		W = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	W = av
	goto g
}
func Fn11611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, gb, b, bd, be, bf, b0, bg, b1, bh, b2, bi, b3, bj, b4, gc int32
	var gd, b5, ge, b6, gf, b7, aA, b8, gg, b9, gh, ca, aB, cb, gi, cc int32
	var gj, cd, aC, gk, bk, gl, bl, aD, ce, cf, aE, cg, ch, ci, aF, cj int32
	var bm, bn, bo, bp, ck, bq, cl, gm, cm, gn, cn, br, gp, co, gq, cp int32
	var bs, gr, cq, gs, cr, ae, gt, cs, ct, gu, gv, gw, G, af, H, cu int32
	var d, o, gx, cv, gy, cw, gz, gA, j, gB, gC, gD, gE, cx, cy, cz int32
	var cA, cB, bt, gF, gG, aG, gH, gI, ag, T, cC, cD, gJ, cE, gK, cF int32
	var gL, gM, k, gN, gO, gP, gQ, cG, cH, cI, cJ, cK, bu, gR, gS, aH int32
	var gT, gU, ah, U, cL, cM, cN, gV, bv, gW, ai, cO, cP, gX, gY, gZ int32
	var cQ, bw, I, g0, cR, g1, cS, g2, g3, p, V, cT, cU, g4, cV, g5 int32
	var cW, g6, g7, J, g8, g9, aI, bx, cX, cY, cZ, c0, c1, aj, q, c2 int32
	var ha, B, c3, c, c4, c5, c6, c7, c8, c9, da, db, ak, dc, al, hb int32
	var hc, r, dd, de, hd, he, hf, hg, df, am, dg, dh, e, f, di, dj int32
	var dk, dl, dm, dn, do, hh, dp, hi, hj, dq, dr, ds, dt, du, hk, dv int32
	var hl, hm, dw, dx, dy, hn, ho, dz, aJ, dA, dB, dC, dD, hp, hq, dE int32
	var hr, dF, hs, ht, dG, dH, hu, dI, hv, dJ, hw, hx, C, hy, dK, hz int32
	var dL, hA, hB, dM, dN, dO, hC, hD, dP, hE, dQ, hF, hG, dR, dS, hH int32
	var dT, hI, dU, hJ, hK, D, hL, dV, hM, dW, hN, hO, dX, dY, dZ, by int32
	var hP, d0, aK, bz, hQ, hR, hS, d1, d2, hT, hU, g, bA, d3, hV, d4 int32
	var d5, K, hW, d6, d7, d8, h, d9, hX, ea, eb, L, ec, ed, ee, aL int32
	var hY, N, ef, hZ, aM, aN, eg, eh, ei, ej, an, ek, el, W, em, O int32
	var en, eo, ep, eq, er, es, et, aO, eu, ev, h0, h1, bB, l, ew, ex int32
	var h2, h3, i, bC, h4, h5, y, h6, h7, aP, bD, ey, ez, eA, eB, ao int32
	var bE, eC, eD, eE, X, eF, eG, eH, eI, eJ, aQ, aR, h8, h9, E, eK int32
	var ia, eL, ib, eM, ic, id, s, eN, eO, ie, ig, aS, aT, eP, eQ, eR int32
	var eS, ap, bF, eT, eU, ih, ii, aq, eV, eW, eX, ij, ik, bG, bH, bI int32
	var eY, bJ, bK, Y, ar, z, eZ, e0, e1, e2, il, im, in, io, e3, e4 int32
	var aU, ip, iq, ir, is, it, as, e5, e6, iu, iv, bL, e7, e8, iw, aV int32
	var aW, ix, iy, iz, e9, fa, bM, fb, fc, F, P, iA, iB, fd, fe, bN int32
	var bO, bP, at, A, ff, fg, fh, fi, iC, iD, iE, iF, iG, bQ, fj, fk int32
	var iH, bR, iI, iJ, iK, bS, iL, iM, iN, iO, bT, iP, iQ, iR, iS, au int32
	var fl, fm, fn, fo, iT, iU, bU, fp, fq, iV, iW, n, t, u, fr, fs int32
	var bV, iX, iY, iZ, aX, aY, ft, fu, fv, v, w, x, Z, aa, ab, ac int32
	var aZ, fw, fx, fy, fz, fA, fB, bW, bX, bY, fC, a0, fD, fE, a1, fF int32
	var fG, fH, bZ, av, aw, ax, ay, fI, fJ, Q, R, S, fK, fL, fM, fN int32
	var a2, fO, fP, a3, fQ, fR, a4, fS, fT, a5, fU, fV, a6, fW, fX, fY int32
	var a7, i0, i1, i2, a8, fZ, f0, a9, f1, f2, ba, f3, f4, bb, f5, f6 int32
	var bc, f7, f8, f9, az int32
	var ga, i3, i4, i5 int64
	_, _, _ = gt, gw, i2
	ad = 0
	gb = m.G0
	b = gb - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ga
	bd = m.G1
	i3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i5
	if l3 == ad {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto k
	}
	if be == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 21592
	gt = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	cs = ae + 4913
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aQ
	}
	ct = 5
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, ae+102398, b)
	a = m.M
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f1 {
		goto l
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f2
	if f2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto m
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f3 {
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f4
	if f4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f5 {
		goto n
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f6
	if f6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f7 {
		goto o
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f8
	if f8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	f9 = m.G1
	Fn11252(m, f9+49891, 2000, f9+2891)
	a = m.M
	az = 0
h:
	m.G0 = b + 160
	return az
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fZ {
		goto g
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f0
	if f0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 21592
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, a7+102398, b+32)
	a = m.M
	goto k
e:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	gx = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[419])))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cw == o {
		goto aS
	}
	gz = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, d, cv)
	a = m.M
	j = gz
aT:
	if j != 0 {
		goto aU
	}
	e = 0
	f = 2004
a:
	di = 0
	Z = di
	aa = e
	ab = di
	ac = f
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fw {
		goto p
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fx
	if fx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	bW = Z
	bX = aa
	bY = ab
	fC = ac
aV:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	fH = m.G1
	Fn11252(m, fH+49891, fC, fH+2891)
	a = m.M
	bZ = 0
	if bW == bZ {
		Q = bZ
		R = bX
		S = bY
		goto s
	}
	av = bZ
	aw = bW
	ax = bX
	ay = bY
M:
	fI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fI {
		Q = av
		R = ax
		S = ay
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fJ
	if fJ != 0 {
		Q = av
		R = ax
		S = ay
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Q = av
	R = ax
	S = ay
s:
	if S == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if R == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fQ {
		goto w
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fR
	if fR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto x
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fS {
		goto x
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fT
	if fT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto y
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto y
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fV
	if fV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		az = Q
		goto h
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fW {
		az = Q
		goto h
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fX
	if fX != 0 {
		az = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	az = Q
	goto h
F:
	bl = 0
	switch l2 + -2 {
	case 0:
		bm = ad
		bn = bl
		bo = bl
		goto N
	case 1:
		ch = ad
		ci = bl
		goto O
	case 2:
		cf = ad
		goto P
	case 3:
		goto aW
	default:
		goto aN
	}
G:
	gc = m.G1
	gd = Fn11405(m, l3, l1+l2<<2, b+64, b+96, l2, be, gc+50120)
	a = m.M
	if gd < 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b5 != 0 {
		aA = b5
		goto aX
	}
	ge = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < b6 {
		goto aY
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = b6 + 1
aY:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	aA = b7
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 != 0 {
		aB = b8
		goto aZ
	}
	gg = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b9 {
		goto a0
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = b9 + 1
a0:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	aB = ca
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb != 0 {
		aC = cb
		goto a1
	}
	gi = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < cc {
		goto a2
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = cc + 1
a2:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	aC = cd
a1:
	if 1 < uint32(l2) {
		G = aC
		af = aA
		H = aB
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gk == 0 {
		fY = l2
		goto L
	}
	bk = l2 + 1
	if bk == 2 {
		G = aC
		af = aA
		H = aB
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b+96+bk<<2)))
	if gl == 0 {
		fY = bk
		goto L
	}
	G = aC
	af = aA
	H = aB
	goto e
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	goto G
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b3 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b2 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	goto I
K:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b1 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	goto J
aM:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b0 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	goto K
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bn != 0 {
		br = bn
		goto ba
	}
	gm = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < cm {
		goto bb
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = cm + 1
bb:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	br = cn
ba:
	if bo != 0 {
		bs = bo
		goto bc
	}
	gp = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < co {
		goto bd
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = co + 1
bd:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	bs = cp
bc:
	if bm != 0 {
		G = bm
		af = br
		H = bs
		goto e
	}
	gr = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < cq {
		goto be
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = cq + 1
be:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	G = cr
	af = br
	H = bs
	goto e
O:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	bm = ch
	bn = aF
	bo = ci
	goto N
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ch = cf
	ci = aE
	goto O
aW:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ce {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cf = aD
	goto P
aO:
	cs = ae + 5666
	goto aP
aQ:
	ct = 2
	goto aR
aS:
	gA = m.Env.PyObject_GetAttr(m, d, cv)
	a = m.M
	j = gA
	goto aT
Q:
	fB = 0
	bW = fz
	bX = fB
	bY = fB
	fC = fA
	goto aV
R:
	fz = 0
	fA = fy
	goto Q
b:
	Z = v
	aa = w
	ab = 0
	ac = x
	goto f
z:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		av = ft
		aw = c
		ax = aX
		ay = aY
		goto M
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	av = fv
	aw = c
	ax = aX
	ay = aY
	goto M
S:
	v = t
	w = 0
	x = u
	goto b
bi:
	Fn11230(m, bN)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	Fn11230(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	Fn11230(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	iX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11254(m, aO, iX, iY, iZ)
	a = m.M
	aX = F
	aY = O
	goto z
c:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto S
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = t
	w = 0
	x = u
	goto b
T:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if dj == 0 {
		goto bj
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[388])))
	do = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[378])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dp == 0 {
		goto bk
	}
	hi = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, dn)
	a = m.M
	dq = hi
bl:
	dr = 0
	if dr <= dq {
		goto bm
	}
	v = c
	w = dr
	x = 2016
	goto b
aU:
	gB = m.G23
	if j == gB {
		goto V
	}
	gC = m.G24
	if j == gC {
		goto V
	}
	gD = m.G5
	if j != gD {
		goto bn
	}
V:
	gE = m.G23
	cz = base.B2i32(j == gE)
bo:
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	if cz != 0 {
		goto bp
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	aG = 2005
	gH = m.G35
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	ag = Fn11261(m, gI, b+68, -2147483647)
	a = m.M
	if ag == bt {
		e = bt
		f = aG
		goto a
	}
	T = 0
	Fn11302(m, ag, T, T, T)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		e = T
		f = aG
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		e = T
		f = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	e = T
	f = aG
	goto a
bn:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cx <= cy {
		cz = cy
		goto bo
	}
	n = j
	t = cx
	u = 2004
	goto c
bp:
	gJ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[420])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if cF == 0 {
		goto bq
	}
	gL = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	k = gL
br:
	if k != 0 {
		goto bs
	}
	e = 0
	f = 2007
	goto a
bq:
	gM = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	k = gM
	goto br
bs:
	gN = m.G23
	if k == gN {
		goto X
	}
	gO = m.G24
	if k == gO {
		goto X
	}
	gP = m.G5
	if k != gP {
		goto bt
	}
X:
	gQ = m.G23
	cI = base.B2i32(k == gQ)
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	if cI == 0 {
		goto bv
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	aH = 2008
	gT = m.G35
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	ah = Fn11261(m, gU, b+68, -2147483647)
	a = m.M
	if ah == bu {
		e = bu
		f = aH
		goto a
	}
	U = 0
	Fn11302(m, ah, U, U, U)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		e = U
		f = aH
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		e = U
		f = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = U
	f = aH
	goto a
bt:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cG <= cH {
		cI = cH
		goto bu
	}
	n = k
	t = cG
	u = 2007
	goto c
bv:
	cN = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[382])))
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[421])))
	gW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bv, gW)
	a = m.M
	if ai == 0 {
		goto bw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	I = ai
by:
	g0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[422])))
	g1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cS == 0 {
		goto bz
	}
	g2 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, I, cR)
	a = m.M
	p = g2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	V = 2012
	if p != 0 {
		goto bB
	}
	e = 0
	f = V
	goto a
bw:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto Z
	}
	gX = m.G17
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cP, gY)
	a = m.M
	if gZ != 0 {
		goto bC
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cQ
	fz = cQ
	fA = 2012
	goto Q
Z:
	bw = Fn11271(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	if bw != 0 {
		I = bw
		goto by
	}
	fy = 2012
	goto R
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bz:
	g3 = m.Env.PyObject_GetAttr(m, I, cR)
	a = m.M
	p = g3
	goto bA
bB:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	g4 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[423])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cW == 0 {
		goto bD
	}
	g6 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	J = g6
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	if J != 0 {
		goto bF
	}
	fy = 2013
	goto R
bD:
	g7 = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	J = g7
	goto bE
bF:
	g8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g9 = m.G28
	if g8 == g9 {
		goto bG
	}
	c1 = b + 64 | 4
	aj = p
	q = 0
	c2 = -2147483646
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ha = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	if B == 0 {
		goto bI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c3 + 1
bJ:
	c = m.Env.PyObject_Vectorcall(m, aj, c1, c2, B)
	a = m.M
	if q == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	if c == ak {
		Z = ak
		aa = ak
		ab = ak
		ac = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bK:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, hc, b+64, int32(-2147483647), al)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if r != 0 {
		goto bL
	}
	v = c
	w = al
	x = 2015
	goto b
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cX + 1
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cY {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cY + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	c1 = b + 64
	aj = aI
	q = bx
	c2 = 3
	goto bH
bI:
	am = 0
	if q == am {
		e = am
		f = V
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		e = am
		f = V
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		e = am
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = am
	f = V
	goto a
bL:
	hd = m.G23
	if r == hd {
		goto ag
	}
	he = m.G24
	if r == he {
		goto ag
	}
	hf = m.G5
	if r != hf {
		goto bO
	}
ag:
	hg = m.G23
	dj = base.B2i32(r == hg)
	goto T
bO:
	df = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= df {
		dj = df
		goto T
	}
	n = r
	t = c
	u = 2015
	goto c
bj:
	hp = m.G5
	if H == hp {
		goto bP
	}
	hq = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[376])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if dF == 0 {
		goto bQ
	}
	hs = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, H)
	a = m.M
	dG = hs
bR:
	dH = 0
	if dH <= dG {
		goto i
	}
	Z = c
	aa = 0
	ab = dH
	ac = 2021
	goto f
bk:
	hj = m.Env.PyObject_SetAttr(m, c, do, dn)
	a = m.M
	dq = hj
	goto bl
bm:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[388])))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[394])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hk)+76))
	if dv == 0 {
		goto bS
	}
	hl = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, dt)
	a = m.M
	dw = hl
bT:
	dx = 0
	if dx <= dw {
		goto bU
	}
	v = c
	w = dx
	x = 2017
	goto b
bS:
	hm = m.Env.PyObject_SetAttr(m, c, du, dt)
	a = m.M
	dw = hm
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dz = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, ho, b+64, int32(-2147483646), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aJ == 0 {
		v = c
		w = dz
		x = 2018
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	aX = 0
	aY = 0
	goto z
i:
	hC = m.G5
	if G == hC {
		goto bW
	}
	hD = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[429])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dQ == 0 {
		goto bX
	}
	hF = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, G)
	a = m.M
	dR = hF
bY:
	dS = 0
	if dS <= dR {
		goto j
	}
	v = c
	w = dS
	x = 2026
	goto b
bP:
	hu = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[430])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dJ == 0 {
		goto bZ
	}
	hw = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	C = hw
b0:
	if C != 0 {
		goto b1
	}
	v = c
	w = al
	x = 2023
	goto b
bQ:
	ht = m.Env.PyObject_SetAttr(m, c, dE, H)
	a = m.M
	dG = ht
	goto bR
bZ:
	hx = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	C = hx
	goto b0
b1:
	hy = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[376])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if dL == 0 {
		goto b2
	}
	hA = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, C)
	a = m.M
	dM = hA
b3:
	if 0 <= dM {
		goto b4
	}
	n = C
	t = c
	u = 2023
	goto c
b2:
	hB = m.Env.PyObject_SetAttr(m, c, dK, C)
	a = m.M
	dM = hB
	goto b3
b4:
	dN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dN {
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dO
	if dO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	by = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hP
	d0 = b + 68
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[432])))
	bz = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[433])))
	if bz != hQ {
		goto b5
	}
	d1 = 24
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(aK+d1)))
	if d2 == 0 {
		goto aj
	}
	hT = m.T0[d2].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, d0, -2147483646, 0)
	a = m.M
	g = hT
b7:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	d3 = 2030
	if g == bA {
		v = c
		w = bA
		x = d3
		goto b
	}
	hV = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[434])))
	K = m.Env.X_PyType_Lookup(m, d4, d5)
	a = m.M
	if K == 0 {
		goto b8
	}
	hW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hW)+136))
	if d6 != 0 {
		goto b9
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		h = K
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d7 + 1
	h = K
ak:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	hX = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[435])))
	L = m.Env.X_PyType_Lookup(m, ea, eb)
	a = m.M
	if L == d9 {
		goto ca
	}
	ec = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+136))
	if ed != 0 {
		goto cb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ee + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	N = L
	ef = ec
cd:
	hZ = m.G28
	if ef == hZ {
		goto ce
	}
	an = N
	ek = b + 68
	el = -2147483648
	W = 0
cf:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	O = Fn11261(m, an, ek, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if W == em {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < en {
		goto B
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eo
	if eo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ep {
		goto al
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eq
	if eq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	if O == er {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < es {
		goto am
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = et
	if et != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, aO, b+144, b+140, b+136)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ev = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bB = 0
	l = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483645), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto an
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if l != 0 {
		goto ch
	}
	F = bB
	P = 0
d:
	Fn11230(m, P)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn11230(m, iA)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn11230(m, iB)
	a = m.M
	fd = 2030
	fe = m.G1
	Fn11252(m, fe+49891, fd, fe+2891)
	a = m.M
	Fn11253(m, aO, b+156, b+152, b+148)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	at = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if at == 0 {
		goto D
	}
	A = Fn11303(m, h, at, 0)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	fh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ap:
	if A == 0 {
		goto D
	}
	iC = m.G23
	if A == iC {
		goto aq
	}
	iD = m.G24
	if A == iD {
		goto aq
	}
	iE = m.G5
	if A != iE {
		goto ci
	}
aq:
	iF = m.G23
	bQ = base.B2i32(A == iF)
cj:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	if bQ < 0 {
		goto D
	}
	if bQ != 0 {
		goto bi
	}
	iH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11293(m, iH, bN, bO, bP)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
D:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11254(m, aO, iI, iJ, iK)
	a = m.M
	Z = c
	aa = F
	ab = O
	ac = fd
	goto f
bW:
	hH = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[438])))
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dU == 0 {
		goto ck
	}
	hJ = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	D = hJ
cl:
	if D != 0 {
		goto cm
	}
	v = c
	w = al
	x = 2028
	goto b
bX:
	hG = m.Env.PyObject_SetAttr(m, c, dP, G)
	a = m.M
	dR = hG
	goto bY
ck:
	hK = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	D = hK
	goto cl
cm:
	hL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[429])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hM)+76))
	if dW == 0 {
		goto cn
	}
	hN = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, c, dV, D)
	a = m.M
	dX = hN
co:
	if 0 <= dX {
		goto cp
	}
	n = D
	t = c
	u = 2028
	goto c
cn:
	hO = m.Env.PyObject_SetAttr(m, c, dV, D)
	a = m.M
	dX = hO
	goto co
cp:
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto j
aj:
	hU = m.Env.PyObject_VectorcallDict(m, aK, d0, int32(-2147483646), int32(0))
	a = m.M
	g = hU
	goto b7
b5:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+85)))
	if hR&8 == 0 {
		goto aj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	d1 = hS
	goto b6
as:
	n = g
	t = c
	u = 2030
	goto c
b8:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, d5)
	a = m.M
	goto as
b9:
	d8 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, K, g, d4)
	a = m.M
	if d8 == 0 {
		goto as
	}
	h = d8
	goto ak
C:
	bU = 2030
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fp {
		n = g
		t = c
		u = bU
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fq
	if fq != 0 {
		n = g
		t = c
		u = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = g
	t = c
	u = bU
	goto c
ca:
	iT = m.G4
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetObject(m, iU, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto C
cb:
	aL = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, L, g, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	if aL == 0 {
		goto C
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	N = aL
	ef = hY
	goto cd
ce:
	aM = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg + 1
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eh + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	an = aN
	ek = b + 64
	el = 1
	W = aM
	goto cf
au:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11230(m, iO)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	iP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11230(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11230(m, iQ)
	a = m.M
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[439])))
	au = Fn11303(m, h, iS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto av
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if au != 0 {
		goto cs
	}
	Z = c
	aa = X
	ab = O
	ac = d3
	goto f
ct:
	Fn11230(m, bJ)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	Fn11230(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	Fn11230(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	iL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11254(m, aQ, iL, iM, iN)
	a = m.M
	goto au
ch:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[434])))
	i = Fn11448(m, l, h3)
	a = m.M
	if i == 0 {
		F = bB
		P = l
		goto d
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[435])))
	y = Fn11448(m, l, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	if y == bC {
		goto aw
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h7 = m.G28
	if h6 == h7 {
		goto cu
	}
	ao = y
	bE = bC
	eC = b + 68
	eD = -2147483648
cv:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	X = Fn11261(m, ao, eC, eD)
	a = m.M
	Fn11230(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto ax
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ax:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	if X == eH {
		goto aw
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11249(m, aQ, b+132, b+128, b+124)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[440])))
	E = Fn11250(m, h9)
	a = m.M
	if E != 0 {
		goto cw
	}
	eK = 0
	bG = eK
	bH = eK
	bI = aR
az:
	Fn11230(m, bH)
	a = m.M
	Fn11230(m, bG)
	a = m.M
	Fn11230(m, bI)
	a = m.M
	eY = m.G1
	Fn11252(m, eY+49891, 2031, eY+2891)
	a = m.M
	Fn11253(m, aQ, b+148, b+152, b+156)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	Y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	ar = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ar == 0 {
		aW = Y
		goto E
	}
	z = Fn11303(m, i, ar, 0)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e1 {
		goto aB
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2
	if e2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if z == 0 {
		aW = Y
		goto E
	}
	il = m.G23
	if z == il {
		goto aC
	}
	im = m.G24
	if z == im {
		goto aC
	}
	in = m.G5
	if z != in {
		goto cx
	}
aC:
	io = m.G23
	bL = base.B2i32(z == io)
cy:
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e7 {
		goto aD
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	if bL < 0 {
		aW = Y
		goto E
	}
	if bL != 0 {
		goto ct
	}
	iw = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11293(m, iw, bJ, bK, Y)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = aV
E:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11254(m, aQ, ix, iy, iz)
	a = m.M
	F = X
	P = aW
	goto d
aw:
	bM = 0
	fb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fb {
		F = bM
		P = l
		goto d
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fc
	if fc != 0 {
		F = bM
		P = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	F = bM
	P = l
	goto d
cu:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ey {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ey + 1
cz:
	ez = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ez {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	eA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	ao = aP
	bE = bD
	eC = b + 64
	eD = 1
	goto cv
cB:
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto aF
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fa
	if fa != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto au
cx:
	iv = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bL = iv
	goto cy
cC:
	e3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	ip = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11230(m, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	iq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11230(m, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aU
	ir = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11230(m, ir)
	a = m.M
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[439])))
	as = Fn11303(m, i, it, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	e5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e5 {
		goto aH
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e6
	if e6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if as != 0 {
		goto cB
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	F = X
	P = iu
	goto d
cw:
	ia = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[441])))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if eM == 0 {
		goto cD
	}
	ic = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, E, eL)
	a = m.M
	s = ic
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	if s != 0 {
		goto cF
	}
	bG = 0
	bH = E
	bI = aR
	goto az
cD:
	id = m.Env.PyObject_GetAttr(m, E, eL)
	a = m.M
	s = id
	goto cE
cF:
	eN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	ie = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ig = m.G28
	if ie == ig {
		goto cG
	}
	ap = s
	bF = 0
	eT = -2147483645
	eU = b + 64 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ii
	aq = Fn11261(m, ap, eU, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	Fn11230(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eV {
		goto aJ
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eW
	if eW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aJ:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eX
	if aq != 0 {
		goto cC
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bG = ik
	bH = eX
	bI = ij
	goto az
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eP + 1
cI:
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	eR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eR {
		goto aK
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eS
	if eS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	ap = aT
	bF = aS
	eT = 4
	eU = b + 64
	goto cH
ci:
	iG = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bQ = iG
	goto cj
cs:
	fn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aX = X
	aY = O
	goto z
}
