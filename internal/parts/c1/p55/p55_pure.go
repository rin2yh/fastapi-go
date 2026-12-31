//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p54"
	"unsafe"
)

func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, g4, c, g5, bn, bo, bU, g6, g7, af, aW, g8, g9, ha, aX, bV int32
	var b, bW, d, bX, aY, hb, hc, hd, bY, bZ, b0, bp, he, hf, aZ, b1 int32
	var b2, b3, b4, bq, e, hg, b5, hh, b6, hi, hj, v, hk, b7, hl, b8 int32
	var hm, hn, ag, a0, a1, b9, ca, cb, am, cc, cd, ce, cf, cg, ch, ho int32
	var ci, hp, cj, hq, hr, q, hs, ck, ht, cl, hu, hv, D, cm, cn, co int32
	var cp, hw, hx, hy, hz, i, cq, cr, cs, ct, cu, hA, cv, hB, hC, hD int32
	var hE, aB, br, cw, cx, hF, cy, hG, hH, hI, hJ, hK, cz, hL, cA, hM int32
	var aC, cB, hN, cC, aD, cD, cE, cF, hO, w, a2, cG, hP, hQ, x, cH int32
	var bs, cI, cJ, cK, cL, hR, hS, hT, hU, cM, cN, hV, cO, hW, cP, hX int32
	var hY, r, hZ, cQ, h0, cR, h1, h2, E, cS, a3, cT, cU, cV, cW, h3 int32
	var h4, h5, h6, j, cX, cY, cZ, c0, c1, h7, c2, h8, h9, ia, ib, aE int32
	var bt, c3, c4, ic, c5, id, ie, ig, ih, ii, c6, ij, c7, ik, aF, c8 int32
	var il, c9, a4, da, db, dc, im, bu, in, aG, dd, de, io, ip, iq, df int32
	var y, dg, dh, ir, is, aH, di, dj, it, iu, bv, bw, dk, dl, dm, dn int32
	var do, aI, an, dp, U, dq, dr, ds, dt, du, dv, iv, bx, iw, dw, ix int32
	var iy, iz, iA, z, dx, dy, dz, a5, dA, iB, iC, iD, dB, iE, dC, iF int32
	var iG, s, iH, dD, iI, dE, iJ, iK, F, dF, dG, dH, dI, iL, iM, iN int32
	var iO, G, dJ, dK, dL, dM, iP, dN, iQ, dO, iR, iS, ah, dP, dQ, dR int32
	var dS, dT, dU, iT, dV, dW, dX, dY, iU, a6, dZ, iV, d0, t, d1, a7 int32
	var iW, iX, A, d2, by, d3, d4, d5, iY, iZ, i0, i1, d6, d7, d8, d9 int32
	var i2, i3, H, ea, eb, ec, a8, ed, i4, i5, ee, ef, eg, eh, ei, ej int32
	var i6, ek, i7, i8, i9, aJ, el, em, ja, en, jb, eo, jc, jd, B, je int32
	var ep, jf, eq, jg, jh, ai, a9, ba, er, es, et, ao, eu, ev, ew, ex int32
	var ey, ez, ji, eA, jj, eB, jk, jl, u, jm, eC, jn, eD, jo, jp, I int32
	var eE, eF, eG, eH, jq, jr, js, jt, k, eI, eJ, eK, eL, eM, ju, eN int32
	var jv, jw, jx, jy, aK, bz, eO, eP, jz, eQ, jA, jB, jC, jD, jE, eR int32
	var jF, eS, jG, aL, eT, jH, eU, aM, eV, eW, eX, jI, bA, jJ, aN, eY int32
	var eZ, jK, jL, jM, e0, J, jN, e1, jO, e2, jP, jQ, K, e3, e4, jR int32
	var jS, bB, bC, e5, e6, e7, e8, aO, e9, ap, fa, fb, fc, fd, fe, ff int32
	var fg, fh, bb, jT, bc, fi, jU, jV, jW, fj, jX, fk, jY, jZ, n, fl int32
	var j0, j1, aq, bD, fm, fn, fo, j2, j3, j4, j5, j6, j7, j8, j9, fp int32
	var fq, ka, ar, V, fr, fs, kb, ft, kc, fu, kd, ke, fv, fw, fx, fy int32
	var fz, bE, kf, kg, bd, fA, fB, fC, fD, fE, bF, kh, ki, o, fF, fG int32
	var kj, kk, kl, km, fH, fI, kn, ko, C, kp, fJ, kq, fK, kr, ks, L int32
	var fL, fM, kt, ku, bG, bH, fN, fO, fP, fQ, bI, fR, aP, fS, as, fT int32
	var fU, fV, be, fW, fX, bJ, fY, fZ, f0, f1, f2, f3, kv, f4, kw, kx int32
	var ky, aQ, f5, f6, f7, bf, kz, bg, f8, kA, kB, kC, f9, kD, ga, kE int32
	var kF, p, gb, kG, kH, at, bK, gc, gd, ge, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, gf, gg, kQ, au, gh, W, gi, gj, kR, gk, kS, gl, kT, kU int32
	var gm, gn, gp, gq, bL, X, Y, Z, gr, gs, gt, kV, kW, l, gu, gv int32
	var gw, gx, gy, kX, kY, kZ, k0, gz, gA, gB, bh, gC, k1, k2, f, g int32
	var h, gD, bM, bN, bO, gE, N, O, P, gF, Q, aa, ab, ac, ad, gG int32
	var gH, aR, bP, bQ, bR, bS, gI, gJ, bi, bj, bk, bl, av, aw, ax, ay int32
	var gK, gL, aj, ak, al, aS, aT, aU, gM, gN, az, aA, gO, gP, gQ, R int32
	var S, T, gR, gS, gT, gU, gV, gW, ae, bm, gX, gY, gZ, aV int32
	var k3, k4, k5, g0, g1, k6, k7, g2, g3 int64
	var k8, k9 float64
	_, _ = ha, hd
	bT = 0
	g4 = m.G0
	c = g4 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bT
	g5 = m.G1
	k3 = *(*int64)(unsafe.Add(a, uint32(g5)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k3
	if l3 == bT {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto f
	}
	if bn == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 79950
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + 107423
	hb = m.G16
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, aY+106803, c)
	a = m.M
f:
	gZ = m.G1
	Fn1193(m, gZ+79919, 365, gZ+2429)
	a = m.M
	aV = 0
o:
	m.G0 = c + 64
	return aV
j:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bm == 0 {
		aV = ae
		goto o
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gX {
		aV = ae
		goto o
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gY
	if gY != 0 {
		aV = ae
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aV = ae
	goto o
bf:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 1
bg:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aZ = m.Env.PyObject_VectorcallMethod(m, hf, c+56, int32(-2147483647), bp)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	if aZ != 0 {
		goto bh
	}
	f = 369
	g = 0
	h = bp
a:
	gD = m.G1
	Fn1193(m, gD+79919, f, gD+2429)
	a = m.M
	gP = g
	gQ = h
bi:
	R = 0
	S = gP
	T = gQ
k:
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto O
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gS
	if gS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if S == 0 {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gT {
		goto v
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gU
	if gU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if T == 0 {
		ae = R
		goto j
	}
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		ae = R
		goto j
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		ae = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ae = R
	goto j
bj:
	if af == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
w:
	bW = 0
	d = m.Env.PyList_New(m, bW)
	a = m.M
	if d != 0 {
		goto bf
	}
	bX = m.G1
	Fn1193(m, bX+79919, 367, bX+2429)
	a = m.M
	ae = bW
	goto j
L:
	if l2 != 1 {
		goto be
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	b = aX
	goto w
M:
	g6 = m.G1
	g7 = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, bn, g6+79950)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if g7 < 0 {
		goto bj
	}
	if l2 != 0 {
		b = af
		goto w
	}
	if af != 0 {
		b = af
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW + 79950
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW + 107423
	g8 = m.G16
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, aW+106803, c+32)
	a = m.M
	goto f
bd:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bU + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bo
	goto M
g:
	gO = m.G1
	Fn1193(m, gO+79919, aA, gO+2429)
	a = m.M
	gP = e
	gQ = az
	goto bi
x:
	gM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gM {
		az = aS
		aA = aT
		goto g
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gN
	if gN != 0 {
		az = aS
		aA = aT
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	az = aS
	aA = aT
	goto g
h:
	if al == 0 {
		az = aj
		aA = ak
		goto g
	}
	aS = aj
	aT = ak
	aU = al
	goto x
p:
	gK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gK {
		aj = aw
		ak = ax
		al = ay
		goto h
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gL
	if gL != 0 {
		aj = aw
		ak = ax
		al = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	aj = aw
	ak = ax
	al = ay
	goto h
y:
	if bi == 0 {
		aj = bj
		ak = bk
		al = bl
		goto h
	}
	av = bi
	aw = bj
	ax = bk
	ay = bl
	goto p
z:
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gI {
		goto P
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gJ
	if gJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	bi = bP
	bj = bR
	bk = bQ
	bl = bS
	goto y
d:
	gG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gG {
		goto Q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gH
	if gH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if aa != 0 {
		goto bm
	}
	aj = ac
	ak = ab
	al = ad
	goto h
b:
	gF = 0
	Q = N
	aa = gF
	ab = O
	ac = P
	ad = gF
	goto d
A:
	gE = 0
	Q = bM
	aa = bN
	ab = bO
	ac = gE
	ad = gE
	goto d
bh:
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	bq = c + 60
	e = 0
q:
	hg = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[2])))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if b6 == 0 {
		goto bn
	}
	hi = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	v = hi
bo:
	if v != 0 {
		goto bp
	}
	f = 370
	g = e
	h = 0
	goto a
bq:
	f = 388
	g = l
	h = gw
	goto a
bn:
	hj = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	v = hj
	goto bo
bp:
	hk = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[3])))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if b8 == 0 {
		goto br
	}
	hm = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, b, b7)
	a = m.M
	ag = hm
bs:
	a0 = 370
	a1 = 0
	if ag == a1 {
		N = v
		O = a0
		P = a1
		goto b
	}
	b9 = m.Env.PyObject_Size(m, ag)
	a = m.M
	if b9 != -1 {
		goto bt
	}
	Q = v
	aa = ag
	ab = a0
	ac = a1
	ad = 0
	goto d
br:
	hn = m.Env.PyObject_GetAttr(m, b, b7)
	a = m.M
	ag = hn
	goto bs
bt:
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	am = m.Env.PyLong_FromSsize_t(m, b9)
	a = m.M
	if am == 0 {
		N = v
		O = a0
		P = a1
		goto b
	}
	cc = 0
	cd = Fn1263(m, v, am)
	a = m.M
	if !(cc <= cd) {
		Q = v
		aa = am
		ab = a0
		ac = cc
		ad = 0
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	if cd == 0 {
		goto i
	}
	ho = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[3])))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if cj == 0 {
		goto bu
	}
	hq = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, b, ci)
	a = m.M
	q = hq
bv:
	if q != 0 {
		goto bw
	}
	f = 372
	g = e
	h = 0
	goto a
e:
	gs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gs {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gs + 1
bx:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gt
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	l = m.Env.PyObject_VectorcallMethod(m, kW, c+56, int32(-2147483647), gt)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gu {
		goto V
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gv
	if gv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
V:
	gw = 0
	if l != 0 {
		goto by
	}
	f = 386
	g = e
	h = gw
	goto a
c:
	gr = 0
	aR = X
	bP = gr
	bQ = Y
	bR = gr
	bS = Z
	goto z
B:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto e
l:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kz = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[4])))
	if f7 <= bf {
		goto W
	}
	if bf <= f7>>1 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf + 1
	kA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kA+bf<<2))) = bg
bA:
	kC = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[2])))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if ga == 0 {
		goto bB
	}
	kE = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, b, f9)
	a = m.M
	p = kE
bC:
	if p != 0 {
		goto bD
	}
	f = 376
	g = e
	h = 0
	goto a
X:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f1 {
		goto Y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if f0 != 0 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f3 <= kv>>1 {
		goto bE
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f4
	kw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+f4<<2)))
	aQ = kx
bF:
	if aQ != 0 {
		goto bG
	}
	f = 374
	g = e
	h = cL
	goto a
C:
	az = 0
	aA = 379
	goto g
Z:
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto e
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fZ
	if fZ == 0 {
		bL = z
		goto B
	}
	goto e
i:
	ja = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[2])))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eo == 0 {
		goto bH
	}
	jc = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, b, en)
	a = m.M
	B = jc
bI:
	if B == 0 {
		goto aa
	}
	je = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[3])))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eq == 0 {
		goto bJ
	}
	jg = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, b, ep)
	a = m.M
	ai = jg
bK:
	a9 = 390
	ba = 0
	if ai == ba {
		N = B
		O = a9
		P = ba
		goto b
	}
	er = m.Env.PyObject_Size(m, ai)
	a = m.M
	if er != -1 {
		goto bL
	}
	Q = B
	aa = ai
	ab = a9
	ac = ba
	ad = 0
	goto d
bu:
	hr = m.Env.PyObject_GetAttr(m, b, ci)
	a = m.M
	q = hr
	goto bv
bw:
	hs = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[2])))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if cl == 0 {
		goto bM
	}
	hu = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	D = hu
bN:
	if D != 0 {
		goto bO
	}
	X = q
	Y = 372
	Z = 0
	goto c
bM:
	hv = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	D = hv
	goto bN
bO:
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+52))
	co = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	if co == 0 {
		goto ab
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto ab
	}
	hw = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, q, D)
	a = m.M
	i = hw
ac:
	if i != 0 {
		goto bP
	}
	bM = D
	bN = q
	bO = 372
	goto A
ab:
	if cn == 0 {
		goto bQ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if hx != 0 {
		hy = Fn1275(m, q, D)
		a = m.M
		i = hy
		goto ac
	}
bQ:
	hz = Fn1276(m, q, D)
	a = m.M
	i = hz
	goto ac
bP:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto ae
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cu = 1
	hA = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[4])))
	if i == cv {
		aD = cu
		goto D
	}
	hB = m.G5
	if i == hB {
		goto af
	}
	hC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G33
	if hC != hD {
		goto bR
	}
	hE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hE != 1 {
		goto af
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = aB & 32
	cw = int32(uint32(aB)>>2) & 7
	if cw == 1 {
		goto bS
	}
	if cw != 2 {
		goto bT
	}
	if br == 0 {
		goto bU
	}
	if aB&64 != 0 {
		goto bV
	}
	cx = 28
bW:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(i+cx))))
	aC = hF
r:
	if aC == 46 {
		aD = cu
		goto D
	}
af:
	aD = 0
D:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	if aD == 0 {
		goto bX
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 0 {
		goto l
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(hO+cF<<2+-4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
	if a2 == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 2
ah:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cG
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	x = m.Env.PyObject_VectorcallMethod(m, hQ, c+56, int32(-2147483647), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto E
	}
	bs = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		cJ = bs
		goto bY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI
bY:
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	cL = 0
	if x != 0 {
		goto bZ
	}
	f = 373
	g = e
	h = cL
	goto a
bR:
	cB = 0
	hN = m.Env.PyObject_RichCompare(m, i, cv, int32(2))
	a = m.M
	cC = Fn1252(m, hN)
	a = m.M
	if cB <= cC {
		aD = cC
		goto D
	}
	bi = i
	bj = 0
	bk = 372
	bl = cB
	goto y
bT:
	if br == 0 {
		goto b0
	}
	if aB&64 != 0 {
		goto b1
	}
	cz = 28
b2:
	cA = i + cz
b3:
	hM = *(*int32)(unsafe.Add(a, uint32(cA)))
	aC = hM
	goto r
bU:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	aC = hK
	goto r
bS:
	if br == 0 {
		goto b4
	}
	if aB&64 != 0 {
		goto b5
	}
	cy = 28
b6:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(i+cy))))
	aC = hG
	goto r
bV:
	cx = 20
	goto bW
b4:
	hH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	aC = hI
	goto r
b5:
	cy = 20
	goto b6
b0:
	hL = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cA = hL
	goto b3
b1:
	cz = 20
	goto b2
bX:
	hV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[3])))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if cP == 0 {
		goto b7
	}
	hX = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	r = hX
b8:
	if r != 0 {
		goto b9
	}
	f = 378
	g = e
	h = 0
	goto a
bZ:
	hR = m.G26
	if x == hR {
		goto ai
	}
	hS = m.G14
	if x == hS {
		goto ai
	}
	hT = m.G5
	if x != hT {
		goto ca
	}
ai:
	hU = m.G26
	f0 = base.B2i32(x == hU)
	goto X
ca:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if cM <= cN {
		f0 = cN
		goto X
	}
	bi = x
	bj = 0
	bk = 373
	bl = cM
	goto y
b7:
	hY = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	r = hY
	goto b8
b9:
	hZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[2])))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if cR == 0 {
		goto cb
	}
	h1 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, b, cQ)
	a = m.M
	E = h1
cc:
	cS = 378
	a3 = 0
	if E == a3 {
		X = r
		Y = cS
		Z = a3
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+52))
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+56))
	if cV == 0 {
		goto aj
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW == 0 {
		goto aj
	}
	h3 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, r, E)
	a = m.M
	j = h3
ak:
	if j != 0 {
		goto cd
	}
	aR = r
	bP = E
	bQ = cS
	bR = 0
	bS = a3
	goto z
cb:
	h2 = m.Env.PyObject_GetAttr(m, b, cQ)
	a = m.M
	E = h2
	goto cc
aj:
	if cU == 0 {
		goto ce
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if h4 != 0 {
		h5 = Fn1275(m, r, E)
		a = m.M
		j = h5
		goto ak
	}
ce:
	h6 = Fn1276(m, r, E)
	a = m.M
	j = h6
	goto ak
cd:
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	c1 = 1
	h7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[6])))
	if j == c2 {
		a4 = c1
		goto F
	}
	h8 = m.G5
	if j == h8 {
		goto an
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ia = m.G33
	if h9 != ia {
		goto cf
	}
	ib = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ib != 1 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bt = aE & 32
	c3 = int32(uint32(aE)>>2) & 7
	if c3 == 1 {
		goto cg
	}
	if c3 != 2 {
		goto ch
	}
	if bt == 0 {
		goto ci
	}
	if aE&64 != 0 {
		goto cj
	}
	c4 = 28
ck:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(j+c4))))
	aF = ic
s:
	if aF == 34 {
		a4 = c1
		goto F
	}
an:
	a4 = 0
F:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if a4 == 0 {
		goto cl
	}
	dc = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[7])))
	bu = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[8])))
	in = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, im, bu, in)
	a = m.M
	if aG == 0 {
		goto cm
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dd {
		y = aG
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dd + 1
	y = aG
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dg {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dg + 1
cn:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dh
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aH = m.Env.PyObject_VectorcallMethod(m, is, c+56, int32(-2147483647), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < di {
		goto aq
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	if dj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aq:
	if aH != 0 {
		goto co
	}
	X = y
	Y = 379
	Z = a3
	goto c
cf:
	c8 = 0
	il = m.Env.PyObject_RichCompare(m, j, c2, int32(2))
	a = m.M
	c9 = Fn1252(m, il)
	a = m.M
	if c8 <= c9 {
		a4 = c9
		goto F
	}
	N = j
	O = 378
	P = c8
	goto b
ch:
	if bt == 0 {
		goto cp
	}
	if aE&64 != 0 {
		goto cq
	}
	c6 = 28
cr:
	c7 = j + c6
cs:
	ik = *(*int32)(unsafe.Add(a, uint32(c7)))
	aF = ik
	goto s
ci:
	ih = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(ih))))
	aF = ii
	goto s
cg:
	if bt == 0 {
		goto ct
	}
	if aE&64 != 0 {
		goto cu
	}
	c5 = 28
cv:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(j+c5))))
	aF = id
	goto s
cj:
	c4 = 20
	goto ck
ct:
	ie = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	aF = ig
	goto s
cu:
	c5 = 20
	goto cv
cp:
	ij = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c7 = ij
	goto cs
cq:
	c6 = 20
	goto cr
cl:
	iD = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[3])))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dC == 0 {
		goto cw
	}
	iF = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, b, dB)
	a = m.M
	s = iF
cx:
	if s != 0 {
		goto cy
	}
	f = 380
	g = e
	h = 0
	goto a
cm:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto cz
	}
	io = m.G20
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, de, ip)
	a = m.M
	if iq == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	df = Fn1199(m, bu)
	a = m.M
	if df == 0 {
		goto C
	}
	y = df
	goto ap
co:
	it = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iu = m.G32
	if it == iu {
		goto cA
	}
	do = -2147483647
	aI = y
	an = 0
	dp = bq
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = an
	U = Fn1200(m, aI, dp, do)
	a = m.M
	if an == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ar:
	du = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
as:
	if U == 0 {
		goto C
	}
	iv = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[10])))
	iw = m.G5
	if bx == iw {
		goto cC
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(dw)+84))
	iy = m.G33
	if dw == iy {
		goto at
	}
	if ix&268435456 == 0 {
		goto at
	}
cC:
	iz = m.Env.PyNumber_Remainder(m, bx, U)
	a = m.M
	z = iz
cD:
	if z != 0 {
		goto cE
	}
	N = U
	O = 379
	P = 0
	goto b
cA:
	bv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dk {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dk + 1
cF:
	dl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dl {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dl + 1
cG:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto au
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	do = 2
	aI = bv
	an = bw
	dp = c + 56
	goto cB
at:
	iA = m.Env.PyUnicode_Format(m, bx, U)
	a = m.M
	z = iA
	goto cD
cE:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto av
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dz <= a5 {
		goto aw
	}
	if a5 <= dz>>1 {
		goto aw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dA + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	iB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iB+a5<<2))) = z
	goto Z
aw:
	iC = m.Env.PyList_Append(m, d, z)
	a = m.M
	if iC != -1 {
		goto Z
	}
	X = z
	Y = 379
	Z = 0
	goto c
cw:
	iG = m.Env.PyObject_GetAttr(m, b, dB)
	a = m.M
	s = iG
	goto cx
cy:
	iH = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[2])))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dE == 0 {
		goto cI
	}
	iJ = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, b, dD)
	a = m.M
	F = iJ
cJ:
	if F != 0 {
		goto cK
	}
	X = s
	Y = 380
	Z = 0
	goto c
cI:
	iK = m.Env.PyObject_GetAttr(m, b, dD)
	a = m.M
	F = iK
	goto cJ
cK:
	dF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+56))
	if dH == 0 {
		goto ax
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if dI == 0 {
		goto ax
	}
	iL = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, s, F)
	a = m.M
	G = iL
ay:
	if G != 0 {
		goto cL
	}
	bM = F
	bN = s
	bO = 380
	goto A
ax:
	if dG == 0 {
		goto cM
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	if iM != 0 {
		iN = Fn1275(m, s, F)
		a = m.M
		G = iN
		goto ay
	}
cM:
	iO = Fn1276(m, s, F)
	a = m.M
	G = iO
	goto ay
cL:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto aA
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	iP = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[11])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dO == 0 {
		goto cN
	}
	iR = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, b, dN)
	a = m.M
	ah = iR
cO:
	if ah != 0 {
		goto cP
	}
	aS = 0
	aT = 380
	aU = G
	goto x
cN:
	iS = m.Env.PyObject_GetAttr(m, b, dN)
	a = m.M
	ah = iS
	goto cO
cP:
	dP = 0
	dQ = m.Env.PySequence_Contains(m, ah, G)
	a = m.M
	if !(dP <= dQ) {
		Q = ah
		aa = 0
		ab = 380
		ac = dP
		ad = G
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dT {
		goto aC
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	if dU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	if dQ != 1 {
		goto cQ
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iT == 0 {
		goto i
	}
	dV = 381
	dW = -1
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = dX + dW
	if uint32(dX) <= uint32(dY) {
		goto cR
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(iU+dY<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dZ {
		d0 = a6
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dZ + 1
	t = a6
cS:
	if t != 0 {
		goto cT
	}
	f = dV
	g = e
	h = 0
	goto a
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	if eg != 0 {
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ej <= i6>>1 {
		goto cU
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ek
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+ek<<2)))
	aJ = i8
cV:
	if aJ != 0 {
		goto cW
	}
	f = 382
	g = e
	h = a7
	goto a
cQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d8 + 1
cX:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d9
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	H = m.Env.PyObject_VectorcallMethod(m, i3, c+56, int32(-2147483647), d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aG:
	if H != 0 {
		goto cY
	}
	az = 0
	aA = 385
	goto g
cT:
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d1 + 1
cZ:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a7
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	A = m.Env.PyObject_VectorcallMethod(m, iX, c+56, int32(-2147483647), a7)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto H
	}
	by = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		d4 = by
		goto c0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto H
	}
	d4 = d3
c0:
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if A == 0 {
		f = dV
		g = e
		h = a7
		goto a
	}
	iY = m.G26
	if A == iY {
		goto aH
	}
	iZ = m.G14
	if A == iZ {
		goto aH
	}
	i0 = m.G5
	if A != i0 {
		goto c1
	}
aH:
	i1 = m.G26
	eg = base.B2i32(A == i1)
	goto aE
aD:
	t = d0
	goto cS
cR:
	iV = Fn1243(m, d, dW)
	a = m.M
	d0 = iV
	goto aD
c1:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if d6 <= d7 {
		eg = d7
		goto aE
	}
	N = A
	O = 381
	P = d6
	goto b
cY:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ec <= a8 {
		goto aI
	}
	if a8 <= ec>>1 {
		goto aI
	}
	ed = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ed {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ed + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+a8<<2))) = H
c3:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto e
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef == 0 {
		bL = H
		goto B
	}
	goto e
aI:
	i5 = m.Env.PyList_Append(m, d, H)
	a = m.M
	if i5 != -1 {
		goto c3
	}
	N = H
	O = 385
	P = 0
	goto b
cW:
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < el {
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = em
	if em != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto i
cU:
	i9 = Fn1291(m, d)
	a = m.M
	aJ = i9
	goto cV
bH:
	jd = m.Env.PyObject_GetAttr(m, b, en)
	a = m.M
	B = jd
	goto bI
aa:
	f = 390
	g = e
	h = 0
	goto a
bJ:
	jh = m.Env.PyObject_GetAttr(m, b, ep)
	a = m.M
	ai = jh
	goto bK
bL:
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aJ:
	ao = m.Env.PyLong_FromSsize_t(m, er)
	a = m.M
	if ao == 0 {
		N = B
		O = a9
		P = ba
		goto b
	}
	eu = 0
	ev = Fn1250(m, B, ao)
	a = m.M
	if !(eu <= ev) {
		Q = B
		aa = ao
		ab = a9
		ac = eu
		ad = 0
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto aK
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	ey = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ey {
		goto aL
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ez
	if ez != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aL:
	if ev != 0 {
		goto aM
	}
	ji = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[3])))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if eB == 0 {
		goto c4
	}
	jk = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, b, eA)
	a = m.M
	u = jk
c5:
	if u == 0 {
		goto aa
	}
	jm = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[2])))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eD == 0 {
		goto c6
	}
	jo = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, b, eC)
	a = m.M
	I = jo
c7:
	if I != 0 {
		goto c8
	}
	X = u
	Y = 390
	Z = 0
	goto c
aN:
	f = 391
	g = e
	h = 0
	goto a
c9:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jT = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[13])))
	if fh <= bb {
		goto aO
	}
	if bb <= fh>>1 {
		goto aO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fi {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fi + 1
da:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	jU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jU+bb<<2))) = bc
db:
	jW = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[2])))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if fk == 0 {
		goto dc
	}
	jY = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, b, fj)
	a = m.M
	n = jY
dd:
	if n != 0 {
		goto de
	}
	f = 394
	g = e
	h = 0
	goto a
aM:
	eX = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[7])))
	bA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[14])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jI, bA, jJ)
	a = m.M
	if aN == 0 {
		goto df
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		J = aN
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY + 1
	J = aN
aP:
	jN = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[15])))
	jO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if e2 == 0 {
		goto dg
	}
	jP = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, J, e1)
	a = m.M
	K = jP
dh:
	if K != 0 {
		goto di
	}
	X = J
	Y = 391
	Z = 0
	goto c
c4:
	jl = m.Env.PyObject_GetAttr(m, b, eA)
	a = m.M
	u = jl
	goto c5
c6:
	jp = m.Env.PyObject_GetAttr(m, b, eC)
	a = m.M
	I = jp
	goto c7
c8:
	eE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+52))
	eG = *(*int32)(unsafe.Add(a, uint32(eE)+56))
	if eG == 0 {
		goto aQ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if eH == 0 {
		goto aQ
	}
	jq = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, u, I)
	a = m.M
	k = jq
aR:
	if k != 0 {
		goto dj
	}
	bM = I
	bN = u
	bO = 390
	goto A
aQ:
	if eF == 0 {
		goto dk
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if jr != 0 {
		js = Fn1275(m, u, I)
		a = m.M
		k = js
		goto aR
	}
dk:
	jt = Fn1276(m, u, I)
	a = m.M
	k = jt
	goto aR
dj:
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto aS
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aS:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto aT
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aT:
	eM = 0
	ju = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[13])))
	if k == eN {
		aM = eM
		goto t
	}
	jv = m.G5
	if k != jv {
		goto dl
	}
	aM = 1
t:
	eV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eV {
		goto aU
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eW
	if eW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	if aM == 0 {
		goto c9
	}
	goto aM
dl:
	jw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jx = m.G33
	if jw != jx {
		goto dm
	}
	jy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jy != 1 {
		goto dn
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bz = aK & 32
	eO = int32(uint32(aK)>>2) & 7
	if eO == 1 {
		goto do
	}
	if eO != 2 {
		goto dp
	}
	if bz == 0 {
		goto dq
	}
	if aK&64 != 0 {
		goto dr
	}
	eP = 28
ds:
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(k+eP))))
	aL = jz
u:
	if aL == 64 {
		aM = eM
		goto t
	}
dn:
	aM = 1
	goto t
dm:
	eT = 0
	jH = m.Env.PyObject_RichCompare(m, k, eN, int32(3))
	a = m.M
	eU = Fn1252(m, jH)
	a = m.M
	if eU < eT {
		aj = eT
		ak = 390
		al = k
		goto h
	}
	aM = eU
	goto t
dp:
	if bz == 0 {
		goto dt
	}
	if aK&64 != 0 {
		goto du
	}
	eR = 28
dv:
	eS = k + eR
dw:
	jG = *(*int32)(unsafe.Add(a, uint32(eS)))
	aL = jG
	goto u
dq:
	jD = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(jD))))
	aL = jE
	goto u
do:
	if bz == 0 {
		goto dx
	}
	if aK&64 != 0 {
		goto dy
	}
	eQ = 28
dz:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(k+eQ))))
	aL = jA
	goto u
dr:
	eP = 20
	goto ds
dx:
	jB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	aL = jC
	goto u
dy:
	eQ = 20
	goto dz
dt:
	jF = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eS = jF
	goto dw
du:
	eR = 20
	goto dv
df:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto dA
	}
	jK = m.G20
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, eZ, jL)
	a = m.M
	if jM == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	e0 = Fn1199(m, bA)
	a = m.M
	if e0 == 0 {
		goto aN
	}
	J = e0
	goto aP
dg:
	jQ = m.Env.PyObject_GetAttr(m, J, e1)
	a = m.M
	K = jQ
	goto dh
di:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto aV
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aV:
	jR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jS = m.G32
	if jR == jS {
		goto dB
	}
	aO = K
	e9 = -2147483647
	ap = 0
	fa = bq
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	fb = Fn1200(m, aO, fa, e9)
	a = m.M
	if ap == 0 {
		goto I
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fc {
		goto I
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fd
	if fd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	fe = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fe {
		goto aW
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff
	if ff != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aW:
	fg = 0
	if fb != 0 {
		R = fb
		S = e
		T = fg
		goto k
	}
	f = 391
	g = e
	h = fg
	goto a
dB:
	bB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e5 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = e5 + 1
dD:
	e6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < e6 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = e6 + 1
dE:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto aX
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aX:
	aO = bB
	e9 = 2
	ap = bC
	fa = c + 56
	goto dC
aO:
	jV = m.Env.PyList_Append(m, d, bc)
	a = m.M
	if jV != -1 {
		goto db
	}
	f = 393
	g = e
	h = 0
	goto a
dc:
	jZ = m.Env.PyObject_GetAttr(m, b, fj)
	a = m.M
	n = jZ
	goto dd
de:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j0 = m.G27
	j1 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[16])))
	if fl != j0 {
		goto dF
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bD&1 == 0 {
		goto dG
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fm {
		V = aq
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fm + 1
	V = aq
aY:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto aZ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aZ:
	kb = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[2])))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if fu == 0 {
		goto dH
	}
	kd = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, b, ft, V)
	a = m.M
	fv = kd
dI:
	fw = 0
	if fw <= fv {
		goto dJ
	}
	av = V
	aw = fw
	ax = 394
	ay = 0
	goto p
m:
	if ar != 0 {
		V = ar
		goto aY
	}
	aS = 0
	aT = 394
	aU = n
	goto x
dK:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if fn != 0 {
		goto dL
	}
	fq = fp
dM:
	ka = m.Env.PyLong_FromLong(m, fq+1)
	a = m.M
	ar = ka
	goto m
dF:
	j7 = m.G25
	if fl != j7 {
		goto dN
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	j8 = m.Env.PyFloat_FromDouble(m, base.F64_add(k8, float64(1)))
	a = m.M
	ar = j8
	goto m
dG:
	fn = bD & 2
	fo = int32(uint32(bD) >> 3)
	if fo == 1 {
		goto dK
	}
	if fo != 2 {
		goto dO
	}
	k4 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	k5 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	g0 = k4<<30 | k5
	if fn != 0 {
		goto dP
	}
	g1 = g0
dQ:
	j2 = m.Env.PyLong_FromLongLong(m, g1+1)
	a = m.M
	ar = j2
	goto m
dO:
	j3 = m.G27
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+48))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, n, aq)
	a = m.M
	ar = j6
	goto m
dP:
	g1 = 0 - g0
	goto dQ
dN:
	j9 = m.Env.PyNumber_InPlaceAdd(m, n, aq)
	a = m.M
	ar = j9
	goto m
dL:
	fq = 0 - fp
	goto dM
dH:
	ke = m.Env.PyObject_SetAttr(m, b, ft, V)
	a = m.M
	fv = ke
	goto dI
dJ:
	fx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fx {
		goto a0
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fy
	if fy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fz {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fz + 1
dR:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bE
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	bd = m.Env.PyObject_VectorcallMethod(m, kg, c+56, int32(-2147483647), bE)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fA {
		goto a1
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	if fB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a1:
	if bd == 0 {
		f = 395
		g = e
		h = bE
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fC {
		goto a2
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fD
	if fD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a2:
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fE {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fE + 1
dS:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bF
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	o = m.Env.PyObject_VectorcallMethod(m, ki, c+56, int32(-2147483647), bF)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fF {
		goto a3
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	if fG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a3:
	if o == 0 {
		f = 396
		g = e
		h = bF
		goto a
	}
	kj = m.G26
	if o == kj {
		goto a4
	}
	kk = m.G14
	if o == kk {
		goto a4
	}
	kl = m.G5
	if o != kl {
		goto dT
	}
a4:
	km = m.G26
	fI = base.B2i32(o == km)
dU:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[14])))
	C = Fn1190(m, ko)
	a = m.M
	if fI != 0 {
		goto dV
	}
	if C == 0 {
		goto dW
	}
	R = C
	S = e
	T = o
	goto k
J:
	f = bJ
	g = e
	h = o
	goto a
dT:
	fH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= fH {
		fI = fH
		goto dU
	}
	bJ = 397
	goto J
a5:
	bJ = 401
	goto J
dW:
	bJ = 400
	goto J
dV:
	if C == 0 {
		goto a5
	}
	kp = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[15])))
	kq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fK == 0 {
		goto dX
	}
	kr = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, C, fJ)
	a = m.M
	L = kr
dY:
	if L != 0 {
		goto dZ
	}
	N = C
	O = 401
	P = o
	goto b
dX:
	ks = m.Env.PyObject_GetAttr(m, C, fJ)
	a = m.M
	L = ks
	goto dY
dZ:
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		goto a6
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	kt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ku = m.G32
	if kt == ku {
		goto d0
	}
	bI = 0
	fR = -2147483647
	aP = L
	fS = bq
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI
	as = Fn1200(m, aP, fS, fR)
	a = m.M
	Fn1179(m, bI)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		goto a7
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU
	if fU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	if as == 0 {
		goto a5
	}
	fV = 0
	be = Fn1251(m, as, o, fV)
	a = m.M
	if be != 0 {
		goto d2
	}
	av = as
	aw = o
	ax = 401
	ay = fV
	goto p
d0:
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fN {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fN + 1
d3:
	fO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fO {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fO + 1
d4:
	fP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fP {
		goto a8
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	if fQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a8:
	bI = bH
	fR = 2
	aP = bG
	fS = c + 56
	goto d1
d2:
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if !(fW <= 1073741823) {
		R = be
		S = e
		T = o
		goto k
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		R = be
		S = e
		T = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	R = be
	S = e
	T = o
	goto k
bE:
	ky = Fn1291(m, d)
	a = m.M
	aQ = ky
	goto bF
bG:
	f5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f5 {
		goto l
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f6
	if f6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto l
W:
	kB = m.Env.PyList_Append(m, d, bg)
	a = m.M
	if kB != -1 {
		goto bA
	}
	f = 375
	g = e
	h = 0
	goto a
bB:
	kF = m.Env.PyObject_GetAttr(m, b, f9)
	a = m.M
	p = kF
	goto bC
bD:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kG = m.G27
	kH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[16])))
	if gb != kG {
		goto d5
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bK&1 == 0 {
		goto d6
	}
	gc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gc {
		W = at
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gc + 1
	W = at
a9:
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto ba
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gj
	if gj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ba:
	kR = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[2])))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(kS)+76))
	if gl == 0 {
		goto d7
	}
	kT = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, b, gk, W)
	a = m.M
	gm = kT
d8:
	gn = 0
	if gn <= gm {
		goto d9
	}
	X = W
	Y = 376
	Z = gn
	goto c
n:
	if au != 0 {
		W = au
		goto a9
	}
	gh = 0
	av = p
	aw = gh
	ax = 376
	ay = gh
	goto p
ea:
	gf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gd != 0 {
		goto eb
	}
	gg = gf
ec:
	kQ = m.Env.PyLong_FromLong(m, gg+1)
	a = m.M
	au = kQ
	goto n
d5:
	kN = m.G25
	if gb != kN {
		goto ed
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kO = m.Env.PyFloat_FromDouble(m, base.F64_add(k9, float64(1)))
	a = m.M
	au = kO
	goto n
d6:
	gd = bK & 2
	ge = int32(uint32(bK) >> 3)
	if ge == 1 {
		goto ea
	}
	if ge != 2 {
		goto ee
	}
	k6 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	k7 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	g2 = k6<<30 | k7
	if gd != 0 {
		goto ef
	}
	g3 = g2
eg:
	kI = m.Env.PyLong_FromLongLong(m, g3+1)
	a = m.M
	au = kI
	goto n
ee:
	kJ = m.G27
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+48))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, p, at)
	a = m.M
	au = kM
	goto n
ef:
	g3 = 0 - g2
	goto eg
ed:
	kP = m.Env.PyNumber_InPlaceAdd(m, p, at)
	a = m.M
	au = kP
	goto n
eb:
	gg = 0 - gf
	goto ec
d7:
	kU = m.Env.PyObject_SetAttr(m, b, gk, W)
	a = m.M
	gm = kU
	goto d8
d9:
	gp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gp {
		goto e
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gq
	if gq != 0 {
		goto e
	}
	bL = W
	goto B
by:
	if e == 0 {
		goto K
	}
	gx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gx {
		goto K
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gy
	if gy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if aD != 0 {
		e = l
		goto q
	}
	kX = m.G26
	if l == kX {
		goto bb
	}
	kY = m.G14
	if l == kY {
		goto bb
	}
	kZ = m.G5
	if l != kZ {
		goto eh
	}
bb:
	k0 = m.G26
	gA = base.B2i32(l == k0)
ei:
	if gA == 0 {
		e = l
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gB <= bh {
		goto bc
	}
	if bh <= gB>>1 {
		goto bc
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gC + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh + 1
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k1+bh<<2))) = l
	e = l
	goto q
eh:
	gz = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= gz {
		gA = gz
		goto ei
	}
	f = 387
	g = l
	h = 0
	goto a
bc:
	k2 = m.Env.PyList_Append(m, d, l)
	a = m.M
	if k2 != -1 {
		e = l
		goto q
	}
	goto bq
bm:
	aR = aa
	bP = 0
	bQ = ab
	bR = ac
	bS = ad
	goto z
}
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bE, b, bF, Q, R, ae, bG, bH, s, G, bI, bJ, bK, H, af int32
	var t, c, ag, I, bL, bM, bN, ah, ai, aj, bO, bP, ak, al, J, am int32
	var bQ, an, K, e, S, ao, f, d, bR, bS, ap, v, bT, T, aq, U int32
	var ar, as, V, bU, W, X, at, au, bV, bW, bX, av, aw, ax, u, ay int32
	var bY, az, g, h, bZ, b0, Y, aA, b1, L, Z, aB, b2, N, aC, aD int32
	var aE, aF, b3, aG, aH, aI, aJ, aK, aL, b4, b5, b6, B, C, aM, aN int32
	var aO, aP, aQ, j, aR, aS, aT, b7, aa, b8, D, aU, aV, b9, ca, cb int32
	var aW, i, cc, aX, cd, aY, ce, cf, w, aZ, cg, ch, ab, ac, a0, a1 int32
	var a2, a3, E, a4, x, a5, a6, O, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, ci, bg, bh, k, l, n, y, z, A, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, o, p, q, bv, bw, bx, by, bz, bA int32
	var r, P, bB, bC, bD, F int32
	var cj int64
	_, _ = bK, bN
	ad = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bF = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	if l3 == ad {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 46671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 107423
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+106803, b)
	a = m.M
a:
	bD = m.G1
	Fn3552(m, bD+46652, 492, bD+3459)
	a = m.M
	F = 0
d:
	m.G0 = b + 80
	return F
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		F = r
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		F = r
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		F = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = r
	goto d
J:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = m.G11
	if aj == bO {
		goto K
	}
	bP = m.G13
	if aj != bP {
		goto L
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
M:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	e = t
	S = al
N:
	ao = 0
	f = ao
	d = ao
O:
	if S != 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR != bS {
		goto Q
	}
	if ap <= v {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bT+v<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if aq < 1073741824 {
		as = aq
		V = T
		goto u
	}
	W = v
	X = T
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W + 1
	j = X
R:
	if f == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[19])))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[20])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b7, aa, b8)
	a = m.M
	if D == 0 {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		i = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
	i = D
w:
	cc = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[21])))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aY == 0 {
		goto T
	}
	ce = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, j, aX)
	a = m.M
	w = ce
U:
	aZ = 495
	if w != 0 {
		goto V
	}
	k = 0
	l = i
	n = e
	y = j
	z = d
	A = aZ
c:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if k == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bo = m.G1
	Fn3552(m, bo+46652, A, bo+3459)
	a = m.M
	bt = y
	bu = z
W:
	o = 0
	p = bt
	q = bu
f:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if p == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		r = o
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		r = o
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		r = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = o
	goto b
X:
	if s == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
k:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto J
	}
	ag = m.G1
	Fn3552(m, ag+46652, 493, ag+3459)
	a = m.M
	r = 0
	goto b
s:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	t = H
	goto k
t:
	bG = m.G1
	bH = Fn3650(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bG+46671)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto X
	}
	if l2 != 0 {
		t = s
		goto k
	}
	if s != 0 {
		t = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 46671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 107423
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, G+106803, b+32)
	a = m.M
	goto a
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto t
z:
	bs = m.G1
	Fn3552(m, bs+46652, bp, bs+3459)
	a = m.M
	bt = bq
	bu = br
	goto W
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	J = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if J == 0 {
		am = 0
		bp = 494
		bq = am
		br = am
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	if an != 0 {
		e = J
		S = an
		goto N
	}
	K = 0
	k = K
	l = K
	n = J
	y = K
	z = K
	A = 494
	goto c
A:
	bh = 0
	k = bh
	l = bh
	n = e
	y = j
	z = d
	A = bg
	goto c
B:
	bg = 495
	goto A
aa:
	k = 0
	l = bf
	n = e
	y = j
	z = O
	A = 496
	goto c
e:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto C
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto ab
	}
	bp = 497
	bq = f
	br = d
	goto z
P:
	at = m.T0[S].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if at != 0 {
		j = at
		goto R
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto e
	}
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = Fn3576(m, au, bW)
	a = m.M
	if bX != 0 {
		goto ac
	}
	av = 0
	k = av
	l = av
	n = e
	y = f
	z = d
	A = 494
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = bU
	X = V
	goto v
Q:
	if ap <= v {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+16+v<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		W = v
		X = U
		goto v
	}
	as = ar
	V = U
	goto u
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ab:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	bY = m.Env.PyDict_Size(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ad:
	g = 0
	h = ay
ae:
	bZ = m.Env.PyDict_Size(m, c)
	a = m.M
	if bY != bZ {
		goto af
	}
	b0 = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		L = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = b1
ah:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		N = Z
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = b2
ai:
	if g == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	b3 = m.Env.PyDict_SetItem(m, u, N, L)
	a = m.M
	if b3 == 0 {
		g = L
		h = N
		goto ae
	}
	B = L
	C = N
aj:
	if B == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	aO = 0
	if C == aO {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	k = c
	l = aO
	n = u
	y = f
	z = d
	A = 497
	goto c
af:
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+49297)
	a = m.M
	B = g
	C = h
	goto aj
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if g == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if h == 0 {
		o = u
		p = f
		q = d
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		o = u
		p = f
		q = d
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		o = u
		p = f
		q = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = u
	p = f
	q = d
	goto f
S:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ak
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aV, ca)
	a = m.M
	if cb == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aW = Fn3555(m, aa)
	a = m.M
	if aW == 0 {
		goto B
	}
	i = aW
	goto w
T:
	cf = m.Env.PyObject_GetAttr(m, j, aX)
	a = m.M
	w = cf
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = m.G32
	if cg == ch {
		goto al
	}
	E = i
	a4 = -2147483647
	x = 0
	a5 = b + 68
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	a6 = 0
	O = Fn3548(m, E, a5, a4, a6)
	a = m.M
	if x == a6 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if O == 0 {
		bg = aZ
		goto A
	}
	if d == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bf = 0
	ci = m.Env.PyDict_SetItem(m, c, O, j)
	a = m.M
	if bf <= ci {
		f = j
		d = O
		goto O
	}
	goto aa
al:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	E = ab
	a4 = 2
	x = ac
	a5 = b + 64
	goto am
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	id = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = id
	lJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj + 73048
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj + 107423
	iD = m.G16
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, bj+106803, b+16)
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
	Fn6255(m, ia+73010, 1449, ia+2714)
	a = m.M
	ib = 0
bi:
	m.G0 = b + 256
	return ib
T:
	h6 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(h5)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h6 + 73048
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lF
	lG = m.G16
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_Format(m, lH, h6+96915, b+80)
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
	Fn6255(m, h0+73010, an, h0+2714)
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
	bl = Fn6235(m, aW, dj, dk, dl)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk + 73048
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk + 107423
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, bk+106803, b+48)
	a = m.M
	goto f
bo:
	db = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iG = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[31])))
	bM = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bL + 73048
	iz = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iz
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, bL+96915, b)
	a = m.M
	goto f
S:
	bJ = 0
	ie = m.G1
	ig = Fn6687(m, l3, l1+l2<<2, b+192, bJ, b+128, l2, bH, ie+73048, bJ)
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
	bg = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[33])))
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
	de = Fn6258(m, bM)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[31])))
	bP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[34])))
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
	E = Fn6235(m, aY, dB, dC, dD)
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
	m.Env.PyErr_SetString(m, i0, iY+67586)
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
	dw = Fn6258(m, bP)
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
	dN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[35])))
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
	m.Env.PyErr_SetString(m, jd, jb+67586)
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
	bn = Fn6235(m, i5, b+196, -2147483647, bT)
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
	jo = m.Env.PyErr_Format(m, jn, jl+59182, b+96)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[36])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[37])))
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
	f = Fn6818(m, ao, cF, dU)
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
	ee = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[38])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[31])))
	bZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[39])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[40])))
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
	eu = Fn6258(m, bZ)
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
	k = Fn6235(m, a3, eC, eD, eE)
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
	eL = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[41])))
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
	m.Env.PyErr_SetString(m, kb, j9+67586)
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
	m.Env.PyErr_SetString(m, ko, km+67586)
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
	bt = Fn6235(m, kg, b+196, -2147483647, b3)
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
	kz = m.Env.PyErr_Format(m, ky, kw+59182, b+112)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[42])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[43])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[44])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[31])))
	b7 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[39])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[45])))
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
	fx = Fn6258(m, b7)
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
	N = Fn6235(m, bc, fF, fE, fG)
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
	fN = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[46])))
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
	li = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[31])))
	ca = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[47])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[48])))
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
	fS = Fn6258(m, ca)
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
	fW = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[48])))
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
	ar = Fn6235(m, be, f2, f3, f4)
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
	gd = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[49])))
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
	au = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[50])))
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
func Fn6895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, hb, b, d, hc, hd, cc, he, hf, hg, bp, cd, hh, hi, ce, hj int32
	var hk, hl, e, hm, au, hn, ho, bq, hp, hq, hr, hs, cf, ht, cg, ch int32
	var ci, cj, ck, cl, cm, s, hu, hv, hw, hx, hy, br, cn, co, cp, cq int32
	var hz, av, hA, hB, bs, hC, hD, hE, cr, t, hF, hG, hH, hI, hJ, bt int32
	var cs, ct, cu, hK, aw, cv, cw, ak, cx, hL, hM, hN, ax, cy, cz, cA int32
	var cB, cC, cD, cE, hO, a0, cF, cG, ay, bu, cH, hP, hQ, a1, hR, hS int32
	var A, hT, hU, bv, bw, cI, cJ, cK, cL, cM, cN, a2, al, cO, hV, Q int32
	var cP, az, cQ, cR, cS, cT, cU, cV, cW, bx, cX, cY, cZ, hW, by, hX int32
	var aA, c0, c1, hY, hZ, h0, c2, u, h1, h2, bz, bA, c3, c4, c5, c6 int32
	var c7, c8, am, R, c9, h3, S, da, aB, db, dc, dd, de, df, dg, dh int32
	var di, dj, bB, bC, dk, dl, dm, bD, bE, dn, do, dp, an, dq, h4, h5 int32
	var h6, aC, dr, ds, dt, du, dv, dw, h7, a3, dx, dy, f, dz, dA, h8 int32
	var h9, dB, dC, a4, dD, ia, bF, a5, dE, ib, dF, a6, dG, dH, aD, ic int32
	var id, ie, ig, dI, dJ, dK, ih, ii, ij, a7, dL, a8, dM, a9, dN, g int32
	var ik, dO, il, ba, T, im, ao, in, aE, io, ip, dP, dQ, U, k, V int32
	var iq, ir, is, it, dR, iu, dS, bG, iv, dT, iw, ix, h, iy, aF, iz int32
	var iA, bH, iB, iC, iD, dU, v, iE, iF, iG, iH, iI, bI, dV, dW, dX int32
	var iJ, aG, dY, dZ, iK, d0, bJ, iL, d1, iM, iN, W, d2, iO, iP, d3 int32
	var d4, d5, bb, d6, d7, iQ, iR, d8, aH, d9, ea, eb, ec, iS, l, iT int32
	var iU, iV, iW, ed, ee, ef, eg, eh, X, ei, iX, bK, iY, iZ, Y, ej int32
	var i0, i1, aI, ek, el, em, en, eo, ep, eq, er, bc, es, et, i2, eu int32
	var bL, i3, ev, i4, i5, i, i6, aJ, i7, i8, bM, i9, ja, jb, ew, w int32
	var jc, jd, je, jf, jg, bN, ex, ey, ez, jh, aK, eA, eB, ji, eC, bO int32
	var jj, eD, jk, jl, j, jm, aL, jn, jo, bP, jp, jq, jr, eE, x, js int32
	var jt, ju, jv, jw, bQ, eF, eG, eH, jx, aM, eI, eJ, bd, eK, eL, jy int32
	var jz, eM, aN, eN, eO, eP, eQ, jA, n, jB, jC, jD, jE, eR, eS, eT int32
	var eU, eV, eW, jF, bR, jG, aO, eX, eY, jH, jI, jJ, eZ, y, jK, jL int32
	var bS, bT, e0, e1, e2, e3, aP, ap, e4, e5, jM, e6, p, e7, e8, e9 int32
	var fa, jN, jO, jP, jQ, fb, fc, fd, fe, ff, Z, fg, jR, bU, jS, jT int32
	var aa, fh, jU, jV, aQ, fi, fj, fk, fl, fm, fn, fo, fp, be, fq, fr int32
	var fs, jW, bV, jX, aR, ft, fu, jY, jZ, j0, fv, z, j1, j2, bW, bX int32
	var fw, fx, fy, fz, fA, aq, fB, ab, fC, j3, ac, fD, aS, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, bY, bZ, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var b0, b1, fV, fW, b2, fX, j4, j5, fY, j6, j7, j8, o, fZ, f0, f1 int32
	var j9, ka, q, f2, b3, f3, f4, f5, kb, kc, kd, ke, f6, f7, f8, f9 int32
	var ga, kf, kg, B, kh, ki, b4, b5, gb, gc, gd, ge, bf, gf, gg, ar int32
	var kj, kk, ad, gh, r, gi, gj, gk, gl, gm, gn, gp, gq, kl, bg, km int32
	var gr, kn, gs, ko, kp, ae, kq, kr, as, gt, gu, ks, af, gv, kt, ku int32
	var gw, gx, gy, gz, gA, gB, gC, gD, b6, gE, gF, kv, kw, C, kx, ky int32
	var b7, b8, gG, gH, gI, gJ, at, gK, gL, bh, kz, kA, ag, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, bi, gV, kB, kC, kD, kE, kF, gW, b9, ca int32
	var bj, gX, gY, gZ, g0, kG, kH, kI, kJ, kK, D, E, F, G, aT, aU int32
	var aV, aW, aX, g1, g2, H, I, J, K, L, N, O, P, g3, g4, ah int32
	var ai, aj, bk, bl, bm, g5, g6, aY, aZ, bn, bo, g7, g8, c, kL, g9 int32
	var kM, ha int32
	_, _, _ = ig, ij, kK
	cb = 0
	hb = m.G0
	b = hb - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hc {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	default:
		ha = cb
	}
bj:
	m.G0 = b + 80
	return ha
c:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ha = kM
	goto bj
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto c
a:
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if kL == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	g9 = m.G1
	Fn6255(m, g9+65652, c, g9+2714)
	a = m.M
	goto b
M:
	g7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g7 {
		c = bn
		goto a
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g8
	if g8 != 0 {
		c = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	c = bn
	goto a
i:
	if aZ == 0 {
		c = aY
		goto a
	}
	bn = aY
	bo = aZ
	goto M
N:
	g5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g5 {
		aY = bk
		aZ = bl
		goto i
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g6
	if g6 != 0 {
		aY = bk
		aZ = bl
		goto i
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aY = bk
	aZ = bl
	goto i
f:
	if aj == 0 {
		aY = ah
		aZ = ai
		goto i
	}
	bk = ah
	bl = ai
	bm = aj
	goto N
g:
	g3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g3 {
		ah = L
		ai = O
		aj = P
		goto f
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g4
	if g4 != 0 {
		ah = L
		ai = O
		aj = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ah = L
	ai = O
	aj = P
	goto f
d:
	if I == 0 {
		ah = H
		ai = J
		aj = K
		goto f
	}
	L = H
	N = I
	O = J
	P = K
	goto g
u:
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g1 {
		H = aU
		I = aV
		J = aW
		K = aX
		goto d
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g2
	if g2 != 0 {
		H = aU
		I = aV
		J = aW
		K = aX
		goto d
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	H = aU
	I = aV
	J = aW
	K = aX
	goto d
e:
	if D != 0 {
		goto bk
	}
	ah = E
	ai = G
	aj = F
	goto f
v:
	gX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gX {
		goto O
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gY
	if gY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	gZ = 0
	g0 = 2327
	kG = Fn6738(m)
	a = m.M
	if kG != 0 {
		D = T
		E = g0
		F = gZ
		G = bj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	kH = m.G1
	kI = m.G34
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, kH+55889, b+32)
	a = m.M
	D = T
	E = g0
	F = gZ
	G = bj
	goto e
P:
	if fW == 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	j4 = m.G9
	j5 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[52])))
	if fX == j4 {
		goto bl
	}
	j6 = m.G10
	if fX != j6 {
		goto bm
	}
bl:
	j7 = Fn6799(m, b2, fY)
	a = m.M
	o = j7
bn:
	fZ = 2328
	if o == 0 {
		c = fZ
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f0 + 1
bo:
	f1 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	q = m.Env.PyObject_VectorcallMethod(m, ka, b+48, int32(-2147483646), int32(0))
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f2 {
		goto w
	}
	b3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		f4 = b3
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		goto w
	}
	f4 = f3
bp:
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if q == 0 {
		c = fZ
		goto a
	}
	kb = m.G26
	if q == kb {
		goto R
	}
	kc = m.G14
	if q == kc {
		goto R
	}
	kd = m.G5
	if q != kd {
		goto bq
	}
R:
	ke = m.G26
	f8 = base.B2i32(q == ke)
br:
	f9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if f8 != 0 {
		goto Q
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[55])))
	B = Fn6228(m, kg)
	a = m.M
	if B != 0 {
		goto bs
	}
	c = 2329
	goto a
x:
	fV = 0
	L = b0
	N = b1
	O = fV
	P = fV
	goto g
T:
	D = fS
	E = fT
	F = 0
	G = fU
	goto e
U:
	H = fQ
	I = fP
	J = 0
	K = fR
	goto d
y:
	fs = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[31])))
	bV = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[56])))
	jX = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jW, bV, jX)
	a = m.M
	if aR == 0 {
		goto bt
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ft {
		z = aR
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ft + 1
	z = aR
V:
	j1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j2 = m.G32
	if j1 == j2 {
		goto bu
	}
	fA = b + 52
	aq = z
	fB = -2147483648
	ab = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	fC = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j3
	ac = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[58])))
	if ac == 0 {
		fL = aq
		fM = ab
		goto bw
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fD {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fD + 1
bx:
	aS = m.Env.PyObject_Vectorcall(m, aq, fA, fB, ac)
	a = m.M
	if ab == 0 {
		goto z
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fE {
		goto z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fF
	if fF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	fG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	fI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fI {
		goto X
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fJ
	if fJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	if aS != 0 {
		goto by
	}
	fK = 0
	fL = fK
	fM = fK
bw:
	D = fL
	E = 2348
	F = 0
	G = fM
	goto e
Y:
	eW = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[31])))
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[59])))
	jG = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jF, bR, jG)
	a = m.M
	if aO == 0 {
		goto bz
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eX {
		y = aO
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX + 1
	y = aO
Z:
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jL = m.G32
	if jK == jL {
		goto bA
	}
	aP = y
	ap = 0
	e4 = b + 52
	e5 = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	jM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jM
	e6 = 0
	p = Fn6235(m, aP, e4, e5, e6)
	a = m.M
	if ap == e6 {
		goto A
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e7 {
		goto A
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e8
	if e8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	if p != 0 {
		goto bC
	}
	c = 2345
	goto a
B:
	jB = m.G26
	if n == jB {
		goto ab
	}
	jC = m.G14
	if n == jC {
		goto ab
	}
	jD = m.G5
	if n != jD {
		goto bD
	}
ab:
	jE = m.G26
	eT = base.B2i32(n == jE)
bE:
	eU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eU {
		goto ac
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eV
	if eV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	if eT == 0 {
		goto y
	}
	goto Y
ad:
	i2 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[60])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i3 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if ev == 0 {
		goto bF
	}
	i4 = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, bL, eu)
	a = m.M
	i = i4
bG:
	if i != 0 {
		goto bH
	}
	c = 2340
	goto a
ae:
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ei {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ei + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	iX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iX
	bK = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iZ
	Y = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[58])))
	if Y == 0 {
		eo = X
		goto bJ
	}
	ej = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ej {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ej + 1
bK:
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[62])))
	aI = m.Env.PyObject_VectorcallMethod(m, i1, b+48, int32(-2147483645), Y)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto af
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = el
	if el != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	em = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < em {
		goto ag
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = en
	if en != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if aI != 0 {
		goto bL
	}
	eo = 0
bJ:
	fS = eo
	fT = 2337
	fU = 0
	goto T
C:
	iT = m.G26
	if l == iT {
		goto ah
	}
	iU = m.G14
	if l == iU {
		goto ah
	}
	iV = m.G5
	if l != iV {
		goto bM
	}
ah:
	iW = m.G26
	ef = base.B2i32(l == iW)
bN:
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eg {
		goto ai
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eh
	if eh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	if ef == 0 {
		goto ad
	}
	goto ae
D:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	dz = m.G5
	if f == dz {
		goto bO
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h8 = m.G13
	if dA == h8 {
		goto bP
	}
	h9 = m.G11
	if dA != h9 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dB != 3 {
		aD = dB
		goto aj
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dD {
		bF = dC
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dD + 1
	ia = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = ia
bR:
	a5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dE {
		dF = bF
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dE + 1
	ib = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dF = ib
bS:
	a6 = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dG {
		U = a4
		k = a6
		V = a5
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dG + 1
	U = a4
	k = a6
	V = a5
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	iq = m.G26
	if k == iq {
		goto ak
	}
	ir = m.G14
	if k == ir {
		goto ak
	}
	is = m.G5
	if k != is {
		goto bT
	}
ak:
	it = m.G26
	fW = base.B2i32(k == it)
	goto P
j:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dq + 1
bU:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h4
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	aC = m.Env.PyObject_VectorcallMethod(m, h6, b+48, int32(-2147483646), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	dt = 2325
	if aC == 0 {
		c = dt
		goto a
	}
	du = Fn6701(m, l0, aC, b+76)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	if du == 1 {
		goto bV
	}
	if du != 0 {
		c = dt
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	f = h7
	goto D
k:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto j
E:
	dn = 0
	aT = e
	aU = bD
	aV = bE
	aW = dn
	aX = dn
	goto u
an:
	bD = dm
	bE = 0
	goto E
F:
	cZ = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[31])))
	by = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[56])))
	hX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hW, by, hX)
	a = m.M
	if aA == 0 {
		goto bW
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		u = aA
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c0 + 1
	u = aA
ao:
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h2 = m.G32
	if h1 == h2 {
		goto bX
	}
	c7 = -2147483648
	c8 = b + 52
	am = u
	R = 0
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	c9 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3
	S = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[58])))
	if S == 0 {
		di = am
		dj = R
		goto bZ
	}
	da = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < da {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = da + 1
b0:
	aB = m.Env.PyObject_Vectorcall(m, am, c8, c7, S)
	a = m.M
	if R == 0 {
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	if aB != 0 {
		goto b1
	}
	dh = 0
	di = dh
	dj = dh
bZ:
	ah = 2323
	ai = di
	aj = dj
	goto f
H:
	a1 = 2322
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[56])))
	A = Fn6228(m, hS)
	a = m.M
	if A == 0 {
		c = a1
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hU = m.G32
	if hT == hU {
		goto b2
	}
	cM = -2147483648
	cN = b + 52
	a2 = 0
	al = A
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	cO = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hV
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[58])))
	if Q == 0 {
		cV = a2
		cW = al
		goto b4
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cP {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cP + 1
b5:
	az = m.Env.PyObject_Vectorcall(m, al, cN, cM, Q)
	a = m.M
	Fn6160(m, a2)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		goto ar
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto as
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
as:
	if az != 0 {
		goto b6
	}
	cU = 0
	cV = cU
	cW = cU
b4:
	H = 2322
	I = cV
	J = 0
	K = cW
	goto d
at:
	if 1073741823 < bu {
		goto au
	}
	cH = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cH
	if cH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	hP = m.G5
	if ay == hP {
		goto F
	}
	goto H
av:
	if cq == 0 {
		goto k
	}
	hz = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[65])))
	hA = m.G5
	if av != hA {
		goto b7
	}
	hB = m.G5
	if e != hB {
		goto l
	}
	aw = 0
m:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto aw
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if aw == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx + 1
b8:
	hL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hL
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	ax = m.Env.PyObject_VectorcallMethod(m, hN, b+48, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto ax
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	cA = 2321
	if ax == 0 {
		c = cA
		goto a
	}
	cB = Fn6701(m, l0, ax, b+76)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cC {
		goto ay
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cD
	if cD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	if cB == 1 {
		goto b9
	}
	if cB != 0 {
		c = cA
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(cE)))
	ay = cE
	bu = hO
	goto at
n:
	cm = 2320
	s = m.Env.PyObject_RichCompare(m, e, au, int32(3))
	a = m.M
	if s == 0 {
		dm = cm
		goto an
	}
	hu = m.G26
	if s == hu {
		goto az
	}
	hv = m.G14
	if s == hv {
		goto az
	}
	hw = m.G5
	if s != hw {
		goto ca
	}
az:
	hx = m.G26
	br = base.B2i32(s == hx)
cb:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto aA
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	cp = 0
	if br < cp {
		bD = cm
		bE = cp
		goto E
	}
	cq = br
	goto av
bi:
	if l2 != 0 {
		goto cc
	}
	c = 2346
	goto a
bh:
	if l2 != 0 {
		goto cd
	}
	c = 2343
	goto a
bg:
	if l2 != 0 {
		goto ce
	}
	c = 2337
	goto a
bf:
	if l2 != 0 {
		goto cf
	}
	c = 2335
	goto a
be:
	if l2 != 0 {
		goto cg
	}
	c = 2325
	goto a
bd:
	if l2 != 0 {
		goto ch
	}
	c = 2321
	goto a
bc:
	hd = m.G5
	if l2 == hd {
		goto ci
	}
	cc = 2319
	if l2 == 0 {
		c = cc
		goto a
	}
	he = m.G1
	hf = m.G16
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+68460)
	a = m.M
	c = cc
	goto a
ci:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hh = m.G9
	hi = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[51])))
	if cd == hh {
		goto cj
	}
	hj = m.G10
	if cd != hj {
		goto ck
	}
cj:
	hk = Fn6799(m, bp, ce)
	a = m.M
	e = hk
cl:
	if e != 0 {
		goto cm
	}
	c = 2320
	goto a
ck:
	hl = m.Env.PyObject_GetItem(m, bp, ce)
	a = m.M
	e = hl
	goto cl
cm:
	hm = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[66])))
	hn = m.G5
	if au != hn {
		goto cn
	}
	ho = m.G5
	if e != ho {
		goto n
	}
	goto k
cn:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hp = m.G25
	if bq == hp {
		goto n
	}
	hq = m.G27
	if bq != hq {
		goto co
	}
	if e == au {
		goto k
	}
	goto n
co:
	hr = m.G33
	if bq != hr {
		goto n
	}
	if e == au {
		goto k
	}
	hs = m.Env.PyUnicode_Equal(m, e, au)
	a = m.M
	cq = base.B2i32(hs == 0)
	goto av
ch:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf < 1073741824 {
		goto cp
	}
	ht = m.G5
	if l2 != ht {
		goto H
	}
	goto F
cp:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cg
	ay = l2
	bu = cg
	goto at
cg:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ch {
		f = l2
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch + 1
	f = l2
	goto D
cf:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ci {
		l = l2
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci + 1
	l = l2
	goto C
ce:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cj {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	goto b
cd:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ck {
		n = l2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ck + 1
	n = l2
	goto B
cc:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cl {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cl + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	goto b
ca:
	hy = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	br = hy
	goto cb
cs:
	hK = m.Env.PyUnicode_Equal(m, e, av)
	a = m.M
	aw = base.B2i32(hK == 0)
	goto m
l:
	cr = 2320
	t = m.Env.PyObject_RichCompare(m, e, av, int32(3))
	a = m.M
	if t == 0 {
		dm = cr
		goto an
	}
	hF = m.G26
	if t == hF {
		goto aB
	}
	hG = m.G14
	if t == hG {
		goto aB
	}
	hH = m.G5
	if t != hH {
		goto ct
	}
aB:
	hI = m.G26
	bt = base.B2i32(t == hI)
cu:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto aC
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aC:
	cu = 0
	if bt < cu {
		bD = cr
		bE = cu
		goto E
	}
	aw = bt
	goto m
b7:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hC = m.G25
	if bs == hC {
		goto l
	}
	hD = m.G27
	if bs != hD {
		goto cv
	}
	if e != av {
		goto l
	}
	aw = 0
	goto m
cv:
	hE = m.G33
	if bs != hE {
		goto l
	}
	if e != av {
		goto cs
	}
	aw = 0
	goto m
ct:
	hJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bt = hJ
	goto cu
b9:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
au:
	hQ = m.G5
	if ay == hQ {
		goto F
	}
	goto H
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cI + 1
cw:
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cJ + 1
cx:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto aD
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	cM = 1
	cN = b + 48
	a2 = bw
	al = bv
	goto b3
b6:
	bx = 0
	Fn6291(m, az, bx, bx, bx)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cX {
		c = a1
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cY
	if cY != 0 {
		c = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	c = a1
	goto a
bW:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto aE
	}
	hY = m.G20
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, c1, hZ)
	a = m.M
	if h0 != 0 {
		goto cy
	}
	c = 2323
	goto a
aE:
	c2 = Fn6258(m, by)
	a = m.M
	if c2 != 0 {
		u = c2
		goto ao
	}
	c = 2323
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bX:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c3 + 1
cz:
	c4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c4 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c4 + 1
cA:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto aF
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	c7 = 1
	c8 = b + 48
	am = bz
	R = bA
	goto bY
b1:
	bB = 0
	Fn6291(m, aB, bB, bB, bB)
	a = m.M
	bC = 2323
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dk {
		c = bC
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dl
	if dl != 0 {
		c = bC
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	c = bC
	goto a
bV:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
bO:
	iu = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[60])))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iv = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if dT == 0 {
		goto cB
	}
	iw = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, bG, dS)
	a = m.M
	h = iw
cC:
	if h != 0 {
		goto cD
	}
	c = 2334
	goto a
bQ:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto cE
	}
	c = 2327
	goto a
cF:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dL + 1
cG:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dM {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dM + 1
cH:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dN {
		U = a7
		k = a9
		V = a8
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dN + 1
	U = a7
	k = a9
	V = a8
	goto h
aj:
	if aD < 4 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ic = m.G1
	id = m.G34
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_Format(m, ie, ic+106887, b)
	a = m.M
	c = 2327
	goto a
bP:
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dH == 3 {
		goto cF
	}
	aD = dH
	goto aj
cI:
	dI = 2327
	if aD < 0 {
		c = dI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	dJ = m.G1
	if aD == 1 {
		goto cJ
	}
	dK = 29060
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ + dK
	ih = m.G34
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, dJ+55889, b+16)
	a = m.M
	c = dI
	goto a
cJ:
	dK = 107423
	goto cK
cE:
	ik = m.G1
	dO = 0
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(il)+112))
	T = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if T == 0 {
		b9 = ik + 29060
		ca = 0
		bj = dO
		goto v
	}
	im = m.G1
	ao = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ao == 0 {
		b9 = im + 107423
		ca = 1
		bj = dO
		goto v
	}
	in = m.G1
	aE = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aE == 0 {
		b9 = in + 29060
		ca = 2
		bj = ao
		goto v
	}
	io = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ip = Fn6741(m, io, 3)
	a = m.M
	if !(0 <= ip) {
		aT = T
		aU = 2327
		aV = aE
		aW = ao
		aX = g
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		U = T
		k = aE
		V = ao
		goto h
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		U = T
		k = aE
		V = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	U = T
	k = aE
	V = ao
	goto h
bT:
	dR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= dR {
		fW = dR
		goto P
	}
	c = 2328
	goto a
cB:
	ix = m.Env.PyObject_GetAttr(m, bG, dS)
	a = m.M
	h = ix
	goto cC
cD:
	iy = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[61])))
	iz = m.G5
	if aF != iz {
		goto cL
	}
	iA = m.G5
	if h != iA {
		goto o
	}
	aG = 1
p:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aG
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aG:
	if aG != 0 {
		goto ae
	}
	iK = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[60])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if d1 == 0 {
		goto cM
	}
	iM = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, bJ, d0)
	a = m.M
	W = iM
cN:
	if W != 0 {
		goto cO
	}
	c = 2335
	goto a
cP:
	iJ = m.Env.PyUnicode_Equal(m, h, aF)
	a = m.M
	aG = base.B2i32(iJ != 0)
	goto p
o:
	dU = 2334
	v = m.Env.PyObject_RichCompare(m, h, aF, int32(2))
	a = m.M
	if v == 0 {
		b0 = dU
		b1 = h
		goto x
	}
	iE = m.G26
	if v == iE {
		goto aH
	}
	iF = m.G14
	if v == iF {
		goto aH
	}
	iG = m.G5
	if v != iG {
		goto cQ
	}
aH:
	iH = m.G26
	bI = base.B2i32(v == iH)
cR:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto aI
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	dX = 0
	if dX <= bI {
		aG = bI
		goto p
	}
	L = dU
	N = h
	O = dX
	P = 0
	goto g
cL:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iB = m.G25
	if bH == iB {
		goto o
	}
	iC = m.G27
	if bH != iC {
		goto cS
	}
	if h != aF {
		goto o
	}
	aG = 1
	goto p
cS:
	iD = m.G33
	if bH != iD {
		goto o
	}
	if h != aF {
		goto cP
	}
	aG = 1
	goto p
cQ:
	iI = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bI = iI
	goto cR
cM:
	iN = m.Env.PyObject_GetAttr(m, bJ, d0)
	a = m.M
	W = iN
	goto cN
cO:
	d2 = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[67])))
	d3 = Fn6751(m, W, iP)
	a = m.M
	if !(d2 <= d3) {
		L = 2335
		N = W
		O = d2
		P = 0
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d4 {
		goto aJ
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d5
	if d5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	if d3 == 0 {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < d6 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = d6 + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	d7 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[68])))
	d8 = 0
	aH = m.Env.PyObject_VectorcallMethod(m, iR, b+48, int32(-2147483646), d8)
	a = m.M
	Fn6160(m, bb)
	a = m.M
	d9 = 2335
	if aH == d8 {
		c = d9
		goto a
	}
	ea = Fn6701(m, l0, aH, b+76)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eb {
		goto aK
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec
	if ec != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	if ea == 1 {
		goto cU
	}
	if ea != 0 {
		c = d9
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	l = iS
	goto C
cU:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = base.B2i32(f != dz)
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
bM:
	ed = 0
	ee = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ed <= ee {
		ef = ee
		goto bN
	}
	fP = l
	fQ = 2335
	fR = ed
	goto U
bL:
	ep = Fn6701(m, l0, aI, b+76)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eq {
		goto aL
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = er
	if er != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	if ep == 1 {
		goto cV
	}
	if ep == 0 {
		goto b
	}
	c = 2337
	goto a
cV:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < es {
		goto K
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = et
	if et != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
bF:
	i5 = m.Env.PyObject_GetAttr(m, bL, eu)
	a = m.M
	i = i5
	goto bG
bH:
	i6 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[69])))
	i7 = m.G5
	if aJ != i7 {
		goto cW
	}
	i8 = m.G5
	if i != i8 {
		goto q
	}
	aK = 1
r:
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		goto aM
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aM:
	if aK != 0 {
		goto Y
	}
	ji = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[60])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jj = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if eD == 0 {
		goto cX
	}
	jk = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, bO, eC)
	a = m.M
	j = jk
cY:
	if j != 0 {
		goto cZ
	}
	c = 2342
	goto a
c0:
	jh = m.Env.PyUnicode_Equal(m, i, aJ)
	a = m.M
	aK = base.B2i32(jh != 0)
	goto r
q:
	ew = 2340
	w = m.Env.PyObject_RichCompare(m, i, aJ, int32(2))
	a = m.M
	if w == 0 {
		b0 = ew
		b1 = i
		goto x
	}
	jc = m.G26
	if w == jc {
		goto aN
	}
	jd = m.G14
	if w == jd {
		goto aN
	}
	je = m.G5
	if w != je {
		goto c1
	}
aN:
	jf = m.G26
	bN = base.B2i32(w == jf)
c2:
	ex = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ex {
		goto aO
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ey
	if ey != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	ez = 0
	if ez <= bN {
		aK = bN
		goto r
	}
	L = ew
	N = i
	O = ez
	P = 0
	goto g
cW:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i9 = m.G25
	if bM == i9 {
		goto q
	}
	ja = m.G27
	if bM != ja {
		goto c3
	}
	if i != aJ {
		goto q
	}
	aK = 1
	goto r
c3:
	jb = m.G33
	if bM != jb {
		goto q
	}
	if i != aJ {
		goto c0
	}
	aK = 1
	goto r
c1:
	jg = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bN = jg
	goto c2
cX:
	jl = m.Env.PyObject_GetAttr(m, bO, eC)
	a = m.M
	j = jl
	goto cY
cZ:
	jm = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[67])))
	jn = m.G5
	if aL != jn {
		goto c4
	}
	jo = m.G5
	if j != jo {
		goto s
	}
	aM = 1
t:
	eI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eI {
		goto aP
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eJ
	if eJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	if aM == 0 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eK {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eK + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	eL = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[68])))
	eM = 0
	aN = m.Env.PyObject_VectorcallMethod(m, jz, b+48, int32(-2147483646), eM)
	a = m.M
	Fn6160(m, bd)
	a = m.M
	eN = 2343
	if aN == eM {
		c = eN
		goto a
	}
	eO = Fn6701(m, l0, aN, b+76)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	if eO == 1 {
		goto c6
	}
	if eO != 0 {
		c = eN
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	n = jA
	goto B
c7:
	jx = m.Env.PyUnicode_Equal(m, j, aL)
	a = m.M
	aM = base.B2i32(jx != 0)
	goto t
s:
	eE = 2342
	x = m.Env.PyObject_RichCompare(m, j, aL, int32(2))
	a = m.M
	if x == 0 {
		b0 = eE
		b1 = j
		goto x
	}
	js = m.G26
	if x == js {
		goto aR
	}
	jt = m.G14
	if x == jt {
		goto aR
	}
	ju = m.G5
	if x != ju {
		goto c8
	}
aR:
	jv = m.G26
	bQ = base.B2i32(x == jv)
c9:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto aS
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	eH = 0
	if eH <= bQ {
		aM = bQ
		goto t
	}
	L = eE
	N = j
	O = eH
	P = 0
	goto g
c4:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jp = m.G25
	if bP == jp {
		goto s
	}
	jq = m.G27
	if bP != jq {
		goto da
	}
	if j != aL {
		goto s
	}
	aM = 1
	goto t
da:
	jr = m.G33
	if bP != jr {
		goto s
	}
	if j != aL {
		goto c7
	}
	aM = 1
	goto t
c8:
	jw = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bQ = jw
	goto c9
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
bD:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eR <= eS {
		eT = eS
		goto bE
	}
	fP = n
	fQ = 2343
	fR = eR
	goto U
bz:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto aT
	}
	jH = m.G20
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, eY, jI)
	a = m.M
	if jJ != 0 {
		goto db
	}
	c = 2345
	goto a
aT:
	eZ = Fn6258(m, bR)
	a = m.M
	if eZ != 0 {
		y = eZ
		goto Z
	}
	c = 2345
	goto a
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
bA:
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = e0 + 1
dc:
	e1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < e1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = e1 + 1
dd:
	e2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e2 {
		goto aU
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e3
	if e3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	aP = bS
	ap = bT
	e4 = b + 48
	e5 = 2
	goto bB
bC:
	jN = m.G26
	if p == jN {
		goto aV
	}
	jO = m.G14
	if p == jO {
		goto aV
	}
	jP = m.G5
	if p != jP {
		goto de
	}
aV:
	jQ = m.G26
	fd = base.B2i32(p == jQ)
df:
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fe {
		goto aW
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ff
	if ff != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aW:
	if fd == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fg + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	jR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jR
	bU = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jT
	aa = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[58])))
	if aa == 0 {
		fm = Z
		goto dh
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh + 1
di:
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[62])))
	aQ = m.Env.PyObject_VectorcallMethod(m, jV, b+48, int32(-2147483645), aa)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fi {
		goto aX
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fj
	if fj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aX:
	fk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fk {
		goto aY
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl
	if fl != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aY:
	if aQ != 0 {
		goto dj
	}
	fm = 0
dh:
	fS = fm
	fT = 2346
	fU = 0
	goto T
de:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fb <= fc {
		fd = fc
		goto df
	}
	H = 2345
	I = p
	J = 0
	K = fb
	goto d
dj:
	fn = Fn6701(m, l0, aQ, b+76)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fo {
		goto aZ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fp
	if fp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aZ:
	if fn == 1 {
		goto dk
	}
	if fn == 0 {
		goto b
	}
	c = 2346
	goto a
dk:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fq {
		goto L
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fr
	if fr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto c
bt:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto a0
	}
	jY = m.G20
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, fu, jZ)
	a = m.M
	if j0 != 0 {
		goto dl
	}
	c = 2348
	goto a
a0:
	fv = Fn6258(m, bV)
	a = m.M
	if fv != 0 {
		z = fv
		goto V
	}
	c = 2348
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
bu:
	bW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fw {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fw + 1
dm:
	fx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fx {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fx + 1
dn:
	fy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	fA = b + 48
	aq = bW
	fB = 1
	ab = bX
	goto bv
by:
	bY = 0
	Fn6291(m, aS, bY, bY, bY)
	a = m.M
	bZ = 2348
	fN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fN {
		c = bZ
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fO
	if fO != 0 {
		c = bZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = bZ
	goto a
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gV {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gV + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	kB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[71])))
	gW = m.Env.PyObject_VectorcallMethod(m, kF, b+48, int32(-2147483644), int32(0))
	a = m.M
	Fn6160(m, bi)
	a = m.M
	if gW != 0 {
		goto dp
	}
	c = 2332
	goto a
bm:
	j8 = m.Env.PyObject_GetItem(m, b2, fY)
	a = m.M
	o = j8
	goto bn
bq:
	f6 = 0
	f7 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if f6 <= f7 {
		f8 = f7
		goto br
	}
	H = 2328
	I = q
	J = 0
	K = f6
	goto d
bs:
	kh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ki = m.G32
	if kh == ki {
		goto dq
	}
	bf = 0
	gf = b + 52
	gg = -2147483648
	ar = B
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	kj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	kk = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[72])))
	if ad == 0 {
		gn = bf
		gp = ar
		goto ds
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gh {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gh + 1
dt:
	r = m.Env.PyObject_Vectorcall(m, ar, gf, gg, ad)
	a = m.M
	Fn6160(m, bf)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a2:
	gk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gk {
		goto a3
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gl
	if gl != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	if r != 0 {
		goto du
	}
	gm = 0
	gn = gm
	gp = gm
ds:
	D = gn
	E = 2329
	F = 0
	G = gp
	goto e
dq:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gb {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gb + 1
dv:
	gc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gc {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gc + 1
dw:
	gd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gd {
		goto a4
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ge
	if ge != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	bf = b5
	gf = b + 48
	gg = 1
	ar = b4
	goto dr
du:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		bg = r
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gq + 1
	kl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bg = kl
dx:
	km = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[52])))
	kn = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if gs == 0 {
		goto dy
	}
	ko = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, bg, gr)
	a = m.M
	ae = ko
dz:
	if ae != 0 {
		goto dA
	}
	bn = 2330
	bo = r
	goto M
dy:
	kp = m.Env.PyObject_GetAttr(m, bg, gr)
	a = m.M
	ae = kp
	goto dz
dA:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[53])))
	as = m.Env.PyNumber_Add(m, ae, kr)
	a = m.M
	if as == 0 {
		bk = 2330
		bl = r
		bm = ae
		goto N
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gt {
		goto a5
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gu
	if gu != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	ks = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[73])))
	if af != 0 {
		goto dB
	}
	gC = as
	gD = r
dC:
	D = gC
	E = 2330
	F = 0
	G = gD
	goto e
dD:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = gw
	gE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gE {
		goto a6
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gF
	if gF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a6:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[74])))
	C = Fn6228(m, kw)
	a = m.M
	if C != 0 {
		goto dE
	}
	c = 2331
	goto a
dB:
	gv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gv {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gv + 1
dF:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[75])))
	gw = m.Env.PyObject_VectorcallMethod(m, ku, b+48, int32(-2147483647), af)
	a = m.M
	Fn6160(m, r)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gx {
		goto a7
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gy
	if gy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a7:
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto a8
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a8:
	if gw != 0 {
		goto dD
	}
	gB = 0
	gC = gB
	gD = gB
	goto dC
dE:
	kx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ky = m.G32
	if kx == ky {
		goto dG
	}
	at = C
	gK = b + 52
	gL = -2147483648
	bh = 0
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	kz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kz
	kA = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[76])))
	if ag == 0 {
		gT = at
		gU = bh
		goto dI
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gM {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gM + 1
dJ:
	gN = m.Env.PyObject_Vectorcall(m, at, gK, gL, ag)
	a = m.M
	Fn6160(m, bh)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gO {
		goto a9
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gP
	if gP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	gQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gQ {
		goto ba
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gR
	if gR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ba:
	if gN != 0 {
		goto dK
	}
	gS = 0
	gT = gS
	gU = gS
dI:
	D = gT
	E = 2331
	F = gU
	G = 0
	goto e
dG:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gG + 1
dL:
	gH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gH {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gH + 1
dM:
	gI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gI {
		goto bb
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gJ
	if gJ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bb:
	at = b7
	gK = b + 48
	gL = 1
	bh = b8
	goto dH
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gN
	Fn6160(m, 0)
	a = m.M
	goto b
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gW
	Fn6160(m, 0)
	a = m.M
	goto b
bk:
	aT = D
	aU = E
	aV = 0
	aW = G
	aX = F
	goto u
}
func Fn8441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var du, iM, b, iN, cD, cE, dv, iO, iP, am, bG, iQ, iR, iS, bH, dw int32
	var d, bI, iT, dx, iU, dy, iV, bJ, iW, iX, iY, dz, dA, iZ, K, cF int32
	var dB, i0, i1, dC, i2, i3, i4, n, dD, dE, dF, i5, dG, i6, i7, i8 int32
	var cG, i9, ja, dH, dI, jb, cH, an, dJ, jc, dK, dL, dM, jd, je, cI int32
	var cJ, dN, dO, jf, aD, ag, dP, k, dQ, dR, cK, f, q, D, r, s int32
	var x, dS, e, t, u, cL, jg, jh, y, dT, dU, dV, c, dW, dX, j int32
	var dY, dZ, d0, d1, ji, jj, d2, jk, jl, jm, z, d3, jn, jo, d4, d5 int32
	var d6, bK, jp, d7, jq, bL, cM, bM, bN, d8, bO, bP, bl, v, L, o int32
	var p, g, ao, jr, js, d9, jt, cN, ea, cO, eb, ec, cP, bQ, cQ, ed int32
	var ju, jv, jw, ee, ef, eg, eh, jx, jy, E, ei, ej, bR, jz, jA, jB int32
	var jC, ek, el, em, en, eo, ep, bS, eq, er, jD, jE, es, jF, jG, jH int32
	var ap, et, jI, jJ, aE, eu, ev, ew, ex, cR, ey, jK, jL, jM, ez, eA int32
	var jN, eB, jO, jP, aq, eC, eD, cS, eE, jQ, cT, jR, bm, eF, eG, jS int32
	var jT, jU, eH, N, jV, eI, jW, eJ, jX, jY, F, eK, eL, eM, A, eN int32
	var eO, jZ, j0, aF, eP, eQ, eR, eS, j1, j2, j3, eT, eU, eV, j4, j5 int32
	var j6, cU, j7, j8, j9, ka, kb, kc, eW, eX, kd, ke, bT, bU, eY, eZ int32
	var e0, e1, e2, bn, e3, aG, aH, e4, e5, e6, e7, e8, e9, bV, kf, fa int32
	var kg, fb, kh, ki, ar, fc, kj, fd, fe, ff, fg, kk, cV, fh, fi, fj int32
	var cW, cX, cY, cZ, c0, fk, fl, fm, w, fn, fo, fp, fq, kl, km, fr int32
	var kn, ko, kp, h, fs, kq, kr, ft, ks, kt, ku, aI, fu, kv, aJ, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, kw, kx, l, fE, fF, c1, ky, kz int32
	var kA, kB, fG, fH, fI, as, fJ, fK, fL, kC, c2, kD, bo, fM, fN, kE int32
	var kF, kG, fO, bW, O, kH, fP, kI, fQ, kJ, kK, G, fR, fS, kL, kM int32
	var bX, c3, fT, fU, fV, fW, aK, bp, fX, fY, fZ, H, f0, f1, f2, f3 int32
	var c4, kN, kO, kP, kQ, f4, f5, f6, f7, f8, f9, ga, gb, gc, bq, B int32
	var kR, br, kS, kT, kU, c5, kV, kW, kX, kY, kZ, k0, k1, k2, gd, bs int32
	var c6, ah, ge, gf, bY, bt, gg, c7, P, i, gh, gi, gj, k3, k4, k5 int32
	var k6, gk, gl, gm, gn, k7, c8, k8, bu, gp, gq, k9, la, lb, gr, Q int32
	var lc, gs, ld, gt, le, lf, at, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var bv, lg, lh, li, bZ, c9, b0, bw, lj, gD, gE, gF, gG, b1, lk, gH int32
	var gI, ll, da, gJ, db, lm, b2, I, gK, b3, aL, gL, b4, gM, gN, ln int32
	var b5, gO, b6, b7, b8, lo, gP, lp, gQ, lq, gR, lr, dc, dd, de, df int32
	var gS, ls, gT, gU, lt, dg, bx, lu, lv, b9, gV, gW, gX, gY, aM, gZ int32
	var g0, lw, lx, g1, ly, lz, lA, au, g2, lB, lC, aN, g3, g4, g5, g6 int32
	var by, g7, lD, dh, lE, bz, g8, g9, lF, lG, lH, di, dj, av, lI, ha int32
	var lJ, hb, lK, lL, R, hc, hd, aw, lM, he, lN, hf, lO, lP, hg, lQ int32
	var lR, lS, lT, hh, dk, hi, hj, hk, hl, bA, hm, lU, dl, hn, ho, lV int32
	var hp, hq, hr, lW, hs, lX, ht, lY, lZ, ai, dm, ca, l4, hu, l5, l6 int32
	var l7, l8, l9, aj, hv, hw, dn, J, cb, ma, mb, mc, C, hx, hy, hz int32
	var md, hA, me, hB, mf, mg, ax, mh, mi, ak, hC, mj, mk, bB, hD, hE int32
	var hF, hG, hH, hI, hJ, do, hK, hL, hM, hN, hO, hP, hQ, hR, hS, aO int32
	var aP, aQ, aR, aS, hT, bC, hU, hV, aT, aU, aV, aW, aX, hW, cc, cd int32
	var ce, cf, dp, dq, dr, ds, dt, hX, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, ib, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, ic, id, bD, al, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var ie, ay, cq, cr, az, cs, ct, cu, cv, aA, cw, cx, cy, aB, cz, ig int32
	var ih, cA, ii, ij, ik, il, im, in, io, ip, cB, iq, ir, is, bc, bd int32
	var be, aC, bf, bg, bh, bi, bj, bk, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, cC, iJ, iK, iL, bE, bF int32
	var ml int64
	_, _, _, _, _ = iS, iY, i8, ll, l7
	du = 0
	iM = m.G0
	b = iM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	iN = m.G1
	ml = *(*int64)(unsafe.Add(a, uint32(iN)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ml
	if l3 == du {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cD < 0 {
		goto c
	}
	if cD == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 22164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 107423
	iW = m.G16
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bJ+106803, b+32)
	a = m.M
c:
	iL = m.G1
	Fn8163(m, iL+22139, 418, iL+1010)
	a = m.M
	bE = 0
	bF = b
j:
	m.G0 = bF + 128
	return bE
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	cF = 0
	if K == cF {
		bD = cF
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i0 = m.G9
	i1 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[78])))
	if dB == i0 {
		goto bn
	}
	i2 = m.G10
	if dB != i2 {
		goto bo
	}
bn:
	i3 = Fn8384(m, K, dC)
	a = m.M
	n = i3
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n == 0 {
		bD = cF
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto ac
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dE
	if dE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	i5 = m.G5
	if n != i5 {
		goto bq
	}
	dG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dG + 21168
	i6 = m.G4
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, dG+107063, b)
	a = m.M
	bD = dF
k:
	al = 0
	cg = al
	ch = al
	ci = al
	cj = al
	ck = bD
	cl = 419
	cm = al
	cn = al
	co = al
	cp = al
p:
	ie = 0
	ay = ie
	cq = cg
	cr = ch
	az = b
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	aA = cm
	cw = cn
	cx = co
	cy = cp
	aB = ie
q:
	cz = *(*int32)(unsafe.Add(a, uint32(az)+96))
	if cz == 0 {
		goto r
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ig {
		goto r
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ih
	if ih != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(az)+92))
	if cA == 0 {
		goto s
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ii {
		goto s
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ij
	if ij != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ik {
		goto t
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = il
	if il != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if ay == 0 {
		goto u
	}
	im = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < im {
		goto u
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = in
	if in != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	if aB == 0 {
		goto v
	}
	io = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < io {
		goto v
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ip
	if ip != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	cB = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if cB == 0 {
		goto w
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iq {
		goto w
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ir
	if ir != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
w:
	is = m.G1
	Fn8163(m, is+22139, cv, is+1010)
	a = m.M
	bc = 0
	bd = cq
	be = cr
	aC = az
	bf = cs
	bg = ct
	bh = cu
	bi = cw
	bj = cx
	bk = cy
ad:
	if bh == 0 {
		goto x
	}
	it = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < it {
		goto x
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iu
	if iu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	if be == 0 {
		goto y
	}
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iv {
		goto y
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iw
	if iw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
y:
	if bk == 0 {
		goto z
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ix {
		goto z
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iy
	if iy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	if bd == 0 {
		goto A
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iz {
		goto A
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iA
	if iA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	if bg == 0 {
		goto B
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iB {
		goto B
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iC
	if iC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
B:
	if bf == 0 {
		goto C
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iD {
		goto C
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iE
	if iE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
C:
	if bj == 0 {
		goto D
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iF {
		goto D
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iG
	if iG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
D:
	if bi == 0 {
		goto E
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iH {
		goto E
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iI
	if iI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if cC == 0 {
		bE = bc
		bF = aC
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iJ {
		bE = bc
		bF = aC
		goto j
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iK
	if iK != 0 {
		bE = bc
		bF = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bE = bc
	bF = aC
	goto j
br:
	iZ = m.Env.PyObject_GetAttr(m, d, dx)
	a = m.M
	K = iZ
	goto ab
bs:
	if am == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		goto c
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	if dA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto c
F:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	iT = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[79])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if dy == bI {
		goto br
	}
	iV = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, d, dx)
	a = m.M
	K = iV
	goto ab
Z:
	if l2 != 1 {
		goto bm
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	d = bH
	goto F
aa:
	iO = m.G1
	iP = Fn8352(m, l3, l1+l2<<2, b+112, b+84, l2, cD, iO+22164)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if iP < 0 {
		goto bs
	}
	if l2 != 0 {
		d = am
		goto F
	}
	if am != 0 {
		d = am
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG + 22164
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG + 107423
	iQ = m.G16
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, bG+106803, b+64)
	a = m.M
	goto c
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dv = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dv + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	goto aa
bo:
	i4 = m.Env.PyObject_GetItem(m, K, dC)
	a = m.M
	n = i4
	goto bp
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i9 = m.G9
	ja = m.G1
	if cG == i9 {
		goto bv
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[80])))
	dI = m.G10
	jb = base.B2i32(cG == dI)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jb
	if cG == dI {
		goto ae
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	if dH == cH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	an = m.Env.PyObject_VectorcallMethod(m, dH, b+112, int32(-2147483647), int32(0))
	a = m.M
	if an != 0 {
		goto bx
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ
	bD = dJ
	goto k
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dQ {
		goto ag
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dR
	if dR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	cK = b + 116
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	q = f
	D = f
	r = f
	s = f
	x = f
	dS = dP
	e = f
	t = f
	u = f
by:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	jg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jh = Fn8414(m, k, jg, b+108, b+96, b+92, dS)
	a = m.M
	switch jh + 1 {
	case 0:
		aY = cL
		aZ = q
		a0 = D
		a1 = b
		a2 = r
		a3 = s
		a4 = x
		a5 = 419
		a6 = k
		a7 = f
		a8 = e
		a9 = t
		ba = u
		bb = cL
		goto G
	case 1:
		goto bz
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto H
	}
	dT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dT {
		goto H
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dU
	if dU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dV
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == dV {
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	j = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto bA
	}
	dY = 0
	hY = dY
	hZ = q
	h0 = b
	h1 = r
	h2 = s
	h3 = 420
	h4 = k
	h5 = f
	h6 = e
	h7 = t
	h8 = u
	h9 = dY
	ia = y
	ib = c
bB:
	aY = hY
	aZ = hZ
	a0 = ib
	a1 = h0
	a2 = h1
	a3 = h2
	a4 = ia
	a5 = h3
	a6 = h4
	a7 = h5
	a8 = h6
	a9 = h7
	ba = h8
	bb = h9
G:
	ic = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ic {
		ay = aY
		cq = aZ
		cr = a0
		az = a1
		cs = a2
		ct = a3
		cu = a4
		cv = a5
		aA = a7
		cw = a8
		cx = a9
		cy = ba
		aB = bb
		goto q
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = id
	if id != 0 {
		ay = aY
		cq = aZ
		cr = a0
		az = a1
		cs = a2
		ct = a3
		cu = a4
		cv = a5
		aA = a7
		cw = a8
		cx = a9
		cy = ba
		aB = bb
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ay = aY
	cq = aZ
	cr = a0
	az = a1
	cs = a2
	ct = a3
	cu = a4
	cv = a5
	aA = a7
	cw = a8
	cx = a9
	cy = ba
	aB = bb
	goto q
ah:
	dP = 0
	k = an
	goto af
d:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ag != 0 {
		dP = aD
		k = ag
		goto af
	}
	bD = 0
	goto k
bw:
	jf = m.Env.PyObject_GetIter(m, n)
	a = m.M
	aD = cH
	ag = jf
	goto d
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jd = m.G13
	if dM == jd {
		goto ah
	}
	je = m.G11
	if dM == je {
		goto ah
	}
	cI = m.Env.PyObject_GetIter(m, an)
	a = m.M
	cJ = 0
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		aD = cJ
		ag = cI
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dO
	if dO != 0 {
		aD = cJ
		ag = cI
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aD = cJ
	ag = cI
	goto d
ae:
	jc = m.Env.PyDict_Size(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jc
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		aD = 1
		ag = n
		goto d
	}
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK + dL
	aD = dL
	ag = n
	goto d
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1
	goto ae
a:
	hY = S
	hZ = T
	h0 = U
	h1 = V
	h2 = W
	h3 = X
	h4 = Y
	h5 = Z
	h6 = aa
	h7 = ab
	h8 = af
	h9 = ac
	ia = ad
	ib = ae
	goto bB
J:
	hX = 0
	S = hX
	T = dp
	U = b
	V = dq
	W = dr
	X = ds
	Y = k
	Z = f
	aa = e
	ab = dt
	ac = hX
	ad = y
	ae = c
	af = j
	goto a
l:
	dp = cc
	dq = cd
	dr = ce
	ds = 421
	dt = cf
	goto J
K:
	hW = 0
	S = hW
	T = w
	U = b
	V = o
	W = p
	X = 422
	Y = k
	Z = f
	aa = e
	ab = g
	ac = hW
	ad = y
	ae = c
	af = j
	goto a
e:
	S = aT
	T = w
	U = b
	V = aJ
	W = h
	X = aU
	Y = k
	Z = aV
	aa = e
	ab = aW
	ac = aX
	ad = y
	ae = c
	af = j
	goto a
L:
	hV = 0
	aT = hV
	aU = c1
	aV = f
	aW = g
	aX = hV
	goto e
i:
	hU = 0
	aT = hU
	aU = c1
	aV = hU
	aW = g
	aX = bC
	goto e
f:
	hT = 0
	aT = hT
	aU = aR
	aV = hT
	aW = i
	aX = aS
	goto e
g:
	S = aO
	T = w
	U = b
	V = aJ
	W = aM
	X = 427
	Y = k
	Z = aP
	aa = e
	ab = i
	ac = aQ
	ad = y
	ae = c
	af = j
	goto a
ai:
	aO = hR
	aP = 0
	aQ = hS
	goto g
h:
	aO = by
	aP = aN
	aQ = 0
	goto g
bz:
	hp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hp {
		goto aj
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hq
	if hq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hr
	lW = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[78])))
	lX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if ht == hr {
		goto bC
	}
	lY = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, d, hs)
	a = m.M
	ai = lY
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	dm = 432
	ca = 0
	if ai == ca {
		cg = q
		ch = D
		ci = r
		cj = s
		ck = x
		cl = dm
		cm = ca
		cn = e
		co = t
		cp = u
		goto p
	}
	l4 = m.G5
	if ai != l4 {
		goto bE
	}
	hu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hu + 23998
	l5 = m.G4
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, hu+107063, b+16)
	a = m.M
	cg = q
	ch = D
	ci = r
	cj = s
	ck = x
	cl = dm
	cm = ca
	cn = e
	co = t
	cp = u
	goto p
bA:
	if u == 0 {
		goto M
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dZ {
		goto M
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d0
	if d0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ji = m.G9
	jj = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[81])))
	if d1 == ji {
		goto bF
	}
	jk = m.G10
	if d1 != jk {
		goto bG
	}
bF:
	jl = Fn8384(m, c, d2)
	a = m.M
	z = jl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z == 0 {
		cc = q
		cd = r
		ce = s
		cf = t
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jn = m.G11
	if d3 == jn {
		goto bI
	}
	jo = m.G13
	if d3 != jo {
		goto bJ
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d4 <= 1073741823 {
		goto bK
	}
	bO = z
	bP = 0
	bl = 0
N:
	v = q
	L = bO
	o = r
	p = s
	g = t
	ao = bP
bL:
	if bl != 0 {
		goto bM
	}
	jr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	js = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if jr != js {
		goto bN
	}
	if d9 <= ao {
		goto m
	}
	jt = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(jt+ao<<2)))
	ea = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ea < 1073741824 {
		ec = ea
		cP = cN
		goto ak
	}
	bQ = cN
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	w = bQ
	fn = ao + 1
bO:
	if v == 0 {
		goto O
	}
	fo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fo {
		goto O
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fp
	if fp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kl = m.G9
	km = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[82])))
	if fq == kl {
		goto bP
	}
	kn = m.G10
	if fq != kn {
		goto bQ
	}
bP:
	ko = Fn8384(m, w, fr)
	a = m.M
	h = ko
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kq = m.G9
	kr = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[83])))
	if fs == kq {
		goto bS
	}
	ks = m.G10
	if fs != ks {
		goto bT
	}
bS:
	kt = Fn8384(m, w, ft)
	a = m.M
	aI = kt
bU:
	if aI == 0 {
		goto K
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	kv = m.G9
	aJ = Fn8156(m, kv, cK, -2147483647, fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		goto am
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fw
	if fw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
am:
	if aJ == 0 {
		goto K
	}
	if p == 0 {
		goto P
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		goto P
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fz
	if o == fz {
		goto Q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fA {
		goto Q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fC + 1
bV:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fD
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	l = m.Env.PyObject_VectorcallMethod(m, kx, b+112, int32(-2147483647), fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	fE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fE {
		goto an
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fF
	if fF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	c1 = 423
	if l == 0 {
		goto L
	}
	ky = m.G26
	if l == ky {
		goto ao
	}
	kz = m.G14
	if l == kz {
		goto ao
	}
	kA = m.G5
	if l != kA {
		goto bW
	}
ao:
	kB = m.G26
	fI = base.B2i32(l == kB)
bX:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if fI == 0 {
		goto bY
	}
	if 1073741823 < as {
		goto ap
	}
	fJ = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fJ
	if fJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fK
	fL = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[85])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[86])))
	kD = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, kC, c2, kD)
	a = m.M
	if bo == fK {
		goto bZ
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fM {
		O = bo
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fM + 1
	O = bo
aq:
	kH = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[87])))
	kI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if fQ == 0 {
		goto b0
	}
	kJ = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, O, fP)
	a = m.M
	G = kJ
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G != 0 {
		goto b2
	}
	aT = O
	aU = c1
	aV = f
	aW = g
	aX = 0
	goto e
bG:
	jm = m.Env.PyObject_GetItem(m, c, d2)
	a = m.M
	z = jm
	goto bH
ar:
	if 1073741823 < cM {
		bO = bL
		bP = bM
		bl = bN
		goto N
	}
	d8 = cM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		bO = bL
		bP = bM
		bl = bN
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bO = bL
	bP = bM
	bl = bN
	goto N
bJ:
	bK = m.Env.PyObject_GetIter(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	if bK == 0 {
		cc = q
		cd = r
		ce = s
		cf = t
		goto l
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	if d7 == 0 {
		cc = q
		cd = r
		ce = s
		cf = t
		goto l
	}
	jq = *(*int32)(unsafe.Add(a, uint32(z)))
	bL = bK
	cM = jq
	bM = -1
	bN = d7
	goto ar
bK:
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	d6 = 0
	bL = z
	cM = d5
	bM = d6
	bN = d6
	goto ar
m:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eg + 1
b3:
	eh = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	E = m.Env.PyObject_VectorcallMethod(m, jy, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	bR = 428
	if E == 0 {
		dp = v
		dq = o
		dr = p
		ds = bR
		dt = g
		goto J
	}
	jz = m.G26
	if E == jz {
		goto au
	}
	jA = m.G14
	if E == jA {
		goto au
	}
	jB = m.G5
	if E != jB {
		goto b4
	}
au:
	jC = m.G26
	em = base.B2i32(E == jC)
b5:
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ep
	if em == ep {
		goto b6
	}
	bS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	if bS == 0 {
		dp = v
		dq = o
		dr = p
		ds = bR
		dt = g
		goto J
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eq + 1
b7:
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jD = m.G9
	jE = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[88])))
	if er == jD {
		goto b8
	}
	jF = m.G10
	if er != jF {
		goto b9
	}
b8:
	jG = Fn8384(m, c, es)
	a = m.M
	ap = jG
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	if ap != 0 {
		goto cb
	}
	et = 0
	S = et
	T = v
	U = b
	V = o
	W = p
	X = bR
	Y = k
	Z = d
	aa = e
	ab = g
	ac = et
	ad = y
	ae = c
	af = j
	goto a
bM:
	cQ = m.T0[bl].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	if cQ != 0 {
		w = cQ
		fn = ao
		goto bO
	}
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto m
	}
	ju = m.G15
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = Fn8197(m, ed, jv)
	a = m.M
	if jw == 0 {
		cc = v
		cd = o
		ce = p
		cf = g
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(cP))) = ec + 1
	bQ = cP
	goto al
bN:
	if d9 <= ao {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(L+ao<<2+16)))
	eb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eb {
		bQ = cO
		goto al
	}
	ec = eb
	cP = cO
	goto ak
aw:
	S = fl
	T = v
	U = b
	V = o
	W = p
	X = bR
	Y = k
	Z = 0
	aa = e
	ab = g
	ac = fm
	ad = y
	ae = c
	af = j
	goto a
ax:
	fl = 0
	fm = fk
	goto aw
b4:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if el < ek {
		fk = ek
		goto ax
	}
	em = el
	goto b5
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	if e == 0 {
		goto R
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto R
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	eE = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[85])))
	cT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[90])))
	jR = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, jQ, cT, jR)
	a = m.M
	if bm == cS {
		goto cc
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eF {
		N = bm
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eF + 1
	N = bm
az:
	jV = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[91])))
	jW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if eJ == 0 {
		goto cd
	}
	jX = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, N, eI)
	a = m.M
	F = jX
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	eK = 429
	if F == 0 {
		cZ = eK
		c0 = N
		goto aA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto cf
	}
	cZ = 430
	c0 = 0
aA:
	S = 0
	T = v
	U = b
	V = o
	W = p
	X = cZ
	Y = k
	Z = f
	aa = aq
	ab = g
	ac = c0
	ad = y
	ae = c
	af = j
	goto a
b6:
	jN = m.G5
	eB = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < eB {
		goto cg
	}
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(jO))) = eB + 1
cg:
	jP = m.G5
	aq = jP
	goto ay
b9:
	jH = m.Env.PyObject_GetItem(m, c, es)
	a = m.M
	ap = jH
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, jJ, b+112, int32(-2147483646), int32(0))
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto aC
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ew {
		goto aD
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ex
	if ex != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	if aE == cR {
		fk = cR
		goto ax
	}
	ey = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[93])))
	jM = m.Env.PyDict_SetItem(m, bS, jL, aE)
	a = m.M
	if !(ey <= jM) {
		fl = ey
		fm = aE
		goto aw
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aq = bS
	goto ay
aF:
	cZ = 429
	c0 = 0
	goto aA
cc:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto ch
	}
	jS = m.G20
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_GivenExceptionMatches(m, eG, jT)
	a = m.M
	if jU == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	eH = Fn8166(m, cT)
	a = m.M
	if eH == 0 {
		goto aF
	}
	N = eH
	goto az
cd:
	jY = m.Env.PyObject_GetAttr(m, N, eI)
	a = m.M
	F = jY
	goto ce
cf:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eN + 1
ci:
	eO = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, j0, b+112, int32(-2147483646), int32(0))
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto aG
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if aF != 0 {
		goto cj
	}
	eR = 0
	cW = eR
	cX = 430
	cY = eR
aH:
	S = cW
	T = v
	U = b
	V = o
	W = p
	X = cX
	Y = k
	Z = A
	aa = aq
	ab = g
	ac = cY
	ad = y
	ae = c
	af = j
	goto a
cj:
	eS = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[95])))
	j3 = m.Env.PyDict_SetItem(m, A, j2, aF)
	a = m.M
	if !(eS <= j3) {
		cW = aF
		cX = 430
		cY = eS
		goto aH
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eT {
		goto aI
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eU
	if eU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	eV = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[96])))
	j6 = m.Env.PyDict_SetItem(m, A, j5, aq)
	a = m.M
	if !(eV <= j6) {
		cW = 0
		cX = 430
		cY = eV
		goto aH
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	j8 = m.G10
	if cU == j8 {
		goto aJ
	}
	if j7&536870912 != 0 {
		goto aJ
	}
	j9 = m.G10
	ka = m.Env.PyType_IsSubtype(m, cU, j9)
	a = m.M
	if ka == 0 {
		goto ck
	}
aJ:
	kb = Fn8442(m, A, j)
	a = m.M
	eW = kb
cl:
	eX = 0
	if eX <= eW {
		goto cm
	}
	fh = eX
	fi = 430
	fj = A
cn:
	S = fh
	T = v
	U = b
	V = o
	W = p
	X = fi
	Y = k
	Z = 0
	aa = aq
	ab = g
	ac = fj
	ad = y
	ae = c
	af = j
	goto a
ck:
	kc = Fn8443(m, A, j)
	a = m.M
	eW = kc
	goto cl
cm:
	kd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ke = m.G32
	if kd == ke {
		goto co
	}
	e2 = -2147483647
	bn = F
	e3 = cK
	aG = 0
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = m.Env.PyObject_VectorcallDict(m, bn, e3, e2, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if aG == 0 {
		goto S
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e4 {
		goto S
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e6 {
		goto aK
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e7
	if e7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	e8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e8 {
		goto aL
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e9
	if e9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aL:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if aH == bV {
		cV = bV
		goto T
	}
	kf = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[78])))
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if fb == 0 {
		goto cq
	}
	kh = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, fa)
	a = m.M
	ar = kh
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	if ar == 0 {
		cV = bV
		goto T
	}
	fc = 0
	kj = m.Env.PyObject_SetItem(m, ar, y, aH)
	a = m.M
	if kj < fc {
		cV = fc
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fd {
		goto aM
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe
	if fe != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = v
	D = c
	r = o
	s = p
	x = y
	dS = kk
	e = aq
	t = g
	u = j
	goto by
co:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eY {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eY + 1
cs:
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eZ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	e2 = 2
	bn = bU
	e3 = b + 112
	aG = bT
	goto cp
T:
	fh = 0
	fi = eK
	fj = cV
	goto cn
cq:
	ki = m.Env.PyObject_GetAttr(m, d, fa)
	a = m.M
	ar = ki
	goto cr
bQ:
	kp = m.Env.PyObject_GetItem(m, w, fr)
	a = m.M
	h = kp
	goto bR
bT:
	ku = m.Env.PyObject_GetItem(m, w, ft)
	a = m.M
	aI = ku
	goto bU
bW:
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fH < fG {
		bC = fG
		goto i
	}
	fI = fH
	goto bX
b:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = gh
	if g == gh {
		goto U
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	k3 = m.G26
	if i == k3 {
		goto aP
	}
	k4 = m.G14
	if i == k4 {
		goto aP
	}
	k5 = m.G5
	if i != k5 {
		goto cu
	}
aP:
	k6 = m.G26
	gm = base.B2i32(i == k6)
cv:
	if gm == 0 {
		goto aQ
	}
	gn = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[85])))
	c8 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[90])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, k7, c8, k8)
	a = m.M
	if bu == 0 {
		goto cw
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gp {
		Q = bu
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gp + 1
	Q = bu
aR:
	lc = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[97])))
	ld = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gt == 0 {
		goto cx
	}
	le = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, Q, gs)
	a = m.M
	at = le
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	gu = 424
	if at != 0 {
		goto cz
	}
	gv = 0
	aT = gv
	aU = gu
	aV = Q
	aW = i
	aX = gv
	goto e
aS:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	P = gg
	i = c7
	goto b
bY:
	bW = b + 92
	if 1073741823 < as {
		P = bW
		i = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	if as == 1073741823 {
		P = bW
		i = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as == 0 {
		gg = bW
		c7 = l
		goto aS
	}
	P = bW
	i = l
	goto b
bZ:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto cA
	}
	kE = m.G20
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fN, kF)
	a = m.M
	if kG == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	fO = Fn8166(m, c2)
	a = m.M
	if fO == 0 {
		goto L
	}
	O = fO
	goto aq
b0:
	kK = m.Env.PyObject_GetAttr(m, O, fP)
	a = m.M
	G = kK
	goto b1
b2:
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fR {
		goto aT
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fS
	if fS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	kL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kM = m.G32
	if kL == kM {
		goto cB
	}
	aK = 0
	bp = G
	fX = -2147483647
	fY = cK
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	fZ = 0
	H = Fn8156(m, bp, fY, fX, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	if aK == fZ {
		goto V
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f0 {
		goto V
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f1
	if f1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	f2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f2 {
		goto aU
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f3
	if f3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aU:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	if H == c4 {
		bC = c4
		goto i
	}
	kN = m.G26
	if H == kN {
		goto aV
	}
	kO = m.G14
	if H == kO {
		goto aV
	}
	kP = m.G5
	if H != kP {
		goto cD
	}
aV:
	kQ = m.G26
	f6 = base.B2i32(H == kQ)
cE:
	f7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f7 {
		goto aW
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f8
	if f8 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	if f6 == 0 {
		goto cF
	}
	f9 = b + 92
	ga = m.G14
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < gb {
		P = f9
		i = ga
		goto b
	}
	gc = m.G14
	*(*int32)(unsafe.Add(a, uint32(gc))) = gb + 1
	P = f9
	i = gc
	goto b
cB:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fT {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fT + 1
cG:
	fU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fU + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto aX
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aX:
	aK = c3
	bp = bX
	fX = 2
	fY = b + 112
	goto cC
cD:
	f4 = 0
	f5 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if f5 < f4 {
		bC = f4
		goto i
	}
	f6 = f5
	goto cE
cF:
	bq = 0
	B = Fn8420(m, h, bq, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	if B == bq {
		bC = bq
		goto i
	}
	kR = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[98])))
	kS = m.G5
	if br != kS {
		goto cI
	}
	kT = m.G5
	kU = m.G14
	if B != kT {
		goto n
	}
	bs = kU
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	ah = bs
cJ:
	ge = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bY = b + 88
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		P = bY
		i = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt + 1
	if bt == 1073741823 {
		P = bY
		i = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt
	if bt != 0 {
		P = bY
		i = ah
		goto b
	}
	gg = bY
	c7 = ah
	goto aS
n:
	c6 = m.Env.PyObject_RichCompare(m, B, br, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	if c6 == 0 {
		bC = bq
		goto i
	}
	ah = c6
	goto cJ
cI:
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kV = m.G25
	if c5 == kV {
		goto n
	}
	kW = m.G27
	if c5 != kW {
		goto cK
	}
	kX = m.G14
	if B == br {
		bs = kX
		goto W
	}
	goto n
cK:
	kY = m.G33
	if c5 != kY {
		goto n
	}
	kZ = m.G14
	if B == br {
		bs = kZ
		goto W
	}
	k0 = m.G26
	k1 = m.G14
	k2 = m.Env.PyUnicode_Equal(m, B, br)
	a = m.M
	if k2 != 0 {
		goto cL
	}
	gd = k0
cM:
	bs = gd
	goto W
cL:
	gd = k1
	goto cM
cu:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gk <= gl {
		gm = gl
		goto cv
	}
	aR = 424
	aS = gk
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gZ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ + 1
cN:
	g0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lw = m.G9
	lx = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[99])))
	if g0 == lw {
		goto cO
	}
	ly = m.G10
	if g0 != ly {
		goto cP
	}
cO:
	lz = Fn8384(m, w, g1)
	a = m.M
	au = lz
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	if au != 0 {
		goto cR
	}
	g2 = 0
	aO = g2
	aP = f
	aQ = g2
	goto g
aQ:
	bv = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[100])))
	li = m.Env.PyDict_SetItem(m, aJ, lh, h)
	a = m.M
	if bv <= li {
		goto cS
	}
	aR = 425
	aS = bv
	goto f
aZ:
	gC = 0
	aT = gC
	aU = gB
	aV = f
	aW = i
	aX = gC
	goto e
a0:
	gB = 424
	goto aZ
cw:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cT
	}
	k9 = m.G20
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gq, la)
	a = m.M
	if lb == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	gr = Fn8166(m, c8)
	a = m.M
	if gr == 0 {
		goto a0
	}
	Q = gr
	goto aR
cx:
	lf = m.Env.PyObject_GetAttr(m, Q, gs)
	a = m.M
	at = lf
	goto cy
cz:
	gw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gw {
		goto a1
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gx
	if gx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a1:
	gy = m.Env.PyObject_HasAttrWithError(m, at, h)
	a = m.M
	if gy == -1 {
		gB = gu
		goto aZ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gz {
		goto a2
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gA
	if gA != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if gy != 0 {
		goto aQ
	}
	aM = h
	goto o
cS:
	bZ = 426
	c9 = m.Env.PyDict_Size(m, j)
	a = m.M
	if c9 == -1 {
		aR = bZ
		aS = bv
		goto f
	}
	b0 = c9
	bw = b + 127
cU:
	lj = m.G1
	gD = 100
	gE = base.I32_div_s(b0, gD)
	gF = b0 - gE*gD
	gG = gF >> 31
	b1 = gF ^ gG - gG
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(lj+458080+b1<<1))))
	*(*uint16)(unsafe.Add(a, uint32(bw+-3))) = uint16(lk)
	gH = bw + -2
	if 198 < uint32(b0+99) {
		b0 = gE
		bw = gH
		goto cU
	}
	gI = bw + -3
	ll = base.B2i32(uint32(b1) < 10)
	if uint32(b1) < 10 {
		goto cV
	}
	da = gI
cW:
	gJ = b + 126 - da
	if -1 < c9 {
		b2 = da
		I = gJ
		goto cX
	}
	if uint32(b1) < 10 {
		goto cY
	}
	db = bw + -4
cZ:
	lm = 45
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(lm)
	b2 = db
	I = gJ + 1
cX:
	if I == 1 {
		goto c0
	}
	gK = 0
	if gK < I {
		goto c1
	}
	b3 = gK
c2:
	aL = m.Env.PyUnicode_New(m, b3, int32(127))
	a = m.M
	if aL != 0 {
		goto c3
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gL
	aR = bZ
	aS = gL
	goto f
cV:
	da = gH
	goto cW
cY:
	db = gI
	goto cZ
a3:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[101])))
	b9 = m.Env.PyUnicode_Concat(m, lv, bx)
	a = m.M
	if b9 == 0 {
		aR = bZ
		aS = bv
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gV {
		goto a4
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gW
	if gW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a4:
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gX {
		aM = b9
		goto o
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gY
	if gY != 0 {
		aM = b9
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aM = b9
	goto o
c0:
	lt = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	dg = m.Env.PyUnicode_FromOrdinal(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	if dg == 0 {
		aR = bZ
		aS = bv
		goto f
	}
	bx = dg
	goto a3
c3:
	b4 = b3 - I
	gM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if gM&32 == 0 {
		goto c4
	}
	if gM&64 != 0 {
		goto c5
	}
	gN = 28
c6:
	b5 = aL + gN
c7:
	if b4 < 1 {
		goto a5
	}
	if b4 == 0 {
		goto a5
	}
	base.MemoryFill(m, b5, int32(32), b4)
a5:
	if I < 1 {
		goto a6
	}
	gO = I & 3
	if uint32(I) < 4 {
		dd = 0
		goto c8
	}
	b6 = 0
c9:
	b7 = b5 + b4 + b6
	b8 = b2 + b6
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(lo)
	gP = 1
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b8+gP))))
	*(*uint8)(unsafe.Add(a, uint32(b7+gP))) = uint8(lp)
	gQ = 2
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(b8+gQ))))
	*(*uint8)(unsafe.Add(a, uint32(b7+gQ))) = uint8(lq)
	gR = 3
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b8+gR))))
	*(*uint8)(unsafe.Add(a, uint32(b7+gR))) = uint8(lr)
	dc = b6 + 4
	if I&2147483644 != dc {
		b6 = dc
		goto c9
	}
	if gO == 0 {
		goto a6
	}
	dd = dc
c8:
	de = b5 + (dd + b3 - I)
	df = b2 + dd
	gS = gO
da:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(ls)
	gT = 1
	gU = gS + -1
	if gU != 0 {
		de = de + gT
		df = df + gT
		gS = gU
		goto da
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	bx = aL
	goto a3
c1:
	b3 = I
	goto c2
c4:
	ln = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	b5 = ln
	goto c7
c5:
	gN = 20
	goto c6
cP:
	lA = m.Env.PyObject_GetItem(m, w, g1)
	a = m.M
	au = lA
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aN = m.Env.PyObject_VectorcallMethod(m, lC, b+112, int32(-2147483646), int32(0))
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g3 {
		goto a7
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g4
	if g4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g5 {
		goto a8
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g6
	if g6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a8:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	if aN == 0 {
		hR = by
		hS = 0
		goto ai
	}
	g7 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[85])))
	dh = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[90])))
	lE = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, lD, dh, lE)
	a = m.M
	if bz == 0 {
		goto db
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g8 + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	av = bz
dd:
	lI = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[102])))
	lJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if hb == 0 {
		goto de
	}
	lK = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, av, ha)
	a = m.M
	R = lK
df:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	if R == 0 {
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hc {
		goto a9
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hd
	if hd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a9:
	aw = m.Env.PyDict_Copy(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	if aw == 0 {
		goto h
	}
	lM = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[103])))
	lN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(lN)+64))
	if hf == 0 {
		goto dg
	}
	lO = m.G1
	lP = m.Env.Py_EnterRecursiveCall(m, lO+14034)
	a = m.M
	if lP != 0 {
		goto h
	}
	hg = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, R, he, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hg != 0 {
		dk = hg
		goto ba
	}
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ != 0 {
		goto h
	}
	lR = m.G1
	lS = m.G24
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetString(m, lT, lR+53319)
	a = m.M
	aO = by
	aP = aN
	aQ = 0
	goto g
db:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto bb
	}
	lF = m.G20
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, g9, lG)
	a = m.M
	if lH != 0 {
		goto dh
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	aO = di
	aP = aN
	aQ = di
	goto g
bb:
	dj = Fn8166(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	if dj == 0 {
		goto h
	}
	av = dj
	goto dd
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
de:
	lL = m.Env.PyObject_GetAttr(m, av, ha)
	a = m.M
	R = lL
	goto df
ba:
	hi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hi {
		goto bc
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hj
	if hj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hk {
		goto bd
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hl
	if hl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bd:
	bA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	if bA != 0 {
		goto di
	}
	aO = by
	aP = aN
	aQ = dk
	goto g
dg:
	hh = m.Env.PyObject_Call(m, R, he, aw)
	a = m.M
	if hh == 0 {
		goto h
	}
	dk = hh
	goto ba
di:
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = aN
	hm = 0
	lU = m.Env.PyDict_SetItem(m, j, aM, bA)
	a = m.M
	if !(hm <= lU) {
		hR = 0
		hS = hm
		goto ai
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hn {
		goto be
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ho
	if ho != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
be:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v = w
	L = lV
	o = aJ
	p = aM
	g = i
	ao = fn
	goto bL
bC:
	lZ = m.Env.PyObject_GetAttr(m, d, hs)
	a = m.M
	ai = lZ
	goto bD
bE:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[104])))
	aj = Fn8415(m, ai, l9, b+108, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	if aj == 0 {
		cg = q
		ch = D
		ci = r
		cj = s
		ck = x
		cl = dm
		cm = ca
		cn = e
		co = t
		cp = u
		goto p
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hv {
		goto bf
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hw
	if hw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bf:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dn
	J = D
X:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	ma = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mc = Fn8414(m, aj, ma, b+104, cb, b+88, mb)
	a = m.M
	switch mc + 1 {
	case 0:
		aY = dn
		aZ = q
		a0 = J
		a1 = b
		a2 = r
		a3 = s
		a4 = x
		a5 = 432
		a6 = aj
		a7 = cb
		a8 = e
		a9 = t
		ba = u
		bb = cb
		goto G
	case 1:
		goto dj
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto Y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hx {
		goto Y
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hy
	if hy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	hz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hz {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hz + 1
dk:
	md = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[78])))
	me = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if hB == 0 {
		goto dl
	}
	mf = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, d, hA)
	a = m.M
	ax = mf
dm:
	if ax != 0 {
		goto dn
	}
	do = 0
bg:
	aY = dn
	aZ = q
	a0 = C
	a1 = b
	a2 = r
	a3 = s
	a4 = x
	a5 = 433
	a6 = aj
	a7 = 0
	a8 = e
	a9 = t
	ba = u
	bb = do
	goto G
dj:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hM {
		goto bh
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hN
	if hN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	hO = m.G5
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < hP {
		bc = hO
		bd = q
		be = J
		aC = b
		bf = r
		bg = s
		bh = x
		bi = e
		bj = t
		bk = u
		goto ad
	}
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hP + 1
	bc = hQ
	bd = q
	be = J
	aC = b
	bf = r
	bg = s
	bh = x
	bi = e
	bj = t
	bk = u
	goto ad
dl:
	mg = m.Env.PyObject_GetAttr(m, d, hA)
	a = m.M
	ax = mg
	goto dm
do:
	hK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hK {
		J = C
		goto X
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hL
	if hL != 0 {
		J = C
		goto X
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	J = C
	goto X
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	mh = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	mi = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if ak == 0 {
		do = ax
		goto bg
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hC {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hC + 1
dp:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[106])))
	bB = m.Env.PyObject_VectorcallMethod(m, mk, b+112, int32(-2147483647), ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	hD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hD {
		goto bi
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hE
	if hE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bj:
	hH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hH {
		goto bk
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hI
	if hI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bk:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hJ
	if bB != 0 {
		goto do
	}
	do = hJ
	goto bg
}
func Fn9104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8882(m, kl+5372, 313, kl+1770)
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
	ko = Fn9043(m, l3, l1+l2<<2, b+180, d, b+152, eq, c7, kn+5382, 1)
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
	kr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[107])))
	db = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[108])))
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
	Fn8882(m, jM+5372, aA, jM+1770)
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
	eD = Fn8880(m, db)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl + 29060
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, cl+106803, b)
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
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nR
	cX = 328
	nS = m.G16
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bX = Fn8870(m, nT, b+184, -2147483647)
	a = m.M
	if bX == eg {
		X = r
		Y = cX
		Z = eg
		goto b
	}
	a7 = 0
	Fn8915(m, bX, a7, a7, a7)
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
	nM = Fn9078(m)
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
	i3 = 29060
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2 + i3
	nN = m.G34
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_Format(m, nO, i2+55889, b+80)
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
	aW = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[110])))
	iB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = da
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[111])))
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
	im = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[112])))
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
	l = Fn8870(m, bz, hQ, hP)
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
	mE = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[107])))
	dQ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[113])))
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
	lg = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[107])))
	cs = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[114])))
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
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = la
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	aN = Fn8870(m, lc, b+184, -2147483647)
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
	Fn8915(m, aN, cr, cr, cr)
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
	eH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[107])))
	if eE == 0 {
		goto bY
	}
	kA = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[108])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kI
	co = 317
	kJ = m.G16
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	bc = Fn8870(m, kK, b+184, -2147483647)
	a = m.M
	if bc == dd {
		v = dd
		w = ac
		x = co
		goto a
	}
	aI = 0
	Fn8915(m, bc, aI, aI, aI)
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
	k4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[107])))
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[114])))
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
	de = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[117])))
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
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[118])))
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
	eK = Fn8880(m, dc)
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
	eP = Fn8880(m, de)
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
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[119])))
	kX = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kY = m.G33
	if kX == kY {
		I = cp
		goto b6
	}
	eR = Fn9105(m, cp, kW)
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
	kZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	k1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eT = k1 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aJ = Fn9097(m, b+180, 3, eT, eU<<25>>31+int32(uint32(eU)>>2)&7)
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
	be = Fn8870(m, k3, b+168, -2147483647)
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
	Fn8915(m, be, aL, aL, aL)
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
	dh = Fn8880(m, df)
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
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[122])))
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
	m.Env.PyErr_SetString(m, lx, lv+49297)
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
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[123])))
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
	lt = m.Env.PyErr_Format(m, ls, lq+77837, b+144)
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
	n = Fn8870(m, bk, f1, f0)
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
	lQ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[107])))
	do = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[113])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[124])))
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
	fO = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[125])))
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
	dp = Fn8880(m, do)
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
	me = Fn9078(m)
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
	gC = 29060
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gB + gC
	mf = m.G34
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gB+55889, b+128)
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
	l7 = m.Env.PyErr_Format(m, l6, l4+106887, b+96)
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
	gg = 29060
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gf + gg
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, gf+55889, b+112)
	a = m.M
	dz = dt
	dA = ge
	goto S
cJ:
	gg = 107423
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
	md = Fn9076(m, mc, 2)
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
	gC = 107423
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
	mk = Fn9102(m, b+172)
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[125])))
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
	mt = Fn9107(m, ms)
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
	mr = Fn9106(m, i, c)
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
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[114])))
	dI = Fn8867(m, mx)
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
	ad = Fn9108(m, c, i)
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
	hc = Fn9109(m, i, c)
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
	dL = Fn9081(m, c)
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
	dR = Fn8880(m, dQ)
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
	mR = m.Env.PyErr_Format(m, mQ, mO+106887, b+48)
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
	h5 = 29060
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4 + h5
	mS = m.G34
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, h4+55889, b+64)
	a = m.M
	cS = h3
	cT = l
	cU = q
	cV = dW
	cW = o
	goto n
dl:
	h5 = 107423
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
	mX = Fn9076(m, mW, 2)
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
		m.Env.PyErr_SetString(m, m5, m3+67586)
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
	nk = m.Env.PyErr_Format(m, nj, nh+59182, b+32)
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
	cD = Fn8870(m, na, b+184, -2147483647)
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
	ix = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[126])))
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
	iF = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[126])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[124])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[112])))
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
	iO = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[122])))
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
	iR = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[125])))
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
	i3 = 107423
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
func Fn10490(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, hj, b, hk, cy, hl, hm, hn, cz, cA, bi, A, cB, cC, cD, cE int32
	var cF, cG, bM, ho, hp, hq, hr, bN, cH, bO, cI, hs, bP, ht, bQ, hu int32
	var cJ, bR, cK, cL, bS, cM, cN, bT, g, aM, cO, cP, bU, hv, hw, ar int32
	var bj, aa, hx, hy, cQ, cR, hz, cS, cT, bV, aN, hA, hB, bW, bk, bX int32
	var bY, bl, bm, bZ, bn, b0, b1, hC, hD, cU, cV, bo, hE, bp, cW, cX int32
	var hF, cY, cZ, hG, b2, c0, hH, c1, hI, c2, c3, c4, b3, c5, hJ, hK int32
	var hL, c6, b4, hM, c7, c8, hN, c9, bq, hO, hP, da, aO, db, dc, dd int32
	var de, hQ, hR, df, hS, hT, hU, hV, dg, b5, hW, hX, hY, hZ, b6, h0 int32
	var h1, dh, di, h2, h3, n, b7, dj, h4, dk, h5, b8, f, h6, br, h7 int32
	var h8, h9, ia, as, dl, dm, dn, ib, ic, id, do, dp, ab, ie, ig, ac int32
	var dq, dr, ds, ih, ii, ij, dt, du, ad, ik, il, ae, dv, dw, dx, im int32
	var in, io, dy, dz, aP, B, ip, iq, af, dA, ir, is, it, dB, dC, iu int32
	var iv, C, dD, dE, dF, dG, iw, dH, ix, iy, dI, b9, dJ, dK, iz, iA int32
	var D, dL, dM, dN, dO, iB, dP, iC, iD, dQ, aQ, dR, dS, at, ca, iE int32
	var iF, E, iG, dT, iH, dU, iI, iJ, F, dV, dW, iK, iL, G, dX, dY int32
	var iM, iN, o, iO, dZ, iP, d0, iQ, iR, d1, d2, d3, d4, d5, iS, cb int32
	var iT, iU, iV, iW, iX, aR, iY, iZ, d6, i0, H, cc, i1, d7, au, d8 int32
	var d9, i2, i3, i4, ea, eb, ec, ed, aS, bs, i5, i6, I, ee, i7, ef int32
	var i8, eg, i9, ja, J, eh, ei, jb, jc, av, jd, je, aT, bt, ej, ek int32
	var el, em, en, eo, ep, eq, jf, er, jg, jh, ji, jj, jk, aU, aV, cd int32
	var jl, jm, jn, bu, es, et, eu, jo, jp, jq, jr, js, aw, bv, bw, jt int32
	var ju, K, jv, ev, jw, ew, jx, jy, ag, ex, ey, ax, jz, jA, jB, ez int32
	var eA, eB, eC, bx, jC, jD, jE, aW, L, jF, jG, ah, eD, jH, jI, jJ int32
	var eE, eF, jK, jL, N, eG, eH, eI, eJ, eK, jM, eL, jN, jO, eM, ce int32
	var eN, eO, jP, jQ, O, eP, eQ, eR, eS, jR, eT, jS, jT, eU, aX, eV int32
	var eW, ay, jU, jV, P, eX, jW, eY, jX, eZ, jY, jZ, Q, e0, e1, e2 int32
	var j0, j1, ai, e3, e4, j2, j3, p, e5, j4, e6, j5, e7, j6, j7, e8 int32
	var e9, fa, fb, fc, j8, cf, j9, ka, l, kb, kc, kd, aY, ke, kf, fd int32
	var kg, R, cg, kh, fe, az, ff, ki, kj, kk, fg, fh, fi, fj, by, bz int32
	var kl, km, S, kn, fk, ko, fl, kp, kq, aj, fm, fn, kr, ks, aZ, fo int32
	var bA, fp, fq, fr, fs, bB, ft, fu, ch, kt, ku, T, kv, kw, U, kx int32
	var fv, ky, fw, kz, kA, fx, fy, fz, fA, fB, fC, kB, fD, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, fE, fF, fG, fH, fI, fJ, fK, a0, q, kK, kL int32
	var kM, kN, kO, bC, fL, fM, fN, kP, kQ, kR, kS, kT, aA, bD, bE, kU int32
	var kV, V, kW, fO, kX, fP, kY, kZ, ak, fQ, fR, aB, k0, k1, k2, fS int32
	var fT, fU, fV, bF, k3, k4, k5, k6, k7, W, ci, cj, k8, fW, k9, fX int32
	var la, lb, al, fY, fZ, a1, f0, lc, ld, le, f1, f2, lf, lg, X, ck int32
	var lh, f3, li, f4, lj, lk, am, f5, f6, an, f7, ll, lm, ln, f8, f9 int32
	var bG, cl, lo, h, lp, lq, ao, cm, lr, ga, aC, gb, ls, lt, lu, gc int32
	var gd, ge, gf, gg, a2, lv, lw, lx, ly, ap, gh, lz, cn, gi, lA, lB int32
	var lC, gj, gk, a3, lD, lE, lF, lG, Y, gl, lH, lI, co, gm, cp, gn int32
	var lJ, lK, lL, gp, gq, aD, gr, cq, gs, lM, lN, lO, gt, gu, a4, lP int32
	var lQ, lR, lS, aq, gv, lT, cr, gw, lU, lV, lW, gx, gy, aE, gz, gA int32
	var lX, lY, lZ, gB, gC, l1, l2, l3, gD, c, d, e, gE, gF, gG, gH int32
	var cs, r, s, a5, a6, a7, gI, aF, aG, aH, aI, aJ, l4, l5, l6, gJ int32
	var t, u, gK, a8, a9, ba, bb, bc, bd, be, bf, bg, l7, l8, l9, Z int32
	var gL, gM, gN, gO, gP, ct, cu, gQ, gR, ma, mb, mc, cv, gS, gT, gU int32
	var bh, i, j, gV, gW, gX, bH, v, aK, w, x, aL, y, z, bI, gY int32
	var gZ, bJ, g0, g1, bK, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, md, he, me, mf, cw, hf, bL, mg, hg, hh, mh, mi, mj, mk, ml int32
	var mm, hi, cx int32
	_, _, _, _ = hs, lz, lH, lT
	k = 0
	hj = m.G0
	b = hj - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	hk = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[127])))
	if cy == k {
		goto aL
	}
	if cy == l0 {
		cx = k
		goto z
	}
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+106240)
	a = m.M
	cx = -1
z:
	m.G0 = b + 288
	return cx
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz + 1
aM:
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[127]))) = l0
	bi = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[128]))) = bi
	A = 1
	if bi == 0 {
		bh = A
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cB + 1
aN:
	cC = m.G1
	cD = m.Env.PyImport_AddModuleRef(m, cC+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[129]))) = cD
	if cD == 0 {
		bh = A
		goto h
	}
	cE = m.G1
	cF = m.Env.PyImport_AddModuleRef(m, cE+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[130]))) = cF
	if cF == 0 {
		bh = A
		goto h
	}
	cG = 0
	bM = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[127])))
	hp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[129])))
	hq = m.Env.PyObject_SetAttrString(m, ho, bM+88571, hp)
	a = m.M
	if hq < cG {
		i = cG
		j = A
		goto b
	}
	hr = m.G7
	bN = *(*int32)(unsafe.Add(a, uint32(hr)))
	if bN&-65536 == 51314688 {
		goto A
	}
	cH = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bN) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bN)>>(uint(cH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO + 80516
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO + 58132
	cI = b + 80
	hs = m.Env.PyOS_snprintf(m, cI, int32(200), bO+79590, b+cH)
	a = m.M
	bP = 0
	ht = m.Env.PyErr_WarnEx(m, bP, cI, int32(1))
	a = m.M
	if bP <= ht {
		goto A
	}
	gV = bP
	gW = 1
	gX = 0
aO:
	bH = 0
	v = gV
	aK = gW
	w = gX
	x = bH
	aL = bH
	y = bH
	z = bH
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bI == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bJ == 0 {
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g0 {
		goto p
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g1
	if g1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
p:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bK == 0 {
		goto q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g2 {
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g3
	if g3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g6 {
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g7
	if g7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto t
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	md = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[127])))
	if he == 0 {
		goto aP
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[128])))
	if aL^1|base.B2i32(mf == 0) != 0 {
		bL = he
		goto aQ
	}
	cw = m.G1
	Fn10501(m, cw+80511, aK, cw+3392)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[127])))
	if hf == 0 {
		goto e
	}
	bL = hf
aQ:
	mg = m.G1
	*(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[127]))) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hg {
		goto e
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hh
	if hh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
e:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[127])))
	if mm != 0 {
		goto aR
	}
	hi = -1
aS:
	cx = hi
	goto z
b:
	gV = i
	gW = j
	gX = 0
	goto aO
h:
	i = 0
	j = bh
	goto b
A:
	bQ = 0
	hu = m.G1
	cJ = m.Env.PyTuple_New(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[131]))) = cJ
	if cJ == bQ {
		i = bQ
		j = A
		goto b
	}
	bR = 0
	cK = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, cK+107423, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[132]))) = cL
	if cL == bR {
		i = bR
		j = A
		goto b
	}
	bS = 0
	cM = m.G1
	cN = m.Env.PyUnicode_FromStringAndSize(m, cM+107423, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[133]))) = cN
	if cN == bS {
		i = bS
		j = A
		goto b
	}
	bT = 0
	g = m.Env.PyBytes_FromStringAndSize(m, bT, int32(1248))
	a = m.M
	if g == bT {
		i = bT
		j = A
		goto b
	}
	aM = g + 16
	cO = 0
	cP = cO
	bU = cO
aT:
	hv = m.G1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+594576+bU))))
	ar = cP
	bj = hw | 65280
	aa = bU + 1
aU:
	if bj&1 == 0 {
		goto aV
	}
	hx = m.G1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+594576+aa))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ar))) = uint8(hy)
	cQ = 1
	bl = ar + cQ
	bm = aa + cQ
aW:
	if 1248 <= uint32(bl) {
		goto aX
	}
	if bj&512 == 0 {
		cP = bl
		bU = bm
		goto aT
	}
	ar = bl
	bj = int32(uint32(bj) >> 1)
	aa = bm
	goto aU
aX:
	if bm != 985 {
		goto aY
	}
	bZ = 0
	bn = bZ
	b0 = bZ
	b1 = bZ
aZ:
	hC = m.G1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+594272+bn))))
	cU = hD & 127
	cV = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, aM+b0, cU, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	if bo == cV {
		bp = bo
		goto B
	}
	if uint32(b1) < 15 {
		bp = bo
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bp = hE
B:
	if bp != 0 {
		goto a0
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	i = 0
	j = 1
	goto b
aV:
	cR = aa + 2
	hz = m.G1
	cS = hz + 594576 + aa
	cT = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	bV = cT & 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cS+1))))
	if cT <= -1 {
		goto a1
	}
	bW = cR
	bk = aN
	bX = bV
D:
	bY = bk + 3
	if bY == 0 {
		goto a2
	}
	base.MemoryCopy(m, aM+ar, aM+(ar-(bX+bk))+-3, bY)
a2:
	bl = bY + ar
	bm = bW
	goto aW
a1:
	if !(base.I32_extend8_s(aN) < 0) {
		bW = cR
		bk = aN & 31
		bX = aN<<2&384 + bV
		goto D
	}
	hA = m.G1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+594576+aa+2))))
	bW = aa + 3
	bk = hB
	bX = aN<<7&16256 + bV
	goto D
E:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = 0
	j = gU
	goto b
aY:
	ma = m.G1
	mb = m.G6
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+78094)
	a = m.M
	cv = 1
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		i = 0
		j = cv
		goto b
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gT
	if gT != 0 {
		i = 0
		j = cv
		goto b
	}
	gU = cv
	goto E
a3:
	hG = m.G1
	b2 = aM + cY
	c0 = m.Env.PyBytes_FromStringAndSize(m, b2, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[134]))) = c0
	if c0 == 0 {
		goto w
	}
	hH = m.G1
	c1 = m.Env.PyBytes_FromStringAndSize(m, b2+32, int32(270))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[135]))) = c1
	if c1 == 0 {
		goto w
	}
	hI = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, b2+302, int32(87))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[136]))) = c2
	if c2 == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto F
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	b3 = 112
a4:
	c5 = 1
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+1017876+b3)))
	hL = m.Env.PyObject_Hash(m, hK)
	a = m.M
	if hL == -1 {
		bh = c5
		goto h
	}
	c6 = b3 + 4
	if c6 != 416 {
		b3 = c6
		goto a4
	}
	b4 = 0
	hM = m.G1
	c7 = m.Env.PyLong_FromLong(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[137]))) = c7
	if c7 == b4 {
		i = b4
		j = c5
		goto b
	}
	c8 = 1
	hN = m.G1
	c9 = m.Env.PyLong_FromLong(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[138]))) = c9
	if c9 == 0 {
		bh = c8
		goto h
	}
	bq = 0
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO != 0 {
		Z = bq
		goto f
	}
	hP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hP
	da = 1
	aO = m.Env.PyTuple_Pack(m, da, b)
	a = m.M
	if aO == 0 {
		goto a5
	}
	db = m.G1
	dc = Fn10491(m, 0, db+875280, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[139]))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dd {
		df = dc
		goto a6
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = de
	if de != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[139])))
	df = hR
a6:
	if df != 0 {
		goto a8
	}
a5:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS != 0 {
		gL = bq
		gM = da
		goto G
	}
a8:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT != 0 {
		Z = bq
		goto f
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[140])))
	if hV == 0 {
		goto H
	}
	dg = 0
	b5 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[127])))
	hX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[141])))
	hY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[142])))
	hZ = m.Env.PyObject_SetAttr(m, hW, hX, hY)
	a = m.M
	if dg <= hZ {
		goto H
	}
	gN = 0
	gO = 1
	gP = dg
a9:
	ct = 0
	v = gN
	aK = gO
	w = gP
	x = ct
	aL = 1
	y = ct
	z = ct
	goto i
a0:
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(hF+1017876+bn+112))) = bp
	cY = b0 + cU
	cZ = b1 + 1
	if cZ != 73 {
		bn = bn + 4
		b0 = cY
		b1 = cZ
		goto aZ
	}
	goto a3
w:
	cu = 1
	gQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gQ {
		i = 0
		j = cu
		goto b
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gR
	if gR != 0 {
		i = 0
		j = cu
		goto b
	}
	gU = cu
	goto E
G:
	gN = gL
	gO = gM
	gP = 0
	goto a9
f:
	gL = Z
	gM = 1
	goto G
H:
	b6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b6 == 0 {
		Z = bq
		goto f
	}
	h0 = m.G1
	h1 = m.Env.PyDict_GetItemString(m, b6, h0+80516)
	a = m.M
	if h1 != 0 {
		goto ba
	}
	dh = 0
	di = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[127])))
	h3 = m.Env.PyDict_SetItemString(m, b6, di+80516, h2)
	a = m.M
	if h3 < dh {
		Z = dh
		goto f
	}
ba:
	n = m.G1
	b7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146]))) = n + 1018276
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))) = n + 1018240
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148]))) = n + 1018200
	dj = 0
	h4 = Fn10492(m)
	a = m.M
	if h4 < dj {
		Z = dj
		goto f
	}
	dk = 0
	h5 = Fn10493(m)
	a = m.M
	if h5 < dk {
		Z = dk
		goto f
	}
	b8 = 0
	f = 1
	h6 = Fn10494(m)
	a = m.M
	if b8 <= h6 {
		goto bb
	}
	gE = b8
	gF = 1
	gG = 0
	gH = f
bc:
	cs = 0
	v = gE
	aK = gF
	w = gG
	x = cs
	aL = gH
	y = cs
	z = cs
	goto i
j:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10505(m, aP, l7, l8, l9)
	a = m.M
	v = bc
	aK = bd
	w = 0
	x = be
	aL = f
	y = bf
	z = bg
	goto i
k:
	bc = a8
	bd = a9
	be = ba
	bf = 0
	bg = bb
	goto j
c:
	gK = 0
	a8 = t
	a9 = u
	ba = gK
	bb = gK
	goto k
I:
	t = 0
	u = gJ
	goto c
g:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10505(m, aW, l4, l5, l6)
	a = m.M
	v = aF
	aK = aG
	w = aH
	x = aI
	aL = f
	y = aJ
	z = 0
	goto i
l:
	gI = 0
	aF = a5
	aG = a6
	aH = a7
	aI = gI
	aJ = gI
	goto g
d:
	a5 = r
	a6 = s
	a7 = 0
	goto l
bb:
	br = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ia
	as = Fn10495(m, b+80, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	dl = 2
	if as == 0 {
		c = b8
		d = dl
		e = f
		goto a
	}
	dm = 0
	dn = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[128])))
	ic = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[153])))
	id = m.Env.PyDict_SetItem(m, ib, ic, as)
	a = m.M
	if id < dm {
		c = dm
		d = dl
		e = f
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[154])))
	ac = Fn10496(m, ig, ab, ab, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	dq = 12
	if ac == ab {
		c = ab
		d = dq
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	dr = 0
	ds = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[128])))
	ii = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[154])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, ac)
	a = m.M
	if ij < dr {
		c = dr
		d = dq
		e = f
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		goto K
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[155])))
	ae = Fn10496(m, il, ad, ad, ad, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	dv = 13
	if ae == ad {
		c = ad
		d = dv
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	dw = 0
	dx = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[128])))
	in = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[155])))
	io = m.Env.PyDict_SetItem(m, im, in, ae)
	a = m.M
	if io < dw {
		c = dw
		d = dv
		e = f
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10497(m, aP, b+76, b+68, b+64)
	a = m.M
	B = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[156])))
	af = Fn10496(m, iq, B, B, B, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	if af == B {
		goto M
	}
	dA = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[128])))
	is = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[157])))
	it = m.Env.PyDict_SetItem(m, ir, is, af)
	a = m.M
	if it < 0 {
		goto M
	}
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[157])))
	C = Fn10498(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	dD = 23
	if C == 0 {
		gJ = dD
		goto I
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[158])))
	dG = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[141])))
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iw)+76))
	if dH == 0 {
		goto bd
	}
	ix = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, C, dG, dF)
	a = m.M
	dI = ix
be:
	b9 = 0
	if dI < b9 {
		t = b9
		u = dD
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[157])))
	D = Fn10498(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	dL = 24
	if D == 0 {
		t = b9
		u = dL
		goto c
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[159])))
	dO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[160])))
	iB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if dP == 0 {
		goto bf
	}
	iC = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, D, dO, dN)
	a = m.M
	dQ = iC
bg:
	aQ = 0
	if dQ < aQ {
		bc = aQ
		bd = dL
		be = aQ
		bf = aQ
		bg = aQ
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto P
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10497(m, at, b+60, b+56, b+52)
	a = m.M
	ca = 0
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[161])))
	E = Fn10498(m, iF)
	a = m.M
	if E == ca {
		aU = ca
		aV = ca
		goto n
	}
	iG = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[162])))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dU == 0 {
		goto bh
	}
	iI = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, E, dT)
	a = m.M
	F = iI
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	if F != 0 {
		goto bj
	}
	aU = 0
	aV = E
n:
	Fn10489(m, aV)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn10489(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	jl = m.G17
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = Fn10500(m, at, jm)
	a = m.M
	if jn == cd {
		goto bk
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)+88))
	es = 0
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = es
	if bu == es {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10505(m, at, jo, jp, jq)
	a = m.M
bl:
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[157])))
	aw = Fn10498(m, js)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	bv = 31
	bw = 0
	if aw == bw {
		t = bw
		u = bv
		goto c
	}
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[155])))
	K = Fn10498(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K == 0 {
		t = bw
		u = bv
		goto c
	}
	jv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[163])))
	jw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if ew == 0 {
		goto bm
	}
	jx = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, K, ev)
	a = m.M
	ag = jx
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	if ag == 0 {
		t = bw
		u = bv
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[158])))
	jB = m.Env.PyObject_SetItem(m, ag, jA, aw)
	a = m.M
	if jB < ax {
		bc = ax
		bd = bv
		be = ax
		bf = ax
		bg = ax
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	jC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10489(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	jD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10489(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	jE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10489(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
bo:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10497(m, aW, b+64, b+68, b+76)
	a = m.M
	L = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[164])))
	ah = Fn10496(m, jG, L, L, L, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == L {
		goto T
	}
	eD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[128])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[165])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, ah)
	a = m.M
	if jJ < 0 {
		goto T
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		goto U
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eF
	if eF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[165])))
	N = Fn10498(m, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	eG = 40
	if N != 0 {
		goto bp
	}
	eH = 0
	a5 = eH
	a6 = eG
	a7 = eH
	goto l
a:
	gE = c
	gF = d
	gG = 0
	gH = e
	goto bc
bq:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10505(m, ay, l1, l2, l3)
	a = m.M
	gD = 0
	a5 = gD
	a6 = 43
	a7 = gD
	goto l
V:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[165])))
	W = Fn10498(m, k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	ci = 51
	cj = 0
	if W == cj {
		c = cj
		d = ci
		e = f
		goto a
	}
	k8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[166])))
	k9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fX == 0 {
		goto br
	}
	la = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, W, fW)
	a = m.M
	al = la
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	if al == 0 {
		c = cj
		d = ci
		e = f
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	f0 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[128])))
	ld = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[166])))
	le = m.Env.PyDict_SetItem(m, lc, ld, al)
	a = m.M
	if le < a1 {
		c = a1
		d = ci
		e = f
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f1 {
		goto X
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f2
	if f2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[165])))
	X = Fn10498(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	ck = 52
	if X == 0 {
		c = a1
		d = ck
		e = f
		goto a
	}
	lh = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[167])))
	li = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if f4 == 0 {
		goto bt
	}
	lj = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, X, f3)
	a = m.M
	am = lj
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if am == 0 {
		c = a1
		d = ck
		e = f
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto Y
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	f7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[128])))
	lm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[167])))
	ln = m.Env.PyDict_SetItem(m, ll, lm, am)
	a = m.M
	if ln < an {
		v = an
		aK = ck
		w = an
		x = an
		aL = f
		y = an
		z = an
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto Z
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	cl = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lo
	h = 1
	lp = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[157])))
	lq = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[168])))
	ao = Fn10496(m, lp, b+80, h, lq, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	cm = 60
	if ao == bG {
		c = bG
		d = cm
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	lr = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[149])))
	aC = Fn10503(m, ao, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	if aC == 0 {
		c = bG
		d = cm
		e = h
		goto a
	}
	gb = 0
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[128])))
	lu = m.Env.PyDict_SetItem(m, lt, ga, aC)
	a = m.M
	if lu < gb {
		c = gb
		d = cm
		e = h
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gc {
		goto aa
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gd
	if gd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gf {
		goto ab
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gg
	if gg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	a2 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[151])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[159])))
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[128])))
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[169])))
	ap = Fn10506(m, a2+875232, lv, lw, lx, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	gh = 63
	if ap == 0 {
		c = ge
		d = gh
		e = h
		goto a
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	cn = 0
	gi = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[128])))
	lB = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[151])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, ap)
	a = m.M
	if lC < cn {
		c = cn
		d = gh
		e = h
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[150])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[159])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[128])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[170])))
	Y = Fn10506(m, a3+875248, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	gl = 71
	if Y == 0 {
		c = cn
		d = gl
		e = h
		goto a
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	lI = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = co
	gm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gm + 1
bv:
	cp = 0
	gn = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[128])))
	lK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[150])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, Y)
	a = m.M
	if lL < cp {
		c = cp
		d = gl
		e = h
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gp {
		goto ad
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gq
	if gq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ad:
	aD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	gr = 91
	if aD == 0 {
		c = cp
		d = gr
		e = h
		goto a
	}
	cq = 0
	gs = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[128])))
	lN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[172])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, aD)
	a = m.M
	if lO < cq {
		c = cq
		d = gr
		e = h
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ae:
	a4 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[152])))
	lQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[159])))
	lR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[128])))
	lS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[173])))
	aq = Fn10506(m, a4+875264, lP, lQ, lR, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	gv = 94
	if aq == 0 {
		c = cq
		d = gv
		e = h
		goto a
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cr = 0
	gw = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[128])))
	lV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[152])))
	lW = m.Env.PyDict_SetItem(m, lU, lV, aq)
	a = m.M
	if lW < cr {
		c = cr
		d = gv
		e = h
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gx {
		goto af
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gy
	if gy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	aE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE == 0 {
		Z = cr
		goto f
	}
	gz = 0
	gA = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[128])))
	lY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[174])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aE)
	a = m.M
	if lZ < gz {
		Z = gz
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto e
ag:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[165])))
	aA = Fn10498(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	bD = 48
	bE = 0
	if aA == bE {
		r = bE
		s = bD
		goto d
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[155])))
	V = Fn10498(m, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if V == 0 {
		r = bE
		s = bD
		goto d
	}
	kW = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[163])))
	kX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fP == 0 {
		goto bw
	}
	kY = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, V, fO)
	a = m.M
	ak = kY
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	if ak == 0 {
		r = bE
		s = bD
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		goto ah
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[175])))
	k2 = m.Env.PyObject_SetItem(m, ak, k1, aA)
	a = m.M
	if k2 < aB {
		aF = aB
		aG = bD
		aH = aB
		aI = aB
		aJ = aB
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto ai
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fU {
		goto aj
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fV
	if fV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aj:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10489(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10489(m, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10489(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	goto V
m:
	Fn10489(m, a0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn10489(m, q)
	a = m.M
	Fn10489(m, q)
	a = m.M
	Fn10489(m, q)
	a = m.M
	Fn10489(m, q)
	a = m.M
	Fn10489(m, q)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10489(m, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	kL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10489(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	kM = m.G17
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = Fn10500(m, ay, kN)
	a = m.M
	if kO == q {
		goto bq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = fL
	if bC == fL {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fM {
		goto y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fN
	if fN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10505(m, ay, kP, kQ, kR)
	a = m.M
	goto ag
ak:
	aF = fH
	aG = fI
	aH = fJ
	aI = 0
	aJ = fK
	goto g
al:
	fH = fE
	fI = fF
	fJ = 0
	fK = fG
	goto ak
bk:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10505(m, at, kH, kI, kJ)
	a = m.M
	t = 0
	u = 26
	goto c
M:
	Fn10489(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iV = m.G3
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = Fn10500(m, aP, iW)
	a = m.M
	if iX != 0 {
		goto by
	}
	t = B
	u = 16
	goto c
bd:
	iy = m.Env.PyObject_SetAttr(m, C, dG, dF)
	a = m.M
	dI = iy
	goto be
bf:
	iD = m.Env.PyObject_SetAttr(m, D, dO, dN)
	a = m.M
	dQ = iD
	goto bg
bh:
	iJ = m.Env.PyObject_GetAttr(m, E, dT)
	a = m.M
	F = iJ
	goto bi
bj:
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[176])))
	G = Fn10499(m, F, iL)
	a = m.M
	if G == 0 {
		aU = F
		aV = 0
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[157])))
	o = Fn10498(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if o == 0 {
		aU = 0
		aV = G
		goto n
	}
	iO = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[161])))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iP)+76))
	if d0 == 0 {
		goto bz
	}
	iQ = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, o, dZ, G)
	a = m.M
	d1 = iQ
bA:
	if d1 < 0 {
		aU = o
		aV = G
		goto n
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10489(m, iS)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	iT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10489(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	iU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10489(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	goto bl
bz:
	iR = m.Env.PyObject_SetAttr(m, o, dZ, G)
	a = m.M
	d1 = iR
	goto bA
by:
	aR = m.G1
	Fn10501(m, aR+80516, 16, aR+3392)
	a = m.M
	Fn10502(m, aP, b+48, b+44, b+72)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[177])))
	d6 = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[178])))
	H = Fn10496(m, iZ, b+80, d6, i0, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	cc = 18
	if H == 0 {
		t = B
		u = cc
		goto c
	}
	i1 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[157])))
	au = Fn10503(m, H, d7)
	a = m.M
	if au == 0 {
		d8 = 0
		bc = B
		bd = cc
		be = d8
		bf = H
		bg = d8
		goto j
	}
	d9 = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[128])))
	i4 = m.Env.PyDict_SetItem(m, i3, d7, au)
	a = m.M
	if !(d9 <= i4) {
		bc = d9
		bd = cc
		be = 0
		bf = H
		bg = au
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	aS = 19
	bs = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[157])))
	I = Fn10498(m, i6)
	a = m.M
	if I == 0 {
		ee = 0
		a8 = ee
		a9 = aS
		ba = ee
		bb = bs
		goto k
	}
	i7 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[179])))
	i8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eg == 0 {
		goto bB
	}
	i9 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, I, ef)
	a = m.M
	J = i9
bC:
	if J != 0 {
		goto bD
	}
	a8 = 0
	a9 = aS
	ba = I
	bb = bs
	goto k
bB:
	ja = m.Env.PyObject_GetAttr(m, I, ef)
	a = m.M
	J = ja
	goto bC
bD:
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[155])))
	av = Fn10498(m, jc)
	a = m.M
	if av == 0 {
		a8 = J
		a9 = aS
		ba = 0
		bb = bs
		goto k
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[154])))
	aT = Fn10498(m, je)
	a = m.M
	if aT == 0 {
		a8 = J
		a9 = aS
		ba = av
		bb = bs
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bt = Fn10504(m, J, b+84, -2147483646)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	el = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
au:
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	if bt == 0 {
		gJ = aS
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aw:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10489(m, jf)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	jg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10489(m, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = er
	jh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10489(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10505(m, aP, ji, jj, jk)
	a = m.M
	goto bo
bm:
	jy = m.Env.PyObject_GetAttr(m, K, ev)
	a = m.M
	ag = jy
	goto bn
T:
	l = 0
	Fn10489(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn10489(m, l)
	a = m.M
	Fn10489(m, l)
	a = m.M
	Fn10489(m, l)
	a = m.M
	Fn10489(m, l)
	a = m.M
	Fn10489(m, l)
	a = m.M
	Fn10489(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Fn10489(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	kb = m.G3
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = Fn10500(m, aW, kc)
	a = m.M
	if kd != 0 {
		goto bE
	}
	a5 = L
	a6 = 34
	a7 = 0
	goto l
bp:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[175])))
	eK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[141])))
	jM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if eL == 0 {
		goto bF
	}
	jN = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, N, eK, eJ)
	a = m.M
	eM = jN
bG:
	ce = 0
	if eM < ce {
		r = ce
		s = eG
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[165])))
	O = Fn10498(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	eP = 41
	if O == 0 {
		r = ce
		s = eP
		goto d
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[159])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[160])))
	jR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if eT == 0 {
		goto bH
	}
	jS = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, O, eS, eR)
	a = m.M
	eU = jS
bI:
	aX = 0
	if eU < aX {
		aF = aX
		aG = eP
		aH = aX
		aI = aX
		aJ = aX
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto ay
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10497(m, ay, b+52, b+56, b+60)
	a = m.M
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[161])))
	P = Fn10498(m, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	eX = 0
	if P == eX {
		a0 = eX
		goto m
	}
	jW = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[162])))
	jX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if eZ == 0 {
		goto bJ
	}
	jY = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, P, eY)
	a = m.M
	Q = jY
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	e0 = 0
	if Q == e0 {
		a0 = e0
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[180])))
	ai = Fn10499(m, Q, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		goto bL
	}
	a0 = Q
	goto m
bF:
	jO = m.Env.PyObject_SetAttr(m, N, eK, eJ)
	a = m.M
	eM = jO
	goto bG
bH:
	jT = m.Env.PyObject_SetAttr(m, O, eS, eR)
	a = m.M
	eU = jT
	goto bI
bJ:
	jZ = m.Env.PyObject_GetAttr(m, P, eY)
	a = m.M
	Q = jZ
	goto bK
bL:
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto aA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[165])))
	p = Fn10498(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	e5 = 0
	if p == e5 {
		a0 = e5
		goto m
	}
	j4 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[161])))
	j5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if e7 == 0 {
		goto bM
	}
	j6 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, p, e6, ai)
	a = m.M
	e8 = j6
bN:
	if 0 <= e8 {
		goto bO
	}
	a0 = p
	goto m
bM:
	j7 = m.Env.PyObject_SetAttr(m, p, e6, ai)
	a = m.M
	e8 = j7
	goto bN
bO:
	e9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fb {
		goto aC
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fc
	if fc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aC:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10489(m, j8)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10489(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	ka = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10489(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	goto ag
bE:
	aY = m.G1
	Fn10501(m, aY+80516, 34, aY+3392)
	a = m.M
	Fn10502(m, aW, b+44, b+48, b+72)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[177])))
	fd = 1
	kg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[178])))
	R = Fn10496(m, kf, b+80, fd, kg, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	cg = 36
	if R == 0 {
		r = L
		s = cg
		goto d
	}
	kh = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[165])))
	az = Fn10503(m, R, fe)
	a = m.M
	if az == 0 {
		fE = L
		fF = cg
		fG = R
		goto al
	}
	ff = 0
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[128])))
	kk = m.Env.PyDict_SetItem(m, kj, fe, az)
	a = m.M
	if !(ff <= kk) {
		fH = az
		fI = cg
		fJ = ff
		fK = R
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fg {
		goto aD
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fh
	if fh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aD:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto aE
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	by = 37
	bz = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[165])))
	S = Fn10498(m, km)
	a = m.M
	if S == bz {
		r = bz
		s = by
		goto d
	}
	kn = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[181])))
	ko = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if fl == 0 {
		goto bP
	}
	kp = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, S, fk)
	a = m.M
	aj = kp
bQ:
	if aj == 0 {
		a5 = bz
		a6 = by
		a7 = S
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		goto aF
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[157])))
	aZ = Fn10498(m, ks)
	a = m.M
	if aZ != 0 {
		goto bR
	}
	fo = 0
	aF = bz
	aG = by
	aH = fo
	aI = aj
	aJ = fo
	goto g
bP:
	kq = m.Env.PyObject_GetAttr(m, S, fk)
	a = m.M
	aj = kq
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	bA = Fn10504(m, aj, b+84, -2147483647)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aG:
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	bB = 0
	if bA == bB {
		r = bB
		s = by
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aI:
	ch = 38
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[165])))
	T = Fn10498(m, ku)
	a = m.M
	if T == 0 {
		r = bB
		s = ch
		goto d
	}
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[157])))
	U = Fn10498(m, kw)
	a = m.M
	if U == 0 {
		fE = bB
		fF = ch
		fG = T
		goto al
	}
	kx = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[165])))
	ky = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(ky)+76))
	if fw == 0 {
		goto bS
	}
	kz = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, U, fv, T)
	a = m.M
	fx = kz
bT:
	fy = 0
	if fy <= fx {
		goto bU
	}
	aF = fy
	aG = ch
	aH = 0
	aI = U
	aJ = T
	goto g
bS:
	kA = m.Env.PyObject_SetAttr(m, U, fv, T)
	a = m.M
	fx = kA
	goto bT
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fB {
		goto aK
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fC
	if fC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10489(m, kB)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fD
	kC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10489(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fD
	kD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10489(m, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10505(m, aW, kE, kF, kG)
	a = m.M
	goto V
bw:
	kZ = m.Env.PyObject_GetAttr(m, V, fO)
	a = m.M
	ak = kZ
	goto bx
br:
	lb = m.Env.PyObject_GetAttr(m, W, fW)
	a = m.M
	al = lb
	goto bs
bt:
	lk = m.Env.PyObject_GetAttr(m, X, f3)
	a = m.M
	am = lk
	goto bu
aP:
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh != 0 {
		goto e
	}
	mi = m.G1
	mj = m.G3
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	m.Env.PyErr_SetString(m, mk, mi+80511)
	a = m.M
	goto e
aR:
	hi = 0
	goto aS
}
