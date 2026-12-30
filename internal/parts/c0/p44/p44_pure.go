//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p43"
	"unsafe"
)

func Fn1554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, e, w, i, x, y, z, A, B, j, C, D, E, F int32
	var G, d, k, l, n, H, I, J, f, o, p, q, g, r, h, K int32
	var L, N, s, t, O, P, b int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	switch i + -128 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if i != 8 {
		goto b
	}
	x = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	q = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	if h != K {
		goto h
	}
	s = 24
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto d
	}
	O = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, -2147483646, 0)
	a = m.M
	b = O
	goto a
b:
	F = m.G1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))))
	if G&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	if B != 0 {
		goto c
	}
	j = 0
	C = Fn1555(m)
	a = m.M
	if C < j {
		b = j
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if E == 0 {
		goto c
	}
	goto b
g:
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 1, 0)
	a = m.M
	b = z
	goto a
f:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 1)
	a = m.M
	b = y
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))))
	if H&2 == 0 {
		goto l
	}
	I = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, 0)
	a = m.M
	f = I
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
	goto a
l:
	J = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	f = J
	goto m
d:
	P = m.Env.PyObject_VectorcallDict(m, g, r, int32(-2147483646), int32(0))
	a = m.M
	b = P
	goto a
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if L&8 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+28))
	s = N
	goto i
}
func Fn7941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, hO, b, c, hP, hQ, da, ca, hR, hS, hT, db, dc, hU, cb, hV int32
	var aS, dd, de, hW, hX, hY, df, cc, hZ, h0, dg, h1, dh, di, H, h2 int32
	var h3, bg, bh, dj, dk, dl, dm, dn, aT, do, ay, dp, az, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, cd, bi, dz, dA, ce, dB, dC, dD, h4, cf int32
	var Z, h5, dE, cg, dF, ch, dG, h6, f, g, h, aa, dH, h7, h8, h9 int32
	var bj, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bk, dS, dT, I, ci int32
	var dU, aA, dV, aB, dW, q, z, dX, ia, cj, ib, aU, dY, dZ, ic, id int32
	var ie, d0, t, ig, ih, ii, ij, d1, ik, d2, ck, d3, cl, cm, d4, d5 int32
	var cn, d6, il, aV, d7, co, cp, d8, im, d9, cq, aC, in, io, ip, bl int32
	var cr, ea, cs, eb, iq, ec, ct, ed, ir, ee, aW, cu, is, bm, ef, eg int32
	var it, iu, bn, eh, ei, ej, ek, el, em, J, cv, en, cw, iv, eo, iw int32
	var ix, aD, ep, eq, iy, er, iz, cx, iA, aX, es, et, iB, iC, iD, eu int32
	var A, iE, ev, ew, ex, ey, iF, iG, iH, iI, iJ, iK, iL, y, cy, ez int32
	var eA, iM, iN, aY, aZ, eB, eC, cz, eD, eE, K, bo, ab, bp, eF, ac int32
	var eG, eH, eI, eJ, iO, eK, cA, iP, eL, iQ, iR, eM, eN, eO, eP, eQ int32
	var iS, cB, iT, a0, eR, eS, iU, iV, iW, eT, B, iX, iY, a1, a2, eU int32
	var eV, cC, eW, eX, L, bq, ad, br, eY, eZ, e0, e1, e2, e3, e4, iZ int32
	var e5, cD, i0, e6, i1, i2, v, e7, e8, i3, i4, i5, bs, bt, e9, cE int32
	var fa, fb, fc, fd, fe, i6, ff, cF, i7, fg, i8, i9, C, cG, ja, fh int32
	var jb, fi, jc, jd, ae, fj, fk, fl, je, jf, jg, fm, fn, bu, fo, cH int32
	var jh, ji, a3, fp, fq, fr, cI, fs, ft, i, d, e, jj, fu, cJ, jk int32
	var fv, jl, jm, D, cK, cL, jn, fw, jo, fx, jp, jq, af, fy, fz, fA int32
	var jr, cM, fB, fC, js, jt, N, aE, cN, fD, bv, ju, fE, cO, jv, fF int32
	var jw, jx, E, cP, cQ, jy, fG, jz, fH, jA, jB, ag, fI, fJ, fK, jC int32
	var jD, fL, fM, jE, fN, cR, jF, fO, jG, jH, r, cS, bw, jI, jJ, jK int32
	var jL, fP, fQ, bx, by, bz, ah, cT, jM, fR, cU, jN, fS, jO, jP, F int32
	var cV, jQ, fT, jR, fU, jS, jT, ai, fV, fW, fX, jU, cW, fY, fZ, jV int32
	var jW, O, aF, f0, jX, f1, cX, jY, f2, jZ, j0, G, cY, cZ, j1, f3 int32
	var j2, f4, j3, j4, aj, f5, f6, f7, j5, j6, f8, f9, j7, ga, c0, j8 int32
	var gb, j9, ka, s, bA, bB, kb, kc, kd, ke, gc, kf, kg, kh, gd, ak int32
	var ge, ki, gf, c1, kj, gg, kk, kl, al, km, gh, gi, gj, kn, ko, a4 int32
	var gk, aG, kp, gl, c2, kq, gm, kr, ks, w, gn, gp, kt, ku, kv, gq int32
	var bC, gr, c3, gs, gt, gu, gv, gw, gx, kw, kx, ky, kz, kA, kB, am int32
	var aH, aI, an, ao, ap, kC, kD, kE, kF, aJ, kG, kH, gy, aq, gz, kI int32
	var gA, c4, kJ, gB, kK, kL, ar, gC, kM, gD, gE, gF, kN, kO, a5, gG int32
	var aK, kP, gH, c5, kQ, gI, kR, kS, x, gJ, gK, kT, kU, kV, bD, bE int32
	var gL, c6, gM, gN, gO, gP, gQ, a6, kW, kX, kY, kZ, gR, gS, gT, bF int32
	var k0, k1, a7, a8, k2, gU, gV, a9, k3, k4, k5, k6, gW, gX, gY, bG int32
	var k7, k8, ba, bb, k9, gZ, g0, bH, g1, g2, g3, bI, g4, g5, g6, bJ int32
	var g7, g8, g9, bK, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, la, hk int32
	var hl, hm, bL, bM, bN, bO, bP, bQ, hn, bR, bS, bT, bU, bV, bW, as int32
	var at, au, av, aw, ho, j, k, l, n, o, p, hp, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, ax, aL, aM, aN, aO, c7, aP, aQ, aR, hq, b5, hr int32
	var hs, ht, hu, hv, hw, bc, bd, c8, P, Q, R, S, T, U, b6, hx int32
	var hy, be, V, W, bf, X, Y, b7, hz, hA, b8, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, lb, hL, b9, lc, hM, hN int32
	var c9 int64
	_ = iu
	u = 0
	hO = m.G0
	b = hO - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hP {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	default:
		hM = b
		hN = u
	}
a7:
	m.G0 = hM + 48
	return hN
t:
	lc = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	hM = b9
	hN = lc
	goto a7
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7807(m, l0)
	a = m.M
	b9 = b
	goto t
g:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b7 == 0 {
		goto u
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hz {
		goto u
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hA
	if hA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b8 == 0 {
		goto v
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hB {
		goto v
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hC
	if hC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
v:
	if W == 0 {
		goto w
	}
	hD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hD {
		goto w
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hE
	if hE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if Y == 0 {
		goto x
	}
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto x
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hG
	if hG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	if X == 0 {
		goto y
	}
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hH {
		goto y
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hI
	if hI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	if V == 0 {
		goto z
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hJ {
		goto z
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hK
	if hK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	lb = *(*int32)(unsafe.Add(a, uint32(be)+88))
	if lb == 0 {
		goto n
	}
	hL = m.G1
	Fn7925(m)
	a = m.M
	Fn7794(m, hL+87142, bf, hL+729)
	a = m.M
	goto n
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b6 == 0 {
		be = P
		V = Q
		W = R
		bf = S
		X = T
		Y = U
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hx {
		be = P
		V = Q
		W = R
		bf = S
		X = T
		Y = U
		goto g
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hy
	if hy != 0 {
		be = P
		V = Q
		W = R
		bf = S
		X = T
		Y = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	be = P
	V = Q
	W = R
	bf = S
	X = T
	Y = U
	goto g
i:
	c8 = 0
	P = l1
	Q = c8
	R = c8
	S = bc
	T = bd
	U = c8
	goto h
A:
	hq = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = c7
	if b5 == 0 {
		goto B
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hr {
		goto B
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hs
	if hs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
B:
	if aP == 0 {
		goto C
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ht {
		goto C
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hu
	if hu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	if aQ == 0 {
		P = ax
		Q = aL
		R = aM
		S = aN
		T = aO
		U = aR
		goto h
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hv {
		P = ax
		Q = aL
		R = aM
		S = aN
		T = aO
		U = aR
		goto h
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hw
	if hw != 0 {
		P = ax
		Q = aL
		R = aM
		S = aN
		T = aO
		U = aR
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	P = ax
	Q = aL
	R = aM
	S = aN
	T = aO
	U = aR
	goto h
o:
	ax = bX
	aL = bY
	aM = 0
	aN = bZ
	aO = b0
	c7 = b1
	aP = b2
	aQ = b3
	aR = b4
	goto A
a:
	hp = 0
	bX = j
	bY = hp
	bZ = k
	b0 = l
	b1 = n
	b2 = o
	b3 = p
	b4 = hp
	goto o
ae:
	j = l1
	k = 269
	l = 0
	n = f
	o = g
	p = h
	goto a
b:
	ho = 0
	bX = l1
	bY = as
	bZ = at
	b0 = ho
	b1 = au
	b2 = av
	b3 = aw
	b4 = ho
	goto o
af:
	as = J
	at = 271
	au = f
	av = g
	aw = h
	goto b
p:
	bX = l1
	bY = bR
	bZ = bS
	b0 = bT
	b1 = bU
	b2 = bV
	b3 = bW
	b4 = 0
	goto o
q:
	hn = 0
	ax = l1
	aL = hn
	aM = bL
	aN = bM
	aO = bN
	c7 = bO
	aP = bP
	aQ = bQ
	aR = hn
	goto A
ag:
	as = J
	at = 274
	au = f
	av = g
	aw = h
	goto b
ah:
	hm = 0
	ax = l1
	aL = hk
	aM = hl
	aN = cS
	aO = hm
	c7 = i
	aP = d
	aQ = e
	aR = hm
	goto A
c:
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < hj {
		goto n
	}
	la = m.G5
	*(*int32)(unsafe.Add(a, uint32(la))) = hj + 1
	goto n
ai:
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
	goto c
aj:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if gy == 0 {
		goto a8
	}
	if 1073741823 < aq {
		goto ak
	}
	gz = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gz
	if gz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	kI = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[4])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kJ = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if gB == 0 {
		goto a9
	}
	kK = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, c4, gA)
	a = m.M
	ar = kK
ba:
	if ar == 0 {
		j = l1
		k = cS
		l = bw
		n = i
		o = d
		p = e
		goto a
	}
	gC = 0
	kM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gD = m.Env.PySequence_Contains(m, ar, kM)
	a = m.M
	if gD < gC {
		hk = gC
		hl = ar
		goto ah
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto al
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	kN = m.G30
	kO = m.G31
	if gD == 1 {
		goto bb
	}
	a5 = kN
bc:
	gG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gG {
		aK = a5
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gG + 1
	aK = a5
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	kP = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[4])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kQ = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if gI == 0 {
		goto bd
	}
	kR = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c5, gH)
	a = m.M
	x = kR
be:
	gJ = 284
	if x == 0 {
		j = l1
		k = gJ
		l = bw
		n = i
		o = d
		p = e
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gK + 1
bf:
	kT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kT
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	bD = 0
	bE = m.Env.PyObject_VectorcallMethod(m, kV, b, int32(-2147483646), bD)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gL {
		goto D
	}
	c6 = gL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		gN = c6
		goto bg
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gM {
		goto D
	}
	gN = gM
bg:
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gO
	if gO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if bE == 0 {
		as = bD
		at = gJ
		au = i
		av = d
		aw = e
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gP {
		goto am
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gQ
	if gQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	kW = m.G31
	if a6 == kW {
		goto an
	}
	kX = m.G30
	if a6 == kX {
		goto an
	}
	kY = m.G5
	if a6 != kY {
		goto bh
	}
an:
	kZ = m.G31
	gT = base.B2i32(a6 == kZ)
bi:
	if gT == 0 {
		goto bj
	}
	bF = 287
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[6])))
	a7 = Fn7786(m, k1)
	a = m.M
	if a7 == 0 {
		as = bD
		at = bF
		au = i
		av = d
		aw = e
		goto b
	}
	a8 = 0
	k2 = m.G5
	Fn7828(m, a7, a8, a8, k2)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gU {
		j = l1
		k = bF
		l = a8
		n = i
		o = d
		p = e
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gV
	if gV != 0 {
		j = l1
		k = bF
		l = a8
		n = i
		o = d
		p = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	j = l1
	k = bF
	l = a8
	n = i
	o = d
	p = e
	goto a
d:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn7923(m, ah, kC, kD, kE)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7773(m, kF)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	kG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7773(m, kG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	kH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn7773(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	bX = ah
	bY = an
	bZ = ao
	b0 = 0
	b1 = bx
	b2 = by
	b3 = bz
	b4 = ap
	goto o
e:
	an = aH
	ao = aI
	ap = 0
	goto d
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if gd == 0 {
		goto bk
	}
	if 1073741823 < ak {
		goto ap
	}
	ge = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	ki = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[4])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kj = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if gg == 0 {
		goto bl
	}
	kk = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, c1, gf)
	a = m.M
	al = kk
bm:
	if al == 0 {
		aH = bB
		aI = bA
		goto e
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gh = m.Env.PySequence_Contains(m, al, km)
	a = m.M
	if 0 <= gh {
		goto bn
	}
	an = 0
	ao = bA
	ap = al
	goto d
bo:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kg
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	kh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = kh
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	b9 = b
	goto t
E:
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	Fn7773(m, cT)
	a = m.M
	Fn7922(m, ah, b+16, b+12, b+8)
	a = m.M
	Fn7921(m, ah, b+28, b+24, b+20)
	a = m.M
	jM = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[7])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if fS == cT {
		goto bp
	}
	jO = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, cU, fR)
	a = m.M
	F = jO
bq:
	cV = 280
	if F != 0 {
		goto br
	}
	aH = 0
	aI = cV
	goto e
aq:
	jj = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[7])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jk = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if fv == 0 {
		goto bs
	}
	jl = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, cJ, fu)
	a = m.M
	D = jl
bt:
	cK = 280
	cL = 0
	if D == cL {
		j = l1
		k = cK
		l = cL
		n = i
		o = d
		p = e
		goto a
	}
	jn = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[8])))
	jo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fx == 0 {
		goto bu
	}
	jp = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, D, fw)
	a = m.M
	af = jp
bv:
	if af == 0 {
		bR = D
		bS = cK
		bT = cL
		bU = i
		bV = d
		bW = e
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ar:
	fA = 0
	jr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cM = m.Env.PySequence_Contains(m, af, jr)
	a = m.M
	if cM < fA {
		bL = af
		bM = cK
		bN = fA
		bO = i
		bP = d
		bQ = e
		goto q
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto as
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	js = m.G30
	jt = m.G31
	if cM == 1 {
		goto bw
	}
	N = js
bx:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aE {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 1
	if aE != 1073741823 {
		goto bz
	}
by:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	bv = c + 12
F:
	if cM != 1 {
		goto G
	}
	ju = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[7])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jv = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if fF == 0 {
		goto bA
	}
	jw = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, cO, fE)
	a = m.M
	E = jw
bB:
	cP = 281
	cQ = 0
	if E == cQ {
		j = l1
		k = cP
		l = cQ
		n = i
		o = d
		p = e
		goto a
	}
	jy = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[8])))
	jz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if fH == 0 {
		goto bC
	}
	jA = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, E, fG)
	a = m.M
	ag = jA
bD:
	if ag == 0 {
		bL = E
		bM = cP
		bN = cQ
		bO = i
		bP = d
		bQ = e
		goto q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto at
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
at:
	fK = 0
	jC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jD = m.Env.PyObject_DelItem(m, ag, jC)
	a = m.M
	if jD < fK {
		bR = ag
		bS = cP
		bT = fK
		bU = i
		bV = d
		bW = e
		goto p
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fL {
		goto G
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fM
	if fM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	jE = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[9])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jF = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if fO == 0 {
		goto bE
	}
	jG = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, cR, fN)
	a = m.M
	r = jG
bF:
	cS = 283
	bw = 0
	if r == bw {
		j = l1
		k = cS
		l = bw
		n = i
		o = d
		p = e
		goto a
	}
	jI = m.G31
	if r == jI {
		goto au
	}
	jJ = m.G30
	if r == jJ {
		goto au
	}
	jK = m.G5
	if r != jK {
		goto bG
	}
au:
	jL = m.G31
	gy = base.B2i32(r == jL)
	goto aj
av:
	dD = b + 4
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cf = h4
bH:
	Z = *(*int32)(unsafe.Add(a, uint32(cf)))
	if Z == 0 {
		goto bI
	}
	h5 = m.G5
	if Z != h5 {
		goto bJ
	}
bI:
	dE = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if dE != 0 {
		cf = dE
		goto bH
	}
	cg = 0
	f = cg
	g = cg
	h = cg
bK:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	dH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dH {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dH + 1
bL:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h7
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	bj = m.Env.PyObject_VectorcallMethod(m, h9, b, int32(-2147483646), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dI {
		goto aw
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dJ
	if dJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	if bj == 0 {
		goto bM
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ax:
	if g == 0 {
		goto H
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto H
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if f == 0 {
		goto I
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dO {
		goto I
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dP
	if dP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if h == 0 {
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR == 0 {
		hh = h
		goto ai
	}
	goto c
ay:
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h3 = m.G43
	if h2 == h3 {
		goto bN
	}
	dn = b + 4
	aT = H
	do = -2147483648
	ay = 0
bO:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = Fn7787(m, aT, dn, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	if ay == dp {
		goto J
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto J
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
J:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dt {
		goto az
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = du
	if du != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if az != 0 {
		goto bP
	}
	bc = 266
	bd = ds
	goto i
aA:
	bc = 266
	bd = 0
	goto i
a6:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = c9
	dg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = c9
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h1
	if l2 != 0 {
		i = di
		d = dg
		e = dh
		goto aq
	}
	bx = di
	by = dg
	bz = dh
	goto E
a5:
	if l2 == 0 {
		goto aA
	}
	goto av
a4:
	hQ = m.G5
	if l2 == hQ {
		goto bQ
	}
	da = 253
	ca = 0
	if l2 == ca {
		bc = da
		bd = ca
		goto i
	}
	hR = m.G1
	hS = m.G10
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+79133)
	a = m.M
	bc = da
	bd = ca
	goto i
bQ:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = db
	dc = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[11])))
	cb = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[12])))
	hV = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cb, hV)
	a = m.M
	if aS == db {
		goto bR
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dd {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dd + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	H = aS
	goto ay
bR:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aB
	}
	hW = m.G11
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, de, hX)
	a = m.M
	if hY != 0 {
		goto bT
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = df
	bc = 266
	bd = df
	goto i
aB:
	cc = Fn7797(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	if cc != 0 {
		H = cc
		goto ay
	}
	goto aA
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bN:
	bg = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dj {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dj + 1
bU:
	dk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dk {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dk + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto aC
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	dn = b
	aT = bh
	do = 1
	ay = bg
	goto bO
bP:
	dv = Fn7920(m, l0, az, b+44)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dw {
		goto aD
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dx
	if dx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aD:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dy
	if dv == 1 {
		goto bW
	}
	if dv != 0 {
		cd = 0
		be = l1
		V = cd
		W = dy
		bf = 266
		X = cd
		Y = cd
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dB {
		goto aE
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = dC
	if dC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto av
bW:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	b9 = b
	goto t
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dF + 1
bX:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dG + 1
bY:
	h6 = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	f = Z
	g = ch
	h = h6
	goto bK
bM:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bk == 0 {
		goto L
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dS {
		goto L
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT
	if dT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
L:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	if I != 0 {
		goto bZ
	}
	dU = 0
	q = dU
	z = dU
M:
	dX = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[11])))
	cj = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[13])))
	ib = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ia, cj, ib)
	a = m.M
	if aU == 0 {
		goto b0
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dY {
		t = aU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dY + 1
	t = aU
aF:
	if q == t {
		bm = 1
		goto N
	}
	ig = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+84))
	if -1 < ih {
		goto O
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if ii&64 == 0 {
		goto O
	}
	ij = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ij)+84))
	if -1 < d1 {
		goto aG
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if ik&64 == 0 {
		goto aG
	}
	d2 = 1
	if q == t {
		aV = d2
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ck == 0 {
		goto b1
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if 1 <= d3 {
		goto b2
	}
	d7 = 0
b3:
	bm = d7
N:
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	if I == 0 {
		goto aI
	}
	it = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if it == z {
		goto aI
	}
	iu = m.Env.PyException_SetTraceback(m, I, z)
	a = m.M
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = I
	if bn == 0 {
		goto P
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
P:
	if q == 0 {
		goto Q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	if z == 0 {
		goto R
	}
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < el {
		goto R
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = em
	if em != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	if bm != 0 {
		goto b4
	}
	as = J
	at = 268
	au = f
	av = g
	aw = h
	goto b
bZ:
	aA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	dV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dV + 1
b5:
	aB = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	if aB == 0 {
		q = aA
		z = 0
		goto M
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dW {
		q = aA
		z = aB
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW + 1
	q = aA
	z = aB
	goto M
b0:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto b6
	}
	ic = m.G11
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, dZ, id)
	a = m.M
	if ie == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	d0 = Fn7797(m, cj)
	a = m.M
	if d0 == 0 {
		goto ae
	}
	t = d0
	goto aF
O:
	is = m.Env.PyErr_GivenExceptionMatches(m, q, t)
	a = m.M
	bm = is
	goto N
aG:
	if d1&67108864 == 0 {
		goto O
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1 <= co {
		goto b7
	}
	cu = 0
aJ:
	bm = cu
	goto N
k:
	d7 = aV
	goto b3
b1:
	cn = q
b8:
	if cn == 0 {
		goto b9
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if d6 != t {
		cn = d6
		goto b8
	}
	aV = d2
	goto k
b2:
	cl = ck + 16
	cm = d3 + -1
ca:
	d4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	d5 = base.B2i32(d4 == t)
	if d4 == t {
		aV = d5
		goto k
	}
	if cm != 0 {
		cl = cl + 4
		cm = cm + -1
		goto ca
	}
	aV = d5
	goto k
b9:
	il = m.G14
	aV = base.B2i32(t == il)
	goto k
b7:
	cp = t + 16
	d8 = co
cb:
	im = *(*int32)(unsafe.Add(a, uint32(cp)))
	if q == im {
		goto cc
	}
	d9 = d8 + -1
	if d9 != 0 {
		cp = cp + 4
		d8 = d9
		goto cb
	}
	cq = 0
cd:
	aC = *(*int32)(unsafe.Add(a, uint32(t+16+cq<<2)))
	in = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	io = *(*int32)(unsafe.Add(a, uint32(in)+84))
	if -1 < io {
		goto l
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if ip&64 == 0 {
		goto l
	}
	bl = 1
	if q == aC {
		aW = bl
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if cr == 0 {
		goto ce
	}
	ea = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if ea < 1 {
		goto l
	}
	cs = cr + 16
	eb = ea
cf:
	iq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if iq == aC {
		aW = bl
		goto m
	}
	ec = eb + -1
	if ec == 0 {
		goto l
	}
	cs = cs + 4
	eb = ec
	goto cf
cc:
	cu = 1
	goto aJ
m:
	cu = aW
	goto aJ
cg:
	aW = 0
	goto m
l:
	ee = cq + 1
	if ee != co {
		cq = ee
		goto cd
	}
	goto cg
ce:
	ct = q
ch:
	if ct == 0 {
		goto ci
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if ed != aC {
		ct = ed
		goto ch
	}
	aW = bl
	goto m
ci:
	ir = m.G14
	if aC == ir {
		aW = bl
		goto m
	}
	goto l
b4:
	cv = m.G1
	Fn7794(m, cv+86975, 268, cv+729)
	a = m.M
	Fn7921(m, l1, b+36, b+32, b+40)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[4])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iv = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eo == 0 {
		goto cj
	}
	iw = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, cw, en)
	a = m.M
	aD = iw
ck:
	if aD != 0 {
		goto cl
	}
	as = J
	at = 270
	au = f
	av = g
	aw = h
	goto b
cj:
	ix = m.Env.PyObject_GetAttr(m, cw, en)
	a = m.M
	aD = ix
	goto ck
cl:
	ep = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ep {
		goto aK
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eq
	if eq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aK:
	iy = m.G5
	if aD != iy {
		goto r
	}
	er = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[11])))
	cx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[14])))
	iA = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, iz, cx, iA)
	a = m.M
	if aX == 0 {
		goto cm
	}
	es = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < es {
		A = aX
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = es + 1
	A = aX
aL:
	iE = m.G56
	ev = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+52))
	ex = *(*int32)(unsafe.Add(a, uint32(ev)+56))
	if ex == 0 {
		goto aM
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if ey == 0 {
		goto aM
	}
	iF = m.G56
	iG = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, iF, A)
	a = m.M
	y = iG
aN:
	cy = 271
	if y == 0 {
		bR = J
		bS = cy
		bT = A
		bU = f
		bV = g
		bW = h
		goto p
	}
	ez = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ez {
		goto aO
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eA
	if eA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	iM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iN = m.G43
	if iM == iN {
		goto cn
	}
	K = 0
	bo = dD
	ab = y
	bp = -2147483648
S:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ac = Fn7787(m, ab, bo, bp)
	a = m.M
	if K == eF {
		goto T
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eG {
		goto T
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eH
	if eH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	eI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eI {
		goto aP
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eJ
	if eJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aP:
	if ac != 0 {
		goto co
	}
	j = l1
	k = cy
	l = 0
	n = f
	o = g
	p = h
	goto a
r:
	eQ = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[11])))
	cB = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[14])))
	iT = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, iS, cB, iT)
	a = m.M
	if a0 == 0 {
		goto cp
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eR {
		B = a0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR + 1
	B = a0
aQ:
	iX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iY = m.G43
	if iX == iY {
		goto cq
	}
	L = 0
	bq = -2147483648
	ad = B
	br = dD
U:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	eZ = Fn7787(m, ad, br, bq)
	a = m.M
	if L == eY {
		goto V
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e0 {
		goto V
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e1
	if e1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		goto aR
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	e4 = 0
	if eZ != 0 {
		goto cr
	}
	j = l1
	k = 274
	l = e4
	n = f
	o = g
	p = h
	goto a
cm:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cs
	}
	iB = m.G11
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, et, iC)
	a = m.M
	if iD == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	eu = Fn7797(m, cx)
	a = m.M
	if eu == 0 {
		goto af
	}
	A = eu
	goto aL
aM:
	if ew == 0 {
		goto ct
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	if iH != 0 {
		iI = m.G56
		iJ = Fn7798(m, iI, A)
		a = m.M
		y = iJ
		goto aN
	}
ct:
	iK = m.G56
	iL = Fn7799(m, iK, A)
	a = m.M
	y = iL
	goto aN
cn:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eB {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB + 1
cu:
	eC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eC {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eC + 1
cv:
	cz = 1
	eD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eD {
		K = aZ
		bo = b
		ab = aY
		bp = cz
		goto S
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eE
	if eE != 0 {
		K = aZ
		bo = b
		ab = aY
		bp = cz
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	K = aZ
	bo = b
	ab = aY
	bp = cz
	goto S
co:
	iO = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[4])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iP)+76))
	if eL == 0 {
		goto cw
	}
	iQ = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, cA, eK, ac)
	a = m.M
	eM = iQ
cx:
	eN = 0
	if eM < eN {
		bL = ac
		bM = cy
		bN = eN
		bO = f
		bP = g
		bQ = h
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eO {
		goto r
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eP
	if eP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto r
cw:
	iR = m.Env.PyObject_SetAttr(m, cA, eK, ac)
	a = m.M
	eM = iR
	goto cx
cp:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto cy
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eS, iV)
	a = m.M
	if iW == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eT = Fn7797(m, cB)
	a = m.M
	if eT == 0 {
		goto ag
	}
	B = eT
	goto aQ
cq:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eU {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eU + 1
cz:
	eV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eV {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eV + 1
cA:
	cC = 1
	eW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eW {
		L = a2
		bq = cC
		ad = a1
		br = b
		goto U
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eX
	if eX != 0 {
		L = a2
		bq = cC
		ad = a1
		br = b
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	L = a2
	bq = cC
	ad = a1
	br = b
	goto U
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eZ
	iZ = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[4])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if e6 == 0 {
		goto cB
	}
	i1 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, cD, e5)
	a = m.M
	v = i1
cC:
	e7 = 275
	if v == 0 {
		j = l1
		k = e7
		l = e4
		n = f
		o = g
		p = h
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e8 + 1
cD:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i3
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	bs = 0
	bt = m.Env.PyObject_VectorcallMethod(m, i5, b, int32(-2147483646), bs)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e9 {
		goto W
	}
	cE = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		fb = cE
		goto cE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa
cE:
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	if bt == 0 {
		j = l1
		k = e7
		l = bs
		n = f
		o = g
		p = h
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	i6 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[7])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fg == 0 {
		goto cF
	}
	i8 = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, cF, ff)
	a = m.M
	C = i8
cG:
	cG = 276
	if C == 0 {
		j = l1
		k = cG
		l = bs
		n = f
		o = g
		p = h
		goto a
	}
	ja = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[8])))
	jb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if fi == 0 {
		goto cH
	}
	jc = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, C, fh)
	a = m.M
	ae = jc
cI:
	if ae == 0 {
		bL = C
		bM = cG
		bN = bs
		bO = f
		bP = g
		bQ = h
		goto q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fj {
		goto aT
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fk
	if fk != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aT:
	fl = 0
	je = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jg = m.Env.PyObject_SetItem(m, ae, je, jf)
	a = m.M
	if jg < fl {
		bR = ae
		bS = cG
		bT = fl
		bU = f
		bV = g
		bW = h
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fm {
		goto aU
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fn
	if fn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fo {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fo + 1
cJ:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[16])))
	a3 = m.Env.PyObject_VectorcallMethod(m, ji, b, int32(-2147483647), cH)
	a = m.M
	Fn7773(m, bu)
	a = m.M
	if a3 == cH {
		bx = f
		by = g
		bz = h
		goto E
	}
	fp = Fn7920(m, l0, a3, b+44)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fq {
		goto aV
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fr
	if fr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aV:
	if fp == 1 {
		goto bo
	}
	if fp != 0 {
		bx = f
		by = g
		bz = h
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fs = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fs {
		goto aW
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ft
	if ft != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	i = f
	d = g
	e = h
	goto aq
cB:
	i2 = m.Env.PyObject_GetAttr(m, cD, e5)
	a = m.M
	v = i2
	goto cC
cF:
	i9 = m.Env.PyObject_GetAttr(m, cF, ff)
	a = m.M
	C = i9
	goto cG
cH:
	jd = m.Env.PyObject_GetAttr(m, C, fh)
	a = m.M
	ae = jd
	goto cI
bs:
	jm = m.Env.PyObject_GetAttr(m, cJ, fu)
	a = m.M
	D = jm
	goto bt
bu:
	jq = m.Env.PyObject_GetAttr(m, D, fw)
	a = m.M
	af = jq
	goto bv
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(N))) = aE + 2
	cN = c + 12
	if 1073741821 < aE {
		bv = cN
		goto F
	}
	fD = aE + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = fD
	if fD != 0 {
		bv = cN
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bv = cN
	goto F
bw:
	N = jt
	goto bx
bA:
	jx = m.Env.PyObject_GetAttr(m, cO, fE)
	a = m.M
	E = jx
	goto bB
bC:
	jB = m.Env.PyObject_GetAttr(m, E, fG)
	a = m.M
	ag = jB
	goto bD
bE:
	jH = m.Env.PyObject_GetAttr(m, cR, fN)
	a = m.M
	r = jH
	goto bF
bG:
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fP <= fQ {
		gy = fQ
		goto aj
	}
	hk = fP
	hl = r
	goto ah
bp:
	jP = m.Env.PyObject_GetAttr(m, cU, fR)
	a = m.M
	F = jP
	goto bq
br:
	jQ = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[8])))
	jR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fU == 0 {
		goto cK
	}
	jS = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, F, fT)
	a = m.M
	ai = jS
cL:
	if ai == 0 {
		aH = F
		aI = cV
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fV {
		goto aX
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fW
	if fW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	fX = 0
	jU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cW = m.Env.PySequence_Contains(m, ai, jU)
	a = m.M
	if cW < fX {
		an = fX
		ao = cV
		ap = ai
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fY {
		goto aY
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fZ
	if fZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aY:
	jV = m.G30
	jW = m.G31
	if cW == 1 {
		goto cM
	}
	O = jV
cN:
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
	if aF != 1073741823 {
		goto cP
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
X:
	if cW != 1 {
		goto s
	}
	jX = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[7])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if f2 == 0 {
		goto cQ
	}
	jZ = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, cX, f1)
	a = m.M
	G = jZ
cR:
	cY = 281
	cZ = 0
	if G == cZ {
		aH = cZ
		aI = cY
		goto e
	}
	j1 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[8])))
	j2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(j2)+72))
	if f4 == 0 {
		goto cS
	}
	j3 = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, G, f3)
	a = m.M
	aj = j3
cT:
	if aj == 0 {
		an = cZ
		ao = cY
		ap = G
		goto d
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f5 {
		goto aZ
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f6
	if f6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	f7 = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j6 = m.Env.PyObject_DelItem(m, aj, j5)
	a = m.M
	if f7 <= j6 {
		goto cU
	}
	an = aj
	ao = cY
	ap = f7
	goto d
cK:
	jT = m.Env.PyObject_GetAttr(m, F, fT)
	a = m.M
	ai = jT
	goto cL
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 2
	if 1073741821 < aF {
		goto X
	}
	f0 = aF + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = f0
	if f0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto X
cM:
	O = jW
	goto cN
s:
	j7 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[9])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gb == 0 {
		goto cV
	}
	j9 = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, c0, ga)
	a = m.M
	s = j9
cW:
	bA = 283
	bB = 0
	if s == bB {
		aH = bB
		aI = bA
		goto e
	}
	kb = m.G31
	if s == kb {
		goto a0
	}
	kc = m.G30
	if s == kc {
		goto a0
	}
	kd = m.G5
	if s != kd {
		goto cX
	}
a0:
	ke = m.G31
	gd = base.B2i32(s == ke)
	goto ao
cQ:
	j0 = m.Env.PyObject_GetAttr(m, cX, f1)
	a = m.M
	G = j0
	goto cR
cS:
	j4 = m.Env.PyObject_GetAttr(m, G, f3)
	a = m.M
	aj = j4
	goto cT
cU:
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f8 {
		goto s
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f9
	if f9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto s
cV:
	ka = m.Env.PyObject_GetAttr(m, c0, ga)
	a = m.M
	s = ka
	goto cW
cX:
	gc = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= gc {
		gd = gc
		goto ao
	}
	an = 0
	ao = bA
	ap = s
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	kp = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[4])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if gm == 0 {
		goto cY
	}
	kr = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c2, gl)
	a = m.M
	w = kr
cZ:
	gn = 284
	if w == 0 {
		aH = bB
		aI = gn
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gp {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gp + 1
c0:
	kt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kt
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	gq = 0
	bC = m.Env.PyObject_VectorcallMethod(m, kv, b, int32(-2147483646), gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gr {
		goto Y
	}
	c3 = gr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		gt = c3
		goto c1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gs {
		goto Y
	}
	gt = gs
c1:
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gu
	if gu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	gv = 0
	if bC == gv {
		an = gq
		ao = gn
		ap = gv
		goto d
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gw {
		goto a1
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gx
	if gx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a1:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn7923(m, ah, kw, kx, ky)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn7823(m, ah, kz, kA, kB)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	j = ah
	k = 278
	l = am
	n = bx
	o = by
	p = bz
	goto a
bn:
	gi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	kn = m.G30
	ko = m.G31
	if gh == 1 {
		goto c2
	}
	a4 = kn
c3:
	gk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gk {
		aG = a4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gk + 1
	aG = a4
	goto f
bk:
	if 1073741823 < ak {
		aG = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	if ak == 1073741823 {
		aG = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		aG = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aG = s
	goto f
bl:
	kl = m.Env.PyObject_GetAttr(m, c1, gf)
	a = m.M
	al = kl
	goto bm
c2:
	a4 = ko
	goto c3
cY:
	ks = m.Env.PyObject_GetAttr(m, c2, gl)
	a = m.M
	w = ks
	goto cZ
a8:
	if 1073741823 < aq {
		aK = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	if aq == 1073741823 {
		aK = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		aK = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aK = r
	goto j
a9:
	kL = m.Env.PyObject_GetAttr(m, c4, gA)
	a = m.M
	ar = kL
	goto ba
bb:
	a5 = kO
	goto bc
bd:
	kS = m.Env.PyObject_GetAttr(m, c5, gH)
	a = m.M
	x = kS
	goto be
bh:
	gR = 0
	gS = m.Env.PyObject_IsTrue(m, a6)
	a = m.M
	if gR <= gS {
		gT = gS
		goto bi
	}
	j = l1
	k = 286
	l = gR
	n = i
	o = d
	p = e
	goto a
bj:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k3 = m.G31
	if a9 == k3 {
		goto a3
	}
	k4 = m.G30
	if a9 == k4 {
		goto a3
	}
	k5 = m.G5
	if a9 != k5 {
		goto c4
	}
a3:
	k6 = m.G31
	gY = base.B2i32(a9 == k6)
c5:
	if gY == 0 {
		goto c6
	}
	bG = 289
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[17])))
	ba = Fn7786(m, k8)
	a = m.M
	if ba == 0 {
		as = bD
		at = bG
		au = i
		av = d
		aw = e
		goto b
	}
	bb = 0
	k9 = m.G5
	Fn7828(m, ba, bb, bb, k9)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gZ {
		j = l1
		k = bG
		l = bb
		n = i
		o = d
		p = e
		goto a
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = g0
	if g0 != 0 {
		j = l1
		k = bG
		l = bb
		n = i
		o = d
		p = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	j = l1
	k = bG
	l = bb
	n = i
	o = d
	p = e
	goto a
c4:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	if gW <= gX {
		gY = gX
		goto c5
	}
	j = l1
	k = 288
	l = gW
	n = i
	o = d
	p = e
	goto a
c6:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bH == 0 {
		goto Z
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g1 {
		goto Z
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g2
	if g2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Z:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g3
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bI == g3 {
		goto aa
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g4 {
		goto aa
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g5
	if g5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g6
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bJ == g6 {
		goto ab
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g7 {
		goto ab
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g8
	if g8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ab:
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = i
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ha
	if bK == ha {
		goto ac
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hb {
		goto ac
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hc
	if hc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	if d == 0 {
		goto ad
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hd {
		goto ad
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = he
	if he != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if e == 0 {
		goto c
	}
	hf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hf {
		goto c
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hg
	if hg != 0 {
		goto c
	}
	hh = e
	goto ai
}
func Fn10075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dw, h3, b, dx, cf, dy, cS, dz, cT, dA, cU, dB, h4, h5, cV, dC int32
	var cW, dD, cX, dE, cg, h6, h7, h8, h9, ia, dF, dG, cY, cZ, ib, c0 int32
	var c1, aS, aT, ic, id, ie, ig, dH, bt, ih, S, n, i, dI, k, dJ int32
	var dK, an, dL, ii, ao, dM, ij, ik, T, dN, dO, dP, dQ, dR, ai, dS int32
	var il, im, dT, dU, dV, dW, dX, ch, ap, in, dY, aq, io, c2, ci, cj int32
	var ck, dZ, o, cl, bu, c3, aU, c, d, e, f, g, h, Y, ip, iq int32
	var d0, ir, c4, d1, c5, d2, d3, c6, c7, d4, d5, is, it, iu, d6, d7 int32
	var d8, iv, d9, iw, ea, ix, iy, j, iz, iA, eb, cm, iB, iC, iD, ec int32
	var aV, iE, iF, aW, ed, ee, c8, iG, ar, ef, iH, iI, cn, eg, eh, ei int32
	var ej, ek, el, em, iJ, iK, aj, en, eo, iL, iM, ep, ak, eq, iN, iO int32
	var iP, er, aX, es, et, c9, iQ, as, eu, iR, iS, co, ev, ew, ex, ey int32
	var ez, eA, eB, iT, eC, iU, iV, iW, eD, al, eE, iX, iY, eF, iZ, i0 int32
	var aY, eG, eH, eI, i1, at, eJ, i2, i3, cp, eK, eL, eM, eN, eO, i4 int32
	var eP, eQ, da, eR, i5, db, i6, bv, eS, eT, i7, i8, i9, eU, Z, ja int32
	var eV, jb, eW, jc, jd, aa, eX, eY, je, jf, dc, dd, eZ, e0, e1, e2 int32
	var au, e3, aZ, e4, jg, av, e5, cq, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, jh, fh, ji, de, jj, bw, fi, fj, jk, jl, jm, fk, ab int32
	var jn, fl, jo, fm, jp, jq, W, fn, fo, jr, fp, js, fq, jt, ju, a0 int32
	var jv, jw, df, dg, fr, fs, ft, fu, bx, a1, fv, fw, U, fx, fy, fz int32
	var fA, fB, fC, fD, jx, jy, fE, fF, fG, cr, jz, fH, jA, cs, dh, ct int32
	var cu, fI, F, cv, by, ac, V, jB, jC, fJ, jD, di, fK, dj, fL, dk int32
	var fM, dl, fN, fO, jE, jF, jG, fP, fQ, a2, cw, fR, fS, fT, fU, jH int32
	var aw, fV, jI, jJ, cx, fW, fX, fY, fZ, bz, f0, f1, f2, f3, f4, dm int32
	var dn, do, f5, l, cy, f6, f7, jK, f8, jL, f9, jM, jN, r, am, ga int32
	var gb, jO, gc, jP, gd, jQ, jR, q, ge, gf, jS, gg, jT, gh, jU, jV int32
	var p, gi, gj, jW, gk, jX, gl, jY, jZ, E, gm, gn, gp, gq, gr, gs int32
	var j0, gt, j1, dp, j2, bA, gu, gv, j3, j4, j5, gw, ad, j6, gx, j7 int32
	var gy, j8, j9, ae, gz, gA, gB, ka, kb, dq, dr, gC, gD, gE, gF, bB int32
	var a3, gG, gH, cz, gI, gJ, gK, gL, gM, gN, gO, kc, ds, kd, bC, gP int32
	var gQ, ke, kf, kg, gR, af, kh, gS, ki, gT, kj, kk, X, gU, gV, kl int32
	var gW, km, gX, kn, ko, a4, gY, kp, kq, dt, du, gZ, g0, g1, g2, bD int32
	var g3, g4, a5, ag, g5, g6, g7, g8, g9, ha, dv, hb, hc, G, hd, he int32
	var hf, hg, hh, cA, hi, kr, ks, hj, hk, hl, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, hm int32
	var hn, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, ho, hp, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var hq, hr, hs, bX, bY, H, I, J, K, L, N, O, P, Q, R, ht int32
	var hu, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, hv, hw, s, t, u int32
	var v, w, x, y, z, A, B, C, D, hx, ah, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, hP, cL, hQ, hR, cM, hS, hT, cN, hU, hV int32
	var cc, cO, kt, ku, kv, cP, hW, hX, cQ, hY, hZ, cR, h0, h1, h2, cd int32
	var ce int32
	var kw, kx int64
	_, _ = h8, kv
	dw = 0
	h3 = m.G0
	b = h3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dx = m.G1
	kw = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kx
	if l3 == dw {
		goto W
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf < 0 {
		goto h
	}
	if cf == 0 {
		goto W
	}
	dy = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg + 60159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg + 30796
	h6 = m.G10
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, cg+124823, b)
	a = m.M
i:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cQ == 0 {
		goto q
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hY {
		goto q
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hZ
	if hZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
q:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cR == 0 {
		goto r
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < h0 {
		goto r
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = h1
	if h1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
r:
	h2 = m.G1
	Fn10023(m, h2+60140, 69, h2+1658)
	a = m.M
	cd = b
	ce = 0
j:
	m.G0 = cd + 112
	return ce
h:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cP == 0 {
		goto i
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hW {
		goto i
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hX
	if hX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cO + 60159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO + 30796
	kt = m.G10
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, cO+124823, b+32)
	a = m.M
	goto h
a1:
	cc = aT + 2
	goto d
a2:
	cc = aT + 3
	goto d
a3:
	cc = l2 + cZ
	goto d
k:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = 0
	i = m.Env.PyList_New(m, n)
	a = m.M
	if i != 0 {
		goto a4
	}
	dJ = 70
	dK = 0
a5:
	an = 0
	s = b
	t = n
	u = i
	v = dJ
	w = dK
	x = an
	y = an
	z = an
	A = an
	B = an
	C = an
	D = an
a:
	hx = m.G1
	Fn10023(m, hx+60140, v, hx+1658)
	a = m.M
	ah = s
	bj = t
	bk = u
	bl = w
	bm = x
	bn = y
	bo = z
	bp = A
	bq = B
	br = C
	bs = D
Z:
	if bk == 0 {
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hy {
		goto s
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hz
	if hz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	if bm == 0 {
		goto t
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hA {
		goto t
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hB
	if hB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
t:
	if bs == 0 {
		goto u
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hC {
		goto u
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hD
	if hD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	if br == 0 {
		goto v
	}
	hE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hE {
		goto v
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hF
	if hF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	if bq == 0 {
		goto w
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hG {
		goto w
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hH
	if hH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
w:
	if bp == 0 {
		goto x
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hI {
		goto x
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hJ
	if hJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
x:
	if bo == 0 {
		goto y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hK {
		goto y
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hL
	if hL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	if bn == 0 {
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hM {
		goto z
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hN
	if hN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
z:
	if bl == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hO {
		goto A
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	if hP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
A:
	cL = *(*int32)(unsafe.Add(a, uint32(ah)+64))
	if cL == 0 {
		goto B
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hQ {
		goto B
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = hR
	if hR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
B:
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	if cM == 0 {
		goto C
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hS {
		goto C
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hT
	if hT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
C:
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if cN == 0 {
		cd = ah
		ce = bj
		goto j
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hU {
		cd = ah
		ce = bj
		goto j
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = hV
	if hV != 0 {
		cd = ah
		ce = bj
		goto j
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	cd = ah
	ce = bj
	goto j
aa:
	dF = 3
	dG = l2 & dF
	if dG == dF {
		c1 = l2
		goto a6
	}
	cY = b + 64 + l2<<2
	cZ = 0
a7:
	ib = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ib == 0 {
		goto a3
	}
	c0 = cZ + 1
	if dG^c0 != 3 {
		cY = cY + 4
		cZ = c0
		goto a7
	}
	c1 = l2 + c0
a6:
	if uint32(l2) < 3 {
		goto k
	}
	aS = b + 64 + c1<<2
	aT = c1
a8:
	ic = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ic == 0 {
		cc = aT
		goto d
	}
	id = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if id != 0 {
		goto a9
	}
	cc = aT + 1
	goto d
aY:
	h9 = m.G1
	ia = Fn10063(m, l3, dy, b+80, b+64, l2, cf, h9+60159)
	a = m.M
	if ia < 0 {
		goto h
	}
	goto aa
W:
	if l2 != 3 {
		goto a0
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < dC {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = dC + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < dD {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = dD + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < dE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = dE + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	goto k
X:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < dB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = dB + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	h4 = m.G1
	h5 = Fn10063(m, l3, dy, b+80, b+64, l2, cf, h4+60159)
	a = m.M
	if h5 < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto aa
Y:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < dA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = dA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	goto X
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < dz {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = dz + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	goto Y
a9:
	ie = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if ie == 0 {
		goto a1
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if ig == 0 {
		goto a2
	}
	dH = aT + 4
	if dH != 3 {
		aS = aS + 16
		aT = dH
		goto a8
	}
	goto k
bg:
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dL + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	ii = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[20])))
	if ao != 0 {
		goto bi
	}
	dR = S
bj:
	ai = 0
	aI = dR
	aJ = 72
	aK = ai
	aL = ai
	aM = ai
	aN = ai
	aO = ai
	aP = ai
	aQ = ai
	aR = ai
e:
	if aI == 0 {
		bO = aJ
		bP = aK
		bQ = aL
		bR = aM
		bS = aN
		bT = aO
		bU = aP
		bV = aQ
		bW = aR
		goto D
	}
	bE = aI
	bF = aJ
	bG = aK
	bH = aL
	bI = aM
	bJ = aN
	bK = aO
	bL = aP
	bM = aQ
	bN = aR
ab:
	ho = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ho {
		bO = bF
		bP = bG
		bQ = bH
		bR = bI
		bS = bJ
		bT = bK
		bU = bL
		bV = bM
		bW = bN
		goto D
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hp
	if hp != 0 {
		bO = bF
		bP = bG
		bQ = bH
		bR = bI
		bS = bJ
		bT = bK
		bU = bL
		bV = bM
		bW = bN
		goto D
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
	bW = bN
D:
	if bW == 0 {
		s = b
		t = n
		u = i
		v = bO
		w = bP
		x = k
		y = bQ
		z = bR
		A = bS
		B = bT
		C = bU
		D = bV
		goto a
	}
	H = 0
	I = bO
	J = bP
	K = bQ
	L = bR
	N = bS
	O = bT
	P = bU
	Q = bV
	R = bW
b:
	ht = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ht {
		bZ = b
		b0 = H
		b1 = n
		b2 = i
		b3 = I
		b4 = J
		b5 = k
		b6 = K
		b7 = L
		b8 = N
		b9 = O
		ca = P
		cb = Q
		goto E
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hu
	if hu != 0 {
		bZ = b
		b0 = H
		b1 = n
		b2 = i
		b3 = I
		b4 = J
		b5 = k
		b6 = K
		b7 = L
		b8 = N
		b9 = O
		ca = P
		cb = Q
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bZ = b
	b0 = H
	b1 = n
	b2 = i
	b3 = I
	b4 = J
	b5 = k
	b6 = K
	b7 = L
	b8 = N
	b9 = O
	ca = P
	cb = Q
E:
	if b0 == 0 {
		s = bZ
		t = b1
		u = b2
		v = b3
		w = b4
		x = b5
		y = b6
		z = b7
		A = b8
		B = b9
		C = ca
		D = cb
		goto a
	}
	a6 = bZ
	a7 = b0
	a8 = b1
	a9 = b2
	ba = b3
	bb = b4
	bc = b5
	bd = b6
	be = b7
	bf = b8
	bg = b9
	bh = ca
	bi = cb
F:
	hv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hv {
		s = a6
		t = a8
		u = a9
		v = ba
		w = bb
		x = bc
		y = bd
		z = be
		A = bf
		B = bg
		C = bh
		D = bi
		goto a
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hw
	if hw != 0 {
		s = a6
		t = a8
		u = a9
		v = ba
		w = bb
		x = bc
		y = bd
		z = be
		A = bf
		B = bg
		C = bh
		D = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	s = a6
	t = a8
	u = a9
	v = ba
	w = bb
	x = bc
	y = bd
	z = be
	A = bf
	B = bg
	C = bh
	D = bi
	goto a
a4:
	dI = 0
	k = m.Env.PySet_New(m, dI)
	a = m.M
	if k != 0 {
		goto bg
	}
	dJ = 71
	dK = dI
	goto a5
f:
	H = 0
	I = bX
	J = bY
	K = c
	L = E
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
ac:
	bX = 79
	bY = am
	goto f
ad:
	H = hq
	I = hr
	J = hs
	K = c
	L = E
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
ae:
	bX = 80
	bY = am
	goto f
bk:
	dS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	il = m.G20
	if dS == il {
		goto bl
	}
	im = m.G21
	if dS != im {
		goto bm
	}
bl:
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if dT <= 1073741823 {
		goto bn
	}
	o = T
	cl = 0
	bu = 0
G:
	c3 = b + 84
	aU = 0
	c = aU
	d = aU
	e = aU
	f = aU
	g = aU
	h = aU
	Y = cl
H:
	if bu != 0 {
		goto bo
	}
	ip = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iq = m.G20
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ip != iq {
		goto bp
	}
	if d0 <= Y {
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(ir+Y<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if d1 < 1073741824 {
		d3 = d1
		c6 = c4
		goto af
	}
	c7 = c4
ag:
	l = c7
	cy = Y + 1
bq:
	if h == 0 {
		goto I
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f6 {
		goto I
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f7
	if f7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	jK = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[21])))
	jL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if f9 == 0 {
		goto br
	}
	jM = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, l, f8)
	a = m.M
	r = jM
bs:
	am = 0
	if r != 0 {
		goto bt
	}
	H = 0
	I = 73
	J = am
	K = c
	L = d
	N = e
	O = f
	P = g
	Q = l
	R = o
	goto b
bi:
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dM {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM + 1
bu:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[22])))
	T = m.Env.PyObject_VectorcallMethod(m, ik, b+80, int32(-2147483647), ao)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ai:
	if T != 0 {
		goto bk
	}
	dR = 0
	goto bj
g:
	hm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hm {
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		aO = aE
		aP = aF
		aQ = aG
		aR = aH
		goto e
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hn
	if hn != 0 {
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		aO = aE
		aP = aF
		aQ = aG
		aR = aH
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aI = ay
	aJ = az
	aK = aA
	aL = aB
	aM = aC
	aN = aD
	aO = aE
	aP = aF
	aQ = aG
	aR = aH
	goto e
m:
	ax = cB
	ay = cC
	az = cD
	aA = cE
	aB = cF
	aC = cG
	aD = cH
	aE = cI
	aF = cJ
	aG = cK
	aH = 0
	goto g
aj:
	if 1073741823 < c2 {
		o = ci
		cl = cj
		bu = ck
		goto G
	}
	dZ = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dZ
	if dZ != 0 {
		o = ci
		cl = cj
		bu = ck
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	o = ci
	cl = cj
	bu = ck
	goto G
bm:
	dW = 72
	dX = 0
	ch = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if ch != 0 {
		goto bv
	}
	ap = 0
	cB = T
	cC = ap
	cD = dW
	cE = ap
	cF = ap
	cG = ap
	cH = ap
	cI = ap
	cJ = ap
	cK = dX
	goto m
bn:
	dU = dT + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	dV = 0
	c2 = dU
	ci = T
	cj = dV
	ck = dV
	goto aj
bv:
	in = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(in)+112))
	if dY == 0 {
		aq = 0
		ax = T
		ay = aq
		az = dW
		aA = aq
		aB = aq
		aC = aq
		aD = aq
		aE = aq
		aF = aq
		aG = dX
		aH = ch
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(T)))
	c2 = io
	ci = ch
	cj = -1
	ck = dY
	goto aj
l:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto ak
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	iv = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[23])))
	iw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if ea == 0 {
		goto bw
	}
	ix = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, S, d9)
	a = m.M
	j = ix
bx:
	if j != 0 {
		goto by
	}
	s = b
	t = n
	u = i
	v = 83
	w = 0
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
bo:
	d4 = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if d4 != 0 {
		l = d4
		cy = Y
		goto bq
	}
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto l
	}
	is = m.G22
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = Fn10076(m, d5, it)
	a = m.M
	if iu != 0 {
		goto bz
	}
	d6 = 0
	H = d6
	I = 72
	J = d6
	K = c
	L = d
	N = e
	O = f
	P = g
	Q = h
	R = o
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(c6))) = d3 + 1
	c7 = c6
	goto ag
bp:
	if d0 <= Y {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o+16+Y<<2)))
	d2 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < d2 {
		c7 = c5
		goto ag
	}
	d3 = d2
	c6 = c5
	goto af
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bw:
	iy = m.Env.PyObject_GetAttr(m, S, d9)
	a = m.M
	j = iy
	goto bx
by:
	iz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if iz != 0 {
		goto bA
	}
	iA = m.G1
	eb = 85
	cm = m.Env.PyObject_Repr(m, S)
	a = m.M
	if cm == 0 {
		s = b
		t = n
		u = i
		v = eb
		w = j
		x = k
		y = c
		z = d
		A = e
		B = f
		C = g
		D = h
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[24])))
	iC = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	iD = m.G17
	if iC == iD {
		aV = cm
		goto bB
	}
	ec = Fn10065(m, cm, iB)
	a = m.M
	if ec == 0 {
		s = b
		t = n
		u = i
		v = eb
		w = j
		x = k
		y = c
		z = d
		A = e
		B = f
		C = g
		D = h
		goto a
	}
	aV = ec
bB:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[25])))
	aW = m.Env.PyUnicode_Concat(m, iF, aV)
	a = m.M
	if aW != 0 {
		goto bC
	}
	a6 = b
	a7 = aV
	a8 = n
	a9 = i
	ba = 85
	bb = j
	bc = k
	bd = c
	be = d
	bf = e
	bg = f
	bh = g
	bi = h
	goto F
al:
	f5 = 0
	if dm != 0 {
		ax = dm
		ay = dn
		az = do
		aA = j
		aB = c
		aC = d
		aD = e
		aE = f
		aF = g
		aG = h
		aH = f5
		goto g
	}
	aI = dn
	aJ = do
	aK = j
	aL = c
	aM = d
	aN = e
	aO = f
	aP = g
	aQ = h
	aR = f5
	goto e
c:
	eR = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[26])))
	db = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[27])))
	i6 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, i5, db, i6)
	a = m.M
	if bv == 0 {
		goto bD
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eS {
		Z = bv
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eS + 1
	Z = bv
am:
	ja = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[28])))
	jb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eW == 0 {
		goto bE
	}
	jc = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, Z, eV)
	a = m.M
	aa = jc
bF:
	if aa != 0 {
		goto bG
	}
	a6 = b
	a7 = Z
	a8 = n
	a9 = i
	ba = 91
	bb = j
	bc = k
	bd = c
	be = d
	bf = e
	bg = f
	bh = g
	bi = h
	goto F
J:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto c
bA:
	iJ = m.G5
	iK = m.G1
	aj = m.Env.PyObject_Repr(m, S)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[24])))
	if j == iJ {
		goto bH
	}
	eo = 87
	if aj == 0 {
		s = b
		t = n
		u = i
		v = eo
		w = j
		x = k
		y = c
		z = d
		A = e
		B = f
		C = g
		D = h
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	iM = m.G17
	if iL == iM {
		ak = aj
		goto bI
	}
	ep = Fn10065(m, aj, en)
	a = m.M
	if ep == 0 {
		s = b
		t = n
		u = i
		v = eo
		w = j
		x = k
		y = c
		z = d
		A = e
		B = f
		C = g
		D = h
		goto a
	}
	ak = ep
bI:
	eq = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iO
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	iP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	aX = Fn10066(m, b+100, 3, iP+39, er<<25>>31+int32(uint32(er)>>2)&7)
	a = m.M
	if aX != 0 {
		goto bJ
	}
	bE = ak
	bF = 87
	bG = j
	bH = c
	bI = d
	bJ = e
	bK = f
	bL = g
	bM = h
	bN = 0
	goto ab
bC:
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	iG = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[31])))
	if ar == c8 {
		ek = aW
		goto bK
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ef {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ef + 1
bL:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[32])))
	cn = m.Env.PyObject_Vectorcall(m, iI, b+84, int32(-2147483647), ar)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		goto ao
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ao:
	ei = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ei {
		goto ap
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ej
	if ej != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ap:
	if cn != 0 {
		goto bM
	}
	ek = 0
bK:
	aI = ek
	aJ = 85
	aK = j
	aL = c
	aM = d
	aN = e
	aO = f
	aP = g
	aQ = h
	aR = c8
	goto e
bM:
	el = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < el {
		goto c
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = em
	if em == 0 {
		da = cn
		goto J
	}
	goto c
bH:
	iT = m.G5
	eC = 89
	if aj != 0 {
		goto bN
	}
	s = b
	t = n
	u = i
	v = eC
	w = iT
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
bJ:
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < es {
		goto aq
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = et
	if et != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	iQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[31])))
	if as == c9 {
		ez = aX
		goto bO
	}
	eu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eu + 1
bP:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[32])))
	co = m.Env.PyObject_Vectorcall(m, iS, b+84, int32(-2147483647), as)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ev {
		goto ar
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ew
	if ew != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		goto as
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ey
	if ey != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	if co != 0 {
		goto bQ
	}
	ez = 0
bO:
	dm = ez
	dn = c9
	do = 87
	goto al
bQ:
	eA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eA {
		goto c
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = eB
	if eB == 0 {
		da = co
		goto J
	}
	goto c
bN:
	iU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	iV = m.G17
	if iU != iV {
		goto bR
	}
	al = aj
bS:
	eE = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	eF = *(*int32)(unsafe.Add(a, uint32(al)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	i0 = m.G5
	aY = Fn10066(m, b+100, 3, iZ+35, eF<<25>>31+int32(uint32(eF)>>2)&7)
	a = m.M
	if aY != 0 {
		goto bT
	}
	cB = al
	cC = 0
	cD = 89
	cE = i0
	cF = c
	cG = d
	cH = e
	cI = f
	cJ = g
	cK = h
	goto m
bR:
	iW = m.G5
	eD = Fn10065(m, aj, en)
	a = m.M
	if eD != 0 {
		al = eD
		goto bS
	}
	s = b
	t = n
	u = i
	v = eC
	w = iW
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
bT:
	eG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eG {
		goto at
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eH
	if eH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eI
	i1 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[31])))
	if at == eI {
		eO = aY
		goto bU
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eJ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eJ + 1
bV:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[32])))
	cp = m.Env.PyObject_Vectorcall(m, i3, b+84, int32(-2147483647), at)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
au:
	eM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eM {
		goto av
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eN
	if eN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if cp != 0 {
		goto bW
	}
	eO = 0
bU:
	i4 = m.G5
	bZ = b
	b0 = eO
	b1 = n
	b2 = i
	b3 = 89
	b4 = i4
	b5 = k
	b6 = c
	b7 = d
	b8 = e
	b9 = f
	ca = g
	cb = h
	goto E
bW:
	eP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eP {
		goto c
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eQ
	if eQ != 0 {
		goto c
	}
	da = cp
	goto J
bD:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto aw
	}
	i7 = m.G11
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, eT, i8)
	a = m.M
	if i9 != 0 {
		goto bX
	}
	s = b
	t = n
	u = i
	v = 91
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
aw:
	eU = Fn10029(m, db)
	a = m.M
	if eU != 0 {
		Z = eU
		goto am
	}
	s = b
	t = n
	u = i
	v = 91
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bE:
	jd = m.Env.PyObject_GetAttr(m, Z, eV)
	a = m.M
	aa = jd
	goto bF
bG:
	eX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eX {
		goto ax
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eY
	if eY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	je = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jf = m.G43
	if je == jf {
		goto bY
	}
	au = 0
	e3 = -2147483647
	aZ = aa
	e4 = c3
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	jg = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[31])))
	if av == 0 {
		fd = au
		fe = aZ
		goto b0
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e5 + 1
b1:
	cq = m.Env.PyObject_Vectorcall(m, aZ, e4, e3, av)
	a = m.M
	if au == 0 {
		goto K
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e6 {
		goto K
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e7
	if e7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	e8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ay:
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	if cq != 0 {
		goto b2
	}
	fc = 0
	fd = fc
	fe = fc
b0:
	dm = fd
	dn = fe
	do = 91
	goto al
bY:
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = eZ + 1
b3:
	e0 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < e0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = e0 + 1
b4:
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e1 {
		goto aA
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e2
	if e2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	au = dd
	e3 = 2
	aZ = dc
	e4 = b + 80
	goto bZ
b2:
	ff = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ff {
		goto aB
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fg
	if fg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aB:
	jh = m.G5
	if j == jh {
		bz = c
		goto n
	}
	fh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[26])))
	de = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[27])))
	jj = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ji, de, jj)
	a = m.M
	if bw == 0 {
		goto b5
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fi {
		ab = bw
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fi + 1
	ab = bw
aC:
	jn = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[34])))
	jo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fm == 0 {
		goto b6
	}
	jp = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, ab, fl)
	a = m.M
	W = jp
b7:
	if W != 0 {
		goto b8
	}
	a6 = b
	a7 = ab
	a8 = n
	a9 = i
	ba = 93
	bb = j
	bc = k
	bd = c
	be = d
	bf = e
	bg = f
	bh = g
	bi = h
	goto F
aD:
	cB = f3
	cC = 0
	cD = 93
	cE = j
	cF = f4
	cG = d
	cH = e
	cI = f
	cJ = g
	cK = h
	goto m
n:
	f0 = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < f1 {
		ah = b
		bj = f0
		bk = i
		bl = j
		bm = k
		bn = bz
		bo = d
		bp = e
		bq = f
		br = g
		bs = h
		goto Z
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1 + 1
	ah = b
	bj = f2
	bk = i
	bl = j
	bm = k
	bn = bz
	bo = d
	bp = e
	bq = f
	br = g
	bs = h
	goto Z
b5:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto aE
	}
	jk = m.G11
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, fj, jl)
	a = m.M
	if jm != 0 {
		goto b9
	}
	s = b
	t = n
	u = i
	v = 93
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
aE:
	fk = Fn10029(m, de)
	a = m.M
	if fk != 0 {
		ab = fk
		goto aC
	}
	s = b
	t = n
	u = i
	v = 93
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b6:
	jq = m.Env.PyObject_GetAttr(m, ab, fl)
	a = m.M
	W = jq
	goto b7
b8:
	fn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fn {
		goto aF
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fo
	if fo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aF:
	jr = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[35])))
	js = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fq == 0 {
		goto ca
	}
	jt = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, j, fp)
	a = m.M
	a0 = jt
cb:
	if a0 == 0 {
		f3 = W
		f4 = c
		goto aD
	}
	jv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jw = m.G43
	if jv == jw {
		goto cc
	}
	bx = W
	a1 = 0
	fv = -2147483646
	fw = c3
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	U = Fn10022(m, bx, fw, fv)
	a = m.M
	if a1 == 0 {
		goto L
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	fz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fz {
		goto aG
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fA
	if fA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aG:
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto aH
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	if fC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aH:
	if U != 0 {
		goto ce
	}
	s = b
	t = n
	u = i
	v = 93
	w = j
	x = k
	y = c
	z = d
	A = e
	B = f
	C = g
	D = h
	goto a
ca:
	ju = m.Env.PyObject_GetAttr(m, j, fp)
	a = m.M
	a0 = ju
	goto cb
cc:
	df = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fr {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fr + 1
cf:
	fs = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fs {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fs + 1
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aI:
	bx = df
	a1 = dg
	fv = 3
	fw = b + 80
	goto cd
ce:
	fD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jx = m.G20
	if fD == jx {
		goto ch
	}
	jy = m.G21
	if fD != jy {
		goto ci
	}
ch:
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if fE <= 1073741823 {
		goto cj
	}
	F = U
	cv = 0
	by = 0
M:
	ac = cv
	V = c
N:
	if by != 0 {
		goto ck
	}
	jB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jC = m.G20
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if jB != jC {
		goto cl
	}
	if fJ <= ac {
		goto o
	}
	jD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	di = *(*int32)(unsafe.Add(a, uint32(jD+ac<<2)))
	fK = *(*int32)(unsafe.Add(a, uint32(di)))
	if fK < 1073741824 {
		dk = di
		fM = fK
		goto aJ
	}
	dl = di
aK:
	a2 = dl
	cw = ac + 1
cm:
	if V == 0 {
		goto O
	}
	fR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fR {
		goto O
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fS
	if fS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fT
	fU = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jH
	aw = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[37])))
	if aw == fT {
		goto cn
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fV {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fV + 1
co:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[32])))
	cx = m.Env.PyObject_Vectorcall(m, jJ, b+80|4, int32(-2147483647), aw)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fW {
		goto aL
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fX
	if fX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	if cx != 0 {
		goto cp
	}
cn:
	cB = F
	cC = 0
	cD = 94
	cE = j
	cF = a2
	cG = d
	cH = e
	cI = f
	cJ = g
	cK = h
	goto m
aM:
	if 1073741823 < dh {
		F = cs
		cv = ct
		by = cu
		goto M
	}
	fI = dh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fI
	if fI != 0 {
		F = cs
		cv = ct
		by = cu
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	F = cs
	cv = ct
	by = cu
	goto M
ci:
	cr = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if cr != 0 {
		goto cq
	}
	H = 0
	I = 93
	J = j
	K = c
	L = d
	N = e
	O = f
	P = g
	Q = h
	R = U
	goto b
cj:
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	fG = 0
	cs = U
	dh = fF
	ct = fG
	cu = fG
	goto aM
cq:
	jz = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jz)+112))
	if fH == 0 {
		ax = cr
		ay = 0
		az = 93
		aA = j
		aB = c
		aC = d
		aD = e
		aE = f
		aF = g
		aG = h
		aH = U
		goto g
	}
	jA = *(*int32)(unsafe.Add(a, uint32(U)))
	cs = cr
	dh = jA
	ct = -1
	cu = fH
	goto aM
o:
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fP {
		bz = V
		goto n
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fQ
	if fQ != 0 {
		bz = V
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bz = V
	goto n
ck:
	fN = m.T0[by].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if fN != 0 {
		a2 = fN
		cw = ac
		goto cm
	}
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto o
	}
	jE = m.G22
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = Fn10076(m, fO, jF)
	a = m.M
	if jG == 0 {
		f3 = F
		f4 = V
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aJ:
	*(*int32)(unsafe.Add(a, uint32(dk))) = fM + 1
	dl = dk
	goto aK
cl:
	if fJ <= ac {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(F+16+ac<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fL {
		dl = dj
		goto aK
	}
	dk = dj
	fM = fL
	goto aJ
cp:
	fY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fY {
		ac = cw
		V = a2
		goto N
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fZ
	if fZ != 0 {
		ac = cw
		V = a2
		goto N
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	ac = cw
	V = a2
	goto N
br:
	jN = m.Env.PyObject_GetAttr(m, l, f8)
	a = m.M
	r = jN
	goto bs
bt:
	if g == 0 {
		goto P
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ga {
		goto P
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gb
	if gb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	jO = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[38])))
	jP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if gd == 0 {
		goto cr
	}
	jQ = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, l, gc)
	a = m.M
	q = jQ
cs:
	if q != 0 {
		goto ct
	}
	H = 0
	I = 74
	J = am
	K = c
	L = d
	N = e
	O = f
	P = r
	Q = l
	R = o
	goto b
cr:
	jR = m.Env.PyObject_GetAttr(m, l, gc)
	a = m.M
	q = jR
	goto cs
ct:
	if f == 0 {
		goto Q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ge {
		goto Q
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gf
	if gf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	jS = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[39])))
	jT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if gh == 0 {
		goto cu
	}
	jU = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, q, gg)
	a = m.M
	p = jU
cv:
	if p != 0 {
		goto cw
	}
	H = 0
	I = 75
	J = am
	K = c
	L = d
	N = e
	O = q
	P = r
	Q = l
	R = o
	goto b
cu:
	jV = m.Env.PyObject_GetAttr(m, q, gg)
	a = m.M
	p = jV
	goto cv
cw:
	if e == 0 {
		goto R
	}
	gi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gi {
		goto R
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gj
	if gj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	jW = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[40])))
	jX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if gl == 0 {
		goto cx
	}
	jY = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, q, gk)
	a = m.M
	E = jY
cy:
	if E != 0 {
		goto cz
	}
	H = 0
	I = 76
	J = am
	K = c
	L = d
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
cx:
	jZ = m.Env.PyObject_GetAttr(m, q, gk)
	a = m.M
	E = jZ
	goto cy
cz:
	if d == 0 {
		goto S
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gm {
		goto S
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gn
	if gn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	gp = m.Env.PySet_Contains(m, k, p)
	a = m.M
	if -1 < gp {
		gs = gp
		goto aN
	}
	gq = 0
	gr = Fn10077(m, k, p)
	a = m.M
	if gq <= gr {
		gs = gr
		goto aN
	}
	H = gq
	I = 77
	J = 0
	K = c
	L = E
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
aN:
	if gs != 0 {
		goto p
	}
	j0 = m.Env.PySet_Add(m, k, p)
	a = m.M
	if j0 != -1 {
		goto cA
	}
	bX = 78
	bY = am
	goto f
p:
	gO = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[26])))
	ds = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[41])))
	kd = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, kc, ds, kd)
	a = m.M
	if bC == 0 {
		goto cB
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gP {
		af = bC
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gP + 1
	af = bC
aO:
	kh = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[42])))
	ki = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if gT == 0 {
		goto cC
	}
	kj = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, af, gS)
	a = m.M
	X = kj
cD:
	if X != 0 {
		goto cE
	}
	bE = af
	bF = 80
	bG = 0
	bH = c
	bI = E
	bJ = p
	bK = q
	bL = r
	bM = l
	bN = o
	goto ab
cA:
	gt = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[26])))
	dp = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[41])))
	j2 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, j1, dp, j2)
	a = m.M
	if bA == 0 {
		goto cF
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gu {
		ad = bA
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gu + 1
	ad = bA
aP:
	j6 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[43])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if gy == 0 {
		goto cG
	}
	j8 = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ad, gx)
	a = m.M
	ae = j8
cH:
	gz = 79
	if ae == 0 {
		hq = ad
		hr = gz
		hs = am
		goto ad
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gA {
		goto aQ
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gB
	if gB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	ka = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kb = m.G43
	if ka == kb {
		goto cI
	}
	bB = ae
	a3 = 0
	gG = -2147483647
	gH = c3
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	cz = Fn10022(m, bB, gH, gG)
	a = m.M
	if a3 == 0 {
		goto T
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gI {
		goto T
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gJ
	if gJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
T:
	gK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gK {
		goto aR
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gL
	if gL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aR:
	if cz != 0 {
		goto cK
	}
	bX = gz
	bY = 0
	goto f
cF:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto cL
	}
	j3 = m.G11
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, gv, j4)
	a = m.M
	if j5 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gw = Fn10029(m, dp)
	a = m.M
	if gw == 0 {
		goto ac
	}
	ad = gw
	goto aP
cG:
	j9 = m.Env.PyObject_GetAttr(m, ad, gx)
	a = m.M
	ae = j9
	goto cH
cI:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gC {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = gC + 1
cM:
	gD = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gD {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = gD + 1
cN:
	gE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gE {
		goto aS
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gF
	if gF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	bB = dq
	a3 = dr
	gG = 2
	gH = b + 80
	goto cJ
cK:
	gM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gM {
		goto p
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gN
	if gN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto p
cB:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto cO
	}
	ke = m.G11
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, gQ, kf)
	a = m.M
	if kg == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	gR = Fn10029(m, ds)
	a = m.M
	if gR == 0 {
		goto ae
	}
	af = gR
	goto aO
cC:
	kk = m.Env.PyObject_GetAttr(m, af, gS)
	a = m.M
	X = kk
	goto cD
cE:
	gU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gU {
		goto aT
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gV
	if gV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	kl = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[44])))
	km = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if gX == 0 {
		goto cP
	}
	kn = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l, gW)
	a = m.M
	a4 = kn
cQ:
	gY = 80
	if a4 != 0 {
		goto cR
	}
	hq = X
	hr = gY
	hs = 0
	goto ad
cP:
	ko = m.Env.PyObject_GetAttr(m, l, gW)
	a = m.M
	a4 = ko
	goto cQ
cR:
	kp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kq = m.G43
	if kp == kq {
		goto cS
	}
	bD = X
	g3 = -2147483645
	g4 = b + 80 | 4
	a5 = 0
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	ag = Fn10022(m, bD, g4, g3)
	a = m.M
	if a5 == 0 {
		goto U
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g5 {
		goto U
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g6
	if g6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	g7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g7 {
		goto aU
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g8
	if g8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aU:
	g9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g9 {
		goto aV
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ha
	if ha != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aV:
	dv = 0
	if ag == dv {
		bX = gY
		bY = dv
		goto f
	}
	if c == 0 {
		goto V
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto V
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	G = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if G != 0 {
		goto cU
	}
	H = 0
	I = 81
	J = dv
	K = ag
	L = E
	N = p
	O = q
	P = r
	Q = l
	R = o
	goto b
cS:
	dt = *(*int32)(unsafe.Add(a, uint32(X)+8))
	du = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < gZ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = gZ + 1
cV:
	g0 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < g0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = g0 + 1
cW:
	g1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g1 {
		goto aW
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g2
	if g2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aW:
	bD = dt
	g3 = 4
	g4 = b + 80
	a5 = du
	goto cT
cU:
	hd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hd {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hd + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	he = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < he {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = he + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	hf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hf {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hf + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = E
	hg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hg {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hg + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ag
	hh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hh <= cA {
		goto aX
	}
	if cA <= hh>>1 {
		goto aX
	}
	hi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hi {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hi + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cA + 1
	kr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(kr+cA<<2))) = G
c2:
	hk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hk {
		c = ag
		d = E
		e = p
		f = q
		g = r
		h = l
		Y = cy
		goto H
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hl
	if hl != 0 {
		c = ag
		d = E
		e = p
		f = q
		g = r
		h = l
		Y = cy
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = ag
	d = E
	e = p
	f = q
	g = r
	h = l
	Y = cy
	goto H
aX:
	ks = m.Env.PyList_Append(m, i, G)
	a = m.M
	if ks != -1 {
		goto c2
	}
	hj = 0
	ax = G
	ay = hj
	az = 81
	aA = hj
	aB = ag
	aC = E
	aD = p
	aE = q
	aF = r
	aG = l
	aH = o
	goto g
}
func Fn10495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, gY, b, c, gZ, g0, cf, bm, g1, g2, g3, K, cg, bn, g4, g5 int32
	var p, ch, ci, cj, ck, g6, g7, g8, g9, cl, cm, cn, co, cp, am, ha int32
	var aI, hb, cq, hc, hd, j, cr, he, hf, cs, bo, hg, ct, cu, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, cv, hq, hr, L, cw, cx, hs, cy, cz int32
	var ht, bp, hu, an, cA, cB, hv, hw, hx, cC, y, hy, cD, hz, cE, hA int32
	var hB, q, bq, cF, cG, hC, hD, aJ, aK, cH, cI, cJ, cK, cL, ao, cM int32
	var X, cN, N, cO, cP, cQ, cR, cS, cT, hE, cU, br, hF, cV, hG, hH int32
	var cW, cX, cY, cZ, Y, c0, bs, hI, hJ, o, c1, c2, c3, c4, hK, hL int32
	var bt, c5, bu, c6, c7, c8, c9, hM, da, bv, hN, db, hO, hP, k, bw int32
	var hQ, hR, ap, dc, aL, dd, hS, de, hT, hU, hV, bx, aM, df, dg, dh int32
	var di, hW, by, F, hX, dj, aq, dk, aN, dl, hY, aO, aP, ar, hZ, dm int32
	var bz, dn, do, aQ, dp, dq, bA, bB, bC, dr, ds, dt, Z, aa, h0, du int32
	var bD, h1, dv, h2, h3, r, dw, h4, h5, h6, dx, as, dy, dz, dA, dB int32
	var dC, bE, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, dD, ii, ij, dE int32
	var aR, dF, dG, ik, O, bF, bG, il, dH, bH, im, dI, in, io, l, dJ int32
	var dK, ip, iq, ir, at, dL, bI, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, aS, dW, dX, dY, aT, dZ, d0, is, bJ, it, d1, bK, iu, d2, iv int32
	var iw, P, d3, ix, iy, d4, d5, d6, ab, d7, d8, iz, iA, s, d9, ea int32
	var iB, iC, iD, iE, eb, ec, aU, bL, bM, ed, ee, ef, iF, aV, eg, iG int32
	var iH, eh, ei, G, aW, ac, bN, ad, H, bO, ej, ae, ek, af, el, z int32
	var d, em, iI, bP, iJ, au, en, eo, iK, iL, iM, ep, A, iN, eq, iO int32
	var er, iP, iQ, e, es, et, iR, iS, iT, iU, eu, iV, ev, bQ, ew, bR int32
	var bS, ex, ey, bT, ez, iW, av, eA, bU, bV, eB, iX, eC, bW, ag, iY int32
	var iZ, i0, aX, bX, eD, bY, eE, i1, eF, bZ, eG, i2, eH, aw, b0, i3 int32
	var aY, eI, eJ, i4, i5, aZ, eK, eL, eM, eN, eO, eP, ax, eQ, ah, eR int32
	var b1, i6, i7, t, eS, eT, a0, i8, i9, ja, jb, eU, eV, eW, eX, eY int32
	var ai, eZ, ay, jc, jd, u, e0, e1, je, jf, jg, jh, e2, e3, e4, e5 int32
	var ji, e6, b2, jj, e7, jk, jl, Q, b3, jm, jn, R, e8, e9, jo, fa int32
	var b4, jp, fb, jq, jr, fc, fd, fe, ff, fg, aj, a1, a2, js, jt, a3 int32
	var fh, fi, fj, fk, fl, fm, a4, S, T, I, J, az, fn, a5, fo, fp int32
	var fq, fr, fs, ft, U, V, a6, fu, fv, fw, a7, fx, fy, fz, fA, fB int32
	var fC, fD, a8, fE, fF, fG, B, ju, b5, jv, fH, fI, b6, fJ, aA, fK int32
	var b7, fL, v, w, a9, jw, ba, jx, fM, b8, jy, fN, jz, jA, W, jB int32
	var jC, fO, fP, fQ, ak, fR, fS, jD, jE, x, fT, fU, fV, jF, jG, jH int32
	var jI, fW, fX, fY, fZ, b9, ca, cb, f0, bb, f1, f2, f3, f4, f5, f6 int32
	var bc, f7, f8, f9, bd, ga, gb, gc, be, gd, ge, cc, gf, gg, gh, gi int32
	var gj, gk, bf, gl, gm, gn, gp, gq, gr, gs, al, bg, bh, jJ, jK, bi int32
	var gt, gu, gv, gw, gx, gy, aB, gz, bj, n, gA, gB, gC, gD, jL, gE int32
	var cd, jM, gF, jN, jO, gG, gH, gI, gJ, jP, gK, jQ, jR, f, g, h int32
	var jS, aC, aD, aE, aF, gL, gM, C, D, E, bk, gN, gO, gP, gQ, aG int32
	var aH, bl, gR, gS, jT, gT, ce, jU, gU, gV int32
	var jV, jW, gW, gX int64
	var jX float64
	_, _, _ = i5, jt, jK
	i = 0
	gY = m.G0
	b = gY - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gZ {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
		gU = b
		gV = i
	}
a5:
	m.G0 = gU + 64
	return gV
aa:
	jU = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	gU = ce
	gV = jU
	goto a5
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10281(m, l0)
	a = m.M
	ce = b
	goto aa
f:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl == 0 {
		goto m
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gR {
		goto m
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gS
	if gS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	jT = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if jT == 0 {
		goto b
	}
	gT = m.G1
	Fn10451(m)
	a = m.M
	Fn10270(m, gT+77164, aH, gT+1767)
	a = m.M
	goto b
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bk == 0 {
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		goto n
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gO
	if gO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	if E == 0 {
		aG = C
		aH = D
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gP {
		aG = C
		aH = D
		goto f
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gQ
	if gQ != 0 {
		aG = C
		aH = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aG = C
	aH = D
	goto f
ab:
	if aD == 0 {
		C = aC
		D = aE
		E = aF
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gL {
		C = aC
		D = aE
		E = aF
		goto c
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gM
	if gM != 0 {
		C = aC
		D = aE
		E = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	C = aC
	D = aE
	E = aF
	goto c
a:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aC = f
	aD = jS
	aE = g
	aF = h
	goto ab
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	gA = 397
	if n != 0 {
		goto a6
	}
	f = l1
	g = gA
	h = 0
	goto a
ac:
	f = l1
	g = 401
	h = 0
	goto a
o:
	H = *(*int32)(unsafe.Add(a, uint32(G)+88))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if H != 0 {
		goto a7
	}
	ej = 0
	z = ej
	d = ej
p:
	em = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[45])))
	bP = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[46])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iI, bP, iJ)
	a = m.M
	if au == 0 {
		goto a8
	}
	en = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < en {
		A = au
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = en + 1
	A = au
ad:
	iN = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[47])))
	iO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if er == 0 {
		goto a9
	}
	iP = m.T0[er].(func(*base.Module, int32, int32) int32)(m, A, eq)
	a = m.M
	e = iP
ba:
	if e != 0 {
		goto bb
	}
	S = A
	T = 410
e:
	I = 0
	J = S
	az = T
k:
	fn = *(*int32)(unsafe.Add(a, uint32(G)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bN
	if a5 == 0 {
		goto q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fo {
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fp
	if fp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	if ac == 0 {
		goto r
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fq {
		goto r
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fr
	if fr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fs {
		goto s
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft
	if ft != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 == V {
		goto t
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fu {
		goto t
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fv
	if fv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fw
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7 == fw {
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fx {
		goto u
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fy
	if fy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
u:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	if I == fz {
		goto v
	}
	fA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fA {
		goto v
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fB
	if fB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if J == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fC {
		goto w
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fD
	if fD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a8 == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	fG = *(*int32)(unsafe.Add(a, uint32(U)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fG)))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ju
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	if B == b5 {
		goto bc
	}
	jv = m.G5
	if B != jv {
		goto bd
	}
bc:
	if B == 0 {
		goto y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fH {
		goto y
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fI
	if fI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	fL = 0
	v = fL
	w = fL
	a9 = b5
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	Fn10453(m, U, b+28, b+32, b+36)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = jw
bf:
	jx = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[48])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fN == 0 {
		goto bg
	}
	jz = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, b8, fM)
	a = m.M
	W = jz
bh:
	if W != 0 {
		goto bi
	}
	b9 = ba
	ca = 0
	cb = 423
ae:
	f0 = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	if bb == 0 {
		goto z
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f1 {
		goto z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f2
	if f2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	if w == 0 {
		goto A
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f3 {
		goto A
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f4
	if f4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto B
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bc == 0 {
		goto C
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f7 {
		goto C
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f8
	if f8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f9
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bd == f9 {
		goto D
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ga {
		goto D
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gb
	if gb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
D:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gc
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be == gc {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gd {
		goto E
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ge
	if ge != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	gz = cb
	bj = cc
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	f = U
	g = gz
	h = bj
	goto a
af:
	il = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[49])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	im = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if dI == 0 {
		goto bk
	}
	in = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, bH, dH)
	a = m.M
	l = in
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	dJ = 409
	if l == 0 {
		G = l1
		aW = dJ
		ac = O
		bN = bF
		ad = bG
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dK {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dK + 1
bm:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ip
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	at = m.Env.PyObject_VectorcallMethod(m, ir, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	if dL < 1073741824 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
F:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dP
	if at == dP {
		G = l1
		aW = dJ
		ac = O
		bN = bF
		ad = bG
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ag:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS
	if O == dS {
		goto G
	}
	dT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dV
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aS == dV {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dW {
		goto H
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dX
	if dX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dY
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aT == dY {
		goto I
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dZ {
		goto I
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d0
	if d0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bJ = is
bo:
	it = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[48])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if d2 == 0 {
		goto bp
	}
	iv = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, bK, d1)
	a = m.M
	P = iv
bq:
	d3 = 423
	if P != 0 {
		goto br
	}
	aU = bJ
	bL = 0
	bM = d3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	aC = l1
	aD = aU
	aE = bM
	aF = 0
	goto ab
bs:
	dF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ct != 0 {
		goto bt
	}
	dG = dF
bu:
	ik = m.Env.PyLong_FromLong(m, dG+-1)
	a = m.M
	n = ik
	goto d
ai:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn10236(m, aa)
	a = m.M
	Fn10236(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	Fn10236(m, aa)
	a = m.M
	Fn10463(m, Z, b+12, b+8, b+4)
	a = m.M
	Fn10453(m, Z, b+24, b+20, b+16)
	a = m.M
	h0 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[49])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if dv == aa {
		goto bv
	}
	h2 = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, bD, du)
	a = m.M
	r = h2
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	if r == 0 {
		goto aj
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dw + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h4
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[50])))
	dx = 0
	as = m.Env.PyObject_VectorcallMethod(m, h6, b+56, int32(-2147483646), dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	Fn10236(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dA
	if as == dA {
		goto aj
	}
	dB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10464(m, Z, h7, h8, h9)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10298(m, Z, ia, ib, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	dE = 407
by:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	G = Z
	aW = dE
	ac = dr
	bN = ds
	ad = dt
	goto o
a4:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB
	if l2 != 0 {
		O = bA
		bF = bC
		bG = bB
		goto af
	}
	dr = bA
	ds = bC
	dt = bB
	goto ai
a3:
	g0 = m.G5
	if l2 == g0 {
		goto bz
	}
	cf = 386
	bm = 0
	if l2 == bm {
		f = l1
		g = cf
		h = bm
		goto a
	}
	g1 = m.G1
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	m.Env.PyErr_SetString(m, g3, g1+79133)
	a = m.M
	f = l1
	g = cf
	h = bm
	goto a
bz:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cg + 1
bA:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	p = m.Env.PyObject_VectorcallMethod(m, g5, b+56, int32(-2147483647), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		goto am
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if ci != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj
	ck = 395
	if p == cj {
		f = l1
		g = ck
		h = bn
		goto a
	}
	g6 = m.G31
	if p == g6 {
		goto an
	}
	g7 = m.G30
	if p == g7 {
		goto an
	}
	g8 = m.G5
	if p != g8 {
		goto bB
	}
an:
	g9 = m.G31
	cn = base.B2i32(p == g9)
bC:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto ao
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if cn != 0 {
		goto bD
	}
	hb = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[48])))
	if aI == 0 {
		goto bE
	}
	hc = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, am, cq)
	a = m.M
	j = hc
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if j != 0 {
		goto bG
	}
	C = l1
	D = 397
	E = 0
	goto c
bB:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cm < cl {
		f = l1
		g = ck
		h = cl
		goto a
	}
	cn = cm
	goto bC
bD:
	hp = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[49])))
	if aI == 0 {
		goto bH
	}
	hq = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, am, cv)
	a = m.M
	L = hq
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	if L != 0 {
		goto bJ
	}
	f = l1
	g = 400
	h = 0
	goto a
bE:
	hd = m.Env.PyObject_GetAttr(m, am, cq)
	a = m.M
	j = hd
	goto bF
bG:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	he = m.G36
	hf = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[52])))
	if cr != he {
		goto bK
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bo&1 == 0 {
		goto bL
	}
	hg = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	n = hg
	goto d
bK:
	hm = m.G35
	if cr != hm {
		goto bM
	}
	jX = *(*float64)(unsafe.Add(a, uint32(j)+8))
	hn = m.Env.PyFloat_FromDouble(m, base.F64_add(jX, float64(-1)))
	a = m.M
	n = hn
	goto d
bL:
	ct = bo & 2
	cu = int32(uint32(bo) >> 3)
	if cu == 1 {
		goto bs
	}
	if cu != 2 {
		goto bN
	}
	jV = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	jW = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	gW = jV<<30 | jW
	if ct != 0 {
		goto bO
	}
	gX = gW
bP:
	hh = m.Env.PyLong_FromLongLong(m, gX+-1)
	a = m.M
	n = hh
	goto d
bN:
	hi = m.G36
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+48))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	hl = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, j, cs)
	a = m.M
	n = hl
	goto d
bO:
	gX = 0 - gW
	goto bP
bM:
	ho = m.Env.PyNumber_InPlaceSubtract(m, j, cs)
	a = m.M
	n = ho
	goto d
bH:
	hr = m.Env.PyObject_GetAttr(m, am, cv)
	a = m.M
	L = hr
	goto bI
bJ:
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		goto ap
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cx
	if cx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hs = m.G5
	if L != hs {
		goto bQ
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	cz = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[45])))
	bp = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[53])))
	hu = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ht, bp, hu)
	a = m.M
	if an == cy {
		goto bR
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		y = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cA + 1
	y = an
aq:
	hy = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[54])))
	hz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if cE == 0 {
		goto bS
	}
	hA = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, y, cD)
	a = m.M
	q = hA
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	bq = 401
	if q == 0 {
		f = l1
		g = bq
		h = y
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto ar
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	hC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hD = m.G43
	if hC == hD {
		goto bU
	}
	cL = -2147483648
	ao = q
	cM = b + 60
	X = 0
bV:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	N = Fn10269(m, ao, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	if X == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto as
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS
	if cS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	if N == cT {
		f = l1
		g = bq
		h = cQ
		goto a
	}
	hE = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[49])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hF)+76))
	if cV == 0 {
		goto bW
	}
	hG = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, br, cU, N)
	a = m.M
	cW = hG
bX:
	cX = 0
	if cW < cX {
		f = l1
		g = bq
		h = cX
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto at
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
bQ:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0 + 1
bY:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	o = m.Env.PyObject_VectorcallMethod(m, hJ, b+56, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto au
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	if o != 0 {
		goto bZ
	}
	f = l1
	g = 402
	h = bs
	goto a
bR:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto b0
	}
	hv = m.G11
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, cB, hw)
	a = m.M
	if hx == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	cC = Fn10277(m, bp)
	a = m.M
	if cC == 0 {
		goto ac
	}
	y = cC
	goto aq
bS:
	hB = m.Env.PyObject_GetAttr(m, y, cD)
	a = m.M
	q = hB
	goto bT
bU:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cH {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cH + 1
b1:
	cI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cI {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cI + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto av
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	cL = 1
	ao = aK
	cM = b + 56
	X = aJ
	goto bV
bW:
	hH = m.Env.PyObject_SetAttr(m, br, cU, N)
	a = m.M
	cW = hH
	goto bX
bZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c3 + 1
b3:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bt = m.Env.PyObject_VectorcallMethod(m, hL, b+56, int32(-2147483647), c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c5 < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
K:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c9
	if bt != 0 {
		goto b5
	}
	C = l1
	D = 402
	E = c9
	goto c
b4:
	bu = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c7 = bu
b7:
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto K
b6:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto K
	}
	c7 = c6
	goto b7
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	hM = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[49])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if db == 0 {
		goto b8
	}
	hO = m.T0[db].(func(*base.Module, int32, int32) int32)(m, bv, da)
	a = m.M
	k = hO
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	bw = 403
	if k != 0 {
		goto ca
	}
	f = l1
	g = bw
	h = 0
	goto a
b8:
	hP = m.Env.PyObject_GetAttr(m, bv, da)
	a = m.M
	k = hP
	goto b9
ca:
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hR = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hQ != hR {
		goto cb
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dc <= aL {
		goto aw
	}
	if aL <= dc>>1 {
		goto aw
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dd {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aL + 1
	hS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(hS+aL<<2))) = ap
l:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	by = hW
cd:
	F = *(*int32)(unsafe.Add(a, uint32(by)))
	if F == 0 {
		goto ce
	}
	hX = m.G5
	if F != hX {
		goto cf
	}
ce:
	dj = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if dj != 0 {
		by = dj
		goto cd
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	aO = aq
	aP = aq
	ar = aq
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = Fn10450(m, l0, hZ, b+52)
	a = m.M
	if dm == 1 {
		goto ch
	}
	if dm != 0 {
		dr = aO
		ds = aP
		dt = ar
		goto ai
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dn {
		goto ay
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = do
	if do != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	O = aO
	bF = aP
	bG = ar
	goto af
cb:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	bx = 0
	aM = m.Env.PyObject_VectorcallMethod(m, hV, b+56, int32(-2147483646), bx)
	a = m.M
	if aM == bx {
		f = l1
		g = bw
		h = bx
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto l
aw:
	de = 0
	hT = m.Env.PyList_Append(m, k, ap)
	a = m.M
	if de <= hT {
		goto l
	}
	f = l1
	g = bw
	h = de
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dk + 1
ci:
	aN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	dl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dl {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dl + 1
cj:
	hY = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aO = aN
	aP = F
	ar = hY
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dp {
		goto L
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dq
	if dq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ce = b
	goto aa
bv:
	h3 = m.Env.PyObject_GetAttr(m, bD, du)
	a = m.M
	r = h3
	goto bw
aj:
	id = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10464(m, Z, id, ie, ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10236(m, ih)
	a = m.M
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dD
	ii = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10236(m, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dD
	ij = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10236(m, ij)
	a = m.M
	dE = 409
	goto by
bt:
	dG = 0 - dF
	goto bu
bk:
	io = m.Env.PyObject_GetAttr(m, bH, dH)
	a = m.M
	l = io
	goto bl
bn:
	bI = dL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dN = bI
cl:
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto F
ck:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		goto F
	}
	dN = dM
	goto cl
cm:
	iF = m.G31
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eg = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < eg {
		goto cn
	}
	iG = m.G31
	*(*int32)(unsafe.Add(a, uint32(iG))) = eg + 1
cn:
	iH = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iH
	if aV == 0 {
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eh {
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ei
	if ei != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto b
bp:
	iw = m.Env.PyObject_GetAttr(m, bK, d1)
	a = m.M
	P = iw
	goto bq
az:
	goto cm
aA:
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	if ed != 0 {
		bJ = 0
		goto bo
	}
	goto az
br:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[58])))
	d4 = Fn10496(m, P, iy)
	a = m.M
	if d4 < 0 {
		aU = bJ
		bL = P
		bM = d3
		goto ah
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	if d4 == 0 {
		goto az
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d7 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d7 + 1
co:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	s = m.Env.PyObject_VectorcallMethod(m, iA, b+56, int32(-2147483647), d8)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto aD
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea
	if ea != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	if s == 0 {
		aG = l1
		aH = 424
		goto f
	}
	iB = m.G31
	if s == iB {
		goto aE
	}
	iC = m.G30
	if s == iC {
		goto aE
	}
	iD = m.G5
	if s != iD {
		goto cp
	}
aE:
	iE = m.G31
	ed = base.B2i32(s == iE)
	goto aA
cp:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if eb <= ec {
		ed = ec
		goto aA
	}
	aU = eb
	bL = s
	bM = 424
	goto ah
a7:
	ae = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	ek = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ek {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ek + 1
cq:
	af = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if af == 0 {
		z = 0
		d = ae
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		z = af
		d = ae
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = el + 1
	z = af
	d = ae
	goto p
aF:
	S = 0
	T = 410
	goto e
a8:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto cr
	}
	iK = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, eo, iL)
	a = m.M
	if iM == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	ep = Fn10277(m, bP)
	a = m.M
	if ep == 0 {
		goto aF
	}
	A = ep
	goto ad
a9:
	iQ = m.Env.PyObject_GetAttr(m, A, eq)
	a = m.M
	e = iQ
	goto ba
bb:
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	if d == e {
		aY = 1
		goto M
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+84))
	if -1 < iS {
		goto N
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if iT&64 == 0 {
		goto N
	}
	iU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < eu {
		goto aH
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if iV&64 == 0 {
		goto aH
	}
	ev = 1
	if d == e {
		av = ev
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bQ == 0 {
		goto cs
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if 1 <= ew {
		goto ct
	}
	eA = 0
cu:
	aY = eA
M:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	if H == 0 {
		goto aJ
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if i4 == z {
		goto aJ
	}
	i5 = m.Env.PyException_SetTraceback(m, H, z)
	a = m.M
aJ:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = H
	if aZ == 0 {
		goto O
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eK {
		goto O
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eL
	if eL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
O:
	if d == 0 {
		goto P
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto P
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if z == 0 {
		goto Q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	if aY == ax {
		S = ax
		T = aW
		goto e
	}
	eQ = m.G1
	Fn10270(m, eQ+77093, aW, eQ+1767)
	a = m.M
	Fn10453(m, G, b+40, b+48, b+44)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eR {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eR + 1
cv:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	t = m.Env.PyObject_VectorcallMethod(m, i7, b+56, int32(-2147483647), b1)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eS {
		goto aK
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eT
	if eT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aK:
	a0 = 412
	if t == 0 {
		S = b1
		T = a0
		goto e
	}
	i8 = m.G31
	if t == i8 {
		goto aL
	}
	i9 = m.G30
	if t == i9 {
		goto aL
	}
	ja = m.G5
	if t != ja {
		goto cw
	}
aL:
	jb = m.G31
	eW = base.B2i32(t == jb)
cx:
	eX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eX {
		goto aM
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eY
	if eY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	if eW == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eZ {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ + 1
cy:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	u = m.Env.PyObject_VectorcallMethod(m, jd, b+56, int32(-2147483647), ay)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		goto aN
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	if u == 0 {
		S = ay
		T = a0
		goto e
	}
	je = m.G31
	if u == je {
		goto aO
	}
	jf = m.G30
	if u == jf {
		goto aO
	}
	jg = m.G5
	if u != jg {
		goto cz
	}
aO:
	jh = m.G31
	e3 = base.B2i32(u == jh)
cA:
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e4 {
		goto aP
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e5
	if e5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	if e3 != 0 {
		goto h
	}
	ji = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[48])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if e7 == 0 {
		goto cB
	}
	jk = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, b2, e6)
	a = m.M
	Q = jk
cC:
	b3 = 417
	if Q == 0 {
		S = ay
		T = b3
		goto e
	}
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[52])))
	R = Fn10487(m, Q, jn, 1)
	a = m.M
	if R == 0 {
		I = Q
		J = ay
		az = b3
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e8 {
		goto aQ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e9
	if e9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aQ:
	jo = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[48])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jp)+76))
	if fb == 0 {
		goto cD
	}
	jq = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, b4, fa, R)
	a = m.M
	fc = jq
cE:
	fd = 0
	if fd <= fc {
		goto cF
	}
	I = fd
	J = R
	az = b3
	goto k
N:
	i3 = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aY = i3
	goto M
aH:
	if eu&67108864 == 0 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bU {
		goto cG
	}
	b0 = 0
aR:
	aY = b0
	goto M
g:
	eA = av
	goto cu
cs:
	bT = d
cH:
	if bT == 0 {
		goto cI
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if ez != e {
		bT = ez
		goto cH
	}
	av = ev
	goto g
ct:
	bR = bQ + 16
	bS = ew + -1
cJ:
	ex = *(*int32)(unsafe.Add(a, uint32(bR)))
	ey = base.B2i32(ex == e)
	if ex == e {
		av = ey
		goto g
	}
	if bS != 0 {
		bR = bR + 4
		bS = bS + -1
		goto cJ
	}
	av = ey
	goto g
cI:
	iW = m.G14
	av = base.B2i32(e == iW)
	goto g
cG:
	bV = e + 16
	eB = bU
cK:
	iX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if d == iX {
		goto cL
	}
	eC = eB + -1
	if eC != 0 {
		bV = bV + 4
		eB = eC
		goto cK
	}
	bW = 0
cM:
	ag = *(*int32)(unsafe.Add(a, uint32(e+16+bW<<2)))
	iY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if -1 < iZ {
		goto i
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if i0&64 == 0 {
		goto i
	}
	aX = 1
	if d == ag {
		aw = aX
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bX == 0 {
		goto cN
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if eD < 1 {
		goto i
	}
	bY = bX + 16
	eE = eD
cO:
	i1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i1 == ag {
		aw = aX
		goto j
	}
	eF = eE + -1
	if eF == 0 {
		goto i
	}
	bY = bY + 4
	eE = eF
	goto cO
cL:
	b0 = 1
	goto aR
j:
	b0 = aw
	goto aR
cP:
	aw = 0
	goto j
i:
	eH = bW + 1
	if eH != bU {
		bW = eH
		goto cM
	}
	goto cP
cN:
	bZ = d
cQ:
	if bZ == 0 {
		goto cR
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if eG != ag {
		bZ = eG
		goto cQ
	}
	aw = aX
	goto j
cR:
	i2 = m.G14
	if ag == i2 {
		aw = aX
		goto j
	}
	goto i
cw:
	eU = 0
	eV = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eV < eU {
		I = t
		J = eU
		az = a0
		goto k
	}
	eW = eV
	goto cx
h:
	fg = m.Env.PyThreadState_Get(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a2 == 0 {
		goto aS
	}
	js = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if js == aj {
		goto aS
	}
	jt = m.Env.PyException_SetTraceback(m, a2, aj)
	a = m.M
aS:
	a3 = *(*int32)(unsafe.Add(a, uint32(fg)+88))
	*(*int32)(unsafe.Add(a, uint32(fg)+88)) = a2
	if a3 == 0 {
		goto R
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fh {
		goto R
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fi
	if fi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
R:
	if a1 == 0 {
		goto S
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		goto S
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	if fk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
S:
	if aj == 0 {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	S = a4
	T = 418
	goto e
cz:
	e2 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= e2 {
		e3 = e2
		goto cA
	}
	I = u
	J = 0
	az = a0
	goto k
cB:
	jl = m.Env.PyObject_GetAttr(m, b2, e6)
	a = m.M
	Q = jl
	goto cC
cD:
	jr = m.Env.PyObject_SetAttr(m, b4, fa, R)
	a = m.M
	fc = jr
	goto cE
cF:
	fe = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fe {
		goto h
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ff
	if ff != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto h
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fJ + 1
cS:
	aA = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aA != 0 {
		goto cT
	}
	b7 = 0
aT:
	v = b7
	w = b6
	a9 = B
	goto be
cT:
	fK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fK {
		b7 = aA
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fK + 1
	b7 = aA
	goto aT
cU:
	gk = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gl
	if bf == gl {
		goto U
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gm {
		goto U
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gn
	if gn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
U:
	if w == 0 {
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if v == 0 {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bh == 0 {
		goto aU
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if jJ == al {
		goto aU
	}
	jK = m.Env.PyException_SetTraceback(m, bh, al)
	a = m.M
aU:
	bi = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = bh
	if bi == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
X:
	if bg == 0 {
		goto Y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gv {
		goto Y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gw
	if gw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Y:
	if al == 0 {
		goto Z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gx {
		goto Z
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gy
	if gy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	gz = az
	bj = aB
	goto bj
bg:
	jA = m.Env.PyObject_GetAttr(m, b8, fM)
	a = m.M
	W = jA
	goto bh
aV:
	goto cU
aW:
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gg {
		goto aX
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	if gh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aX:
	gi = 0
	if gf != 0 {
		ba = gi
		goto bf
	}
	gj = gi
	goto aV
bi:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[58])))
	fO = Fn10496(m, W, jC)
	a = m.M
	if !(0 <= fO) {
		b9 = ba
		ca = W
		cb = 423
		goto ae
	}
	fP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fP {
		goto aY
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fQ
	if fQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aY:
	if fO == 0 {
		gj = ba
		goto aV
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fR + 1
cV:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fS
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	x = m.Env.PyObject_VectorcallMethod(m, jE, b+56, int32(-2147483647), fS)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fT {
		goto aZ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fU
	if fU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aZ:
	if x != 0 {
		goto cW
	}
	fV = 0
	fY = fV
	fZ = fV
cX:
	b9 = fY
	ca = fZ
	cb = 424
	goto ae
cW:
	jF = m.G31
	if x == jF {
		goto a0
	}
	jG = m.G30
	if x == jG {
		goto a0
	}
	jH = m.G5
	if x != jH {
		goto cY
	}
a0:
	jI = m.G31
	gf = base.B2i32(x == jI)
	goto aW
cY:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fW <= fX {
		gf = fX
		goto aW
	}
	fY = fW
	fZ = x
	goto cX
a6:
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto a1
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a1:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	jL = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[48])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if gF == gD {
		goto cZ
	}
	jN = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, cd, gE, n)
	a = m.M
	gG = jN
c0:
	gH = 0
	if gG < gH {
		f = l1
		g = gA
		h = gH
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gI {
		goto a2
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gJ
	if gJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	jP = m.G31
	gK = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < gK {
		goto c1
	}
	jQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(jQ))) = gK + 1
c1:
	jR = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jR
	goto b
cZ:
	jO = m.Env.PyObject_SetAttr(m, cd, gE, n)
	a = m.M
	gG = jO
	goto c0
}
func Fn12849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gC, b, ci, gD, aS, cj, bu, ck, bv, cl, bw, gE, gF, bx, cm, by int32
	var cn, aT, gG, gH, gI, bz, gJ, gK, co, bA, bB, cp, gL, cq, cr, bC int32
	var ae, af, gM, gN, gO, gP, cs, g, f, r, ct, gQ, gR, aA, cu, cv int32
	var cw, cx, cy, bD, ag, gS, bE, N, gT, cz, bF, cA, bG, cB, gU, O int32
	var P, Q, gV, cC, gW, cD, gX, gY, R, gZ, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, g0, bH, g1, aB, cN, aU, g2, g3, g4, aV, cO, cP, cQ int32
	var g5, cR, g6, g7, cS, g8, g9, ha, cT, bI, S, hb, cU, hc, cV, hd int32
	var he, T, cW, cX, bJ, cY, cZ, c0, c1, c2, hf, aW, hg, l, c3, c4 int32
	var hh, hi, hj, c5, bK, c6, c7, hk, hl, hm, c8, bL, U, hn, c9, ho int32
	var da, hp, hq, ah, db, dc, V, hr, dd, hs, de, ht, hu, ai, df, dg int32
	var dh, di, e, aX, hv, bM, W, hw, dj, bN, dk, bO, dl, hx, aj, s int32
	var t, dm, dn, hy, bP, hz, aC, do, dp, hA, hB, hC, dq, u, hD, dr int32
	var hE, ds, hF, hG, n, dt, du, hH, hI, ak, al, dv, dw, bQ, bR, dx int32
	var dy, C, X, aY, aZ, dz, aD, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, hJ, dO, hK, dP, hL, aE, a0, dQ, dR, o, bS int32
	var a1, dS, dT, dU, dV, dW, dX, hM, a2, Y, D, hN, dY, hO, hP, hQ int32
	var hR, hS, bT, dZ, bU, d0, hT, d1, bV, d2, hU, hV, bW, d3, h, d4 int32
	var hW, d5, hX, d6, hY, hZ, p, aF, d7, h0, bX, h1, aG, d8, d9, h2 int32
	var h3, h4, ea, h5, i, h6, h7, h8, h9, eb, ec, ed, ee, am, ia, bY int32
	var Z, ib, ef, bZ, eg, b0, eh, ic, E, F, G, ei, ej, id, b1, ie int32
	var aH, ek, el, ig, ih, ii, em, b2, H, ij, en, ik, eo, il, im, q int32
	var b3, ep, eq, er, in, io, an, ao, es, et, b4, b5, eu, ev, I, aa int32
	var a3, a4, ip, iq, ew, aI, ex, ey, ez, eA, ir, is, it, eB, eC, eD int32
	var ap, iu, eE, iv, eF, iw, ix, iy, iz, iA, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, v, eQ, eR, iB, iC, J, iD, eS, iE, eT, iF, iG int32
	var w, eU, eV, iH, iI, aJ, aK, eW, eX, b6, b7, eY, eZ, ab, aL, a5 int32
	var a6, iJ, iK, e0, e1, e2, iL, aM, b8, a7, e3, e4, e5, iM, iN, iO int32
	var iP, iQ, iR, aq, e6, e7, e8, e9, iS, b9, iT, iU, fa, fb, fc, x int32
	var iV, fd, iW, fe, iX, iY, ac, ff, fg, fh, fi, fj, fk, fl, fm, ca int32
	var iZ, fn, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, a8, fo, a9 int32
	var jb, ar, jc, ba, fp, fq, fr, fs, ft, fu, fv, y, fw, jd, je, fx int32
	var jf, fy, aN, fz, fA, cb, jg, jh, as, fB, fC, fD, cc, cd, ce, fE int32
	var fF, bb, bc, fG, bd, be, z, A, at, aO, ad, fH, fI, bf, fJ, fK int32
	var fL, fM, fN, fO, B, ji, jj, fP, fQ, fR, cf, fS, aP, fT, cg, fU int32
	var au, av, ch, fV, fW, fX, bg, fY, fZ, f0, f1, f2, f3, aw, bh, bi int32
	var jk, jl, bj, f4, f5, f6, f7, f8, f9, ax, K, ga, bk, gb, gc, gd int32
	var ge, gf, gg, c, d, bl, gh, gi, j, k, bm, gj, gk, bn, gl, gm int32
	var bo, gn, gp, gq, ay, az, gr, gs, L, bp, gt, gu, bq, gv, gw, aQ int32
	var br, jm, jn, jo, bs, gx, gy, bt, gz, gA, gB, aR int32
	var jp int64
	_, _, _, _ = gI, jc, jl, jo
	gC = m.G0
	b = gC - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ci = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gD
	jp = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jp
	if l3 == 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto i
	}
	if aS == 0 {
		goto ac
	}
	cj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto ad
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 40373
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT + 30796
	gG = m.G10
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, aT+124823, b)
	a = m.M
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bt == 0 {
		goto p
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gz {
		goto p
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gA
	if gA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	gB = m.G1
	Fn12702(m, gB+40330, 146, gB+903)
	a = m.M
	aR = 0
k:
	m.G0 = b + 128
	return aR
i:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bs == 0 {
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gx {
		goto j
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gy
	if gy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br + 40373
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br + 30796
	jm = m.G10
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, br+124823, b+32)
	a = m.M
	goto i
aW:
	aQ = ae + 2
	goto f
aX:
	aQ = ae + 3
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ct + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aA = m.Env.PyObject_VectorcallMethod(m, gR, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cw
	if aA != 0 {
		goto aZ
	}
	c = cw
	d = 151
a:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bl == 0 {
		j = c
		k = d
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gh {
		j = c
		k = d
		goto b
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gi
	if gi != 0 {
		j = c
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	j = c
	k = d
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto q
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gj {
		goto q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gk
	if gk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bn == 0 {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gl {
		goto r
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gm
	if gm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo == 0 {
		goto s
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto s
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	gq = m.G1
	Fn12702(m, gq+40330, k, gq+903)
	a = m.M
	ay = j
	az = 0
af:
	if ay == 0 {
		L = az
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gr {
		L = az
		goto m
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gs
	if gs != 0 {
		L = az
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	L = az
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bp == 0 {
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gu
	if gu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq == 0 {
		aR = L
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gv {
		aR = L
		goto k
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gw
	if gw != 0 {
		aR = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aR = L
	goto k
ag:
	co = (2 - l2) & 3
	if co == 0 {
		bC = l2
		goto a0
	}
	bA = l2
	bB = b + 56 + l2<<2
	cp = co
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gL == 0 {
		aQ = bA
		goto f
	}
	cq = bA + 1
	cr = cp + -1
	if cr != 0 {
		bA = cq
		bB = bB + 4
		cp = cr
		goto a1
	}
	bC = cq
a0:
	if uint32(l2+1) < 3 {
		goto l
	}
	ae = bC
	af = b + 56 + bC<<2
a2:
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if gM == 0 {
		aQ = ae
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if gN != 0 {
		goto a3
	}
	aQ = ae + 1
	goto f
aT:
	bz = 0
	gJ = m.G1
	gK = Fn12822(m, l3, cj, b+96, bz, b+56, l2, aS, gJ+40373, bz)
	a = m.M
	if gK < bz {
		goto i
	}
	goto ag
ac:
	if l2 != 2 {
		goto aV
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cm + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	goto l
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = 0
	gE = m.G1
	gF = Fn12822(m, l3, cj, b+96, bw, b+56, l2, aS, gE+40373, bw)
	a = m.M
	if gF < bw {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ck {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	goto ad
a3:
	gO = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if gO == 0 {
		goto aW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if gP == 0 {
		goto aX
	}
	cs = ae + 4
	if cs != 2 {
		ae = cs
		af = af + 16
		goto a2
	}
	goto l
aZ:
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	bD = b + 100
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bE = gS
a8:
	N = *(*int32)(unsafe.Add(a, uint32(bE)))
	if N == 0 {
		goto a9
	}
	gT = m.G5
	if N != gT {
		goto ba
	}
a9:
	cz = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if cz != 0 {
		bE = cz
		goto a8
	}
	bF = 0
	O = bF
	P = bF
	Q = bF
bb:
	gV = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[65])))
	gW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cD == 0 {
		goto bc
	}
	gX = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, f, cC)
	a = m.M
	R = gX
bd:
	if R == 0 {
		goto ai
	}
	gZ = m.Env.PyObject_DelItem(m, R, g)
	a = m.M
	if gZ < 0 {
		goto ai
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto aj
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	if P == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if O == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cM = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[66])))
	bH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[67])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bH, g1)
	a = m.M
	if aB == 0 {
		goto be
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cN {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	S = aB
bg:
	hb = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[68])))
	hc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cV == 0 {
		goto bh
	}
	hd = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, S, cU)
	a = m.M
	T = hd
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if T != 0 {
		goto bj
	}
	c = 0
	d = 157
	goto a
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cA {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cA + 1
bk:
	bG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cB {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cB + 1
bl:
	gU = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	P = bG
	Q = gU
	goto bb
bc:
	gY = m.Env.PyObject_GetAttr(m, f, cC)
	a = m.M
	R = gY
	goto bd
bm:
	Fn12832(m, ag, P, O, Q)
	a = m.M
	c = aU
	d = 153
	goto a
be:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	g8 = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, cS, g9)
	a = m.M
	if ha != 0 {
		goto bn
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cT
	j = cT
	k = 157
	goto b
ai:
	Fn12674(m, R)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	g2 = m.G54
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn12831(m, ag, g3)
	a = m.M
	if g4 == aU {
		goto bm
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = cO
	if aV == cO {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	g5 = m.G30
	cR = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < cR {
		goto bo
	}
	g6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(g6))) = cR + 1
bo:
	Fn12832(m, ag, P, O, Q)
	a = m.M
	g7 = m.G30
	L = g7
	goto m
ak:
	bI = Fn12705(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	if bI != 0 {
		S = bI
		goto bg
	}
	j = 0
	k = 157
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bh:
	he = m.Env.PyObject_GetAttr(m, S, cU)
	a = m.M
	T = he
	goto bi
bj:
	cW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	cY = Fn12842(m, g, T)
	a = m.M
	if !(bJ <= cY) {
		j = bJ
		k = 157
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[66])))
	aW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[67])))
	hg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, hf, aW, hg)
	a = m.M
	if cY == c1 {
		goto bp
	}
	if l == 0 {
		goto bq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	V = l
bs:
	hr = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[69])))
	hs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if de == 0 {
		goto bt
	}
	ht = m.T0[de].(func(*base.Module, int32, int32) int32)(m, V, dd)
	a = m.M
	ai = ht
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai != 0 {
		goto bv
	}
	j = 0
	k = 158
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bM = hv
bw:
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	if W == 0 {
		goto bx
	}
	hw = m.G5
	if W != hw {
		goto by
	}
bx:
	dj = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if dj != 0 {
		bM = dj
		goto bw
	}
	bN = 0
	aj = bN
	s = bN
	t = bN
bz:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	dn = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[66])))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[67])))
	hz = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bP, hz)
	a = m.M
	if aC == dm {
		goto bA
	}
	do = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < do {
		u = aC
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = do + 1
	u = aC
an:
	hD = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[67])))
	hE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if ds == 0 {
		goto bB
	}
	hF = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, u, dr)
	a = m.M
	n = hF
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if n == 0 {
		o = u
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto ao
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hI = m.G43
	if hH == hI {
		goto bD
	}
	C = 0
	X = n
	aY = bD
	aZ = -2147483646
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	dz = 0
	aD = Fn12691(m, X, aY, aZ, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	if C == dz {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dE
	if aD == dE {
		goto bE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aq:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dH
	if s == dH {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dK {
		goto B
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dL
	if dL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	hJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[65])))
	hK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dP == 0 {
		goto bF
	}
	hL = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, f, dO)
	a = m.M
	i = hL
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto bH
	}
	j = e
	k = 170
	goto b
ar:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	e = dh
	goto g
bp:
	if l == 0 {
		goto bI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c6 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	U = l
bK:
	hn = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[70])))
	ho = *(*int32)(unsafe.Add(a, uint32(U)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if da == 0 {
		goto bL
	}
	hp = m.T0[da].(func(*base.Module, int32, int32) int32)(m, U, c9)
	a = m.M
	ah = hp
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah != 0 {
		goto bN
	}
	c = 0
	d = 160
	goto a
bq:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto as
	}
	hh = m.G11
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, c4, hi)
	a = m.M
	if hj != 0 {
		goto bO
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	c = c5
	d = 158
	goto a
as:
	bK = Fn12705(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	if bK != 0 {
		V = bK
		goto bs
	}
	c = 0
	d = 158
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bI:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto at
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, c7, hl)
	a = m.M
	if hm != 0 {
		goto bP
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8
	j = c8
	k = 160
	goto b
at:
	bL = Fn12705(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	if bL != 0 {
		U = bL
		goto bK
	}
	j = 0
	k = 160
	goto b
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bL:
	hq = m.Env.PyObject_GetAttr(m, U, c9)
	a = m.M
	ah = hq
	goto bM
bN:
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		e = ah
		goto g
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		e = ah
		goto g
	}
	dh = ah
	di = U
	goto ar
bt:
	hu = m.Env.PyObject_GetAttr(m, V, dd)
	a = m.M
	ai = hu
	goto bu
bv:
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		e = ai
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		e = ai
		goto g
	}
	dh = ai
	di = V
	goto ar
by:
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dk {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dk + 1
bQ:
	bO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dl {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dl + 1
bR:
	hx = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	aj = W
	s = bO
	t = hx
	goto bz
h:
	ga = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aj
	if bk == 0 {
		goto D
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gb {
		goto D
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gc
	if gc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto E
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if t == 0 {
		c = e
		d = K
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gf {
		c = e
		d = K
		goto a
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gg
	if gg != 0 {
		c = e
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = e
	d = K
	goto a
d:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if A == ad {
		goto F
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto F
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf == 0 {
		goto G
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fJ {
		goto G
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fK
	if fK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	if z == fL {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	fO = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fO)))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ji
	if B == 0 {
		goto bS
	}
	jj = m.G5
	if B != jj {
		goto bT
	}
bS:
	fP = 0
	if B == fP {
		goto I
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto I
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	fU = 0
	au = fU
	av = fU
	ch = fP
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	Fn12840(m, aO, b+92, b+88, b+84)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fV {
		goto au
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fW
	if fW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = ch
	if bg == 0 {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	if av == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	if au == 0 {
		goto L
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto L
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto av
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if jk == aw {
		goto av
	}
	jl = m.Env.PyException_SetTraceback(m, bi, aw)
	a = m.M
av:
	bj = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	*(*int32)(unsafe.Add(a, uint32(aO)+88)) = bi
	if bj == 0 {
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	if aw == 0 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	K = at
	goto h
n:
	z = 0
	A = bd
	at = be
	goto d
P:
	iV = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[71])))
	iW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fe == 0 {
		goto bV
	}
	iX = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, x, fd)
	a = m.M
	ac = iX
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	if ac != 0 {
		goto bX
	}
	z = p
	A = x
	at = aF
	goto d
bF:
	h5 = m.Env.PyObject_GetAttr(m, f, dO)
	a = m.M
	i = h5
	goto bG
c:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == bS {
		goto Q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	if o == dU {
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dV {
		goto R
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dW
	if dW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	dX = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	hM = m.G67
	a2 = 163
	if dX == 0 {
		K = a2
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	D = *(*int32)(unsafe.Add(a, uint32(hM)))
	if Y == D {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if dY&67108864 == 0 {
		goto bY
	}
	hO = Fn12829(m, Y, D)
	a = m.M
	bW = hO
aw:
	if bW == 0 {
		K = a2
		goto h
	}
S:
	d3 = m.G1
	Fn12702(m, d3+40330, 163, d3+903)
	a = m.M
	Fn12840(m, aX, b+120, b+116, b+124)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d4 + 1
bZ:
	hW = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[72])))
	hX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d6 == 0 {
		goto b0
	}
	hY = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, h, d5)
	a = m.M
	p = hY
b1:
	aF = 165
	if p != 0 {
		goto b2
	}
	bd = 0
	be = aF
	goto n
bA:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ax
	}
	hA = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dp, hB)
	a = m.M
	if hC != 0 {
		goto b3
	}
	o = 0
	goto c
ax:
	dq = Fn12705(m, bP)
	a = m.M
	if dq != 0 {
		u = dq
		goto an
	}
	o = 0
	goto c
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bB:
	hG = m.Env.PyObject_GetAttr(m, u, dr)
	a = m.M
	n = hG
	goto bC
bD:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dv + 1
b4:
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dw + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	bQ = 3
	bR = b + 96
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		C = ak
		X = al
		aY = bR
		aZ = bQ
		goto y
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		C = ak
		X = al
		aY = bR
		aZ = bQ
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	C = ak
	X = al
	aY = bR
	aZ = bQ
	goto y
bE:
	aE = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == aE {
		o = aE
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dQ {
		o = aE
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dR
	if dR != 0 {
		o = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	o = aE
	goto c
bY:
	hP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+84))
	if -1 < hQ {
		goto o
	}
	if -1 < dY {
		goto o
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if hR&1073741824 == 0 {
		goto o
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if hS&64 == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bT == 0 {
		goto b6
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if dZ < 1 {
		K = a2
		goto h
	}
	bU = bT + 16
	d0 = dZ
b7:
	hT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if hT == D {
		goto S
	}
	d1 = d0 + -1
	if d1 == 0 {
		K = a2
		goto h
	}
	bU = bU + 4
	d0 = d1
	goto b7
o:
	hV = m.Env.PyErr_GivenExceptionMatches(m, Y, D)
	a = m.M
	bW = hV
	goto aw
b6:
	bV = Y
b8:
	if bV == 0 {
		goto b9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if d2 != D {
		bV = d2
		goto b8
	}
	goto S
b9:
	hU = m.G14
	bW = base.B2i32(D == hU)
	goto aw
b0:
	hZ = m.Env.PyObject_GetAttr(m, h, d5)
	a = m.M
	p = hZ
	goto b1
b2:
	d7 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[66])))
	bX = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[72])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bX, h1)
	a = m.M
	if aG == 0 {
		goto ca
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		x = aG
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8 + 1
	x = aG
	goto P
ca:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ay
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, d9, h3)
	a = m.M
	if h4 != 0 {
		goto cb
	}
	z = p
	A = 0
	at = aF
	goto d
ay:
	ea = Fn12705(m, bX)
	a = m.M
	if ea != 0 {
		x = ea
		goto P
	}
	z = p
	A = 0
	at = aF
	goto d
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bH:
	h6 = m.G31
	if i == h6 {
		goto az
	}
	h7 = m.G30
	if i == h7 {
		goto az
	}
	h8 = m.G5
	if i != h8 {
		goto cc
	}
az:
	h9 = m.G31
	ec = base.B2i32(i == h9)
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if ec != 0 {
		goto e
	}
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bY = ia
ce:
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	if Z == 0 {
		goto cf
	}
	ib = m.G5
	if Z != ib {
		goto cg
	}
cf:
	ef = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if ef != 0 {
		bY = ef
		goto ce
	}
	bZ = 0
	E = bZ
	F = bZ
	G = bZ
ch:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ei
	ej = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[66])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[67])))
	ie = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, id, b1, ie)
	a = m.M
	if aH == ei {
		goto ci
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ek {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ek + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	H = aH
ck:
	ij = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[73])))
	ik = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if eo == 0 {
		goto cl
	}
	il = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, H, en)
	a = m.M
	q = il
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	if q != 0 {
		goto cn
	}
	b3 = H
aB:
	ep = 0
	eB = b3
	eC = ep
	eD = ep
co:
	Fn12674(m, eC)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	Fn12674(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	iu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12674(m, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn12674(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	eE = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if eE == ap {
		eF = ap
		goto cp
	}
	iv = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	eF = iv
cp:
	iw = m.G67
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.G25
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = Fn12738(m, eF, iz, ix)
	a = m.M
	if iA != 0 {
		goto cq
	}
	Fn12832(m, am, F, E, G)
	a = m.M
	c = e
	d = 172
	goto a
cc:
	eb = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= eb {
		ec = eb
		goto cd
	}
	c = e
	d = 170
	goto a
e:
	fa = m.G31
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		ay = e
		az = fa
		goto af
	}
	fc = m.G31
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	ay = e
	az = fc
	goto af
cg:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eg {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg + 1
cr:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eh {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eh + 1
cs:
	ic = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	E = Z
	F = b0
	G = ic
	goto ch
cq:
	eP = m.G1
	Fn12702(m, eP+40330, 172, eP+903)
	a = m.M
	Fn12840(m, am, b+124, b+112, b+116)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
ct:
	eR = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[74])))
	J = Fn12689(m, iC)
	a = m.M
	if J == eR {
		b8 = eR
		goto aC
	}
	iD = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[75])))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if eT == 0 {
		goto cu
	}
	iF = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, J, eS)
	a = m.M
	w = iF
cv:
	if w != 0 {
		goto cw
	}
	b8 = J
aC:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	Fn12674(m, b8)
	a = m.M
	Fn12841(m, a7, b+84, b+88, b+92)
	a = m.M
	Fn12840(m, a7, b+72, b+76, b+80)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e4 {
		goto aD
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e5
	if e5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12832(m, a7, iM, iN, iO)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12730(m, a7, iP, iQ, iR)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	Fn12832(m, am, F, E, G)
	a = m.M
	c = e
	d = 174
	goto a
cx:
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eI
	if F == eI {
		goto T
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if E == 0 {
		goto U
	}
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	if G == 0 {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto e
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
cn:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(q)+4))
	io = m.G43
	if in == io {
		goto cy
	}
	I = 0
	aa = q
	a3 = -2147483647
	a4 = bD
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iq
	ew = 0
	aI = Fn12691(m, aa, a4, a3, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	if I == ew {
		goto W
	}
	ex = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ez {
		goto aG
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA
	if eA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if aI != 0 {
		goto cx
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+120))
	is = *(*int32)(unsafe.Add(a, uint32(b)+116))
	it = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eB = ir
	eC = it
	eD = is
	goto co
ci:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aH
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, el, ih)
	a = m.M
	if ii != 0 {
		goto cz
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = em
	b3 = em
	goto aB
aH:
	b2 = Fn12705(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	if b2 != 0 {
		H = b2
		goto ck
	}
	b3 = 0
	goto aB
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cl:
	im = m.Env.PyObject_GetAttr(m, H, en)
	a = m.M
	q = im
	goto cm
cy:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	es = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < es {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = es + 1
cA:
	et = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < et {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = et + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	b4 = 2
	b5 = b + 96
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		I = an
		aa = ao
		a3 = b4
		a4 = b5
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		I = an
		aa = ao
		a3 = b4
		a4 = b5
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = an
	aa = ao
	a3 = b4
	a4 = b5
	goto V
cC:
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12674(m, iS)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	iT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12674(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	iU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12674(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	Fn12832(m, am, F, E, G)
	a = m.M
	goto e
cu:
	iG = m.Env.PyObject_GetAttr(m, J, eS)
	a = m.M
	w = iG
	goto cv
cw:
	eU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eU {
		goto aK
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eV
	if eV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	iH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iI = m.G43
	if iH == iI {
		goto cD
	}
	ab = w
	aL = 0
	a5 = -2147483646
	a6 = bD
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iK
	e0 = Fn12691(m, ab, a6, a5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e0
	Fn12674(m, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e1 {
		aM = e0
		goto cE
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2
	if e2 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cF:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aM = iL
cE:
	if aM != 0 {
		goto cC
	}
	b8 = 0
	goto aC
cD:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW + 1
cG:
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eX + 1
cH:
	b6 = 3
	b7 = b + 96
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eY {
		ab = aJ
		aL = aK
		a5 = b6
		a6 = b7
		goto X
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eZ
	if eZ != 0 {
		ab = aJ
		aL = aK
		a5 = b6
		a6 = b7
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ab = aJ
	aL = aK
	a5 = b6
	a6 = b7
	goto X
bV:
	iY = m.Env.PyObject_GetAttr(m, x, fd)
	a = m.M
	ac = iY
	goto bW
bX:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aL
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	fh = Fn12842(m, p, ac)
	a = m.M
	if !(0 <= fh) {
		z = p
		A = 0
		at = aF
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aM:
	fk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fk {
		goto aN
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fl
	if fl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fm
	if fh == fm {
		goto cI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iZ = m.G17
	if ca != iZ {
		goto cJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fn {
		y = g
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fn + 1
	y = g
aO:
	fw = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = je
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	fx = 166
	jf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aN = Fn12836(m, b+96, jf+21, fy<<25>>31+int32(uint32(fy)>>2)&7)
	a = m.M
	if aN == 0 {
		bd = y
		be = fx
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	jg = m.G6
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	as = Fn12691(m, jh, b+68, -2147483647, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	fB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fB {
		goto aQ
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fC
	if fC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	fD = 0
	if as == fD {
		z = fD
		A = cb
		at = fx
		goto d
	}
	cc = 0
	Fn12692(m, as, cc, cc, cc)
	a = m.M
	cd = 166
	ce = b + 112
	fE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fE {
		bb = ce
		bc = cd
		goto Y
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fF
	if fF != 0 {
		bb = ce
		bc = cd
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bb = ce
	bc = cd
Y:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	bd = fG
	be = bc
	goto n
cI:
	fo = m.Env.PyThreadState_Get(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if jb == ar {
		goto cK
	}
	jc = m.Env.PyException_SetTraceback(m, h, ar)
	a = m.M
cK:
	ba = *(*int32)(unsafe.Add(a, uint32(fo)+88))
	*(*int32)(unsafe.Add(a, uint32(fo)+88)) = h
	if ba == 0 {
		goto Z
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fp {
		goto Z
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq
	if fq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	if a9 == 0 {
		goto aa
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		goto aa
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fs
	if fs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	if ar == 0 {
		goto ab
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fv
	bb = b + 124
	bc = 168
	goto Y
cJ:
	i0 = m.G36
	if ca != i0 {
		goto cL
	}
	i1 = m.G36
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+44))
	i3 = m.T0[i2].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a8 = i3
aR:
	if a8 != 0 {
		y = a8
		goto aO
	}
	bd = 0
	be = 166
	goto n
cL:
	i4 = m.G35
	if ca == i4 {
		i5 = m.G35
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)+44))
		i7 = m.T0[i6].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		a8 = i7
		goto aR
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[80])))
	ja = m.Env.PyObject_Format(m, g, i9)
	a = m.M
	a8 = ja
	goto aR
bT:
	cf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fS {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fS + 1
cM:
	aP = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aP != 0 {
		goto cN
	}
	cg = 0
aS:
	au = cg
	av = cf
	ch = B
	goto bU
cN:
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		cg = aP
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fT + 1
	cg = aP
	goto aS
}
func Fn12900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gy, b, aG, gz, bf, bg, bY, bh, bZ, bi, b0, bj, b1, bk, b2, bl int32
	var b3, bm, gA, gB, b4, gC, b5, gD, b6, V, b7, gE, b8, gF, b9, W int32
	var gG, bn, gH, bo, gI, bp, gJ, bq, aH, ca, cb, aI, cc, br, bs, bt int32
	var cd, bu, ce, bv, cf, bw, cg, gK, ch, gL, ci, bx, gM, cj, gN, ck int32
	var aj, gO, cl, cm, gP, gQ, gR, L, v, N, gS, gT, gU, c, cn, co int32
	var q, cp, cq, cr, aJ, by, gV, gW, gX, cs, ct, gY, gZ, j, cu, cv int32
	var cw, cx, g0, g1, aK, cy, bz, cz, cA, cB, cC, cD, g2, cE, g3, cF int32
	var g4, g5, O, cG, g6, g7, g8, cH, cI, g9, cJ, ha, cK, hb, hc, cL int32
	var hd, cM, he, cN, hf, hg, cO, cP, cQ, hh, hi, P, cR, cS, hj, cT int32
	var hk, cU, hl, hm, cV, cW, cX, cY, hn, cZ, ho, c0, hp, hq, c1, hr int32
	var c2, hs, c3, ht, hu, hv, hw, c4, hx, c5, hy, c6, hz, hA, hB, hC int32
	var c7, hD, hE, w, hF, c8, hG, c9, hH, hI, k, aL, da, db, hJ, dc int32
	var hK, dd, hL, hM, X, hN, hO, bA, bB, de, df, dg, dh, di, ak, bC int32
	var dj, x, dk, dl, dm, dn, hP, do, hQ, dp, hR, hS, e, dq, dr, hT int32
	var hU, y, hV, ds, hW, dt, hX, hY, r, du, dv, hZ, h0, bD, bE, dw int32
	var dx, dy, dz, al, dA, bF, dB, l, dC, dD, h1, h2, h3, h4, dE, dF int32
	var dG, dH, h5, h6, z, h7, dI, h8, dJ, h9, ia, s, bG, dK, dL, ib int32
	var ic, bH, bI, dM, dN, dO, dP, bJ, dQ, am, dR, n, dS, dT, id, ie int32
	var ig, ih, dU, dV, dW, dX, ii, ij, A, ik, dY, il, dZ, im, in, t int32
	var d0, d1, io, ip, bK, bL, d2, d3, d4, d5, an, d6, bM, d7, o, d8 int32
	var d9, iq, ir, is, it, ea, eb, ec, ed, iu, iv, B, iw, ee, ix, ef int32
	var iy, iz, iA, iB, eg, iC, eh, iD, ei, iE, iF, iG, iH, ej, iI, ek int32
	var iJ, el, iK, iL, iM, iN, em, bN, iO, iP, aM, iQ, iR, ao, bO, en int32
	var eo, iS, ep, iT, eq, iU, iV, p, er, es, iW, et, iX, eu, iY, iZ int32
	var Y, i0, i1, bP, bQ, ev, ew, ex, ey, ez, bR, ap, eA, i2, aN, eB int32
	var eC, eD, eE, eF, eG, i3, eH, i4, eI, i5, i6, g, eJ, i7, eK, i8 int32
	var eL, i9, ja, u, eM, jb, eN, jc, eO, jd, je, Z, eP, eQ, eR, jf int32
	var jg, aO, eS, eT, eU, eV, eW, eX, eY, eZ, jh, e0, ji, e1, jj, jk int32
	var f, e2, jl, e3, jm, e4, jn, jo, C, e5, jp, e6, jq, e7, jr, js int32
	var Q, jt, e8, ju, e9, jv, jw, aa, jx, jy, aP, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, jz, jA, fm, jB, fn, jC, jD, h, fo int32
	var jE, jF, D, jG, fp, jH, fq, jI, jJ, ab, fr, fs, jK, jL, jM, aQ int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, d, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, bS, ac, ad, ae, fP, fQ, bT, bU, bV int32
	var aR, af, aq, ar, as, at, au, av, fR, fS, E, F, G, H, I, J int32
	var fT, fU, aw, ax, ay, az, aA, aS, aT, aU, aV, aW, fV, fW, aB, aC int32
	var aD, aE, aX, aY, aZ, a0, fX, fY, R, S, T, fZ, f0, f1, f2, f3 int32
	var ag, U, f4, bW, ah, ai, f5, f6, i, f7, K, a1, f8, f9, a2, ga int32
	var gb, a3, gc, gd, a4, ge, gf, a5, gg, gh, a6, gi, gj, a7, a8, jN int32
	var jO, jP, a9, gk, gl, ba, gm, gn, bb, gp, gq, bc, gr, gs, bd, gt int32
	var gu, be, gv, gw, gx, aF int32
	var bX, jQ, jR, jS int64
	_, _, _ = gO, gR, jP
	gy = m.G0
	b = gy - 128
	m.G0 = b
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	aG = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gz
	jQ = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jS
	if l3 == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto k
	}
	if bf == 0 {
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
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 30796
	gO = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aN
	}
	cl = aj + 6360
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	if l2 < 4 {
		goto aP
	}
	cm = 6
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	gP = m.G10
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, aj+124823, b)
	a = m.M
f:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto l
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto l
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb == 0 {
		goto m
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gp {
		goto m
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gq
	if gq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc == 0 {
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gr {
		goto n
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gs
	if gs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto o
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gt {
		goto o
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gu
	if gu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be == 0 {
		goto p
	}
	gv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gv {
		goto p
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gw
	if gw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
p:
	gx = m.G1
	Fn12702(m, gx+100703, 489, gx+903)
	a = m.M
	aF = 0
g:
	m.G0 = b + 128
	return aF
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 == 0 {
		goto f
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gk {
		goto f
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gl
	if gl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 30796
	jN = m.G10
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, a8+124823, b+32)
	a = m.M
	goto k
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto aR
	}
	gS = m.G1
	gT = m.G6
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+55529)
	a = m.M
	i = 490
b:
	f7 = m.G1
	Fn12702(m, f7+100703, i, f7+903)
	a = m.M
	K = 0
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a2 == 0 {
		goto r
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ga {
		goto r
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gb
	if gb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto s
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gc {
		goto s
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gd
	if gd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto t
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ge {
		goto t
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gf
	if gf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		goto u
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gg {
		goto u
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gh
	if gh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		aF = K
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gi {
		aF = K
		goto g
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gj
	if gj != 0 {
		aF = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aF = K
	goto g
D:
	bq = 0
	switch l2 + -4 {
	case 0:
		br = bq
		bs = bq
		goto K
	case 1:
		cb = bq
		goto L
	case 2:
		goto aS
	default:
		goto aM
	}
E:
	bm = 0
	gA = m.G1
	gB = Fn12822(m, l3, l1+l2<<2, b+64, bm, b+96, l2, bf, gA+104311, bm)
	a = m.M
	if gB < bm {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b4 != 0 {
		V = b4
		goto aT
	}
	gC = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < b5 {
		goto aU
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = b5 + 1
aU:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	V = b6
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b7 != 0 {
		W = b7
		goto aV
	}
	gE = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < b8 {
		goto aW
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = b8 + 1
aW:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	W = b9
aV:
	if 3 < uint32(l2) {
		L = W
		v = V
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gG != 0 {
		goto aX
	}
	a7 = l2
	goto h
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	goto E
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto F
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	goto G
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bZ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	goto I
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bY + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	goto J
aX:
	bn = l2 + 1
	if bn == 4 {
		L = W
		v = V
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+96+bn<<2)))
	if gH == 0 {
		a7 = bn
		goto h
	}
	bo = l2 + 2
	if bo == 4 {
		L = W
		v = V
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+96+bo<<2)))
	if gI == 0 {
		a7 = bo
		goto h
	}
	bp = l2 + 3
	if bp == 4 {
		L = W
		v = V
		goto c
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b+96+bp<<2)))
	if gJ == 0 {
		a7 = bp
		goto h
	}
	L = W
	v = V
	goto c
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ce + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cf {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cf + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cg + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bs != 0 {
		bx = bs
		goto a8
	}
	gK = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ch {
		goto a9
	}
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(gL))) = ch + 1
a9:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	bx = ci
a8:
	if br != 0 {
		L = br
		v = bx
		goto c
	}
	gM = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cj {
		goto ba
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cj + 1
ba:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	L = ck
	v = bx
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	br = cb
	bs = aI
	goto K
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cb = aH
	goto L
aN:
	cl = aj + 7330
	goto aO
aP:
	cm = 4
	goto aQ
aR:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cn + 1
bd:
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cq = b + 68
	cr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[85])))
	by = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[86])))
	if by != gV {
		goto be
	}
	cs = 24
bf:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ+cs)))
	if ct == 0 {
		goto M
	}
	gY = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, cq, -2147483646, 0)
	a = m.M
	j = gY
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		goto N
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cv
	if cv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	cw = 490
	if j == 0 {
		i = cw
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cx + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aK = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto v
	}
	bz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		cA = bz
		goto bi
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto v
	}
	cA = cz
bi:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aK == 0 {
		i = cw
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cC {
		goto O
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cD
	if cD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	g2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[88])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cF == 0 {
		goto bj
	}
	g4 = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	O = g4
bk:
	if O != 0 {
		goto bl
	}
	i = 491
	goto b
M:
	gZ = m.Env.PyObject_VectorcallDict(m, aJ, cq, int32(-2147483646), int32(0))
	a = m.M
	j = gZ
	goto bg
be:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(by)+85)))
	if gW&8 == 0 {
		goto M
	}
	gX = *(*int32)(unsafe.Add(a, uint32(by)+28))
	cs = gX
	goto bf
bj:
	g5 = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	O = g5
	goto bk
bl:
	cG = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[89])))
	g8 = m.Env.PyObject_SetItem(m, O, g7, q)
	a = m.M
	if cG <= g8 {
		goto bm
	}
	bT = O
	bU = cG
	bV = 491
P:
	aR = 0
	af = bT
	aq = bU
	ar = aR
	as = bV
	at = aR
	au = aR
	av = aR
w:
	fR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fR {
		goto Q
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fS
	if fS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	if ar == 0 {
		aw = aq
		ax = as
		ay = at
		az = au
		aA = av
		goto x
	}
	E = aq
	F = ar
	G = as
	H = at
	I = au
	J = av
d:
	fT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fT {
		aw = E
		ax = G
		ay = H
		az = I
		aA = J
		goto x
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fU
	if fU != 0 {
		aw = E
		ax = G
		ay = H
		az = I
		aA = J
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aw = E
	ax = G
	ay = H
	az = I
	aA = J
x:
	if ay == 0 {
		aB = aw
		aC = ax
		aD = az
		aE = aA
		goto y
	}
	aS = aw
	aT = ax
	aU = ay
	aV = az
	aW = aA
bn:
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		aB = aS
		aC = aT
		aD = aV
		aE = aW
		goto y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		aB = aS
		aC = aT
		aD = aV
		aE = aW
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aB = aS
	aC = aT
	aD = aV
	aE = aW
y:
	if aE == 0 {
		R = aB
		S = aC
		T = aD
		goto z
	}
	aX = aB
	aY = aC
	aZ = aD
	a0 = aE
bo:
	fX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fX {
		R = aX
		S = aY
		T = aZ
		goto z
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fY
	if fY != 0 {
		R = aX
		S = aY
		T = aZ
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	R = aX
	S = aY
	T = aZ
z:
	if R == 0 {
		ag = S
		U = T
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fZ {
		ag = S
		U = T
		goto e
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f0
	if f0 != 0 {
		ag = S
		U = T
		goto e
	}
	f1 = R
	f2 = S
	f3 = T
bp:
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	ag = f2
	U = f3
e:
	f4 = m.G1
	Fn12702(m, f4+100703, ag, f4+903)
	a = m.M
	bW = 0
	if U == bW {
		K = bW
		goto i
	}
	ah = bW
	ai = U
A:
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f5 {
		K = ah
		goto i
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f6
	if f6 != 0 {
		K = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	K = ah
	goto i
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto R
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	g9 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[90])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if cK == 0 {
		goto bq
	}
	hb = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, c, cJ, cp)
	a = m.M
	cL = hb
br:
	if 0 <= cL {
		goto bs
	}
	i = 492
	goto b
bq:
	hc = m.Env.PyObject_SetAttr(m, c, cJ, cp)
	a = m.M
	cL = hc
	goto br
bs:
	hd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[91])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if cN == 0 {
		goto bt
	}
	hf = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c, cM, q)
	a = m.M
	cO = hf
bu:
	if 0 <= cO {
		goto bv
	}
	i = 493
	goto b
bt:
	hg = m.Env.PyObject_SetAttr(m, c, cM, q)
	a = m.M
	cO = hg
	goto bu
bv:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cP + 1
bw:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	P = m.Env.PyObject_VectorcallMethod(m, hi, b+64, int32(-2147483647), cQ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto S
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if P == 0 {
		i = 494
		goto b
	}
	hj = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[93])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(hk)+76))
	if cU == 0 {
		goto bx
	}
	hl = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, P)
	a = m.M
	cV = hl
by:
	cW = 0
	if cW <= cV {
		goto bz
	}
	bT = P
	bU = cW
	bV = 494
	goto P
bx:
	hm = m.Env.PyObject_SetAttr(m, c, cT, P)
	a = m.M
	cV = hm
	goto by
bz:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	hn = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[94])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if c0 == 0 {
		goto bA
	}
	hp = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, cZ, co)
	a = m.M
	c1 = hp
bB:
	if 0 <= c1 {
		goto bC
	}
	i = 495
	goto b
bA:
	hq = m.Env.PyObject_SetAttr(m, c, cZ, co)
	a = m.M
	c1 = hq
	goto bB
bC:
	hr = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[95])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hs)+76))
	if c3 == 0 {
		goto bD
	}
	ht = m.G30
	hu = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, ht)
	a = m.M
	c4 = hu
bE:
	if 0 <= c4 {
		goto bF
	}
	i = 496
	goto b
bD:
	hv = m.G30
	hw = m.Env.PyObject_SetAttr(m, c, c2, hv)
	a = m.M
	c4 = hw
	goto bE
bF:
	hx = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[96])))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hy)+76))
	if c6 == 0 {
		goto bG
	}
	hz = m.G30
	hA = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, hz)
	a = m.M
	c7 = hA
bH:
	if 0 <= c7 {
		goto bI
	}
	i = 497
	goto b
bG:
	hB = m.G30
	hC = m.Env.PyObject_SetAttr(m, c, c5, hB)
	a = m.M
	c7 = hC
	goto bH
bI:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[97])))
	w = Fn12689(m, hE)
	a = m.M
	if w == 0 {
		i = 499
		goto b
	}
	hF = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[98])))
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if c9 == 0 {
		goto bJ
	}
	hH = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, w, c8)
	a = m.M
	k = hH
bK:
	if k != 0 {
		goto bL
	}
	aL = 0
	E = aL
	F = w
	G = 499
	H = aL
	I = aL
	J = aL
	goto d
bJ:
	hI = m.Env.PyObject_GetAttr(m, w, c8)
	a = m.M
	k = hI
	goto bK
bL:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto U
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	hJ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[93])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dd == 0 {
		goto bM
	}
	hL = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	X = hL
bN:
	if X != 0 {
		goto bO
	}
	ac = k
	ad = 499
	ae = 0
B:
	fP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fP {
		ag = ad
		U = ae
		goto e
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fQ
	if fQ != 0 {
		ag = ad
		U = ae
		goto e
	}
	f1 = ac
	f2 = ad
	f3 = ae
	goto bp
bM:
	hM = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	X = hM
	goto bN
bO:
	hN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hO = m.G43
	if hN == hO {
		goto bP
	}
	di = b + 68
	ak = k
	bC = 0
	dj = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	x = Fn12691(m, ak, di, dj, 0)
	a = m.M
	Fn12674(m, bC)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dk {
		goto V
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dl
	if dl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto W
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	if x != 0 {
		goto bR
	}
	i = 499
	goto b
bP:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < de {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = de + 1
bS:
	df = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < df {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = df + 1
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto X
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	di = b + 64
	ak = bA
	bC = bB
	dj = 2
	goto bQ
bR:
	hP = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[99])))
	hQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dp == 0 {
		goto bU
	}
	hR = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, x, do)
	a = m.M
	e = hR
bV:
	if e != 0 {
		goto bW
	}
	bT = x
	bU = 0
	bV = 499
	goto P
bU:
	hS = m.Env.PyObject_GetAttr(m, x, do)
	a = m.M
	e = hS
	goto bV
bW:
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[100])))
	y = Fn12689(m, hU)
	a = m.M
	if y != 0 {
		goto bX
	}
	d = 500
a:
	fE = m.G1
	Fn12702(m, fE+100703, d, fE+903)
	a = m.M
	ah = 0
	ai = e
	goto A
Z:
	bS = 0
	E = bS
	F = fN
	G = fO
	H = bS
	I = e
	J = bS
	goto d
aa:
	af = fI
	aq = fJ
	ar = 0
	as = fK
	at = fL
	au = e
	av = fM
	goto w
ab:
	fH = 0
	aS = fH
	aT = fF
	aU = fG
	aV = e
	aW = fH
	goto bn
bX:
	hV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[101])))
	hW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dt == 0 {
		goto bY
	}
	hX = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, y, ds)
	a = m.M
	r = hX
bZ:
	if r != 0 {
		goto b0
	}
	fN = y
	fO = 500
	goto Z
bY:
	hY = m.Env.PyObject_GetAttr(m, y, ds)
	a = m.M
	r = hY
	goto bZ
b0:
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	hZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = m.G43
	if hZ == h0 {
		goto b1
	}
	al = r
	dA = b + 68
	bF = 0
	dB = -2147483647
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	l = Fn12691(m, al, dA, dB, 0)
	a = m.M
	Fn12674(m, bF)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	if l != 0 {
		goto b3
	}
	d = 500
	goto a
b1:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dw {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dw + 1
b4:
	dx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dx {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dx + 1
b5:
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ae
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	al = bD
	dA = b + 64
	bF = bE
	dB = 2
	goto b2
b3:
	h1 = m.G31
	if l == h1 {
		goto af
	}
	h2 = m.G30
	if l == h2 {
		goto af
	}
	h3 = m.G5
	if l != h3 {
		goto b6
	}
af:
	h4 = m.G31
	dF = base.B2i32(l == h4)
b7:
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if dF != 0 {
		goto C
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[100])))
	z = Fn12689(m, h6)
	a = m.M
	if z != 0 {
		goto b8
	}
	d = 501
	goto a
b6:
	dE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dE {
		dF = dE
		goto b7
	}
	ac = l
	ad = 500
	ae = e
	goto B
b9:
	iS = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[102])))
	iT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eq == 0 {
		goto ca
	}
	iU = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, B, ep)
	a = m.M
	p = iU
cb:
	if p != 0 {
		goto cc
	}
	fN = B
	fO = 508
	goto Z
cd:
	iw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[91])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ix)+76))
	if ef == 0 {
		goto ce
	}
	iy = m.G5
	iz = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, iy)
	a = m.M
	eg = iz
cf:
	if 0 <= eg {
		goto cg
	}
	d = 503
	goto a
C:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[97])))
	B = Fn12689(m, iv)
	a = m.M
	if B != 0 {
		goto b9
	}
	d = 508
	goto a
b8:
	h7 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[103])))
	h8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if dJ == 0 {
		goto ch
	}
	h9 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, z, dI)
	a = m.M
	s = h9
ci:
	if s != 0 {
		goto cj
	}
	bG = 0
	fI = z
	fJ = bG
	fK = 501
	fL = bG
	fM = bG
	goto aa
ch:
	ia = m.Env.PyObject_GetAttr(m, z, dI)
	a = m.M
	s = ia
	goto ci
cj:
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto ah
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	ib = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ic = m.G43
	if ib == ic {
		goto ck
	}
	bJ = 0
	dQ = b + 68
	am = s
	dR = -2147483647
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	n = Fn12691(m, am, dQ, dR, 0)
	a = m.M
	Fn12674(m, bJ)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dS {
		goto ai
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dT
	if dT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	if n != 0 {
		goto cm
	}
	d = 501
	goto a
ck:
	bH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dM {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dM + 1
cn:
	dN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dN {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dN + 1
co:
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto aj
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bJ = bI
	dQ = b + 64
	am = bH
	dR = 2
	goto cl
cm:
	id = m.G31
	if n == id {
		goto ak
	}
	ie = m.G30
	if n == ie {
		goto ak
	}
	ig = m.G5
	if n != ig {
		goto cp
	}
ak:
	ih = m.G31
	dV = base.B2i32(n == ih)
cq:
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dW {
		goto al
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	if dX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	if dV != 0 {
		goto C
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[100])))
	A = Fn12689(m, ij)
	a = m.M
	if A != 0 {
		goto cr
	}
	d = 502
	goto a
cp:
	dU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dU {
		dV = dU
		goto cq
	}
	ac = n
	ad = 501
	ae = e
	goto B
cr:
	ik = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[104])))
	il = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dZ == 0 {
		goto cs
	}
	im = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, A, dY)
	a = m.M
	t = im
ct:
	if t != 0 {
		goto cu
	}
	fF = 502
	fG = A
	goto ab
cs:
	in = m.Env.PyObject_GetAttr(m, A, dY)
	a = m.M
	t = in
	goto ct
cu:
	d0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d0 {
		goto am
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	if d1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	io = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ip = m.G43
	if io == ip {
		goto cv
	}
	an = t
	d6 = b + 68
	bM = 0
	d7 = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	o = Fn12691(m, an, d6, d7, 0)
	a = m.M
	Fn12674(m, bM)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	if o != 0 {
		goto cx
	}
	d = 502
	goto a
cv:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < d2 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = d2 + 1
cy:
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3 + 1
cz:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	an = bK
	d6 = b + 64
	bM = bL
	d7 = 2
	goto cw
cx:
	iq = m.G31
	if o == iq {
		goto ap
	}
	ir = m.G30
	if o == ir {
		goto ap
	}
	is = m.G5
	if o != is {
		goto cA
	}
ap:
	it = m.G31
	eb = base.B2i32(o == it)
cB:
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	if eb == 0 {
		goto cd
	}
	goto C
cA:
	ea = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= ea {
		eb = ea
		goto cB
	}
	ac = o
	ad = 502
	ae = e
	goto B
ce:
	iA = m.G5
	iB = m.Env.PyObject_SetAttr(m, c, ee, iA)
	a = m.M
	eg = iB
	goto cf
cg:
	iC = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[93])))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(iD)+76))
	if ei == 0 {
		goto cC
	}
	iE = m.G5
	iF = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, c, eh, iE)
	a = m.M
	ej = iF
cD:
	if 0 <= ej {
		goto cE
	}
	d = 504
	goto a
cC:
	iG = m.G5
	iH = m.Env.PyObject_SetAttr(m, c, eh, iG)
	a = m.M
	ej = iH
	goto cD
cE:
	iI = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[94])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if el == 0 {
		goto cF
	}
	iK = m.G5
	iL = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, c, ek, iK)
	a = m.M
	em = iL
cG:
	if 0 <= em {
		goto cH
	}
	d = 505
	goto a
cF:
	iM = m.G5
	iN = m.Env.PyObject_SetAttr(m, c, ek, iM)
	a = m.M
	em = iN
	goto cG
cH:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iP
	aM = 506
	iQ = m.G25
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ao = Fn12691(m, iR, b+68, -2147483647, bN)
	a = m.M
	if ao == bN {
		d = aM
		goto a
	}
	bO = 0
	Fn12692(m, ao, bO, bO, bO)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < en {
		d = aM
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo
	if eo != 0 {
		d = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = aM
	goto a
ca:
	iV = m.Env.PyObject_GetAttr(m, B, ep)
	a = m.M
	p = iV
	goto cb
cc:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	iW = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[93])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if eu == 0 {
		goto cI
	}
	iY = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	Y = iY
cJ:
	if Y != 0 {
		goto cK
	}
	fF = 508
	fG = p
	goto ab
cI:
	iZ = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	Y = iZ
	goto cJ
cK:
	i0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i1 = m.G43
	if i0 == i1 {
		goto cL
	}
	ez = b + 68
	bR = 0
	ap = p
	eA = -2147483646
cM:
	i2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = Fn12691(m, ap, ez, eA, 0)
	a = m.M
	Fn12674(m, bR)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
at:
	if aN != 0 {
		goto cN
	}
	d = 508
	goto a
cL:
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ev {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ev + 1
cO:
	ew = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ew {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ew + 1
cP:
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		goto au
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ey
	if ey != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	ez = b + 64
	bR = bQ
	ap = bP
	eA = 3
	goto cM
cN:
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
av:
	i3 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[90])))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eI == 0 {
		goto cQ
	}
	i5 = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	g = i5
cR:
	if g != 0 {
		goto cS
	}
	d = 510
	goto a
cQ:
	i6 = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	g = i6
	goto cR
cS:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ + 1
cT:
	i7 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[94])))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eL == 0 {
		goto cU
	}
	i9 = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, c, eK)
	a = m.M
	u = i9
cV:
	if u != 0 {
		goto cW
	}
	eM = 0
	E = eM
	F = g
	G = 510
	H = g
	I = e
	J = eM
	goto d
cU:
	ja = m.Env.PyObject_GetAttr(m, c, eK)
	a = m.M
	u = ja
	goto cV
cW:
	jb = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[106])))
	jc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eO == 0 {
		goto cX
	}
	jd = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, u, eN)
	a = m.M
	Z = jd
cY:
	if Z != 0 {
		goto cZ
	}
	eP = 0
	af = u
	aq = eP
	ar = g
	as = 510
	at = g
	au = e
	av = eP
	goto w
cX:
	je = m.Env.PyObject_GetAttr(m, u, eN)
	a = m.M
	Z = je
	goto cY
cZ:
	eQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eQ {
		goto aw
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eR
	if eR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aO = m.Env.PyObject_VectorcallMethod(m, jg, b+64, int32(-2147483645), int32(0))
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eS {
		goto ax
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eT
	if eT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eW {
		goto az
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eX
	if eX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	if aO == 0 {
		d = 510
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	jh = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[90])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e1 == 0 {
		goto c0
	}
	jj = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	f = jj
c1:
	if f != 0 {
		goto c2
	}
	d = 512
	goto a
c0:
	jk = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	f = jk
	goto c1
c2:
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e2 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e2 + 1
c3:
	jl = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[108])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if e4 == 0 {
		goto c4
	}
	jn = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	C = jn
c5:
	e5 = 0
	if C != 0 {
		goto c6
	}
	E = e5
	F = f
	G = 512
	H = 0
	I = e
	J = f
	goto d
c4:
	jo = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	C = jo
	goto c5
c6:
	jp = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[93])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if e7 == 0 {
		goto c7
	}
	jr = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	Q = jr
c8:
	if Q != 0 {
		goto c9
	}
	E = e5
	F = f
	G = 513
	H = C
	I = e
	J = f
	goto d
c7:
	js = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	Q = js
	goto c8
c9:
	jt = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[109])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if e9 == 0 {
		goto da
	}
	jv = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	aa = jv
db:
	if aa != 0 {
		goto dc
	}
	af = Q
	aq = 0
	ar = f
	as = 513
	at = C
	au = e
	av = f
	goto w
da:
	jw = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	aa = jw
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aP = m.Env.PyObject_VectorcallMethod(m, jy, b+64, int32(-2147483644), int32(0))
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		goto aB
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto aD
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aE:
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	if aP == 0 {
		d = 512
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aG:
	jz = m.G5
	if v == jz {
		goto j
	}
	jA = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[90])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fn == 0 {
		goto dd
	}
	jC = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	h = jC
de:
	if h != 0 {
		goto df
	}
	d = 516
	goto a
j:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		ah = fB
		ai = e
		goto A
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	ah = fD
	ai = e
	goto A
dd:
	jD = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	h = jD
	goto de
df:
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fo + 1
dg:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[110])))
	D = Fn12689(m, jF)
	a = m.M
	if D == 0 {
		aX = h
		aY = 516
		aZ = e
		a0 = h
		goto bo
	}
	jG = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[111])))
	jH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if fq == 0 {
		goto dh
	}
	jI = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, D, fp)
	a = m.M
	ab = jI
di:
	if ab != 0 {
		goto dj
	}
	fI = D
	fJ = h
	fK = 516
	fL = 0
	fM = h
	goto aa
dh:
	jJ = m.Env.PyObject_GetAttr(m, D, fp)
	a = m.M
	ab = jJ
	goto di
dj:
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aH:
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aQ = m.Env.PyObject_VectorcallMethod(m, jM, b+64, int32(-2147483644), int32(0))
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aI:
	fv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fv {
		goto aJ
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fw
	if fw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	fx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fx {
		goto aK
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fy
	if fy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aK:
	if aQ == 0 {
		d = 516
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fz {
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fA
	if fA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto j
}
func Fn13666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gn, b, bV, gp, ba, bb, bW, bc, bX, gq, bY, gr, bZ, gs, b0, gt int32
	var b1, bd, gu, aA, gv, gw, gx, aB, b2, b3, aC, b4, be, bf, b5, gy int32
	var b6, gz, b7, aD, c, aE, b8, gA, b9, gB, ca, gC, I, gD, cb, cc int32
	var cd, gE, gF, gG, aF, ce, cf, cg, gH, h, ch, gI, ci, cj, y, gJ int32
	var ck, cl, bg, aG, gK, cm, cn, z, co, cp, cq, aH, gL, A, cr, gM int32
	var aI, bh, cs, ct, cu, cv, ab, J, cw, cx, cy, ac, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, bi, ad, gN, bj, s, gO, cI, aJ, cJ, bk, cK int32
	var gP, cL, f, K, gQ, cM, gR, cN, gS, gT, e, cO, gU, bl, gV, ae int32
	var cP, cQ, gW, gX, gY, bm, gZ, g0, cR, cS, g1, g2, g3, af, bn, cT int32
	var cU, cV, cW, g4, bo, g5, ag, cX, cY, g6, g7, g8, bp, ah, cZ, c0 int32
	var c1, c2, c3, g9, c4, ha, c5, hb, c6, c7, c8, c9, hc, bq, hd, ai int32
	var da, db, he, hf, hg, br, hh, p, dc, hi, bs, hj, aj, dd, de, hk int32
	var hl, hm, bt, ak, df, dg, dh, di, dj, dk, dl, dm, hn, ho, bu, dn int32
	var do, dp, hp, dq, hq, dr, hr, hs, i, ds, dt, ht, hu, al, du, bv int32
	var dv, dw, dx, dy, dz, dA, hv, dB, hw, dC, hx, hy, j, bw, dD, hz int32
	var bx, hA, am, dE, dF, hB, hC, hD, by, an, dG, dH, dI, dJ, hE, bz int32
	var hF, ao, dK, dL, hG, hH, hI, bA, dM, dN, ap, dO, dP, dQ, dR, dS int32
	var hJ, dT, hK, dU, hL, dV, dW, hM, bB, hN, aq, dX, dY, hO, hP, hQ int32
	var bC, hR, B, bD, dZ, hS, bE, hT, ar, d0, d1, hU, hV, hW, bF, L int32
	var d2, d3, d4, d5, d6, d7, d8, hX, hY, bG, d9, ea, eb, aK, ec, ed int32
	var ee, aL, ef, eg, eh, ei, ej, ek, C, hZ, el, h0, em, h1, h2, h3 int32
	var t, h4, h5, N, as, en, eo, bH, bI, ep, eq, D, at, aM, aN, er int32
	var O, es, et, eu, ev, ew, h6, h7, ex, h8, h9, ia, ib, P, ey, ez int32
	var eA, eB, ic, eC, id, eD, eE, u, ie, ig, Q, R, eF, eG, bJ, bK int32
	var eH, eI, v, E, aO, aP, eJ, S, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, w, ih, ii, T, U, eT, eU, bL, bM, eV, eW, x, F, aQ, aR int32
	var eX, V, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, bN, bO, bP, k int32
	var l, e8, e9, d, aS, fa, fb, g, aT, fc, fd, au, fe, q, W, X int32
	var Y, Z, ij, ff, ik, il, im, fg, in, io, ip, iq, n, fh, fi, fj int32
	var fk, ir, is, it, iu, iv, bQ, fl, fm, iw, aU, G, fn, aV, ix, aW int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, aX, iy, aY int32
	var fB, fC, fD, fE, fF, fG, iz, fH, iA, fI, fJ, fK, fL, fM, fN, o int32
	var av, aZ, fO, fP, a0, fQ, fR, a1, fS, fT, fU, r, bR, iB, fV, fW int32
	var bS, fX, aw, fY, bT, fZ, ax, ay, f0, iC, f1, iD, f2, f3, f4, a2 int32
	var f5, f6, f7, f8, f9, ga, aa, a3, a4, iE, iF, a5, gb, gc, gd, ge int32
	var gf, gg, gh, a6, iG, iH, a7, bU, iI, gi, iJ, H, a8, gj, gk, a9 int32
	var gl, gm, az int32
	var iK int64
	_, _, _, _ = gx, gD, gG, iF
	gn = m.G0
	b = gn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bV = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gp
	iK = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iK
	if l3 == 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto j
	}
	if ba == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 11850
	gD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a3
	}
	cb = I + 6360
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	if l2 < 1 {
		goto a5
	}
	cc = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	if l2 < 1 {
		goto a7
	}
	cd = I + 30796
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, I+124823, b)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	cg = m.G1
	Fn13461(m, cg+11818, 424, cg+2597)
	a = m.M
	az = 0
f:
	m.G0 = b + 112
	return az
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	ch = 0
	if h == ch {
		o = ch
		goto d
	}
	gI = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[114])))
	y = m.Env.X_PyType_Lookup(m, ci, cj)
	a = m.M
	if y == 0 {
		goto a9
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gJ)+136))
	if ck != 0 {
		goto ba
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cl + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	aG = y
bc:
	gK = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[115])))
	z = m.Env.X_PyType_Lookup(m, cm, cn)
	a = m.M
	if z == 0 {
		goto bd
	}
	co = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+136))
	if cp != 0 {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cq + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = z
	cr = co
bg:
	gM = m.G43
	if cr == gM {
		goto bh
	}
	ab = A
	J = 0
	cw = b + 76
	cx = -2147483648
bi:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	ac = Fn13451(m, ab, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if J == cy {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	if ac == cD {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	bi = b + 76
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bj = gN
bj:
	s = *(*int32)(unsafe.Add(a, uint32(bj)))
	if s == 0 {
		goto bk
	}
	gO = m.G5
	if s != gO {
		goto bl
	}
bk:
	cI = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cI != 0 {
		bj = cI
		goto bj
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	cL = aJ
	f = aJ
	K = aJ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	gQ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[116])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if cN == 0 {
		goto bn
	}
	gS = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, c, cM)
	a = m.M
	e = gS
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e != 0 {
		goto bp
	}
	d = 444
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		g = d
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fa {
		g = d
		goto b
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fb
	if fb != 0 {
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	g = d
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aT == 0 {
		au = g
		goto g
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fc {
		au = g
		goto g
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fd
	if fd != 0 {
		au = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	au = g
g:
	fe = m.G1
	Fn13461(m, fe+11818, au, fe+2597)
	a = m.M
	Fn13593(m, ad, b+108, b+100, b+96)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if Y == 0 {
		G = q
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ij = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ij)+64))
	if ff != 0 {
		goto bq
	}
	ik = m.Env.PyObject_Call(m, Z, Y, int32(0))
	a = m.M
	n = ik
aa:
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fj {
		goto ac
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fk
	if fk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ac:
	if n == 0 {
		G = q
		goto n
	}
	ir = m.G31
	if n == ir {
		goto ad
	}
	is = m.G30
	if n == is {
		goto ad
	}
	it = m.G5
	if n != it {
		goto br
	}
ad:
	iu = m.G31
	bQ = base.B2i32(n == iu)
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fl {
		goto ae
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fm
	if fm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	if bQ < 0 {
		G = q
		goto n
	}
	if bQ != 0 {
		goto bt
	}
	iw = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13485(m, iw, q, W, X)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	G = aU
n:
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(fn)))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(fn))) = ix
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fo {
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fp
	if fp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fq {
		goto p
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fr
	if fr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if aW == 0 {
		o = G
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		o = G
		goto d
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ft
	if ft != 0 {
		o = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	o = G
d:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	if o == aZ {
		goto q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fO {
		goto q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fP
	if fP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fQ {
		goto r
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fR
	if fR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto s
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fS {
		goto s
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fT
	if fT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	fU = *(*int32)(unsafe.Add(a, uint32(av)+92))
	r = *(*int32)(unsafe.Add(a, uint32(fU)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(fU))) = bR
	if r == bR {
		goto bu
	}
	iB = m.G5
	if r != iB {
		goto bv
	}
bu:
	if r == 0 {
		goto t
	}
	fV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fV {
		goto t
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fW
	if fW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	fZ = 0
	ax = fZ
	ay = fZ
	f0 = bR
bw:
	Fn13593(m, av, b+104, b+88, b+92)
	a = m.M
	iC = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < f1 {
		goto bx
	}
	iD = m.G5
	*(*int32)(unsafe.Add(a, uint32(iD))) = f1 + 1
bx:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f0
	if a2 == 0 {
		goto u
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f5 {
		goto u
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f6
	if f6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f7 {
		goto v
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f8
	if f8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if ax == 0 {
		goto w
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f9 {
		goto w
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ga
	if ga != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 == 0 {
		goto ag
	}
	iE = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if iE == aa {
		goto ag
	}
	iF = m.Env.PyException_SetTraceback(m, a4, aa)
	a = m.M
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = a4
	if a5 == 0 {
		goto x
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto x
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc
	if gc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gd {
		goto y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ge
	if ge != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	if aa == 0 {
		goto z
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gf {
		goto z
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gg
	if gg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	gh = m.G1
	Fn13461(m, gh+11818, 443, gh+2597)
	a = m.M
	a6 = 0
A:
	iG = m.G5
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	a7 = a6
	bU = iH
by:
	if 1073741823 < bU {
		H = a7
		goto B
	}
	iI = m.G5
	gi = bU + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = gi
	if gi != 0 {
		H = a7
		goto B
	}
	iJ = m.G5
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	H = a7
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 == 0 {
		goto C
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gj {
		goto C
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gk
	if gk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a9 == 0 {
		az = H
		goto f
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gl {
		az = H
		goto f
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gm
	if gm != 0 {
		az = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	az = H
	goto f
bz:
	gH = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	h = gH
	goto W
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
bA:
	gA = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[117])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if ca == 0 {
		goto bz
	}
	gC = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	h = gC
	goto W
T:
	switch l2 + -1 {
	case 0:
		be = 0
		goto ah
	case 1:
		goto bB
	default:
		goto a2
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto e
U:
	gq = m.G1
	bY = 0
	gr = Fn13583(m, l3, l1+l2<<2, b+72, b+64, l2, ba, gq+11850, bY)
	a = m.M
	if gr < bY {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bZ != 0 {
		bd = bZ
		goto bC
	}
	gs = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < b0 {
		goto bD
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = b0 + 1
bD:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	bd = b1
bC:
	if l2 != 0 {
		aD = bd
		goto h
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if gu != 0 {
		aD = bd
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 11850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 125401
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, aA+124823, b+32)
	a = m.M
	goto j
V:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bX {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bX + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	goto U
a1:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	goto V
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b5 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b5 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	if be != 0 {
		aD = be
		goto h
	}
	gy = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < b6 {
		goto bH
	}
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz))) = b6 + 1
bH:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
	aD = b7
	goto h
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b4 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b4 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	be = aC
	goto ah
a3:
	cb = I + 7330
	goto a4
a5:
	cc = 1
	goto a6
a7:
	cd = I + 125401
	goto a8
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		d = l
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = l
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	k = bN
	l = bP
	goto c
ai:
	bn = 444
	cT = Fn13609(m, e, af)
	a = m.M
	if cT < 0 {
		k = e
		l = bn
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	if cT != 0 {
		goto bJ
	}
	cW = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[118])))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[119])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bo, g5)
	a = m.M
	if ag == 0 {
		goto bK
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	ah = ag
bM:
	cZ = Fn13609(m, e, ah)
	a = m.M
	if cZ < 0 {
		k = e
		l = bn
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cZ != 0 {
		goto am
	}
	g9 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[116])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if c5 == 0 {
		goto bN
	}
	hb = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	p = hb
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto bP
	}
	d = 446
	goto a
an:
	o = h
	goto d
a9:
	g2 = m.G4
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	m.Env.PyErr_SetObject(m, g3, cj)
	a = m.M
	goto an
ba:
	bg = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, y, h, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	if bg == 0 {
		goto an
	}
	aG = bg
	goto bc
m:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ao:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = g1
	goto d
bd:
	gZ = m.G4
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetObject(m, g0, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto m
be:
	aH = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, z, h, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if aH == 0 {
		goto m
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	A = aH
	cr = gL
	goto bg
bh:
	aI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cs {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
bQ:
	ct = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ct {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ct + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cu {
		goto ap
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cv
	if cv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	ab = aI
	J = bh
	cw = b + 72
	cx = 1
	goto bi
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ + 1
bS:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cK + 1
bT:
	gP = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	cL = s
	f = bk
	K = gP
	goto bm
bn:
	gT = m.Env.PyObject_GetAttr(m, c, cM)
	a = m.M
	e = gT
	goto bo
bp:
	cO = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[118])))
	bl = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[120])))
	gV = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bl, gV)
	a = m.M
	if ae == 0 {
		goto bU
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = ae
	goto ai
bU:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto aq
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cQ, gX)
	a = m.M
	if gY != 0 {
		goto bW
	}
	bN = e
	bO = b + 100
	bP = 444
	goto D
aq:
	bm = Fn13464(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	if bm != 0 {
		af = bm
		goto ai
	}
	k = e
	l = 444
	goto c
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ii = m.G43
	if ih == ii {
		goto bX
	}
	x = 0
	F = w
	aQ = -2147483648
	aR = bi
E:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	V = Fn13451(m, F, aR, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	if x == eX {
		goto F
	}
	eY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eY {
		goto F
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eZ
	if eZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e0 {
		goto as
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e1
	if e1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e2
	if V == e2 {
		goto bY
	}
	e3 = 0
	Fn13495(m, V, e3, e3)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto at
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d = 445
	goto a
bN:
	hh = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	p = hh
	goto bO
am:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	c9 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[118])))
	bq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[121])))
	hd = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bq, hd)
	a = m.M
	if ai == c8 {
		goto bZ
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	w = ai
	goto ar
bJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto au
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto am
bK:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto av
	}
	g6 = m.G11
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, cY, g7)
	a = m.M
	if g8 != 0 {
		goto b1
	}
	bN = e
	bO = b + 100
	bP = 444
	goto D
av:
	bp = Fn13464(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if bp == 0 {
		k = e
		l = bn
		goto c
	}
	ah = bp
	goto bM
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bZ:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto aw
	}
	he = m.G11
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, db, hf)
	a = m.M
	if hg != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	d = 445
	goto a
aw:
	br = Fn13464(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	if br != 0 {
		w = br
		goto ar
	}
	d = 445
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bP:
	dc = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[118])))
	bs = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[122])))
	hj = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bs, hj)
	a = m.M
	if aj == 0 {
		goto b3
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = aj
b5:
	df = Fn13609(m, p, ak)
	a = m.M
	if 0 <= df {
		goto b6
	}
	k = p
	l = 446
	goto c
b3:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto ax
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, de, hl)
	a = m.M
	if hm != 0 {
		goto b7
	}
	bN = p
	bO = b + 96
	bP = 446
	goto D
ax:
	bt = Fn13464(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	if bt != 0 {
		ak = bt
		goto b5
	}
	k = p
	l = 446
	goto c
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
b6:
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto ay
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < di {
		goto az
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dj
	if dj != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dk
	if df == dk {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dl + 1
b9:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bu = m.Env.PyObject_VectorcallMethod(m, ho, b+72, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto aA
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dp
	if bu == dp {
		goto ca
	}
	aK = bu
	ec = b + 96
cb:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cL
	if aL == ed {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto G
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if K == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto i
	}
	hZ = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[124])))
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	em = *(*int32)(unsafe.Add(a, uint32(h0)+64))
	if em != 0 {
		goto cc
	}
	h1 = m.Env.PyObject_Call(m, C, el, int32(0))
	a = m.M
	P = h1
aB:
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ey {
		goto aC
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ez
	if ez != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	if P != 0 {
		goto cd
	}
	o = 0
	goto d
aD:
	ie = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ig = m.G43
	if ie == ig {
		goto ce
	}
	v = 0
	E = u
	aO = -2147483648
	aP = bi
J:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	S = Fn13451(m, E, aP, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if v == eJ {
		goto K
	}
	eK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eK {
		goto K
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eL
	if eL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	eP = 452
	if S == eO {
		d = eP
		goto a
	}
	eQ = 0
	Fn13495(m, S, eQ, eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto aF
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eS
	if eS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	d = eP
	goto a
i:
	ic = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < eC {
		goto cf
	}
	id = m.G5
	*(*int32)(unsafe.Add(a, uint32(id))) = eC + 1
cf:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		a6 = aK
		goto A
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	if eE != 0 {
		a6 = aK
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a6 = aK
	goto A
cc:
	h6 = m.G1
	h7 = m.Env.Py_EnterRecursiveCall(m, h6+19531)
	a = m.M
	if h7 != 0 {
		goto aG
	}
	ex = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, C, el, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ex != 0 {
		P = ex
		goto aB
	}
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 != 0 {
		goto aG
	}
	h9 = m.G1
	ia = m.G12
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	m.Env.PyErr_SetString(m, ib, h9+56327)
	a = m.M
aG:
	P = 0
	goto aB
cg:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[125])))
	t = Fn13450(m, h3)
	a = m.M
	if t != 0 {
		goto ch
	}
	au = 456
	goto g
ci:
	d = 454
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	bD = 453
	if B == 0 {
		d = bD
		goto a
	}
	dZ = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[118])))
	bE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[122])))
	hT = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bE, hT)
	a = m.M
	if ar == 0 {
		goto cj
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d0 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	L = ar
cl:
	d2 = Fn13609(m, B, L)
	a = m.M
	if 0 <= d2 {
		goto cm
	}
	k = L
	l = 453
	goto c
cn:
	hR = m.Env.PyObject_GetAttr(m, c, dT)
	a = m.M
	B = hR
	goto aH
aI:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dV
	dW = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[118])))
	bB = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[121])))
	hN = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bB, hN)
	a = m.M
	if aq == dV {
		goto co
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	u = aq
	goto aD
aJ:
	dO = Fn13609(m, j, ap)
	a = m.M
	if dO < 0 {
		d = bw
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		goto aK
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	if dQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dR {
		goto aL
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dS
	if dS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if dO != 0 {
		goto aI
	}
	hJ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[116])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dU == 0 {
		goto cn
	}
	hL = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, dT)
	a = m.M
	B = hL
	goto aH
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = 451
	goto b
aN:
	dG = Fn13609(m, j, an)
	a = m.M
	if dG < 0 {
		d = bw
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto aO
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aO:
	if dG != 0 {
		goto cq
	}
	dJ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[118])))
	bz = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[119])))
	hF = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bz, hF)
	a = m.M
	if ao == 0 {
		goto cr
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dK {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = ao
	goto aJ
ca:
	d = 447
	goto a
b8:
	hp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[117])))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dr == 0 {
		goto ct
	}
	hr = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, dq)
	a = m.M
	i = hr
cu:
	ds = 449
	if i == 0 {
		g = ds
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dt + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	al = m.Env.PyObject_VectorcallMethod(m, hu, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if du < 1073741824 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
L:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	if al == dy {
		g = ds
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto aP
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	hv = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[116])))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if dC == 0 {
		goto cx
	}
	hx = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	j = hx
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bw = 451
	if j == 0 {
		d = bw
		goto a
	}
	dD = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[118])))
	bx = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[120])))
	hA = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bx, hA)
	a = m.M
	if am == 0 {
		goto cz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dE {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dE + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = am
	goto aN
ct:
	hs = m.Env.PyObject_GetAttr(m, c, dq)
	a = m.M
	i = hs
	goto cu
cw:
	bv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = bv
cC:
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dx
	if dx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto L
cB:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto L
	}
	dw = dv
	goto cC
cx:
	hy = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	j = hy
	goto cy
cz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto cD
	}
	hB = m.G11
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, dF, hC)
	a = m.M
	if hD == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	by = Fn13464(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	if by != 0 {
		an = by
		goto aN
	}
	g = 451
	goto b
cq:
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dM {
		goto aQ
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto aI
cr:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cE
	}
	hG = m.G11
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dL, hH)
	a = m.M
	if hI == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	bA = Fn13464(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	if bA != 0 {
		ap = bA
		goto aJ
	}
	g = 451
	goto b
co:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aR
	}
	hO = m.G11
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dY, hP)
	a = m.M
	if hQ != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d = 452
	goto a
aR:
	bC = Fn13464(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	if bC != 0 {
		u = bC
		goto aD
	}
	d = 452
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cj:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aS
	}
	hU = m.G11
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, d1, hV)
	a = m.M
	if hW != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d = bD
	goto a
aS:
	bF = Fn13464(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if bF == 0 {
		d = bD
		goto a
	}
	L = bF
	goto cl
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cm:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto aT
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto aU
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	if d2 == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
cH:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d8
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bG = m.Env.PyObject_VectorcallMethod(m, hY, b+72, int32(-2147483647), d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto aV
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	if ea != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eb
	if bG == eb {
		goto ci
	}
	aK = bG
	ec = b + 108
	goto cb
ch:
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h5 = m.G43
	if h4 == h5 {
		goto cI
	}
	D = t
	at = 0
	aM = -2147483648
	aN = bi
M:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	O = Fn13451(m, D, aN, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	Fn13432(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < es {
		goto aW
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = et
	if et != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if O != 0 {
		goto cJ
	}
	g = 456
	goto b
cI:
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < en {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = en + 1
cK:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eo + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	bH = 1
	bI = b + 72
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ep {
		D = N
		at = as
		aM = bH
		aN = bI
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eq
	if eq != 0 {
		D = N
		at = as
		aM = bH
		aN = bI
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	D = N
	at = as
	aM = bH
	aN = bI
	goto M
cJ:
	eu = 0
	Fn13495(m, O, eu, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ev {
		goto aX
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ew
	if ew != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d = 456
	goto a
cd:
	eA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eA {
		goto i
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eB
	if eB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto i
ce:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eF {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF + 1
cM:
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eG {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eG + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	bJ = 1
	bK = b + 72
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		v = Q
		E = R
		aO = bJ
		aP = bK
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		v = Q
		E = R
		aO = bJ
		aP = bK
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = Q
	E = R
	aO = bJ
	aP = bK
	goto J
bX:
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eT {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eT + 1
cO:
	eU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eU {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eU + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	bL = 1
	bM = b + 72
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		x = T
		F = U
		aQ = bL
		aR = bM
		goto E
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eW
	if eW != 0 {
		x = T
		F = U
		aQ = bL
		aR = bM
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = T
	F = U
	aQ = bL
	aR = bM
	goto E
bY:
	e6 = 445
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e7 == 0 {
		d = e6
		goto a
	}
	k = e7
	l = e6
	goto c
bt:
	if q == 0 {
		goto N
	}
	fu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fu {
		goto N
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fv
	if fv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if W == 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fw {
		goto O
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fx
	if fx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	if X == 0 {
		goto P
	}
	fy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fy {
		goto P
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fz
	if fz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(fA)))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(fA))) = iy
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aX == 0 {
		goto Q
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fB {
		goto Q
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC
	if fC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	if f == 0 {
		goto R
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto R
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aY == 0 {
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fF {
		goto S
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fG
	if fG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
S:
	iz = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < fH {
		goto cQ
	}
	iA = m.G5
	*(*int32)(unsafe.Add(a, uint32(iA))) = fH + 1
cQ:
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fI {
		goto aY
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ
	if fJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		H = fK
		goto B
	}
	fM = m.G5
	fN = fL + 1
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	a7 = fM
	bU = fN
	goto by
bq:
	il = m.G1
	im = m.Env.Py_EnterRecursiveCall(m, il+19531)
	a = m.M
	if im != 0 {
		goto aZ
	}
	fg = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, Z, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fg != 0 {
		n = fg
		goto aa
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto aZ
	}
	io = m.G1
	ip = m.G12
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	m.Env.PyErr_SetString(m, iq, io+56327)
	a = m.M
aZ:
	n = 0
	goto aa
br:
	iv = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bQ = iv
	goto bs
bv:
	bS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fX {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fX + 1
cR:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aw != 0 {
		goto cS
	}
	bT = 0
a0:
	ax = bT
	ay = bS
	f0 = r
	goto bw
cS:
	fY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fY {
		bT = aw
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fY + 1
	bT = aw
	goto a0
}
func Fn14356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, h4, b, c, h5, h6, dq, h7, h8, h9, ia, ai, dr, ib, ic, id int32
	var ds, dt, ie, ig, aH, du, dv, dw, cp, ih, dx, dy, aI, ii, dz, dA int32
	var dB, aj, ij, dC, dD, aJ, dE, dF, dG, bH, ik, aK, dH, il, bI, cq int32
	var dI, dJ, dK, dL, bl, a2, dM, dN, dO, a3, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, cr, im, bJ, dX, dY, cs, in, dZ, d0, ct, cu, bK, d1, i int32
	var cv, d2, d3, d4, io, cw, aL, ip, d5, cx, d6, cy, d7, iq, k, l int32
	var n, d8, d9, ir, cz, is, bm, ea, eb, it, iu, iv, ec, cA, cB, cC int32
	var cD, cE, cF, cG, ed, ee, ak, al, am, an, ao, ap, aq, ar, bn, ef int32
	var bo, iw, eg, ix, iy, iz, iA, iB, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, iC, iD, cH, iE, cI, cJ, es, cK, cL, cM, cN, cO, et int32
	var cP, cQ, cR, cS, eu, ev, iF, iG, ew, iH, cT, cU, cV, ex, ey, ez int32
	var iI, iJ, aM, cW, eA, eB, iK, iL, as, iM, iN, eC, iO, iP, iQ, iR int32
	var N, eD, iS, cX, iT, eE, iU, iV, eF, iW, iX, iY, iZ, eG, bp, eH int32
	var eI, i0, i1, bL, bM, eJ, eK, eL, eM, a4, bq, eN, eO, aN, eP, eQ int32
	var eR, eS, eT, eU, br, i2, eV, eW, aO, i3, eX, eY, eZ, at, i4, e0 int32
	var e1, aP, e2, e3, e4, bN, i5, aQ, e5, i6, bO, cY, e6, e7, e8, e9 int32
	var bs, a5, fa, fb, fc, a6, fd, fe, ff, fg, fh, fi, fj, fk, i7, i8 int32
	var bP, fl, fm, R, a7, bt, a8, a9, ba, bb, fn, fo, i9, cZ, aR, ja int32
	var fp, c0, fq, c1, fr, jb, bu, bv, bw, jc, c2, jd, fs, ft, fu, je int32
	var jf, jg, jh, ji, c3, jj, jk, aS, aT, aU, aV, aW, c4, fv, fw, jl int32
	var jm, bQ, D, E, F, G, H, I, J, K, bc, bx, fx, fy, fz, jn int32
	var bR, fA, fB, c5, c6, c7, c8, c9, da, db, dc, dd, bS, fC, fD, de int32
	var fE, jo, by, jp, bT, fF, fG, jq, fH, fI, fJ, fK, fL, bz, jr, fM int32
	var js, jt, ju, jv, jw, jx, jy, jz, fN, fO, fP, o, p, q, r, s int32
	var t, v, u, z, fQ, jA, jB, fR, jC, jD, jE, bA, bB, fS, fT, fU int32
	var fV, fW, fX, fY, jF, fZ, jG, jH, f0, jI, O, au, av, bC, aw, ax int32
	var ay, bd, az, jJ, jK, jL, jM, jN, df, f1, f2, jO, jP, jQ, jR, dg int32
	var S, T, be, U, V, W, X, f3, bU, f4, f5, f6, f7, bD, f8, f9 int32
	var bV, ga, gb, gc, bW, gd, ge, gf, bX, gg, gh, gi, bY, gj, gk, gl int32
	var gm, gn, gp, gq, bZ, gr, gs, gt, gu, gv, gw, gx, b0, gy, gz, gA int32
	var Y, Z, aa, ab, L, jS, gB, jT, gC, jU, jV, jW, gD, jX, jY, jZ int32
	var j0, aX, gE, gF, dh, gG, gH, gI, gJ, j1, b1, gK, gL, di, b2, dj int32
	var b3, b4, b5, gM, aA, aB, aC, aD, gN, gO, gP, gQ, gR, gS, h, e int32
	var d, f, g, b6, gT, gU, b7, gV, gW, gX, gY, b8, gZ, g0, g1, j2 int32
	var j3, j4, bf, j5, g2, j6, j7, j8, g3, j9, ka, kb, kc, aY, g4, g5 int32
	var g6, g7, g8, g9, ha, kd, hb, ke, hc, kf, kg, P, bE, bg, aE, aF int32
	var kh, ki, kj, kk, kl, dk, hd, he, km, kn, ko, kp, dl, ac, Q, ad int32
	var bh, ae, af, hf, b9, hg, hh, hi, hj, ca, hk, hl, cb, hm, hn, ho int32
	var cc, hp, hq, hr, cd, hs, ht, hu, ce, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, A, aG, B, aZ, C, kq, hI, kr, hJ, ks int32
	var kt, ku, hK, kv, kw, kx, ky, a0, hL, hM, hN, hO, hP, hQ, hR, kz int32
	var cf, hS, hT, cg, dm, ch, dn, hU, bi, a1, hV, hW, kA, w, x, j int32
	var y, ci, hX, hY, cj, hZ, h0, ck, h1, h2, kB, h3, bF, cl, ag, kC int32
	var bj, bk int32
	var do, cm, cn, bG, dp, co int64
	_, _, _ = id, iQ, ji
	ah = 0
	h4 = m.G0
	b = h4 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch h5 {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	case 4:
		goto aZ
	case 5:
		goto a0
	case 6:
		goto a1
	case 7:
		goto a2
	case 8:
		goto a3
	default:
		bj = b
		bk = ah
	}
h:
	m.G0 = bj + 64
	return bk
d:
	kC = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	bj = ag
	bk = kC
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(bF)+56)) = -1
	Fn14076(m, bF)
	a = m.M
	ag = cl
	goto d
b:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if ci == 0 {
		goto p
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hX {
		goto p
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hY
	if hY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
p:
	cj = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if cj == 0 {
		goto q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hZ {
		goto q
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = h0
	if h0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
q:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ck == 0 {
		goto r
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < h1 {
		goto r
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = h2
	if h2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
r:
	kB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if kB == 0 {
		bF = w
		cl = j
		goto n
	}
	Fn14333(m, 1)
	a = m.M
	h3 = m.G1
	Fn14065(m, h3+39264, y, h3+2827)
	a = m.M
	bF = w
	cl = j
	goto n
i:
	hV = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1)+60)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < hW {
		bF = bi
		cl = a1
		goto n
	}
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(kA))) = hW + 1
	bF = bi
	cl = a1
	goto n
ab:
	if 1073741823 < dn {
		bi = cg
		a1 = ch
		goto i
	}
	hU = dn + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = hU
	if hU != 0 {
		bi = cg
		a1 = ch
		goto i
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	bi = cg
	a1 = ch
	goto i
e:
	if C == 0 {
		bi = A
		a1 = B
		goto i
	}
	kq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[127])))
	kr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(kr)+64))
	if hJ != 0 {
		goto a4
	}
	ks = m.Env.PyObject_Call(m, C, hI, int32(0))
	a = m.M
	a0 = ks
ac:
	hL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hL {
		goto ad
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hM
	if hM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	hN = 135
	if a0 == 0 {
		w = A
		x = aG
		j = B
		y = hN
		goto b
	}
	hO = Fn14343(m, A, a0, B+60)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hP {
		goto ae
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hQ
	if hQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ae:
	if hO == 1 {
		goto a5
	}
	if hO != 0 {
		w = A
		x = aG
		j = B
		y = hN
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(B)+60))
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(hR)))
	cg = A
	dm = hR
	ch = B
	dn = kz
	goto ab
af:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	A = hC
	aG = hD
	B = hE
	aZ = hF
	C = hG
	goto e
a6:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cb == 0 {
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hm {
		goto s
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hn
	if hn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
s:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cc == ho {
		goto t
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hp {
		goto t
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hq
	if hq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
t:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr
	cd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cd == hr {
		goto u
	}
	hs = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hs {
		goto u
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ht
	if ht != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
u:
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = bE
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hv
	if ce == hv {
		goto v
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hw {
		goto v
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hx
	if hx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
v:
	if aE == 0 {
		goto w
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hy {
		goto w
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hz
	if hz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	if aF == 0 {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = bg
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hA {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = bg
		goto e
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hB
	if hB != 0 {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = bg
		goto e
	}
	hC = l0
	hD = l1
	hE = b
	hF = c
	hG = bg
	hH = aF
	goto af
f:
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	b9 = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bh
	if b9 == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	ca = 135
	if af == 0 {
		w = ac
		x = Q
		j = ad
		y = ca
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hk {
		w = ac
		x = Q
		j = ad
		y = ca
		goto b
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hl
	if hl != 0 {
		w = ac
		x = Q
		j = ad
		y = ca
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	w = ac
	x = Q
	j = ad
	y = ca
	goto b
z:
	kh = m.G31
	if P == kh {
		goto ag
	}
	ki = m.G30
	if P == ki {
		goto ag
	}
	kj = m.G5
	if P != kj {
		goto a7
	}
ag:
	kk = m.G31
	dk = base.B2i32(P == kk)
a8:
	hd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hd {
		goto ah
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = he
	if he != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	if dk < 0 {
		ac = l0
		Q = l1
		ad = b
		bh = bE
		ae = aE
		af = aF
		goto f
	}
	if dk != 0 {
		goto a6
	}
	km = m.Env.PyThreadState_Get(m)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn14093(m, km, kn, ko, kp)
	a = m.M
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	ac = l0
	Q = l1
	ad = b
	bh = bE
	ae = aE
	af = aF
	goto f
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == 0 {
		goto A
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gT {
		goto A
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gU
	if gU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 == 0 {
		goto B
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gV {
		goto B
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gW
	if gW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gX {
		goto C
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gY
	if gY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b8 == 0 {
		goto D
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gZ {
		goto D
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = g0
	if g0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	g1 = m.G1
	Fn14065(m, g1+39170, 136, g1+2827)
	a = m.M
	Fn14334(m, l1, b+48, b+56, b+52)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j4
	bf = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if bf == 0 {
		ac = l0
		Q = l1
		ad = b
		bh = e
		ae = f
		af = g
		goto f
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(j5)+64))
	if g2 != 0 {
		goto a9
	}
	j6 = m.Env.PyObject_Call(m, d, bf, int32(0))
	a = m.M
	aY = j6
ai:
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g4 {
		goto aj
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g5
	if g5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	g6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g6 {
		goto ak
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g7
	if g7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ak:
	if aY == 0 {
		ac = l0
		Q = l1
		ad = b
		bh = e
		ae = f
		af = g
		goto f
	}
	g8 = Fn14343(m, l0, aY, b+60)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g9 {
		goto al
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ha
	if ha != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
al:
	if g8 == 1 {
		goto ba
	}
	if g8 != 0 {
		ac = l0
		Q = l1
		ad = b
		bh = e
		ae = f
		af = g
		goto f
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hb
	P = kd
	bE = e
	bg = hb
	aE = f
	aF = g
	goto z
j:
	if aC == 0 {
		goto E
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gN {
		goto E
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gO
	if gO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	if aA == 0 {
		goto F
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gP {
		goto F
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gQ
	if gQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	if aD == 0 {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = aB
		goto e
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gR {
		A = l0
		aG = l1
		B = b
		aZ = c
		C = aB
		goto e
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gS
	if gS == 0 {
		hC = l0
		hD = l1
		hE = b
		hF = c
		hG = aB
		hH = aD
		goto af
	}
	A = l0
	aG = l1
	B = b
	aZ = c
	C = aB
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if 1073741823 < dj {
		aA = b2
		aB = b3
		aC = b4
		aD = b5
		goto j
	}
	gM = dj + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = gM
	if gM != 0 {
		aA = b2
		aB = b3
		aC = b4
		aD = b5
		goto j
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	aA = b2
	aB = b3
	aC = b4
	aD = b5
	goto j
k:
	if L == 0 {
		aA = Y
		aB = Z
		aC = aa
		aD = ab
		goto j
	}
	jS = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[127])))
	jT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(jT)+64))
	if gC != 0 {
		goto bb
	}
	jU = m.Env.PyObject_Call(m, L, gB, int32(0))
	a = m.M
	aX = jU
an:
	gE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gE {
		goto ao
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gF
	if gF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	dh = 0
	if aX == dh {
		h = dh
		e = Y
		d = Z
		f = aa
		g = ab
		goto a
	}
	gG = Fn14343(m, l0, aX, b+60)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gH {
		goto ap
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gI
	if gI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ap:
	if gG == 1 {
		goto bc
	}
	if gG != 0 {
		h = dh
		e = Y
		d = Z
		f = aa
		g = ab
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	di = gJ
	b2 = Y
	dj = j1
	b3 = Z
	b4 = aa
	b5 = ab
	goto am
aq:
	gz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn14020(m, gs)
	a = m.M
	Fn14020(m, gt)
	a = m.M
	Fn14020(m, gy)
	a = m.M
	Y = gr
	Z = gu
	aa = gv
	ab = gw
	L = gx
	goto k
as:
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = by
	m.Env.PyObject_GC_Track(m, bZ)
	a = m.M
	bj = b
	bk = bZ
	goto h
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bV == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
G:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gc
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bW == gc {
		goto H
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gd {
		goto H
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ge
	if ge != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
H:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	bX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bX == gf {
		goto I
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gg {
		goto I
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gh
	if gh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
I:
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bC
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj
	if bY == gj {
		goto J
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gk {
		goto J
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gl
	if gl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
J:
	if av == 0 {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gm {
		goto K
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gn
	if gn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	if az == 0 {
		Y = au
		Z = aw
		aa = ax
		ab = ay
		L = bd
		goto k
	}
	gp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gp {
		Y = au
		Z = aw
		aa = ax
		ab = ay
		L = bd
		goto k
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gq
	if gq != 0 {
		Y = au
		Z = aw
		aa = ax
		ab = ay
		L = bd
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Y = au
	Z = aw
	aa = ax
	ab = ay
	L = bd
	goto k
g:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = be
	if bU == 0 {
		goto L
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f4 {
		goto L
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = f5
	if f5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
L:
	if T == 0 {
		goto M
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto M
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	bD = 0
	if X == bD {
		h = bD
		e = S
		d = U
		f = V
		g = W
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f8 {
		h = bD
		e = S
		d = U
		f = V
		g = W
		goto a
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f9
	if f9 != 0 {
		h = bD
		e = S
		d = U
		f = V
		g = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = bD
	e = S
	d = U
	f = V
	g = W
	goto a
N:
	jJ = m.G31
	if O == jJ {
		goto at
	}
	jK = m.G30
	if O == jK {
		goto at
	}
	jL = m.G5
	if O != jL {
		goto be
	}
at:
	jM = m.G31
	df = base.B2i32(O == jM)
bf:
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	if df < 0 {
		S = au
		T = av
		be = bC
		U = aw
		V = ax
		W = ay
		X = az
		goto g
	}
	if df != 0 {
		goto bd
	}
	jO = m.Env.PyThreadState_Get(m)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn14093(m, jO, jP, jQ, jR)
	a = m.M
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dg
	S = au
	T = av
	be = bC
	U = aw
	V = ax
	W = ay
	X = az
	goto g
c:
	fQ = 0
	Fn14020(m, fQ)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn14020(m, jA)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn14020(m, jB)
	a = m.M
	fR = m.G1
	Fn14065(m, fR+39170, z, fR+2827)
	a = m.M
	Fn14334(m, l1, b+52, b+56, b+48)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jE
	bA = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if bA == fQ {
		S = o
		T = p
		be = q
		U = r
		V = s
		W = t
		X = u
		goto g
	}
	bB = Fn14102(m, v, bA, 0)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fS {
		goto av
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fT
	if fT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	fU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fU {
		goto aw
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fV
	if fV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aw:
	if bB == 0 {
		S = o
		T = p
		be = q
		U = r
		V = s
		W = t
		X = u
		goto g
	}
	fW = Fn14343(m, l0, bB, b+60)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fX {
		goto ax
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fY
	if fY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ax:
	if fW == 1 {
		goto bg
	}
	if fW != 0 {
		S = o
		T = p
		be = q
		U = r
		V = s
		W = t
		X = u
		goto g
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fZ
	O = jF
	au = o
	av = p
	bC = q
	aw = r
	ax = s
	ay = t
	bd = fZ
	az = u
	goto N
bh:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[128])))
	fN = m.Env.X_PyObject_GC_New(m, jz)
	a = m.M
	if fN != 0 {
		bZ = fN
		goto as
	}
	fO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fO {
		bj = b
		bk = ah
		goto h
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fP
	if fP != 0 {
		bj = b
		bk = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	bj = b
	bk = ah
	goto h
bi:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fL == 0 {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if bz == 0 {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	jr = m.G63
	fM = *(*int32)(unsafe.Add(a, uint32(jr)))
	if bz == fM {
		goto bj
	}
	js = m.G22
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.G29
	if bz == jt {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	if bz == jv {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	jw = Fn14099(m, bz, fM)
	a = m.M
	if jw == 0 {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gr = D
	gs = E
	gt = F
	gu = G
	gv = H
	gw = I
	gx = J
	b0 = jx
	gy = K
	goto aq
O:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c5
	if bS == 0 {
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fC {
		goto P
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fD
	if fD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
P:
	de = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fE {
		by = de
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fE + 1
	jo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = jo
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = da
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c9
	jp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jp
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bT == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fF {
		goto Q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fG
	if fG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	jq = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[129])))
	if fH == 0 {
		goto bh
	}
	fI = m.G1
	fJ = fH + -1
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[129]))) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(fI+1019348+fJ<<2+2924)))
	m.Env.X_Py_NewReference(m, fK)
	a = m.M
	bZ = fK
	goto as
R:
	bc = 138
	bx = Fn14344(m, bQ)
	a = m.M
	if bx == 0 {
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		v = J
		u = K
		z = bc
		goto c
	}
	fx = Fn14343(m, l0, bx, b+60)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fy {
		goto ay
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fz
	if fz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if fx == 1 {
		goto bl
	}
	if fx != 0 {
		goto bi
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c5 = jn
	c6 = D
	c7 = E
	c8 = F
	c9 = G
	da = H
	db = I
	dc = J
	dd = K
	goto O
bm:
	jl = m.G4
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	m.Env.PyErr_SetObject(m, jm, eW)
	a = m.M
	h = br
	e = k
	d = i
	f = l
	g = n
	goto a
l:
	c4 = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fv {
		h = c4
		e = aS
		d = aT
		f = aU
		g = aV
		goto a
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fw
	if fw != 0 {
		h = c4
		e = aS
		d = aT
		f = aU
		g = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	h = c4
	e = aS
	d = aT
	f = aU
	g = aV
	goto a
bn:
	jj = m.G4
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetObject(m, jk, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aS = k
	aT = i
	aU = l
	aV = n
	aW = at
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fn {
		goto az
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fo
	if fo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cZ = i9
bo:
	aR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aR == 0 {
		goto bp
	}
	ja = m.G5
	if aR != ja {
		goto bq
	}
bp:
	fp = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if fp != 0 {
		cZ = fp
		goto bo
	}
	c0 = 0
	bu = c0
	bv = c0
	bw = c0
br:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	jc = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[130])))
	if c2 != jd {
		goto bs
	}
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fs + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	bQ = R
	D = a7
	E = bu
	F = bv
	G = a8
	H = a9
	I = ba
	J = bb
	K = bw
	goto R
aA:
	iM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	if iN != 0 {
		goto bu
	}
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eC + 93366
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, eC+77819, b+16)
	a = m.M
	h = 0
	e = k
	d = i
	f = l
	g = n
	goto a
bv:
	iK = m.G4
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	m.Env.PyErr_SetObject(m, iL, dy)
	a = m.M
	w = l0
	x = l1
	j = b
	y = cp
	goto b
m:
	cW = 135
	eA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eA {
		w = l0
		x = l1
		j = b
		y = cW
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eB
	if eB != 0 {
		w = l0
		x = l1
		j = b
		y = cW
		goto b
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	w = l0
	x = l1
	j = b
	y = cW
	goto b
bw:
	iI = m.G4
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetObject(m, iJ, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aM = aj
	goto m
a3:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto bx
	}
	w = l0
	x = l1
	j = b
	y = 135
	goto b
a2:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = co
	ew = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = co
	cT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = co
	cV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iH
	if l2 == 0 {
		ac = l0
		Q = l1
		ad = b
		bh = cT
		ae = cU
		af = cV
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ex {
		P = l2
		bE = cT
		bg = ew
		aE = cU
		aF = cV
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ex + 1
	P = l2
	bE = cT
	bg = ew
	aE = cU
	aF = cV
	goto z
a1:
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = dp
	cP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dp
	cR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = dp
	if l2 != 0 {
		goto by
	}
	h = 0
	e = cS
	d = cQ
	f = cP
	g = cR
	goto a
a0:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bG
	cI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bG
	es = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	cL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	cO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bG
	if l2 == cM {
		S = cI
		T = cL
		be = cN
		U = cH
		V = cJ
		W = cK
		X = cO
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < et {
		O = l2
		au = cI
		av = cL
		bC = cN
		aw = cH
		ax = cJ
		ay = cK
		bd = es
		az = cO
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = et + 1
	O = l2
	au = cI
	av = cL
	bC = cN
	aw = cH
	ax = cJ
	ay = cK
	bd = es
	az = cO
	goto N
aZ:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(c)+36))
	el = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cn
	em = *(*int32)(unsafe.Add(a, uint32(c)+44))
	en = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cn
	eo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cn
	eq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	er = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	if l2 == ej {
		goto bz
	}
	bQ = ei
	D = en
	E = eo
	F = er
	G = el
	H = ek
	I = em
	J = ep
	K = eq
	goto R
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cm
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cm
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cm
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ee
	if l2 != 0 {
		goto bA
	}
	bn = 138
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ef == 0 {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if bo == 0 {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
	iw = m.G63
	eg = *(*int32)(unsafe.Add(a, uint32(iw)))
	if bo == eg {
		goto bB
	}
	ix = m.G22
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.G29
	if bo == iy {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	if bo == iA {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
	iB = Fn14099(m, bo, eg)
	a = m.M
	if iB == 0 {
		o = an
		p = ao
		q = ar
		r = al
		s = ak
		t = am
		v = ap
		u = aq
		z = bn
		goto c
	}
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	gr = an
	gs = ao
	gt = ar
	gu = al
	gv = ak
	gw = am
	gx = ap
	b0 = ee
	gy = aq
	goto aq
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	do = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = do
	cD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = do
	cF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	if l2 == 0 {
		aS = cD
		aT = cB
		aU = cE
		aV = cG
		aW = cF
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ed {
		R = l2
		a7 = cD
		bt = cC
		a8 = cB
		a9 = cE
		ba = cG
		bb = cF
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ed + 1
	R = l2
	a7 = cD
	bt = cC
	a8 = cB
	a9 = cE
	ba = cG
	bb = cF
	goto S
o:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aB:
	d4 = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cw = io
bC:
	aL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if aL == 0 {
		goto bD
	}
	ip = m.G5
	if aL != ip {
		goto bE
	}
bD:
	d5 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if d5 != 0 {
		cw = d5
		goto bC
	}
	cx = 0
	k = cx
	l = cx
	n = cx
bF:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	d9 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[131])))
	cz = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[132])))
	is = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cz, is)
	a = m.M
	if bm == d8 {
		goto bG
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ea + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	as = bm
	goto aA
aC:
	if 1073741823 < cu {
		i = bK
		goto o
	}
	d1 = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = d1
	if d1 != 0 {
		i = bK
		goto o
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	i = bK
	goto o
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	in = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	if l2 == 0 {
		aM = cs
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dZ {
		i = cs
		goto o
	}
	d0 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d0
	ct = l2
	cu = d0
	bK = cs
	goto aC
aV:
	h6 = m.G5
	if l2 == h6 {
		goto bI
	}
	dq = 133
	if l2 == 0 {
		w = l0
		x = l1
		j = b
		y = dq
		goto b
	}
	h7 = m.G1
	h8 = m.G10
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.Env.PyErr_SetString(m, h9, h7+34790)
	a = m.M
	w = l0
	x = l1
	j = b
	y = dq
	goto b
bI:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if ai == 0 {
		dr = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dr + 67342
		ib = m.G15
		ic = *(*int32)(unsafe.Add(a, uint32(ib)))
		id = m.Env.PyErr_Format(m, ic, dr+77819, b)
		a = m.M
		w = l0
		x = l1
		j = b
		y = 135
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ds {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds + 1
bJ:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aH = m.Env.PyObject_VectorcallMethod(m, ig, b+36, int32(-2147483647), dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto aD
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aD:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	cp = 135
	if aH == dw {
		w = l0
		x = l1
		j = b
		y = cp
		goto b
	}
	ih = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[134])))
	aI = m.Env.X_PyType_Lookup(m, dx, dy)
	a = m.M
	if aI == 0 {
		goto bv
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ii)+136))
	if dz != 0 {
		goto bK
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dA {
		aj = aI
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dA + 1
	aj = aI
aE:
	ij = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[135])))
	aJ = m.Env.X_PyType_Lookup(m, dC, dD)
	a = m.M
	if aJ == 0 {
		goto bw
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+136))
	if dF != 0 {
		goto bL
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dG + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = aJ
	dH = dE
bN:
	il = m.G43
	if dH == il {
		goto bO
	}
	bl = aK
	a2 = 0
	dM = b + 40
	dN = -2147483648
bP:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	a3 = Fn14063(m, bl, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	if a2 == dO {
		goto T
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dQ
	if dQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
T:
	dR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aF:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dT
	if a3 == dT {
		aM = aj
		goto m
	}
	dU = Fn14343(m, l0, a3, b+60)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dV {
		goto aG
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dW
	if dW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if dU == 1 {
		goto bQ
	}
	if dU != 0 {
		aM = aj
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	im = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = cr
	cu = im
	bK = aj
	goto aC
bK:
	dB = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, aI, aH, dx)
	a = m.M
	if dB == 0 {
		w = l0
		x = l1
		j = b
		y = cp
		goto b
	}
	aj = dB
	goto aE
bL:
	bH = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, aJ, aH, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	if bH == 0 {
		aM = aj
		goto m
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aK = bH
	dH = ik
	goto bN
bO:
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dI {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dI + 1
bR:
	dJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dJ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dK {
		goto aH
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dL
	if dL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aH:
	bl = bI
	a2 = cq
	dM = b + 36
	dN = 1
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aH
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dX {
		goto U
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dY
	if dY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ag = b
	goto d
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6 + 1
bT:
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d7 + 1
bU:
	iq = m.Env.PyException_GetTraceback(m, aL)
	a = m.M
	k = aL
	l = cy
	n = iq
	goto bF
bG:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aI
	}
	it = m.G11
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, eb, iu)
	a = m.M
	if iv != 0 {
		goto bV
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	h = ec
	e = k
	d = i
	f = l
	g = n
	goto a
aI:
	cA = Fn14068(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	if cA != 0 {
		as = cA
		goto aA
	}
	h = 0
	e = k
	d = i
	f = l
	g = n
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
bA:
	eh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eh {
		c5 = l2
		c6 = an
		c7 = ao
		c8 = ar
		c9 = al
		da = ak
		db = am
		dc = ap
		dd = aq
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eh + 1
	c5 = l2
	c6 = an
	c7 = ao
	c8 = ar
	c9 = al
	da = ak
	db = am
	dc = ap
	dd = aq
	goto O
bz:
	o = en
	p = eo
	q = er
	r = el
	s = ek
	t = em
	v = ep
	u = eq
	z = 139
	goto c
by:
	eu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eu {
		aA = cS
		aB = cQ
		aC = cP
		aD = cR
		goto j
	}
	ev = eu + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ev
	di = l2
	b2 = cS
	dj = ev
	b3 = cQ
	b4 = cP
	b5 = cR
	goto am
bx:
	ey = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ey {
		bi = l0
		a1 = b
		goto i
	}
	ez = ey + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ez
	cg = l0
	dm = l2
	ch = b
	dn = ez
	goto ab
bu:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = m.Env.PyDict_Copy(m, iR)
	a = m.M
	if N == 0 {
		h = 0
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(iT)+64))
	if eE == 0 {
		goto bW
	}
	iU = m.G1
	iV = m.Env.Py_EnterRecursiveCall(m, iU+19531)
	a = m.M
	if iV != 0 {
		h = N
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	eF = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, cX, eD, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eF != 0 {
		bp = eF
		goto aJ
	}
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW != 0 {
		h = N
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	iX = m.G1
	iY = m.G12
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	m.Env.PyErr_SetString(m, iZ, iX+56327)
	a = m.M
	h = N
	e = k
	d = i
	f = l
	g = n
	goto a
aJ:
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		goto aK
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eI
	if eI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	i0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	i1 = m.G43
	if i0 == i1 {
		goto bX
	}
	a4 = 0
	bq = as
	eN = d4
	eO = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	aN = Fn14063(m, bq, eN, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	if a4 == 0 {
		goto V
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eP {
		goto V
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eQ
	if eQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eR {
		goto aL
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eS
	if eS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	if aN == br {
		h = br
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	i2 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[134])))
	aO = m.Env.X_PyType_Lookup(m, eV, eW)
	a = m.M
	if aO == 0 {
		goto bm
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(i3)+136))
	if eX != 0 {
		goto bZ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eY {
		at = aO
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eY + 1
	at = aO
aN:
	i4 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[135])))
	aP = m.Env.X_PyType_Lookup(m, e0, e1)
	a = m.M
	if aP == 0 {
		goto bn
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+136))
	if e3 != 0 {
		goto b0
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e4 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = e4 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = aP
	e5 = e2
b2:
	i6 = m.G43
	if e5 == i6 {
		goto b3
	}
	bs = aQ
	a5 = 0
	fa = d4
	fb = -2147483648
b4:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	a6 = Fn14063(m, bs, fa, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	if a5 == fc {
		goto W
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fd {
		goto W
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fe
	if fe != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	ff = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ff {
		goto aO
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fg
	if fg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aO:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fh
	if a6 == fh {
		aS = k
		aT = i
		aU = l
		aV = n
		aW = at
		goto l
	}
	fi = Fn14343(m, l0, a6, b+60)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fj {
		goto aP
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fk
	if fk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if fi == 1 {
		goto b5
	}
	if fi != 0 {
		aS = k
		aT = i
		aU = l
		aV = n
		aW = at
		goto l
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = i7
	a7 = k
	bt = i8
	a8 = i
	a9 = l
	ba = n
	bb = at
	goto S
bW:
	eG = m.Env.PyObject_Call(m, cX, eD, N)
	a = m.M
	if eG == 0 {
		h = N
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	bp = eG
	goto aJ
bX:
	bL = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eJ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eJ + 1
b6:
	eK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eK {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eK + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	eL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eL {
		goto aQ
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eM
	if eM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	a4 = bL
	bq = bM
	eN = b + 36
	eO = 2
	goto bY
bZ:
	eZ = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN, eV)
	a = m.M
	if eZ == 0 {
		h = br
		e = k
		d = i
		f = l
		g = n
		goto a
	}
	at = eZ
	goto aN
b0:
	bN = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, aP, aN, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	if bN == 0 {
		aS = k
		aT = i
		aU = l
		aV = n
		aW = at
		goto l
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aQ = bN
	e5 = i5
	goto b2
b3:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e6 + 1
b8:
	e7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = e7 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	e8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e8 {
		goto aR
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e9
	if e9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	bs = bO
	a5 = cY
	fa = b + 36
	fb = 1
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bP == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fl {
		goto X
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fm
	if fm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ag = b
	goto d
bq:
	fq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fq + 1
ca:
	c1 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fr {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fr + 1
cb:
	jb = m.Env.PyException_GetTraceback(m, aR)
	a = m.M
	bu = c1
	bv = aR
	bw = jb
	goto br
bs:
	ft = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	if ft == 0 {
		goto cc
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	if fu != 0 {
		goto cd
	}
cc:
	je = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = je
	jf = m.G1
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+30653, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	o = a7
	p = bu
	q = bv
	r = a8
	s = a9
	t = ba
	v = bb
	u = bw
	z = 138
	goto c
cd:
	c3 = m.T0[fu].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	if c3 != 0 {
		bQ = c3
		D = a7
		E = bu
		F = bv
		G = a8
		H = a9
		I = ba
		J = bb
		K = bw
		goto R
	}
	o = a7
	p = bu
	q = bv
	r = a8
	s = a9
	t = ba
	v = bb
	u = bw
	z = 138
	goto c
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fA {
		goto Y
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fB
	if fB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ag = b
	goto d
bg:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	jH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jH
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	jI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ag = b
	goto d
be:
	jN = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	df = jN
	goto bf
bb:
	jV = m.G1
	jW = m.Env.Py_EnterRecursiveCall(m, jV+19531)
	a = m.M
	if jW != 0 {
		goto aS
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, L, gB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		aX = gD
		goto an
	}
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX != 0 {
		goto aS
	}
	jY = m.G1
	jZ = m.G12
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+56327)
	a = m.M
aS:
	aX = 0
	goto an
bc:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b1 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gK {
		goto Z
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gL
	if gL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ag = b
	goto d
a9:
	j7 = m.G1
	j8 = m.Env.Py_EnterRecursiveCall(m, j7+19531)
	a = m.M
	if j8 != 0 {
		goto aT
	}
	g3 = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, d, bf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g3 != 0 {
		aY = g3
		goto ai
	}
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 != 0 {
		goto aT
	}
	ka = m.G1
	kb = m.G12
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	m.Env.PyErr_SetString(m, kc, ka+56327)
	a = m.M
aT:
	aY = 0
	goto ai
ba:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ke
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hc
	kf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kf
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	kg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kg
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	ag = b
	goto d
a7:
	kl = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	dk = kl
	goto a8
a4:
	kt = m.G1
	ku = m.Env.Py_EnterRecursiveCall(m, kt+19531)
	a = m.M
	if ku != 0 {
		goto aU
	}
	hK = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, C, hI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hK != 0 {
		a0 = hK
		goto ac
	}
	kv = m.Env.PyErr_Occurred(m)
	a = m.M
	if kv != 0 {
		goto aU
	}
	kw = m.G1
	kx = m.G12
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetString(m, ky, kw+56327)
	a = m.M
aU:
	a0 = 0
	goto ac
a5:
	*(*int64)(unsafe.Add(a, uint32(aZ)+28)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cf == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hS {
		goto aa
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hT
	if hT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 8
	ag = B
	goto d
}
