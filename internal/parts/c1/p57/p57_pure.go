//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p56"
	"unsafe"
)

func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, am, b, an, t, u, B, v, ao, ap, e, l, aq, ar, as, n int32
	var C, c, D, o, E, at, F, G, f, au, p, av, aw, ax, H, I int32
	var ay, J, K, L, N, O, g, P, az, i, aA, aB, aC, aD, aE, d int32
	var j, Q, R, S, T, U, aF, V, aG, W, aH, aI, h, X, Y, q int32
	var w, aJ, aK, aL, Z, aa, aM, aN, x, ab, ac, ad, ae, af, ag, ah int32
	var ai, y, aj, r, s, ak, al, k int32
	var aO, z int64
	_, _, _ = as, au, ax
	A = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	an = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == A {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 99017
	av = m.G26
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+98397, b)
	a = m.M
a:
	O = m.G1
	Fn1009(m, O+16029, 153, O+2354)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
h:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = s
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto c
b:
	ai = m.G1
	Fn1009(m, ai+16029, 155, ai+2354)
	a = m.M
	y = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == y {
		k = y
		goto c
	}
	r = aj
	s = y
	goto h
i:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if W == 0 {
		goto s
	}
	aH = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	h = aH
t:
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	if w != aJ {
		goto v
	}
	Z = 24
w:
	aa = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if aa == 0 {
		goto k
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, X, -2147483646, 0)
	a = m.M
	x = aM
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if x == 0 {
		goto b
	}
	r = c
	s = x
	goto h
d:
	Q = m.G1
	Fn1009(m, Q+31392, 155, Q+2354)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S == 0 {
		ah = j
		goto i
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
y:
	az = m.G2
	i = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	d = Fn1167(m, aA, az+412, aB, g, aC, aD, aE)
	a = m.M
	if d != 0 {
		goto r
	}
	j = g
	goto d
o:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+152))
	J = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if J != 0 {
		g = J
		goto n
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		j = K
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	j = N
	goto d
z:
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	D = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	if E < 1 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if at != 28 {
		goto o
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))) = G
	f = *(*int32)(unsafe.Add(a, uint32(F+883668+G<<2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	au = m.Env.PyObject_Init(m, f, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto n
f:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	c = n
	goto e
g:
	v = 0
	ao = m.G1
	ap = Fn1155(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ao+16114, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < v {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 16114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	aq = m.G26
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+98397, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto g
s:
	aI = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	h = aI
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto b
	}
	ah = d
	goto i
k:
	aN = m.Env.PyObject_VectorcallDict(m, q, X, int32(-2147483646), int32(0))
	a = m.M
	x = aN
	goto x
v:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Z = aL
	goto w
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, hn, b, ho, bI, bJ, cM, bK, hp, hq, S, a0, hr, hs, ht, a1 int32
	var cN, d, cO, cP, hu, bL, hv, aw, cQ, a2, hw, hx, hy, cR, cS, cT int32
	var hz, hA, hB, cU, x, hC, hD, bM, bN, cV, cW, cX, cY, cZ, ax, Z int32
	var c0, c1, c, c2, c3, c4, c5, hE, hF, hG, c6, hH, c7, c8, c9, da int32
	var hI, db, hJ, dc, hK, hL, r, dd, hM, bO, hN, ay, de, df, hO, hP int32
	var hQ, dg, y, hR, dh, hS, di, hT, hU, z, bP, a3, dj, dk, hV, hW int32
	var bQ, bR, dl, dm, dn, do, dp, az, aa, dq, hX, hY, v, dr, ds, dt int32
	var du, hZ, h0, dv, a4, dw, h1, dx, h2, h3, h4, dy, a5, dz, dA, dB int32
	var dC, dD, dE, dF, a6, dG, dH, dI, h5, dJ, h6, h7, dK, dL, h8, dM int32
	var h9, ia, bS, T, dN, ib, bT, ic, aA, dO, dP, id, ie, ig, ih, ii int32
	var dQ, U, dR, dS, ij, dT, dU, dV, dW, ik, dX, il, bU, im, aB, dY int32
	var dZ, in, io, ip, iq, ir, d0, A, is, it, bV, bW, d1, d2, d3, d4 int32
	var aC, d5, ab, d6, n, d7, d8, d9, ea, iu, eb, ec, iv, iw, ed, ee int32
	var a7, ef, ix, eg, bX, eh, ei, aD, iy, iz, iA, iB, ej, iC, bY, ek int32
	var iD, el, em, iE, iF, iG, iH, a8, en, bZ, eo, ep, eq, b0, aE, aF int32
	var er, es, iI, s, et, eu, ev, iJ, b1, F, aG, ew, iK, iL, iM, ex int32
	var ey, ez, eA, eB, o, f, iN, eC, iO, eD, iP, eE, eF, iQ, iR, iS int32
	var iT, eG, eH, iU, eI, iV, eJ, iW, iX, B, b2, b3, iY, iZ, G, i0 int32
	var eK, i1, eL, i2, i3, C, eM, eN, i4, i5, b4, b5, eO, eP, eQ, eR int32
	var eS, aH, b6, eT, i6, i7, ac, eU, eV, b7, i8, b8, b9, ca, cb, cc int32
	var cd, eW, eX, eY, eZ, e0, e1, i9, a9, e2, e3, aI, q, ja, e4, jb int32
	var jc, jd, je, aJ, ce, e5, e6, jf, e7, jg, jh, ji, jj, jk, e8, jl int32
	var e9, jm, aK, fa, fb, jn, fc, fd, ba, fe, ff, jo, bb, fg, fh, aL int32
	var fi, fj, fk, fl, jp, cf, fm, jq, fn, fo, jr, js, jt, ju, fp, fq int32
	var fr, g, u, fs, jv, cg, jw, aM, ft, fu, jx, jy, jz, fv, D, jA int32
	var jB, ch, ci, fw, fx, fy, fz, fA, aN, ad, fB, p, fC, fD, fE, fF int32
	var fG, jC, jD, fH, fI, bc, fJ, jE, fK, cj, fL, fM, aO, jF, jG, jH int32
	var jI, ck, fN, fO, fP, jJ, jK, jL, bd, fQ, cl, fR, cm, fS, fT, aP int32
	var aQ, fU, fV, t, fW, fX, jM, cn, V, aR, fY, jN, jO, fZ, f0, f1 int32
	var f2, f3, f4, h, e, f5, f6, jP, f7, jQ, f8, jR, jS, W, f9, ga int32
	var gb, jT, jU, gc, jV, jW, be, gd, ge, gf, gg, jX, gh, jY, gi, jZ int32
	var j0, w, co, cp, j1, j2, H, j3, gj, j4, gk, j5, j6, E, gl, gm int32
	var j7, j8, cq, cr, gn, gp, gq, gr, gs, cs, aS, gt, j9, ka, ae, gu int32
	var gv, kb, gw, gx, gy, gz, gA, bf, gB, gC, kc, X, gD, kd, gE, gF int32
	var gG, ke, kf, kg, kh, ki, gH, kj, kk, kl, gI, gJ, gK, gL, km, kn int32
	var gM, bg, gN, ko, kp, kq, kr, bh, gO, gP, bi, gQ, gR, aT, ct, cu int32
	var cv, gS, gT, gU, ks, gV, gW, kt, ku, kv, bj, bk, bl, bm, bn, gX int32
	var gY, cw, I, J, K, L, N, O, gZ, bo, bp, bq, br, bs, bt, bu int32
	var bv, cx, bw, cy, cz, cA, cB, cC, cD, cE, g0, g1, bx, by, bz, bA int32
	var bB, bC, bD, bE, g2, g3, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, g4, g5, aU, P, aV, aW, aX, aY, g6, g7, cF, cG int32
	var cH, cI, at, g8, g9, ha, cJ, cK, i, j, k, l, hb, au, av, Q int32
	var R, hc, hd, he, hf, hg, hh, bF, bG, hi, hj, Y, bH, hk, hl, hm int32
	var aZ int32
	var kw int64
	_, _, _, _, _, _, _, _, _ = ht, hy, iB, iG, jt, jI, jL, ki, kv
	cL = 0
	hn = m.G0
	b = hn - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	ho = m.G1
	kw = *(*int64)(unsafe.Add(a, uint32(ho)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kw
	if l3 == cL {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bI < 0 {
		goto c
	}
	if bI == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2 + 7328
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 99017
	hw = m.G26
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, a2+98397, b+112)
	a = m.M
c:
	hm = m.G1
	Fn1009(m, hm+7301, 1938, hm+2354)
	a = m.M
	aZ = 0
g:
	m.G0 = b + 176
	return aZ
h:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH == 0 {
		aZ = Y
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hk {
		aZ = Y
		goto g
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hl
	if hl != 0 {
		aZ = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	aZ = Y
	goto g
L:
	hi = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hi {
		Y = bF
		goto h
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hj
	if hj != 0 {
		Y = bF
		goto h
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	Y = bF
	goto h
d:
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hc {
		goto M
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	if hd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if R == 0 {
		goto t
	}
	he = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < he {
		goto t
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hf
	if hf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if Q == 0 {
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto u
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	if av == 0 {
		Y = au
		goto h
	}
	bF = au
	bG = av
	goto L
a:
	hb = m.G1
	Fn1009(m, hb+7301, i, hb+2354)
	a = m.M
	au = 0
	av = j
	Q = k
	R = l
	goto d
v:
	i = cJ
	j = d
	k = cK
	l = 0
	goto a
N:
	if da != 0 {
		goto a3
	}
	hI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[8])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dc == 0 {
		goto a4
	}
	hK = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	r = hK
a5:
	if r != 0 {
		goto a6
	}
	cJ = 1945
	cK = 0
	goto v
w:
	c9 = m.G1
	Fn1009(m, c9+7301, 1943, c9+2354)
	a = m.M
	bF = 0
	bG = d
	goto L
x:
	hC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hD = m.G32
	if hC == hD {
		goto a7
	}
	cZ = b + 172
	ax = x
	Z = 0
	c0 = -2147483648
a8:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Z
	c = Fn1001(m, ax, cZ, c0)
	a = m.M
	if Z == c1 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c4 {
		goto O
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	if c5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
O:
	if c == 0 {
		goto w
	}
	hE = m.G5
	hF = m.G34
	hG = m.G33
	c6 = base.B2i32(d == hG) | (base.B2i32(d == hF) | base.B2i32(d == hE))
	if c6 != 1 {
		goto a9
	}
	hH = m.G33
	da = base.B2i32(d == hH)
	goto N
ba:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bb
	}
	hz = m.G8
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cT, hA)
	a = m.M
	if hB == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cU = Fn1012(m, bL)
	a = m.M
	if cU == 0 {
		goto w
	}
	x = cU
	goto x
bc:
	if S == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
z:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bd:
	cP = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[13])))
	bL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[14])))
	hv = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bL, hv)
	a = m.M
	if aw == 0 {
		goto ba
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cQ {
		x = aw
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ + 1
	x = aw
	goto x
J:
	if l2 != 1 {
		goto a2
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cN + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a1
	d = a1
	goto z
K:
	bK = 0
	hp = m.G1
	hq = Fn1155(m, l3, l1+l2<<2, b+168, bK, b+164, l2, bI, hp+7328, bK)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hq < bK {
		goto bc
	}
	if l2 != 0 {
		d = S
		goto z
	}
	if S != 0 {
		d = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0 + 7328
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0 + 99017
	hr = m.G26
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, a0+98397, b+144)
	a = m.M
	goto c
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cM + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bJ
	goto K
a7:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
bg:
	cW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cW + 1
bh:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto P
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	cZ = b + 168
	ax = bM
	Z = bN
	c0 = 1
	goto a8
a9:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c7 <= c8 {
		da = c8
		goto N
	}
	cJ = 1944
	cK = c7
	goto v
A:
	if at == 0 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g8 {
		goto B
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g9
	if g9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	ha = m.G1
	Fn1009(m, ha+7301, cI, ha+2354)
	a = m.M
	au = 0
	av = cF
	Q = cG
	R = cH
	goto d
e:
	if P == 0 {
		goto C
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g6 {
		goto C
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g7
	if g7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	cF = aW
	cG = aX
	cH = aU
	cI = aV
	at = aY
	goto A
i:
	g4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g4 {
		aU = an
		P = ao
		aV = ap
		aW = aq
		aX = ar
		aY = as
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g5
	if g5 != 0 {
		aU = an
		P = ao
		aV = ap
		aW = aq
		aX = ar
		aY = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aU = an
	P = ao
	aV = ap
	aW = aq
	aX = ar
	aY = as
	goto e
f:
	if af == 0 {
		aU = ag
		P = ah
		aV = ai
		aW = aj
		aX = ak
		aY = al
		goto e
	}
	am = af
	an = ag
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	goto i
Q:
	g2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g2 {
		af = bx
		ag = by
		ah = bz
		ai = bA
		aj = bB
		ak = bC
		al = bE
		goto f
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g3
	if g3 != 0 {
		af = bx
		ag = by
		ah = bz
		ai = bA
		aj = bB
		ak = bC
		al = bE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	af = bx
	ag = by
	ah = bz
	ai = bA
	aj = bB
	ak = bC
	al = bE
	goto f
R:
	g0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g0 {
		goto S
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g1
	if g1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
S:
	if cD == 0 {
		af = cx
		ag = cy
		ah = cz
		ai = cA
		aj = cB
		ak = cC
		al = cE
		goto f
	}
	bx = cx
	by = cy
	bz = cz
	bA = cA
	bB = cB
	bC = cC
	bD = cD
	bE = cE
	goto Q
j:
	cx = bo
	bw = bp
	cy = bq
	cz = br
	cA = bs
	cB = bt
	cC = bu
	cD = bv
	cE = 0
	goto R
b:
	gZ = 0
	bo = gZ
	bp = I
	bq = J
	br = gZ
	bs = K
	bt = L
	bu = N
	bv = O
	goto j
T:
	cw = 0
	I = r
	J = cw
	K = gY
	L = d
	N = cw
	O = cw
	goto b
U:
	gY = 1945
	goto T
D:
	i = 1962
	j = u
	k = 0
	l = g
	goto a
k:
	gX = 0
	am = bj
	an = bk
	ao = gX
	ap = bl
	aq = bm
	ar = bn
	as = gX
	goto i
V:
	fs = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[13])))
	cg = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[15])))
	jw = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cg, jw)
	a = m.M
	if aM == 0 {
		goto bi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ft {
		D = aM
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ft + 1
	D = aM
W:
	jA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jB = m.G32
	if jA == jB {
		goto bj
	}
	fA = b + 172
	aN = D
	ad = 0
	fB = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	p = Fn1001(m, aN, fA, fB)
	a = m.M
	if ad == 0 {
		goto E
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	fE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	if p == 0 {
		goto D
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jC = m.G16
	if fG == jC {
		goto bl
	}
	jD = m.G22
	if fG != jD {
		goto bm
	}
	fH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fH != 2 {
		aO = fH
		goto Y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fJ {
		fK = fI
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fJ + 1
	jE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fK = jE
bn:
	cj = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if fL <= 1073741823 {
		cm = cj
		fS = fL
		fT = bc
		goto Z
	}
	aP = cj
	aQ = bc
aa:
	fU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fU {
		h = aP
		e = aQ
		goto l
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fV
	if fV == 0 {
		f2 = p
		f3 = aP
		f4 = aQ
		goto ab
	}
	h = aP
	e = aQ
l:
	f5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f5 {
		goto ac
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f6
	if f6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	jP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[16])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if f8 == 0 {
		goto bo
	}
	jR = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, e, f7)
	a = m.M
	W = jR
bp:
	if W != 0 {
		goto bq
	}
	i = 1963
	j = h
	k = e
	l = g
	goto a
ad:
	g = fr
	u = d
	goto V
ae:
	bj = T
	bk = fq
	bl = 1949
	bm = d
	bn = 0
	goto k
af:
	i = 1950
	j = d
	k = 0
	l = fp
	goto a
ag:
	fk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fk {
		goto ah
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fl
	if fl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	jp = m.G5
	cf = 0
	fm = 1950
	jq = Fn1263(m)
	a = m.M
	if jq == cf {
		goto br
	}
	cF = d
	cG = cf
	cH = jp
	cI = fm
	at = F
	goto A
ai:
	I = B
	J = o
	K = b2
	L = f
	N = fi
	O = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = f
	au = aL
	av = f
	Q = 0
	R = o
	goto d
bs:
	aI = 0
	q = Fn1176(m, f, aI, aI)
	a = m.M
	if q != 0 {
		goto bt
	}
	i = 1959
	j = f
	k = aI
	l = o
	goto a
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eX {
		goto aj
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eY
	if eY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eZ {
		goto ak
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e0
	if e0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	e1 = 0
	i9 = Fn1254(m, c, o)
	a = m.M
	if i9 != -1 {
		goto bv
	}
	i = 1957
	j = f
	k = e1
	l = o
	goto a
F:
	eW = 0
	bo = b8
	bp = b9
	bq = ca
	br = eW
	bs = cb
	bt = cc
	bu = cd
	bv = eW
	goto j
a3:
	h5 = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < dJ {
		goto bw
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = dJ + 1
bw:
	if c6 == 0 {
		goto bx
	}
	h7 = m.G33
	dM = base.B2i32(d == h7)
by:
	h9 = m.G5
	if dM == 0 {
		fr = h9
		goto ad
	}
	ia = m.G5
	bS = 0
	T = Fn1176(m, d, bS, bS)
	a = m.M
	if T != 0 {
		goto bz
	}
	i = 1949
	j = d
	k = bS
	l = ia
	goto a
a4:
	hL = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	r = hL
	goto a5
a6:
	dd = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[13])))
	bO = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[17])))
	hN = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bO, hN)
	a = m.M
	if ay == 0 {
		goto bA
	}
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		y = ay
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = de + 1
	y = ay
al:
	hR = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[18])))
	hS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if di == 0 {
		goto bB
	}
	hT = m.T0[di].(func(*base.Module, int32, int32) int32)(m, y, dh)
	a = m.M
	z = hT
bC:
	bP = 1945
	if z != 0 {
		goto bD
	}
	a3 = 0
	bo = a3
	bp = r
	bq = a3
	br = y
	bs = bP
	bt = d
	bu = a3
	bv = a3
	goto j
bA:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bE
	}
	hO = m.G8
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, df, hP)
	a = m.M
	if hQ == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dg = Fn1012(m, bO)
	a = m.M
	if dg == 0 {
		goto U
	}
	y = dg
	goto al
bB:
	hU = m.Env.PyObject_GetAttr(m, y, dh)
	a = m.M
	z = hU
	goto bC
bD:
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	hV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hW = m.G32
	if hV == hW {
		goto bF
	}
	dp = b + 172
	az = z
	aa = 0
	dq = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hY
	v = Fn1001(m, az, dp, dq)
	a = m.M
	if aa == 0 {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	if v == 0 {
		gY = bP
		goto T
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = m.G22
	if hZ != h0 {
		goto bH
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dv <= a4 {
		goto ao
	}
	if a4 <= dv>>1 {
		goto ao
	}
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dw + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a4 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(h1+a4<<2))) = v
n:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a6 != 0 {
		goto bJ
	}
	cJ = 1947
	cK = 0
	goto v
bF:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dl + 1
bK:
	dm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dm + 1
bL:
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	dp = b + 168
	az = bQ
	aa = bR
	dq = 2
	goto bG
bM:
	dA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto n
as:
	b8 = v
	b9 = r
	ca = dz
	cb = bP
	cc = d
	cd = 0
	goto F
bH:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	dy = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, h4, b+168, int32(-2147483646), dy)
	a = m.M
	if a5 != 0 {
		goto bM
	}
	dz = dy
	goto as
ao:
	dx = 0
	h2 = m.Env.PyList_Append(m, r, v)
	a = m.M
	if h2 < dx {
		dz = dx
		goto as
	}
	goto n
bJ:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = c
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = d
	dI = 0
	au = a6
	av = d
	Q = dI
	R = dI
	goto d
bx:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	h8 = m.G5
	if dK <= dL {
		dM = dL
		goto by
	}
	i = 1949
	j = d
	k = dK
	l = h8
	goto a
bz:
	dN = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[13])))
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[21])))
	ic = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bT, ic)
	a = m.M
	if aA == 0 {
		goto bP
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		U = aA
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dO + 1
	U = aA
at:
	dR = 0
	dS = m.Env.PySequence_Contains(m, U, T)
	a = m.M
	ij = m.G5
	if dR <= dS {
		goto bQ
	}
	b8 = T
	b9 = U
	ca = ij
	cb = 1949
	cc = d
	cd = dR
	goto F
bP:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bR
	}
	id = m.G8
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.G5
	ih = m.Env.PyErr_GivenExceptionMatches(m, dP, ie)
	a = m.M
	if ih == 0 {
		fq = ig
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	ii = m.G5
	dQ = Fn1012(m, bT)
	a = m.M
	if dQ == 0 {
		fq = ii
		goto ae
	}
	U = dQ
	goto at
bQ:
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	ik = m.G5
	if dS != 1 {
		fr = ik
		goto ad
	}
	dX = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[13])))
	bU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[22])))
	im = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, il, bU, im)
	a = m.M
	if aB == 0 {
		goto bS
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		A = aB
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dY + 1
	A = aB
aw:
	is = *(*int32)(unsafe.Add(a, uint32(A)+4))
	it = m.G32
	if is == it {
		goto bT
	}
	aC = A
	d5 = b + 172
	ab = 0
	d6 = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	n = Fn1001(m, aC, d5, d6)
	a = m.M
	if ab == 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d7 {
		goto H
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d8
	if d8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		goto ax
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	iu = m.G5
	eb = 0
	if n != 0 {
		goto bV
	}
	i = 1950
	j = d
	k = eb
	l = iu
	goto a
bS:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bW
	}
	in = m.G8
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.G5
	iq = m.Env.PyErr_GivenExceptionMatches(m, dZ, io)
	a = m.M
	if iq == 0 {
		fp = ip
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ir = m.G5
	d0 = Fn1012(m, bU)
	a = m.M
	if d0 == 0 {
		fp = ir
		goto af
	}
	A = d0
	goto aw
bT:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d1 + 1
bX:
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d2 + 1
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	aC = bV
	d5 = b + 168
	ab = bW
	d6 = 2
	goto bU
bV:
	ec = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iv = m.G16
	if ec == iv {
		goto bZ
	}
	iw = m.G22
	if ec != iw {
		goto b0
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ed != 2 {
		aD = ed
		goto az
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ef {
		eg = ee
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ef + 1
	ix = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eg = ix
b1:
	bX = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if eh <= 1073741823 {
		ep = eh
		eq = a7
		b0 = bX
		goto aA
	}
	aE = a7
	aF = bX
aB:
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		o = aE
		f = aF
		goto o
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es == 0 {
		ez = n
		eA = aE
		eB = aF
		goto aC
	}
	o = aE
	f = aF
o:
	iN = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < eC {
		goto aD
	}
	iO = m.G5
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = eD
	if eD != 0 {
		goto aD
	}
	iP = m.G5
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
aD:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	iQ = m.G33
	if f == iQ {
		goto aF
	}
	iR = m.G34
	if f == iR {
		goto aF
	}
	iS = m.G5
	if f != iS {
		goto b2
	}
aF:
	iT = m.G33
	eH = base.B2i32(f == iT)
b3:
	if eH != 0 {
		goto bs
	}
	iU = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[8])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eJ == 0 {
		goto b4
	}
	iW = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	B = iW
b5:
	if B != 0 {
		goto b6
	}
	i = 1955
	j = f
	k = eb
	l = o
	goto a
aC:
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	o = eA
	f = eB
	goto o
b0:
	iI = m.G5
	s = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if s != 0 {
		goto b7
	}
	et = 0
	I = n
	J = iI
	K = 1950
	L = d
	N = et
	O = et
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b0))) = ep + 1
	aE = eq
	aF = b0
	goto aB
b8:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	en = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < en {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = en + 1
b9:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741824 <= eo {
		aE = a8
		aF = bZ
		goto aB
	}
	ep = eo
	eq = a8
	b0 = bZ
	goto aA
az:
	if aD < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	iy = m.G1
	iz = m.G39
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+98481, b+64)
	a = m.M
	ej = 0
	iC = m.G5
	I = n
	J = iC
	K = 1950
	L = d
	N = ej
	O = ej
	goto b
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ei == 2 {
		goto b8
	}
	aD = ei
	goto az
ca:
	bY = 0
	ek = 1950
	iD = m.G5
	if !(bY <= aD) {
		I = n
		J = iD
		K = ek
		L = d
		N = bY
		O = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	el = m.G1
	if aD == 1 {
		goto cb
	}
	em = 26280
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el + em
	iE = m.G39
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_Format(m, iF, el+49410, b+80)
	a = m.M
	iH = m.G5
	I = n
	J = iH
	K = ek
	L = d
	N = bY
	O = 0
	goto b
cb:
	em = 99017
	goto cc
b7:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto aG
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(iJ)+112))
	F = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if F == 0 {
		fj = 0
		goto ag
	}
	aG = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aG == 0 {
		fj = 1
		goto ag
	}
	ew = 0
	iK = m.T0[b1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn1266(m, iK, 2)
	a = m.M
	iM = m.G5
	if !(ew <= iL) {
		bx = aG
		by = iM
		bz = ew
		bA = 1950
		bB = d
		bC = 0
		bD = s
		bE = F
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		o = F
		f = aG
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ey
	if ey != 0 {
		o = F
		f = aG
		goto o
	}
	ez = s
	eA = F
	eB = aG
	goto aC
b2:
	eG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eG {
		eH = eG
		goto b3
	}
	i = 1951
	j = f
	k = 0
	l = o
	goto a
b4:
	iX = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	B = iX
	goto b5
b6:
	b2 = 1955
	b3 = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[17])))
	G = Fn998(m, iZ)
	a = m.M
	if G == b3 {
		fi = b3
		goto ai
	}
	i0 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[18])))
	i1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if eL == 0 {
		goto cd
	}
	i2 = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, G, eK)
	a = m.M
	C = i2
ce:
	if C == 0 {
		I = B
		J = o
		K = b2
		L = f
		N = b3
		O = G
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eM {
		goto aH
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eN
	if eN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i5 = m.G32
	if i4 == i5 {
		goto cf
	}
	eS = b + 172
	aH = C
	b6 = 0
	eT = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i7
	ac = Fn1001(m, aH, eS, eT)
	a = m.M
	Fn975(m, b6)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto aI
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	b7 = 0
	if ac == b7 {
		fi = b7
		goto ai
	}
	i8 = Fn1254(m, B, ac)
	a = m.M
	if i8 != -1 {
		goto bu
	}
	b8 = ac
	b9 = B
	ca = o
	cb = b2
	cc = f
	cd = b7
	goto F
cd:
	i3 = m.Env.PyObject_GetAttr(m, G, eK)
	a = m.M
	C = i3
	goto ce
cf:
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eO {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eO + 1
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eP {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eP + 1
ci:
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto aJ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	eS = b + 168
	aH = b4
	b6 = b5
	eT = 2
	goto cg
bv:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a9 == 0 {
		i = 1958
		j = f
		k = e1
		l = o
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e3 {
		aL = a9
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e3 + 1
	aL = a9
	goto m
bt:
	ja = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[24])))
	if q != e4 {
		goto ck
	}
	ba = 1
I:
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aK:
	if ba == 0 {
		g = o
		u = f
		goto V
	}
	jo = Fn1254(m, c, o)
	a = m.M
	if jo != -1 {
		goto cl
	}
	i = 1960
	j = f
	k = aI
	l = o
	goto a
ck:
	jb = m.G5
	if q == jb {
		ba = 0
		goto I
	}
	jc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jd = m.G15
	if jc != jd {
		goto cm
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if je != 1 {
		goto cn
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ce = aJ & 32
	e5 = int32(uint32(aJ)>>2) & 7
	if e5 == 1 {
		goto co
	}
	if e5 != 2 {
		goto cp
	}
	if ce == 0 {
		goto cq
	}
	if aJ&64 != 0 {
		goto cr
	}
	e6 = 28
cs:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(q+e6))))
	aK = jf
p:
	if aK == 59 {
		fa = 2
		goto ct
	}
cn:
	fa = 3
ct:
	ba = base.B2i32(2 == fa)
	goto I
cm:
	fb = 0
	jn = m.Env.PyObject_RichCompare(m, q, e4, int32(2))
	a = m.M
	fc = Fn1191(m, jn)
	a = m.M
	if fb <= fc {
		ba = fc
		goto I
	}
	fd = 0
	af = q
	ag = o
	ah = fd
	ai = 1959
	aj = f
	ak = fd
	al = fb
	goto f
cp:
	if ce == 0 {
		goto cu
	}
	if aJ&64 != 0 {
		goto cv
	}
	e8 = 28
cw:
	e9 = q + e8
cx:
	jm = *(*int32)(unsafe.Add(a, uint32(e9)))
	aK = jm
	goto p
cq:
	jj = *(*int32)(unsafe.Add(a, uint32(q)+28))
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(jj))))
	aK = jk
	goto p
co:
	if ce == 0 {
		goto cy
	}
	if aJ&64 != 0 {
		goto cz
	}
	e7 = 28
cA:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(q+e7))))
	aK = jg
	goto p
cr:
	e6 = 20
	goto cs
cy:
	jh = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	aK = ji
	goto p
cz:
	e7 = 20
	goto cA
cu:
	jl = *(*int32)(unsafe.Add(a, uint32(q)+28))
	e9 = jl
	goto cx
cv:
	e8 = 20
	goto cw
cl:
	bb = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bb == 0 {
		i = 1961
		j = f
		k = aI
		l = o
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fg + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fh {
		aL = bb
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fh + 1
	aL = bb
	goto m
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj
	fn = m.G1
	if F != 0 {
		goto cC
	}
	fo = 26280
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn + fo
	jr = m.G39
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, fn+49410, b+96)
	a = m.M
	ju = m.G5
	cF = d
	cG = cf
	cH = ju
	cI = fm
	at = F
	goto A
cC:
	fo = 99017
	goto cD
bi:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cE
	}
	jx = m.G8
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fu, jy)
	a = m.M
	if jz == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fv = Fn1012(m, cg)
	a = m.M
	if fv == 0 {
		goto D
	}
	D = fv
	goto W
bj:
	ch = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fw {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fw + 1
cF:
	fx = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fx {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fx + 1
cG:
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto aL
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fz
	if fz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	fA = b + 168
	aN = ch
	ad = ci
	fB = 2
	goto bk
aM:
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto aN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	ks = Fn1263(m)
	a = m.M
	if ks != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gS
	gV = m.G1
	if V != 0 {
		goto cI
	}
	gW = 26280
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gV + gW
	kt = m.G39
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, gV+49410, b+48)
	a = m.M
cH:
	aU = g
	P = V
	aV = 1962
	aW = u
	aX = 0
	aY = 0
	goto e
ab:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	h = f3
	e = f4
	goto l
cK:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto aO
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	jM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(jM)+112))
	V = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if V != 0 {
		goto cL
	}
	gS = 0
	goto aM
aP:
	bj = p
	bk = g
	bl = 1962
	bm = u
	bn = 0
	goto k
bm:
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto cK
	}
	goto aP
Z:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fS + 1
	aP = cm
	aQ = fT
	goto aa
cM:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fQ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fQ + 1
cN:
	cl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fR {
		aP = cl
		aQ = bd
		goto aa
	}
	cm = cl
	fS = fR
	fT = bd
	goto Z
Y:
	if aO < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	jF = m.G1
	jG = m.G39
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_Format(m, jH, jF+98481, b+16)
	a = m.M
	goto aP
bl:
	fM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fM == 2 {
		goto cM
	}
	aO = fM
	goto Y
cO:
	ck = 0
	fN = 1962
	if aO < ck {
		bj = p
		bk = g
		bl = fN
		bm = u
		bn = ck
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	fO = m.G1
	if aO == 1 {
		goto cP
	}
	fP = 26280
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fO + fP
	jJ = m.G39
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_Format(m, jK, fO+49410, b+32)
	a = m.M
	bj = p
	bk = g
	bl = fN
	bm = u
	bn = ck
	goto k
cP:
	fP = 99017
	goto cQ
cL:
	aR = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aR == 0 {
		gS = 1
		goto aM
	}
	fY = 0
	jN = m.T0[cn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	jO = Fn1266(m, jN, 2)
	a = m.M
	if !(fY <= jO) {
		fZ = 0
		cx = fZ
		bw = aR
		cy = g
		cz = V
		cA = 1962
		cB = u
		cC = fY
		cD = fZ
		cE = t
		goto R
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		h = aR
		e = V
		goto l
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		h = aR
		e = V
		goto l
	}
	f2 = t
	f3 = aR
	f4 = V
	goto ab
bo:
	jS = m.Env.PyObject_GetAttr(m, e, f7)
	a = m.M
	W = jS
	goto bp
bq:
	f9 = m.Env.PyObject_Size(m, W)
	a = m.M
	if f9 != -1 {
		goto cR
	}
	ct = W
	cu = 0
	cv = 1963
aQ:
	am = ct
	an = g
	ao = cu
	ap = cv
	aq = h
	ar = e
	as = 0
	goto i
cR:
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aR:
	if f9 != 0 {
		goto cS
	}
	jT = m.G5
	if g == jT {
		goto aS
	}
	jU = Fn1254(m, c, g)
	a = m.M
	if jU != -1 {
		goto aS
	}
	i = 1965
	j = h
	k = e
	l = g
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = h
	au = aT
	av = h
	Q = e
	R = g
	goto d
cS:
	kc = m.G5
	if g == kc {
		goto r
	}
	X = m.Env.PyList_New(m, int32(1))
	a = m.M
	if X != 0 {
		goto cT
	}
	i = 1971
	j = h
	k = e
	l = g
	goto a
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gc + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	be = m.Env.PyObject_VectorcallMethod(m, jW, b+168, int32(-2147483646), int32(0))
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto aT
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ge
	if ge != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	if be == 0 {
		i = 1966
		j = h
		k = e
		l = g
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aU:
	jX = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[8])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if gi == 0 {
		goto cV
	}
	jZ = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, c, gh)
	a = m.M
	w = jZ
cW:
	if w != 0 {
		goto cX
	}
	i = 1967
	j = h
	k = e
	l = g
	goto a
cV:
	j0 = m.Env.PyObject_GetAttr(m, c, gh)
	a = m.M
	w = j0
	goto cW
cX:
	co = 1967
	cp = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[17])))
	H = Fn998(m, j2)
	a = m.M
	if H == cp {
		ct = w
		cu = cp
		cv = co
		goto aQ
	}
	j3 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[26])))
	j4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if gk == 0 {
		goto cY
	}
	j5 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, H, gj)
	a = m.M
	E = j5
cZ:
	if E != 0 {
		goto c0
	}
	am = w
	an = g
	ao = cp
	ap = co
	aq = h
	ar = e
	as = H
	goto i
cY:
	j6 = m.Env.PyObject_GetAttr(m, H, gj)
	a = m.M
	E = j6
	goto cZ
c0:
	gl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gl {
		goto aV
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gm
	if gm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	j7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j8 = m.G32
	if j7 == j8 {
		goto c1
	}
	gs = b + 172
	cs = 0
	aS = E
	gt = -2147483647
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ka
	ae = Fn1001(m, aS, gs, gt)
	a = m.M
	Fn975(m, cs)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gu {
		goto aW
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gv
	if gv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	if ae != 0 {
		goto c3
	}
	ct = w
	cu = 0
	cv = co
	goto aQ
c1:
	cq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gn {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gn + 1
c4:
	gp = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gp {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gp + 1
c5:
	gq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gq {
		goto aX
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gr
	if gr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	gs = b + 168
	cs = cr
	aS = cq
	gt = 2
	goto c2
c3:
	kb = Fn1254(m, w, ae)
	a = m.M
	if kb == -1 {
		gw = 0
		bo = w
		bp = ae
		bq = g
		br = gw
		bs = 1967
		bt = h
		bu = e
		bv = gw
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		goto aY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gy
	if gy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aY:
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aZ
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aZ:
	bf = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bf == 0 {
		i = 1969
		j = h
		k = e
		l = g
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gB + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = c
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		aT = bf
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
	aT = bf
	goto q
r:
	km = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kn = m.G22
	if km != kn {
		goto c7
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gM <= bg {
		goto a0
	}
	if bg <= gM>>1 {
		goto a0
	}
	gN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gN {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gN + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg + 1
	ko = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ko+bg<<2))) = e
s:
	bi = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bi != 0 {
		goto c9
	}
	i = 1973
	j = h
	k = e
	l = g
	goto a
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gD + 1
da:
	kd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(kd))) = g
	gE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+56))
	if gF == 0 {
		goto db
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	if gG != 0 {
		goto dc
	}
db:
	ke = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ke
	kf = m.G1
	kg = m.G26
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, kf+9702, b)
	a = m.M
	gI = 1971
	gJ = 0
dd:
	I = X
	J = g
	K = gI
	L = h
	N = e
	O = gJ
	goto b
de:
	gK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gK {
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto r
dc:
	gH = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[28])))
	kl = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, e, kk, X)
	a = m.M
	if gH <= kl {
		goto de
	}
	gI = 1971
	gJ = gH
	goto dd
c7:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bh = m.Env.PyObject_VectorcallMethod(m, kr, b+168, int32(-2147483646), int32(0))
	a = m.M
	if bh != 0 {
		goto df
	}
	i = 1972
	j = h
	k = e
	l = g
	goto a
a0:
	kp = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= kp {
		goto s
	}
	i = 1972
	j = h
	k = e
	l = g
	goto a
df:
	gO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gO {
		goto s
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gP
	if gP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto s
c9:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gQ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = c
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gR {
		aT = bi
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gR + 1
	aT = bi
	goto q
cI:
	gW = 99017
	goto cJ
}
func Fn2625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, gQ, b, co, aQ, cp, bx, cq, by, cr, bz, cs, bA, gR, gS, bB int32
	var ct, bC, cu, bD, cv, aR, gT, gU, gV, bE, gW, gX, cw, cx, bF, bG int32
	var gY, bH, bI, ac, ad, gZ, g0, g1, g2, cy, d, S, c, bJ, cz, g3 int32
	var g4, g5, g6, cA, cB, cC, cD, g7, g8, cE, g9, ha, hb, k, cF, cG int32
	var hc, bK, hd, as, cH, cI, he, hf, hg, cJ, B, hh, cK, hi, cL, hj int32
	var hk, t, aS, cM, cN, hl, hm, aT, aU, cO, cP, cQ, cR, ae, at, cS int32
	var cT, bL, u, cU, cV, cW, cX, cY, cZ, hn, ho, c0, aV, c1, hp, c2 int32
	var hq, hr, hs, bM, aW, c3, c4, c5, c6, c7, c8, bN, ht, hu, hv, hw int32
	var c9, aX, da, hx, hy, hz, db, hA, bO, hB, au, dc, dd, hC, hD, hE int32
	var de, bP, hF, hG, df, hH, hI, hJ, bQ, av, hK, bR, T, hL, dg, bS int32
	var dh, bT, di, hM, U, l, n, dj, dk, hN, bU, hO, aw, dl, dm, hP int32
	var hQ, hR, dn, v, hS, do, hT, dp, hU, hV, w, aY, dq, hW, hX, af int32
	var ag, dr, ds, bV, bW, dt, du, G, V, aZ, a0, dv, ah, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, f, dK, hY, hZ, h0 int32
	var dL, a1, dM, dN, dO, ai, a2, dP, dQ, bX, dR, h1, a3, W, H, h2 int32
	var dS, h3, h4, h5, h6, h7, bY, dT, bZ, dU, h8, dV, b0, dW, h9, ia int32
	var b1, b2, dX, ib, dY, ic, id, ie, e, a4, dZ, ig, b3, ih, ax, d0 int32
	var d1, ii, ij, ik, d2, C, il, d3, im, d4, in, io, D, d5, d6, ip int32
	var iq, ay, az, d7, d8, b4, b5, d9, ea, I, X, a5, a6, ir, is, eb int32
	var o, ec, ed, ee, ef, it, iu, eg, a7, eh, iv, ei, iw, ix, iy, ej int32
	var a8, ek, el, em, en, eo, ep, a9, iz, iA, iB, iC, eq, iD, b6, iE int32
	var aA, er, es, iF, iG, iH, et, E, iI, eu, iJ, ev, iK, iL, F, b7 int32
	var ew, ex, iM, iN, aB, aC, ey, ez, b8, b9, eA, eB, J, Y, ba, bb int32
	var ca, aj, eC, eD, eE, eF, eG, eH, iO, iP, iQ, eI, eJ, eK, iR, eL int32
	var iS, cb, eM, eN, cc, eO, eP, cd, eQ, eR, eS, bc, eT, eU, eV, eW int32
	var eX, iT, eY, iU, eZ, iV, iW, e0, e1, iX, ce, iY, aD, e2, e3, iZ int32
	var i0, i1, e4, cf, e5, e6, Z, i2, e7, i3, e8, i4, i5, x, e9, fa int32
	var fb, i6, i7, fc, i8, i9, ja, bd, jb, jc, be, cg, fd, fe, ff, fg int32
	var aE, fh, fi, fj, fk, jd, bf, fl, fm, ch, fn, fo, fp, fq, fr, aF int32
	var fs, je, jf, jg, ft, fu, fv, fw, jh, ji, fx, jj, jk, jl, aa, fy int32
	var fz, jm, jn, ak, fA, fB, fC, fD, fE, fF, fG, fH, fI, jo, jp, jq int32
	var fJ, fK, fL, fM, fN, fO, ci, fP, fQ, aG, aH, aI, aJ, fR, al, am int32
	var an, ao, ap, fS, bg, fT, fU, fV, fW, fX, fY, ab, jr, fZ, js, f0 int32
	var jt, ju, y, cj, f1, f2, jv, jw, bh, ck, f3, f4, f5, f6, aq, f7 int32
	var aK, f8, cl, ar, f9, ga, gb, gc, cm, gd, jx, jy, jz, ge, gf, gg int32
	var gh, gi, g, h, i, gj, aL, aM, gk, bi, bj, bk, bl, bm, gl, gm int32
	var K, L, N, O, P, bn, gn, gp, p, Q, z, q, r, R, bo, gq int32
	var gr, gs, gt, bp, gu, gv, gw, gx, gy, gz, gA, s, A, j, gB, gC int32
	var bq, gD, gE, br, gF, gG, bs, gH, gI, aN, bt, jA, jB, jC, bu, gJ int32
	var gK, bv, gL, gM, bw, gN, gO, gP, aO, aP int32
	var jD, jE int64
	_, _ = gV, jC
	cn = 0
	gQ = m.G0
	b = gQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	co = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	if l3 == cn {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto j
	}
	if aQ == 0 {
		goto U
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 57265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 26280
	gT = m.G26
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aR+98397, b)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bv == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bw == 0 {
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gN {
		goto t
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO
	if gO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	gP = m.G1
	Fn2491(m, gP+57093, 290, gP+843)
	a = m.M
	aO = 0
	aP = b
l:
	m.G0 = aP + 112
	return aO
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bu == 0 {
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gJ {
		goto k
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gK
	if gK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 57265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 26280
	jA = m.G26
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, bt+98397, b+32)
	a = m.M
	goto j
aW:
	aN = ad + 2
	goto e
aX:
	aN = ad + 3
	goto e
aY:
	aN = l2 + bG
	goto e
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
aZ:
	g3 = m.G33
	if c == g3 {
		goto X
	}
	g4 = m.G34
	if c == g4 {
		goto X
	}
	g5 = m.G5
	if c != g5 {
		goto a0
	}
X:
	g6 = m.G33
	cC = base.B2i32(c == g6)
a1:
	if cC != 0 {
		goto a2
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = m.G23
	g8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[31])))
	if cD == g7 {
		goto a3
	}
	g9 = m.G18
	if cD != g9 {
		goto a4
	}
a3:
	ha = Fn2616(m, d, cE)
	a = m.M
	k = ha
a5:
	if k != 0 {
		goto a6
	}
	g = 0
	h = c
	i = 293
a:
	gj = 0
	K = g
	L = h
	N = gj
	O = gj
	P = i
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn == 0 {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gn {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gp
	if gp != 0 {
		p = K
		Q = L
		z = b
		q = N
		r = O
		R = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	p = K
	Q = L
	z = b
	q = N
	r = O
	R = P
c:
	bo = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if bo == 0 {
		goto u
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gq {
		goto u
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gr
	if gr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bp = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if bp == 0 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gu {
		goto w
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gv
	if gv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		goto x
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if q == 0 {
		goto y
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	gA = m.G1
	Fn2491(m, gA+57093, R, gA+843)
	a = m.M
	s = 0
	A = Q
	j = z
d:
	gB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gB {
		goto Y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gC
	if gC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if bq == 0 {
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gD {
		goto z
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gE
	if gE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if br == 0 {
		goto A
	}
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		goto A
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if bs == 0 {
		aO = s
		aP = j
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gH {
		aO = s
		aP = j
		goto l
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gI
	if gI != 0 {
		aO = s
		aP = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aO = s
	aP = j
	goto l
Z:
	cw = 3
	cx = l2 & cw
	if cx == cw {
		bI = l2
		goto a7
	}
	bF = b + 88 + l2<<2
	bG = 0
a8:
	gY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gY == 0 {
		goto aY
	}
	bH = bG + 1
	if cx^bH != 3 {
		bF = bF + 4
		bG = bH
		goto a8
	}
	bI = l2 + bH
a7:
	if uint32(l2) < 3 {
		goto m
	}
	ac = b + 88 + bI<<2
	ad = bI
a9:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gZ == 0 {
		aN = ad
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if g0 != 0 {
		goto ba
	}
	aN = ad + 1
	goto e
aT:
	bE = 0
	gW = m.G1
	gX = Fn2580(m, l3, cp, b+64, bE, b+88, l2, aQ, gW+57265, bE)
	a = m.M
	if gX < bE {
		goto j
	}
	goto Z
U:
	if l2 != 3 {
		goto aV
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ct {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ct + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cu {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cu + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cv + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	goto m
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cs {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cs + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = 0
	gR = m.G1
	gS = Fn2580(m, l3, cp, b+64, bA, b+88, l2, aQ, gR+57265, bA)
	a = m.M
	if gS < bA {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto Z
W:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cr {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cr + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	goto V
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cq + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	goto W
ba:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if g1 == 0 {
		goto aW
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if g2 == 0 {
		goto aX
	}
	cy = ad + 4
	if cy != 3 {
		ac = ac + 16
		ad = cy
		goto a9
	}
	goto m
aa:
	gl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gl {
		K = bi
		L = c
		N = bk
		O = bl
		P = bm
		goto n
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gm
	if gm != 0 {
		K = bi
		L = c
		N = bk
		O = bl
		P = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	K = bi
	L = c
	N = bk
	O = bl
	P = bm
	goto n
f:
	gk = 0
	bi = aL
	bj = k
	bk = gk
	bl = gk
	bm = aM
	goto aa
ab:
	aL = 0
	aM = 293
	goto f
a0:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cA <= cB {
		cC = cB
		goto a1
	}
	g = cA
	h = c
	i = 292
	goto a
ac:
	jr = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[32])))
	js = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if f0 == 0 {
		goto bh
	}
	jt = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, ab, fZ)
	a = m.M
	y = jt
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	cj = 296
	if y == 0 {
		g = aX
		h = c
		i = cj
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f1 {
		goto ad
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f2
	if f2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jw = m.G32
	if jv == jw {
		goto bj
	}
	aq = 0
	f7 = b + 68
	aK = y
	f8 = -2147483648
bk:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = Fn2482(m, aK, f7, f8, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	if aq == cl {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	gb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gb {
		goto ae
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gc
	if gc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	if ar == cm {
		g = cm
		h = c
		i = cj
		goto a
	}
	gd = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[33])))
	jz = m.Env.PyObject_SetItem(m, d, jy, ar)
	a = m.M
	if jz < gd {
		g = gd
		h = c
		i = cj
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gg = m.G5
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < gh {
		s = gg
		A = c
		j = b
		goto d
	}
	gi = m.G5
	*(*int32)(unsafe.Add(a, uint32(gi))) = gh + 1
	s = gi
	A = c
	j = b
	goto d
a2:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bl
	}
	f = c
o:
	dK = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[34])))
	h0 = m.Env.PyObject_SetItem(m, d, hZ, f)
	a = m.M
	if dK <= h0 {
		goto bm
	}
	g = dK
	h = f
	i = 307
	goto a
a4:
	hb = m.Env.PyObject_GetItem(m, d, cE)
	a = m.M
	k = hb
	goto a5
a6:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[35])))
	bK = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[36])))
	hd = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bK, hd)
	a = m.M
	if as == cF {
		goto bn
	}
	cH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cH {
		B = as
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cH + 1
	B = as
ag:
	hh = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[37])))
	hi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if cL == 0 {
		goto bo
	}
	hj = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, B, cK)
	a = m.M
	t = hj
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	aS = 293
	if t == 0 {
		aL = B
		aM = aS
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	hl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hm = m.G32
	if hl == hm {
		goto bq
	}
	ae = 0
	at = t
	cS = b + 68
	cT = -2147483648
br:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	u = Fn2482(m, at, cS, cT, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if ae == bL {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	if u == cZ {
		aL = cW
		aM = aS
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ho = m.G22
	if hn != ho {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c0 <= aV {
		goto aj
	}
	if aV <= c0>>1 {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aV + 1
	hp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(hp+aV<<2))) = u
p:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[34])))
	hv = m.G5
	hw = m.Env.PyObject_SetItem(m, d, hu, hv)
	a = m.M
	if bN <= hw {
		goto bu
	}
	c9 = 0
	p = c9
	Q = c
	z = b
	q = bN
	r = c9
	R = 294
	goto c
bn:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bv
	}
	he = m.G8
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, cI, hf)
	a = m.M
	if hg == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cJ = Fn2498(m, bK)
	a = m.M
	if cJ == 0 {
		goto ab
	}
	B = cJ
	goto ag
bo:
	hk = m.Env.PyObject_GetAttr(m, B, cK)
	a = m.M
	t = hk
	goto bp
bq:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cO {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cO + 1
bw:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cP + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto am
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	if cR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	ae = aT
	at = aU
	cS = b + 64
	cT = 1
	goto br
bs:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bM = 0
	aW = m.Env.PyObject_VectorcallMethod(m, hs, b+64, int32(-2147483646), bM)
	a = m.M
	if aW == bM {
		aL = bM
		aM = aS
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto p
aj:
	c2 = 0
	hq = m.Env.PyList_Append(m, k, u)
	a = m.M
	if hq < c2 {
		aL = c2
		aM = aS
		goto f
	}
	goto p
bu:
	aX = 0
	da = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[39])))
	hy = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[40])))
	hz = m.Env.PyObject_SetItem(m, d, hx, hy)
	a = m.M
	if !(aX <= hz) {
		g = aX
		h = c
		i = 295
		goto a
	}
	db = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[35])))
	bO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[41])))
	hB = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bO, hB)
	a = m.M
	if au == 0 {
		goto by
	}
	dc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	ab = au
	goto ac
by:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto an
	}
	hC = m.G8
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dd, hD)
	a = m.M
	if hE != 0 {
		goto bA
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	g = de
	h = c
	i = 296
	goto a
an:
	bP = Fn2498(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	if bP != 0 {
		ab = bP
		goto ac
	}
	g = aX
	h = c
	i = 296
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
g:
	fS = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = U
	if bg == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if l == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fX {
		goto F
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fY
	if fY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if am == 0 {
		K = al
		L = c
		N = an
		O = ao
		P = ap
		goto n
	}
	bi = al
	bj = am
	bk = an
	bl = ao
	bm = ap
	goto aa
h:
	fR = 0
	al = fR
	am = fR
	an = aH
	ao = aI
	ap = aJ
	goto g
i:
	aH = ai
	aI = 0
	aJ = aG
	goto h
ao:
	al = 0
	am = e
	an = fP
	ao = fQ
	ap = a4
	goto g
G:
	fP = ci
	fQ = 0
	goto ao
ap:
	aH = 0
	aI = a9
	aJ = 305
	goto h
bm:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	e1 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[35])))
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[42])))
	iY = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iX, ce, iY)
	a = m.M
	if aD == e0 {
		goto bB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e2 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	Z = aD
bD:
	i2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[43])))
	i3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if e8 == 0 {
		goto bE
	}
	i4 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, Z, e7)
	a = m.M
	x = i4
bF:
	if x != 0 {
		goto bG
	}
	g = 0
	h = f
	i = 308
	goto a
b:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 == ai {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
H:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	dR = *(*int32)(unsafe.Add(a, uint32(av)+88))
	h1 = m.G39
	a3 = 301
	if dR == bX {
		aG = a3
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h1)))
	if W == H {
		goto I
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(h2)+84))
	if dS&67108864 == 0 {
		goto bH
	}
	h3 = Fn2626(m, W, H)
	a = m.M
	b1 = h3
aq:
	if b1 == 0 {
		aG = a3
		goto i
	}
I:
	b2 = m.G1
	Fn2491(m, b2+57093, 301, b2+843)
	a = m.M
	Fn2613(m, av, b+108, b+100, b+104)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ib = m.G23
	dY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[31])))
	if dX == ib {
		goto bI
	}
	ic = m.G18
	if dX != ic {
		goto bJ
	}
bI:
	id = Fn2616(m, d, dY)
	a = m.M
	e = id
bK:
	a4 = 303
	if e == 0 {
		aG = a4
		goto i
	}
	dZ = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[35])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[36])))
	ih = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ig, b3, ih)
	a = m.M
	if ax == 0 {
		goto bL
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d0 {
		C = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d0 + 1
	C = ax
ar:
	il = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[44])))
	im = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if d4 == 0 {
		goto bM
	}
	in = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, C, d3)
	a = m.M
	D = in
bN:
	if D == 0 {
		fP = ai
		fQ = C
		goto ao
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto as
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	ip = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iq = m.G32
	if ip == iq {
		goto bO
	}
	I = 0
	X = D
	a5 = -2147483647
	a6 = bQ
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = is
	eb = 0
	o = Fn2482(m, X, a6, a5, eb)
	a = m.M
	if I == eb {
		goto K
	}
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto K
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if o != 0 {
		goto bP
	}
	ci = 0
	goto G
au:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	goto b
bQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dM {
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dN
	if dN != 0 {
		goto b
	}
	dO = a1
	goto au
bR:
	if 1073741823 < aY {
		goto b
	}
	dL = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL == 0 {
		dO = v
		goto au
	}
	goto b
bl:
	df = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[39])))
	hJ = m.Env.PyObject_SetItem(m, d, hI, c)
	a = m.M
	if !(df <= hJ) {
		g = df
		h = c
		i = 299
		goto a
	}
	bQ = b + 68
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bR = hK
bS:
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	if T == 0 {
		goto bT
	}
	hL = m.G5
	if T != hL {
		goto bU
	}
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dg != 0 {
		bR = dg
		goto bS
	}
	bS = 0
	U = bS
	l = bS
	n = bS
bV:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[35])))
	bU = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[42])))
	hO = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hN, bU, hO)
	a = m.M
	if aw == dj {
		goto bW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		v = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
	v = aw
av:
	hS = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[46])))
	hT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dp == 0 {
		goto bX
	}
	hU = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, v, do)
	a = m.M
	w = hU
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto bR
	}
	if 1073741823 < aY {
		goto aw
	}
	dq = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	hW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hX = m.G32
	if hW == hX {
		goto bZ
	}
	G = 0
	V = w
	aZ = bQ
	a0 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	dv = 0
	ah = Fn2482(m, V, aZ, a0, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if G == dv {
		goto M
	}
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ax
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if ah == dA {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	if l == dD {
		goto N
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if U == 0 {
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if n == 0 {
		f = ah
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		f = ah
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		f = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = ah
	goto o
bU:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dh + 1
b0:
	bT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < di {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = di + 1
b1:
	hM = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = bT
	n = hM
	goto bV
bW:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto b2
	}
	hP = m.G8
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, dm, hQ)
	a = m.M
	if hR == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dn = Fn2498(m, bU)
	a = m.M
	if dn == 0 {
		goto b
	}
	v = dn
	goto av
bX:
	hV = m.Env.PyObject_GetAttr(m, v, do)
	a = m.M
	w = hV
	goto bY
bZ:
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dr + 1
b3:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ds {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ds + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	bV = 2
	bW = b + 64
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		G = af
		V = ag
		aZ = bW
		a0 = bV
		goto L
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		G = af
		V = ag
		aZ = bW
		a0 = bV
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = af
	V = ag
	aZ = bW
	a0 = bV
	goto L
bH:
	h4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+84))
	if -1 < h5 {
		goto q
	}
	if -1 < dS {
		goto q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if h6&1073741824 == 0 {
		goto q
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if h7&64 == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if bY == 0 {
		goto b5
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if dT < 1 {
		aG = a3
		goto i
	}
	bZ = bY + 16
	dU = dT
b6:
	h8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if h8 == H {
		goto I
	}
	dV = dU + -1
	if dV == 0 {
		aG = a3
		goto i
	}
	bZ = bZ + 4
	dU = dV
	goto b6
q:
	ia = m.Env.PyErr_GivenExceptionMatches(m, W, H)
	a = m.M
	b1 = ia
	goto aq
b5:
	b0 = W
b7:
	if b0 == 0 {
		goto b8
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b0)+128))
	if dW != H {
		b0 = dW
		goto b7
	}
	goto I
b8:
	h9 = m.G30
	b1 = base.B2i32(H == h9)
	goto aq
bJ:
	ie = m.Env.PyObject_GetItem(m, d, dY)
	a = m.M
	e = ie
	goto bK
bL:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto b9
	}
	ii = m.G8
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, d1, ij)
	a = m.M
	if ik == 0 {
		ci = ai
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	d2 = Fn2498(m, b3)
	a = m.M
	if d2 == 0 {
		ci = ai
		goto G
	}
	C = d2
	goto ar
bM:
	io = m.Env.PyObject_GetAttr(m, C, d3)
	a = m.M
	D = io
	goto bN
bO:
	ay = *(*int32)(unsafe.Add(a, uint32(D)+8))
	az = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
ca:
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8 + 1
cb:
	b4 = 2
	b5 = b + 64
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d9 {
		I = az
		X = ay
		a5 = b4
		a6 = b5
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ea
	if ea != 0 {
		I = az
		X = ay
		a5 = b4
		a6 = b5
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	I = az
	X = ay
	a5 = b4
	a6 = b5
	goto J
bP:
	it = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iu = m.G22
	if it != iu {
		goto cc
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eg <= a7 {
		goto az
	}
	if a7 <= eg>>1 {
		goto az
	}
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eh + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7 + 1
	iv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+a7<<2))) = o
r:
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	a9 = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[34])))
	iB = m.G5
	iC = m.Env.PyObject_SetItem(m, d, iA, iB)
	a = m.M
	if a9 <= iC {
		goto ce
	}
	aH = 0
	aI = a9
	aJ = 304
	goto h
cc:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ej = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, iy, b+64, int32(-2147483646), ej)
	a = m.M
	if a8 != 0 {
		goto cf
	}
	al = o
	am = e
	an = ej
	ao = 0
	ap = a4
	goto g
az:
	ei = 0
	iw = m.Env.PyList_Append(m, e, o)
	a = m.M
	if ei <= iw {
		goto r
	}
	al = o
	am = e
	an = ei
	ao = 0
	ap = a4
	goto g
cf:
	ek = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto r
ce:
	eq = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[35])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[41])))
	iE = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b6, iE)
	a = m.M
	if aA == 0 {
		goto cg
	}
	er = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < er {
		E = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = er + 1
	E = aA
aC:
	iI = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[32])))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ev == 0 {
		goto ch
	}
	iK = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, E, eu)
	a = m.M
	F = iK
ci:
	b7 = 305
	if F == 0 {
		aH = E
		aI = a9
		aJ = b7
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iN = m.G32
	if iM == iN {
		goto cj
	}
	J = 0
	Y = F
	ba = -2147483648
	bb = bQ
P:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	aj = Fn2482(m, Y, bb, ba, ca)
	a = m.M
	if J == ca {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	eE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	if aj != 0 {
		goto ck
	}
	eG = 0
	aH = eG
	aI = eG
	aJ = b7
	goto h
cg:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cl
	}
	iF = m.G8
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, es, iG)
	a = m.M
	if iH == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	et = Fn2498(m, b6)
	a = m.M
	if et == 0 {
		goto ap
	}
	E = et
	goto aC
ch:
	iL = m.Env.PyObject_GetAttr(m, E, eu)
	a = m.M
	F = iL
	goto ci
cj:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey + 1
cm:
	ez = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ez {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez + 1
cn:
	b8 = 1
	b9 = b + 64
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		J = aC
		Y = aB
		ba = b8
		bb = b9
		goto P
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eB
	if eB != 0 {
		J = aC
		Y = aB
		ba = b8
		bb = b9
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	J = aC
	Y = aB
	ba = b8
	bb = b9
	goto P
ck:
	eH = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[33])))
	iQ = m.Env.PyObject_SetItem(m, d, iP, aj)
	a = m.M
	if !(eH <= iQ) {
		eI = 0
		al = aj
		am = eI
		an = eH
		ao = eI
		ap = b7
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eJ {
		goto aF
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK
	if eK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	iR = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eL {
		goto co
	}
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS))) = eL + 1
co:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eQ {
		goto aI
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eR
	if eR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = U
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	if bc == eT {
		goto R
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		goto R
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eV
	if eV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	iT = m.G5
	if n == 0 {
		s = iT
		A = c
		j = b
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	iU = m.G5
	if 1073741823 < eY {
		s = iU
		A = c
		j = b
		goto d
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ
	iV = m.G5
	if eZ != 0 {
		s = iV
		A = c
		j = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	iW = m.G5
	s = iW
	A = c
	j = b
	goto d
bB:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aJ
	}
	iZ = m.G8
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, e3, i0)
	a = m.M
	if i1 != 0 {
		goto cp
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e4
	e5 = e4
cq:
	e6 = 0
	p = e6
	Q = f
	z = b
	q = e5
	r = e6
	R = 308
	goto c
aJ:
	cf = Fn2498(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	if cf != 0 {
		Z = cf
		goto bD
	}
	e5 = 0
	goto cq
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bE:
	i5 = m.Env.PyObject_GetAttr(m, Z, e7)
	a = m.M
	x = i5
	goto bF
bG:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e9 {
		goto aK
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa
	if fa != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aK:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i6 = m.G23
	i7 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[34])))
	if fb == i6 {
		goto cr
	}
	i8 = m.G18
	if fb != i8 {
		goto cs
	}
cr:
	i9 = Fn2616(m, d, fc)
	a = m.M
	bd = i9
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if bd != 0 {
		goto cu
	}
	fF = x
	fG = 0
	fH = 308
cv:
	p = fF
	Q = f
	z = b
	q = fG
	r = 0
	R = fH
	goto c
cs:
	ja = m.Env.PyObject_GetItem(m, d, fc)
	a = m.M
	bd = ja
	goto ct
cw:
	fI = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[33])))
	jq = m.Env.PyObject_SetItem(m, d, jp, ak)
	a = m.M
	if fI <= jq {
		goto cx
	}
	g = fI
	h = f
	i = 309
	goto a
cu:
	jb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jc = m.G32
	if jb == jc {
		goto cy
	}
	aE = x
	fh = 0
	fi = b + 68
	fj = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fh
	fk = 0
	jd = Fn2482(m, aE, fi, fj, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jd
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bf == fk {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fn = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	fr = 308
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF != 0 {
		goto cA
	}
	g = 0
	h = f
	i = fr
	goto a
cy:
	be = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
cC:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	aE = cg
	fh = be
	fi = b + 64
	fj = 2
	goto cz
cA:
	fs = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[39])))
	jg = m.Env.PyObject_SetItem(m, d, jf, aF)
	a = m.M
	if !(fs <= jg) {
		g = fs
		h = f
		i = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		goto aO
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu
	if fu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fv + 1
cD:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jh = m.G23
	ji = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[39])))
	if fw == jh {
		goto cE
	}
	jj = m.G18
	if fw != jj {
		goto cF
	}
cE:
	jk = Fn2616(m, d, fx)
	a = m.M
	aa = jk
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	fy = 309
	if aa != 0 {
		goto cH
	}
	fz = 0
	p = S
	Q = f
	z = b
	q = fz
	r = fz
	R = fy
	goto c
cF:
	jl = m.Env.PyObject_GetItem(m, d, fx)
	a = m.M
	aa = jl
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = m.Env.PyObject_VectorcallMethod(m, jn, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fA {
		goto aP
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fB
	if fB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	if ak != 0 {
		goto cw
	}
	fF = fE
	fG = 0
	fH = fy
	goto cv
cx:
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fJ {
		goto aR
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fK
	if fK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < fM {
		fO = fL
		goto cI
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	fO = fN
cI:
	s = fO
	A = f
	j = b
	goto d
bh:
	ju = m.Env.PyObject_GetAttr(m, ab, fZ)
	a = m.M
	y = ju
	goto bi
bj:
	bh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = f3 + 1
cJ:
	f4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f4 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = f4 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	f5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f5 {
		goto aS
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f6
	if f6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	aq = ck
	f7 = b + 64
	aK = bh
	f8 = 1
	goto bk
}
func Fn2937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, hW, v, hX, co, cp, dn, cq, hY, hZ, aO, b1, h0, h1, h2, b2 int32
	var do, K, cr, dp, cs, h3, h4, b3, h5, h6, h7, dq, dr, ds, dt, aP int32
	var h8, h9, ct, aK, du, dv, dw, dx, dy, dz, dA, dB, ia, cu, dC, ib int32
	var ic, dD, bo, Y, b, c, y, j, W, X, n, o, dE, dF, id, ie int32
	var a1, dG, dH, dI, dJ, dK, dL, ig, ih, a2, cv, dM, dN, dO, ii, ij int32
	var ik, il, im, in, io, ip, dP, dQ, dR, dS, iq, a3, p, dT, dU, dV int32
	var dW, ir, is, dX, dY, dZ, d0, d1, d2, it, b4, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, f, bp, b5, bq, cw, br, d, bs, b6, bt, w, bu, iu int32
	var ad, iv, eb, iw, cx, ix, ec, au, iy, iz, iA, iB, iC, b7, ed, ee int32
	var iD, bv, cy, ef, cz, eg, eh, ei, ej, bw, ek, el, cA, cB, cC, iE int32
	var iF, cD, em, iG, iH, bx, iI, iJ, by, en, b8, eo, ep, eq, iK, iL int32
	var k, er, es, et, eu, iM, iN, u, ev, ew, a4, ex, iO, b9, iP, iQ int32
	var iR, ey, iS, ez, eA, iT, iU, iV, iW, eB, eC, iX, eD, eE, iY, eF int32
	var iZ, eG, i0, eH, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, cE, jb int32
	var eI, eJ, jc, eK, eL, jd, je, jf, eM, ca, jg, eN, eO, jh, ji, eP int32
	var jj, jk, jl, eQ, eR, jm, eS, jn, eT, jo, eU, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, ae, jz, cb, cF, eV, af, eW, eX, x, eY, eZ int32
	var e0, e1, jA, jB, jC, e2, e3, e4, e5, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, bz, Z, jL, e6, e7, jM, jN, jO, jP, e8, cc, e9, fa, av, jQ int32
	var fb, fc, aQ, aR, fd, fe, ff, jR, jS, a5, cG, fg, fh, fi, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, fj, j1, j2, j3, fk, bA, aw, bB, cH, fl int32
	var cI, fm, fn, fo, fp, bC, fq, fr, cJ, cK, cL, j4, j5, cM, fs, j6 int32
	var j7, j8, j9, ka, cd, ft, fu, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, fv, fw, kb, a6, a7, fx, kc, kd, ce, fy, fz, fA, fB, fC, fD int32
	var fE, fF, cN, cO, cP, cQ, cR, ke, kf, bN, fG, cf, fH, aS, aL, aT int32
	var aU, aV, aW, aX, aY, aZ, fI, fJ, cg, fK, fL, e, g, i, l, s int32
	var t, r, aa, q, fM, fN, kg, kh, h, fO, fP, fQ, fR, ki, fS, fT int32
	var kj, kk, kl, km, kn, fU, cS, fV, cT, ko, fW, kp, bO, kq, bP, fX int32
	var fY, fZ, f0, kr, ks, kt, ku, kv, f1, cU, kw, ch, kx, bQ, ky, ag int32
	var f2, f3, f4, f5, kz, kA, ah, f6, cV, f7, f8, f9, ga, gb, kB, kC int32
	var a8, gc, cW, gd, ge, gf, kD, kE, ab, gg, gh, gi, kF, kG, a9, cX int32
	var gj, gk, gl, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var gm, gn, kU, ba, ax, gp, cY, kV, cZ, kW, bR, kX, ai, gq, gr, gs int32
	var gt, gu, gv, kY, kZ, bb, gw, c0, gx, gy, gz, k0, k1, k2, k3, k4 int32
	var bS, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, z, gK, gL, k5, k6 int32
	var ay, gM, gN, gO, ci, gP, k7, k8, gQ, gR, gS, gT, gU, cj, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, gV, gW, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aM, gX, gY, gZ, g0, L, N, O, P, Q int32
	var R, S, T, U, V, ac, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, g1, g2, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, g3, g4 int32
	var A, B, C, J, D, E, F, G, H, I, g5, dc, dd, g6, g7, g8 int32
	var g9, ha, de, hb, hc, hd, he, k9, hf, hg, df, hh, hi, hj, dg, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, dh, di, dj int32
	var bT, bU, bV, bW, bX, bY, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, ck, cl, cm, hK, hL, a0, aN, cn, hM, hN, bZ, b0 int32
	var la, lb, lc, hO, hP, ld, le, lf, hQ, hR, lg, lh, hS, hT int64
	var li, bn, lj, lk, hU, dk, ll, hV, dl, lm, ln, lo, lp, lq float64
	_, _, _, _, _, _, _ = h2, h7, i9, jx, kv, kT, k4
	dm = 0
	hW = m.G0
	v = hW - 160
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = dm
	hX = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(hX)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(v)+144)) = la
	if l3 == dm {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto g
	}
	if co == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(v+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = b3 + 46335
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = b3 + 3762
	*(*int32)(unsafe.Add(a, uint32(v)+92)) = b3 + 99017
	h5 = m.G26
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, b3+98397, v+80)
	a = m.M
g:
	dt = m.G1
	Fn2814(m, dt+46321, 73, dt+3024)
	a = m.M
	bZ = 0
	b0 = v
n:
	m.G0 = b0 + 160
	return bZ
o:
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+140))
	if cn == 0 {
		bZ = a0
		b0 = aN
		goto n
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hM {
		bZ = a0
		b0 = aN
		goto n
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hN
	if hN != 0 {
		bZ = a0
		b0 = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bZ = a0
	b0 = aN
	goto n
aa:
	hK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hK {
		a0 = ck
		aN = cm
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hL
	if hL != 0 {
		a0 = ck
		aN = cm
		goto o
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	a0 = ck
	aN = cm
	goto o
ab:
	if bY == 0 {
		goto y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hy {
		goto y
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hz
	if hz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
y:
	if bT == 0 {
		goto z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hA {
		goto z
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hB
	if hB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
z:
	if bU == 0 {
		goto A
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hC {
		goto A
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hD
	if hD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
A:
	if bV == 0 {
		goto B
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hE {
		goto B
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hF
	if hF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
B:
	if bX == 0 {
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hG {
		goto C
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hH
	if hH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hI {
		goto D
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hJ
	if hJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if di == 0 {
		a0 = dh
		aN = dj
		goto o
	}
	ck = dh
	cl = di
	cm = dj
	goto aa
ac:
	dh = hp
	di = hr
	dj = hs
	bT = hq
	bU = hu
	bV = hv
	bW = hw
	bX = hx
	bY = ht
	goto ab
ad:
	if 1073741823 < df {
		goto ae
	}
	ho = df + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ho
	if ho != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ae:
	hp = hf
	hq = hg
	hr = hi
	hs = hh
	ht = hj
	hu = hk
	hv = hl
	hw = hm
	hx = hn
	goto ac
af:
	k9 = *(*int32)(unsafe.Add(a, uint32(de)))
	hf = 0
	hg = g7
	df = k9
	hh = g8
	hi = g9
	hj = ha
	dg = de
	hk = hb
	hl = hc
	hm = hd
	hn = he
	goto ad
E:
	g6 = m.G1
	Fn2814(m, g6+46321, dc, g6+3024)
	a = m.M
	g7 = Y
	g8 = b
	g9 = c
	ha = dd
	de = j
	hb = W
	hc = X
	hd = n
	he = o
	goto af
a:
	g5 = m.G1
	Fn2814(m, g5+46321, J, g5+3024)
	a = m.M
	if D == 0 {
		goto a7
	}
	g7 = C
	g8 = A
	g9 = B
	ha = I
	de = D
	hb = E
	hc = F
	hd = G
	he = H
	goto af
p:
	g3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g3 {
		A = bd
		B = be
		C = bf
		J = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		goto a
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g4
	if g4 != 0 {
		A = bd
		B = be
		C = bf
		J = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	A = bd
	B = be
	C = bf
	J = bg
	D = bh
	E = bi
	F = bj
	G = bk
	H = bl
	I = bm
	goto a
c:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g1 {
		goto ag
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g2
	if g2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ag:
	if aj == 0 {
		A = ak
		B = al
		C = am
		J = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		I = at
		goto a
	}
	bc = aj
	bd = ak
	be = al
	bf = am
	bg = an
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	bl = as
	bm = at
	goto p
a8:
	ia = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[49])))
	dC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dC {
		dD = cu
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dC + 1
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[49])))
	dD = ic
a9:
	bo = 0
	Y = bo
	b = v
	c = ct
	y = dD
	j = dy
	W = bo
	X = bo
	n = bo
	o = bo
F:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	dF = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	a1 = m.Env.PyObject_VectorcallMethod(m, ie, b+144, int32(-2147483645), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto ah
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if a1 != 0 {
		goto bb
	}
	dc = 78
	dd = y
	goto E
ai:
	dB = m.G1
	Fn2814(m, dB+46321, dz, dB+3024)
	a = m.M
	ck = 0
	cl = dA
	cm = v
	goto aa
G:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[50])))
	ct = m.Env.PyUnicode_Concat(m, h9, aP)
	a = m.M
	if ct != 0 {
		goto bc
	}
	aK = 0
	ac = aP
	aj = aK
	ak = v
	al = K
	am = aK
	an = 75
	ao = aK
	ap = aK
	aq = aK
	ar = aK
	as = aK
	at = aK
	goto c
bd:
	ds = m.Env.PyObject_Str(m, K)
	a = m.M
	if ds != 0 {
		aP = ds
		goto G
	}
	dz = 75
	dA = K
	goto ai
be:
	if aO == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
H:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		cs = cr
		goto bf
	}
	dp = cr + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	cs = dp
bf:
	h3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h4 = m.G15
	if h3 != h4 {
		goto bd
	}
	if 1073741823 < cs {
		aP = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
	aP = K
	goto G
Y:
	if l2 != 1 {
		goto a6
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < do {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = do + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = b2
	K = b2
	goto H
Z:
	cq = 0
	hY = m.G1
	hZ = Fn2916(m, l3, l1+l2<<2, v+144, cq, v+140, l2, co, hY+46335, cq)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if hZ < cq {
		goto be
	}
	if l2 != 0 {
		K = aO
		goto H
	}
	if aO != 0 {
		K = aO
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+120)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+112)) = b1 + 46335
	*(*int32)(unsafe.Add(a, uint32(v)+116)) = b1 + 3762
	*(*int32)(unsafe.Add(a, uint32(v)+124)) = b1 + 99017
	h0 = m.G26
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, b1+98397, v+112)
	a = m.M
	goto g
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dn + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = cp
	goto Z
bc:
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dy = m.Env.PyList_New(m, int32(0))
	a = m.M
	if dy != 0 {
		goto a8
	}
	dz = 76
	dA = ct
	goto ai
b:
	A = L
	B = N
	C = P
	J = Q
	D = R
	E = S
	F = T
	G = U
	H = O
	I = V
	goto a
h:
	gX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gX {
		goto al
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gY
	if gY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
al:
	if az == 0 {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gZ {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g0
	if g0 != 0 {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	L = aA
	N = aB
	O = aC
	P = aD
	Q = aE
	R = aF
	S = aG
	T = aH
	U = aI
	V = aJ
	goto b
bi:
	gV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gV {
		goto am
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gW
	if gW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
am:
	if db == 0 {
		A = c1
		B = c2
		C = c3
		J = c4
		D = c5
		E = c6
		F = c7
		G = c8
		H = c9
		I = da
		goto a
	}
	az = 0
	aA = c1
	aB = c2
	aC = c9
	aD = c3
	aE = c4
	aF = c5
	aG = c6
	aH = c7
	aI = c8
	aJ = da
	aM = db
	goto h
bb:
	dI = Fn2938(m, a1, y)
	a = m.M
	if !(0 <= dI) {
		bc = a1
		bd = b
		be = c
		bf = Y
		bg = 78
		bh = j
		bi = W
		bj = X
		bk = n
		bl = o
		bm = y
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if dI == 0 {
		goto bj
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ig = m.G11
	ih = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[52])))
	if dL != ig {
		goto bk
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cv&1 == 0 {
		goto bl
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dM {
		p = a2
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dM + 1
	p = a2
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	dW = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dX = m.Env.PyObject_VectorcallMethod(m, is, b+144, int32(-2147483645), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if dX != 0 {
		goto bn
	}
	dc = 80
	dd = p
	goto E
j:
	if a3 != 0 {
		p = a3
		goto ao
	}
	dc = 79
	dd = y
	goto E
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dN != 0 {
		goto bp
	}
	dS = dR
bq:
	iq = m.Env.PyLong_FromLong(m, dS+1)
	a = m.M
	a3 = iq
	goto j
bj:
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if dP <= 1073741823 {
		goto br
	}
	hp = j
	hq = Y
	hr = c
	hs = b
	ht = y
	hu = W
	hv = X
	hw = n
	hx = o
	goto ac
bk:
	in = m.G12
	if dL != in {
		goto bs
	}
	li = *(*float64)(unsafe.Add(a, uint32(y)+8))
	io = m.Env.PyFloat_FromDouble(m, base.F64_add(li, float64(1)))
	a = m.M
	a3 = io
	goto j
bl:
	dN = cv & 2
	dO = int32(uint32(cv) >> 3)
	if dO == 1 {
		goto bo
	}
	if dO != 2 {
		goto bt
	}
	lb = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	lc = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	hO = lb<<30 | lc
	if dN != 0 {
		goto bu
	}
	hP = hO
bv:
	ii = m.Env.PyLong_FromLongLong(m, hP+1)
	a = m.M
	a3 = ii
	goto j
bt:
	ij = m.G11
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+48))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.T0[il].(func(*base.Module, int32, int32) int32)(m, y, a2)
	a = m.M
	a3 = im
	goto j
bu:
	hP = 0 - hO
	goto bv
bs:
	ip = m.Env.PyNumber_InPlaceAdd(m, y, a2)
	a = m.M
	a3 = ip
	goto j
br:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	hf = j
	hg = Y
	df = dQ
	hh = b
	hi = c
	hj = y
	dg = j
	hk = W
	hl = X
	hm = n
	hn = o
	goto ad
bp:
	dS = 0 - dR
	goto bq
bn:
	if Y == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
bw:
	it = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[49])))
	d3 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d3 + 1
bx:
	if W == 0 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if X == 0 {
		goto ar
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		d8 = X
		goto as
	}
	d9 = 0
	ea = X
by:
	bp = p
	bq = b4
	br = d9
	bs = dX
	bt = ea
	bu = b4
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
at:
	switch cw {
	case 0:
		goto bz
	default:
	}
	iu = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[49])))
	iv = m.G5
	if ad == iv {
		goto au
	}
	if d == ad {
		aQ = ad
		aR = w
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iw = m.G12
	if eb != iw {
		goto bA
	}
	bn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 15 < uint32(cx) {
		goto bB
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if base.F64_gt(bn, base.F64_convert_i32_s(ix*(1-cx&3))) == 0 {
		av = w
		goto d
	}
q:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	eq = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	k = m.Env.PyObject_VectorcallMethod(m, iL, b+144, int32(-2147483644), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if k != 0 {
		goto bD
	}
	A = b
	B = c
	C = d
	J = 83
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
as:
	d9 = 1
	ea = d8
	goto by
ar:
	d8 = W
	goto as
ax:
	goto bi
f:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fM + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = q
	fN = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = g
	h = m.Env.PyObject_VectorcallMethod(m, kh, e+144, int32(-2147483644), int32(0))
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		goto ay
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fP
	if fP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	if h != 0 {
		goto bF
	}
	A = e
	B = g
	C = i
	J = 89
	D = l
	E = s
	F = t
	G = r
	H = aa
	I = q
	goto a
az:
	if fH != 0 {
		goto bG
	}
	e = aS
	g = aL
	i = aT
	l = aU
	s = aV
	t = aW
	r = aX
	aa = aY
	q = aZ
	goto f
r:
	fH = int32(uint32(cf) >> 31)
	aS = b
	aL = c
	aT = d
	aU = j
	aV = f
	aW = aR
	aX = n
	aY = o
	aZ = p
	goto az
K:
	if bN != 0 {
		goto bH
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
bI:
	bp = ce
	bq = x
	br = 0
	bs = f
	bt = f
	bu = x
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
	goto at
bJ:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bN = ke - kf
	goto K
L:
	bp = cN
	bq = cO
	br = 1
	bs = cP
	bt = cQ
	bu = cR
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
	goto at
bz:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	cN = f
	cO = b5
	cP = d
	cQ = b6
	cR = b5
	goto L
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aA
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		cN = ce
		cO = x
		cP = f
		cQ = f
		cR = x
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF == 0 {
		goto bI
	}
	cN = ce
	cO = x
	cP = f
	cQ = f
	cR = x
	goto L
bL:
	ac = c
	aj = f
	ak = b
	al = c
	am = d
	an = 86
	ao = j
	ap = f
	aq = x
	ar = n
	as = o
	at = p
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	fx = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ce = m.Env.PyObject_VectorcallMethod(m, kd, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto aB
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fz
	if fz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	fA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if ce != 0 {
		goto bK
	}
	bc = f
	bd = b
	be = c
	bf = d
	bg = 86
	bh = j
	bi = f
	bj = x
	bk = n
	bl = o
	bm = p
	goto p
k:
	if a6 == 0 {
		goto bL
	}
	a7 = a6
	goto M
bM:
	fv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fh != 0 {
		goto bN
	}
	fw = fv
bO:
	kb = m.Env.PyLong_FromLong(m, fw+1)
	a = m.M
	a6 = kb
	goto k
s:
	if 0 <= bD {
		fH = bD
		aS = bE
		aL = bF
		aT = bG
		aU = bH
		aV = bI
		aW = bJ
		aX = bK
		aY = bL
		aZ = bM
		goto az
	}
	A = bE
	B = bF
	C = bG
	J = 87
	D = bH
	E = bI
	F = bJ
	G = bK
	H = bL
	I = bM
	goto a
bP:
	j6 = m.G33
	if aw == j6 {
		goto aD
	}
	j7 = m.G34
	if aw == j7 {
		goto aD
	}
	j8 = m.G5
	if aw != j8 {
		goto bQ
	}
aD:
	j9 = m.G33
	cd = base.B2i32(aw == j9)
bR:
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		bD = cd
		bE = b
		bF = c
		bG = d
		bH = j
		bI = f
		bJ = bA
		bK = n
		bL = o
		bM = p
		goto s
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fu
	if fu != 0 {
		bD = cd
		bE = b
		bF = c
		bG = d
		bH = j
		bI = f
		bJ = bA
		bK = n
		bL = o
		bM = p
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bD = cd
	bE = b
	bF = c
	bG = d
	bH = j
	bI = f
	bJ = bA
	bK = n
	bL = o
	bM = p
	goto s
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if bB != cH {
		goto bT
	}
	bC = int32(uint32(bB) >> 3)
bU:
	if bC != 0 {
		goto bV
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
aE:
	aw = m.Env.PyObject_RichCompare(m, d, fk, int32(0))
	a = m.M
	if aw != 0 {
		goto bP
	}
	A = b
	B = c
	C = d
	J = 87
	D = j
	E = f
	F = bA
	G = n
	H = o
	I = p
	goto a
bW:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j1 = m.G12
	if fj != j1 {
		goto bX
	}
	j2 = Fn2941(m, d, aQ)
	a = m.M
	bD = j2
	bE = b
	bF = c
	bG = d
	bH = j
	bI = f
	bJ = aR
	bK = n
	bL = o
	bM = p
	goto s
bY:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fd + 1
bZ:
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fe + 1
b0:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jR = m.G11
	jS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[52])))
	if ff != jR {
		goto b1
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cG&1 == 0 {
		goto b2
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fg {
		a7 = a5
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fg + 1
	a7 = a5
	goto M
b3:
	bc = Z
	bd = b
	be = c
	bf = d
	bg = 84
	bh = j
	bi = f
	bj = x
	bk = n
	bl = o
	bm = p
	goto p
av:
	if d != aQ {
		goto bW
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
d:
	jQ = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[49])))
	fc = m.G5
	if fb == fc {
		fk = fc
		bA = av
		goto aE
	}
	aQ = fb
	aR = av
	goto av
aF:
	if eo == 0 {
		av = w
		goto d
	}
	goto q
t:
	eo = base.B2i32(0 < b8)
	goto aF
N:
	if by == 0 {
		av = w
		goto d
	}
	if bv&2 != 0 {
		goto b4
	}
	en = by
b5:
	b8 = en
	goto t
b6:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	by = iI - iJ
	goto N
u:
	if 0 <= bx {
		eo = bx
		goto aF
	}
	A = b
	B = c
	C = d
	J = 82
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
au:
	iG = m.Env.PyObject_RichCompare(m, d, ad, int32(4))
	a = m.M
	iH = Fn2939(m, iG)
	a = m.M
	bx = iH
	goto u
bA:
	iD = m.G11
	if eb != iD {
		goto au
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bv != cy {
		goto b7
	}
	bw = int32(uint32(bv) >> 3)
b8:
	if bw == 0 {
		av = w
		goto d
	}
	if bw == 1 {
		goto b6
	}
	ek = bw << 2
	el = 8
	cA = ad + ek + el
	cB = d + ek + el
	cC = bw
b9:
	iE = *(*int32)(unsafe.Add(a, uint32(cB)))
	iF = *(*int32)(unsafe.Add(a, uint32(cA)))
	cD = iE - iF
	if uint32(cC) < 2 {
		by = cD
		goto N
	}
	em = -4
	if cD == 0 {
		cA = cA + em
		cB = cB + em
		cC = cC + -1
		goto b9
	}
	by = cD
	goto N
bB:
	if uint64(base.I64_reinterpret_f64(bn)<<1) < 18437736874454810624 {
		goto ca
	}
	if base.F64_gt(bn, float64(0)) != 0 {
		goto q
	}
	av = w
	goto d
ca:
	ec = cx & 3
	if base.F64_ge(bn, float64(0)) == 0 {
		goto cb
	}
	if 1 < uint32(ec) {
		goto q
	}
	if base.F64_lt(bn, float64(1.073741824e+09)) != 0 {
		av = w
		goto d
	}
cc:
	au = m.Env.PyObject_RichCompare(m, d, ad, int32(4))
	a = m.M
	if au != 0 {
		goto cd
	}
	A = b
	B = c
	C = d
	J = 82
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
cb:
	if ec == 0 {
		av = w
		goto d
	}
	if base.F64_gt(bn, float64(-1.073741824e+09)) != 0 {
		goto q
	}
	goto cc
cd:
	iy = m.G33
	if au == iy {
		goto aG
	}
	iz = m.G34
	if au == iz {
		goto aG
	}
	iA = m.G5
	if au != iA {
		goto ce
	}
aG:
	iB = m.G33
	b7 = base.B2i32(au == iB)
cf:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		bx = b7
		goto u
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		bx = b7
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bx = b7
	goto u
ce:
	iC = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	b7 = iC
	goto cf
b7:
	ef = 3
	cz = bv & ef
	eg = cy & ef
	if !(uint32(cz) <= uint32(eg)) {
		b8 = -1
		goto t
	}
	if !(uint32(eg) <= uint32(cz)) {
		b8 = 1
		goto t
	}
	eh = 3
	ei = int32(uint32(bv) >> (uint(eh) % 32))
	ej = (ei - int32(uint32(cy)>>(uint(eh)%32))) * (1 - cz)
	if ej != 0 {
		b8 = ej
		goto t
	}
	bw = ei
	goto b8
b4:
	en = 0 - by
	goto b5
bD:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	eu = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	u = m.Env.PyObject_VectorcallMethod(m, iN, b+144, int32(-2147483644), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto aH
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	a4 = 83
	if u == 0 {
		ac = k
		aj = 0
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iO = m.G12
	if ex != iO {
		goto ch
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iP = m.G12
	if b9 != iP {
		goto ci
	}
	lj = *(*float64)(unsafe.Add(a, uint32(k)+8))
	lk = *(*float64)(unsafe.Add(a, uint32(u)+8))
	iQ = m.Env.PyFloat_FromDouble(m, base.F64_sub(lj, lk))
	a = m.M
	ae = iQ
e:
	if ae == 0 {
		ac = k
		aj = u
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = ae
	cF = jz
cj:
	if 1073741823 < cF {
		af = cb
		goto l
	}
	eV = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eV
	if eV != 0 {
		af = cb
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	af = cb
l:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto aI
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	x = Fn2940(m, w, af, 1)
	a = m.M
	if x != 0 {
		goto ck
	}
	cj = af
	c1 = b
	c2 = c
	c3 = d
	c4 = 83
	c5 = j
	c6 = f
	c7 = w
	c8 = n
	c9 = o
	da = p
	db = 0
	goto ax
cl:
	jy = m.Env.PyNumber_Subtract(m, k, u)
	a = m.M
	ae = jy
	goto e
O:
	eQ = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	if eQ == 0 {
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if eR == 0 {
		goto v
	}
	jm = m.G43
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if jm != eS {
		ae = eS
		goto e
	}
	jn = m.G43
	eT = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < eT {
		goto v
	}
	jo = m.G43
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = eU
	if eU != 0 {
		goto v
	}
	jp = m.G43
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	jq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	js = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	ju = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 144
	jv = m.G26
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+98797, b+64)
	a = m.M
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
cm:
	ji = m.G12
	if cE != ji {
		goto O
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(eP) {
		goto cn
	}
	jj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dl = base.F64_convert_i32_s(jj * (1 - eP&3))
aJ:
	lm = *(*float64)(unsafe.Add(a, uint32(u)+8))
	jl = m.Env.PyFloat_FromDouble(m, base.F64_sub(dl, lm))
	a = m.M
	ae = jl
	goto e
aK:
	jg = m.G11
	eN = *(*int32)(unsafe.Add(a, uint32(jg)+48))
	if eN == 0 {
		goto O
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if eO == 0 {
		goto O
	}
	jh = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	ae = jh
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	cb = k
	cF = ca
	goto cj
ch:
	ja = m.G11
	if ex != ja {
		goto cl
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jb = m.G11
	if cE != jb {
		goto cm
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(eI) {
		goto co
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(eJ) {
		goto aK
	}
	jc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = jc * (1 - eJ&3)
	if eK != 0 {
		goto cp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if eL <= 1073741823 {
		goto cq
	}
	af = k
	goto l
ci:
	iR = m.G11
	if b9 != iR {
		goto cr
	}
	ey = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(ey) {
		goto cs
	}
	iS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ez = iS * (1 - ey&3)
	if ez != 0 {
		goto ct
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if eA <= 1073741823 {
		goto cu
	}
	af = k
	goto l
cr:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if iV&1 == 0 {
		goto Q
	}
	iW = m.G12
	eB = *(*int32)(unsafe.Add(a, uint32(iW)+48))
	if eB == 0 {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto Q
	}
	iX = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	ae = iX
	goto e
R:
	ll = *(*float64)(unsafe.Add(a, uint32(k)+8))
	iU = m.Env.PyFloat_FromDouble(m, base.F64_sub(ll, dk))
	a = m.M
	ae = iU
	goto e
ct:
	dk = base.F64_convert_i32_s(ez)
	goto R
cs:
	hU = m.Env.PyLong_AsDouble(m, u)
	a = m.M
	if base.F64_ne(hU, float64(-1)) != 0 {
		dk = hU
		goto R
	}
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		dk = float64(-1)
		goto R
	}
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
cu:
	ca = eA + 1
	goto P
Q:
	eD = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	if eD == 0 {
		goto w
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto w
	}
	iY = m.G43
	eF = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if iY != eF {
		ae = eF
		goto e
	}
	iZ = m.G43
	eG = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < eG {
		goto w
	}
	i0 = m.G43
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = eH
	if eH != 0 {
		goto w
	}
	i1 = m.G43
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	i2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i3
	i6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	i7 = m.G26
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, i6+98797, b+48)
	a = m.M
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
co:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if jf&1 == 0 {
		goto aK
	}
	eM = *(*int32)(unsafe.Add(a, uint32(k)))
	if eM <= 1073741823 {
		goto cv
	}
	af = k
	goto l
cp:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	je = m.Env.PyLong_FromSsize_t(m, jd*(1-eI&3)-eK)
	a = m.M
	ae = je
	goto e
cq:
	ca = eL + 1
	goto P
cv:
	ca = eM + 1
	goto P
cn:
	hV = m.Env.PyLong_AsDouble(m, k)
	a = m.M
	if base.F64_ne(hV, float64(-1)) != 0 {
		dl = hV
		goto aJ
	}
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk != 0 {
		ac = k
		aj = u
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	dl = float64(-1)
	goto aJ
ck:
	eY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	e0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e0 {
		goto aM
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e1
	if e1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	jA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jB = m.G11
	jC = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[57])))
	if jA != jB {
		goto cw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if e3&1 == 0 {
		goto cx
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		Z = x
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e4 + 1
	Z = x
aN:
	jL = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[49])))
	if Z != e6 {
		goto cy
	}
	cc = 1
S:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e9 {
		goto aO
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa
	if fa != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	if cc == 0 {
		goto bY
	}
	av = x
	goto d
cy:
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jM = m.G11
	if e7 != jM {
		goto cz
	}
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cc = jN & 1
	goto S
cA:
	A = b
	B = c
	C = d
	J = 84
	D = j
	E = f
	F = x
	G = n
	H = o
	I = p
	goto a
x:
	if bz == 0 {
		goto cA
	}
	Z = bz
	goto aN
cB:
	jJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jK = m.Env.PyLong_FromLong(m, jJ&1)
	a = m.M
	bz = jK
	goto x
cw:
	jI = m.Env.PyNumber_Remainder(m, x, e2)
	a = m.M
	bz = jI
	goto x
cx:
	e5 = int32(uint32(e3) >> 3)
	if e5 == 1 {
		goto cB
	}
	if e5 == 2 {
		ld = int64(*(*uint32)(unsafe.Add(a, uint32(x)+12)))
		jD = m.Env.PyLong_FromLongLong(m, ld&1)
		a = m.M
		bz = jD
		goto x
	}
	jE = m.G11
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+48))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	jH = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, x, e2)
	a = m.M
	bz = jH
	goto x
cz:
	jO = m.G12
	if e7 == jO {
		ln = *(*float64)(unsafe.Add(a, uint32(Z)+8))
		cc = base.F64_eq(ln, float64(0))
		goto S
	}
	jP = m.Env.PyObject_RichCompare(m, Z, e6, int32(2))
	a = m.M
	e8 = Fn2939(m, jP)
	a = m.M
	if e8 < 0 {
		goto b3
	}
	cc = e8
	goto S
b1:
	jY = m.G12
	if ff != jY {
		goto cC
	}
	lo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jZ = m.Env.PyFloat_FromDouble(m, base.F64_add(lo, float64(1)))
	a = m.M
	a6 = jZ
	goto k
b2:
	fh = cG & 2
	fi = int32(uint32(cG) >> 3)
	if fi == 1 {
		goto bM
	}
	if fi != 2 {
		goto cD
	}
	le = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	lf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hQ = le<<30 | lf
	if fh != 0 {
		goto cE
	}
	hR = hQ
cF:
	jT = m.Env.PyLong_FromLongLong(m, hR+1)
	a = m.M
	a6 = jT
	goto k
cD:
	jU = m.G11
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+48))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.T0[jW].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	a6 = jX
	goto k
cE:
	hR = 0 - hQ
	goto cF
cC:
	j0 = m.Env.PyNumber_Add(m, d, a5)
	a = m.M
	a6 = j0
	goto k
bX:
	j3 = m.G11
	if fj == j3 {
		goto bS
	}
	fk = aQ
	bA = aR
	goto aE
bT:
	fl = 3
	cI = bB & fl
	fm = cH & fl
	if !(uint32(cI) <= uint32(fm)) {
		cf = -1
		goto r
	}
	if !(uint32(fm) <= uint32(cI)) {
		cf = 1
		goto r
	}
	fn = 3
	fo = int32(uint32(bB) >> (uint(fn) % 32))
	fp = (fo - int32(uint32(cH)>>(uint(fn)%32))) * (1 - cI)
	if fp != 0 {
		cf = fp
		goto r
	}
	bC = fo
	goto bU
bV:
	if bC == 1 {
		goto bJ
	}
	fq = bC << 2
	fr = 8
	cJ = aQ + fq + fr
	cK = d + fq + fr
	cL = bC
cG:
	j4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cM = j4 - j5
	if uint32(cL) < 2 {
		bN = cM
		goto K
	}
	fs = -4
	if cM == 0 {
		cJ = cJ + fs
		cK = cK + fs
		cL = cL + -1
		goto cG
	}
	bN = cM
	goto K
bQ:
	ka = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	cd = ka
	goto bR
bN:
	fw = 0 - fv
	goto bO
bH:
	if bB&2 != 0 {
		goto cH
	}
	fG = bN
cI:
	cf = fG
	goto r
cH:
	fG = 0 - bN
	goto cI
bG:
	fI = 88
	fJ = m.Env.PyObject_Size(m, aL)
	a = m.M
	if fJ == -1 {
		A = aS
		B = aL
		C = aT
		J = fI
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		goto a
	}
	cg = m.Env.PyLong_FromSsize_t(m, fJ)
	a = m.M
	if cg == 0 {
		A = aS
		B = aL
		C = aT
		J = fI
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fK {
		e = aS
		g = aL
		i = cg
		l = aU
		s = aV
		t = aW
		r = aX
		aa = aY
		q = aZ
		goto f
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fL
	if fL != 0 {
		e = aS
		g = aL
		i = cg
		l = aU
		s = aV
		t = aW
		r = aX
		aa = aY
		q = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	e = aS
	g = aL
	i = cg
	l = aU
	s = aV
	t = aW
	r = aX
	aa = aY
	q = aZ
	goto f
bF:
	if aa == 0 {
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fQ {
		goto T
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fR
	if fR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	ki = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[58])))
	if h == fS {
		goto cJ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kj = m.G11
	if fT != kj {
		goto cK
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if kk&-6 != 10 {
		goto aP
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = base.B2i32(kl == 1)
aQ:
	if cS == 0 {
		goto aP
	}
cJ:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fV)+56))
	if cT == 0 {
		goto aR
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if ko == 0 {
		goto aR
	}
	fW = 91
	kp = m.G5
	bO = m.Env.PySlice_New(m, q, i, kp)
	a = m.M
	if bO == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = fW
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bP = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, g, bO)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fX {
		goto aS
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fY
	if fY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aS:
	if bP == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = fW
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	if r == 0 {
		z = bP
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		z = bP
		goto i
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 == 0 {
		gJ = bP
		goto aT
	}
	z = bP
i:
	gK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gK {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gK + 1
cL:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gL
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = z
	ay = m.Env.PyObject_VectorcallMethod(m, k6, e+144, int32(-2147483647), gL)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	if ay != 0 {
		goto cM
	}
	L = e
	N = g
	O = h
	P = i
	Q = 94
	R = l
	S = s
	T = t
	U = z
	V = q
	goto b
aT:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	z = gJ
	goto i
aP:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f1)+56))
	if cU == 0 {
		goto aV
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if kw == 0 {
		goto aV
	}
	ch = 93
	kx = m.G5
	bQ = m.Env.PySlice_New(m, q, h, kx)
	a = m.M
	if bQ == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ag = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, g, bQ)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f2 {
		goto aW
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f3
	if f3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aW:
	if ag == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4 + 1
cN:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = f5
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ag
	ah = m.Env.PyObject_VectorcallMethod(m, kA, e+144, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f6 {
		goto U
	}
	cV = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV
	if cV != 0 {
		f8 = cV
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7
cO:
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
U:
	if ah == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ga {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ga + 1
cP:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gb
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ah
	a8 = m.Env.PyObject_VectorcallMethod(m, kC, e+144, int32(-2147483647), gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto V
	}
	cW = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		ge = cW
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd
cQ:
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gf
	if gf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	if a8 == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[55])))
	ab = m.Env.PyNumber_Add(m, a8, kE)
	a = m.M
	if ab != 0 {
		goto cR
	}
	gA = a8
	gB = 93
	gC = 0
cS:
	cj = gA
	c1 = e
	c2 = g
	c3 = i
	c4 = gB
	c5 = l
	c6 = s
	c7 = t
	c8 = r
	c9 = h
	da = q
	db = gC
	goto ax
cK:
	km = m.G12
	if fT == km {
		lp = *(*float64)(unsafe.Add(a, uint32(h)+8))
		cS = base.F64_eq(lp, float64(-1))
		goto aQ
	}
	kn = m.Env.PyObject_RichCompare(m, h, fS, int32(2))
	a = m.M
	fU = Fn2939(m, kn)
	a = m.M
	if 0 <= fU {
		cS = fU
		goto aQ
	}
	L = e
	N = g
	O = h
	P = i
	Q = 90
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
aR:
	kr = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = kr
	ks = m.G1
	kt = m.G26
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, ks+62991, e)
	a = m.M
	L = e
	N = g
	O = h
	P = i
	Q = 91
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gD {
		goto aX
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gE
	if gE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	gF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gF {
		goto aY
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gG
	if gG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aY:
	if r == 0 {
		z = bS
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gH {
		z = bS
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gI
	if gI != 0 {
		z = bS
		goto i
	}
	gJ = bS
	goto aT
W:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gp)+56))
	if cY == 0 {
		goto aZ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if kV == 0 {
		goto aZ
	}
	cZ = 93
	kW = m.G5
	bR = m.Env.PySlice_New(m, ax, i, kW)
	a = m.M
	if bR == 0 {
		az = ax
		aA = e
		aB = g
		aC = h
		aD = i
		aE = cZ
		aF = l
		aG = s
		aH = t
		aI = r
		aJ = q
		aM = ab
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	ai = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, g, bR)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a0:
	if ai == 0 {
		az = ax
		aA = e
		aB = g
		aC = h
		aD = i
		aE = cZ
		aF = l
		aG = s
		aH = t
		aI = r
		aJ = q
		aM = ab
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gs {
		goto a1
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	gu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gu {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gu + 1
cU:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gv
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ai
	bb = m.Env.PyObject_VectorcallMethod(m, kZ, e+144, int32(-2147483647), gv)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gw {
		goto X
	}
	c0 = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		gy = c0
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gx {
		goto X
	}
	gy = gx
cV:
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	if bb != 0 {
		goto cW
	}
	az = 0
	aA = e
	aB = g
	aC = h
	aD = i
	aE = cZ
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
m:
	if ba != 0 {
		ax = ba
		goto W
	}
	az = 0
	aA = e
	aB = g
	aC = h
	aD = i
	aE = 93
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gk != 0 {
		goto cY
	}
	gn = gm
cZ:
	kU = m.Env.PyLong_FromLong(m, gn+1)
	a = m.M
	ba = kU
	goto m
aV:
	kP = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = kP
	kQ = m.G1
	kR = m.G26
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+62991, e+16)
	a = m.M
	L = e
	N = g
	O = h
	P = i
	Q = 93
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
cR:
	gg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a2:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kF = m.G11
	kG = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[52])))
	if gi != kF {
		goto c0
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cX&1 == 0 {
		goto c1
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gj {
		ax = a9
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gj + 1
	ax = a9
	goto W
c0:
	kM = m.G12
	if gi != kM {
		goto c2
	}
	lq = *(*float64)(unsafe.Add(a, uint32(h)+8))
	kN = m.Env.PyFloat_FromDouble(m, base.F64_add(lq, float64(1)))
	a = m.M
	ba = kN
	goto m
c1:
	gk = cX & 2
	gl = int32(uint32(cX) >> 3)
	if gl == 1 {
		goto cX
	}
	if gl != 2 {
		goto c3
	}
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	lh = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	hS = lg<<30 | lh
	if gk != 0 {
		goto c4
	}
	hT = hS
c5:
	kH = m.Env.PyLong_FromLongLong(m, hT+1)
	a = m.M
	ba = kH
	goto m
c3:
	kI = m.G11
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+48))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, h, a9)
	a = m.M
	ba = kL
	goto m
c4:
	hT = 0 - hS
	goto c5
c2:
	kO = m.Env.PyNumber_Add(m, h, a9)
	a = m.M
	ba = kO
	goto m
cY:
	gn = 0 - gm
	goto cZ
cW:
	bS = Fn2940(m, ab, bb, 0)
	a = m.M
	if bS != 0 {
		goto cT
	}
	gA = bb
	gB = 93
	gC = ab
	goto cS
aZ:
	k0 = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k0
	k1 = m.G1
	k2 = m.G26
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+62991, e+32)
	a = m.M
	az = ax
	aA = e
	aB = g
	aC = h
	aD = i
	aE = 93
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
cM:
	gO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gO <= ci {
		goto a3
	}
	if ci <= gO>>1 {
		goto a3
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gP {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ci + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(k7+ci<<2))) = ay
c7:
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		goto a4
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gR
	if gR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gS + 1
c8:
	gT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gT {
		Y = i
		b = e
		c = g
		y = i
		j = l
		W = s
		X = t
		n = z
		o = h
		goto F
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gU
	if gU != 0 {
		Y = i
		b = e
		c = g
		y = i
		j = l
		W = s
		X = t
		n = z
		o = h
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = i
	b = e
	c = g
	y = i
	j = l
	W = s
	X = t
	n = z
	o = h
	goto F
a3:
	k8 = m.Env.PyList_Append(m, l, ay)
	a = m.M
	if k8 != -1 {
		goto c7
	}
	ac = ay
	aj = 0
	ak = e
	al = g
	am = i
	an = 94
	ao = l
	ap = s
	aq = t
	ar = z
	as = h
	at = q
	goto c
a7:
	dh = 0
	di = B
	dj = A
	bT = C
	bU = E
	bV = F
	bW = G
	bX = H
	bY = I
	goto ab
}
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var he, b, aq, hf, x, bL, bM, cS, bN, cT, bO, cU, bP, cV, bQ, cW int32
	var bR, cX, bS, cY, bT, cZ, bU, hg, hh, hi, bV, c0, hj, bW, c1, hk int32
	var bX, c2, hl, bY, c3, c4, a0, c5, ar, hm, bZ, hn, b0, ho, b1, c6 int32
	var b2, c7, b3, c8, b4, c9, b5, da, b6, db, b7, dc, b8, dd, hp, b9 int32
	var de, hq, ca, df, hr, cb, dg, hs, cc, dh, di, a1, dj, as, ht, dk int32
	var dl, hu, hv, hw, i, d, c, hx, hy, at, e, l, dm, dn, hz, hA int32
	var hB, do, hC, dp, dq, dr, ds, ab, dt, du, au, dv, dw, dx, hD, dy int32
	var hE, hF, hG, dz, hH, hI, dA, hJ, hK, dB, dC, cd, G, dD, dE, hL int32
	var hM, ce, cf, dF, dG, hN, A, ac, H, dH, o, j, cg, hO, hP, av int32
	var dI, dJ, aw, dK, dL, dM, dN, dO, hQ, hR, ad, ax, dP, dQ, ch, ci int32
	var dR, dS, B, a2, I, a3, a4, dT, dU, dV, dW, dX, dY, dZ, g, f int32
	var hS, hT, hU, hV, d0, d1, d2, d3, d4, p, d5, d6, hW, hX, d7, d8 int32
	var d9, cj, a5, hY, ea, eb, hZ, h0, a6, ck, ec, ed, ee, ef, eg, eh int32
	var ae, ay, w, ei, ej, ek, el, em, en, h1, eo, ep, h2, h3, h4, eq int32
	var h5, er, h6, az, es, et, eu, cl, aA, ev, h7, h8, a7, cm, ew, ex int32
	var ey, ez, eA, eB, aB, af, ag, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, cn, eM, eN, eO, eP, n, co, a8, h9, q, cp, ia, ib, eQ, ah int32
	var ic, cq, eR, cr, eS, cs, eT, id, ct, cu, eU, eV, eW, ie, ig, ih int32
	var eX, eY, eZ, e0, ii, ij, ik, ai, aC, e1, e2, cv, cw, e3, e4, a9 int32
	var J, C, ba, aj, e5, e6, e7, e8, e9, fa, r, fb, fc, fd, fe, ff int32
	var il, fg, fh, fi, bb, fj, k, fk, im, fl, in, io, ip, fm, iq, ir int32
	var fn, is, it, fo, fp, fq, D, fr, fs, ft, iu, iv, cx, fu, fv, iw int32
	var ak, cy, aD, z, K, cz, ix, iy, bc, fw, fx, fy, iz, iA, aE, aF int32
	var fz, fA, cA, cB, fB, fC, E, L, bd, be, N, fD, fE, fF, fG, iB int32
	var cC, iC, cD, fH, fI, bf, al, fJ, fK, iD, iE, fL, fM, cE, cF, fN int32
	var fO, fP, fQ, fR, cG, aG, fS, am, fT, fU, fV, fW, cH, bg, fX, fY int32
	var fZ, f0, bh, bi, aH, f1, f2, f3, iF, iG, aI, aJ, f4, f5, cI, cJ int32
	var f6, f7, O, F, bj, bk, P, f8, f9, ga, gb, iH, cK, iI, iJ, gc int32
	var gd, ge, bl, cL, cM, gf, gg, y, gh, gi, aK, aL, aM, aN, aO, aP int32
	var aQ, cN, gj, gk, gl, gm, s, t, u, v, gn, Q, R, S, T, U int32
	var V, gp, aR, aS, aT, aU, aV, aW, aX, gq, gr, W, X, bm, Y, bn int32
	var bo, gs, gt, gu, gv, gw, gx, an, ao, ap, bp, gy, gz, gA, gB, gC int32
	var gD, cO, iK, bq, br, cP, bs, cQ, gE, Z, h, aa, gF, gG, bt, gH int32
	var gI, bu, gJ, gK, bv, gL, gM, bw, gN, gO, bx, gP, gQ, by, gR, gS int32
	var bz, gT, gU, bA, gV, gW, cR, bB, iL, iM, iN, bC, gX, gY, bD, gZ int32
	var g0, bE, g1, g2, bF, g3, g4, bG, g5, g6, bH, g7, g8, bI, g9, ha int32
	var bJ, hb, hc, hd, aY, aZ int32
	var bK, iO, iP, iQ, iR int64
	var iS float64
	_, _, _, _, _ = ht, hw, hG, ip, iN
	he = m.G0
	b = he - 192
	m.G0 = b
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	aq = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hf
	iO = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto n
	}
	if bL == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 4091
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + 26280
	ht = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a7
	}
	dk = as + 7019
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	if l2 < 3 {
		goto a9
	}
	dl = 8
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	hu = m.G26
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, as+98397, b)
	a = m.M
h:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bD == 0 {
		goto o
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gZ {
		goto o
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	if g0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bE == 0 {
		goto p
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g1 {
		goto p
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g2
	if g2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bF == 0 {
		goto q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g3 {
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g4
	if g4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bG == 0 {
		goto r
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g5 {
		goto r
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g6
	if g6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH == 0 {
		goto s
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g7 {
		goto s
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g8
	if g8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bJ == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
u:
	hd = m.G1
	Fn7935(m, hd+4081, 522, hd+1860)
	a = m.M
	aY = 0
	aZ = b
i:
	m.G0 = aZ + 192
	return aY
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bC == 0 {
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gX {
		goto h
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gY
	if gY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 4091
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 26280
	iL = m.G26
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, bB+98397, b+64)
	a = m.M
	goto n
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	at = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = *(*int32)(unsafe.Add(a, uint32(b)+148))
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dn + 1
bb:
	hz = m.G5
	hA = m.G34
	hB = m.G33
	do = base.B2i32(e == hB) | (base.B2i32(e == hA) | base.B2i32(e == hz))
	if do != 1 {
		goto bc
	}
	hC = m.G33
	dr = base.B2i32(e == hC)
bd:
	if dr != 0 {
		goto be
	}
	g = 0
	f = l
w:
	hS = m.G33
	if at == hS {
		goto an
	}
	hT = m.G34
	if at == hT {
		goto an
	}
	hU = m.G5
	if at != hU {
		goto bf
	}
an:
	hV = m.G33
	d2 = base.B2i32(at == hV)
bg:
	if d2 == 0 {
		goto bh
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	d4 = 0
	p = m.Env.PyList_New(m, d4)
	a = m.M
	if p != 0 {
		goto bj
	}
	d5 = 0
	aR = d4
	aS = d5
	aT = f
	aU = d5
	aV = c
	aW = g
	aX = 548
ao:
	gq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gq {
		W = aR
		X = aS
		bm = aT
		Y = aU
		bn = aW
		bo = aX
		goto x
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gr
	if gr != 0 {
		W = aR
		X = aS
		bm = aT
		Y = aU
		bn = aW
		bo = aX
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	W = aR
	X = aS
	bm = aT
	Y = aU
	bn = aW
	bo = aX
x:
	if Y == 0 {
		goto y
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gs {
		goto y
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gt
	if gt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gu {
		goto z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gv
	if gv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if W == 0 {
		goto A
	}
	gw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gw {
		goto A
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gx
	if gx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	an = bn
	ao = bo
	ap = bm
e:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bp == 0 {
		goto B
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto B
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	gA = m.G1
	Fn7935(m, gA+4081, ao, gA+1860)
	a = m.M
	gB = 0
	gC = b
	gD = an
	cO = ap
bk:
	iK = *(*int32)(unsafe.Add(a, uint32(cO)))
	bq = gB
	br = gC
	cP = iK
	bs = gD
	cQ = cO
bl:
	if 1073741823 < cP {
		Z = bq
		h = br
		aa = bs
		goto C
	}
	gE = cP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gE
	if gE != 0 {
		Z = bq
		h = br
		aa = bs
		goto C
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	Z = bq
	h = br
	aa = bs
C:
	if aa == 0 {
		goto D
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gF {
		goto D
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gG
	if gG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if bt == 0 {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if bu == 0 {
		goto F
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gJ {
		goto F
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gK
	if gK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if bv == 0 {
		goto G
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto G
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
G:
	bw = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if bw == 0 {
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gN {
		goto H
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO
	if gO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
H:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if bx == 0 {
		goto I
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gP {
		goto I
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gQ
	if gQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
I:
	by = *(*int32)(unsafe.Add(a, uint32(h)+164))
	if by == 0 {
		goto J
	}
	gR = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gR {
		goto J
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gS
	if gS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
J:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if bz == 0 {
		goto K
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gT {
		goto K
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gU
	if gU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bA == 0 {
		aY = Z
		aZ = h
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gV {
		aY = Z
		aZ = h
		goto i
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gW
	if gW != 0 {
		aY = Z
		aZ = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aY = Z
	aZ = h
	goto i
ae:
	switch l2 + -3 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto bm
	default:
		goto a6
	}
af:
	bU = 0
	hg = m.G1
	hh = Fn8095(m, l3, l1+l2<<2, b+96, bU, b+144, l2, bL, hg+4091, bU)
	a = m.M
	if hh < bU {
		goto n
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hi != 0 {
		goto bn
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c0 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
bn:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hj != 0 {
		goto bp
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c1 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
bp:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hk != 0 {
		goto br
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c2 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
br:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if hl != 0 {
		goto bt
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c3 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
bt:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c4 != 0 {
		ar = c4
		goto bv
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c5 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	ar = a0
bv:
	if 2 < uint32(l2) {
		i = ar
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if hm != 0 {
		goto bx
	}
	cR = l2
	goto v
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cZ + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	goto af
ah:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	goto ag
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	goto ah
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	goto ai
ak:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cV {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cV + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	goto aj
al:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cU + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	goto ak
am:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cT + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	goto al
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cS + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	goto am
bx:
	bZ = l2 + 1
	if bZ == 3 {
		i = ar
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b+144+bZ<<2)))
	if hn == 0 {
		cR = bZ
		goto v
	}
	b0 = l2 + 2
	if b0 == 3 {
		i = ar
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b+144+b0<<2)))
	if ho == 0 {
		cR = b0
		goto v
	}
	i = ar
	goto b
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < db {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = db + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dc + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dd {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dd + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	hp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hp != 0 {
		goto bJ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	de = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = de + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
bJ:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hq != 0 {
		goto bL
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < df {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = df + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
bL:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hr != 0 {
		goto bN
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dg {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dg + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
bN:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if hs != 0 {
		goto bP
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dh {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dh + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
bP:
	di = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if di != 0 {
		i = di
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dj {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dj + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	i = a1
	goto b
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	da = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < da {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = da + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b5
	goto ap
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c9 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c9 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	goto aq
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c8 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	goto ar
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c7 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c7 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b2
	goto as
bm:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto at
a7:
	dk = as + 7679
	goto a8
a9:
	dl = 3
	goto ba
c:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if gp == 0 {
		W = Q
		X = R
		bm = S
		Y = T
		bn = U
		bo = V
		goto x
	}
	aR = Q
	aS = R
	aT = S
	aU = T
	aV = gp
	aW = U
	aX = V
	goto ao
a:
	gn = 0
	Q = gn
	R = gn
	S = s
	T = t
	U = u
	V = v
	goto c
au:
	s = l
	t = 0
	u = gl
	v = gm
	goto a
bc:
	dp = 0
	dq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dp <= dq {
		dr = dq
		goto bd
	}
	gl = dp
	gm = 541
	goto au
L:
	cN = 0
	gj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gj {
		s = aO
		t = cN
		u = aP
		v = aQ
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gk
	if gk != 0 {
		s = aO
		t = cN
		u = aP
		v = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	s = aO
	t = cN
	u = aP
	v = aQ
	goto a
be:
	ds = 0
	ab = m.Env.PySequence_List(m, l)
	a = m.M
	if ab == 0 {
		gl = ds
		gm = 542
		goto au
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		goto av
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	au = m.Env.PyNumber_InPlaceAdd(m, ab, hy)
	a = m.M
	if au == 0 {
		s = ab
		t = 0
		u = ds
		v = 543
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dv {
		goto aw
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw
	if dw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dx
	hD = m.G5
	if e == hD {
		dy = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = dy + 19215
		hE = m.G4
		hF = *(*int32)(unsafe.Add(a, uint32(hE)))
		hG = m.Env.PyErr_Format(m, hF, dy+98657, b+48)
		a = m.M
		s = au
		t = 0
		u = dx
		v = 544
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hH = m.G23
	hI = m.G1
	if dz == hH {
		goto bX
	}
	dA = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[68])))
	hJ = m.G18
	if dz != hJ {
		goto bY
	}
bX:
	hK = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hK
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		A = e
		ac = 1
		goto f
	}
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dB + dC
	A = e
	ac = dC
f:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	if A != 0 {
		H = A
		dH = ac
		goto ax
	}
	an = 0
	ao = 544
	ap = au
	goto e
ax:
	o = 0
	j = au
M:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	hO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hP = Fn8162(m, H, hO, b+188, cg, cg, b+180, dH)
	a = m.M
	switch hP + 1 {
	case 0:
		aN = H
		aO = j
		aP = o
		aQ = 544
		goto L
	case 1:
		goto bZ
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if o == 0 {
		goto N
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	if dJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	aw = Fn8182(m, j, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	if aw != 0 {
		goto b0
	}
	aN = H
	aO = j
	aP = av
	aQ = 545
	goto L
ay:
	H = G
	dH = 0
	goto ax
bY:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	if dA == cd {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	G = m.Env.PyObject_VectorcallMethod(m, dA, b+96, int32(-2147483647), int32(0))
	a = m.M
	if G != 0 {
		goto b2
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	an = dD
	ao = 544
	ap = au
	goto e
b1:
	hN = m.Env.PyObject_GetIter(m, e)
	a = m.M
	A = hN
	ac = cd
	goto f
b2:
	dE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hL = m.G16
	if dE == hL {
		goto ay
	}
	hM = m.G22
	if dE == hM {
		goto ay
	}
	ce = m.Env.PyObject_GetIter(m, G)
	a = m.M
	cf = 0
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		A = ce
		ac = cf
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		A = ce
		ac = cf
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = ce
	ac = cf
	goto f
bZ:
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto az
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + 1
b3:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G32
	if hQ == hR {
		goto b4
	}
	B = 0
	a2 = -2147483647
	I = c
	a3 = b + 100
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	a4 = Fn7923(m, I, a3, a2)
	a = m.M
	if B == 0 {
		goto P
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dT {
		goto P
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dU
	if dU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dW {
		goto aA
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dX
	if dX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	if a4 != 0 {
		goto b5
	}
	s = j
	t = dV
	u = o
	v = 546
	goto a
b0:
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dK {
		o = av
		j = aw
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	if dL != 0 {
		o = av
		j = aw
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = av
	j = aw
	goto M
b4:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dP {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dP + 1
b6:
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ + 1
b7:
	ch = 2
	ci = b + 96
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		B = ad
		a2 = ch
		I = ax
		a3 = ci
		goto O
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		B = ad
		a2 = ch
		I = ax
		a3 = ci
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = ad
	a2 = ch
	I = ax
	a3 = ci
	goto O
b5:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		g = o
		f = a4
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		g = o
		f = a4
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	f = a4
	goto w
bf:
	d0 = 0
	d1 = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if d0 <= d1 {
		d2 = d1
		goto bg
	}
	s = f
	t = d0
	u = g
	v = 547
	goto a
g:
	Q = aK
	R = p
	S = f
	T = aL
	U = g
	V = aM
	goto c
d:
	gh = *(*int32)(unsafe.Add(a, uint32(y)))
	if gh <= 1073741823 {
		goto b8
	}
	Z = y
	h = b
	aa = g
	goto C
aB:
	a8 = b + 100
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = 0
	cp = h9
aC:
	if co != 0 {
		goto b9
	}
	ia = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ib = m.G22
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ia != ib {
		goto ca
	}
	if eQ <= ah {
		goto aD
	}
	ic = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ic+ah<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if eR < 1073741824 {
		cs = cq
		eT = eR
		goto aE
	}
	ct = ah
	cu = cq
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ct + 1
	aH = cu
cb:
	if q == 0 {
		goto Q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f1 {
		goto Q
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f2
	if f2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f3 + 1
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iG = m.G32
	if iF == iG {
		goto cd
	}
	O = d
	F = 0
	bj = -2147483647
	bk = a8
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	P = Fn7923(m, O, bk, bj)
	a = m.M
	if F == 0 {
		goto S
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f8 {
		goto S
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f9
	if f9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	ga = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ga {
		goto aG
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gb
	if gb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aG:
	if P == 0 {
		goto aH
	}
	iH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iH <= cK {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cK + 1
	iI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+cK<<2))) = P
	q = aH
	cp = 0
	goto aC
aI:
	Q = 0
	R = eN
	S = f
	T = eO
	U = g
	V = eP
	goto c
bh:
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eb {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eb + 1
cf:
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h0 = m.G32
	if hZ == h0 {
		goto cg
	}
	eg = b + 100
	eh = -2147483647
	ae = 0
	ay = i
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	w = Fn7923(m, ay, eg, eh)
	a = m.M
	if ae == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	en = 551
	if w != 0 {
		goto ci
	}
	s = f
	t = ek
	u = g
	v = en
	goto a
bj:
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hW = m.G22
	if d6 == hW {
		goto cj
	}
	hX = m.G16
	if d6 != hX {
		goto ck
	}
cj:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d7 + 1
cl:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	n = l
	co = d8
	goto aB
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	d9 = 548
	cj = 0
	a5 = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if a5 == cj {
		eN = p
		eO = cj
		eP = d9
		goto aI
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hY)+112))
	if ea != 0 {
		n = a5
		co = ea
		goto aB
	}
	aK = a5
	aL = cj
	aM = d9
	goto g
cg:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ec {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ec + 1
cm:
	ed = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ed {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ed + 1
cn:
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ee {
		goto aK
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ef
	if ef != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	eg = b + 96
	eh = 2
	ae = a6
	ay = ck
	goto ch
ci:
	h1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[69])))
	if w != eo {
		goto co
	}
	az = 1
j:
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		goto aL
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = et
	if et != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aL:
	if az == 0 {
		y = f
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	cl = 0
	aA = Fn8132(m, f, cl, cl)
	a = m.M
	if aA != 0 {
		goto cq
	}
	ev = 0
	aR = cl
	aS = ev
	aT = f
	aU = ev
	aV = d
	aW = g
	aX = 551
	goto ao
co:
	ep = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h2 = m.G11
	if ep != h2 {
		goto cr
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if h3&-6 != 8 {
		az = 0
		goto j
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	az = base.B2i32(h6 == 1)
	goto j
cr:
	h4 = m.G12
	if ep == h4 {
		iS = *(*float64)(unsafe.Add(a, uint32(w)+8))
		az = base.F64_eq(iS, float64(1))
		goto j
	}
	eq = 0
	h5 = m.Env.PyObject_RichCompare(m, w, eo, int32(2))
	a = m.M
	er = Fn8159(m, h5)
	a = m.M
	if eq <= er {
		az = er
		goto j
	}
	Q = eq
	R = w
	S = f
	T = 0
	U = g
	V = en
	goto c
cq:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = m.G32
	if h7 == h8 {
		goto cs
	}
	eA = -2147483647
	eB = b + 100
	aB = d
	af = 0
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	ag = Fn7923(m, aB, eB, eA)
	a = m.M
	if af == 0 {
		goto U
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		goto U
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	if eD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	eE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eE {
		goto aM
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eF
	if eF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eG {
		goto aN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eH
	if eH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eI
	if ag != 0 {
		goto cu
	}
	an = g
	ao = 551
	ap = f
	goto e
cs:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ew {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ew + 1
cv:
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ex {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ex + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a7
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto aO
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	eA = 2
	eB = b + 96
	aB = a7
	af = cm
	goto ct
cu:
	eJ = m.Env.PySequence_Contains(m, hx, ag)
	a = m.M
	if !(0 <= eJ) {
		eN = ag
		eO = eI
		eP = 551
		goto aI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eK {
		goto aP
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eL
	if eL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	if eJ != 1 {
		y = f
		goto d
	}
	cn = 0
	eM = Fn8132(m, f, cn, cn)
	a = m.M
	if eM != 0 {
		gB = eM
		gC = b
		gD = g
		cO = f
		goto bk
	}
	s = f
	t = cn
	u = g
	v = 552
	goto a
aQ:
	cL = 548
	cM = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gf {
		aK = n
		aL = cM
		aM = cL
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gg
	if gg != 0 {
		aK = n
		aL = cM
		aM = cL
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aK = n
	aL = cM
	aM = cL
	goto g
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	bl = aH
	goto aQ
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aj = Fn7923(m, J, ba, a9)
	a = m.M
	if C == 0 {
		goto V
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto V
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e6
	if e6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e7 {
		goto aR
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e8
	if e8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aj != 0 {
		goto cy
	}
	an = g
	ao = 548
	ap = f
	goto e
cz:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e1 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e1 + 1
cA:
	e2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e2 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = e2 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	cv = 2
	cw = b + 96
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		a9 = cv
		J = ai
		C = aC
		ba = cw
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e4
	if e4 != 0 {
		a9 = cv
		J = ai
		C = aC
		ba = cw
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a9 = cv
	J = ai
	C = aC
	ba = cw
	goto k
cC:
	if q != 0 {
		bl = q
		goto aQ
	}
	aK = n
	aL = 0
	aM = 548
	goto g
W:
	eX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eX {
		goto aT
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eY
	if eY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	if q == 0 {
		goto X
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = m.G32
	if ii == ij {
		goto cz
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a9 = -2147483647
	J = ik
	C = 0
	ba = a8
	goto k
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	goto W
b9:
	eU = m.T0[co].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if eU != 0 {
		aH = eU
		goto cb
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eV
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == eV {
		goto W
	}
	ie = m.G37
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn7959(m, eW, ig)
	a = m.M
	if ih == 0 {
		goto cC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aE:
	*(*int32)(unsafe.Add(a, uint32(cs))) = eT + 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ct = id
	cu = cs
	goto aF
ca:
	if eQ <= ah {
		goto aD
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n+16+ah<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eS {
		ct = ah
		cu = cr
		goto aF
	}
	cs = cr
	eT = eS
	goto aE
cy:
	r = Fn8182(m, f, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	if r == 0 {
		aN = aj
		aO = f
		aP = g
		aQ = 548
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fb {
		goto aU
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fc
	if fc != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aU:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto aV
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ff
	if do == ff {
		goto cD
	}
	il = m.G33
	fh = base.B2i32(e == il)
cE:
	if fh != 0 {
		goto cF
	}
	y = r
	goto d
cD:
	fg = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fg {
		fh = fg
		goto cE
	}
	an = g
	ao = 549
	ap = r
	goto e
cF:
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fi + 1
cG:
	bb = 550
	fj = 0
	k = m.Env.PyList_New(m, fj)
	a = m.M
	if k != 0 {
		goto cH
	}
	bh = fj
	bi = 0
Y:
	Q = bh
	R = c
	S = r
	T = bi
	U = g
	V = bb
	goto c
cH:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fk
	im = m.G5
	if e == im {
		fl = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl + 22052
		in = m.G4
		io = *(*int32)(unsafe.Add(a, uint32(in)))
		ip = m.Env.PyErr_Format(m, io, fl+98657, b+32)
		a = m.M
		bh = fk
		bi = k
		goto Y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iq = m.G23
	ir = m.G1
	if fm == iq {
		goto cI
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[70])))
	is = m.G18
	if fm != is {
		goto cJ
	}
cI:
	it = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = it
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fo {
		aD = 1
		z = e
		goto l
	}
	fp = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fo + fp
	aD = fp
	z = e
l:
	K = 0
cK:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cz
	ix = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iy = Fn8162(m, z, ix, b+184, cz, b+176, cz, aD)
	a = m.M
	switch iy + 1 {
	case 0:
		al = K
		goto aW
	case 1:
		goto cL
	default:
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if K == 0 {
		goto Z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fw {
		goto Z
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fx
	if fx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fy {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fy + 1
cM:
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iA = m.G32
	if iz == iA {
		goto cN
	}
	E = 0
	L = d
	bd = -2147483647
	be = a8
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	N = Fn7923(m, L, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	if E == 0 {
		goto ab
	}
	fD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fD {
		goto ab
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	fF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fF {
		goto aX
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fG
	if fG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	if N == 0 {
		al = bc
		goto aW
	}
	iB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iB <= cC {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cC + 1
	iC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(iC+cC<<2))) = N
	bf = 0
ac:
	if bf == 0 {
		K = bc
		goto cK
	}
	al = bc
aW:
	if al != 0 {
		goto cP
	}
ad:
	Q = z
	R = c
	S = r
	T = k
	U = g
	V = bb
	goto c
cJ:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fq
	if fn == fq {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	D = m.Env.PyObject_VectorcallMethod(m, fn, b+96, int32(-2147483647), int32(0))
	a = m.M
	if D != 0 {
		goto cR
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fr
	bh = fr
	bi = k
	goto Y
m:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ak
	cy = 0
	if ak == cy {
		bh = cy
		bi = k
		goto Y
	}
	aD = cy
	z = ak
	goto l
cQ:
	iw = m.Env.PyObject_GetIter(m, e)
	a = m.M
	ak = iw
	goto m
cR:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iu = m.G16
	if ft == iu {
		aD = fs
		z = D
		goto l
	}
	iv = m.G22
	if ft == iv {
		aD = fs
		z = D
		goto l
	}
	cx = m.Env.PyObject_GetIter(m, D)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fu {
		ak = cx
		goto m
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fv
	if fv != 0 {
		ak = cx
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ak = cx
	goto m
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	am = Fn7923(m, aG, fS, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	Fn7894(m, cG)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto aZ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fV {
		goto a0
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fW
	if fW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a0:
	cH = 0
	if am == cH {
		s = r
		t = cH
		u = g
		v = bb
		goto a
	}
	bg = Fn8182(m, r, am)
	a = m.M
	if bg == 0 {
		s = r
		t = cH
		u = g
		v = bb
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fX {
		goto a1
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fY
	if fY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		y = bg
		goto d
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 != 0 {
		y = bg
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = bg
	goto d
cS:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fN + 1
cT:
	fO = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fO {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fO + 1
cU:
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fP {
		goto a2
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ
	if fQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	fR = 2
	cG = cF
	aG = cE
	fS = b + 96
	goto aY
cP:
	fL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fL {
		goto ad
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto ad
cL:
	fJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	Fn7894(m, K)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iE = m.G32
	if iD == iE {
		goto cS
	}
	fR = -2147483647
	cG = 0
	aG = c
	fS = a8
	goto aY
cN:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fz {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fz + 1
cV:
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fA + 1
cW:
	cA = 2
	cB = b + 96
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		E = aF
		L = aE
		bd = cA
		be = cB
		goto aa
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fC
	if fC != 0 {
		E = aF
		L = aE
		bd = cA
		be = cB
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = aF
	L = aE
	bd = cA
	be = cB
	goto aa
cO:
	cD = m.Env.PyList_Append(m, k, N)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fH {
		bf = cD
		goto ac
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fI
	if fI != 0 {
		bf = cD
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bf = cD
	goto ac
cd:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f4 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f4 + 1
cX:
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5 + 1
cY:
	cI = 2
	cJ = b + 96
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		O = aI
		F = aJ
		bj = cI
		bk = cJ
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		O = aI
		F = aJ
		bj = cI
		bk = cJ
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = aI
	F = aJ
	bj = cI
	bk = cJ
	goto R
aH:
	goto cx
ce:
	iJ = m.Env.PyList_Append(m, p, P)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gc {
		goto a4
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gd
	if gd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a4:
	ge = 0
	if iJ == ge {
		q = aH
		cp = ge
		goto aC
	}
	goto aH
b8:
	gi = gh + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = gi
	bq = y
	br = b
	cP = gi
	bs = g
	cQ = y
	goto bl
}
func Fn8205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jd, b, ea, je, b3, eb, cJ, ec, cK, ed, cL, jf, jg, cM, ee, cN int32
	var ef, b4, jh, ji, jj, cO, jk, jl, eg, cP, cQ, eh, jm, ei, ej, cR int32
	var aX, aY, jn, jo, jp, jq, ek, el, b5, cS, cT, em, jr, en, eo, aZ int32
	var js, cU, jt, ep, eq, er, es, et, e, eu, ev, ju, ew, cV, jv, ex int32
	var jw, jx, aQ, ey, ez, ad, eA, eB, eC, a6, jy, jz, jA, jB, g, eD int32
	var A, a7, eE, jC, jD, eF, eG, b6, X, jE, eH, eI, B, cW, r, ae int32
	var jF, jG, eJ, jH, cX, eK, cY, eL, cZ, eM, c0, eN, eO, jI, jJ, jK int32
	var eP, eQ, eR, eS, c1, eT, eU, eV, a8, jL, jM, jN, jO, f, eW, eX int32
	var s, a9, eY, jP, jQ, eZ, e0, b7, af, jR, e1, e2, t, c2, u, ag int32
	var jS, jT, e3, jU, c3, e4, c4, e5, c5, e6, c6, e7, e8, jV, jW, jX int32
	var e9, fa, fb, fc, c7, fd, fe, jY, i, ff, c8, d, ba, fg, jZ, j0 int32
	var fh, fi, b8, j1, fj, aR, j, c9, fk, b9, C, v, w, k, Y, j2 int32
	var j3, fl, j4, da, fm, db, fn, fo, dc, dd, fp, fq, j5, j6, j7, de int32
	var fr, fs, ft, j8, df, j9, bb, fu, fv, ka, kb, kc, fw, ah, kd, ke int32
	var dg, dh, fx, fy, fz, fA, a0, fB, aS, fC, kf, kg, aT, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, h, bc, fO, fP, di, c, fQ, fR int32
	var fS, fT, fU, kh, ki, D, fV, fW, fX, fY, kj, kk, fZ, f0, f1, f2 int32
	var f3, ca, f4, kl, f5, km, dj, cb, cc, cd, f6, n, ce, bd, p, I int32
	var kn, ko, f7, kp, dk, f8, dl, f9, ga, dm, dn, gb, gc, kq, kr, ks int32
	var gd, ge, kt, gf, cf, gg, ku, kv, gh, gi, kw, gj, kx, a1, gk, do int32
	var ky, kz, kA, kB, kC, kD, kE, aU, gl, kF, kG, cg, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, dp, gy, gz, kH, be, ch, dq, kI, q int32
	var gA, gB, gC, gD, kJ, kK, gE, gF, gG, gH, gI, ci, kL, gJ, E, dr int32
	var cj, gK, ai, Z, kM, kN, gL, kO, ds, gM, dt, gN, du, gO, dv, gP int32
	var gQ, kP, kQ, kR, gR, gS, kS, kT, aa, ck, gT, gU, gV, gW, gX, cl int32
	var gY, kU, kV, cm, dw, cn, gZ, g0, g1, g2, g3, g4, g5, a2, o, g6 int32
	var g7, g8, g9, ha, hb, hc, aV, hd, he, hf, hg, hh, l, kW, hi, kX int32
	var hj, kY, kZ, x, co, hk, k0, k1, hl, hm, hn, cp, k2, ho, k3, cq int32
	var cr, dx, cs, hp, ct, y, bf, aj, z, k4, k5, hq, k6, dy, hr, dz int32
	var hs, dA, ht, dB, hu, hv, k7, k8, k9, hw, hx, hy, hz, hA, cu, hB int32
	var la, lb, hC, hD, cv, F, hE, hF, hG, hH, hI, lc, dC, hJ, ld, le int32
	var bg, hK, hL, cw, cx, cy, cz, cA, dD, dE, dF, dG, hM, hN, G, cB int32
	var hO, hP, dH, ab, lf, lg, lh, li, hQ, hR, hS, hT, lj, dI, hU, lk int32
	var ll, a3, a4, dJ, dK, hV, hW, hX, hY, H, cC, hZ, h0, dL, ac, lm int32
	var ln, lo, lp, h1, h2, h3, h4, lq, dM, h5, lr, ls, a5, bh, h6, h7 int32
	var h8, h9, bi, bj, bk, bl, bm, bn, bo, dN, dO, dP, dQ, ia, ib, ic int32
	var id, ie, bp, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ir, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, is, it, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, iu, iv, aN, bC, bD, aO, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, aP, iw, ix, iy, iz, iA, iB, iC, iD, bN int32
	var bO, bP, bQ, iE, iF, iG, iH, iI, iJ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, iK, bR, bS, bT int32
	var aW, bU, bV, bW, cD, bX, bY, bZ, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cE, i3, i4, cF, i5, i6 int32
	var b0, cG, lt, lu, lv, cH, i7, i8, cI, i9, ja, jb, b1, b2 int32
	var lw, jc int64
	_, _, _, _, _ = jj, js, kx, kC, lv
	jd = m.G0
	b = jd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ea = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = je
	lw = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lw
	if l3 == 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto g
	}
	if b3 == 0 {
		goto af
	}
	eb = l1 + l2<<2
	switch l2 {
	case 0:
		goto bb
	case 1:
		goto ag
	case 2:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + 41739
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b4 + 26280
	jh = m.G26
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, b4+98397, b+16)
	a = m.M
h:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cI == 0 {
		goto w
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < i9 {
		goto w
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ja
	if ja != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
w:
	jb = m.G1
	Fn7935(m, jb+41729, 828, jb+1860)
	a = m.M
	b1 = b
	b2 = 0
i:
	m.G0 = b1 + 96
	return b2
g:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cH == 0 {
		goto h
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i7 {
		goto h
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = i8
	if i8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 41739
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG + 26280
	lt = m.G26
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, cG+98397, b+48)
	a = m.M
	goto g
be:
	b0 = aX + 2
	goto c
bf:
	b0 = aX + 3
	goto c
j:
	el = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[73])))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	if em < 1 {
		goto ah
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if jr != 20 {
		goto ah
	}
	en = m.G1
	eo = em + -1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[74]))) = eo
	aZ = *(*int32)(unsafe.Add(a, uint32(en+944148+eo<<2)+2832))
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(aZ))) = jc
	js = m.Env.PyObject_Init(m, aZ, b5)
	a = m.M
	m.Env.PyObject_GC_Track(m, aZ)
	a = m.M
	e = aZ
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cT
	eu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eu {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eu + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cS
	ev = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ev {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ev + 1
bi:
	ju = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[75])))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ex == 0 {
		goto bj
	}
	jw = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, cV, ew)
	a = m.M
	aQ = jw
bk:
	if aQ != 0 {
		goto bl
	}
	ey = 0
	bN = ey
	bO = ey
	bP = e
	bQ = 835
k:
	iE = bN
	iF = bO
	iG = bP
	iH = bQ
	iI = 0
bm:
	iJ = 0
	dR = iJ
	dS = iE
	dT = iF
	dU = iG
	dV = iH
	dW = iI
	dX = iJ
ai:
	dY = 0
	dZ = dR
	d0 = dS
	d1 = dY
	d2 = b
	d3 = dT
	d4 = dY
	d5 = dU
	d6 = dV
	d7 = dW
	d8 = dX
	d9 = dY
aj:
	iK = m.G1
	Fn7935(m, iK+41729, d6, iK+1860)
	a = m.M
	bR = dZ
	bS = d0
	bT = d1
	aW = d2
	bU = d3
	bV = d4
	bW = 0
	cD = d5
	bX = d7
	bY = d8
	bZ = d9
bn:
	if bS == 0 {
		goto x
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iL {
		goto x
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iM
	if iM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bU == 0 {
		goto y
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iN {
		goto y
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iO
	if iO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
y:
	if bX == 0 {
		goto z
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iP {
		goto z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iQ
	if iQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
z:
	if bY == 0 {
		goto A
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iR {
		goto A
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iS
	if iS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
A:
	if bR == 0 {
		goto B
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iT {
		goto B
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iU
	if iU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
B:
	if bV == 0 {
		goto C
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iV {
		goto C
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iW
	if iW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
C:
	if bT == 0 {
		goto D
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iX {
		goto D
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iY
	if iY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
D:
	if bZ == 0 {
		goto E
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iZ {
		goto E
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i0
	if i0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
E:
	i1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < i1 {
		goto ak
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = i2
	if i2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if cE == 0 {
		goto F
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < i3 {
		goto F
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = i4
	if i4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
F:
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if cF == 0 {
		b1 = aW
		b2 = bW
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i5 {
		b1 = aW
		b2 = bW
		goto i
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = i6
	if i6 != 0 {
		b1 = aW
		b2 = bW
		goto i
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	b1 = aW
	b2 = bW
	goto i
al:
	eg = (2 - l2) & 3
	if eg == 0 {
		cR = l2
		goto bo
	}
	cP = l2
	cQ = b + 72 + l2<<2
	eh = eg
bp:
	jm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if jm == 0 {
		b0 = cP
		goto c
	}
	ei = cP + 1
	ej = eh + -1
	if ej != 0 {
		cP = ei
		cQ = cQ + 4
		eh = ej
		goto bp
	}
	cR = ei
bo:
	if uint32(l2+1) < 3 {
		goto j
	}
	aX = cR
	aY = b + 72 + cR<<2
bq:
	jn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if jn == 0 {
		b0 = aX
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if jo != 0 {
		goto br
	}
	b0 = aX + 1
	goto c
bb:
	cO = 0
	jk = m.G1
	jl = Fn8095(m, l3, eb, b+80, cO, b+72, l2, b3, jk+41739, cO)
	a = m.M
	if jl < cO {
		goto g
	}
	goto al
af:
	if l2 != 2 {
		goto bd
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ee {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ee + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ef {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ef + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	goto j
ag:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ed {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ed + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = 0
	jf = m.G1
	jg = Fn8095(m, l3, eb, b+80, cL, b+72, l2, b3, jf+41739, cL)
	a = m.M
	if jg < cL {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto al
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ec {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ec + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cJ
	goto ag
br:
	jp = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if jp == 0 {
		goto be
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	if jq == 0 {
		goto bf
	}
	ek = aX + 4
	if ek != 2 {
		aX = ek
		aY = aY + 16
		goto bq
	}
	goto j
ah:
	cU = 0
	jt = *(*int32)(unsafe.Add(a, uint32(b5)+152))
	ep = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, b5, cU)
	a = m.M
	if ep != 0 {
		e = ep
		goto bg
	}
	eq = 828
	er = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if !(es <= 1073741823) {
		bN = cU
		bO = 0
		bP = er
		bQ = eq
		goto k
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	bN = cU
	bO = 0
	bP = et
	bQ = eq
	goto k
bj:
	jx = m.Env.PyObject_GetAttr(m, cV, ew)
	a = m.M
	aQ = jx
	goto bk
bl:
	ez = m.Env.PySet_New(m, aQ)
	a = m.M
	if ez != 0 {
		goto bw
	}
	ad = 0
	ig = ad
	ih = aQ
	ii = 835
	ij = ad
	ik = ad
	il = ad
	im = ad
	in = ad
	io = ad
	ip = ad
	iq = ad
bx:
	bq = ig
	br = ih
	bs = ii
	bt = ij
	bu = ik
	bv = il
	bw = im
	bx = in
	by = io
	bz = ip
	bA = iq
	bB = 0
l:
	ir = 0
	az = ir
	aA = bq
	aB = ir
	aC = br
	aD = bs
	aE = bt
	aF = bu
	aG = bv
	aH = bw
	aI = bx
	aJ = by
	aK = bz
	aL = bA
	aM = bB
d:
	is = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < is {
		J = az
		K = aA
		L = aB
		N = aD
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = aL
		W = aM
		goto a
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = it
	if it != 0 {
		J = az
		K = aA
		L = aB
		N = aD
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = aL
		W = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	J = az
	K = aA
	L = aB
	N = aD
	O = aE
	P = aF
	Q = aG
	R = aH
	S = aI
	T = aJ
	U = aK
	V = aL
	W = aM
a:
	if V == 0 {
		aN = J
		bC = K
		bD = b
		aO = L
		bE = e
		bF = N
		bG = O
		bH = P
		bI = Q
		bJ = R
		bK = S
		bL = T
		bM = U
		aP = W
		goto m
	}
	ak = J
	al = K
	am = b
	an = L
	ao = e
	ap = N
	aq = O
	ar = P
	as = Q
	at = R
	au = S
	av = T
	aw = U
	ax = V
	ay = W
b:
	iu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iu {
		aN = ak
		bC = al
		bD = am
		aO = an
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		bI = as
		bJ = at
		bK = au
		bL = av
		bM = aw
		aP = ay
		goto m
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iv
	if iv != 0 {
		aN = ak
		bC = al
		bD = am
		aO = an
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		bI = as
		bJ = at
		bK = au
		bL = av
		bM = aw
		aP = ay
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aN = ak
	bC = al
	bD = am
	aO = an
	bE = ao
	bF = ap
	bG = aq
	bH = ar
	bI = as
	bJ = at
	bK = au
	bL = av
	bM = aw
	aP = ay
m:
	if aP == 0 {
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iw {
		goto G
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ix
	if ix != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if aO == 0 {
		goto H
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iy {
		goto H
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iz
	if iz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	if aN == 0 {
		goto I
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iA {
		goto I
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iB
	if iB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	dZ = bK
	d0 = bG
	d1 = bC
	d2 = bD
	d3 = bH
	d4 = bL
	d5 = bE
	d6 = bF
	d7 = bI
	d8 = bJ
	d9 = bM
	goto aj
am:
	bN = g
	bO = iC
	bP = e
	bQ = iD
	goto k
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ez
	eC = 0
	a6 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[76])))
	jz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[77])))
	jA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[78])))
	jB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[79])))
	g = Fn7919(m, a6+815656, eC, jy, e, jz, jA, jB)
	a = m.M
	if g == 0 {
		bN = eC
		bO = 0
		bP = e
		bQ = 837
		goto k
	}
	eD = 0
	A = m.Env.PyList_New(m, eD)
	a = m.M
	if A == 0 {
		iC = eD
		iD = 841
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	jC = m.G22
	if eE == jC {
		goto by
	}
	jD = m.G16
	if eE != jD {
		goto bz
	}
by:
	eF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eF {
		eG = 0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF + 1
	eG = 0
bA:
	eI = 0
	B = a7
	cW = eG
bB:
	r = 0
	ae = eI
J:
	if cW != 0 {
		goto bC
	}
	jF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jG = m.G22
	eJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jF != jG {
		goto bD
	}
	if eJ <= ae {
		goto n
	}
	jH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(jH+ae<<2)))
	eK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if eK < 1073741824 {
		cZ = cX
		eM = eK
		goto ao
	}
	c0 = cX
ap:
	H = c0
	cC = ae + 1
bE:
	if r == 0 {
		goto K
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hZ {
		goto K
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	if h0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	dL = 0
	ac = Fn8207(m, g, H)
	a = m.M
	if ac == dL {
		a5 = H
		bh = dL
		goto o
	}
	lm = m.G33
	if ac == lm {
		goto aq
	}
	ln = m.G34
	if ac == ln {
		goto aq
	}
	lo = m.G5
	if ac != lo {
		goto bF
	}
aq:
	lp = m.G33
	h2 = base.B2i32(ac == lp)
bG:
	h3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h3 {
		goto ar
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h4
	if h4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	if h2 == 0 {
		r = H
		ae = cC
		goto J
	}
	lq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lq <= dM {
		goto bH
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < h5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = h5 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dM + 1
	lr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(lr+dM<<2))) = H
	r = H
	ae = cC
	goto J
as:
	bp = 0
	ig = bp
	ih = ia
	ii = ib
	ij = g
	ik = ic
	il = id
	im = bp
	in = bp
	io = bp
	ip = bp
	iq = ie
	goto bx
L:
	ia = dN
	ib = dO
	ic = dP
	id = 0
	ie = dQ
	goto as
bz:
	b6 = m.Env.PyObject_GetIter(m, a7)
	a = m.M
	if b6 == 0 {
		X = 0
		ak = X
		al = X
		am = b
		an = X
		ao = e
		ap = 841
		aq = g
		ar = X
		as = X
		at = X
		au = X
		av = X
		aw = X
		ax = A
		ay = X
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	if eH != 0 {
		eI = -1
		B = b6
		cW = eH
		goto bB
	}
	dN = b6
	dO = 841
	dP = 0
	dQ = A
	goto L
e:
	bo = 0
	bq = bo
	br = bi
	bs = bj
	bt = g
	bu = bk
	bv = bl
	bw = bo
	bx = bo
	by = bo
	bz = bo
	bA = bm
	bB = bn
	goto l
o:
	h6 = 841
	h7 = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h8 {
		goto at
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h9
	if h9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	bi = B
	bj = h6
	bk = h7
	bl = 0
	bm = A
	bn = bh
	goto e
bJ:
	a5 = H
	bh = dL
	goto o
bK:
	eX = 0
	s = m.Env.PyList_New(m, eX)
	a = m.M
	if s != 0 {
		goto bL
	}
	hX = 849
	hY = eX
bM:
	iE = g
	iF = f
	iG = e
	iH = hX
	iI = hY
	goto bm
bN:
	eW = 0
	if r == eW {
		goto bO
	}
	a5 = r
	bh = 0
	goto o
n:
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto au
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	if r == 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eR {
		goto M
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eS
	if eS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	eT = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eT {
		goto av
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = eU
	if eU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
av:
	eV = 0
	a8 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[80])))
	jM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[77])))
	jN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[78])))
	jO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[81])))
	f = Fn7919(m, a8+815672, eV, jL, e, jM, jN, jO)
	a = m.M
	if f != 0 {
		goto bK
	}
	iC = eV
	iD = 844
	goto am
bC:
	eN = m.T0[cW].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if eN != 0 {
		H = eN
		cC = ae
		goto bE
	}
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto n
	}
	jI = m.G37
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = Fn7959(m, eO, jJ)
	a = m.M
	if jK == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
ao:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eM + 1
	c0 = cZ
	goto ap
bD:
	if eJ <= ae {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B+16+ae<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eL {
		c0 = cY
		goto ap
	}
	cZ = cY
	eM = eL
	goto ao
bO:
	dN = B
	dO = 841
	dP = eW
	dQ = A
	goto L
bL:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jP = m.G22
	if eY == jP {
		goto bP
	}
	jQ = m.G16
	if eY != jQ {
		goto bQ
	}
bP:
	eZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eZ {
		e0 = 0
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eZ + 1
	e0 = 0
bR:
	e2 = 0
	t = a9
	c2 = e0
bS:
	u = 0
	ag = e2
N:
	if c2 != 0 {
		goto bT
	}
	jS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jT = m.G22
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if jS != jT {
		goto bU
	}
	if e3 <= ag {
		goto p
	}
	jU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(jU+ag<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if e4 < 1073741824 {
		c5 = c3
		e6 = e4
		goto aw
	}
	c6 = c3
ax:
	G = c6
	cB = ag + 1
bV:
	if u == 0 {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	dH = 0
	ab = Fn8206(m, f, G)
	a = m.M
	if ab == dH {
		a3 = G
		a4 = dH
		goto q
	}
	lf = m.G33
	if ab == lf {
		goto ay
	}
	lg = m.G34
	if ab == lg {
		goto ay
	}
	lh = m.G5
	if ab != lh {
		goto bW
	}
ay:
	li = m.G33
	hR = base.B2i32(ab == li)
bX:
	hS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hS {
		goto az
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hT
	if hT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	if hR != 0 {
		u = G
		ag = cB
		goto N
	}
	lj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lj <= dI {
		goto bY
	}
	hU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hU {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hU + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dI + 1
	lk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(lk+dI<<2))) = G
	u = G
	ag = cB
	goto N
bQ:
	b7 = m.Env.PyObject_GetIter(m, a9)
	a = m.M
	if b7 == 0 {
		af = 0
		ak = af
		al = af
		am = b
		an = af
		ao = e
		ap = 849
		aq = g
		ar = f
		as = af
		at = af
		au = af
		av = af
		aw = af
		ax = s
		ay = af
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jR)+112))
	if e1 != 0 {
		e2 = -1
		t = b7
		c2 = e1
		goto bS
	}
	dN = b7
	dO = 849
	dP = f
	dQ = s
	goto L
q:
	dJ = 849
	dK = 0
	hV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hV {
		bi = t
		bj = dJ
		bk = f
		bl = dK
		bm = s
		bn = a4
		goto e
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hW
	if hW != 0 {
		bi = t
		bj = dJ
		bk = f
		bl = dK
		bm = s
		bn = a4
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bi = t
	bj = dJ
	bk = f
	bl = dK
	bm = s
	bn = a4
	goto e
b0:
	a3 = G
	a4 = dH
	goto q
b1:
	c8 = 0
	d = m.Env.PyList_New(m, c8)
	a = m.M
	if d != 0 {
		goto b2
	}
	dR = c8
	dS = g
	dT = f
	dU = e
	dV = 853
	dW = i
	dX = 0
	goto ai
b3:
	ff = 0
	if u == ff {
		goto b4
	}
	a3 = u
	a4 = 0
	goto q
p:
	e9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e9 {
		goto aA
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	if u == 0 {
		goto P
	}
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto P
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	fd = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fd {
		goto aB
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = fe
	if fe != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aB:
	jY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = m.Env.PySet_New(m, jY)
	a = m.M
	if i != 0 {
		goto b1
	}
	hX = 852
	hY = 0
	goto bM
bT:
	e7 = m.T0[c2].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if e7 != 0 {
		G = e7
		cB = ag
		goto bV
	}
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto p
	}
	jV = m.G37
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = Fn7959(m, e8, jW)
	a = m.M
	if jX == 0 {
		goto b3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aw:
	*(*int32)(unsafe.Add(a, uint32(c5))) = e6 + 1
	c6 = c5
	goto ax
bU:
	if e3 <= ag {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(t+16+ag<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < e5 {
		c6 = c4
		goto ax
	}
	c5 = c4
	e6 = e5
	goto aw
b4:
	ia = t
	ib = 849
	ic = f
	id = ff
	ie = s
	goto as
b2:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	jZ = m.G22
	if fg == jZ {
		goto b5
	}
	j0 = m.G16
	if fg != j0 {
		goto b6
	}
b5:
	fh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fh {
		fi = 0
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fh + 1
	fi = 0
b7:
	j = ba
	c9 = fi
	fk = 0
b8:
	b9 = 0
	C = b9
	v = b9
	w = b9
	k = b9
	Y = fk
r:
	if c9 != 0 {
		goto b9
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j3 = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if j2 != j3 {
		goto ca
	}
	if fl <= Y {
		goto s
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	da = *(*int32)(unsafe.Add(a, uint32(j4+Y<<2)))
	fm = *(*int32)(unsafe.Add(a, uint32(da)))
	if fm < 1073741824 {
		fo = fm
		dc = da
		goto aC
	}
	dd = da
aD:
	h = dd
	bc = Y + 1
cb:
	if C == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto Q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	di = 0
	c = m.Env.PyList_New(m, di)
	a = m.M
	if c != 0 {
		goto cc
	}
	fQ = 0
	ak = di
	al = v
	am = b
	an = fQ
	ao = e
	ap = 855
	aq = g
	ar = f
	as = i
	at = d
	au = h
	av = w
	aw = k
	ax = j
	ay = fQ
	goto b
b6:
	b8 = m.Env.PyObject_GetIter(m, ba)
	a = m.M
	if b8 == 0 {
		dR = c8
		dS = g
		dT = f
		dU = e
		dV = 854
		dW = i
		dX = d
		goto ai
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(j1)+112))
	if fj != 0 {
		j = b8
		c9 = fj
		fk = -1
		goto b8
	}
	aR = 0
	ak = aR
	al = aR
	am = b
	an = aR
	ao = e
	ap = 854
	aq = g
	ar = f
	as = i
	at = d
	au = aR
	av = aR
	aw = aR
	ax = b8
	ay = aR
	goto b
aE:
	J = 0
	K = o
	L = hM
	N = hN
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = k
	V = j
	W = n
	goto a
R:
	az = 0
	aA = o
	aB = dE
	aC = dF
	aD = dG
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = n
	goto d
S:
	dD = 0
	if cy == dD {
		J = cw
		K = cx
		L = dD
		N = cz
		O = g
		P = f
		Q = i
		R = d
		S = h
		T = c
		U = k
		V = j
		W = cA
		goto a
	}
	az = cw
	aA = cx
	aB = dD
	aC = cy
	aD = cz
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = cA
	goto d
cd:
	hK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hK {
		goto aF
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hL
	if hL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aF:
	cw = y
	cx = o
	cy = l
	cz = 858
	cA = n
	goto S
s:
	fr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fr {
		goto aG
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fs
	if fs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aG:
	ft = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[78])))
	df = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[82])))
	j9 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, j8, df, j9)
	a = m.M
	if bb == 0 {
		goto ce
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fu {
		ah = bb
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fu + 1
	ah = bb
aH:
	kd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ke = m.G32
	if kd == ke {
		goto cf
	}
	a0 = ah
	fB = -2147483647
	aS = 0
	fC = b + 84
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	kf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kf
	kg = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[83])))
	if aT == 0 {
		fM = a0
		fN = aS
		goto ch
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fD {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fD + 1
ci:
	fE = m.Env.PyObject_Vectorcall(m, a0, fC, fB, aT)
	a = m.M
	if aS == 0 {
		goto T
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fF {
		goto T
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fG
	if fG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
T:
	fH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fH {
		goto aI
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fI
	if fI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aI:
	fJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aJ:
	if fE != 0 {
		goto cj
	}
	fL = 0
	fM = fL
	fN = fL
ch:
	aN = 0
	bC = v
	bD = b
	aO = fM
	bE = e
	bF = 868
	bG = g
	bH = f
	bI = i
	bJ = d
	bK = C
	bL = w
	bM = k
	aP = fN
	goto m
b9:
	fp = m.T0[c9].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if fp != 0 {
		h = fp
		bc = Y
		goto cb
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto s
	}
	j5 = m.G37
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = Fn7959(m, fq, j6)
	a = m.M
	if j7 != 0 {
		goto ck
	}
	de = 0
	ak = de
	al = v
	am = b
	an = de
	ao = e
	ap = 854
	aq = g
	ar = f
	as = i
	at = d
	au = C
	av = w
	aw = k
	ax = j
	ay = de
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(dc))) = fo + 1
	dd = dc
	goto aD
ca:
	if fl <= Y {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(j+16+Y<<2)))
	fn = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fn {
		dd = db
		goto aD
	}
	fo = fn
	dc = db
	goto aC
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aK:
	dZ = C
	d0 = g
	d1 = v
	d2 = b
	d3 = f
	d4 = w
	d5 = e
	d6 = 868
	d7 = i
	d8 = d
	d9 = k
	goto aj
ce:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cl
	}
	ka = m.G8
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fv, kb)
	a = m.M
	if kc == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fw = Fn7933(m, df)
	a = m.M
	if fw == 0 {
		goto aK
	}
	ah = fw
	goto aH
cf:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fx {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fx + 1
cm:
	fy = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fy {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fy + 1
cn:
	fz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fz {
		goto aL
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fA
	if fA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aL:
	a0 = dg
	fB = 2
	aS = dh
	fC = b + 80
	goto cg
cj:
	bR = C
	bS = g
	bT = v
	aW = b
	bU = f
	bV = w
	bW = fE
	cD = e
	bX = i
	bY = d
	bZ = k
	goto bn
cc:
	if w == 0 {
		goto U
	}
	fR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fR {
		goto U
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fS
	if fS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fT + 1
co:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fU
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	D = m.Env.PyObject_VectorcallMethod(m, ki, b+80, int32(-2147483647), fU)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fV {
		goto aM
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fW
	if fW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	if D == 0 {
		fX = 0
		ak = di
		al = v
		am = b
		an = fX
		ao = e
		ap = 856
		aq = g
		ar = f
		as = i
		at = d
		au = h
		av = c
		aw = k
		ax = j
		ay = fX
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kj = m.G22
	if fY == kj {
		goto cp
	}
	kk = m.G16
	if fY != kk {
		goto cq
	}
cp:
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if fZ <= 1073741823 {
		goto cr
	}
	n = D
	ce = 0
	bd = 0
V:
	p = v
	I = ce
f:
	if bd != 0 {
		goto cs
	}
	kn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ko = m.G22
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if kn != ko {
		goto ct
	}
	if f7 <= I {
		goto t
	}
	kp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(kp+I<<2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if f8 < 1073741824 {
		ga = f8
		dm = dk
		goto aN
	}
	dn = dk
aO:
	a2 = I + 1
	o = dn
cu:
	if p == 0 {
		goto W
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g6 {
		goto W
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g7
	if g7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g9 = m.Env.PySet_Contains(m, g8, o)
	a = m.M
	if -1 < g9 {
		hc = g9
		goto aP
	}
	ha = 0
	hb = Fn8129(m, g8, o)
	a = m.M
	if ha <= hb {
		hc = hb
		goto aP
	}
	hM = ha
	hN = 857
	goto aE
aQ:
	if 1073741823 < dj {
		n = cb
		ce = cc
		bd = cd
		goto V
	}
	f6 = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f6
	if f6 != 0 {
		n = cb
		ce = cc
		bd = cd
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = cb
	ce = cc
	bd = cd
	goto V
cq:
	f2 = 856
	f3 = 0
	ca = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if ca != 0 {
		goto cv
	}
	f4 = 0
	az = f4
	aA = v
	aB = f3
	aC = D
	aD = f2
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = f4
	goto d
cr:
	f0 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	f1 = 0
	dj = f0
	cb = D
	cc = f1
	cd = f1
	goto aQ
cv:
	kl = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(kl)+112))
	if f5 == 0 {
		az = 0
		aA = v
		aB = f3
		aC = D
		aD = f2
		aE = g
		aF = f
		aG = i
		aH = d
		aI = h
		aJ = c
		aK = k
		aL = j
		aM = ca
		goto d
	}
	km = *(*int32)(unsafe.Add(a, uint32(D)))
	dj = km
	cb = ca
	cc = -1
	cd = f5
	goto aQ
aR:
	g5 = 0
	J = g5
	K = p
	L = g5
	N = g3
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = k
	V = j
	W = g4
	goto a
t:
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto aS
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aS:
	kt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kt != 0 {
		goto cw
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gf <= cf {
		goto aT
	}
	if cf <= gf>>1 {
		goto aT
	}
	gg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gg {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gg + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cf + 1
	ku = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ku+cf<<2))) = h
	g1 = p
	g2 = k
cy:
	C = h
	v = g1
	w = c
	k = g2
	Y = bc
	goto r
cs:
	gb = m.T0[bd].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if gb != 0 {
		a2 = I
		o = gb
		goto cu
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto t
	}
	kq = m.G37
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = Fn7959(m, gc, kr)
	a = m.M
	if ks != 0 {
		goto cz
	}
	g3 = 856
	g4 = n
	goto aR
aN:
	*(*int32)(unsafe.Add(a, uint32(dm))) = ga + 1
	dn = dm
	goto aO
ct:
	if f7 <= I {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n+16+I<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < f9 {
		dn = dl
		goto aO
	}
	ga = f9
	dm = dl
	goto aN
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
cw:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
cA:
	gi = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[85])))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[86])))
	kx = m.Env.PyObject_GetOptionalAttr(m, kw, gj, b+80)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto cB
	}
	gk = 863
	do = 0
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == do {
		goto cC
	}
	bq = p
	br = c
	bs = gk
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = do
	goto l
aT:
	kv = m.Env.PyList_Append(m, d, h)
	a = m.M
	if kv != -1 {
		C = h
		v = p
		w = c
		Y = bc
		goto r
	}
	g3 = 860
	g4 = 0
	goto aR
cB:
	kD = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kE = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[87])))
	if aU != 0 {
		goto cD
	}
	gu = a1
	gv = c
cE:
	cw = gu
	cx = p
	cy = gv
	cz = 863
	cA = 0
	goto S
cC:
	*(*int32)(unsafe.Add(a, uint32(b))) = gj
	kz = m.G1
	kA = m.G9
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, kz+68755, b)
	a = m.M
	bq = p
	br = c
	bs = gk
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = do
	goto l
cF:
	gw = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gw {
		goto aU
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gx
	if gx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aU:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		gz = dp
		goto cG
	}
	gy = dp + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gy
	gz = gy
cG:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kH < 1 {
		cm = p
		dw = gz
		cn = k
		goto aV
	}
	be = p
	ch = k
	dq = 0
cH:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(kI+dq<<2)))
	gA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gA {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gA + 1
cI:
	if be == 0 {
		goto X
	}
	gB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	gD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kJ = m.G22
	if gD == kJ {
		goto cJ
	}
	kK = m.G16
	if gD != kK {
		goto cK
	}
cJ:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gF {
		E = q
		dr = gE
		cj = gE
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gF + 1
	gG = 0
	E = q
	dr = gG
	cj = gG
aW:
	gK = dq + 1
	ai = dr
	Z = ch
Y:
	if cj != 0 {
		goto cL
	}
	kM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kN = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if kM != kN {
		goto cM
	}
	if gL <= ai {
		goto u
	}
	kO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(kO+ai<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gM < 1073741824 {
		du = ds
		gO = gM
		goto aX
	}
	dv = ds
aY:
	aa = dv
	ck = ai + 1
cN:
	if Z == 0 {
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	gV = 0
	gW = m.Env.PySequence_Contains(m, d, aa)
	a = m.M
	if gV <= gW {
		goto cO
	}
	g0 = 866
cP:
	J = gV
	K = q
	L = E
	N = g0
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = aa
	V = j
	W = c
	goto a
cD:
	gl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gl {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gl + 1
cQ:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[88])))
	cg = m.Env.PyObject_VectorcallMethod(m, kG, b+80, int32(-2147483647), aU)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gm {
		goto aZ
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gn
	if gn != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	gp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gp {
		goto a0
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gq
	if gq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	gr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a1:
	if cg != 0 {
		goto cF
	}
	gt = 0
	gu = gt
	gv = gt
	goto cE
aV:
	if 1073741823 < dw {
		C = h
		v = cm
		w = c
		k = cn
		Y = bc
		goto r
	}
	gZ = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ
	if gZ != 0 {
		C = h
		v = cm
		w = c
		k = cn
		Y = bc
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g1 = cm
	g2 = cn
	goto cy
cR:
	g0 = 867
	goto cP
cK:
	gH = 865
	gI = 0
	ci = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if ci == 0 {
		J = gI
		K = q
		L = 0
		N = gH
		O = g
		P = f
		Q = i
		R = d
		S = h
		T = c
		U = ch
		V = j
		W = c
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(kL)+112))
	if gJ != 0 {
		E = ci
		dr = -1
		cj = gJ
		goto aW
	}
	J = gI
	K = q
	L = ci
	N = gH
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = ch
	V = j
	W = c
	goto a
u:
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		goto a2
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	kS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gK < kS {
		be = q
		ch = Z
		dq = gK
		goto cH
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = q
	dw = kT
	cn = Z
	goto aV
cL:
	gP = m.T0[cj].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if gP != 0 {
		aa = gP
		ck = ai
		goto cN
	}
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto u
	}
	kP = m.G37
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn7959(m, gQ, kQ)
	a = m.M
	if kR != 0 {
		goto cS
	}
	J = 0
	K = q
	L = E
	N = 865
	O = g
	P = f
	Q = i
	R = d
	S = h
	T = c
	U = Z
	V = j
	W = c
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(du))) = gO + 1
	dv = du
	goto aY
cM:
	if gL <= ai {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(E+16+ai<<2)))
	gN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gN {
		dv = dt
		goto aY
	}
	du = dt
	gO = gN
	goto aX
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cO:
	if gW != 0 {
		ai = ck
		Z = aa
		goto Y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gX <= cl {
		goto a3
	}
	if cl <= gX>>1 {
		goto a3
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gY {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl + 1
	kU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kU+cl<<2))) = aa
	ai = ck
	Z = aa
	goto Y
a3:
	kV = m.Env.PyList_Append(m, d, aa)
	a = m.M
	if kV != -1 {
		ai = ck
		Z = aa
		goto Y
	}
	goto cR
aP:
	if hc != 0 {
		p = o
		I = a2
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hd {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hd + 1
cU:
	he = m.Env.PyObject_IsSubclass(m, aV, o)
	a = m.M
	if he == -1 {
		dE = 0
		dF = aV
		dG = 857
		goto R
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hf {
		goto a4
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hg
	if hg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a4:
	if he == 0 {
		p = o
		I = a2
		goto f
	}
	hh = 0
	l = m.Env.PyList_New(m, hh)
	a = m.M
	if l == 0 {
		hM = hh
		hN = 858
		goto aE
	}
	kW = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[75])))
	kX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if hj == 0 {
		goto cV
	}
	kY = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, o, hi)
	a = m.M
	x = kY
cW:
	co = 858
	if x != 0 {
		goto cX
	}
	bq = o
	br = l
	bs = co
	bt = g
	bu = f
	bv = i
	bw = d
	bx = h
	by = c
	bz = k
	bA = j
	bB = n
	goto l
cV:
	kZ = m.Env.PyObject_GetAttr(m, o, hi)
	a = m.M
	x = kZ
	goto cW
cX:
	hk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k0 = m.G22
	if hk == k0 {
		goto cY
	}
	k1 = m.G16
	if hk != k1 {
		goto cZ
	}
cY:
	hl = *(*int32)(unsafe.Add(a, uint32(x)))
	if hl <= 1073741823 {
		goto c0
	}
	ct = 0
	y = x
	bf = 0
aa:
	aj = ct
	z = 0
ab:
	if bf != 0 {
		goto c1
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k5 = m.G22
	hq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if k4 != k5 {
		goto c2
	}
	if hq <= aj {
		goto v
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(k6+aj<<2)))
	hr = *(*int32)(unsafe.Add(a, uint32(dy)))
	if hr < 1073741824 {
		dA = dy
		ht = hr
		goto a5
	}
	dB = dy
a6:
	cv = aj + 1
	F = dB
c3:
	if z == 0 {
		goto ac
	}
	hE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hE {
		goto ac
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hF
	if hF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	hG = m.Env.PySet_Contains(m, i, F)
	a = m.M
	if -1 < hG {
		hI = hG
		goto c4
	}
	hH = Fn8129(m, i, F)
	a = m.M
	if hH < 0 {
		bg = F
		goto ad
	}
	hI = hH
c4:
	if hI != 1 {
		aj = cv
		z = F
		goto ab
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lc <= dC {
		goto c5
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hJ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hJ + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dC + 1
	ld = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(ld+dC<<2))) = F
	aj = cv
	z = F
	goto ab
a7:
	if 1073741823 < dx {
		ct = cq
		y = cr
		bf = cs
		goto aa
	}
	hp = dx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		ct = cq
		y = cr
		bf = cs
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ct = cq
	y = cr
	bf = cs
	goto aa
cZ:
	cp = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if cp == 0 {
		dE = x
		dF = l
		dG = co
		goto R
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	if ho != 0 {
		goto c7
	}
	az = cp
	aA = o
	aB = x
	aC = l
	aD = co
	aE = g
	aF = f
	aG = i
	aH = d
	aI = h
	aJ = c
	aK = k
	aL = j
	aM = n
	goto d
c0:
	hm = hl + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	hn = 0
	cq = hn
	cr = x
	dx = hm
	cs = hn
	goto a7
c7:
	k3 = *(*int32)(unsafe.Add(a, uint32(x)))
	cq = -1
	cr = cp
	dx = k3
	cs = ho
	goto a7
ad:
	goto cd
c8:
	bg = F
	goto ad
a8:
	hC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hC {
		p = o
		I = a2
		goto f
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hD
	if hD != 0 {
		p = o
		I = a2
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
	I = a2
	goto f
c9:
	if z != 0 {
		bg = z
		goto ad
	}
	cw = y
	cx = o
	cy = l
	cz = 858
	cA = n
	goto S
v:
	hw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hw {
		goto a9
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hx
	if hx != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	if z == 0 {
		goto ae
	}
	hy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hy {
		goto ae
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hz
	if hz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hA <= cu {
		goto ba
	}
	if cu <= hA>>1 {
		goto ba
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hB {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hB + 1
da:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(la+cu<<2))) = l
	goto a8
c1:
	hu = m.T0[bf].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if hu != 0 {
		cv = aj
		F = hu
		goto c3
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto v
	}
	k7 = m.G37
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = Fn7959(m, hv, k8)
	a = m.M
	if k9 == 0 {
		goto c9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a5:
	*(*int32)(unsafe.Add(a, uint32(dA))) = ht + 1
	dB = dA
	goto a6
c2:
	if hq <= aj {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y+16+aj<<2)))
	hs = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hs {
		dB = dz
		goto a6
	}
	dA = dz
	ht = hs
	goto a5
ba:
	lb = m.Env.PyList_Append(m, c, l)
	a = m.M
	if lb != -1 {
		goto a8
	}
	dE = 0
	dF = l
	dG = co
	goto R
c5:
	le = m.Env.PyList_Append(m, l, F)
	a = m.M
	if le == 0 {
		aj = cv
		z = F
		goto ab
	}
	goto c8
bW:
	hQ = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= hQ {
		hR = hQ
		goto bX
	}
	a3 = G
	a4 = ab
	goto q
bY:
	ll = m.Env.PyList_Append(m, s, G)
	a = m.M
	if ll == 0 {
		u = G
		ag = cB
		goto N
	}
	goto b0
bF:
	h1 = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if 0 <= h1 {
		h2 = h1
		goto bG
	}
	a5 = H
	bh = ac
	goto o
bH:
	ls = m.Env.PyList_Append(m, A, H)
	a = m.M
	if ls == 0 {
		r = H
		ae = cC
		goto J
	}
	goto bJ
at:
	bi = B
	bj = h6
	bk = h7
	bl = 0
	bm = A
	bn = bh
	goto e
}
func Fn9071(m *base.Module) int32 {
	a := m.M
	var bU, b, aC, c, al, bV, bW, bX, bY, bZ, aD, w, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, aE, am, b8, b9, ca, cb, cc, aF, D, cd, ce, cf int32
	var cg, ch, ci, cj, aG, E, ck, cl, cm, cn, co, cp, cq, aH, k, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, aI, x, cB, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, F, cJ, cK, cL, cM, cN, cO, cP, aK, y, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aL, q, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, aM, r, c7, c8, c9, da, db, dc, dd, de, df, aN, f, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aO, G, dv int32
	var dw, dx, dy, dz, dA, dB, aP, W, dC, dD, dE, dF, dG, dH, aQ, an int32
	var dI, dJ, dK, dL, dM, aR, ao, dN, dO, dP, dQ, dR, aS, ap, dS, dT int32
	var dU, dV, dW, aT, aq, dX, dY, dZ, d0, d1, aU, H, d2, d3, d4, d5 int32
	var d6, d7, d8, aV, I, d9, ea, eb, ec, ed, ee, ef, aW, J, eg, eh int32
	var ei, ej, ek, el, em, aX, z, en, eo, ep, eq, er, es, et, eu, aY int32
	var X, ev, ew, ex, ey, ez, eA, aZ, s, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, a0, i, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, a1 int32
	var t, eV, eW, eX, eY, eZ, e0, e1, e2, e3, a2, A, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, a3, K, fc, fd, fe, ff, fg, fh, fi, a4, Y, fj int32
	var fk, fl, fm, fn, fo, a5, L, fp, fq, fr, fs, ft, fu, fv, a6, B int32
	var fw, fx, fy, fz, fA, fB, fC, fD, a7, N, fE, fF, fG, fH, fI, fJ int32
	var fK, a8, ar, fL, fM, fN, fO, fP, a9, C, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, ba, as, fY, fZ, f0, f1, f2, bb, at, f3, f4, f5, f6, f7 int32
	var bc, au, f8, f9, ga, gb, gc, bd, av, gd, ge, gf, gg, gh, be, aw int32
	var gi, gj, gk, gl, gm, bf, Z, gn, gp, gq, gr, gs, gt, bg, ax, gu int32
	var gv, gw, gx, gy, bh, O, gz, gA, gB, gC, gD, gE, gF, bi, j, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, bj, l, gR, gS, gT, gU int32
	var gV, bk, gW, gX, gY, gZ, bl, u, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, bm, aa, g9, ha, hb, hc, hd, he, bn, ab, hf, hg, hh, hi, hj int32
	var hk, bo, g, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, bp, ay, hA, hB, hC, hD, hE, bq, ac, hF, hG, hH, hI, hJ int32
	var hK, br, P, hL, hM, hN, hO, hP, hQ, hR, bs, v, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, bt, ad, h1, h2, h3, h4, h5, h6, bu, n, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, bv, d, ii, ij, ik, il, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, bw, ae, iy, iz, iA int32
	var iB, iC, iD, bx, Q, iE, iF, iG, iH, iI, iJ, iK, by, R, iL, iM int32
	var iN, iO, iP, iQ, iR, bz, S, iS, iT, iU, iV, iW, iX, iY, bA, o int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, bB, T, i9, ja, jb, jc int32
	var jd, je, jf, bC, p, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, bD int32
	var e, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, bE, jB, jC, jD int32
	var jE, bF, af, jF, jG, jH, jI, jJ, jK, bG, h, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, bH, ag, jX, jY, jZ, j0, j1, j2, bI int32
	var ah, j3, j4, j5, j6, j7, j8, bJ, U, j9, ka, kb, kc, kd, ke, kf int32
	var bK, ai, kg, kh, ki, kj, kk, kl, bL, aj, km, kn, ko, kp, kq, kr int32
	var bM, ak, ks, kt, ku, kv, kw, kx, bN, V, ky, kz, kA, kB, kC, kD int32
	var kE, bO, bP, bQ, aA, bR, aB, bS, bT, az int32
	bU = m.G0
	b = bU - 352
	m.G0 = b
	aC = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		az = aC
		goto b
	}
	al = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[91])))
	bY = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[92])))
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[93])))
	aD = Fn9100(m, b+284, b+288, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[94]))) = aD
	if aD == 0 {
		goto a
	}
	w = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101])))
	aE = Fn9100(m, b+280, b+288, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102]))) = aE
	if aE == 0 {
		goto a
	}
	am = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[91])))
	cb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[92])))
	cc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	aF = Fn9100(m, b+276, b+288, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[106]))) = aF
	if aF == 0 {
		goto a
	}
	D = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	aG = Fn9100(m, b+272, b+288, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[113]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119])))
	aH = Fn9100(m, b+268, b+288, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	aI = Fn9100(m, b+264, b+288, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	aJ = Fn9100(m, b+260, b+288, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135]))) = aJ
	if aJ == 0 {
		goto a
	}
	F = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91])))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[141])))
	aK = Fn9100(m, b+256, b+288, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[142]))) = aK
	if aK == 0 {
		goto a
	}
	y = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	aL = Fn9100(m, b+252, b+288, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147]))) = aL
	if aL == 0 {
		goto a
	}
	q = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	aM = Fn9100(m, b+248, b+288, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	aN = Fn9100(m, b+244, b+288, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162]))) = aN
	if aN == 0 {
		goto a
	}
	f = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	aO = Fn9100(m, b+240, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = aO
	if aO == 0 {
		goto a
	}
	G = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[175])))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[176])))
	aP = Fn9100(m, b+236, b+288, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[177]))) = aP
	if aP == 0 {
		goto a
	}
	W = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	dG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[179])))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[180])))
	aQ = Fn9100(m, b+232, b+288, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[181]))) = aQ
	if aQ == 0 {
		goto a
	}
	an = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	dL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[183])))
	dM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[184])))
	aR = Fn9100(m, b+228, b+288, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[185]))) = aR
	if aR == 0 {
		goto a
	}
	ao = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[187])))
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[188])))
	aS = Fn9100(m, b+224, b+288, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[189]))) = aS
	if aS == 0 {
		goto a
	}
	ap = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[91])))
	dV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[96])))
	dW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[191])))
	aT = Fn9100(m, b+220, b+288, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[192]))) = aT
	if aT == 0 {
		goto a
	}
	aq = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[91])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[194])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[195])))
	aU = Fn9100(m, b+216, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[196]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200])))
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[201])))
	aV = Fn9100(m, b+212, b+288, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[202]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[205])))
	ef = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[206])))
	aW = Fn9100(m, b+208, b+288, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210])))
	em = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[211])))
	aX = Fn9100(m, b+204, b+288, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[212]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = er
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91])))
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[216])))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[217])))
	aY = Fn9100(m, b+200, b+288, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[218]))) = aY
	if aY == 0 {
		goto a
	}
	X = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[221])))
	eA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[222])))
	aZ = Fn9100(m, b+196, b+288, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[223]))) = aZ
	if aZ == 0 {
		goto a
	}
	s = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	eI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[227])))
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
	a0 = Fn9100(m, b+192, b+288, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[229]))) = a0
	if a0 == 0 {
		goto a
	}
	i = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eU
	a1 = Fn9100(m, b+188, b+288, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236]))) = a1
	if a1 == 0 {
		goto a
	}
	t = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[240])))
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[241])))
	a2 = Fn9100(m, b+184, b+288, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[242]))) = a2
	if a2 == 0 {
		goto a
	}
	A = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[91])))
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[244])))
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[245])))
	a3 = Fn9100(m, b+180, b+288, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[246]))) = a3
	if a3 == 0 {
		goto a
	}
	K = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[91])))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	a4 = Fn9100(m, b+176, b+288, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[251]))) = a4
	if a4 == 0 {
		goto a
	}
	Y = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[91])))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[253])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[254])))
	a5 = Fn9100(m, b+172, b+288, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[255]))) = a5
	if a5 == 0 {
		goto a
	}
	L = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
	fu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[258])))
	fv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[259])))
	a6 = Fn9100(m, b+168, b+288, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[260]))) = a6
	if a6 == 0 {
		goto a
	}
	B = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	a7 = Fn9100(m, b+164, b+288, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[264]))) = a7
	if a7 == 0 {
		goto a
	}
	N = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[266])))
	fK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[267])))
	a8 = Fn9100(m, b+160, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[268]))) = a8
	if a8 == 0 {
		goto a
	}
	ar = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[91])))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[270])))
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[271])))
	a9 = Fn9100(m, b+156, b+288, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[272]))) = a9
	if a9 == 0 {
		goto a
	}
	C = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[91])))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[275])))
	fX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[276])))
	ba = Fn9100(m, b+152, b+288, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[277]))) = ba
	if ba == 0 {
		goto a
	}
	as = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[91])))
	f1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[279])))
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[280])))
	bb = Fn9100(m, b+148, b+288, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[281]))) = bb
	if bb == 0 {
		goto a
	}
	at = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[91])))
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[283])))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[284])))
	bc = Fn9100(m, b+144, b+288, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[285]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[91])))
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[287])))
	gc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[288])))
	bd = Fn9100(m, b+140, b+288, ga, gb, gc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[289]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[91])))
	gg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[291])))
	gh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[292])))
	be = Fn9100(m, b+136, b+288, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[293]))) = be
	if be == 0 {
		goto a
	}
	aw = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[91])))
	gl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[295])))
	gm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[296])))
	bf = Fn9100(m, b+132, b+288, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[297]))) = bf
	if bf == 0 {
		goto a
	}
	Z = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	gs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[301])))
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[302])))
	bg = Fn9100(m, b+128, b+288, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[303]))) = bg
	if bg == 0 {
		goto a
	}
	ax = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[91])))
	gx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[306])))
	gy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[307])))
	bh = Fn9100(m, b+124, b+288, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[308]))) = bh
	if bh == 0 {
		goto a
	}
	O = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[91])))
	gE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[312])))
	gF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[313])))
	bi = Fn9100(m, b+120, b+288, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[314]))) = bi
	if bi == 0 {
		goto a
	}
	j = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[321])))
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gQ
	bj = Fn9100(m, b+116, b+288, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323]))) = bj
	if bj == 0 {
		goto a
	}
	l = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gV
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bk
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	gY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[326])))
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[327])))
	bl = Fn9100(m, b+112, b+288, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[328]))) = bl
	if bl == 0 {
		goto a
	}
	u = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	g7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[331])))
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[332])))
	bm = Fn9100(m, b+108, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333]))) = bm
	if bm == 0 {
		goto a
	}
	aa = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[91])))
	hd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[336])))
	he = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[337])))
	bn = Fn9100(m, b+104, b+288, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[338]))) = bn
	if bn == 0 {
		goto a
	}
	ab = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[91])))
	hj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[341])))
	hk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[342])))
	bo = Fn9100(m, b+100, b+288, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[343]))) = bo
	if bo == 0 {
		goto a
	}
	g = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	hy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[351])))
	hz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[352])))
	bp = Fn9100(m, b+96, b+288, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353]))) = bp
	if bp == 0 {
		goto a
	}
	ay = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	hD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[355])))
	hE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[356])))
	bq = Fn9100(m, b+92, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[357]))) = bq
	if bq == 0 {
		goto a
	}
	ac = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[91])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[344])))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[360])))
	br = Fn9100(m, b+88, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[361]))) = br
	if br == 0 {
		goto a
	}
	P = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[91])))
	hQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[183])))
	hR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[363])))
	bs = Fn9100(m, b+84, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[364]))) = bs
	if bs == 0 {
		goto a
	}
	v = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	hZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[367])))
	h0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[368])))
	bt = Fn9100(m, b+80, b+288, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[369]))) = bt
	if bt == 0 {
		goto a
	}
	ad = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[371])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[372])))
	bu = Fn9100(m, b+76, b+288, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[373]))) = bu
	if bu == 0 {
		goto a
	}
	n = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	ig = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[380])))
	ih = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[381])))
	bv = Fn9100(m, b+72, b+288, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[382]))) = bv
	if bv == 0 {
		goto a
	}
	d = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = il
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[391])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[392])))
	bw = Fn9100(m, b+68, b+288, iv, iw, ix, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[393]))) = bw
	if bw == 0 {
		goto a
	}
	ae = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[91])))
	iC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[395])))
	iD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[396])))
	bx = Fn9100(m, b+64, b+288, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[397]))) = bx
	if bx == 0 {
		goto a
	}
	Q = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[400])))
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[401])))
	by = Fn9100(m, b+60, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[402]))) = by
	if by == 0 {
		goto a
	}
	R = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	iQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[404])))
	iR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[405])))
	bz = Fn9100(m, b+56, b+288, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[406]))) = bz
	if bz == 0 {
		goto a
	}
	S = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[91])))
	iX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[408])))
	iY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[405])))
	bA = Fn9100(m, b+52, b+288, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[409]))) = bA
	if bA == 0 {
		goto a
	}
	o = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	i7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[413])))
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[414])))
	bB = Fn9100(m, b+48, b+288, i6, i7, i8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[415]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	je = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[417])))
	jf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[418])))
	bC = Fn9100(m, b+44, b+288, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[419]))) = bC
	if bC == 0 {
		goto a
	}
	p = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	jo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[385])))
	jp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[421])))
	bD = Fn9100(m, b+40, b+288, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[422]))) = bD
	if bD == 0 {
		goto a
	}
	e = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jA
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bE
	jB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	jD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[427])))
	jE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[428])))
	bF = Fn9100(m, b+36, b+288, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[429]))) = bF
	if bF == 0 {
		goto a
	}
	af = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[91])))
	jJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[431])))
	jK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[432])))
	bG = Fn9100(m, b+32, b+288, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[433]))) = bG
	if bG == 0 {
		goto a
	}
	h = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	jU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	jV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[434])))
	jW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jW
	bH = Fn9100(m, b+28, b+288, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[436]))) = bH
	if bH == 0 {
		goto a
	}
	ag = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[91])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[344])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[439])))
	bI = Fn9100(m, b+24, b+288, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[440]))) = bI
	if bI == 0 {
		goto a
	}
	ah = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[91])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[153])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[442])))
	bJ = Fn9100(m, b+20, b+288, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[443]))) = bJ
	if bJ == 0 {
		goto a
	}
	U = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[91])))
	ke = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[153])))
	kf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[447])))
	bK = Fn9100(m, b+16, b+288, kd, ke, kf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[448]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[91])))
	kk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[450])))
	kl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[451])))
	bL = Fn9100(m, b+12, b+288, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[452]))) = bL
	if bL == 0 {
		goto a
	}
	aj = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	kq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[153])))
	kr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[454])))
	bM = Fn9100(m, b+8, b+288, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[455]))) = bM
	if bM == 0 {
		goto a
	}
	ak = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[91])))
	kw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	kx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[458])))
	bN = Fn9100(m, b+4, b+288, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[459]))) = bN
	if bN == 0 {
		goto a
	}
	V = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	kD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[153])))
	kE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[463])))
	bO = Fn9100(m, b, b+288, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[464]))) = bO
	if bO == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		az = 0
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	aA = 0
	if bQ == aA {
		bT = aA
		goto c
	}
	az = aA
b:
	m.G0 = b + 352
	return az
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bT
	goto b
a:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		az = aC
		goto b
	}
	aB = -1
	bS = bR + aB
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		az = aB
		goto b
	}
	bT = aB
	goto c
}
func Fn11979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, iM, b, iN, cH, cI, dV, iO, iP, aL, cJ, dW, cK, dX, aM, iQ int32
	var dY, dZ, iR, iS, iT, d0, d1, cL, d2, cM, bA, bc, z, d3, d4, iU int32
	var cN, iV, bd, d5, d6, iW, iX, iY, d7, W, iZ, i0, cO, cP, d8, d9 int32
	var ea, eb, aN, be, ec, ed, l, ee, ef, eg, eh, ei, i1, i2, ej, ek int32
	var bB, el, i3, em, cQ, en, eo, bf, i4, i5, i6, i7, cR, ep, eq, er int32
	var i8, i9, ja, bC, es, cS, et, eu, ev, cT, bg, bh, ew, ex, u, ey int32
	var ez, jb, cU, ak, bi, eA, jc, jd, bj, eB, eC, eD, eE, eF, d, e int32
	var eG, eH, cV, c, je, eI, jf, eJ, jg, jh, A, ji, jj, jk, jl, eK int32
	var eL, eM, eN, eO, jm, bD, jn, bE, jo, jp, s, eP, jq, jr, eQ, eR int32
	var eS, eT, cW, bF, js, eU, eV, jt, cX, bG, bH, bI, eW, bJ, n, bk int32
	var eX, B, v, C, ju, jv, eY, jw, cY, eZ, cZ, e0, c0, e1, c1, e2 int32
	var e3, jx, jy, jz, bK, e4, e5, e6, k, aO, e7, e8, e9, jA, c2, jB int32
	var bl, fa, fb, jC, jD, jE, fc, D, jF, fd, jG, fe, jH, jI, E, ff int32
	var jJ, jK, jL, jM, fg, fh, fi, fj, fk, jN, jO, al, fl, jP, jQ, c3 int32
	var c4, fm, fn, fo, fp, fq, aP, fr, bm, j, fs, ft, fu, fv, fw, fx int32
	var c5, fy, fz, jR, jS, jT, jU, fA, fB, fC, jV, jW, fD, fE, c6, jX int32
	var fF, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, bL, am, j9, ka int32
	var X, fG, fH, fI, bM, fJ, kb, kc, fK, fL, fM, c7, c8, c9, fN, V int32
	var fO, bN, fP, kd, ke, fQ, fR, fS, kf, kg, w, fT, kh, ki, fU, fV int32
	var fW, bO, kj, fX, fY, bP, kk, da, bQ, bR, bS, fZ, i, bT, bn, db int32
	var F, q, r, G, kl, km, f0, kn, dc, f1, dd, f2, f3, de, df, f4 int32
	var f5, ko, kp, kq, f6, f7, f8, g, aQ, f9, ga, gb, kr, dg, ks, bo int32
	var gc, gd, kt, ku, kv, ge, H, kw, gf, kx, gg, ky, kz, I, gh, kA int32
	var kB, kC, kD, gi, gj, gk, gl, kE, kF, an, gm, kG, kH, dh, di, gn int32
	var gp, gq, gr, bp, aR, gs, gt, o, gu, gv, gw, gx, gy, gz, gA, gB int32
	var kI, kJ, gC, gD, bU, gE, kK, gF, dj, gG, gH, bq, kL, kM, kN, kO int32
	var dk, gI, gJ, gK, kP, kQ, kR, bV, gL, dl, gM, gN, dm, gO, br, bs int32
	var gP, gQ, x, gR, gS, kS, dn, Z, bt, gT, kT, kU, gU, gV, gW, gX int32
	var gY, h, f, gZ, g0, g1, g2, kV, kW, kX, kY, g3, g4, g5, do, kZ int32
	var g6, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, bW, dp, lb, g7 int32
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, bX, ao, ln, lo, Y int32
	var g8, g9, ha, bY, hb, lp, lq, hc, hd, t, dq, lr, he, ls, lt, lu int32
	var lv, lw, lx, ly, lz, lA, lB, lC, bZ, hf, y, dr, lD, lE, hg, lF int32
	var lG, hh, hi, hj, hk, hl, hm, hn, ho, ds, lH, p, b0, hp, hq, lI int32
	var hr, hs, ht, aS, dt, bu, bv, du, hu, lJ, hv, hw, hx, lK, hy, hz int32
	var hA, hB, hC, hD, hE, b1, hF, lL, lM, lN, lO, hG, hH, hI, dv, lP int32
	var hJ, hK, hL, hM, hN, hO, hP, lQ, hQ, hR, lR, lS, lT, dw, dx, bw int32
	var bx, hS, hT, dy, dz, dA, dB, dC, dD, hU, hV, hW, lU, hX, hY, lV int32
	var lW, lX, aT, dE, dF, hZ, dG, dH, dI, dJ, dK, dL, dM, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, dN, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, J, K, L, N int32
	var O, P, Q, R, S, T, U, ie, ig, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, ih, ii int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, ij, ik, aJ, cy, cz, cA, cB, cC, cD, cE, cF, il int32
	var im, dO, dP, dQ, dR, dS, dT, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, a5, a6, a7, aK, a8, a9, ba, bb, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, cG, iJ, iK, iL, by, bz int32
	var lY int64
	_, _, _, _, _, _, _ = iT, i7, ja, kO, kR, lT, lX
	dU = 0
	iM = m.G0
	b = iM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dU
	iN = m.G1
	lY = *(*int64)(unsafe.Add(a, uint32(iN)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lY
	if l3 == dU {
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cH <= -1 {
		goto d
	}
	if cH == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 45194
	iQ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iQ
	if -1 < l2 {
		goto bh
	}
	dY = aM + 7679
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	if -1 < l2 {
		goto bj
	}
	dZ = aM + 26280
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dZ
	iR = m.G26
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, aM+98397, b)
	a = m.M
d:
	iL = m.G1
	Fn11824(m, iL+45184, 740, iL+2174)
	a = m.M
	by = 0
	bz = b
j:
	m.G0 = bz + 160
	return by
R:
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
bl:
	d4 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[466])))
	cN = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[467])))
	iV = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, iU, cN, iV)
	a = m.M
	if bd == 0 {
		goto bm
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < d5 {
		W = bd
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = d5 + 1
	W = bd
S:
	iZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	i0 = m.G32
	if iZ == i0 {
		goto bn
	}
	aN = 0
	be = W
	ec = b + 148
	ed = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	l = Fn11834(m, be, ec, ed)
	a = m.M
	if aN == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
r:
	eg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
T:
	if l == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i1 = m.G16
	if ei == i1 {
		goto bp
	}
	i2 = m.G22
	if ei != i2 {
		goto bq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ej != 2 {
		bf = ej
		goto U
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < el {
		em = ek
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = el + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	em = i3
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if en <= 1073741823 {
		eu = en
		ev = bB
		cT = cQ
		goto V
	}
	bg = bB
	bh = cQ
W:
	ew = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ew {
		d = bg
		e = bh
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ex
	if ex == 0 {
		eD = l
		eE = bg
		eF = bh
		goto X
	}
	d = bg
	e = bh
k:
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	cV = 0
	c = m.Env.PyList_New(m, cV)
	a = m.M
	if c != 0 {
		goto bs
	}
	dP = cV
	dQ = d
	dR = e
	dS = 744
	dT = 0
Z:
	in = 0
	io = dP
	ip = dQ
	iq = b
	ir = in
	is = dR
	it = dS
	iu = in
	iv = dT
bt:
	iw = m.G1
	Fn11824(m, iw+45184, it, iw+2174)
	a = m.M
	a5 = io
	a6 = 0
	a7 = ip
	aK = iq
	a8 = ir
	a9 = is
	ba = iu
	bb = iv
aa:
	if a9 == 0 {
		goto t
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ix {
		goto t
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iy
	if iy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	if bb == 0 {
		goto u
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iz {
		goto u
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iA
	if iA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	if a5 == 0 {
		goto v
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iB {
		goto v
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iC
	if iC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	if ba == 0 {
		goto w
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iD {
		goto w
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iE
	if iE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if a8 == 0 {
		goto x
	}
	iF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iF {
		goto x
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iG
	if iG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	iH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iH {
		goto y
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iI
	if iI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	cG = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if cG == 0 {
		by = a6
		bz = aK
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iJ {
		by = a6
		bz = aK
		goto j
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iK
	if iK != 0 {
		by = a6
		bz = aK
		goto j
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	by = a6
	bz = aK
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	z = bc
	goto R
z:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM + 1
	bc = bA
	goto l
bu:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741824 <= d2 {
		bc = cL
		goto l
	}
	cM = d2
	bA = cL
	goto z
bv:
	if aL == 0 {
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d0 {
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d1
	if d1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
P:
	switch l2 {
	case 0:
		goto bw
	case 1:
		goto bu
	default:
		goto bg
	}
Q:
	iO = m.G1
	iP = Fn11928(m, l3, l1+l2<<2, b+144, b+128, l2, cH, iO+45194)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if iP < 0 {
		goto bv
	}
	if aL != 0 {
		z = aL
		goto R
	}
	cJ = m.G5
	dW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if dW < 1073741824 {
		cM = dW
		bA = cJ
		goto z
	}
	bc = cJ
	goto l
bf:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dV = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dV + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	goto Q
bw:
	cK = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if dX < 1073741824 {
		cM = dX
		bA = cK
		goto z
	}
	bc = cK
	goto l
bh:
	dY = aM + 7019
	goto bi
bj:
	dZ = aM + 99017
	goto bk
s:
	dO = 0
	dP = dO
	dQ = z
	dR = dO
	dS = 742
	dT = dO
	goto Z
bm:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto by
	}
	iW = m.G8
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, d6, iX)
	a = m.M
	if iY == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	d7 = Fn11841(m, cN)
	a = m.M
	if d7 == 0 {
		goto s
	}
	W = d7
	goto S
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d8 + 1
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d9 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d9 + 1
bA:
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto ab
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	aN = cP
	be = cO
	ec = b + 144
	ed = 2
	goto bo
m:
	if aJ == 0 {
		goto A
	}
	il = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < il {
		goto A
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = im
	if im != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
A:
	io = cE
	ip = cz
	iq = cy
	ir = cC
	is = cA
	it = cB
	iu = cD
	iv = cF
	goto bt
e:
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ij {
		aJ = az
		cy = aA
		cz = aB
		cA = aC
		cB = aD
		cC = aF
		cD = aG
		cE = aH
		cF = aI
		goto m
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ik
	if ik != 0 {
		aJ = az
		cy = aA
		cz = aB
		cA = aC
		cB = aD
		cC = aF
		cD = aG
		cE = aH
		cF = aI
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aJ = az
	cy = aA
	cz = aB
	cA = aC
	cB = aD
	cC = aF
	cD = aG
	cE = aH
	cF = aI
	goto m
b:
	if af == 0 {
		aJ = aa
		cy = ab
		cz = ac
		cA = ad
		cB = ae
		cC = ag
		cD = ah
		cE = ai
		cF = aj
		goto m
	}
	az = aa
	aA = ab
	aB = ac
	aC = ad
	aD = ae
	aE = af
	aF = ag
	aG = ah
	aH = ai
	aI = aj
	goto e
ac:
	ih = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ih {
		aa = cn
		ab = co
		ac = cp
		ad = cq
		ae = cr
		af = cs
		ag = cu
		ah = cv
		ai = cw
		aj = cx
		goto b
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ii
	if ii != 0 {
		aa = cn
		ab = co
		ac = cp
		ad = cq
		ae = cr
		af = cs
		ag = cu
		ah = cv
		ai = cw
		aj = cx
		goto b
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	aa = cn
	ab = co
	ac = cp
	ad = cq
	ae = cr
	af = cs
	ag = cu
	ah = cv
	ai = cw
	aj = cx
	goto b
c:
	if au == 0 {
		aa = ap
		ab = b
		ac = aq
		ad = ar
		ae = as
		af = at
		ag = av
		ah = aw
		ai = ax
		aj = ay
		goto b
	}
	cn = ap
	co = b
	cp = aq
	cq = ar
	cr = as
	cs = at
	ct = au
	cu = av
	cv = aw
	cw = ax
	cx = ay
	goto ac
a:
	ie = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ie {
		ap = J
		aq = K
		ar = L
		as = N
		at = O
		au = P
		av = R
		aw = S
		ax = T
		ay = U
		goto c
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ig
	if ig != 0 {
		ap = J
		aq = K
		ar = L
		as = N
		at = O
		au = P
		av = R
		aw = S
		ax = T
		ay = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ap = J
	aq = K
	ar = L
	as = N
	at = O
	au = P
	av = R
	aw = S
	ax = T
	ay = U
	goto c
f:
	if a0 == 0 {
		ap = aU
		aq = aV
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = a1
		aw = a2
		ax = a3
		ay = a4
		goto c
	}
	J = aU
	K = aV
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	S = a2
	T = a3
	U = a4
	goto a
ad:
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
	aU = h2
	aV = h4
	aW = h5
	aX = h6
	aY = h7
	aZ = h8
	a0 = h9
	a1 = ia
	a2 = ib
	a3 = ic
	a4 = id
	goto f
ae:
	h0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if h0 <= 1073741823 {
		goto bB
	}
	aU = cb
	aV = cf
	aW = cg
	aX = ch
	aY = ci
	aZ = cj
	a0 = ck
	a1 = cd
	a2 = cc
	a3 = cl
	a4 = cm
	goto f
n:
	dN = 0
	cb = dN
	cc = b2
	cd = b3
	ce = b4
	cf = b5
	cg = b6
	ch = b7
	ci = dN
	cj = dN
	ck = b8
	cl = b9
	cm = ca
	goto ae
B:
	dM = 0
	b2 = dM
	b3 = dM
	b4 = dG
	b5 = dH
	b6 = dI
	b7 = dJ
	b8 = dM
	b9 = dK
	ca = dL
	goto n
C:
	hZ = 0
	dG = l
	dH = z
	dI = dE
	dJ = dF
	dK = hZ
	dL = hZ
	goto B
af:
	hV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hV {
		goto ag
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hW
	if hW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	lU = Fn11935(m)
	a = m.M
	if lU != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hU
	hX = m.G1
	if ak != 0 {
		goto bD
	}
	hY = 26280
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX + hY
	lV = m.G39
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, hX+49410, b+112)
	a = m.M
bC:
	aT = 0
	ap = 0
	aq = z
	ar = aT
	as = 742
	at = aT
	au = ak
	av = aT
	aw = aT
	ax = aT
	ay = aT
	goto c
X:
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	d = eE
	e = eF
	goto k
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ey {
		goto ah
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
	if ez != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	jb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(jb)+112))
	ak = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ak != 0 {
		goto bG
	}
	hU = 0
	goto af
ai:
	dE = 0
	dF = 742
	goto C
bq:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto bF
	}
	goto ai
V:
	*(*int32)(unsafe.Add(a, uint32(cT))) = eu + 1
	bg = ev
	bh = cT
	goto W
bH:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	es = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < es {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = es + 1
bI:
	cS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	et = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741824 <= et {
		bg = bC
		bh = cS
		goto W
	}
	eu = et
	ev = bC
	cT = cS
	goto V
U:
	if bf < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	i4 = m.G1
	i5 = m.G39
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, i4+98481, b+80)
	a = m.M
	goto ai
bp:
	eo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eo == 2 {
		goto bH
	}
	bf = eo
	goto U
bJ:
	cR = 0
	ep = 742
	if bf < cR {
		dE = cR
		dF = ep
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	eq = m.G1
	if bf == 1 {
		goto bK
	}
	er = 26280
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eq + er
	i8 = m.G39
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, eq+49410, b+96)
	a = m.M
	dE = cR
	dF = ep
	goto C
bK:
	er = 99017
	goto bL
bG:
	bi = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bi == 0 {
		hU = 1
		goto af
	}
	eA = 0
	jc = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	jd = Fn11938(m, jc)
	a = m.M
	if !(eA <= jd) {
		bj = 0
		J = eA
		K = z
		L = bj
		N = 742
		O = u
		P = ak
		Q = bi
		R = bj
		S = bj
		T = bj
		U = bj
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eB {
		d = ak
		e = bi
		goto k
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eC
	if eC != 0 {
		d = ak
		e = bi
		goto k
	}
	eD = u
	eE = ak
	eF = bi
	goto X
bs:
	je = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[468])))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eJ == 0 {
		goto bM
	}
	jg = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, d, eI)
	a = m.M
	A = jg
bN:
	if A != 0 {
		goto bO
	}
	dD = 745
aj:
	dP = cV
	dQ = d
	dR = e
	dS = dD
	dT = c
	goto Z
bM:
	jh = m.Env.PyObject_GetAttr(m, d, eI)
	a = m.M
	A = jh
	goto bN
bO:
	ji = m.G33
	if A == ji {
		goto ak
	}
	jj = m.G34
	if A == jj {
		goto ak
	}
	jk = m.G5
	if A != jk {
		goto bP
	}
ak:
	jl = m.G33
	eM = base.B2i32(A == jl)
bQ:
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eN {
		goto al
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	if eO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	jm = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[469])))
	jn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eM == 0 {
		goto bR
	}
	if bE == 0 {
		goto bS
	}
	jo = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	s = jo
bT:
	if s != 0 {
		goto bU
	}
	dD = 746
	goto aj
bP:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eK <= eL {
		eM = eL
		goto bQ
	}
	dG = A
	dH = d
	dI = e
	dJ = 745
	dK = eK
	dL = c
	goto B
D:
	J = dz
	K = d
	L = e
	N = dA
	O = dB
	P = dC
	Q = n
	R = 0
	S = v
	T = k
	U = c
	goto a
am:
	dy = 0
	dz = dy
	dA = 747
	dB = dy
	dC = dy
	goto D
an:
	hT = 0
	dz = hT
	dA = ff
	dB = hS
	dC = hT
	goto D
bR:
	if bE == 0 {
		goto bV
	}
	kf = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	w = kf
bW:
	if w != 0 {
		goto bX
	}
	dD = 754
	goto aj
bS:
	jp = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	s = jp
	goto bT
bU:
	eP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jq = m.G22
	if eP == jq {
		goto bY
	}
	jr = m.G16
	if eP != jr {
		goto bZ
	}
bY:
	eQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if eQ <= 1073741823 {
		goto b0
	}
	bJ = 0
	n = s
	bk = 0
E:
	eX = 0
	B = bJ
	v = eX
	C = eX
g:
	if bk != 0 {
		goto b1
	}
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jv = m.G22
	eY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ju != jv {
		goto b2
	}
	if eY <= B {
		goto o
	}
	jw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(jw+B<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if eZ < 1073741824 {
		c0 = cY
		e1 = eZ
		goto ao
	}
	c1 = cY
ap:
	k = c1
	aO = B + 1
b3:
	if C == 0 {
		goto F
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	e9 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[466])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[470])))
	jB = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, jA, c2, jB)
	a = m.M
	if bl == 0 {
		goto b4
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fa {
		D = bl
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fa + 1
	D = bl
aq:
	jF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[471])))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fe == 0 {
		goto b5
	}
	jH = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, d, fd)
	a = m.M
	E = jH
b6:
	ff = 747
	if E == 0 {
		hS = D
		goto an
	}
	jJ = m.G33
	if E == jJ {
		goto ar
	}
	jK = m.G34
	if E == jK {
		goto ar
	}
	jL = m.G5
	if E != jL {
		goto b7
	}
ar:
	jM = m.G33
	fi = base.B2i32(E == jM)
b8:
	fj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fj {
		goto as
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	jN = m.G33
	jO = m.G34
	if fi != 0 {
		goto b9
	}
	al = jN
ca:
	fl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fl {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fl + 1
cb:
	jP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jQ = m.G32
	if jP == jQ {
		goto cc
	}
	fq = -2147483646
	aP = 0
	fr = b + 148
	bm = D
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	j = Fn11834(m, bm, fr, fq)
	a = m.M
	if aP == 0 {
		goto G
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fs {
		goto G
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ft
	if ft != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	fu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fu {
		goto at
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fv
	if fv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	fw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fw {
		goto au
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fx
	if fx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
au:
	c5 = 0
	if j == c5 {
		hS = c5
		goto an
	}
	if v == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	jR = m.G33
	if j == jR {
		goto av
	}
	jS = m.G34
	if j == jS {
		goto av
	}
	jT = m.G5
	if j != jT {
		goto ce
	}
av:
	jU = m.G33
	fC = base.B2i32(j == jU)
cf:
	if fC == 0 {
		goto cg
	}
	jV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jW = m.G15
	if jV != jW {
		goto ch
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fD {
		V = j
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fD + 1
	V = j
aw:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fO <= bN {
		goto ax
	}
	if bN <= fO>>1 {
		goto ax
	}
	fP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fP {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fP + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	kd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kd+bN<<2))) = V
cj:
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		B = aO
		v = j
		C = k
		goto g
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		B = aO
		v = j
		C = k
		goto g
	}
	fS = V
ck:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	B = aO
	v = j
	C = k
	goto g
ay:
	if 1073741823 < cX {
		bJ = bG
		n = bH
		bk = bI
		goto E
	}
	eW = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eW
	if eW != 0 {
		bJ = bG
		n = bH
		bk = bI
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bJ = bG
	n = bH
	bk = bI
	goto E
bZ:
	eT = 746
	cW = 0
	bF = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bF == cW {
		dG = s
		dH = d
		dI = e
		dJ = eT
		dK = cW
		dL = c
		goto B
	}
	js = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(js)+112))
	if eU != 0 {
		goto cl
	}
	eV = 0
	b2 = eV
	b3 = eV
	b4 = s
	b5 = d
	b6 = e
	b7 = eT
	b8 = bF
	b9 = cW
	ca = c
	goto n
b0:
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eR
	eS = 0
	cX = eR
	bG = eS
	bH = s
	bI = eS
	goto ay
cl:
	jt = *(*int32)(unsafe.Add(a, uint32(s)))
	cX = jt
	bG = -1
	bH = bF
	bI = eU
	goto ay
o:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e4 {
		goto az
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e5
	if e5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e6 + 1
cm:
	a5 = C
	a6 = c
	a7 = d
	aK = b
	a8 = 0
	a9 = e
	ba = v
	bb = c
	goto aa
b1:
	e2 = m.T0[bk].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if e2 != 0 {
		k = e2
		aO = B
		goto b3
	}
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto o
	}
	jx = m.G37
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = Fn11862(m, e3, jy)
	a = m.M
	if jz != 0 {
		goto cn
	}
	bK = 0
	J = bK
	K = d
	L = e
	N = 746
	O = bK
	P = bK
	Q = n
	R = bK
	S = v
	T = C
	U = c
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(c0))) = e1 + 1
	c1 = c0
	goto ap
b2:
	if eY <= B {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n+16+B<<2)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e0 {
		c1 = cZ
		goto ap
	}
	c0 = cZ
	e1 = e0
	goto ao
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
b4:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto co
	}
	jC = m.G8
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, fb, jD)
	a = m.M
	if jE == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fc = Fn11841(m, c2)
	a = m.M
	if fc == 0 {
		goto am
	}
	D = fc
	goto aq
b5:
	jI = m.Env.PyObject_GetAttr(m, d, fd)
	a = m.M
	E = jI
	goto b6
b7:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fh < fg {
		dz = E
		dA = ff
		dB = D
		dC = fg
		goto D
	}
	fi = fh
	goto b8
b9:
	al = jO
	goto ca
cc:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fm + 1
cp:
	fn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fn {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fn + 1
cq:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	fq = 3
	aP = c4
	fr = b + 144
	bm = c3
	goto cd
I:
	fN = 0
	J = c7
	K = d
	L = e
	N = c8
	O = c9
	P = fN
	Q = n
	R = fN
	S = j
	T = k
	U = c
	goto a
ce:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fA <= fB {
		fC = fB
		goto cf
	}
	c7 = fA
	c8 = 748
	c9 = 0
	goto I
aB:
	c7 = 0
	c8 = fM
	c9 = c5
	goto I
cg:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jX = m.G15
	if c6 != jX {
		goto cr
	}
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fF {
		am = k
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fF + 1
	am = k
aC:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[472])))
	X = m.Env.PyUnicode_Concat(m, ka, am)
	a = m.M
	if X != 0 {
		goto cs
	}
	b2 = j
	b3 = 0
	b4 = am
	b5 = d
	b6 = e
	b7 = 751
	b8 = n
	b9 = k
	ca = c
	goto n
ch:
	fE = m.Env.PyObject_Str(m, j)
	a = m.M
	if fE != 0 {
		V = fE
		goto aw
	}
	fM = 749
	goto aB
cr:
	jY = m.G11
	if c6 != jY {
		goto ct
	}
	jZ = m.G11
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+44))
	j1 = m.T0[j0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bL = j1
aD:
	if bL != 0 {
		am = bL
		goto aC
	}
	fM = 751
	goto aB
ct:
	j2 = m.G12
	if c6 == j2 {
		j3 = m.G12
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)+44))
		j5 = m.T0[j4].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bL = j5
		goto aD
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[473])))
	j8 = m.Env.PyObject_Format(m, k, j7)
	a = m.M
	bL = j8
	goto aD
cs:
	fG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fG {
		goto aE
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fH
	if fH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fI <= bM {
		goto aF
	}
	if bM <= fI>>1 {
		goto aF
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fJ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = fJ + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM + 1
	kb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+bM<<2))) = X
cv:
	fK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fK {
		B = aO
		v = j
		C = k
		goto g
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fL
	if fL != 0 {
		B = aO
		v = j
		C = k
		goto g
	}
	fS = X
	goto ck
aF:
	kc = m.Env.PyList_Append(m, c, X)
	a = m.M
	if kc != -1 {
		goto cv
	}
	c7 = 0
	c8 = 751
	c9 = X
	goto I
ax:
	ke = m.Env.PyList_Append(m, c, V)
	a = m.M
	if ke != -1 {
		goto cj
	}
	b2 = j
	b3 = 0
	b4 = V
	b5 = d
	b6 = e
	b7 = 749
	b8 = n
	b9 = k
	ca = c
	goto n
bV:
	kg = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	w = kg
	goto bW
bX:
	fT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kh = m.G22
	if fT == kh {
		goto cw
	}
	ki = m.G16
	if fT != ki {
		goto cx
	}
cw:
	fU = *(*int32)(unsafe.Add(a, uint32(w)))
	if fU <= 1073741823 {
		goto cy
	}
	i = w
	bT = 0
	bn = 0
J:
	db = 0
	F = db
	q = db
	r = db
	G = bT
h:
	if bn != 0 {
		goto cz
	}
	kl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	km = m.G22
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kl != km {
		goto cA
	}
	if f0 <= G {
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(kn+G<<2)))
	f1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if f1 < 1073741824 {
		f3 = f1
		de = dc
		goto aG
	}
	df = dc
aH:
	g = df
	aQ = G + 1
cB:
	if F == 0 {
		goto K
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f9 {
		goto K
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ga
	if ga != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	gb = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[466])))
	dg = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[474])))
	ks = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, kr, dg, ks)
	a = m.M
	if bo == 0 {
		goto cC
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gc {
		H = bo
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gc + 1
	H = bo
aI:
	kw = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[471])))
	kx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if gg == 0 {
		goto cD
	}
	ky = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, d, gf)
	a = m.M
	I = ky
cE:
	gh = 755
	if I == 0 {
		bw = H
		bx = gh
		goto i
	}
	kA = m.G33
	if I == kA {
		goto aJ
	}
	kB = m.G34
	if I == kB {
		goto aJ
	}
	kC = m.G5
	if I != kC {
		goto cF
	}
aJ:
	kD = m.G33
	gj = base.B2i32(I == kD)
cG:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto aK
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aK:
	kE = m.G33
	kF = m.G34
	if gj != 0 {
		goto cH
	}
	an = kE
cI:
	gm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gm {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gm + 1
cJ:
	kG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kH = m.G32
	if kG == kH {
		goto cK
	}
	bp = H
	aR = 0
	gs = -2147483646
	gt = b + 136
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	o = Fn11834(m, bp, gt, gs)
	a = m.M
	if aR == 0 {
		goto L
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gu {
		goto L
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gv
	if gv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gw {
		goto aL
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gx
	if gx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto aM
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aM:
	gA = 0
	if o == gA {
		bw = gA
		bx = gh
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kI = m.G16
	if gB == kI {
		goto cM
	}
	kJ = m.G22
	if gB != kJ {
		goto cN
	}
	gC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gC != 2 {
		bq = gC
		goto aN
	}
	gD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gE {
		gF = gD
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gE + 1
	kK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gF = kK
cO:
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if gG <= 1073741823 {
		gN = gG
		dm = dj
		gO = bU
		goto aO
	}
	br = dj
	bs = bU
aP:
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		h = br
		f = bs
		goto q
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gQ
	if gQ == 0 {
		gW = o
		gX = br
		gY = bs
		goto aQ
	}
	h = br
	f = bs
q:
	if q == 0 {
		goto M
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gZ {
		goto M
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g0
	if g0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g1 {
		goto N
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g2
	if g2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	kV = m.G33
	if f == kV {
		goto aR
	}
	kW = m.G34
	if f == kW {
		goto aR
	}
	kX = m.G5
	if f != kX {
		goto cP
	}
aR:
	kY = m.G33
	g5 = base.B2i32(f == kY)
cQ:
	if g5 == 0 {
		goto cR
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kZ = m.G15
	if do != kZ {
		goto cS
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g6 {
		t = f
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g6 + 1
	t = f
aS:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lr = m.G15
	if dq != lr {
		goto cT
	}
	he = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < he {
		y = h
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = he + 1
	y = h
aT:
	dr = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	hg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	lF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hh = lF + lG + 17
	hi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hj = 25
	hk = 31
	hl = 2
	hm = 7
	hn = hi<<(uint(hj)%32)>>(uint(hk)%32) + int32(uint32(hi)>>(uint(hl)%32))&hm | (hg<<(uint(hj)%32)>>(uint(hk)%32) + int32(uint32(hg)>>(uint(hl)%32))&hm)
	ho = 4
	if hn < ho {
		goto cU
	}
	ds = ho
cV:
	lH = *(*int32)(unsafe.Add(a, uint32(dr+677472+ds<<2)))
	p = m.Env.PyUnicode_New(m, hh, lH)
	a = m.M
	if p != 0 {
		goto cW
	}
	J = 0
	K = d
	L = e
	N = 757
	O = i
	P = y
	Q = t
	R = h
	S = f
	T = g
	U = c
	goto a
aU:
	if 1073741823 < da {
		i = bQ
		bT = bR
		bn = bS
		goto J
	}
	fZ = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fZ
	if fZ != 0 {
		i = bQ
		bT = bR
		bn = bS
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = bQ
	bT = bR
	bn = bS
	goto J
cx:
	bO = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bO != 0 {
		goto cX
	}
	fY = 0
cY:
	bP = 0
	J = 0
	K = d
	L = e
	N = 754
	O = fY
	P = bP
	Q = w
	R = bP
	S = bP
	T = bP
	U = c
	goto a
cy:
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fV
	fW = 0
	da = fV
	bQ = w
	bR = fW
	bS = fW
	goto aU
cZ:
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	da = kk
	bQ = bO
	bR = -1
	bS = fX
	goto aU
cX:
	kj = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kj)+112))
	if fX != 0 {
		goto cZ
	}
	fY = bO
	goto cY
i:
	az = bw
	aA = b
	aB = d
	aC = e
	aD = bx
	aE = i
	aF = r
	aG = q
	aH = g
	aI = c
	goto e
aV:
	bw = 0
	bx = 755
	goto i
O:
	J = dw
	K = d
	L = e
	N = dx
	O = i
	P = 0
	Q = o
	R = r
	S = q
	T = g
	U = c
	goto a
c0:
	hN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hN {
		goto aW
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hO
	if hO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	hP = 755
	lQ = Fn11935(m)
	a = m.M
	if lQ == 0 {
		goto c1
	}
	bw = Z
	bx = hP
	goto i
p:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f6 {
		goto aX
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aX:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f8 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f8 + 1
c2:
	a5 = F
	a6 = c
	a7 = d
	aK = b
	a8 = r
	a9 = e
	ba = q
	bb = c
	goto aa
cz:
	f4 = m.T0[bn].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if f4 != 0 {
		g = f4
		aQ = G
		goto cB
	}
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto p
	}
	ko = m.G37
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = Fn11862(m, f5, kp)
	a = m.M
	if kq != 0 {
		goto c3
	}
	az = 0
	aA = b
	aB = d
	aC = e
	aD = 754
	aE = i
	aF = r
	aG = q
	aH = F
	aI = c
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(de))) = f3 + 1
	df = de
	goto aH
cA:
	if f0 <= G {
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i+16+G<<2)))
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < f2 {
		df = dd
		goto aH
	}
	f3 = f2
	de = dd
	goto aG
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cC:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto c4
	}
	kt = m.G8
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, gd, ku)
	a = m.M
	if kv == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	ge = Fn11841(m, dg)
	a = m.M
	if ge == 0 {
		goto aV
	}
	H = ge
	goto aI
cD:
	kz = m.Env.PyObject_GetAttr(m, d, gf)
	a = m.M
	I = kz
	goto cE
cF:
	gi = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= gi {
		gj = gi
		goto cG
	}
	ap = H
	aq = d
	ar = e
	as = 755
	at = i
	au = I
	av = r
	aw = q
	ax = g
	ay = c
	goto c
cH:
	an = kF
	goto cI
cK:
	dh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	di = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gn {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gn + 1
c5:
	gp = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gp + 1
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gq {
		goto aY
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	bp = dh
	aR = di
	gs = 3
	gt = b + 132
	goto cL
aZ:
	goto c0
aQ:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	h = gX
	f = gY
	goto q
c7:
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		goto a0
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a0:
	kS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(kS)+112))
	Z = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Z != 0 {
		goto c8
	}
	hM = 0
	goto aZ
a1:
	dw = 0
	dx = 755
	goto O
cN:
	x = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if x != 0 {
		goto c7
	}
	goto a1
aO:
	*(*int32)(unsafe.Add(a, uint32(dm))) = gN + 1
	br = dm
	bs = gO
	goto aP
c9:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gL {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL + 1
da:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= gM {
		br = dl
		bs = bV
		goto aP
	}
	gN = gM
	dm = dl
	gO = bV
	goto aO
aN:
	if bq < 3 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	kL = m.G1
	kM = m.G39
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, kL+98481, b+32)
	a = m.M
	goto a1
cM:
	gH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gH == 2 {
		goto c9
	}
	bq = gH
	goto aN
db:
	dk = 0
	gI = 755
	if bq < dk {
		dw = dk
		dx = gI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	gJ = m.G1
	if bq == 1 {
		goto dc
	}
	gK = 26280
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gJ + gK
	kP = m.G39
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, gJ+49410, b+48)
	a = m.M
	dw = dk
	dx = gI
	goto O
dc:
	gK = 99017
	goto dd
c8:
	bt = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bt == 0 {
		hM = 1
		goto aZ
	}
	gT = 0
	kT = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	kU = Fn11938(m, kT)
	a = m.M
	if !(gT <= kU) {
		cb = Z
		cc = q
		cd = r
		ce = x
		cf = d
		cg = e
		ch = 755
		ci = i
		cj = bt
		ck = gT
		cl = g
		cm = c
		goto ae
	}
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gU {
		h = bt
		f = Z
		goto q
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gV
	if gV != 0 {
		h = bt
		f = Z
		goto q
	}
	gW = x
	gX = bt
	gY = Z
	goto aQ
cP:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto cQ
	}
	az = g3
	aA = b
	aB = d
	aC = e
	aD = 756
	aE = i
	aF = h
	aG = f
	aH = g
	aI = c
	goto e
a2:
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
	F = g
	q = f
	r = h
	G = aQ
	goto h
cR:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lb = m.G15
	if dp != lb {
		goto de
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g7 {
		ao = g
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = g7 + 1
	ao = g
a3:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[477])))
	Y = m.Env.PyUnicode_Concat(m, lo, ao)
	a = m.M
	if Y != 0 {
		goto df
	}
	aa = ao
	ab = b
	ac = d
	ad = e
	ae = 759
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
cS:
	k0 = m.G11
	if do != k0 {
		goto dg
	}
	k1 = m.G11
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+44))
	k3 = m.T0[k2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bW = k3
a4:
	if bW != 0 {
		t = bW
		goto aS
	}
	az = 0
	aA = b
	aB = d
	aC = e
	aD = 757
	aE = i
	aF = h
	aG = f
	aH = g
	aI = c
	goto e
dg:
	k4 = m.G12
	if do == k4 {
		k5 = m.G12
		k6 = *(*int32)(unsafe.Add(a, uint32(k5)+44))
		k7 = m.T0[k6].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bW = k7
		goto a4
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[473])))
	la = m.Env.PyObject_Format(m, f, k9)
	a = m.M
	bW = la
	goto a4
de:
	lc = m.G11
	if dp != lc {
		goto dh
	}
	ld = m.G11
	le = *(*int32)(unsafe.Add(a, uint32(ld)+44))
	lf = m.T0[le].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	bX = lf
a5:
	if bX != 0 {
		ao = bX
		goto a3
	}
	aa = 0
	ab = b
	ac = d
	ad = e
	ae = 759
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
dh:
	lg = m.G12
	if dp == lg {
		lh = m.G12
		li = *(*int32)(unsafe.Add(a, uint32(lh)+44))
		lj = m.T0[li].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		bX = lj
		goto a5
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[473])))
	lm = m.Env.PyObject_Format(m, g, ll)
	a = m.M
	bX = lm
	goto a5
df:
	g8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g8 {
		goto a6
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g9
	if g9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a6:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ha <= bY {
		goto a7
	}
	if bY <= ha>>1 {
		goto a7
	}
	hb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hb {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hb + 1
di:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bY + 1
	lp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lp+bY<<2))) = Y
dj:
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hc {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hd
	if hd != 0 {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hL = Y
	goto a2
a7:
	lq = m.Env.PyList_Append(m, c, Y)
	a = m.M
	if lq != -1 {
		goto dj
	}
	cn = 0
	co = b
	cp = d
	cq = e
	cr = 759
	cs = i
	ct = Y
	cu = h
	cv = f
	cw = g
	cx = c
	goto ac
cT:
	ls = m.G11
	if dq != ls {
		goto dk
	}
	lt = m.G11
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+44))
	lv = m.T0[lu].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bZ = lv
a8:
	if bZ != 0 {
		y = bZ
		goto aT
	}
	hf = 0
	J = hf
	K = d
	L = e
	N = 757
	O = i
	P = hf
	Q = t
	R = h
	S = f
	T = g
	U = c
	goto a
dk:
	lw = m.G12
	if dq == lw {
		lx = m.G12
		ly = *(*int32)(unsafe.Add(a, uint32(lx)+44))
		lz = m.T0[ly].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bZ = lz
		goto a8
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[473])))
	lC = m.Env.PyObject_Format(m, h, lB)
	a = m.M
	bZ = lC
	goto a8
cW:
	b0 = ds >> 1
	hp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if hp&32 == 0 {
		goto dl
	}
	if hp&64 != 0 {
		goto dm
	}
	hq = 28
dn:
	hr = p + hq
do:
	hs = int32(base.Ui32(int32(2147483647)) >> (uint(b0) % 32))
	if hs < hh {
		goto a9
	}
	ht = 0
	aS = ht
	dt = ht
dp:
	bu = *(*int32)(unsafe.Add(a, uint32(b+144+dt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if bv == 0 {
		hy = aS
		goto dq
	}
	if hs-bv < aS {
		goto a9
	}
	du = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if du&32 == 0 {
		goto dr
	}
	if du&64 != 0 {
		goto ds
	}
	hu = 28
dt:
	hv = bu + hu
du:
	if int32(uint32(du)>>2)&7 != int32(1)<<(uint(b0)%32) {
		goto dv
	}
	hw = bv << (uint(b0) % 32)
	if hw == 0 {
		goto ba
	}
	base.MemoryCopy(m, int32(int64(hr)+int64(aS<<(uint(b0)%32))), hv, hw)
ba:
	hy = bv + aS
dq:
	hz = dt + 4
	if hz != 16 {
		aS = hy
		dt = hz
		goto dp
	}
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hA {
		goto bb
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hB
	if hB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	hC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hE <= b1 {
		goto bd
	}
	if b1 <= hE>>1 {
		goto bd
	}
	hF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hF {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hF + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1 + 1
	lL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lL+b1<<2))) = p
dx:
	hJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hJ {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hK
	if hK != 0 {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hL = p
	goto a2
cU:
	ds = hn
	goto cV
dl:
	lI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hr = lI
	goto do
dm:
	hq = 20
	goto dn
bd:
	lP = m.Env.PyList_Append(m, c, p)
	a = m.M
	if lP != -1 {
		goto dx
	}
	aa = p
	ab = b
	ac = d
	ad = e
	ae = 757
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
be:
	hG = *(*int32)(unsafe.Add(a, uint32(p)))
	if hG <= 1073741823 {
		goto dy
	}
	aU = 0
	aV = d
	aW = e
	aX = 757
	aY = i
	aZ = y
	a0 = t
	a1 = h
	a2 = f
	a3 = g
	a4 = c
	goto f
a9:
	lM = m.G1
	lN = m.G35
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+51833)
	a = m.M
	goto be
dr:
	lJ = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	hv = lJ
	goto du
ds:
	hu = 20
	goto dt
dv:
	hx = 0
	lK = m.Env.PyUnicode_CopyCharacters(m, p, aS, bu, hx, bv)
	a = m.M
	if lK < hx {
		goto be
	}
	goto ba
dy:
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hH
	hI = 757
	dv = 0
	if hH == dv {
		h2 = dv
		h3 = p
		h4 = d
		h5 = e
		h6 = hI
		h7 = i
		h8 = y
		h9 = t
		ia = h
		ib = f
		ic = g
		id = c
		goto ad
	}
	aU = dv
	aV = d
	aW = e
	aX = hI
	aY = i
	aZ = y
	a0 = t
	a1 = h
	a2 = f
	a3 = g
	a4 = c
	goto f
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hM
	hQ = m.G1
	if Z != 0 {
		goto dz
	}
	hR = 26280
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hQ + hR
	lR = m.G39
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_Format(m, lS, hQ+49410, b+64)
	a = m.M
	bw = Z
	bx = hP
	goto i
dz:
	hR = 99017
	goto dA
bD:
	hY = 99017
	goto bE
bB:
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h1
	if h1 != 0 {
		aU = cb
		aV = cf
		aW = cg
		aX = ch
		aY = ci
		aZ = cj
		a0 = ck
		a1 = cd
		a2 = cc
		a3 = cl
		a4 = cm
		goto f
	}
	h2 = cb
	h3 = ce
	h4 = cf
	h5 = cg
	h6 = ch
	h7 = ci
	h8 = cj
	h9 = ck
	ia = cd
	ib = cc
	ic = cl
	id = cm
	goto ad
}
